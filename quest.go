package main

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

// The page of a quest: who gives it, what to do and where, who takes it, and where it stands in its chain.
// Places: Questie; texts: the game (via classic-db and Questie); pictures of creatures by the number of their model.

// QuestWho is a creature, a thing or an item that belongs to a step of a quest.
type QuestWho struct {
	Kind   string   `json:"kind"` // npc, object, item
	ID     int      `json:"id"`
	Name   Name     `json:"name"`
	Title  *Name    `json:"title,omitempty"`
	Role   string   `json:"role,omitempty"` // talk, vendor
	Look   int      `json:"look,omitempty"`
	Lo     int      `json:"lo,omitempty"`
	Hi     int      `json:"hi,omitempty"`
	Rank   int      `json:"rank,omitempty"`
	Chance float64  `json:"chance,omitempty"`
	Q      int      `json:"q,omitempty"`
	Slot   int      `json:"slot,omitempty"`
	Place  *Place   `json:"place,omitempty"`
	Inst   *Dungeon `json:"inst,omitempty"` // stands inside a dungeon
	spots  map[int][]int
}
type QuestObj struct {
	QuestWho
	N    int        `json:"n"`
	Have int        `json:"have"` // items in the bags
	From []QuestWho `json:"from,omitempty"`
}
type QProg struct {
	Have int    `json:"have"`
	Need int    `json:"need"`
	Text string `json:"text,omitempty"` // as the game says it, in the language of the client
}

// progress reads "3/10|Harvest Watcher slain: 3/10".
func progress(s string) QProg {
	n, text, _ := strings.Cut(s, "|")
	a, b, _ := strings.Cut(n, "/")
	text = strings.Trim(strings.Replace(text, n, "", 1), " :")
	return QProg{atoi(a), atoi(b), text}
}

type QuestPin struct {
	K    string `json:"k"` // start, do, end
	N    int    `json:"n"` // number of the objective
	Name Name   `json:"name"`
	Pts  []int  `json:"pts"`
}
type QuestZone struct {
	Area int        `json:"area"`
	Name Name       `json:"name"`
	Pins []QuestPin `json:"pins"`
}
type QuestView struct {
	ID      int         `json:"id"`
	Name    Name        `json:"name"`
	Level   int         `json:"level"`
	Min     int         `json:"min"`
	S       string      `json:"s"`
	Kind    string      `json:"kind,omitempty"`
	Text    *Name       `json:"text,omitempty"`
	Reqs    []Req       `json:"reqs"`
	Start   []QuestWho  `json:"start"`
	Objs    []QuestObj  `json:"objs"`
	Go      *Name       `json:"go,omitempty"` // a place to reach
	End     []QuestWho  `json:"end"`
	Zones   []QuestZone `json:"zones"`
	Insts   []Dungeon   `json:"insts"`
	Prog    []QProg     `json:"prog,omitempty"`
	Chain   []QStep     `json:"chain"`
	Now     int         `json:"now"`   // id of the step to do next
	After   int         `json:"after"` // how many of the chain come after this quest
	Next    []QStep     `json:"next"`  // several quests that open up
	Rewards []LootItem  `json:"rewards"`
	Choices []LootItem  `json:"choices"`
	Money   int         `json:"money,omitempty"`
	XP      int         `json:"xp,omitempty"`
	Unit    string      `json:"unit,omitempty"`
	Goal    int         `json:"goal,omitempty"`
}

// joinAfter: which quests a quest opens up.
func (d *DB) joinAfter() {
	d.after = map[int][]int{}
	for k, q := range d.q.Quests {
		id := atoi(k)
		for _, r := range append(append([]int{}, q.Requires...), q.RequiresAny...) {
			if !slices.Contains(d.after[r], id) {
				d.after[r] = append(d.after[r], id)
			}
		}
	}
	for _, l := range d.after {
		sort.Ints(l)
	}
}

// who gathers what is known about a creature or a thing.
func (d *DB) who(kind string, id int) (w QuestWho) {
	w = QuestWho{Kind: kind, ID: id}
	k := strconv.Itoa(id)
	if kind == "item" {
		w.Name = d.itemName(id)
		if g := d.g.Items[k]; g != nil {
			w.Q, w.Slot = g.Q, g.S
		} else {
			w.Q = 1
		}
		return
	}
	n, p, _ := d.thing(kind == "object", id)
	w.Name, w.Place = n, p
	var l []map[string]*farmNpc
	if kind == "object" {
		l = []map[string]*farmNpc{guide().Objects, d.farm.Objects}
	} else {
		l = []map[string]*farmNpc{guide().Npcs, d.farm.Npcs}
		w.Look = guide().Look[k]
	}
	for _, m := range l {
		f := m[k]
		if f == nil {
			continue
		}
		if w.Name.En == "" || w.Name.En == "?" || w.Name.De == w.Name.En && f.De != "" {
			w.Name = nm(f.N, f.De)
		}
		if w.Lo == 0 {
			w.Lo, w.Hi, w.Rank = f.Lo, f.Hi, f.R
		}
		if w.Title == nil && f.T != "" {
			t := nm(f.T, f.Td)
			w.Title = &t
		}
		if w.spots == nil {
			for z, pts := range f.S {
				a := atoi(z)
				if zoneParts[z] {
					if g := d.g.Zones[z]; g != nil {
						a = d.areas[g.M]
					}
				}
				if len(pts) > 2 && d.zoneName[a].En != "" {
					if w.spots == nil {
						w.spots = map[int][]int{}
					}
					w.spots[a] = append(w.spots[a], pts[1:]...)
				}
			}
		}
		m := f.I
		if p != nil && p.Inst != 0 {
			m = p.Inst
		}
		if w.Inst == nil && w.spots == nil && m != 0 {
			for _, in := range d.l.Instances {
				if in.Map == m {
					w.Inst = d.dungeonOf(in, -1)
					break
				}
			}
		}
	}
	if r, ok := d.npcInst[id]; ok && kind == "npc" && r.inst != nil {
		w.Inst, w.spots = d.dungeonOf(r.inst, r.boss), nil
		if w.Look == 0 && w.Inst.Boss != nil {
			w.Look = w.Inst.Boss.Look
		}
	}
	if w.spots == nil && p != nil && p.Area != 0 && p.X > 0 {
		w.spots = map[int][]int{p.Area: {int(p.X*10 + .5), int(p.Y*10 + .5)}}
	}
	if w.Place == nil && w.spots != nil { // the zone with most of them
		best := 0
		for _, a := range sortedKeys(w.spots) {
			if best == 0 || len(w.spots[a]) > len(w.spots[best]) {
				best = a
			}
		}
		w.Place = &Place{Zone: d.zoneName[best], Area: best}
		if s := w.spots[best]; len(s) == 2 {
			w.Place.X, w.Place.Y = float64(s[0])/10, float64(s[1])/10
		}
	}
	return
}

func (d *DB) whoRefs(l []string) []QuestWho {
	out := []QuestWho{}
	for _, s := range l {
		if len(s) < 2 || len(out) >= 4 {
			continue
		}
		if k := map[byte]string{'n': "npc", 'o': "object", 'i': "item"}[s[0]]; k != "" {
			out = append(out, d.who(k, atoi(s[1:])))
		}
	}
	return out
}

// getItem: who has an item that a quest asks for.
func (d *DB) getItem(id int, refs []string) []QuestWho {
	out := []QuestWho{}
	seen := map[string]bool{}
	add := func(w QuestWho) {
		if k := w.Kind + strconv.Itoa(w.ID); !seen[k] && len(out) < 6 && w.Name.En != "" {
			seen[k] = true
			out = append(out, w)
		}
	}
	ds := append([]drop(nil), d.drops[id]...)
	sort.SliceStable(ds, func(a, b int) bool { return ds[a].chance > ds[b].chance })
	for _, x := range ds {
		if x.id != 0 && (x.kind == "npc" || x.kind == "obj") {
			w := d.who(map[string]string{"npc": "npc", "obj": "object"}[x.kind], x.id)
			w.Chance = x.chance
			add(w)
		}
	}
	for _, w := range d.whoRefs(refs) {
		add(w)
	}
	if len(out) == 0 {
		for _, v := range d.vendors[id] {
			if v.npc != 0 {
				w := d.who("npc", v.npc)
				w.Role = "vendor"
				add(w)
			}
		}
	}
	return out
}

func (d *DB) questView(c *Char, r *Rater, id, goal int) *QuestView {
	q := d.q.Quests[strconv.Itoa(id)]
	if q == nil {
		return nil
	}
	info := guide().Quests[strconv.Itoa(id)]
	if info == nil {
		info = &gQuestInfo{}
	}
	step := d.questStep(c, id, q, false)
	v := &QuestView{ID: id, Name: step.Name, Level: q.Level, Min: q.Min, S: step.S, Kind: q.Kind, Money: q.Money, XP: q.XP, Objs: []QuestObj{}, Zones: []QuestZone{}, Insts: []Dungeon{},
		Next: []QStep{}, Rewards: []LootItem{}, Choices: []LootItem{}}
	if info.En != "" {
		t := nm(info.En, info.De)
		v.Text = &t
	}
	starts, ends, ob := q.Starts, q.Ends, q.Objectives
	if len(starts) == 0 {
		starts = info.Start
	}
	if len(ends) == 0 {
		ends = info.End
	}
	if len(ob) == 0 {
		ob = info.Ob
	}
	v.Start, v.End = d.whoRefs(starts), d.whoRefs(ends)
	for _, o := range ob {
		if len(o) < 2 {
			continue
		}
		kind := map[string]string{"item": "item", "npc": "npc", "talk": "npc", "object": "object"}[str(o[0])]
		if kind == "" {
			continue
		}
		x := QuestObj{QuestWho: d.who(kind, anyInt(o[1])), N: 1}
		if len(o) > 2 && anyInt(o[2]) > 0 {
			x.N = anyInt(o[2])
		}
		if str(o[0]) == "talk" {
			x.Role = "talk"
		}
		if kind == "item" {
			x.From = d.getItem(x.ID, info.From[strconv.Itoa(x.ID)])
			if c != nil {
				x.Have = c.Count[x.ID]
			}
		}
		v.Objs = append(v.Objs, x)
	}
	if info.Go != nil {
		n := nm(info.Go.N, "")
		v.Go = &n
	}
	// a creature far below the quest is a slip of the data, unless there is nobody else
	for i := range v.Objs {
		o := &v.Objs[i]
		if l := slices.DeleteFunc(slices.Clone(o.From), func(w QuestWho) bool { return w.Hi > 0 && q.Level-w.Hi > 20 }); len(l) > 0 {
			o.From = l
		}
	}
	// whoever has no known place stands in the dungeon of the quest
	if len(q.Instances) > 0 {
		if n := d.instName(q.Instances[0]); n != nil {
			at := func(l []QuestWho) {
				for i := range l {
					if l[i].Place == nil && l[i].Kind != "item" {
						l[i].Place = &Place{Zone: *n, Inst: q.Instances[0]}
					}
				}
			}
			at(v.Start)
			at(v.End)
			for i := range v.Objs {
				at(v.Objs[i].From)
				if o := &v.Objs[i]; o.Place == nil && o.Kind != "item" {
					o.Place = &Place{Zone: *n, Inst: q.Instances[0]}
				}
			}
		}
	}
	// what lies where
	zones := map[int]*QuestZone{}
	pin := func(k string, n int, w QuestWho) {
		for a, pts := range w.spots {
			if zones[a] == nil {
				zones[a] = &QuestZone{Area: a, Name: d.zoneName[a]}
			}
			zones[a].Pins = append(zones[a].Pins, QuestPin{k, n, w.Name, pts})
		}
		if w.Inst != nil && !slices.ContainsFunc(v.Insts, func(x Dungeon) bool { return x.Inst == w.Inst.Inst }) {
			x := *w.Inst
			x.Boss = nil
			v.Insts = append(v.Insts, x)
		}
	}
	for _, w := range v.Start {
		pin("start", 0, w)
	}
	for i, o := range v.Objs {
		pin("do", i+1, o.QuestWho)
		for _, w := range o.From {
			pin("do", i+1, w)
		}
	}
	if info.Go != nil {
		w := QuestWho{Name: *v.Go, spots: map[int][]int{}}
		for z, pts := range info.Go.S {
			if a := atoi(z); len(pts) > 2 && d.zoneName[a].En != "" {
				w.spots[a] = pts[1:]
			}
		}
		pin("do", len(v.Objs)+1, w)
	}
	for _, w := range v.End {
		pin("end", 0, w)
	}
	if len(v.Insts) == 0 && q.Kind != "" {
		for _, in := range d.l.Instances {
			if slices.Contains(q.Instances, in.Map) {
				v.Insts = append(v.Insts, *d.dungeonOf(in, -1))
				break
			}
		}
	}
	want := map[bool]string{true: "do", false: "start"}[v.S == "log"]
	for _, a := range sortedKeys(zones) {
		sort.SliceStable(zones[a].Pins, func(i, j int) bool { // on the map the ones that matter most lie on top
			o := func(p QuestPin) int {
				return strings.Index(map[bool]string{true: "start do end", false: "do end start"}[v.S == "log"], p.K)
			}
			return o(zones[a].Pins[i]) < o(zones[a].Pins[j])
		})
		v.Zones = append(v.Zones, *zones[a])
	}
	has := func(z QuestZone, k string) int {
		n := 0
		for _, p := range z.Pins {
			if p.K == k {
				n += len(p.Pts)
			}
		}
		return n
	}
	sort.SliceStable(v.Zones, func(i, j int) bool { // first the map for what comes next
		a, b := v.Zones[i], v.Zones[j]
		if x, y := has(a, want), has(b, want); x != y {
			return x > y
		}
		return has(a, "do")+has(a, "end") > has(b, "do")+has(b, "end")
	})
	if len(v.Zones) > 6 {
		v.Zones = v.Zones[:6]
	}
	// its place in the chain: the one of the goal if it is part of it, else as far as it goes on without a fork
	v.Chain = nil
	if goal != 0 && goal != id {
		if l := d.chain(c, goal); slices.ContainsFunc(l, func(s QStep) bool { return s.ID == id }) {
			v.Chain, v.Goal = l, goal
		}
	}
	if v.Chain == nil {
		v.Chain = d.chain(c, id)
		for at := id; len(v.Chain) < 40; {
			l := d.following(c, at)
			if len(l) != 1 || slices.ContainsFunc(v.Chain, func(s QStep) bool { return s.ID == l[0] }) {
				if len(l) > 1 {
					for _, n := range l {
						v.Next = append(v.Next, d.questStep(c, n, d.q.Quests[strconv.Itoa(n)], false))
					}
				}
				break
			}
			at = l[0]
			v.Chain = append(v.Chain, d.questStep(c, at, d.q.Quests[strconv.Itoa(at)], false))
		}
	}
	if i := slices.IndexFunc(v.Chain, func(s QStep) bool { return s.ID == id }); i >= 0 {
		v.After = len(v.Chain) - 1 - i
	}
	for _, s := range v.Chain {
		if s.S == "log" || s.S == "open" && v.Now == 0 {
			v.Now = s.ID
			if s.S == "log" {
				break
			}
		}
	}
	for i := range v.Chain { // the page shows places only for the quest itself
		s := &v.Chain[i]
		s.Objs = nil
		if len(s.Start) > 1 {
			s.Start = s.Start[:1]
		}
		s.End = nil
	}
	for i := range v.Next {
		v.Next[i].Objs, v.Next[i].End = nil, nil
	}
	v.Reqs = d.questReqs(c, []QStep{step})
	if v.Reqs == nil {
		v.Reqs = []Req{}
	}
	if r != nil {
		v.Unit = r.Unit
	}
	for i, l := range [][][]int{q.Rewards, q.Choices} {
		for _, x := range l {
			if it, _ := d.lootItem(r, c, x[0], 0); it.ID != 0 {
				if i == 0 {
					v.Rewards = append(v.Rewards, it)
				} else {
					v.Choices = append(v.Choices, it)
				}
			}
		}
	}
	if c != nil && v.S == "log" {
		v.Prog = c.Prog[id]
	}
	return v
}

// following lists what a quest opens up for this character.
func (d *DB) following(c *Char, id int) (out []int) {
	for _, n := range d.after[id] {
		if q := d.q.Quests[strconv.Itoa(n)]; q != nil && d.questOK(c, q) == "" {
			out = append(out, n)
		}
	}
	return
}
