package main

import (
	"cmp"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The quest book: every quest of Forever, found by name, place, person, item and kind, with what the character can do now.
// People, things and items are named by a letter and their number, as in the data: n3057, o2076, i12345.

type questRef struct {
	id   int
	role string // start, end, do, from, need, give, get
}
type whoDrop struct {
	item   int
	chance float64
}
type questEntry struct {
	id           int
	q            *fQuest
	info         *gQuestInfo
	starts, ends []string
	ob           [][]any
	own          string   // the region the quest is filed under
	regs         []string // all regions it belongs to: filed there, starts there, leads into that dungeon
	title        [2]string
	links        []string // everybody and everything it names
}

// questRegion is a zone (z17), a dungeon (i230) or a group such as a class or a profession (c141).
type questRegion struct {
	K     string `json:"k"`
	Name  Name   `json:"name"`
	Group string `json:"group"` // zone, city, inst, pvp, class, prof, event
	Area  int    `json:"area,omitempty"`
	Lo    int    `json:"lo,omitempty"` // most quests lie in between
	Hi    int    `json:"hi,omitempty"`
	Inst  string `json:"inst,omitempty"` // key of the instance, the first wing if there are several
	fold  string
}
type questBook struct {
	list  []*questEntry
	of    map[int]*questEntry
	by    map[string][]questRef
	regs  map[string]*questRegion
	fold  map[string]string // everybody the data knows
	drops map[string][]whoDrop
	sells map[string][]int
}

var noInfo = &gQuestInfo{}

// book is made when it is first needed, and again after new names have come in.
func (d *DB) book() *questBook {
	if d.qbook != nil {
		return d.qbook
	}
	miss, lack := d.miss, d.lack // what is only looked through is not on the screen
	d.miss, d.lack = nil, nil
	defer func() { d.miss, d.lack = miss, lack }()
	b := &questBook{of: map[int]*questEntry{}, by: map[string][]questRef{}, regs: map[string]*questRegion{}, fold: map[string]string{}, drops: map[string][]whoDrop{}, sells: map[string][]int{}}
	name := foldName
	area := map[string][]int{} // where somebody stands
	at := func(key string) []int {
		l, ok := area[key]
		if !ok && len(key) > 1 && key[0] != 'i' {
			l = sortedKeys(d.who(map[byte]string{'n': "npc", 'o': "object"}[key[0]], atoi(key[1:])).spots)
			area[key] = l
		}
		return l
	}
	levels := map[string][]int{}
	for k, q := range d.q.Quests {
		e := &questEntry{id: atoi(k), q: q, info: guide().Quests[k], starts: q.Starts, ends: q.Ends, ob: q.Objectives}
		if e.info == nil {
			e.info = noInfo
		}
		if len(e.starts) == 0 {
			e.starts = e.info.Start
		}
		if len(e.ends) == 0 {
			e.ends = e.info.End
		}
		if len(e.ob) == 0 {
			e.ob = e.info.Ob
		}
		n := d.questName(e.id)
		e.title = [2]string{fold(n.En), fold(n.De)}
		// where it belongs
		reg := func(r string) {
			if r != "" && !slices.Contains(e.regs, r) {
				e.regs = append(e.regs, r)
			}
		}
		for _, m := range q.Instances {
			if n := d.instName(m); n != nil {
				r := "i" + strconv.Itoa(m)
				if b.regs[r] == nil {
					b.regs[r] = &questRegion{K: r, Name: *n, Group: "inst"}
				}
				reg(r)
			}
		}
		switch r := d.regionOf(b, q.Zone, len(q.Instances) > 0); {
		case r != "":
			e.own = r
			reg(r)
		case q.Category != 0:
			e.own = d.categoryOf(b, q.Category)
			reg(e.own)
		case len(e.regs) > 0:
			e.own = e.regs[0]
		}
		for _, s := range e.starts {
			if l := at(s); len(l) < 5 { // somebody met in half the world belongs nowhere
				for _, a := range l {
					reg(d.regionOf(b, a, false))
				}
			}
		}
		if e.own == "" && len(e.regs) > 0 {
			e.own = e.regs[0]
		}
		if e.own != "" && q.Level > 0 && q.Kind == "" {
			levels[e.own] = append(levels[e.own], q.Level)
		}
		// who and what has to do with it
		seen := map[questRef]map[string]bool{}
		link := func(key, role string, named bool) {
			r := questRef{e.id, role}
			if len(key) < 2 || seen[r][key] {
				return
			}
			if seen[r] == nil {
				seen[r] = map[string]bool{}
			}
			seen[r][key] = true
			b.by[key] = append(b.by[key], r)
			if named && !slices.Contains(e.links, key) {
				e.links = append(e.links, key)
			}
		}
		for _, s := range e.starts {
			link(s, "start", true)
		}
		for _, s := range e.ends {
			link(s, "end", true)
		}
		item := func(it int, role string) {
			link("i"+strconv.Itoa(it), role, true)
			for _, s := range d.sources(it, e.info.From[strconv.Itoa(it)]) {
				if d.fits(s, q.Level) {
					link(s, "from", false)
				}
			}
		}
		for _, o := range e.ob {
			if len(o) < 2 {
				continue
			}
			switch id := anyInt(o[1]); str(o[0]) {
			case "npc", "talk":
				link("n"+strconv.Itoa(id), "do", true)
			case "object":
				link("o"+strconv.Itoa(id), "do", true)
			case "item":
				item(id, "do")
			}
		}
		for _, it := range e.info.Need {
			item(it, "need")
		}
		if e.info.Give != 0 {
			link("i"+strconv.Itoa(e.info.Give), "give", true)
		}
		for _, x := range slices.Concat(q.Rewards, q.Choices) {
			if len(x) > 0 {
				link("i"+strconv.Itoa(x[0]), "get", true)
			}
		}
		b.list = append(b.list, e)
		b.of[e.id] = e
	}
	sort.Slice(b.list, func(i, j int) bool { return b.list[i].id < b.list[j].id })
	for _, l := range b.by {
		sort.Slice(l, func(i, j int) bool { return l[i].id < l[j].id })
	}
	// a corner without a map and with next to nothing in it is no region of its own
	size := map[string]int{}
	for _, e := range b.list {
		for _, r := range e.regs {
			size[r]++
		}
	}
	for r, x := range b.regs {
		if x.Group == "zone" && x.Area == 0 && size[r] < 5 {
			delete(b.regs, r)
		}
	}
	for _, e := range b.list {
		e.regs = slices.DeleteFunc(e.regs, func(r string) bool { return b.regs[r] == nil })
		if b.regs[e.own] == nil {
			if e.own = ""; len(e.regs) > 0 {
				e.own = e.regs[0]
			}
		}
	}
	for r, x := range b.regs {
		x.fold = name(x.Name)
		if l := levels[r]; len(l) > 0 { // the few that lead far away or come back at 60 would blur it
			sort.Ints(l)
			x.Lo, x.Hi = l[len(l)/10], l[len(l)*3/4]
		}
		if x.Group == "inst" {
			x.Lo, x.Hi = 0, 0
			for _, in := range d.l.Instances {
				if "i"+strconv.Itoa(in.Map) == r {
					g := d.dungeonOf(in, -1)
					if x.Inst == "" {
						x.Inst = g.Inst
					}
					if x.Lo == 0 || g.Min < x.Lo {
						x.Lo = g.Min
					}
					x.Hi = max(x.Hi, g.Max)
				}
			}
		}
	}
	// everybody with a name
	for _, m := range []map[string]*farmNpc{guide().Npcs, d.farm.Npcs} {
		for k := range m {
			b.fold["n"+k] = ""
		}
	}
	for _, m := range []map[string]*farmNpc{guide().Objects, d.farm.Objects} {
		for k := range m {
			b.fold["o"+k] = ""
		}
	}
	for _, m := range []map[string]*fThing{d.q.Npcs, d.l.Creatures, d.f.Npcs} {
		for k := range m {
			b.fold["n"+k] = ""
		}
	}
	for k := range d.g.Npcs {
		b.fold["n"+k] = ""
	}
	for k := range d.q.Objects {
		b.fold["o"+k] = ""
	}
	for k := range b.by {
		b.fold[k] = ""
	}
	for k := range b.fold {
		n := Name{}
		if k[0] == 'i' {
			n = d.itemName(atoi(k[1:]))
		} else {
			n = d.whoName(k)
		}
		if n.blank() {
			delete(b.fold, k)
			continue
		}
		b.fold[k] = name(n)
	}
	// what somebody drops and sells
	for it, l := range d.drops {
		for _, x := range l {
			if x.id != 0 && (x.kind == "npc" || x.kind == "obj") && x.closed == nil {
				k := map[string]string{"npc": "n", "obj": "o"}[x.kind] + strconv.Itoa(x.id)
				b.drops[k] = append(b.drops[k], whoDrop{it, x.chance})
			}
		}
	}
	for it, l := range d.vendors {
		for _, v := range l {
			if k := "n" + strconv.Itoa(v.npc); v.npc != 0 && !slices.Contains(b.sells[k], it) {
				b.sells[k] = append(b.sells[k], it)
			}
		}
	}
	d.qbook = b
	return b
}

func foldName(n Name) string {
	if n.En == n.De {
		return fold(n.En)
	}
	return fold(n.En + "\n" + n.De)
}

// rename takes a name in that has just been looked up.
func (b *questBook) rename(kind string, id int, n Name) {
	switch kind {
	case "quest":
		if e := b.of[id]; e != nil {
			e.title = [2]string{fold(n.En), fold(n.De)}
		}
	default:
		if k := kind[:1] + strconv.Itoa(id); b.fold[k] != "" {
			b.fold[k] = foldName(n)
		}
	}
}

// begins tells whether every word stands at the beginning of a word of s: "linken" is not meant to find "flinken".
func begins(s string, words []string) bool {
	for _, w := range words {
		ok := false
		for at := 0; !ok; {
			i := strings.Index(s[at:], w)
			if i < 0 {
				return false
			}
			i += at
			r, _ := utf8.DecodeLastRuneInString(s[:i])
			ok = i == 0 || !unicode.IsLetter(r) && !unicode.IsDigit(r)
			at = i + len(w)
		}
	}
	return true
}

// regionOf: parts of a zone and places inside it count as the zone. A dungeon goes by its instance.
func (d *DB) regionOf(b *questBook, area int, inst bool) string {
	for range 4 {
		if area == 0 {
			return ""
		}
		k := strconv.Itoa(area)
		if g := d.g.Zones[k]; g != nil && g.M != 0 && d.areas[g.M] != 0 {
			area = d.areas[g.M]
			k = strconv.Itoa(area)
		}
		t := d.q.Zones[k]
		if d.zoneName[area].En == "" && t != nil && t.Parent != 0 {
			area = t.Parent
			continue
		}
		n := d.zoneName[area]
		if n.En == "" {
			if inst || t == nil {
				return ""
			}
			n = nm(t.Name, t.Names["deDE"])
			for a, z := range d.zoneName { // the data has some zones twice
				if z.En == n.En && !zoneParts[strconv.Itoa(a)] {
					area, n = a, z
				}
			}
		}
		r := "z" + strconv.Itoa(area)
		if b.regs[r] == nil {
			x := &questRegion{K: r, Name: n, Group: "zone"}
			if d.zoneName[area].En != "" {
				x.Area = area
			}
			switch area {
			case 1519, 1537, 1657, 1637, 1638, 1497:
				x.Group = "city"
			case 2597, 3358, 3277:
				x.Group = "pvp"
			case 16941: // orders of the craftsmen
				x.Group = "prof"
			}
			b.regs[r] = x
		}
		return r
	}
	return ""
}

func (d *DB) categoryOf(b *questBook, c int) string {
	r := "c" + strconv.Itoa(c)
	t := d.q.Categories[strconv.Itoa(c)]
	if t == nil {
		return ""
	}
	if b.regs[r] == nil {
		g := "event"
		switch c {
		case 61, 81, 82, 141, 161, 162, 261, 262, 263:
			g = "class"
		case 24, 101, 121, 181, 182, 201, 264, 304, 324, 666:
			g = "prof"
		}
		b.regs[r] = &questRegion{K: r, Name: nm(t.Name, t.Names["deDE"]), Group: g}
	}
	return r
}

// whoName is the name alone, without places and pictures.
func (d *DB) whoName(key string) Name {
	id := atoi(key[1:])
	n, _, _ := d.thing(key[0] == 'o', id)
	l := []map[string]*farmNpc{guide().Npcs, d.farm.Npcs}
	if key[0] == 'o' {
		l = []map[string]*farmNpc{guide().Objects, d.farm.Objects}
	}
	for _, m := range l {
		if f := m[key[1:]]; f != nil && (n.blank() || n.De == n.En && f.De != "") {
			n = nm(f.N, f.De)
		}
	}
	return n
}

// sources: who has an item, the best chance first, then those named without one.
func (d *DB) sources(item int, refs []string) (out []string) {
	ds := append([]drop(nil), d.drops[item]...)
	sort.SliceStable(ds, func(a, b int) bool { return ds[a].chance > ds[b].chance })
	for _, x := range ds {
		if x.id != 0 && (x.kind == "npc" || x.kind == "obj") {
			out = append(out, map[string]string{"npc": "n", "obj": "o"}[x.kind]+strconv.Itoa(x.id))
		}
	}
	for _, r := range refs {
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return
}

// fits: a creature far below the quest is a slip of the data.
func (d *DB) fits(key string, level int) bool {
	if key[0] != 'n' {
		return true
	}
	for _, m := range []map[string]*farmNpc{guide().Npcs, d.farm.Npcs} {
		if f := m[key[1:]]; f != nil && f.Hi > 0 {
			return level-f.Hi <= 20
		}
	}
	return true
}

// QuestNow is what a character can do about a quest: log, done, ready, later, off (never), closed (not in Forever yet),
// event (only when it is on), or open if nothing is known about the character.
type QuestNow struct {
	S    string `json:"s"`
	Why  string `json:"why,omitempty"` // level, quest, with, skill, rep, norep; faction, class, race, other, passed
	N    int    `json:"whyN,omitempty"`
	ID   int    `json:"whyId,omitempty"`
	Name *Name  `json:"whyName,omitempty"`
}

func (d *DB) questNow(c *Char, e *questEntry) QuestNow {
	if c == nil || !c.HasQuests {
		if n := d.gone[e.id]; n != nil {
			return QuestNow{S: "closed", Name: n}
		}
		return QuestNow{S: "open"}
	}
	if c.Log[e.id] {
		return QuestNow{S: "log"}
	}
	if c.Done[e.id] && !e.q.Repeatable {
		return QuestNow{S: "done"}
	}
	if w := d.questOK(c, e.q); w != "" {
		return QuestNow{S: "off", Why: w}
	}
	if n := d.gone[e.id]; n != nil {
		return QuestNow{S: "closed", Name: n}
	}
	for _, x := range e.info.Ex {
		if c.Done[x] || c.Log[x] {
			return QuestNow{S: "off", Why: "other", ID: x}
		}
	}
	for _, x := range d.leads[e.id] {
		if c.Done[x] || c.Log[x] {
			return QuestNow{S: "off", Why: "passed", ID: x}
		}
	}
	if x := d.de.Questx[strconv.Itoa(e.id)]; c.Level < e.q.Min {
		return QuestNow{S: "later", Why: "level", N: e.q.Min}
	} else if n := d.before(c, e.q); n != 0 {
		return QuestNow{S: "later", Why: "quest", ID: n}
	} else if p := e.info.Par; p != 0 && d.q.Quests[strconv.Itoa(p)] != nil && !c.Log[p] {
		if c.Done[p] {
			return QuestNow{S: "off", Why: "passed", ID: p}
		}
		return QuestNow{S: "later", Why: "with", ID: p}
	} else {
		sk, rep := x.Sk, x.Rep
		if len(sk) != 2 {
			sk = e.info.Sk
		}
		if len(rep) != 2 {
			rep = e.info.Rmin
		}
		if len(sk) == 2 && (c.Skills[sk[0]] < sk[1] || c.Skills[sk[0]] == 0) {
			return QuestNow{S: "later", Why: "skill", N: sk[1], ID: sk[0], Name: d.profName(sk[0])}
		}
		if len(rep) == 2 {
			if v, ok := c.Rep[rep[0]]; ok && v < rep[1] {
				return QuestNow{S: "later", Why: "rep", N: standingAt(rep[1]), ID: rep[0], Name: d.factionName(rep[0])}
			}
		}
		if m := e.info.Rmax; len(m) == 2 {
			if v, ok := c.Rep[m[0]]; ok && v >= m[1] {
				return QuestNow{S: "off", Why: "norep", N: standingAt(m[1]), ID: m[0], Name: d.factionName(m[0])}
			}
		}
	}
	switch q := e.q; q.Category {
	case 22, 364, 366, 369: // Seasonal, Darkmoon Faire, Lunar Festival, Midsummer
		t := d.q.Categories[strconv.Itoa(q.Category)]
		n := nm(t.Name, t.Names["deDE"])
		if q.Category == 22 {
			n = nm("holiday event", "Feiertags-Event")
		}
		return QuestNow{S: "event", Name: &n}
	}
	return QuestNow{S: "ready"}
}

// before gives the first quest that has to be done first, 0 if there is none.
func (d *DB) before(c *Char, q *fQuest) int {
	for _, r := range q.Requires {
		if rq := d.q.Quests[strconv.Itoa(r)]; rq != nil && !c.Done[r] && d.questOK(c, rq) == "" {
			return r
		}
	}
	first := 0
	for _, r := range q.RequiresAny {
		if c.Done[r] {
			return 0
		}
		if rq := d.q.Quests[strconv.Itoa(r)]; rq != nil && d.questOK(c, rq) == "" && (first == 0 || c.Log[r]) {
			first = r
		}
	}
	return first
}

func standingAt(v int) int {
	st := 1
	for i := 1; i <= 8; i++ {
		if v >= standingFloor[i] {
			st = i
		}
	}
	return st
}

func (d *DB) factionName(id int) *Name {
	n := nm("Faction "+strconv.Itoa(id), "")
	if f := d.factions[id]; f != nil {
		n = nm(f.Name, f.Names["deDE"])
	}
	return &n
}

// QuestRow is a quest in a list.
type QuestRow struct {
	ID    int        `json:"id"`
	Name  Name       `json:"name"`
	Level int        `json:"level"`
	Min   int        `json:"min"`
	Kind  string     `json:"kind,omitempty"`
	Side  int        `json:"side,omitempty"`
	Rep   bool       `json:"rep,omitempty"`
	Start *Brief     `json:"start,omitempty"`
	Reg   string     `json:"reg,omitempty"`
	Zone  *Name      `json:"zone,omitempty"`
	Items []LootItem `json:"items,omitempty"`
	XP    int        `json:"xp,omitempty"`
	Role  []string   `json:"role,omitempty"` // of the person or item whose page it is
	Hit   *Name      `json:"hit,omitempty"`  // found by this name
	Prog  []QProg    `json:"prog,omitempty"`
	Objs  []Obj      `json:"objs,omitempty"` // what to do, where several quests have the same title
	QuestNow
}

func (d *DB) questRow(c *Char, r *Rater, e *questEntry, now QuestNow) QuestRow {
	x := QuestRow{ID: e.id, Name: d.questName(e.id), Level: e.q.Level, Min: e.q.Min, Kind: e.q.Kind, Side: e.q.Side, Rep: e.q.Repeatable, Reg: e.own, XP: e.q.XP, QuestNow: now}
	if g := d.book().regs[e.own]; g != nil {
		x.Zone = &g.Name
	}
	if l := d.refs(e.starts); len(l) > 0 {
		x.Start = &l[0]
	}
	if x.ID != 0 && x.QuestNow.Name == nil && x.QuestNow.ID != 0 {
		n := d.questName(x.QuestNow.ID)
		x.QuestNow.Name = &n
	}
	for _, l := range slices.Concat(e.q.Choices, e.q.Rewards) {
		if len(l) == 0 || len(x.Items) >= 8 {
			continue
		}
		it, _ := d.lootItem(r, c, l[0], 0)
		if it.ID == 0 {
			it = d.sideItem(c, l[0], 0)
		}
		if it.ID != 0 {
			x.Items = append(x.Items, it)
		}
	}
	if c != nil && now.S == "log" {
		x.Prog = c.Prog[e.id]
	}
	return x
}

// tellApart: quests of the same title differ in what they ask for.
func (d *DB) tellApart(l []QuestRow) {
	n := map[string]int{}
	for _, x := range l {
		n[x.Name.En]++
	}
	for i := range l {
		if n[l[i].Name.En] < 2 {
			continue
		}
		for _, o := range d.book().of[l[i].ID].ob {
			if len(o) < 2 || len(l[i].Objs) == 3 {
				continue
			}
			x := Obj{Kind: str(o[0]), ID: anyInt(o[1]), N: 1}
			if len(o) > 2 && anyInt(o[2]) > 0 {
				x.N = anyInt(o[2])
			}
			if x.Kind == "item" {
				x.Name = d.itemName(x.ID)
			} else {
				x.Name = d.whoName(map[bool]string{true: "o", false: "n"}[x.Kind == "object"] + strconv.Itoa(x.ID))
			}
			if n, _ := counter(x.Name); n.En != "" {
				x.Name = n
				l[i].Objs = append(l[i].Objs, x)
			}
		}
	}
}

// QuestAsk is what the window looks for.
type QuestAsk struct {
	Q      string // words, a number or a link to Wowhead
	Reg    string
	Kind   string // dungeon, group, raid, pvp, rep, class
	S      string // ready, log, done, later
	Lo, Hi int
	Gear   string // gear, up
	Sort   string // level, name, xp, up
	All    bool   // also what this character can never do
	Max    int
	De     bool
}
type QuestFacet struct {
	*questRegion
	N     int `json:"n"`
	Done  int `json:"done"`
	Ready int `json:"ready"`
	Log   int `json:"log,omitempty"`
}
type BookPin struct {
	K    string `json:"k"` // start, rep, later, do, wait (not all done yet), end
	Key  string `json:"key"`
	Name Name   `json:"name"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Q    []int  `json:"q"`
}
type QuestList struct {
	Rows    []QuestRow     `json:"rows"`
	Total   int            `json:"total"`
	Count   map[string]int `json:"count"`
	Off     int            `json:"off"` // left out: not for this character
	Regs    []QuestFacet   `json:"regs"`
	Cur     *questRegion   `json:"cur,omitempty"`   // the region asked for
	Zones   []*questRegion `json:"zones,omitempty"` // zones found by the search
	Who     []Brief        `json:"who,omitempty"`   // people and things found by the search
	WhoMore int            `json:"whoMore,omitempty"`
	Pins    []BookPin      `json:"pins,omitempty"`
	Unit    string         `json:"unit,omitempty"`
	Known   bool           `json:"known"` // the game has told which quests are done
	All     int            `json:"all"`
}

var questLink = regexp.MustCompile(`quest[=/:](\d+)`)

func (d *DB) questList(c *Char, r *Rater, a QuestAsk) *QuestList {
	b := d.book()
	out := &QuestList{Rows: []QuestRow{}, Count: map[string]int{}, Regs: []QuestFacet{}, Known: c != nil && c.HasQuests, All: len(b.list)}
	if r != nil {
		out.Unit = r.Unit
	}
	words := strings.Fields(fold(a.Q))
	id := 0
	if m := questLink.FindStringSubmatch(a.Q); m != nil {
		id = atoi(m[1])
	} else if len(words) == 1 {
		id, _ = strconv.Atoi(words[0])
	}
	all := func(s string) bool {
		for _, w := range words {
			if !strings.Contains(s, w) {
				return false
			}
		}
		return true
	}
	whole := strings.Join(words, " ")
	type hit struct {
		e    *questEntry
		now  QuestNow
		rank int
		key  string
		gain float64
	}
	hits := []hit{}
	facet := map[string]*QuestFacet{}
	for _, e := range b.list {
		now := d.questNow(c, e)
		if now.S != "off" && now.S != "closed" {
			for _, k := range e.regs {
				f := facet[k]
				if f == nil {
					f = &QuestFacet{questRegion: b.regs[k]}
					facet[k] = f
				}
				f.N++
				switch now.S {
				case "done":
					f.Done++
				case "ready":
					f.Ready++
				case "log":
					f.Log++
				}
			}
		}
		h := hit{e: e, now: now}
		if id != 0 {
			if e.id != id {
				continue
			}
		} else if len(words) > 0 {
			switch en, de := e.title[0], e.title[1]; {
			case en == whole || de == whole:
				h.rank = 0
			case strings.HasPrefix(en, whole) || strings.HasPrefix(de, whole):
				h.rank = 1
			case begins(en, words) || begins(de, words):
				h.rank = 2
			default:
				for _, k := range e.links {
					if begins(b.fold[k], words) {
						h.rank, h.key = 3, k
						break
					}
				}
				if h.key == "" {
					if !all(en) && !all(de) {
						continue
					}
					h.rank = 4
				}
			}
		}
		if a.Reg != "" && !slices.Contains(e.regs, a.Reg) || a.Lo > 0 && e.q.Level < a.Lo || a.Hi > 0 && e.q.Level > a.Hi {
			continue
		}
		switch a.Kind {
		case "":
		case "rep":
			if !e.q.Repeatable {
				continue
			}
		case "class":
			if e.q.Classes == 0 {
				continue
			}
		default:
			if e.q.Kind != a.Kind {
				continue
			}
		}
		if a.Gear != "" || a.Sort == "up" {
			any := false
			for _, l := range slices.Concat(e.q.Choices, e.q.Rewards) {
				if len(l) == 0 {
					continue
				}
				if g := d.g.Items[strconv.Itoa(l[0])]; g != nil && g.S > 0 {
					any = true
				}
				if g, ok := r.gain(l[0]); ok && g.Beaten == 0 && now.S != "done" && now.S != "closed" && now.S != "off" {
					h.gain = max(h.gain, g.V)
				}
			}
			if a.Gear == "gear" && !any || a.Gear == "up" && h.gain <= 0 {
				continue
			}
		}
		if now.S == "off" && !a.All && id == 0 {
			out.Off++
			continue
		}
		out.Count[now.S]++
		if a.S != "" && a.S != now.S {
			continue
		}
		hits = append(hits, h)
	}
	lang := 0
	if a.De {
		lang = 1
	}
	sort.SliceStable(hits, func(i, j int) bool {
		x, y := hits[i], hits[j]
		n := 0
		switch {
		case a.Sort == "name":
			n = cmp.Compare(x.e.title[lang], y.e.title[lang])
		case a.Sort == "xp":
			n = cmp.Compare(y.e.q.XP, x.e.q.XP)
		case a.Sort == "up":
			n = cmp.Compare(y.gain, x.gain)
		case len(words) > 0:
			n = cmp.Or(cmp.Compare(x.rank, y.rank), cmp.Compare(rowOrder[x.now.S], rowOrder[y.now.S]))
		default:
			n = cmp.Compare(rowOrder[x.now.S], rowOrder[y.now.S])
		}
		return cmp.Or(n, cmp.Compare(x.e.q.Level, y.e.q.Level), cmp.Compare(x.e.q.Min, y.e.q.Min), cmp.Compare(x.e.id, y.e.id)) < 0
	})
	out.Total = len(hits)
	for _, h := range hits[:min(len(hits), a.Max)] {
		x := d.questRow(c, r, h.e, h.now)
		if h.key != "" {
			n := Name{}
			if h.key[0] == 'i' {
				n = d.itemName(atoi(h.key[1:]))
			} else {
				n = d.whoName(h.key)
			}
			if x.Start == nil || x.Start.Name.En != n.En {
				x.Hit = &n
			}
		}
		out.Rows = append(out.Rows, x)
	}
	d.tellApart(out.Rows)
	for _, f := range facet {
		out.Regs = append(out.Regs, *f)
	}
	sort.Slice(out.Regs, func(i, j int) bool {
		x, y := out.Regs[i], out.Regs[j]
		return cmp.Or(cmp.Compare(x.Lo+x.Hi, y.Lo+y.Hi), cmp.Compare(x.Name.En, y.Name.En), cmp.Compare(x.K, y.K)) < 0
	})
	if len(words) > 0 && id == 0 && len(whole) > 1 && a.Reg == "" {
		for _, f := range out.Regs {
			if begins(f.fold, words) {
				out.Zones = append(out.Zones, f.questRegion)
			}
		}
		out.Who, out.WhoMore = d.findWho(words, whole)
	}
	out.Cur = b.regs[a.Reg]
	if g := out.Cur; g != nil && g.Area != 0 {
		l := []hit{}
		for _, h := range hits {
			l = append(l, h)
		}
		pins := map[[3]any]int{}
		put := func(k, key string, q int, most int) {
			w := d.who(map[byte]string{'n': "npc", 'o': "object"}[key[0]], atoi(key[1:]))
			pts := w.spots[g.Area]
			for i := 0; i+1 < len(pts) && i < 2*most; i += 2 {
				at := [3]any{key, pts[i], pts[i+1]}
				if k == "do" {
					at[0] = "do" + key
				}
				n, ok := pins[at]
				if !ok {
					n = len(out.Pins)
					pins[at] = n
					out.Pins = append(out.Pins, BookPin{K: k, Key: key, Name: w.Name, X: pts[i], Y: pts[i+1]})
				}
				p := &out.Pins[n]
				if best := map[string]int{"end": 5, "start": 4, "wait": 3, "rep": 2, "later": 1}; best[k] > best[p.K] {
					p.K = k
				}
				if !slices.Contains(p.Q, q) {
					p.Q = append(p.Q, q)
				}
			}
		}
		miss := d.miss
		d.miss = nil
		for _, h := range l {
			k := map[string]string{"ready": "start", "open": "start", "later": "later", "event": "later"}[h.now.S]
			if k == "start" && h.e.q.Repeatable {
				k = "rep"
			}
			if h.now.S == "log" {
				back := "end"
				if slices.ContainsFunc(c.Prog[h.e.id], func(p QProg) bool { return p.Have < p.Need }) {
					back = "wait"
				}
				for _, s := range h.e.ends {
					if s[0] != 'i' {
						put(back, s, h.e.id, 4)
					}
				}
				for _, o := range h.e.ob {
					if len(o) < 2 {
						continue
					}
					switch id := anyInt(o[1]); str(o[0]) {
					case "npc", "talk":
						put("do", "n"+strconv.Itoa(id), h.e.id, 30)
					case "object":
						put("do", "o"+strconv.Itoa(id), h.e.id, 30)
					case "item":
						n := 0
						for _, s := range d.sources(id, h.e.info.From[strconv.Itoa(id)]) {
							if d.fits(s, h.e.q.Level) && n < 6 {
								put("do", s, h.e.id, 15)
								n++
							}
						}
					}
				}
			}
			if k != "" {
				for _, s := range h.e.starts {
					if s[0] != 'i' {
						put(k, s, h.e.id, 4)
					}
				}
			}
		}
		d.miss = miss
	}
	return out
}

// findWho looks for people and things by name; those with quests come first.
func (d *DB) findWho(words []string, whole string) ([]Brief, int) {
	b := d.book()
	type hit struct {
		key  string
		rank int
	}
	l := []hit{}
	for k, f := range b.fold {
		if k[0] == 'i' || !begins(f, words) {
			continue
		}
		h := hit{k, 2}
		for _, n := range strings.Split(f, "\n") {
			if n == whole {
				h.rank = 0
			} else if strings.HasPrefix(n, whole) {
				h.rank = min(h.rank, 1)
			}
		}
		if len(b.by[k]) == 0 {
			h.rank += 3
		}
		l = append(l, h)
	}
	sort.Slice(l, func(i, j int) bool {
		return cmp.Or(cmp.Compare(l[i].rank, l[j].rank), cmp.Compare(len(b.by[l[j].key]), len(b.by[l[i].key])), cmp.Compare(atoi(l[i].key[1:]), atoi(l[j].key[1:])), cmp.Compare(l[i].key, l[j].key)) < 0
	})
	out := []Brief{}
	seen := map[string]bool{}
	more := 0
	for _, h := range l {
		if seen[b.fold[h.key]] { // the same thing standing in many places
			continue
		}
		seen[b.fold[h.key]] = true
		if len(out) >= 8 {
			more++
			continue
		}
		w := d.who(map[byte]string{'n': "npc", 'o': "object"}[h.key[0]], atoi(h.key[1:]))
		x := Brief{Name: w.Name, Place: w.Place, Kind: w.Kind, ID: w.ID, Look: w.Look}
		if x.Place == nil && w.Inst != nil {
			x.Place = &Place{Zone: w.Inst.Name}
		}
		out = append(out, x)
	}
	return out, more
}

// WhoView is the page of a creature or a thing.
type WhoView struct {
	Key string `json:"key"`
	QuestWho
	Side   string      `json:"side,omitempty"`   // A, H, AH: friendly to
	Closed *Name       `json:"closed,omitempty"` // stands in a raid that is not open yet
	Zones  []QuestZone `json:"zones"`
	Quests []QuestRow  `json:"quests"`
	Drops  []LootItem  `json:"drops"`
	Sells  []WhoSale   `json:"sells"`
	More   int         `json:"more,omitempty"` // drops that are not shown
	Unit   string      `json:"unit,omitempty"`
}
type WhoSale struct {
	LootItem
	Price int   `json:"price,omitempty"`
	Reals int   `json:"reals,omitempty"`
	St    int   `json:"st,omitempty"`
	Of    *Name `json:"of,omitempty"`
}

func (d *DB) whoView(c *Char, r *Rater, key string) *WhoView {
	if len(key) < 2 || key[0] != 'n' && key[0] != 'o' {
		return nil
	}
	b := d.book()
	if _, ok := b.fold[key]; !ok {
		return nil
	}
	id := atoi(key[1:])
	v := &WhoView{Key: key, QuestWho: d.who(map[byte]string{'n': "npc", 'o': "object"}[key[0]], id), Zones: []QuestZone{}, Quests: []QuestRow{}, Drops: []LootItem{}, Sells: []WhoSale{}}
	if r != nil {
		v.Unit = r.Unit
	}
	for _, m := range []map[string]*farmNpc{guide().Npcs, d.farm.Npcs} {
		if f := m[key[1:]]; key[0] == 'n' && f != nil && v.Side == "" {
			v.Side = f.F
		}
	}
	if g := d.g.Npcs[key[1:]]; g != nil && v.Side == "" && key[0] == 'n' {
		v.Side = g.F
	}
	if v.Place != nil && v.Place.Inst != 0 && !d.openInst(v.Place.Inst) {
		v.Closed = &v.Place.Zone
	}
	for a, pts := range v.spots {
		v.Zones = append(v.Zones, QuestZone{Area: a, Name: d.zoneName[a], Pins: []QuestPin{{"at", 0, v.Name, pts}}})
	}
	sort.Slice(v.Zones, func(i, j int) bool {
		return cmp.Or(cmp.Compare(len(v.Zones[j].Pins[0].Pts), len(v.Zones[i].Pins[0].Pts)), cmp.Compare(v.Zones[i].Area, v.Zones[j].Area)) < 0
	})
	// quests, each with all it has to do with them
	at := map[int]int{}
	for _, x := range b.by[key] {
		if n, ok := at[x.id]; ok {
			v.Quests[n].Role = append(v.Quests[n].Role, x.role)
			continue
		}
		at[x.id] = len(v.Quests)
		row := d.questRow(c, r, b.of[x.id], d.questNow(c, b.of[x.id]))
		row.Role = []string{x.role}
		v.Quests = append(v.Quests, row)
	}
	sortRows(v.Quests)
	d.tellApart(v.Quests)
	// loot
	type got struct {
		it LootItem
		v  float64
	}
	l := []got{}
	seen := map[int]bool{}
	add := func(it int, chance float64) {
		if seen[it] || d.itemGone[it] != nil {
			return
		}
		seen[it] = true
		x, _ := d.lootItem(r, c, it, chance)
		if x.ID == 0 {
			x = d.sideItem(c, it, chance)
		}
		if x.ID == 0 || x.Name.En == "?" {
			return
		}
		g := 0.
		if x.Gain != nil && x.Gain.Beaten == 0 {
			g = x.Gain.V
		}
		l = append(l, got{x, g})
	}
	if ref, ok := d.npcInst[id]; ok && key[0] == 'n' {
		for _, x := range d.bossLoot[ref] {
			add(x.id, x.chance)
		}
	}
	for _, x := range b.drops[key] {
		add(x.item, x.chance)
	}
	sort.SliceStable(l, func(i, j int) bool {
		x, y := l[i], l[j]
		return cmp.Or(cmp.Compare(y.v, x.v), cmp.Compare(y.it.Q, x.it.Q), cmp.Compare(y.it.Chance, x.it.Chance), cmp.Compare(x.it.ID, y.it.ID)) < 0
	})
	for i, x := range l {
		if i == 60 {
			v.More = len(l) - i
			break
		}
		v.Drops = append(v.Drops, x.it)
	}
	for _, it := range b.sells[key] {
		if d.itemGone[it] != nil {
			continue
		}
		x, _ := d.lootItem(r, c, it, 0)
		if x.ID == 0 {
			x = d.sideItem(c, it, 0)
		}
		if x.ID == 0 {
			continue
		}
		s := WhoSale{LootItem: x}
		for _, o := range d.vendors[it] {
			if o.npc == id {
				s.Price, s.Reals = o.price, o.reals
				if o.faction != 0 && o.standing > 4 {
					s.St, s.Of = o.standing, d.factionName(o.faction)
				}
				break
			}
		}
		v.Sells = append(v.Sells, s)
	}
	sort.SliceStable(v.Sells, func(i, j int) bool {
		x, y := v.Sells[i], v.Sells[j]
		return cmp.Or(cmp.Compare(y.Q, x.Q), cmp.Compare(x.Name.En, y.Name.En), cmp.Compare(x.ID, y.ID)) < 0
	})
	return v
}

var rowOrder = map[string]int{"log": 0, "ready": 1, "open": 1, "event": 2, "later": 3, "closed": 4, "done": 5, "off": 6}

func sortRows(l []QuestRow) {
	sort.SliceStable(l, func(i, j int) bool {
		return cmp.Or(cmp.Compare(rowOrder[l[i].S], rowOrder[l[j].S]), cmp.Compare(l[i].Level, l[j].Level), cmp.Compare(l[i].ID, l[j].ID)) < 0
	})
}

// itemQuests: the quests that have to do with an item, other than as a reward.
func (d *DB) itemQuests(c *Char, id int) []QuestRow {
	b := d.book()
	out := []QuestRow{}
	at := map[int]int{}
	gear := d.g.Items[strconv.Itoa(id)] != nil // for gear the ways to get it already name the quest
	for _, x := range b.by["i"+strconv.Itoa(id)] {
		if gear && x.role == "get" {
			continue
		}
		if n, ok := at[x.id]; ok {
			out[n].Role = append(out[n].Role, x.role)
			continue
		}
		at[x.id] = len(out)
		row := d.questRow(c, nil, b.of[x.id], d.questNow(c, b.of[x.id]))
		row.Items, row.Role = nil, []string{x.role}
		out = append(out, row)
	}
	sortRows(out)
	d.tellApart(out)
	return out
}
