package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// German names the data packs lack come from Wowhead, one by one: first what is on the screen,
// then in the background what the addon shows in dungeons. Every answer is kept on disk.
var nameBase = "https://nether.wowhead.com/forever/tooltip/"

type nameKey struct {
	kind string // quest, npc, object, item
	id   int
}
type nameEntry struct {
	De string `json:"de"` // empty: Wowhead has no other name in German
	T  int64  `json:"t"`
}

const askAgain = 14 * 24 * time.Hour // names without a translation are looked up again after this time

type names struct {
	got   map[string]map[string]nameEntry
	queue []nameKey
	en    map[nameKey]string // English name of everything in the queue or on its way
	seen  map[nameKey]bool   // asked for by the window
	busy  bool
	pause time.Time // Wowhead refused or the network is gone
}

func (d *DB) missing(kind string, id int, en string) {
	if d.miss != nil && id > 0 && en != "" {
		d.miss[nameKey{kind, id}] = en
	}
}

// missingDrop: names of drops are joined when the database is built, so they are checked where they are shown.
func (d *DB) missingDrop(x drop) {
	if d.miss != nil && (x.kind == "npc" || x.kind == "obj") && x.name.De == x.name.En {
		d.thing(x.kind == "obj", x.id)
	}
}

// addNames puts names from Wowhead into the database; a German name the packs have stays.
func (d *DB) addNames(got map[string]map[string]nameEntry) {
	if d.de.Quests == nil {
		d.de.Quests = map[string]string{}
	}
	if d.de.Npcs == nil {
		d.de.Npcs = map[string]string{}
	}
	if d.de.Objects == nil {
		d.de.Objects = map[string]string{}
	}
	if d.de.Items == nil {
		d.de.Items = map[string]string{}
	}
	for kind, m := range got {
		for k, e := range m {
			if e.De == "" {
				continue
			}
			switch kind {
			case "quest":
				if d.de.Quests[k] == "" {
					d.de.Quests[k] = e.De
				}
				if g := d.g.Quests[k]; g != nil && g.De == "" {
					g.De = e.De
				}
			case "npc":
				if d.de.Npcs[k] == "" {
					d.de.Npcs[k] = e.De
				}
			case "object":
				if d.de.Objects[k] == "" {
					d.de.Objects[k] = e.De
				}
			case "item":
				if d.de.Items[k] == "" {
					d.de.Items[k] = e.De
				}
				if g := d.g.Items[k]; g != nil && g.De == "" {
					g.De = e.De
				}
				if g := d.g.Ritems[k]; g != nil && g.De == "" {
					g.De = e.De
				}
				if g := d.g.Materials[k]; g != nil && g.De == "" {
					g.De = e.De
				}
			}
		}
	}
	for _, in := range d.l.Instances {
		for _, b := range in.Bosses {
			if b.Names["deDE"] != "" {
				continue
			}
			for _, c := range b.Creatures { // some bosses stand for several creatures: only one of the same name counts
				if n, _, _ := d.thing(false, c); n.En == b.Name && n.De != n.En {
					if b.Names == nil {
						b.Names = map[string]string{}
					}
					b.Names["deDE"] = n.De
					break
				}
			}
		}
	}
	for _, l := range d.drops {
		for i := range l {
			if x := &l[i]; (x.kind == "npc" || x.kind == "obj") && x.name.De == x.name.En {
				if n, _, _ := d.thing(x.kind == "obj", x.id); n.En == x.name.En {
					x.name.De = n.De
				}
			}
		}
	}
	for i, e := range d.goods {
		k := strconv.Itoa(e.id)
		if m := d.g.Materials[k]; m != nil {
			d.goods[i].fold = fold(m.N + "\n" + m.De)
		} else if m := d.g.Ritems[k]; m != nil {
			d.goods[i].fold = fold(m.N + "\n" + m.De)
		}
	}
	for i, e := range d.search {
		if g := d.g.Items[strconv.Itoa(e.id)]; g != nil {
			d.search[i].fold = fold(g.N + "\n" + g.De)
		}
	}
	if b := d.qbook; b != nil {
		miss := d.miss
		d.miss = nil
		for kind, m := range got {
			for k := range m {
				id, n := atoi(k), Name{}
				switch kind {
				case "quest":
					n = d.questName(id)
				case "item":
					n = d.itemName(id)
				default:
					n = d.whoName(kind[:1] + k)
				}
				b.rename(kind, id, n)
			}
		}
		d.miss = miss
	}
}

// addonNames lists what the addon shows in dungeons and raids and has no German name yet.
func (d *DB) addonNames() map[nameKey]string {
	d.miss = map[nameKey]string{}
	for _, in := range d.l.Instances {
		for _, b := range in.Bosses {
			d.missingBoss(b)
		}
		for _, id := range d.questsIn[in.Map] {
			d.questName(id)
		}
	}
	m := d.miss
	d.miss = nil
	return m
}

func (d *DB) missingBoss(b *fBoss) {
	if d.miss != nil && b.Names["deDE"] == "" {
		for _, c := range b.Creatures {
			d.thing(false, c)
		}
	}
}

func loadNames(dir string) *names {
	n := &names{en: map[nameKey]string{}, seen: map[nameKey]bool{}}
	if b, err := os.ReadFile(filepath.Join(dir, "names.json")); err != nil || json.Unmarshal(b, &n.got) != nil || n.got == nil {
		n.got = map[string]map[string]nameEntry{}
	}
	return n
}

// want queues names that are not known yet. What is on the screen goes first. Call with the lock held.
func (a *App) want(m map[nameKey]string, first bool) {
	if a.names == nil || a.cfg.Lang == "en" || a.offline && !strings.HasPrefix(nameBase, "http://127.0.0.1") {
		return
	}
	waiting := map[nameKey]bool{}
	for _, k := range a.names.queue {
		waiting[k] = true
	}
	var add []nameKey
	for k, en := range m {
		if e, ok := a.names.got[k.kind][strconv.Itoa(k.id)]; ok && (e.De != "" || time.Since(time.Unix(e.T, 0)) < askAgain) {
			continue
		}
		if _, ok := a.names.en[k]; ok && !(first && waiting[k]) { // already on its way
			continue
		}
		a.names.en[k] = en
		if first {
			a.names.seen[k] = true
		}
		add = append(add, k)
	}
	if len(add) == 0 {
		return
	}
	order := map[string]int{"quest": 0, "npc": 1, "item": 2, "object": 3}
	sort.Slice(add, func(i, j int) bool {
		x, y := add[i], add[j]
		return order[x.kind] < order[y.kind] || x.kind == y.kind && x.id < y.id
	})
	n := a.names
	if first {
		in := map[nameKey]bool{}
		for _, k := range add {
			in[k] = true
		}
		for _, k := range n.queue {
			if !in[k] {
				add = append(add, k)
			}
		}
		n.queue = add
	} else {
		n.queue = append(n.queue, add...)
	}
	if !n.busy && time.Now().After(n.pause) {
		n.busy = true
		go a.fetchNames()
	}
}

// goodName takes the name out of Wowhead's answer; "" means there is no German one.
func goodName(b []byte, en string) (string, error) {
	var t tip
	if err := json.Unmarshal(b, &t); err != nil {
		return "", err
	}
	s := strings.TrimSpace(html.UnescapeString(t.Name))
	if s == "" {
		return "", fmt.Errorf("no name")
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") || s == en || len(s) > 200 || strings.ContainsAny(s, "<>|") ||
		strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return "", nil // brackets mark a name nobody has translated
	}
	return s, nil
}

func (a *App) fetchNames() {
	last := time.Now()
	fresh := false
	for {
		a.mu.Lock()
		n := a.names
		l := n.queue[:min(12, len(n.queue))]
		back := len(l) > 0 && !n.seen[l[0]]
		n.queue = n.queue[len(l):]
		en := make([]string, len(l))
		for i, k := range l {
			en[i] = n.en[k]
		}
		if fresh && (len(l) == 0 || time.Since(last) > 4*time.Second) {
			a.writeAppData()
			a.notify("names")
			last, fresh = time.Now(), false
		}
		if len(l) == 0 {
			n.busy = false
			a.mu.Unlock()
			return
		}
		a.mu.Unlock()

		de, errs := make([]string, len(l)), make([]error, len(l))
		var wg sync.WaitGroup
		slots := make(chan bool, 3)
		for i, k := range l {
			wg.Add(1)
			go func() {
				defer wg.Done()
				slots <- true
				defer func() { <-slots }()
				b, err := fetch(nameBase+k.kind+"/"+strconv.Itoa(k.id)+"?dataEnv=16&locale=3", 1<<20)
				if err == nil {
					de[i], err = goodName(b, en[i])
				} else if err.Error() == "404 "+http.StatusText(404) {
					err = nil // Wowhead does not know it
				}
				errs[i] = err
			}()
		}
		wg.Wait()

		a.mu.Lock()
		got, bad := map[string]map[string]nameEntry{}, 0
		for i, k := range l {
			delete(n.en, k)
			delete(n.seen, k)
			if errs[i] != nil {
				bad++
				continue
			}
			e := nameEntry{de[i], time.Now().Unix()}
			for _, m := range []map[string]map[string]nameEntry{n.got, got} {
				if m[k.kind] == nil {
					m[k.kind] = map[string]nameEntry{}
				}
				m[k.kind][strconv.Itoa(k.id)] = e
			}
			fresh = fresh || e.De != ""
		}
		if len(got) > 0 {
			a.db.addNames(got)
			if b, err := json.Marshal(n.got); err == nil {
				writeFile(filepath.Join(a.dir, "names.json"), b)
			}
		}
		if bad*2 > len(l) { // leave Wowhead alone for a while; what is still missing is asked for again when it is shown
			n.pause, n.queue, n.en = time.Now().Add(15*time.Minute), nil, map[nameKey]string{}
		}
		a.mu.Unlock()
		if back { // nobody is waiting for these
			time.Sleep(time.Second)
		}
		time.Sleep(400 * time.Millisecond)
	}
}
