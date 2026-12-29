package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Item pictures and tooltips come from Wowhead, one by one as they are looked at, and are kept on disk.
// They are fetched here and not by Wowhead's own script, so that no foreign code runs in the window.
var iconBase = "https://wow.zamimg.com/images/wow/icons/large/"
var tipBase = "https://nether.wowhead.com/forever/tooltip/item/"

var iconRe = regexp.MustCompile(`^[a-z0-9_ .'()-]+$`)
var slots4 = make(chan bool, 4) // at most four downloads at a time

func (d *DB) iconName(item int) string {
	k := strconv.Itoa(item)
	ic := 0
	if i := d.g.Items[k]; i != nil {
		ic = i.Ic
	} else if i := d.g.Ritems[k]; i != nil {
		ic = i.Ic
	} else if i := d.g.Materials[k]; i != nil {
		ic = i.Ic
	}
	if n := d.de.Icons[strconv.Itoa(ic)]; n != "" {
		return n
	}
	return iconNames()[strconv.Itoa(max(ic, itemIcons()[k]))]
}

// cached returns the file, or fetches it; an old copy is better than none when the network is gone.
func cached(path string, age time.Duration, url string, limit int64, good func([]byte) bool) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		if st, e := os.Stat(path); e == nil && time.Since(st.ModTime()) < age {
			return b, nil
		}
	}
	slots4 <- true
	defer func() { <-slots4 }()
	n, e := fetch(url, limit)
	if e == nil && !good(n) {
		e = fmt.Errorf("unexpected content")
	}
	if e != nil {
		if err == nil {
			return b, nil
		}
		return nil, e
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	writeFile(path, n)
	return n, nil
}

func isJPEG(b []byte) bool { return len(b) > 100 && b[0] == 0xff && b[1] == 0xd8 }

func (a *App) serveIcon(w http.ResponseWriter, r *http.Request) {
	id := atoi(r.PathValue("id"))
	a.mu.Lock()
	n := a.db.iconName(id)
	a.mu.Unlock()
	if n == "" && id > 0 && !a.noNet() { // newer than our data: Wowhead knows
		n = a.askIcon(id)
	}
	a.sendIcon(w, r, n)
}

// askIcon takes the name of an item's picture out of Wowhead's tooltip.
func (a *App) askIcon(id int) string {
	b, err := cached(filepath.Join(a.dir, "tips", "en", strconv.Itoa(id)+".json"), 7*24*time.Hour, tipBase+strconv.Itoa(id)+"?dataEnv=16&locale=0", 1<<20,
		func(b []byte) bool { var t tip; return json.Unmarshal(b, &t) == nil && t.Tooltip != "" })
	var t tip
	if err != nil || json.Unmarshal(b, &t) != nil {
		return ""
	}
	return strings.ToLower(t.Icon)
}

// every picture of the game by its number, for what the item data does not know: saved gear sets, shirts, tabards
//
//go:embed data/icons.json.gz
var iconFile []byte
var iconNames = sync.OnceValue(func() map[string]string {
	m := map[string]string{}
	if b, err := gunzip(iconFile); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
})

// which of them the items have that are no gear: quest items, letters, keys, food. Built by tools/icons.py.
//
//go:embed data/itemicons.json.gz
var itemIconFile []byte
var itemIcons = sync.OnceValue(func() map[string]int {
	m := map[string]int{}
	if b, err := gunzip(itemIconFile); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
})

func (a *App) servePic(w http.ResponseWriter, r *http.Request) {
	a.sendIcon(w, r, iconNames()[strconv.Itoa(atoi(r.PathValue("id")))])
}

func (a *App) sendIcon(w http.ResponseWriter, r *http.Request, n string) {
	if n == "" || !iconRe.MatchString(n) || a.noNet() {
		http.NotFound(w, r)
		return
	}
	b, err := cached(filepath.Join(a.dir, "icons", n+".jpg"), 1<<62, iconBase+n+".jpg", 1<<20, isJPEG)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "max-age=604800")
	w.Write(b)
}

// serveSlot: the empty slots of the game's character window.
func (a *App) serveSlot(w http.ResponseWriter, r *http.Request) {
	n := r.PathValue("name")
	switch n {
	case "head", "neck", "shoulder", "chest", "wrists", "hands", "waist", "legs", "feet", "finger", "trinket", "mainhand", "ranged":
	default:
		n = ""
	}
	if n == "" || a.noNet() {
		http.NotFound(w, r)
		return
	}
	n = "inventoryslot_" + n + ".jpg"
	b, err := cached(filepath.Join(a.dir, "icons", n), 1<<62, iconBase+n, 1<<20, isJPEG)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "max-age=604800")
	w.Write(b)
}

type tip struct {
	Name    string `json:"name"`
	Quality int    `json:"quality"`
	Tooltip string `json:"tooltip"`
	Icon    string `json:"icon"`
}

func (a *App) serveTip(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id, lang, loc := atoi(q.Get("id")), "en", "0"
	if q.Get("lang") == "de" {
		lang, loc = "de", "3"
	}
	a.mu.Lock()
	v := a.db.view(nil, id)
	out := map[string]any{"name": v.Name, "q": v.Q, "il": v.IL, "rl": v.RL, "slot": v.Slot, "class": v.Class, "sub": v.Sub, "bind": v.Bind,
		"armor": v.Armor, "dmg": v.Dmg, "stats": v.Stats, "fx": v.Fx, "set": v.Set}
	if c := a.char(q.Get("char")); c != nil {
		var gs []any
		for _, x := range a.loadouts(c) {
			if len(gs) < 4 {
				if g, ok := x.r.gain(id); ok {
					m := map[string]any{"spec": x.label(), "unit": x.r.Unit, "v": g.V}
					if g.Beaten != 0 {
						m["beaten"] = c.ownName(a.db, g.Beaten)
					}
					gs = append(gs, m)
				}
			}
		}
		out["gain"], out["owned"] = gs, c.has(id)
		if l := pickLoadout(a.options(c, q.Get("lo")), q.Get("lo")); l != nil && l.r != nil { // what is worn in its place
			over := 0
			if g, ok := l.r.gain(id); ok {
				over = g.Over
			} else if n := slotsOf(v.Slot); n != nil {
				over = l.r.c.Equip[n[0]]
			}
			if over != 0 && over != id {
				out["over"] = over
			}
		}
		if x := c.Extra[id]; len(x) > 0 && c.has(id) { // a random ending
			out["extra"], out["own"] = x, c.ownName(a.db, id)
		}
	}
	a.mu.Unlock()
	if id > 0 && !a.noNet() {
		b, err := cached(filepath.Join(a.dir, "tips", lang, strconv.Itoa(id)+".json"), 7*24*time.Hour, tipBase+strconv.Itoa(id)+"?dataEnv=16&locale="+loc, 1<<20,
			func(b []byte) bool { var t tip; return json.Unmarshal(b, &t) == nil && t.Tooltip != "" })
		var t tip
		if err == nil && json.Unmarshal(b, &t) == nil {
			out["wowhead"] = t.Tooltip // cleaned in the window before it is shown
		}
	}
	send(w, out)
}

// noNet: tests run without the network, unless they bring their own stand-in for Wowhead.
func (a *App) noNet() bool { return a.offline && !strings.HasPrefix(tipBase, "http://127.0.0.1") }

var (
	questWords = regexp.MustCompile(`(?s)</table><table><tr><td>(?:<br\s*/?>\s*)*(.*?)(?:(?:<br\s*/?>\s*)*<span class="q">|</td>)`)
	lineBreak  = regexp.MustCompile(`<br\s*/?>`)
	anyTag     = regexp.MustCompile(`<[^>]*>`)
)

// questWord takes the task of a quest out of Wowhead's tooltip.
func questWord(b []byte) string {
	var t tip
	if json.Unmarshal(b, &t) != nil {
		return ""
	}
	m := questWords.FindStringSubmatch(t.Tooltip)
	if m == nil {
		return ""
	}
	s := strings.TrimSpace(html.UnescapeString(anyTag.ReplaceAllString(lineBreak.ReplaceAllString(m[1], "\n"), "")))
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") || len(s) > 4000 {
		return "" // nobody has translated it
	}
	return s
}

// serveWowhead brings what the data does not have: the task of new quests and the names of spells, one by one when they are shown.
func (a *App) serveWowhead(w http.ResponseWriter, r *http.Request) {
	kind, id := r.URL.Query().Get("kind"), atoi(r.URL.Query().Get("id"))
	if id <= 0 || kind != "quest" && kind != "spell" {
		send(w, map[string]string{})
		return
	}
	a.mu.Lock()
	de, off := a.cfg.Lang == "de", a.noNet()
	a.mu.Unlock()
	out := map[string]string{}
	for _, loc := range []string{"3", "0"} { // German first, English if there is none
		if off || loc == "3" && !de {
			continue
		}
		b, err := cached(filepath.Join(a.dir, "texts", loc, kind+strconv.Itoa(id)+".json"), askAgain, nameBase+kind+"/"+strconv.Itoa(id)+"?dataEnv=16&locale="+loc, 1<<20,
			func(b []byte) bool { var t tip; return json.Unmarshal(b, &t) == nil && t.Name != "" })
		if err != nil {
			continue
		}
		if kind == "spell" {
			if n, err := goodName(b, ""); err == nil && n != "" {
				out["name"] = n
				break
			}
		} else if s := questWord(b); s != "" {
			out["text"] = s
			break
		}
	}
	send(w, out)
}
