package main

import (
	"cmp"
	"math"
	"regexp"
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
	Have int        `json:"have"`           // items in the bags
	Note bool       `json:"note,omitempty"` // the game only counts here, the name is not somebody to meet
	From []QuestWho `json:"from,omitempty"`
	More int        `json:"more,omitempty"` // sources that are not listed
}

// QuestBranch is a quest that opens up, with what follows it: in a line as long as there is only one, then again branches.
type QuestBranch struct {
	Run  []QStep       `json:"run"`
	Next []QuestBranch `json:"next,omitempty"`
}
type RepGain struct {
	Name Name `json:"name"`
	N    int  `json:"n"`
	Cap  int  `json:"cap,omitempty"` // no more from this standing on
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
	ID      int           `json:"id"`
	Name    Name          `json:"name"`
	Level   int           `json:"level"`
	Min     int           `json:"min"`
	S       string        `json:"s"`
	Kind    string        `json:"kind,omitempty"`
	Text    *Name         `json:"text,omitempty"`
	Reqs    []Req         `json:"reqs"`
	Start   []QuestWho    `json:"start"`
	Objs    []QuestObj    `json:"objs"`
	Go      *Name         `json:"go,omitempty"` // a place to reach
	End     []QuestWho    `json:"end"`
	Zones   []QuestZone   `json:"zones"`
	Insts   []Dungeon     `json:"insts"`
	Prog    []QProg       `json:"prog,omitempty"`
	Chain   []QStep       `json:"chain"`
	Now     int           `json:"now"`   // id of the step to do next
	After   int           `json:"after"` // how many of the chain come after this quest
	Next    []QuestBranch `json:"next"`  // several quests that open up
	Rewards []LootItem    `json:"rewards"`
	Choices []LootItem    `json:"choices"`
	Money   int           `json:"money,omitempty"`
	XP      int           `json:"xp,omitempty"`
	Unit    string        `json:"unit,omitempty"`
	Goal    int           `json:"goal,omitempty"`

	Can     QuestNow   `json:"can"` // what the character can do about it
	Side    int        `json:"side,omitempty"`
	Classes []int      `json:"classes,omitempty"`
	Races   []int      `json:"races,omitempty"`
	Again   string     `json:"again,omitempty"` // yes, weekly
	Reg     string     `json:"reg,omitempty"`
	Zone    *Name      `json:"zone,omitempty"`
	Give    *QuestWho  `json:"give,omitempty"`
	Need    []QuestObj `json:"need,omitempty"`
	Rep     []RepGain  `json:"rep,omitempty"`
	Spells  []int      `json:"spells,omitempty"`
	Cost    int        `json:"cost,omitempty"`
	Before  []QStep    `json:"before,omitempty"` // all of them have to be done
	Any     []QStep    `json:"any,omitempty"`    // one of them has to be done
	Hint    []QStep    `json:"hint,omitempty"`   // quests that only point here
	Not     []QStep    `json:"not,omitempty"`    // quests it rules out
	With    []QStep    `json:"with,omitempty"`   // the quest it is a part of and those that belong together
}

// joinAfter: which quests a quest opens up.
func (d *DB) joinAfter() {
	d.after, d.leads = map[int][]int{}, map[int][]int{}
	for k, q := range d.q.Quests {
		id := atoi(k)
		if c := map[int]int{61: 9, 81: 1, 82: 7, 141: 2, 161: 8, 162: 4, 261: 3, 262: 5, 263: 11}[q.Category]; c != 0 && q.Classes == 0 {
			q.Classes = 1 << (c - 1) // filed under a class: only for it
		}
		for _, r := range q.LeadsIn {
			d.leads[r] = append(d.leads[r], id)
		}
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
		if w.Name.blank() || w.Name.De == w.Name.En && f.De != "" {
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
	d.lookUp(map[bool]string{true: "o", false: "n"}[kind == "object"]+k, &w)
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
		if len(s) < 2 || len(out) >= 12 {
			continue
		}
		if k := map[byte]string{'n': "npc", 'o': "object", 'i': "item"}[s[0]]; k != "" {
			w := d.who(k, atoi(s[1:]))
			// Forever has some people twice, with an old and a new number
			if i := slices.IndexFunc(out, func(x QuestWho) bool { return k != "item" && x.same(&w) }); i < 0 {
				out = append(out, w)
			} else if out[i].Look == 0 && w.Look != 0 {
				out[i] = w
			}
		}
	}
	return out
}

var (
	inner = regexp.MustCompile(`(?i)credit|invisible|^trigger |^\[`)
	plain = regexp.MustCompile(`^\[DNT\] Kill Credit: ([^\[\]]+)`)
)

// counter: for many objectives the game has invisible creatures that only count. Some carry a name that helps.
func counter(n Name) (Name, bool) {
	if !n.blank() && !inner.MatchString(n.En) {
		return n, false
	}
	if m := plain.FindStringSubmatch(n.En); m != nil {
		return nm(strings.TrimSpace(m[1]), ""), true
	}
	if s := strings.TrimSuffix(n.En, " Kill Credit"); s != n.En {
		return nm(s, ""), true
	}
	return Name{}, true
}

func (w *QuestWho) same(x *QuestWho) bool {
	return w.Kind == x.Kind && w.Name.En == x.Name.En && w.Place != nil && x.Place != nil && w.Place.Area == x.Place.Area && w.Place.Inst == x.Place.Inst &&
		w.Place.X != 0 && math.Abs(w.Place.X-x.Place.X) < 1.5 && math.Abs(w.Place.Y-x.Place.Y) < 1.5
}

// getItem: who has an item that a quest asks for, and how many more there are.
func (d *DB) getItem(id, level int, refs []string) ([]QuestWho, int) {
	const most = 16
	out := []QuestWho{}
	chance := map[string]float64{}
	for _, x := range d.drops[id] {
		k := map[string]string{"npc": "n", "obj": "o"}[x.kind] + strconv.Itoa(x.id)
		chance[k] = max(chance[k], x.chance)
	}
	all := d.sources(id, refs)
	if l := slices.DeleteFunc(slices.Clone(all), func(s string) bool { return !d.fits(s, level) }); len(l) > 0 {
		all = l
	}
	n := 0
	for _, s := range all {
		w := d.who(map[byte]string{'n': "npc", 'o': "object"}[s[0]], atoi(s[1:]))
		if w.Name.blank() {
			continue
		}
		if n++; len(out) < most {
			w.Chance = chance[s]
			out = append(out, w)
		}
	}
	if len(out) == 0 {
		seen := map[int]bool{}
		for _, v := range d.vendors[id] {
			if v.npc != 0 && !seen[v.npc] {
				seen[v.npc] = true
				w := d.who("npc", v.npc)
				if w.Role = "vendor"; w.Name.blank() {
					continue
				}
				if n++; len(out) < most {
					out = append(out, w)
				}
			}
		}
	}
	return out, n - len(out)
}

func (d *DB) questView(c *Char, r *Rater, id, goal int) *QuestView {
	b := d.book()
	e := b.of[id]
	if e == nil {
		return nil
	}
	q, info := e.q, e.info
	step := d.questStep(c, id, q, false)
	v := &QuestView{ID: id, Name: step.Name, Level: q.Level, Min: q.Min, S: step.S, Kind: q.Kind, Money: q.Money, XP: q.XP, Objs: []QuestObj{}, Zones: []QuestZone{}, Insts: []Dungeon{},
		Next: []QuestBranch{}, Rewards: []LootItem{}, Choices: []LootItem{}}
	if info.En != "" {
		t := nm(info.En, info.De)
		v.Text = &t
	}
	v.Start, v.End = d.whoRefs(e.starts), d.whoRefs(e.ends)
	for _, o := range e.ob {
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
		if kind == "npc" || kind == "object" {
			if n, inner := counter(x.Name); inner {
				x.QuestWho, x.Note = QuestWho{Kind: kind, ID: x.ID, Name: n}, true
			}
		}
		if kind == "item" {
			x.From, x.More = d.getItem(x.ID, q.Level, info.From[strconv.Itoa(x.ID)])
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
	for _, it := range info.Need {
		x := QuestObj{QuestWho: d.who("item", it), N: 1}
		if slices.ContainsFunc(v.Objs, func(o QuestObj) bool { return o.Kind == "item" && o.ID == it }) || x.Name.blank() {
			continue
		}
		x.From, x.More = d.getItem(it, q.Level, info.From[strconv.Itoa(it)])
		if c != nil {
			x.Have = c.Count[it]
		}
		v.Need = append(v.Need, x)
	}
	if info.Give != 0 {
		if w := d.who("item", info.Give); !w.Name.blank() {
			v.Give = &w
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
		for _, w := range o.From[:min(8, len(o.From))] { // more would only hide the map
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
					seen := map[int]bool{}
					for _, s := range v.Chain {
						seen[s.ID] = true
					}
					v.Next = d.branches(c, l, seen, 0)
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
	more := func(l []int) (out []QStep) {
		for _, n := range l {
			if x := d.q.Quests[strconv.Itoa(n)]; x != nil && n != id && len(out) < 12 {
				out = append(out, d.short(c, n))
			}
		}
		return
	}
	ok := func(l []int) []int {
		return slices.DeleteFunc(slices.Clone(l), func(n int) bool { x := d.q.Quests[strconv.Itoa(n)]; return x == nil || d.questOK(c, x) != "" })
	}
	v.Before, v.Any, v.Hint, v.Not = more(ok(q.Requires)), more(ok(q.RequiresAny)), more(ok(q.LeadsIn)), more(ok(info.Ex))
	if info.Par != 0 {
		v.With = more([]int{info.Par})
	}
	v.With = append(v.With, more(ok(info.Grp))...)
	v.Can = d.questNow(c, e)
	if v.Can.Name == nil && v.Can.ID != 0 {
		n := d.questName(v.Can.ID)
		v.Can.Name = &n
	}
	v.Side, v.Races, v.Reg, v.Spells, v.Cost = q.Side, q.Races, e.own, q.Spells, q.Cost
	for i := 1; i <= 11; i++ {
		if q.Classes&(1<<(i-1)) != 0 {
			v.Classes = append(v.Classes, i)
		}
	}
	if q.Repeatable {
		v.Again = cmp.Or(q.Reset, "yes")
	}
	if g := b.regs[e.own]; g != nil {
		v.Zone = &g.Name
	}
	if f := d.f.Quests[strconv.Itoa(id)]; f != nil {
		for _, x := range f.Reputation {
			if len(x) == 2 && x[1] != 0 {
				g := RepGain{Name: *d.factionName(x[0]), N: x[1]}
				for _, y := range f.Caps {
					if len(y) == 2 && y[0] == x[0] && y[1] < 8 {
						g.Cap = y[1]
					}
				}
				v.Rep = append(v.Rep, g)
			}
		}
	}
	v.Reqs = d.questReqs(c, []QStep{step})
	if m := info.Rmin; len(m) == 2 && !slices.ContainsFunc(v.Reqs, func(x Req) bool { return x.K == "rep" }) {
		v.Reqs = append(v.Reqs, d.repReq(c, m[0], standingAt(m[1])))
	}
	if m := info.Sk; len(m) == 2 && !slices.ContainsFunc(v.Reqs, func(x Req) bool { return x.K == "skill" }) {
		v.Reqs = append(v.Reqs, d.skillReq(c, m[0], m[1]))
	}
	if v.Reqs == nil {
		v.Reqs = []Req{}
	}
	if r != nil {
		v.Unit = r.Unit
	}
	for i, l := range [][][]int{q.Rewards, q.Choices} {
		for _, x := range l {
			it, _ := d.lootItem(r, c, x[0], 0)
			if it.ID == 0 {
				it = d.sideItem(c, x[0], 0)
			}
			if it.ID != 0 {
				if len(x) > 1 && x[1] > 1 {
					it.N = x[1]
				}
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

// short is a quest with nothing but its name, level and state.
func (d *DB) short(c *Char, id int) QStep {
	s := d.questStep(c, id, d.q.Quests[strconv.Itoa(id)], false)
	s.Objs, s.End = nil, nil
	if len(s.Start) > 1 {
		s.Start = s.Start[:1]
	}
	return s
}

// branches follows several quests that open up at once. Every quest is named once.
func (d *DB) branches(c *Char, l []int, seen map[int]bool, depth int) (out []QuestBranch) {
	l = slices.DeleteFunc(slices.Clone(l), func(n int) bool { return seen[n] })
	sort.SliceStable(l, func(i, j int) bool { // what is done or under way comes first
		o := func(n int) int { return map[bool]int{false: 1}[c != nil && (c.Done[n] || c.Log[n])] }
		return o(l[i]) < o(l[j])
	})
	named := map[string]bool{}
	l = slices.DeleteFunc(l, func(n int) bool { // the same quest once for every kind of armor
		seen[n] = true
		k := d.q.Quests[strconv.Itoa(n)].Title
		if named[k] {
			return true
		}
		named[k] = true
		return false
	})
	for _, n := range l {
		b := QuestBranch{Run: []QStep{d.short(c, n)}}
		for at := n; len(seen) < 80 && depth < 4; {
			next := slices.DeleteFunc(d.following(c, at), func(n int) bool { return seen[n] })
			if len(next) != 1 {
				b.Next = d.branches(c, next, seen, depth+1)
				break
			}
			at = next[0]
			seen[at] = true
			b.Run = append(b.Run, d.short(c, at))
		}
		out = append(out, b)
	}
	return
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
