package main

import (
	"cmp"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The history of dungeon and raid runs: which boss went down when, what dropped and who got it. The addon keeps the
// latest runs, here they stay for good, in history.json next to the settings.

type Run struct {
	Char  string     `json:"char"`
	Start int64      `json:"start"`
	End   int64      `json:"end"`
	Map   int        `json:"map"`
	Name  string     `json:"name"`  // as the game calls it, for places we do not know
	Kills [][2]int64 `json:"kills"` // encounter, time
	Group []Mate     `json:"group"`
	Drops []*RunDrop `json:"drops"`
	Gone  bool       `json:"gone,omitempty"` // removed by the player
}

// Mate is somebody of the group: name, class, role (T, H, D), points in the three trees ("0/34/17"), and for the player,
// who goes by the first name, the surname. Runs from before 1.5.2 have only the first two.
type Mate [5]string
type RunDrop struct {
	ID    int    `json:"id"`
	Enc   int    `json:"enc,omitempty"` // only if the game said so
	T     int64  `json:"t"`
	Who   string `json:"who,omitempty"`
	Class string `json:"class,omitempty"`
	N     int    `json:"n,omitempty"`
	Roll  string `json:"roll,omitempty"`  // n87: need, 87; o off-spec, t looks, g greed; p: all passed
	Name  string `json:"name,omitempty"`  // with a random ending
	Rolls string `json:"rolls,omitempty"` // what everybody chose: "Ana Smith:n87,Bo Reed:p"
}

type History struct {
	path string
	Runs []*Run `json:"runs"`
}

func loadHistory(dir string) *History {
	h := &History{path: filepath.Join(dir, "history.json")}
	if b, err := os.ReadFile(h.path); err == nil && json.Unmarshal(b, h) != nil {
		os.Rename(h.path, h.path+".broken") // never write over what cannot be read
		h.Runs = nil
	}
	return h
}

func (h *History) save() {
	if b, err := json.Marshal(h); err == nil {
		writeFile(h.path, b)
	}
}

func (r *Run) id() string { return r.Char + "|" + itoa64(r.Start) }

func (h *History) find(char string, start int64) *Run {
	for _, r := range h.Runs {
		if r.Start == start && r.Char == char {
			return r
		}
	}
	return nil
}

// merge takes in what is known about a run now. Nothing that was there before gets lost.
func (h *History) merge(n *Run) (changed bool) {
	if n == nil || n.Char == "" || n.Start <= 0 || len(n.Kills)+len(n.Drops) == 0 {
		return false
	}
	r := h.find(n.Char, n.Start)
	if r == nil {
		r = &Run{Char: n.Char, Start: n.Start, End: n.End, Map: n.Map, Name: n.Name}
		h.Runs = append(h.Runs, r)
		slices.SortStableFunc(h.Runs, func(a, b *Run) int { return cmp.Compare(b.Start, a.Start) })
		changed = true
	}
	if n.End > r.End {
		r.End = n.End // on its own not worth telling
	}
	for _, k := range n.Kills {
		if !slices.ContainsFunc(r.Kills, func(o [2]int64) bool { return o[0] == k[0] }) {
			r.Kills, changed = append(r.Kills, k), true
		}
	}
	for _, m := range n.Group {
		i := slices.IndexFunc(r.Group, func(o Mate) bool { return o[0] == m[0] })
		if i < 0 {
			r.Group, changed = append(r.Group, m), true
			continue
		}
		for k := 1; k < len(m); k++ { // role and talents may change on the way, the last word counts
			if o := &r.Group[i][k]; m[k] != "" && *o != m[k] && (k != 1 || *o == "") {
				*o, changed = m[k], true
			}
		}
	}
	// the same item at the same second: the first of them is the first there
	nth := map[[2]int64]int{}
	for _, x := range n.Drops {
		key := [2]int64{int64(x.ID), x.T}
		k := nth[key]
		nth[key]++
		var o *RunDrop
		for _, y := range r.Drops {
			if y.ID == x.ID && y.T == x.T {
				if k == 0 {
					o = y
					break
				}
				k--
			}
		}
		if o == nil {
			c := *x
			r.Drops, changed = append(r.Drops, &c), true
			continue
		}
		was := *o
		if x.Who != "" {
			o.Who, o.Class = x.Who, x.Class
		}
		if x.Roll != "" {
			o.Roll = x.Roll
		}
		if x.Enc != 0 {
			o.Enc = x.Enc
		}
		if x.Name != "" {
			o.Name = x.Name
		}
		if len(x.Rolls) > len(o.Rolls) {
			o.Rolls = x.Rolls
		}
		o.N = max(o.N, x.N)
		changed = changed || was != *o
	}
	return changed
}

func itoa64(n int64) string { b, _ := json.Marshal(n); return string(b) }

func parseKills(l []string) (out [][2]int64) {
	for _, k := range l {
		if e, t, ok := strings.Cut(k, ":"); ok && atoi(e) > 0 {
			out = append(out, [2]int64{int64(atoi(e)), int64(atoi(t))})
		}
	}
	return
}
func parseGroup(s string) (out []Mate) {
	for _, m := range strings.Split(s, ",") {
		x := Mate{}
		if copy(x[:], strings.Split(m, ":")); x[0] != "" {
			out = append(out, x)
		}
	}
	return
}

// a drop as the addon writes it: item|encounter|time|who|class|how many|roll|name|rolls
func parseDrop(s string, group []Mate) *RunDrop {
	p := strings.Split(s, "|")
	if len(p) < 8 || atoi(p[0]) <= 0 {
		return nil
	}
	x := &RunDrop{ID: atoi(p[0]), Enc: atoi(p[1]), T: int64(atoi(p[2])), Who: p[3], Class: p[4], N: max(1, atoi(p[5])), Roll: p[6], Name: p[7]}
	if len(p) > 8 {
		x.Rolls = parseRolls(p[8], group)
	}
	return x
}

// wonWith is the roll of whoever got the item, looked up among all the rolls.
func (x *RunDrop) wonWith() string {
	if x.Who == "" {
		return ""
	}
	for _, r := range strings.Split(x.Rolls, ",") {
		if v, ok := strings.CutPrefix(r, x.Who+":"); ok && v != "p" {
			return v
		}
	}
	return ""
}

// parseRolls: "1n87,3p" says what the first and the third of the group chose.
func parseRolls(s string, group []Mate) string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		k := strings.IndexAny(x, "nogtp")
		if k < 1 {
			continue
		}
		if i := atoi(x[:k]); i > 0 && i <= len(group) {
			out = append(out, group[i-1][0]+":"+x[k:])
		}
	}
	return strings.Join(out, ",")
}

// list reads a Lua table that counts from 1.
func list(t table) (out []any) {
	for i := 1; ; i++ {
		v, ok := t[itoa64(int64(i))]
		if !ok || v == nil {
			return
		}
		out = append(out, v)
	}
}

func runsOf(char string, t table) (out []*Run) {
	for _, v := range list(t) {
		x := tab(v)
		r := &Run{Char: char, Start: int64(num(x["s"])), End: int64(num(x["e"])), Map: num(x["m"]), Name: str(x["n"]), Group: parseGroup(str(x["g"]))}
		var k []string
		for _, s := range list(tab(x["k"])) {
			k = append(k, str(s))
		}
		r.Kills = parseKills(k)
		for _, s := range list(tab(x["d"])) {
			if d := parseDrop(str(s), r.Group); d != nil {
				r.Drops = append(r.Drops, d)
			}
		}
		out = append(out, r)
	}
	return
}

// parseRun reads the text of the strip: who, "start|end|map|name", kills, group, a number, and the latest drops.
func parseRun(t string) *Run {
	l := strings.Split(t, "\n")
	if len(l) < 5 {
		return nil
	}
	h := strings.SplitN(l[1], "|", 4)
	if len(h) != 4 {
		return nil
	}
	r := &Run{Char: l[0], Start: int64(atoi(h[0])), End: int64(atoi(h[1])), Map: atoi(h[2]), Name: h[3], Kills: parseKills(strings.Split(l[2], ",")), Group: parseGroup(l[3])}
	for _, s := range l[5:] {
		if d := parseDrop(s, r.Group); d != nil {
			r.Drops = append(r.Drops, d)
		}
	}
	return r
}

// addRolls reads the other text of the strip: who, start, the names of the group, then "item|time|rolls" for each drop.
func (h *History) addRolls(t string) (changed bool) {
	l := strings.Split(t, "\n")
	if len(l) < 4 {
		return false
	}
	r := h.find(l[0], int64(atoi(l[1])))
	if r == nil {
		return false
	}
	g := parseGroup(l[2])
	nth := map[string]int{}
	for _, s := range l[3:] {
		p := strings.SplitN(s, "|", 3)
		if len(p) != 3 {
			continue
		}
		key := p[0] + "|" + p[1]
		k := nth[key]
		nth[key]++
		for _, x := range r.Drops {
			if x.ID != atoi(p[0]) || x.T != int64(atoi(p[1])) {
				continue
			}
			if k > 0 {
				k--
				continue
			}
			if v := parseRolls(p[2], g); len(v) > len(x.Rolls) {
				x.Rolls, changed = v, true
			}
			break
		}
	}
	return
}

// ------------------------------------------------------------------ what the window shows

type RunView struct {
	ID    string     `json:"id"`
	Char  string     `json:"char"`
	Key   string     `json:"key"` // dungeon, "" if we do not know it
	Name  Name       `json:"name"`
	Map   int        `json:"map"`
	Raid  bool       `json:"raid"`
	Start int64      `json:"start"`
	End   int64      `json:"end"`
	Of    int        `json:"of"`              // bosses on the route
	Extra int        `json:"extra,omitempty"` // optional and rare ones killed on top
	Down  int        `json:"down"`
	Art   bool       `json:"art,omitempty"`  // there is a loading screen
	Full  bool       `json:"full,omitempty"` // every roll is known, not just those that won
	Group []MateView `json:"group"`
	Boss  []RunBoss  `json:"bosses"`
	Rest  []DropView `json:"rest"` // from other creatures and chests
}
type RunInst struct {
	Key  string `json:"key"`
	Name Name   `json:"name"`
	N    int    `json:"n"`
}
type MateView struct {
	Name  string   `json:"name"`
	Class int      `json:"class"`
	Role  string   `json:"role,omitempty"` // T, H, D, or "" if nobody knows
	Tree  int      `json:"tree,omitempty"` // 1 to 3, where most of the talent points are
	Pts   string   `json:"pts,omitempty"`  // 0/34/17
	Page  string   `json:"page,omitempty"` // name and surname, for the armory
	Me    bool     `json:"me,omitempty"`
	Got   []GotOne `json:"got,omitempty"`
	Need  int      `json:"need"` // how often they rolled need, greed, or passed
	Greed int      `json:"greed"`
	Pass  int      `json:"pass"`
	Avg   int      `json:"avg,omitempty"` // of all rolls
	Top   int      `json:"top,omitempty"`
}
type GotOne struct {
	ID   int    `json:"id"`
	Q    int    `json:"q"`
	Slot int    `json:"slot"`
	Name Name   `json:"name"`
	Roll string `json:"roll,omitempty"`
}
type RunBoss struct {
	Enc   int        `json:"enc"`
	Name  Name       `json:"name"`
	Look  int        `json:"look,omitempty"`
	Kind  string     `json:"kind"`
	T     int64      `json:"t"`
	Drops []DropView `json:"drops"`
}
type DropView struct {
	ID    int    `json:"id"`
	Name  Name   `json:"name"`
	Q     int    `json:"q"`
	Slot  int    `json:"slot"`
	T     int64  `json:"t"`
	N     int    `json:"n"`
	Who   string `json:"who,omitempty"`
	Class int    `json:"class,omitempty"`
	Me    bool   `json:"me,omitempty"`
	Roll  string `json:"roll,omitempty"`
}

var classIDs = map[string]int{"WARRIOR": 1, "PALADIN": 2, "HUNTER": 3, "ROGUE": 4, "PRIEST": 5, "SHAMAN": 7, "MAGE": 8, "WARLOCK": 9, "DRUID": 11}

// person brings the ways the game writes one name together: characters have a surname, which it puts behind a blank or a
// dash or leaves out. The player is just the first name.
func (r *Run) person(who string) string {
	me, _, _ := strings.Cut(r.Char, "-")
	split := func(s string) (string, string) {
		if i := strings.IndexAny(s, " -"); i > 0 {
			return s[:i], strings.TrimSpace(s[i+1:])
		}
		return s, ""
	}
	first, rest := split(who)
	for i, m := range r.Group { // the player always comes first in the group
		f, l := split(m[0])
		if f != first || l == "" {
			continue
		}
		if first != me && rest == "" {
			rest = l
		}
		if first == me && i > 0 && l == rest {
			return first + " " + rest // somebody else of the same first name
		}
	}
	if first == me || rest == "" {
		return first
	}
	return first + " " + rest
}

// drops lists what dropped, everything once: up to 1.2.0 an item was written down twice if the game told of its new owner
// with and without the surname.
func (r *Run) drops() (out []*RunDrop) {
	raw := map[*RunDrop]string{}
	for _, x := range r.Drops {
		c := *x
		c.Who = r.person(x.Who)
		twin := slices.IndexFunc(out, func(o *RunDrop) bool {
			return c.Who != "" && o.ID == c.ID && o.Who == c.Who && raw[o] != x.Who && max(o.T-c.T, c.T-o.T) < 600 && (o.Enc == 0 || c.Enc == 0 || o.Enc == c.Enc)
		})
		if twin < 0 {
			raw[&c] = x.Who
			out = append(out, &c)
			continue
		}
		o := out[twin]
		o.T, o.Enc, o.N = min(o.T, c.T), max(o.Enc, c.Enc), max(o.N, c.N)
		o.Class, o.Roll, o.Name, o.Rolls = cmp.Or(o.Class, c.Class), cmp.Or(o.Roll, c.Roll), cmp.Or(o.Name, c.Name), cmp.Or(o.Rolls, c.Rolls)
	}
	return
}

func (d *DB) runInst(r *Run) *fInst {
	var best *fInst
	most := -1
	for _, i := range d.l.Instances {
		if i.Map != r.Map {
			continue
		}
		n := 0
		for bi, b := range i.Bosses {
			if b.Encounter != 0 && slices.ContainsFunc(r.Kills, func(k [2]int64) bool { return int(k[0]) == b.Encounter }) {
				n += 100
			}
			for _, l := range d.bossLoot[instRef{i, bi}] {
				if slices.ContainsFunc(r.Drops, func(x *RunDrop) bool { return x.ID == l.id }) {
					n++
				}
			}
		}
		if n > most {
			best, most = i, n
		}
	}
	return best
}

// source finds out which boss a drop is from: the game says so, or it is on the loot list of a boss that was already down.
// It gives the index of the boss, or -1.
func (d *DB) source(r *Run, in *fInst, x *RunDrop) int {
	has := func(bi int) bool {
		return slices.ContainsFunc(d.bossLoot[instRef{in, bi}], func(l bossItem) bool { return l.id == x.ID })
	}
	if x.Enc != 0 {
		for bi, b := range in.Bosses {
			if b.Encounter == x.Enc {
				return bi
			}
		}
	}
	best, when, late, lateT, other := -1, int64(0), -1, int64(0), false
	for bi, b := range in.Bosses {
		if (b.Kind == "trash" || b.Kind == "shared") && has(bi) {
			other = true
		}
		if b.Encounter == 0 {
			if (b.Kind == "rare" || b.Kind == "boss") && best < 0 && has(bi) {
				best = bi
			}
			continue
		}
		for _, k := range r.Kills {
			if int(k[0]) != b.Encounter || k[1] > x.T+3 {
				continue
			}
			if has(bi) && k[1] >= when {
				best, when = bi, k[1]
			}
			if x.T-k[1] <= 90 && k[1] >= lateT {
				late, lateT = bi, k[1]
			}
		}
	}
	if best < 0 && late >= 0 && !other && d.quality(x.ID) >= 3 { // new to our data, but it can hardly be from anybody else
		return late
	}
	return best
}

func (d *DB) quality(id int) int {
	k := itoa64(int64(id))
	if i := d.g.Items[k]; i != nil {
		return i.Q
	}
	if i := d.g.Ritems[k]; i != nil {
		return i.Q
	}
	for _, m := range []map[string]*fThing{d.q.Items, d.l.Items, d.p.Items, d.f.Items} {
		if t := m[k]; t != nil && t.Quality > 0 {
			return t.Quality
		}
	}
	return 2 // the addon only writes down what is at least uncommon
}

func (d *DB) dropView(r *Run, x *RunDrop) DropView {
	me, _, _ := strings.Cut(r.Char, "-")
	v := DropView{ID: x.ID, Name: d.itemName(x.ID), Q: d.quality(x.ID), T: x.T, N: x.N, Who: x.Who, Class: classIDs[x.Class], Me: x.Who != "" && x.Who == me, Roll: cmp.Or(x.Roll, x.wonWith())}
	if i := d.g.Items[itoa64(int64(x.ID))]; i != nil {
		v.Slot = i.S
	}
	if x.Name != "" {
		v.Name = nm(x.Name, x.Name)
	}
	return v
}

func (d *DB) runView(r *Run) (v RunView) {
	v = RunView{ID: r.id(), Char: r.Char, Map: r.Map, Name: nm(r.Name, r.Name), Start: r.Start, End: r.End, Group: []MateView{}, Boss: []RunBoss{}, Rest: []DropView{}}
	for _, m := range r.Group {
		m[0] = r.person(m[0])
		if !slices.ContainsFunc(v.Group, func(x MateView) bool { return x.Name == m[0] }) {
			v.Group = append(v.Group, m.view(r))
		}
	}
	defer func() { v.sumUp(d, r) }()
	in := d.runInst(r)
	if in == nil {
		for _, k := range r.Kills {
			v.Boss = append(v.Boss, RunBoss{Enc: int(k[0]), Kind: "boss", T: k[1], Drops: []DropView{}})
		}
		v.Down = len(r.Kills)
		for _, x := range r.drops() {
			v.Rest = append(v.Rest, d.dropView(r, x))
		}
		return v
	}
	v.Key, v.Name, v.Raid = in.Name, nm(in.Name, in.Names["deDE"]), in.Kind == "raid"
	if g := guide().Inst[in.Name]; g != nil {
		v.Art = g.Load != 0
	}
	at := map[int]int{}
	boss := func(bi int, t int64) int {
		if k, ok := at[bi]; ok {
			return k
		}
		b := in.Bosses[bi]
		d.missingBoss(b)
		at[bi] = len(v.Boss)
		v.Boss = append(v.Boss, RunBoss{Enc: b.Encounter, Name: nm(b.Name, b.Names["deDE"]), Look: b.look(), Kind: b.Kind, T: t, Drops: []DropView{}})
		return at[bi]
	}
	for bi, b := range in.Bosses {
		way := onRoute(in, b)
		if way && b.Encounter != 0 {
			v.Of++
		}
		for _, k := range r.Kills {
			if int(k[0]) == b.Encounter && b.Encounter != 0 {
				boss(bi, k[1])
				if way {
					v.Down++
				} else {
					v.Extra++
				}
			}
		}
	}
	for _, x := range r.drops() {
		if bi := d.source(r, in, x); bi >= 0 {
			k := boss(bi, x.T)
			v.Boss[k].Drops = append(v.Boss[k].Drops, d.dropView(r, x))
		} else {
			v.Rest = append(v.Rest, d.dropView(r, x))
		}
	}
	slices.SortStableFunc(v.Boss, func(a, b RunBoss) int { return cmp.Compare(a.T, b.T) })
	better := func(a, b DropView) int { return cmp.Compare(b.Q, a.Q) }
	for i := range v.Boss {
		slices.SortStableFunc(v.Boss[i].Drops, better)
	}
	slices.SortStableFunc(v.Rest, better)
	return v
}

// roles of the talent trees: what somebody plays if nobody has assigned a role
var treeRole = map[int]string{1: "DDT", 2: "HTD", 3: "DDD", 4: "DDD", 5: "HHD", 7: "DDH", 8: "DDD", 9: "DDD", 11: "DDH"}

func (m Mate) view(r *Run) MateView {
	me, _, _ := strings.Cut(r.Char, "-")
	v := MateView{Name: m[0], Class: classIDs[m[1]], Role: m[2], Pts: m[3], Me: m[0] == me, Page: m[0]}
	if v.Me {
		v.Page = strings.TrimSpace(m[0] + " " + m[4])
	}
	if !strings.Contains(v.Page, " ") {
		v.Page = "" // the armory wants the surname as well
	}
	most := 0
	for i, p := range strings.Split(m[3], "/") {
		if n := atoi(p); n > most && i < 3 {
			most, v.Tree = n, i+1
		}
	}
	roles := treeRole[v.Class]
	if v.Role == "" && v.Tree > 0 && roles != "" {
		v.Role = roles[v.Tree-1 : v.Tree]
	}
	if v.Role == "" && roles == "DDD" { // hunters, rogues, mages and warlocks cannot be anything else
		v.Role = "D"
	}
	return v
}

// sumUp counts for everybody what they got and how they rolled, and sorts the group: tanks, healers, damage dealers.
func (v *RunView) sumUp(d *DB, r *Run) {
	at := map[string]*MateView{}
	add := func(name, class string) *MateView {
		if at[name] == nil {
			i := slices.IndexFunc(v.Group, func(m MateView) bool { return m.Name == name })
			if i < 0 { // was there, but had left before the group was written down
				v.Group = append(v.Group, Mate{name, class}.view(r))
				i = len(v.Group) - 1
				clear(at) // the list may have moved
			}
			at[name] = &v.Group[i]
		}
		return at[name]
	}
	sum := map[string][2]int{}
	all, rolled := 0, 0
	for _, x := range r.drops() {
		if x.Rolls != "" {
			all++
		} else if x.Roll != "" {
			rolled++
		}
		l := strings.Split(x.Rolls, ",")
		if x.Rolls == "" && x.Who != "" && x.Roll != "" && x.Roll != "p" {
			l = []string{x.Who + ":" + x.Roll}
		}
		for _, o := range l {
			name, w, ok := strings.Cut(o, ":")
			if !ok || w == "" {
				continue
			}
			name = r.person(name)
			m := add(name, "")
			switch w[0] {
			case 'n', 'o':
				m.Need++
			case 'g', 't':
				m.Greed++
			case 'p':
				m.Pass++
			}
			if n := atoi(w[1:]); n > 0 && w[0] != 'p' {
				s := sum[name]
				sum[name], m.Top = [2]int{s[0] + n, s[1] + 1}, max(m.Top, n)
			}
		}
		if x.Who != "" {
			m, y := add(x.Who, x.Class), d.dropView(r, x)
			m.Got = append(m.Got, GotOne{y.ID, y.Q, y.Slot, y.Name, y.Roll})
		}
	}
	v.Full = all > 0 && rolled == 0
	for i := range v.Group {
		m := &v.Group[i]
		if s := sum[m.Name]; s[1] > 0 {
			m.Avg = (s[0] + s[1]/2) / s[1]
		}
		slices.SortStableFunc(m.Got, func(a, b GotOne) int { return cmp.Compare(b.Q, a.Q) })
	}
	rank := map[string]int{"T": 0, "H": 1, "D": 2, "": 3}
	slices.SortStableFunc(v.Group, func(a, b MateView) int {
		return cmp.Or(cmp.Compare(rank[a.Role], rank[b.Role]), cmp.Compare(a.Class, b.Class), cmp.Compare(a.Tree, b.Tree), strings.Compare(a.Name, b.Name))
	})
}

// Tally is what the runs add up to: how often each boss of a dungeon went down and what it dropped.
type Tally struct {
	Runs  int                    `json:"runs"`
	Kills map[int]int            `json:"kills"` // encounter
	Items map[int]map[int]*Times `json:"items"` // encounter (0: other creatures) -> item
}
type Times struct {
	N    int   `json:"n"`
	Mine int   `json:"mine"` // of these the player got
	Last int64 `json:"last"`
}

func (h *History) tally(d *DB, inst string) *Tally {
	t := &Tally{Kills: map[int]int{}, Items: map[int]map[int]*Times{}}
	for _, r := range h.Runs {
		if r.Gone {
			continue
		}
		in := d.runInst(r)
		if in == nil || in.Name != inst {
			continue
		}
		t.Runs++
		me, _, _ := strings.Cut(r.Char, "-")
		for _, k := range r.Kills {
			t.Kills[int(k[0])]++
		}
		for _, x := range r.drops() {
			enc := 0
			if bi := d.source(r, in, x); bi >= 0 {
				if enc = in.Bosses[bi].Encounter; enc == 0 {
					enc = -1 - bi
				}
			}
			if t.Items[enc] == nil {
				t.Items[enc] = map[int]*Times{}
			}
			o := t.Items[enc][x.ID]
			if o == nil {
				o = &Times{}
				t.Items[enc][x.ID] = o
			}
			o.N++
			if x.Who == me {
				o.Mine++
			}
			o.Last = max(o.Last, x.T)
		}
	}
	return t
}

// current is the run the live page shows.
func (h *History) current(char string, m int, now int64) *Run {
	var best *Run
	for _, r := range h.Runs {
		if r.Map == m && !r.Gone && (char == "" || r.Char == char) && math.Abs(float64(now-r.End)) < 1800 && (best == nil || r.Start > best.Start) {
			best = r
		}
	}
	return best
}
