package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func shaman() *Char {
	return &Char{Key: "x", Level: 60, Class: 7, Race: 2, Side: 2, HasQuests: true, Done: map[int]bool{}, Log: map[int]bool{}, Skills: map[int]int{}, Rep: map[int]int{},
		Count: map[int]int{}, List: map[int]Entry{}, Prog: map[int][]QProg{}}
}

func TestQuestBook(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	b := d.book()
	if len(b.list) != len(d.q.Quests) {
		t.Errorf("%d quests in the book, %d in the data", len(b.list), len(d.q.Quests))
	}
	c := shaman()
	ids := func(a QuestAsk) (out []int) {
		if a.Max == 0 {
			a.Max = 1000
		}
		for _, r := range d.questList(c, nil, a).Rows {
			out = append(out, r.ID)
		}
		return
	}
	// found by name in both languages, by number, by link, by person and by item
	for q, want := range map[string]int{"linken's sword": 3914, "Linkens Schwert": 3914, "3914": 3914, "https://www.wowhead.com/forever/quest=3914/linkens-sword": 3914, "torwa": 4289, "un'goro ash": 4502} {
		if l := ids(QuestAsk{Q: q}); !slices.Contains(l, want) {
			t.Errorf("%q does not find %d: %v", q, want, l)
		}
	}
	if l := ids(QuestAsk{Q: "linkens schwert"}); len(l) == 0 || l[0] != 3914 {
		t.Error("the exact title comes first:", l)
	}
	// "linken" must not find the "flinken"
	if l := ids(QuestAsk{Q: "linken"}); slices.Contains(l, 4768) {
		t.Error("found inside a word")
	}
	// what a character can do about it
	state := func(id int) QuestNow { return d.questNow(c, b.of[id]) }
	if n := state(3914); n.S != "later" || n.Why != "quest" || n.ID != 3913 {
		t.Error("Linken's Sword", n)
	}
	c.Done[3913] = true
	if n := state(3914); n.S != "ready" {
		t.Error("Linken's Sword after the quest before", n)
	}
	c.Log[3914] = true
	if n := state(3914); n.S != "log" {
		t.Error("in the log", n)
	}
	delete(c.Log, 3914)
	c.Level = 40
	if n := state(3914); n.S != "later" || n.Why != "level" || n.N != 47 {
		t.Error("too low", n)
	}
	c.Level = 60
	if n := state(6502); n.S != "off" || n.Why != "faction" {
		t.Error("Drakefire Amulet is for the Alliance", n)
	}
	if n := state(98404); n.S != "off" || n.Why != "class" {
		t.Error("a quest filed under the druid", n)
	}
	// leading here is not needed any more once the quest itself is under way
	c.Log[1062] = true
	if n := state(1061); n.S != "off" || n.Why != "passed" {
		t.Error("The Spirits of Stonetalon", n)
	}
	delete(c.Log, 1062)
	// every number on a tile is what the page of the zone shows
	l := d.questList(c, nil, QuestAsk{Max: 1})
	seen := map[string]bool{}
	for _, f := range l.Regs {
		seen[f.Group] = true
		z := d.questList(c, nil, QuestAsk{Reg: f.K, Max: 1000})
		n := 0
		for _, r := range z.Rows {
			if r.S != "closed" {
				n++
			}
		}
		if n != f.N || z.Count["ready"] != f.Ready || z.Cur == nil {
			t.Errorf("%s: tile says %d and %d, page %d and %d", f.Name.En, f.N, f.Ready, n, z.Count["ready"])
		}
		for _, p := range z.Pins {
			if p.X <= 0 || p.X >= 1000 || p.Y <= 0 || p.Y >= 1000 || len(p.Q) == 0 {
				t.Errorf("%s: pin %+v", f.Name.En, p)
			}
			for _, q := range p.Q {
				if !slices.ContainsFunc(z.Rows, func(r QuestRow) bool { return r.ID == q }) {
					t.Errorf("%s: a pin for quest %d that is not in the list", f.Name.En, q)
				}
			}
		}
	}
	for _, g := range []string{"zone", "city", "inst", "pvp", "class", "prof", "event"} {
		if !seen[g] {
			t.Error("no region of the kind", g)
		}
	}
	// a quest and the people it names know each other
	for _, e := range b.list {
		for _, s := range append(append([]string{}, e.starts...), e.ends...) {
			if !slices.ContainsFunc(b.by[s], func(r questRef) bool { return r.id == e.id }) {
				t.Fatalf("%s does not know quest %d", s, e.id)
			}
		}
	}
	for _, id := range []int{3914, 8923, 4502, 8193} {
		v := d.questView(c, nil, id, 0)
		if v == nil || len(v.Start) == 0 || len(v.Chain) == 0 {
			t.Error("quest page", id)
			continue
		}
		for _, w := range v.Start {
			k := map[string]string{"npc": "n", "object": "o", "item": "i"}[w.Kind] + fmt.Sprint(w.ID)
			if k[0] == 'i' {
				continue
			}
			if p := d.whoView(c, nil, k); p == nil || !slices.ContainsFunc(p.Quests, func(r QuestRow) bool { return r.ID == id }) {
				t.Errorf("the page of %s lacks quest %d", w.Name.En, id)
			}
		}
	}
	if q := d.itemQuests(c, 11116); len(q) != 1 || q[0].ID != 3884 || !slices.Contains(q[0].Role, "start") {
		t.Error("A Mangled Journal starts Williden's Journal", q)
	}
}

func TestWowheadWords(t *testing.T) {
	for in, want := range map[string]string{
		`{"name":"From Port to Port","tooltip":"<table><tr><td><b class=\"q\">From Port to Port</b></td></tr></table><table><tr><td><br />Deliver the Cask to Mardrack Greenwell.</td></tr></table>"}`:                                                                                                                                    "Deliver the Cask to Mardrack Greenwell.",
		`{"name":"A","tooltip":"<table><tr><td><table width=\"100%\"><tr><td><b class=\"q\">A</b></td><th><b class=\"q0\">Level 60</b></th></tr></table></td></tr></table><table><tr><td><br />Acquire 15 Samples &amp; more.<br /><br />Then rest.<br /><br /><span class=\"q\">Requirements:</span><br /> - X x 15</td></tr></table>"}`: "Acquire 15 Samples & more.\n\nThen rest.",
		`{"name":"B","tooltip":"<table><tr><td><b class=\"q\">B</b></td></tr></table><table><tr><td><br />[Not translated]</td></tr></table>"}`:                                                                                                                                                                                           "",
		`{"name":"C","tooltip":""}`: "",
	} {
		if s := questWord([]byte(in)); s != want {
			t.Errorf("got %q, want %q", s, want)
		}
	}
	f, ok := readFind([]byte(`{"name":"Aeonas the Vindicated","tooltip":"","map":{"zone":361,"coords":{"0":[[45,52],[44.6,52.35]]}},"completion_category":7}`))
	if !ok || f.N != "Aeonas the Vindicated" || f.A != 361 || !slices.Equal(f.C, []int{450, 520, 446, 524}) {
		t.Error(f, ok)
	}
	if f, ok := readFind([]byte(`{"name":"Elder Mossheart","map":{},"completion_category":7}`)); !ok || f.A != 0 || f.N != "Elder Mossheart" {
		t.Error(f, ok)
	}
	if f, ok := readFind([]byte(`{"name":"X","map":{"zone":1,"coords":[]}}`)); !ok || f.A != 0 {
		t.Error(f, ok)
	}
	if _, ok := readFind([]byte(`{"error":"Entity not found"}`)); ok {
		t.Error("an error is no answer")
	}
}

// somebody the data can not place is looked up once, shown on the map, and stays known after a restart
func TestSeek(t *testing.T) {
	calls := make(chan string, 99)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- r.URL.Path
		if strings.HasPrefix(r.URL.Path, "/npc/") {
			fmt.Fprint(w, `{"name":"Daewyn Songblade","map":{"zone":10,"coords":{"0":[[45,52]]}}}`)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	old, tip := nameBase, tipBase
	nameBase, tipBase = srv.URL+"/", srv.URL+"/tip/"
	defer func() { nameBase, tipBase = old, tip }()
	dir := t.TempDir()
	db, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	db.finds = loadFinds(dir)
	a := &App{dir: dir, db: db, offline: true, names: loadNames(dir)}
	look := func() *WhoView {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.db.lack = map[string]bool{}
		v := a.db.whoView(nil, nil, "n262465")
		a.seek(a.db.lack)
		a.db.lack = nil
		return v
	}
	if v := look(); v == nil || len(v.Zones) != 0 {
		t.Fatal("the data has a place now, the test needs somebody else")
	}
	for i := 0; i < 100; i++ {
		time.Sleep(20 * time.Millisecond)
		a.mu.Lock()
		busy := a.seeking
		a.mu.Unlock()
		if !busy {
			break
		}
	}
	if v := look(); len(v.Zones) != 1 || v.Zones[0].Area != 10 || !slices.Equal(v.Zones[0].Pins[0].Pts, []int{450, 520}) {
		t.Errorf("%+v", v.Zones)
	}
	n := len(calls)
	look()
	time.Sleep(100 * time.Millisecond)
	if n == 0 || len(calls) != n {
		t.Error("asked", n, "times, then", len(calls))
	}
	if f := loadFinds(dir)["n262465"]; f.A != 10 {
		t.Error("not kept", f)
	}
}
