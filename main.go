// GearCompass: companion app for World of Warcraft: Forever.
// Copyright (C) 2026. Licensed under the GNU GPL v3, see LICENSE.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web
var web embed.FS

//go:embed version.txt
var versionFile string
var version = strings.TrimSpace(versionFile)

type App struct {
	mu       sync.Mutex
	dir      string
	db       *DB
	cfg      Config
	sv       *saved
	svErr    string
	good     map[string][]byte // last readable content of each saved file
	stamp    string
	clients  map[chan string]bool
	pops     map[chan string]bool // of these the windows with nothing but the live map
	hereWas  string
	linger   time.Duration // how long the app stays after its last window
	leave    time.Time     // without a window not before this
	coming   atomic.Int32  // windows about to be added to clients
	asked    atomic.Int64  // the last request, counted from the start
	written  string
	loading  bool
	dataErr  string
	port     string
	here     string // instance the combat log last showed
	update   *Release
	updating bool
	updErr   string
	offline  bool // no downloads at all, for tests
	restart  bool // the game must be restarted to see new addon files
	lastData []byte
	names    *names
	seeking  bool // looking up names and places at Wowhead
	art      art
	live     Live
	game     bool                // the game's window is there
	overs    map[string]*overlay // character -> news from the strip
	hist     *History
	played   string // the character in the game, or the one that was there last
	turn     int    // goes up with every login and every reload of the interface: then the windows go to that character
	lastSave int    // when the game last saved one
	places   Places // where bosses really stand
}

func (a *App) save() {
	b, _ := json.MarshalIndent(a.cfg, "", " ")
	writeFile(filepath.Join(a.dir, "config.json"), b)
}

// reload reads the addon's data again and hands pending changes to the addon. Call with the lock held.
func (a *App) reload() {
	files := savedFiles(a.cfg.WowDir)
	if a.cfg.WowDir == "" {
		files = nil
	}
	a.stamp = stamp(files)
	if a.good == nil {
		a.good = map[string][]byte{}
	}
	for f := range a.good { // another folder was chosen, or the game is just replacing the file
		if a.cfg.WowDir == "" || !strings.HasPrefix(f, filepath.Clean(a.cfg.WowDir)+string(filepath.Separator)) {
			delete(a.good, f)
		} else if !slices.Contains(files, f) {
			files = append(files, f)
		}
	}
	sv, err := readSaved(files, a.good)
	a.svErr = ""
	if err != nil {
		a.svErr = err.Error()
	}
	a.sv = sv
	if c := sv.newest(); c != nil && c.Updated > a.lastSave { // a reload or a logout
		a.lastSave = c.Updated
		a.plays(c.Key, true)
	}
	for k, o := range a.overs {
		if c := sv.chars[k]; c == nil || int64(c.Updated) > o.t.Unix() { // the game has saved since
			delete(a.overs, k)
		} else {
			o.lay(c)
		}
	}
	a.mendSets()
	news := false
	for _, c := range sv.chars {
		for _, r := range c.Runs {
			news = a.hist.merge(r) || news
		}
	}
	if news {
		a.hist.save()
	}
	if slices.Contains(sv.addon, version) {
		a.restart = false
	}
	if keep := applyPending(sv, a.cfg.Ops, err != nil || len(sv.chars) == 0); len(keep) != len(a.cfg.Ops) {
		a.cfg.Ops = keep
		a.save()
	}
	a.writeAppData()
}

// plays: this character is in the game now. The windows follow when somebody else logs in and when the interface was
// loaded again; in between the player can look at any other.
func (a *App) plays(key string, again bool) {
	if a.sv == nil || a.sv.chars[key] == nil || key == a.played && !again {
		return
	}
	a.played = key
	a.turn++
}

func (a *App) loadouts(c *Char) []*Loadout {
	return a.db.loadouts(c, a.cfg.Specs[c.Key], a.cfg.Sets[c.Key])
}

func (a *App) writeAppData() {
	if !addonInstalled(a.cfg.WowDir) || len(a.sv.chars) == 0 {
		return
	}
	dir := addonDir(a.cfg.WowDir)
	if data := a.db.dataLua(a.sv.chars, a.loadouts); !bytes.Equal(data, a.lastData) {
		if writeIfNew(filepath.Join(dir, "Data.lua"), data) == nil {
			a.lastData = data
		}
	}
	b := a.db.appData(a.sv.chars, a.cfg.Ops, a.cfg.NoLog, a.cfg.liveMode(), a.cfg.Big)
	if string(b) == a.written {
		return
	}
	if writeFile(filepath.Join(dir, "AppData.lua"), b) == nil {
		a.written = string(b)
	}
}

var showWindow = openWindow // tests put something else here

const mainPlace, livePlace = "1280,860", "1360,860"

func (a *App) liveURL(q string) string { return "http://127.0.0.1:" + a.port + "/live" + q }

// popOut opens the live map in a window of its own when a dungeon begins, if the player wants that. The browser keeps
// where a window was by its address, so /live comes back to the second screen. It closes itself on leaving.
func (a *App) popOut() {
	came := a.here != "" && a.hereWas == ""
	a.hereWas = a.here
	if came && a.cfg.Popout && !a.cfg.NoAuto && len(a.pops) == 0 {
		a.stay(opening)
		go showWindow(a.liveURL("?auto"), livePlace)
	}
}

func (a *App) notify(msg string) {
	if msg == "here" {
		a.popOut()
	}
	for c := range a.clients {
		select {
		case c <- msg:
		default:
		}
	}
}

func (a *App) watch() {
	for range time.Tick(200 * time.Millisecond) { // a reload of the interface takes a few seconds: being quick here can save the player a second one
		a.mu.Lock()
		if a.cfg.WowDir != "" {
			if s := stamp(savedFiles(a.cfg.WowDir)); s != a.stamp {
				a.reload()
				a.notify("game")
			}
		}
		if a.alone() && !a.updating { // an update still puts the new version in place
			quit()
		}
		a.mu.Unlock()
	}
}

// The app has no window of its own, only one of the browser's, and goes when the last of them is closed. A page that is
// loaded again is back at once; the browser may need a while to open a window in the first place.
const linger, opening = 3 * time.Second, 90 * time.Second

var started = time.Now()

func (a *App) stay(d time.Duration) {
	if t := time.Now().Add(d); t.After(a.leave) {
		a.leave = t
	}
}

func (a *App) alone() bool {
	return len(a.clients) == 0 && a.coming.Load() == 0 && time.Now().After(a.leave) && time.Since(started)-time.Duration(a.asked.Load()) > a.linger
}

// disk is held for reading while several files are written that belong together. Whoever holds it must not wait for a.mu.
var disk sync.RWMutex

func quit() {
	disk.Lock()
	os.Exit(0)
}

func (a *App) refresh() {
	a.mu.Lock()
	if a.loading {
		a.mu.Unlock()
		return
	}
	a.loading = true
	old := a.db
	a.notify("loading")
	rp := a.repo()
	a.mu.Unlock()
	db, err := refreshData(filepath.Join(a.dir, "data"), old, rp)
	a.mu.Lock()
	a.loading, a.dataErr = false, ""
	if err != nil {
		a.dataErr = err.Error()
	} else {
		db.addNames(a.names.got)
		db.finds = old.finds
		a.db = db
		if addonInstalled(a.cfg.WowDir) {
			installAddon(a.cfg.WowDir, db.indexLua())
		}
		a.writeAppData()
	}
	a.notify("data")
	a.mu.Unlock()
}

// keepFresh looks for newer item data and a newer version, also while the app stays open.
func (a *App) keepFresh() {
	for {
		a.mu.Lock()
		old := time.Since(a.db.Date) > 6*time.Hour
		a.mu.Unlock()
		if old {
			a.refresh()
		}
		a.checkUpdate()
		time.Sleep(time.Hour)
	}
}

func (a *App) install() error {
	re, err := installAddon(a.cfg.WowDir, a.db.indexLua())
	a.restart = a.restart || re
	a.written, a.lastData = "", nil
	a.writeAppData()
	return err
}

func (a *App) char(key string) *Char {
	if a.sv == nil {
		return nil
	}
	if c := a.sv.chars[key]; c != nil {
		return c
	}
	if c := a.sv.chars[a.played]; c != nil {
		return c
	}
	return a.sv.newest()
}

// newest is the character the game saved last.
func (s *saved) newest() (best *Char) {
	for _, c := range s.chars {
		if best == nil || c.Updated > best.Updated || c.Updated == best.Updated && c.Key < best.Key {
			best = c
		}
	}
	return best
}

var linkRe = regexp.MustCompile(`item[=:/](\d+)`)
var numRe = regexp.MustCompile(`^\d+$`)

func (a *App) find(q string) []int {
	q = strings.TrimSpace(q)
	var ids []int
	for _, m := range linkRe.FindAllStringSubmatch(q, 100) {
		ids = append(ids, atoi(m[1]))
	}
	if len(ids) == 0 {
		all := strings.FieldsFunc(q, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\n' })
		for _, f := range all {
			if !numRe.MatchString(f) {
				ids = nil
				break
			}
			ids = append(ids, atoi(f))
		}
	}
	if len(ids) > 0 {
		var ok []int
		seen := map[int]bool{}
		for _, i := range ids {
			if !seen[i] && a.db.itemName(i).En != fmt.Sprintf("Item %d", i) {
				ok = append(ok, i)
			}
			seen[i] = true
		}
		return ok
	}
	w := fold(q)
	if len(w) < 2 {
		return nil
	}
	var exact, front, back []int
	for _, e := range slices.Concat(a.db.goods, a.db.search) {
		if i := strings.Index(e.fold, w); i >= 0 {
			if s := "\n" + e.fold + "\n"; strings.Contains(s, "\n"+w+"\n") {
				exact = append(exact, e.id)
			} else if i == 0 || e.fold[i-1] == '\n' {
				front = append(front, e.id)
			} else {
				back = append(back, e.id)
			}
		}
	}
	return slices.Concat(exact, front, back)
}

// localKey stands for the lists of an app without a game.
const localKey = "@app"

type hit struct {
	ID   int    `json:"id"`
	Name Name   `json:"name"`
	Q    int    `json:"q"`
	RL   int    `json:"rl"`
	IL   int    `json:"il"`
	Slot int    `json:"slot"`
	On   bool   `json:"on"`
	Kind string `json:"kind,omitempty"`
}

func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// loView is a loadout as the window shows it.
type loView struct {
	Key  string `json:"key"`
	Name Name   `json:"name"`
	Set  bool   `json:"set"`
	Icon int    `json:"icon,omitempty"`
	On   bool   `json:"on"`
	Auto bool   `json:"auto"`
	Gone int    `json:"gone,omitempty"`
	Spec string `json:"spec"`
	SpN  Name   `json:"spn"`
	Gs   *Name  `json:"guess,omitempty"`
}

func (a *App) state(key, lo string) map[string]any {
	c := a.char(key)
	type ch struct {
		Key     string `json:"key"`
		Name    string `json:"name"`
		Realm   string `json:"realm"`
		Level   int    `json:"level"`
		Class   int    `json:"class"`
		Faction string `json:"faction"`
		Updated int    `json:"updated"`
		N       int    `json:"n"`
		Scanned bool   `json:"scanned"`
		Skills  []any  `json:"skills"`
	}
	chars := []ch{}
	if a.sv != nil {
		for _, x := range a.sv.chars {
			sk := []any{}
			for _, id := range sortedKeys(x.Skills) {
				sk = append(sk, map[string]any{"name": a.db.profName(id), "n": x.Skills[id]})
			}
			chars = append(chars, ch{x.Key, x.Name, x.Realm, x.Level, x.Class, x.Faction, x.Updated, len(x.List), len(x.Scanned) > 0, sk})
		}
	}
	sort.Slice(chars, func(i, j int) bool {
		return chars[i].Updated > chars[j].Updated || chars[i].Updated == chars[j].Updated && chars[i].Key < chars[j].Key
	})
	items := []*ItemView{}
	cur, lists := "", []string{}
	on := a.cfg.Local.List
	if c != nil {
		cur, on = c.Key, c.List
		for _, id := range sortedKeys(c.List) {
			items = append(items, a.db.view(c, id))
		}
		lists = c.Lists
	} else {
		cur, lists = localKey, a.cfg.Local.Lists
		for _, id := range sortedKeys(a.cfg.Local.List) {
			v := a.db.view(nil, id)
			v.onList(a.cfg.Local.List[id])
			items = append(items, v)
		}
	}
	los, others, chosen := []loView{}, []any{}, ""
	if c != nil {
		l := a.options(c, lo)
		for _, x := range l {
			v := loView{x.Key, x.label(), x.Name != "", x.Icon, x.On, x.Auto, x.Gone, x.b.ID, nm(x.b.N, x.b.De), nil}
			if x.guess != nil {
				n := nm(x.guess.N, x.guess.De)
				v.Gs = &n
			}
			los = append(los, v)
		}
		for _, b := range a.db.others(c, l) {
			others = append(others, map[string]any{"key": "@" + b.ID, "name": nm(b.N, b.De)})
		}
		if p := pickLoadout(l, lo); p != nil {
			chosen = p.Key
			for _, v := range items {
				v.worth(a.db, c, p, l)
			}
		}
	}
	return map[string]any{"los": los, "others": others, "lo": chosen, "version": version, "turn": a.turn, "chars": chars, "char": cur, "items": items, "lists": append([]string{}, lists...), "local": len(a.cfg.Local.List), "mats": a.matsOn(cur, on), "lang": a.cfg.Lang, "wowDir": a.cfg.WowDir, "region": region(a.cfg.WowDir),
		"addon": addonInstalled(a.cfg.WowDir), "pending": len(a.cfg.Ops), "build": a.db.l.Build, "dataDate": a.db.Date.Unix(),
		"here": a.here, "theme": a.cfg.Theme, "log": !a.cfg.NoLog, "live": !a.cfg.NoLive, "popout": a.cfg.Popout, "big": a.cfg.Big, "liveAlways": a.cfg.LiveAlways, "auto": !a.cfg.NoAuto, "strip": time.Since(a.live.strip) < 5*time.Second, "logSize": logSize(a.cfg.WowDir), "repo": a.repo(), "update": a.update, "updating": a.updating, "updErr": a.updErr, "restart": a.restart && len(chars) > 0,
		"loading": a.loading, "dataErr": a.dataErr, "svErr": a.svErr, "count": len(a.db.g.Items)}
}

// matsOn lists the recipes whose materials are all on a list because the player put them there from the recipe.
func (a *App) matsOn(key string, list map[int]Entry) []int {
	out := []int{}
	for _, sp := range a.cfg.Mats[key] {
		all := a.db.recipes[sp] != nil
		for id := range a.db.matsOf(sp) {
			_, on := list[id]
			all = all && on
		}
		if all {
			out = append(out, sp)
		}
	}
	return out
}

// matsOf adds up what a recipe takes.
func (d *DB) matsOf(sp int) map[int]int {
	m := map[int]int{}
	if r := d.recipes[sp]; r != nil {
		for _, x := range r.mats {
			if len(x) == 2 {
				m[x[0]] += x[1]
			}
		}
	}
	return m
}

func (a *App) routes(port string) http.Handler {
	m := http.NewServeMux()
	sub, _ := fs.Sub(web, "web")
	m.Handle("/", http.FileServer(http.FS(sub)))
	m.HandleFunc("GET /live", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, sub, "index.html") })
	get := func(p string, f func(r *http.Request) any) {
		m.HandleFunc("GET "+p, func(w http.ResponseWriter, r *http.Request) {
			a.mu.Lock()
			defer a.mu.Unlock()
			send(w, f(r))
		})
	}
	// view is a page of the window: names it shows only in English are looked up afterwards
	view := func(p string, f func(r *http.Request) any) {
		get(p, func(r *http.Request) any {
			a.db.miss = map[nameKey]string{}
			v := f(r)
			a.want(a.db.miss, true)
			a.db.miss = nil
			return v
		})
	}
	m.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("X-GearCompass", version) })
	view("/api/state", func(r *http.Request) any {
		q := r.URL.Query()
		key := q.Get("char")
		if s := q.Get("seen"); s != "" && atoi(s) != a.turn { // somebody has logged in since this window last asked
			key = ""
		}
		return a.state(key, q.Get("lo"))
	})
	// chosen is the gear and specialization the window looks at; empty if the class is unknown
	chosen := func(r *http.Request, c *Char) *Loadout {
		if l := pickLoadout(a.options(c, r.URL.Query().Get("lo")), r.URL.Query().Get("lo")); l != nil {
			return l
		}
		return &Loadout{}
	}
	unit := func(l *Loadout) string {
		if l.r == nil {
			return ""
		}
		return l.r.Unit
	}
	view("/api/home", func(r *http.Request) any {
		c := a.char(r.URL.Query().Get("char"))
		if c == nil {
			return map[string]any{}
		}
		lo := chosen(r, c)
		var here *Name
		if in := a.db.instance(a.here); a.here != "" && in != nil {
			here = &a.db.dungeonOf(in, -1).Name
		}
		q := a.db.quick(c, lo.r)
		sort.SliceStable(q, func(i, j int) bool { return q[i].Gain.V/q[i].Effort > q[j].Gain.V/q[j].Effort })
		if len(q) > 6 {
			q = q[:6]
		}
		var l []InstSum
		for _, i := range a.db.instList(c, lo.r) {
			if i.Fit != 2 && i.Ups+i.Goals > 0 {
				l = append(l, i)
			}
		}
		// what a run brings on average; something from the list counts as much as an upgrade for sure
		worth := func(i InstSum) float64 { return i.Avg + float64(i.Goals) + float64(i.Ups)/1000 }
		sort.SliceStable(l, func(i, j int) bool { return worth(l[i]) > worth(l[j]) })
		if len(l) > 8 {
			l = l[:8]
		}
		return map[string]any{"quick": q, "inst": l, "unit": unit(lo), "gear": c.HasGear, "here": here}
	})
	view("/api/item", func(r *http.Request) any {
		q := r.URL.Query()
		c, id := a.char(q.Get("char")), atoi(q.Get("id"))
		v := a.db.view(c, id)
		if e, on := a.cfg.Local.List[id]; c == nil && on {
			v.onList(e)
		}
		v.Farm = a.db.farmOf(c, id)
		v.Quests = a.db.itemQuests(c, id)
		for i := range v.Ways {
			w := &v.Ways[i]
			k := map[bool]string{true: "o", false: "n"}[w.Kind == "obj"] + strconv.Itoa(w.ID)
			// a boss that is a group goes by the name of the fight and has no page
			if (w.T == "vendor" || w.T == "drop") && w.ID != 0 && a.db.book().fold[k] != "" && a.db.whoName(k).En == w.Name.En {
				w.Who = k
			}
		}
		return v
	})
	m.HandleFunc("GET /api/wowhead", a.serveWowhead)
	get("/api/search", func(r *http.Request) any {
		q := r.URL.Query()
		c := a.char(q.Get("char"))
		ids := a.find(q.Get("q"))
		total := len(ids)
		if total > 60 {
			ids = ids[:60]
		}
		out := []hit{}
		for _, id := range ids {
			h := hit{ID: id, Name: a.db.itemName(id), Q: 1}
			k := fmt.Sprint(id)
			if g := a.db.g.Items[k]; g != nil {
				h.Q, h.RL, h.IL, h.Slot = g.Q, g.RL, g.IL, g.S
			} else if m := a.db.g.Ritems[k]; m != nil {
				h.Q, h.Kind = max(1, m.Q), "recipe"
			} else if m := a.db.g.Materials[k]; m != nil {
				h.Q, h.Kind = max(1, m.Q), "mat"
			}
			if c != nil {
				_, h.On = c.List[id]
			} else {
				_, h.On = a.cfg.Local.List[id]
			}
			out = append(out, h)
		}
		res := map[string]any{"hits": out, "total": total}
		if s := strings.TrimSpace(q.Get("q")); len(s) > 1 && !strings.Contains(s, "item=") {
			l := a.db.questList(c, nil, QuestAsk{Q: s, Max: 6, De: a.cfg.Lang == "de"})
			for i := range l.Rows {
				l.Rows[i].Items = nil
			}
			res["quests"], res["questTotal"], res["who"], res["whoMore"] = l.Rows, l.Total, l.Who, l.WhoMore
		}
		return res
	})
	get("/api/instances", func(r *http.Request) any {
		c := a.char(r.URL.Query().Get("char"))
		if c == nil {
			return map[string]any{"list": a.db.instList(nil, nil)}
		}
		return map[string]any{"list": a.db.instList(c, chosen(r, c).r), "gear": c.HasGear}
	})
	view("/api/instance", func(r *http.Request) any {
		q := r.URL.Query()
		in := a.db.instance(q.Get("key"))
		if in == nil {
			return map[string]string{"error": "gone"}
		}
		c := a.char(q.Get("char"))
		if c == nil {
			return a.db.instView(nil, nil, in, q.Get("all") != "")
		}
		v := a.db.instView(c, chosen(r, c).r, in, q.Get("all") != "")
		if t := a.hist.tally(a.db, in.Name); t.Runs > 0 {
			v.Tally = t
			if q.Get("all") != "" {
				a.db.addOwn(v, in, c, chosen(r, c).r, a.hist)
			}
		}
		return v
	})
	view("/api/character", func(r *http.Request) any {
		c := a.char(r.URL.Query().Get("char"))
		if c == nil || a.db.class(c.Class) == nil {
			return map[string]any{}
		}
		lo := chosen(r, c)
		all := []any{}
		for _, x := range a.db.class(c.Class).Builds {
			all = append(all, map[string]any{"id": x.ID, "name": nm(x.N, x.De), "tree": x.Tree})
		}
		slot := atoi(r.URL.Query().Get("slot"))
		phase := min(1, max(0, atoi(r.URL.Query().Get("phase"))))
		picks := map[int]bool{}
		var ups []SlotUp
		byList := false // the lists are made for level 60
		if c.Level >= 60 && lo.r != nil {
			if slot == 0 {
				ups, byList = a.db.bisUps(c, lo.r, lo.b.ID, phase)
			} else {
				l, _ := a.db.bis(c, lo.r, c.Class, lo.b.ID, phase)
				for _, s := range l {
					for _, x := range s.Items {
						picks[x.ID] = picks[x.ID] || x.Pick
					}
				}
			}
		}
		if !byList {
			ups = a.db.slotUps(c, lo.r, slot)
			for i := range ups {
				ups[i].Bis = picks[ups[i].ID]
			}
		}
		main, _ := a.db.specs(c, [2]string{})
		return map[string]any{"gear": c.HasGear, "tree": c.Tree, "points": c.Points, "builds": all, "chosen": a.cfg.Specs[c.Key], "main": nm(main[0].N, main[0].De),
			"low": c.Level < 60, "bank": len(c.Bank), "asked": c.HasSets, "unit": unit(lo), "slots": a.db.character(lo.r, c.Look), "slot": slot, "ups": ups, "bylist": byList}
	})
	get("/api/live", func(r *http.Request) any {
		v := a.live.view(time.Now())
		v["on"], v["game"], v["always"] = !a.cfg.NoLive, a.game, a.cfg.LiveAlways
		if a.live.name != "" {
			if r := a.hist.current("", a.live.mapID, time.Now().Unix()); r != nil {
				v["run"] = a.db.runView(r)
			}
		}
		return v
	})
	view("/api/runs", func(r *http.Request) any { // all of them, or those of one dungeon with what they add up to
		key := r.URL.Query().Get("key")
		out := struct {
			Runs  []RunView `json:"runs"`
			Tally *Tally    `json:"tally,omitempty"`
			Inst  []RunInst `json:"inst"`
		}{[]RunView{}, nil, []RunInst{}}
		n := map[string]int{}
		for _, x := range a.hist.Runs {
			if x.Gone {
				continue
			}
			v := a.db.runView(x)
			if n[v.Name.En]++; n[v.Name.En] == 1 {
				out.Inst = append(out.Inst, RunInst{Key: v.Name.En, Name: v.Name})
			}
			if (key == "" || v.Name.En == key) && len(out.Runs) < 400 {
				out.Runs = append(out.Runs, v)
			}
		}
		for i := range out.Inst {
			out.Inst[i].N = n[out.Inst[i].Key]
		}
		if key != "" {
			out.Tally = a.hist.tally(a.db, key)
		}
		return out
	})
	get("/api/floorplan", func(r *http.Request) any {
		if p := a.db.floorplan(r.URL.Query().Get("key")); p != nil {
			return p
		}
		return map[string]string{"error": "gone"}
	})
	m.HandleFunc("GET /icon/{id}", a.serveIcon)
	m.HandleFunc("GET /map/{id}", a.serveMap)
	m.HandleFunc("GET /pic/{id}", a.servePic)
	m.HandleFunc("GET /game/load/{map}", a.serveLoad)
	m.HandleFunc("GET /game/floor/{id}", a.serveFloor)
	m.HandleFunc("GET /game/roll/{kind}", a.serveRoll)
	m.HandleFunc("GET /npc/{id}", a.serveModelPic)
	m.HandleFunc("GET /slot/{name}", a.serveSlot)
	var picking atomic.Bool
	m.HandleFunc("POST /api/pick", func(w http.ResponseWriter, r *http.Request) { // stays open as long as the dialog, so without the lock
		if r.Header.Get("X-GearCompass") != "1" {
			http.Error(w, "forbidden", 403)
			return
		}
		if !picking.CompareAndSwap(false, true) {
			send(w, map[string]string{})
			return
		}
		defer picking.Store(false)
		a.mu.Lock()
		start, title := a.cfg.WowDir, "World of Warcraft"
		a.mu.Unlock()
		p, err := pickFolder(title, start)
		if err != nil {
			send(w, map[string]string{"error": err.Error()})
			return
		}
		send(w, map[string]string{"path": p})
	})
	m.HandleFunc("GET /api/tip", a.serveTip)
	view("/api/quick", func(r *http.Request) any {
		c := a.char(r.URL.Query().Get("char"))
		if c == nil {
			return map[string]any{"items": []any{}}
		}
		lo := chosen(r, c)
		return map[string]any{"items": a.db.quick(c, lo.r), "unit": unit(lo), "money": c.Money, "scanned": len(c.Scanned) > 0}
	})
	seek := func(f func(r *http.Request) any) func(r *http.Request) any { // looks up who has no name or place
		return func(r *http.Request) any {
			a.db.lack = map[string]bool{}
			v := f(r)
			a.seek(a.db.lack)
			a.db.lack = nil
			return v
		}
	}
	view("/api/quest", seek(func(r *http.Request) any {
		q := r.URL.Query()
		c := a.char(q.Get("char"))
		var rt *Rater
		if c != nil {
			rt = chosen(r, c).r
		}
		if v := a.db.questView(c, rt, atoi(q.Get("id")), atoi(q.Get("goal"))); v != nil {
			return v
		}
		return map[string]string{"error": "gone"}
	}))
	view("/api/quests", func(r *http.Request) any {
		q := r.URL.Query()
		c := a.char(q.Get("char"))
		var rt *Rater
		if c != nil {
			rt = chosen(r, c).r
		}
		return a.db.questList(c, rt, QuestAsk{Q: q.Get("q"), Reg: q.Get("reg"), Kind: q.Get("kind"), S: q.Get("s"), Lo: atoi(q.Get("lvlo")), Hi: atoi(q.Get("lvhi")), Gear: q.Get("gear"), Sort: q.Get("sort"),
			All: q.Get("all") != "", Max: min(9999, max(atoi(q.Get("max")), 1)), De: a.cfg.Lang == "de"})
	})
	view("/api/who", seek(func(r *http.Request) any {
		q := r.URL.Query()
		c := a.char(q.Get("char"))
		var rt *Rater
		if c != nil {
			rt = chosen(r, c).r
		}
		if v := a.db.whoView(c, rt, q.Get("key")); v != nil {
			return v
		}
		return map[string]string{"error": "gone"}
	}))
	view("/api/bis", func(r *http.Request) any {
		q := r.URL.Query()
		c := a.char(q.Get("char"))
		class, build, phase := atoi(q.Get("class")), validBuild(q.Get("build")), 0
		if q.Get("phase") == "1" {
			phase = 1
		}
		all := []any{}
		for id := 1; id <= 11; id++ {
			if cl := a.db.class(id); cl != nil {
				bs := []any{}
				for _, b := range cl.Builds {
					bs = append(bs, map[string]any{"id": b.ID, "name": nm(b.N, b.De)})
				}
				all = append(all, map[string]any{"class": id, "builds": bs})
			}
		}
		var rt *Rater
		if class == 0 {
			class = 7
			if c != nil {
				class = c.Class
			}
		}
		cl := a.db.class(class)
		if cl == nil {
			return map[string]string{"error": "gone"}
		}
		if c != nil && c.Class != class {
			c = nil // the list of another class says nothing about this character
		}
		var pick *gBuild
		var lo *Loadout
		if c != nil {
			lo = chosen(r, c)
			pick, rt = lo.b, lo.r
		}
		for _, b := range cl.Builds {
			if b.ID == build || pick == nil {
				pick = b
				if b.ID == build {
					break
				}
			}
		}
		if c != nil && pick != lo.b { // another specialization than that of the gear
			rt = a.db.rater(lo.r.c, pick)
		}
		slots, n := a.db.bis(c, rt, class, pick.ID, phase)
		u := ""
		if rt != nil {
			u = rt.Unit
		}
		return map[string]any{"slots": slots, "sources": n, "class": class, "build": pick.ID, "name": nm(pick.N, pick.De), "all": all, "mine": c != nil, "unit": u}
	})
	type body struct {
		Char   string  `json:"char"`
		Items  []int   `json:"items"`
		Op     string  `json:"op"`
		List   string  `json:"list"`
		N      int     `json:"n"`
		To     string  `json:"to"`
		Spell  int     `json:"spell"`
		WowDir *string `json:"wowDir"`
		Lang   string  `json:"lang"`

		Specs      *[2]string `json:"specs"`
		Set        string     `json:"set"`  // a saved gear set ...
		Spec       *string    `json:"spec"` // ... and the specialization it is for
		Log        *bool      `json:"log"`
		Live       *bool      `json:"live"`
		LiveAlways *bool      `json:"liveAlways"`
		Auto       *bool      `json:"auto"`
		Popout     *bool      `json:"popout"`
		Big        *bool      `json:"big"`
		Repo       *string    `json:"repo"`
		Run        string     `json:"run"`
		Theme      string     `json:"theme"`
	}
	post := func(p string, f func(b body) error) {
		m.HandleFunc("POST "+p, func(w http.ResponseWriter, r *http.Request) {
			// a web page can not send this header to another origin, so only our own window gets through
			if r.Header.Get("X-GearCompass") != "1" {
				http.Error(w, "forbidden", 403)
				return
			}
			var b body
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&b); err != nil {
				http.Error(w, "bad request", 400)
				return
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			if err := f(b); err != nil {
				send(w, map[string]string{"error": err.Error()})
				return
			}
			send(w, map[string]bool{"ok": true})
		})
	}
	post("/api/op", func(b body) error {
		c := a.sv.chars[b.Char]
		local := c == nil && len(a.sv.chars) == 0
		if local {
			if a.cfg.Local.List == nil {
				a.cfg.Local.List = map[int]Entry{}
			}
			c = &Char{List: a.cfg.Local.List, Lists: a.cfg.Local.Lists}
		}
		if c == nil || len(b.Items) > 200 || b.N < 0 || b.N > 99999 {
			return fmt.Errorf("nochar")
		}
		do := func(o Op) {
			o.Char, o.T = b.Char, time.Now().Unix()
			if local {
				c.apply(o)
				a.cfg.Local.List, a.cfg.Local.Lists = c.List, c.Lists
				return
			}
			o.ID = time.Now().UnixMilli()
			if n := len(a.cfg.Ops); n > 0 && a.cfg.Ops[n-1].ID >= o.ID {
				o.ID = a.cfg.Ops[n-1].ID + 1
			}
			if o.ID <= a.sv.lastOp[c.file] {
				o.ID = a.sv.lastOp[c.file] + 1
			}
			a.cfg.Ops = append(a.cfg.Ops, o)
			c.apply(o)
		}
		switch b.Op {
		case "add", "remove":
			for _, it := range b.Items {
				e, on := c.List[it]
				if it <= 0 || b.Op == "remove" && !on || b.Op == "add" && on && e.L == b.List && e.N == b.N {
					continue
				}
				o := Op{Item: it, Op: b.Op}
				if b.Op == "add" {
					o.List, o.N = b.List, b.N
				}
				do(o)
			}
		case "mats", "unmats": // everything a recipe takes, with the amounts; several recipes add up
			m, key := a.db.matsOf(b.Spell), b.Char
			if len(m) == 0 {
				return fmt.Errorf("op")
			}
			if local {
				key = localKey
			}
			if a.cfg.Mats == nil {
				a.cfg.Mats = map[string][]int{}
			}
			at := slices.Index(a.cfg.Mats[key], b.Spell)
			for _, id := range sortedKeys(m) {
				e, on := c.List[id]
				switch {
				case b.Op == "mats" && !on:
					do(Op{Op: "add", Item: id, List: b.List, N: m[id]})
				case b.Op == "mats" && at < 0: // for another recipe already
					do(Op{Op: "add", Item: id, List: e.L, N: min(99999, e.N+m[id])})
				case b.Op == "unmats" && at >= 0 && on && e.N > m[id]:
					do(Op{Op: "add", Item: id, List: e.L, N: e.N - m[id]})
				case b.Op == "unmats" && at >= 0 && on && e.N > 0:
					do(Op{Op: "remove", Item: id})
				}
			}
			if b.Op == "mats" && at < 0 {
				a.cfg.Mats[key] = append(a.cfg.Mats[key], b.Spell)
			} else if b.Op == "unmats" && at >= 0 {
				a.cfg.Mats[key] = slices.Delete(a.cfg.Mats[key], at, at+1)
			}
		case "newlist", "rename":
			name := b.List
			if b.Op == "rename" {
				name = b.To
			}
			old := ""
			if b.Op == "rename" {
				old = b.List
			}
			name, err := c.listName(name, old)
			if err != nil || b.Op == "newlist" && len(c.Lists) >= 20 {
				return fmt.Errorf("listname")
			}
			if b.Op == "rename" {
				do(Op{Op: "rename", List: b.List, To: name})
			} else {
				do(Op{Op: "newlist", List: name})
			}
		case "dellist":
			do(Op{Op: "dellist", List: b.List})
		case "import": // what was collected before the game was connected
			if local { // nobody to give it to yet
				return fmt.Errorf("nochar")
			}
			for _, l := range a.cfg.Local.Lists {
				if name, err := c.listName(l, ""); err == nil {
					do(Op{Op: "newlist", List: name})
				}
			}
			for _, id := range sortedKeys(a.cfg.Local.List) {
				if _, on := c.List[id]; !on {
					do(Op{Op: "add", Item: id, List: a.cfg.Local.List[id].L, N: a.cfg.Local.List[id].N})
				}
			}
			for _, sp := range a.cfg.Mats[localKey] {
				if !slices.Contains(a.cfg.Mats[b.Char], sp) {
					a.cfg.Mats[b.Char] = append(a.cfg.Mats[b.Char], sp)
				}
			}
			delete(a.cfg.Mats, localKey)
			a.cfg.Local = Local{}
		default:
			return fmt.Errorf("op")
		}
		a.save()
		a.writeAppData()
		return nil
	})
	post("/api/settings", func(b body) error {
		if b.Lang == "de" || b.Lang == "en" {
			a.cfg.Lang = b.Lang
		}
		if c := a.sv.chars[b.Char]; b.Specs != nil && c != nil {
			if a.cfg.Specs == nil {
				a.cfg.Specs = map[string][2]string{}
			}
			a.cfg.Specs[b.Char] = *b.Specs
			a.writeAppData()
		}
		if c := a.sv.chars[b.Char]; b.Set != "" && b.Spec != nil && c != nil {
			if a.cfg.Sets == nil {
				a.cfg.Sets = map[string]map[string]string{}
			}
			if a.cfg.Sets[b.Char] == nil {
				a.cfg.Sets[b.Char] = map[string]string{}
			}
			a.cfg.Sets[b.Char][b.Set] = *b.Spec
			if *b.Spec == "" {
				delete(a.cfg.Sets[b.Char], b.Set)
			}
			a.writeAppData()
		}
		if b.Theme == "stone" || b.Theme == "folio" {
			a.cfg.Theme = b.Theme
		}
		if b.Log != nil {
			a.cfg.NoLog = !*b.Log
			a.here = ""
			a.writeAppData()
		}
		if b.Live != nil {
			a.cfg.NoLive = !*b.Live
			a.writeAppData()
		}
		if b.LiveAlways != nil {
			a.cfg.LiveAlways = *b.LiveAlways
			a.writeAppData()
		}
		if b.Auto != nil {
			a.cfg.NoAuto = !*b.Auto
		}
		if b.Popout != nil {
			a.cfg.Popout = *b.Popout
		}
		if b.Big != nil {
			a.cfg.Big, a.cfg.Thin = *b.Big, false
			a.writeAppData()
		}
		if b.Repo != nil {
			if a.cfg.Repo = cleanRepo(*b.Repo); a.cfg.Repo == "" && *b.Repo != "" {
				return fmt.Errorf("badrepo")
			}
			go a.checkUpdate()
		}
		if b.WowDir != nil {
			d, err := flavorDir(*b.WowDir)
			if err != nil {
				return err
			}
			a.cfg.WowDir, a.written = d, ""
			a.reload()
		}
		a.save()
		return nil
	})
	post("/api/popout", func(b body) error {
		if len(a.pops) > 0 {
			return fmt.Errorf("open")
		}
		a.stay(opening)
		go showWindow(a.liveURL(""), livePlace)
		return nil
	})
	post("/api/forget", func(b body) error { // takes a run out of the history
		for _, r := range a.hist.Runs {
			if r.id() == b.Run {
				r.Gone = true
				a.hist.save()
				return nil
			}
		}
		return fmt.Errorf("gone")
	})
	post("/api/install", func(b body) error {
		if a.cfg.WowDir == "" {
			return fmt.Errorf("nofolder")
		}
		return a.install()
	})
	post("/api/check", func(b body) error { go a.checkUpdate(); return nil })
	post("/api/update", func(b body) error { go a.applyUpdate(); return nil })
	post("/api/quit", func(b body) error {
		go func() { time.Sleep(200 * time.Millisecond); quit() }()
		return nil
	})
	post("/api/open", func(b body) error { a.stay(opening); return nil }) // the app was started again and opens a window
	post("/api/refresh", func(b body) error { go a.refresh(); return nil })
	m.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		c := make(chan string, 8)
		a.coming.Add(1)
		a.mu.Lock()
		a.coming.Add(-1)
		a.clients[c], a.leave = true, time.Time{}
		if r.URL.Query().Has("solo") {
			a.pops[c] = true
		}
		a.mu.Unlock()
		defer func() {
			a.mu.Lock()
			delete(a.clients, c)
			delete(a.pops, c)
			a.stay(a.linger)
			a.mu.Unlock()
		}()
		fmt.Fprint(w, "retry: 1000\ndata: hello\n\n") // a lost connection is back well before the app would go
		fl.Flush()
		beat := time.NewTicker(20 * time.Second)
		defer beat.Stop()
		for {
			select {
			case s := <-c:
				fmt.Fprintf(w, "data: %s\n\n", s)
			case <-beat.C:
				fmt.Fprint(w, ": beat\n\n")
			case <-r.Context().Done():
				return
			}
			fl.Flush()
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// a foreign host name pointing at this computer must not reach the data
		if r.Host != "127.0.0.1:"+port && r.Host != "localhost:"+port {
			http.Error(w, "forbidden", 403)
			return
		}
		a.asked.Store(int64(time.Since(started)))
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		m.ServeHTTP(w, r)
	})
}

// running returns the version of the app that already answers there, or "".
func running(url string) string {
	c := http.Client{Timeout: 2 * time.Second}
	r, err := c.Get(url + "api/ping")
	if err != nil {
		return ""
	}
	defer r.Body.Close()
	return r.Header.Get("X-GearCompass")
}

// tell sends the app that already runs an order without details.
func tell(url, what string) bool {
	r, _ := http.NewRequest("POST", url+"api/"+what, strings.NewReader("{}"))
	r.Header.Set("X-GearCompass", "1")
	c := http.Client{Timeout: 5 * time.Second}
	q, err := c.Do(r)
	if err != nil {
		return false
	}
	q.Body.Close()
	return q.StatusCode == 200
}

func main() {
	port := flag.String("port", "47826", "local port")
	noOpen := flag.Bool("no-window", false, "do not open a window")
	dir := flag.String("dir", "", "settings folder")
	offline := flag.Bool("offline", false, "do not look for newer item data")
	takeover := flag.Bool("takeover", false, "take over from the version before after an update")
	flag.Parse()
	if *dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			base = "."
		}
		*dir = filepath.Join(base, "GearCompass")
	}
	os.MkdirAll(*dir, 0o755)
	// Windows takes file types from the registry, where other programs sometimes break them
	mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	mime.AddExtensionType(".css", "text/css; charset=utf-8")
	mime.AddExtensionType(".svg", "image/svg+xml")
	var ln net.Listener
	var err error
	url, waits := "", 0
	for first := atoi(*port); ; {
		url = "http://127.0.0.1:" + *port + "/"
		if ln, err = net.Listen("tcp", "127.0.0.1:"+*port); err == nil {
			break
		}
		if v := running(url); v != "" {
			// an update takes over from the version before; so does another version started by hand
			if (*takeover || v != version) && waits < 60 {
				if waits == 0 && !*takeover {
					tell(url, "quit")
				}
				waits++
				time.Sleep(250 * time.Millisecond)
				continue
			}
			if !*noOpen {
				if !tell(url, "open") && waits < 60 { // its window was closed a moment ago, and now it is gone too
					waits++
					time.Sleep(250 * time.Millisecond)
					continue
				}
				openWindow(url, mainPlace)
			}
			return
		}
		if *takeover && waits < 60 { // the old one is just closing
			waits++
			time.Sleep(250 * time.Millisecond)
			continue
		}
		next := atoi(*port) + 1
		if next > first+20 {
			os.WriteFile(filepath.Join(*dir, "error.txt"), []byte(err.Error()), 0o644)
			os.Exit(1)
		}
		*port = strconv.Itoa(next)
	}
	db, err := loadDB(filepath.Join(*dir, "data"))
	if err != nil {
		os.WriteFile(filepath.Join(*dir, "error.txt"), []byte(err.Error()), 0o644)
		os.Exit(1)
	}
	a := &App{dir: *dir, db: db, cfg: loadConfig(filepath.Join(*dir, "config.json")), clients: map[chan string]bool{}, pops: map[chan string]bool{}, linger: linger}
	if *noOpen { // whoever starts it like this looks after it
		a.linger = opening
	}
	if a.stay(opening); *takeover { // the window is already there and only has to find its way back
		a.leave = time.Now().Add(opening / 3)
	}
	a.hist, a.places = loadHistory(*dir), loadPlaces(*dir)
	a.names = loadNames(*dir)
	db.addNames(a.names.got)
	db.finds = loadFinds(*dir)
	if a.cfg.WowDir == "" || !isDir(a.cfg.WowDir) {
		a.cfg.WowDir = detectWow()
	}
	if addonInstalled(a.cfg.WowDir) {
		a.restart, _ = installAddon(a.cfg.WowDir, db.indexLua()) // keep it in step with this version of the app
	}
	a.port, a.offline = *port, *offline
	a.reload()
	go a.watch()
	go a.watchLog()
	go a.watchStrip()
	if !*offline {
		go a.keepFresh()
	}
	go func() {
		time.Sleep(20 * time.Second)
		a.mu.Lock()
		a.want(a.db.addonNames(), false)
		a.mu.Unlock()
	}()
	if exe, err := ownExe(); err == nil {
		go func() { time.Sleep(3 * time.Second); os.Remove(exe + ".old") }()
	}
	if !*noOpen && !*takeover { // after an update the open window reconnects by itself
		go func() { time.Sleep(150 * time.Millisecond); openWindow(url, mainPlace) }()
	}
	http.Serve(ln, a.routes(*port))
}
