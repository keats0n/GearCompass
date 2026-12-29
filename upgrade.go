package main

import (
	"bytes"
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type gBuild struct {
	ID    string             `json:"id"`
	N     string             `json:"n"`
	De    string             `json:"de"`
	Tree  int                `json:"tree"`
	Hands []string           `json:"hands"`
	Pref  map[string]float64 `json:"pref"`
	Def   int                `json:"def"`
	Lv    map[string]float64 `json:"lv"`
	Max   map[string]float64 `json:"max"`
}
type gClass struct {
	Mask    int            `json:"mask"`
	Armor   map[string]int `json:"armor"`
	Weapons []int          `json:"weapons"`
	Builds  []*gBuild      `json:"builds"`
}

func (d *DB) class(id int) *gClass {
	for _, c := range d.g.Classes {
		if id > 0 && c.Mask == 1<<(id-1) {
			return c
		}
	}
	return nil
}

// specs gives the main and, if chosen, the second specialization. auto is true if the talents decided.
func (d *DB) specs(c *Char, chosen [2]string) (out [2]*gBuild, auto bool) {
	cl := d.class(c.Class)
	if cl == nil {
		return
	}
	for i, id := range chosen {
		for _, b := range cl.Builds {
			if b.ID == id {
				out[i] = b
			}
		}
	}
	if out[0] == nil {
		for _, b := range cl.Builds {
			if out[0] == nil && c.Tree != 0 && b.Tree == c.Tree {
				out[0], auto = b, true
			}
		}
		for _, b := range cl.Builds {
			if out[0] == nil && b.Def == 1 {
				out[0] = b
			}
		}
		if out[0] == nil {
			out[0] = cl.Builds[0]
		}
	}
	if out[1] == out[0] {
		out[1] = nil
	}
	return
}

func (b *gBuild) weights(level int) map[string]float64 {
	if level >= 60 {
		return b.Max
	}
	return b.Lv
}

// unit is the stat a build measures in; every score is converted to it so that numbers mean something.
func (b *gBuild) unit(level int) (string, float64) {
	w := b.weights(level)
	for _, u := range []string{"heal", "ap", "sp"} {
		if b.Max[u] >= 0.99 && w[u] > 0 {
			return u, w[u]
		}
	}
	return "pt", 1
}

var weaponSkill = map[int]string{0: "44", 1: "172", 2: "45", 3: "46", 4: "54", 5: "160", 6: "229", 7: "43", 8: "55", 10: "136", 13: "473", 15: "173", 16: "176", 18: "226", 19: "228"}

type value struct {
	main, off float64 // off: held in the off hand
	min       int     // level from which the class can wear it
	ok        bool
	extra     bool // has an effect the score leaves out
}

// value scores one item for a build. inUse is the subclass of the main hand weapon, -1 if none.
func (d *DB) value(class int, cl *gClass, b *gBuild, level, race, id, inUse int) (v value) {
	g := d.g.Items[strconv.Itoa(id)]
	if g == nil || slotsOf(g.S) == nil && !handItem(g.S) || g.Cl > 0 && g.Cl&cl.Mask == 0 || g.Ra != 0 && race > 0 && race < 32 && g.Ra&(1<<(race-1)) == 0 {
		return
	}
	v.min = g.RL
	switch g.C {
	case 4:
		if g.K == 5 {
			return
		}
		if g.K != 0 && g.S != 16 {
			l, ok := cl.Armor[strconv.Itoa(g.K)]
			if !ok {
				return
			}
			v.min = max(v.min, l)
		}
	case 2:
		ok := false
		for _, k := range cl.Weapons {
			ok = ok || k == g.K
		}
		if !ok {
			return
		}
	default:
		return
	}
	w := b.weights(level)
	s := float64(g.Ar) * w["ar"]
	for k, x := range g.St {
		switch n := x.(type) {
		case float64:
			s += n * w[k]
		case map[string]any:
			use := inUse
			if g.C == 2 {
				use = g.K
			}
			if n, ok := n[weaponSkill[use]].(float64); ok && k == "wskill" {
				s += n * w["wskill"]
			}
		}
	}
	s += g.Pd * w["dps"]
	v.extra = len(g.Fx) > 0 && g.Pd == 0
	v.main, v.off = s, s
	if len(g.D) == 4 {
		dps := g.D[3]
		if g.S == 15 || g.S == 25 || g.S == 26 {
			v.main += dps * w["rdps"]
		} else {
			f := 1.0
			if p, ok := b.Pref[strconv.Itoa(g.K)]; ok {
				f = p
			}
			v.main += dps * w["dps"] * f
			v.off += dps * w["odps"]
		}
	}
	v.ok = true
	return
}

func slotsOf(inv int) []int {
	switch inv {
	case 1, 2, 3, 5, 6, 7, 8, 9, 10:
		return []int{inv}
	case 20:
		return []int{5}
	case 11:
		return []int{11, 12}
	case 12:
		return []int{13, 14}
	case 16:
		return []int{15}
	case 15, 25, 26, 28:
		return []int{18}
	}
	return nil
}
func handItem(inv int) bool {
	return inv == 13 || inv == 14 || inv == 17 || inv == 21 || inv == 22 || inv == 23
}

// Rater compares items with what a character wears and carries, for one specialization.
type Rater struct {
	d      *DB
	c      *Char
	cl     *gClass
	b      *gBuild
	w      map[string]float64
	per    float64
	Unit   string
	inUse  int
	modes  map[string]bool
	slot   map[int]float64 // worn, by slot
	hands  handSet
	owned  []int
	hOwned handSet
	cache  map[int]value
}
type handSet struct {
	main, off int
	v         float64
}

func (d *DB) rater(c *Char, b *gBuild) *Rater {
	if c == nil || b == nil || d.class(c.Class) == nil {
		return nil
	}
	r := &Rater{d: d, c: c, cl: d.class(c.Class), b: b, w: b.weights(c.Level), inUse: -1, modes: map[string]bool{}, slot: map[int]float64{}, cache: map[int]value{}}
	r.Unit, r.per = b.unit(c.Level)
	mh, oh := d.g.Items[strconv.Itoa(c.Equip[16])], d.g.Items[strconv.Itoa(c.Equip[17])]
	for _, h := range b.Hands {
		r.modes[h] = true
	}
	if mh != nil { // what is worn now is always a valid way to fight, also while levelling
		r.inUse = mh.K
		if mh.S == 17 {
			r.modes["2h"] = true
		}
	}
	if oh != nil {
		r.modes[map[bool]string{true: "dual", false: map[int]string{14: "shield"}[oh.S]}[oh.C == 2]] = true
		if oh.S == 23 {
			r.modes["off"] = true
		}
	}
	for s := range 19 {
		if id := c.Equip[s]; id != 0 {
			r.slot[s] = r.val(id).main
		}
	}
	r.hands = handSet{main: c.Equip[16], off: c.Equip[17]}
	if r.hands.main != 0 {
		r.hands.v += r.val(r.hands.main).main
	}
	if r.hands.off != 0 {
		r.hands.v += r.val(r.hands.off).off
	}
	seen := map[int]bool{}
	for _, m := range []map[int]int{c.Worn(), c.Bag, c.Bank} {
		for _, id := range sortedKeys(m) {
			if !seen[id] && r.usable(id) {
				r.owned = append(r.owned, id)
			}
			seen[id] = true
		}
	}
	r.hOwned = r.hands
	for _, id := range r.owned {
		if handItem(r.d.g.Items[strconv.Itoa(id)].S) {
			if h := r.bestHands(id); h.v > r.hOwned.v+0.01 {
				r.hOwned = h
			}
		}
	}
	return r
}

// Worn turns the slots into a set of items.
func (c *Char) Worn() map[int]int {
	m := map[int]int{}
	for _, id := range c.Equip {
		if id != 0 {
			m[id]++
		}
	}
	return m
}

func (r *Rater) val(id int) value {
	if v, ok := r.cache[id]; ok {
		return v
	}
	v := r.d.value(r.c.Class, r.cl, r.b, r.c.Level, r.c.Race, id, r.inUse)
	for k, n := range r.c.Extra[id] { // random suffixes such as "of the Bear"
		v.main += r.w[k] * n
		v.off += r.w[k] * n
	}
	r.cache[id] = v
	return v
}
func (r *Rater) usable(id int) bool { v := r.val(id); return v.ok && v.min <= r.c.Level }

// bestHands is the best set that uses the given item, with everything else the character owns.
func (r *Rater) bestHands(id int) handSet {
	inv := r.d.g.Items[strconv.Itoa(id)].S
	best := handSet{v: -1}
	try := func(m, o int) {
		h := handSet{m, o, 0}
		if m != 0 {
			h.v += r.val(m).main
		}
		if o != 0 {
			h.v += r.val(o).off
		}
		if h.v > best.v {
			best = h
		}
	}
	count := func(id int) int { return r.c.Worn()[id] + r.c.Bag[id] + r.c.Bank[id] }
	offOK := func(o int) bool {
		switch r.d.g.Items[strconv.Itoa(o)].S {
		case 13, 22:
			return r.modes["dual"] && r.d.g.Items[strconv.Itoa(o)].C == 2
		case 14:
			return r.modes["shield"]
		case 23:
			return r.modes["off"] || r.modes["shield"]
		}
		return false
	}
	pool := r.owned
	if pool == nil {
		pool = []int{}
	}
	if inv == 17 {
		if r.modes["2h"] {
			try(id, 0)
		}
		return best
	}
	one := r.modes["dual"] || r.modes["shield"] || r.modes["off"]
	if (inv == 13 || inv == 21) && one {
		try(id, 0)
		for _, o := range pool {
			if offOK(o) && (o != id || count(o) > 1) {
				try(id, o)
			}
		}
	}
	if offOK(id) {
		for _, m := range pool {
			if s := r.d.g.Items[strconv.Itoa(m)].S; (s == 13 || s == 21) && (m != id || count(m) > 1) {
				try(m, id)
			}
		}
	}
	return best
}

// Gain is the answer for one item: how much better than what is worn, and whether something owned already beats it.
type Gain struct {
	V      float64 `json:"v"`              // in the unit of the build
	Over   int     `json:"over,omitempty"` // item it replaces
	Beaten int     `json:"beaten,omitempty"`
	Extra  bool    `json:"extra,omitempty"`
}

func (r *Rater) gain(id int) (Gain, bool) {
	if r == nil || !r.usable(id) || r.c.has(id) || r.c.List[id].G > 0 { // received counts as had, wherever it is now
		return Gain{}, false
	}
	inv, x := r.d.g.Items[strconv.Itoa(id)].S, r.val(id)
	round := func(f float64) float64 { return math.Floor(f/r.per*10+0.5001) / 10 }
	if handItem(inv) {
		h := r.bestHands(id)
		g := Gain{V: round(h.v - r.hands.v), Over: r.hands.main, Extra: x.extra}
		if h.main == r.hands.main || r.hands.main == 0 {
			g.Over = r.hands.off
		}
		if h.v <= r.hOwned.v+0.01 {
			g.Beaten = r.hOwned.main
			if g.Beaten == r.hands.main {
				g.Beaten = r.hOwned.off
			}
		}
		return g, h.v >= 0 && g.V > 0
	}
	sl := slotsOf(inv)
	low := sl[0]
	for _, s := range sl {
		if r.slot[s] < r.slot[low] || r.c.Equip[s] == 0 && r.c.Equip[low] != 0 {
			low = s
		}
	}
	g := Gain{V: round(x.main - r.slot[low]), Over: r.c.Equip[low], Extra: x.extra}
	if best := r.top(sl); len(best) >= len(sl) {
		if last := best[len(sl)-1]; r.val(last).main >= x.main-0.01 && r.c.Worn()[last] == 0 {
			g.Beaten = last
		} else if r.c.Worn()[best[0]] == 0 && r.val(best[0]).main >= x.main-0.01 && len(sl) == 1 {
			g.Beaten = best[0]
		}
	}
	return g, g.V > 0
}

// ownName is the name of something the character has; with a random ending it is what the game says.
func (c *Char) ownName(d *DB, id int) Name {
	if c != nil && c.Names[id] != "" {
		return Name{c.Names[id], c.Names[id]}
	}
	return d.itemName(id)
}

// areaName is the name of a zone, also of those without a map.
func (d *DB) areaName(id int) Name {
	if n, ok := d.zoneName[id]; ok {
		return n
	}
	if z := d.q.Zones[strconv.Itoa(id)]; z != nil {
		return nm(z.Name, z.Names["deDE"])
	}
	return Name{}
}

// look is the model of a boss, 0 if nobody knows.
func (b *fBoss) look() int {
	if b.Portrait != 0 {
		return b.Portrait
	}
	for _, c := range b.Creatures {
		if n := guide().Look[strconv.Itoa(c)]; n != 0 {
			return n
		}
	}
	return 0
}

func (c *Char) has(id int) bool { return c.Worn()[id]+c.Bag[id]+c.Bank[id] > 0 }

// top lists the owned items for a slot, best first; two of the same ring count twice.
func (r *Rater) top(sl []int) []int {
	var l []int
	for _, id := range r.owned {
		if s := slotsOf(r.d.g.Items[strconv.Itoa(id)].S); s != nil && s[0] == sl[0] {
			n := r.c.Worn()[id] + r.c.Bag[id] + r.c.Bank[id]
			for range min(n, len(sl)) {
				l = append(l, id)
			}
		}
	}
	sort.SliceStable(l, func(a, b int) bool { return r.val(l[a]).main > r.val(l[b]).main })
	return l
}

// ---------------------------------------------------------------- instances
type LootItem struct {
	ID     int     `json:"id"`
	Name   Name    `json:"name"`
	Q      int     `json:"q"`
	Slot   int     `json:"slot"`
	Chance float64 `json:"chance,omitempty"`
	Token  bool    `json:"token,omitempty"`
	Goal   bool    `json:"goal,omitempty"`
	Gain   *Gain   `json:"gain,omitempty"`
	Over   *Name   `json:"over,omitempty"`
	Beaten *Name   `json:"beaten,omitempty"`
	Low    bool    `json:"low,omitempty"`  // below the armor the class can wear
	Kind   string  `json:"kind,omitempty"` // what is no gear: mat, recipe, quest, other
	N      int     `json:"n,omitempty"`    // how many
	Also   []int   `json:"also,omitempty"` // the same thing under other numbers
}
type LootBoss struct {
	Name   Name       `json:"name"`
	Enc    int        `json:"enc,omitempty"`
	Look   int        `json:"look,omitempty"`
	Kind   string     `json:"kind"`
	Seen   int        `json:"seen"`
	Opt    bool       `json:"opt,omitempty"` // off the route
	Chance float64    `json:"chance"`        // that a kill drops an upgrade
	Items  []LootItem `json:"items"`
}
type LootQuest struct {
	Step  QStep      `json:"step"`
	Left  int        `json:"left"`
	Items []LootItem `json:"items"`
}
type InstView struct {
	Dungeon
	Key    string      `json:"key"`
	Reqs   []Req       `json:"reqs"`
	Bosses []LootBoss  `json:"bosses"`
	Quests []LootQuest `json:"quests"`
	Unit   string      `json:"unit"`
	Total  int         `json:"total"`
	Tally  *Tally      `json:"tally,omitempty"` // from the player's own runs
	Chance float64     `json:"chance"`          // that a run drops an upgrade, 0 to 1
	Avg    float64     `json:"avg"`             // how many it drops on average
}
type InstSum struct {
	Dungeon
	Key    string     `json:"key"`
	Ups    int        `json:"ups"`
	Goals  int        `json:"goals"`
	Fit    int        `json:"fit"`           // 0 fits the level, 1 too low, 2 too high
	Top    []LootItem `json:"top,omitempty"` // the best of it, for the card
	Chance float64    `json:"chance"`
	Avg    float64    `json:"avg"`
}

func (d *DB) instance(key string) *fInst {
	for _, i := range d.l.Instances {
		if i.Name == key {
			return i
		}
	}
	return nil
}

// instQuests: quests of this instance with a reward the character can still get.
func (d *DB) instQuests(c *Char, in *fInst) []int {
	var out []int
	for _, id := range d.questsIn[in.Map] {
		q := d.q.Quests[strconv.Itoa(id)]
		if d.questOK(c, q) != "" || c != nil && c.Done[id] && !q.Repeatable || c != nil && c.Level > 0 && q.Min > c.Level {
			continue
		}
		out = append(out, id)
	}
	return out
}

func rewardsOf(q *fQuest) (out []int) {
	for _, l := range [][][]int{q.Rewards, q.Choices} {
		for _, r := range l {
			out = append(out, r[0])
		}
	}
	return
}

func (d *DB) lootItem(r *Rater, c *Char, id int, chance float64) (LootItem, bool) {
	g := d.g.Items[strconv.Itoa(id)]
	if g == nil {
		return LootItem{}, false
	}
	x := LootItem{ID: id, Name: d.itemName(id), Q: g.Q, Slot: g.S, Chance: chance}
	if r != nil {
		x.Low = r.cl.lowArmor(g, r.c.Level)
	}
	if c != nil {
		_, on := c.List[id]
		x.Goal = on && !c.has(id) && c.List[id].G == 0
	}
	if gn, ok := r.gain(id); ok {
		x.Gain = &gn
		if gn.Over != 0 {
			n := c.ownName(d, gn.Over)
			x.Over = &n
		}
		if gn.Beaten != 0 {
			n := c.ownName(d, gn.Beaten)
			x.Beaten = &n
		}
	}
	return x, x.Goal || x.Gain != nil
}

// sideItem is loot that is no gear: patterns, quest items, materials.
func (d *DB) sideItem(c *Char, id int, chance float64) LootItem {
	n := d.itemName(id)
	if n.En == "" {
		return LootItem{}
	}
	x := LootItem{ID: id, Name: n, Q: d.quality(id), Chance: chance, Kind: "other"}
	switch k := strconv.Itoa(id); {
	case d.g.Materials[k] != nil:
		x.Kind = "mat"
	case d.g.Ritems[k] != nil:
		x.Kind = "recipe"
	case d.q.Items[k] != nil:
		x.Kind = "quest"
	}
	if c != nil {
		_, on := c.List[id]
		x.Goal = on && !c.has(id) && c.List[id].G == 0
	}
	return x
}

// addOwn puts what the player's own runs have brought and our data does not know into the full list of a dungeon.
func (d *DB) addOwn(v *InstView, in *fInst, c *Char, r *Rater, h *History) {
	const most = 25 // of what other creatures drop there is no end
	names := map[int]string{}
	for _, run := range h.Runs {
		for _, x := range run.Drops {
			if x.Name != "" {
				names[x.ID] = x.Name
			}
		}
	}
	trash := slices.IndexFunc(v.Bosses, func(b LootBoss) bool { return b.Kind == "trash" })
	for enc, items := range v.Tally.Items {
		at := slices.IndexFunc(in.Bosses, func(b *fBoss) bool { return enc > 0 && b.Encounter == enc })
		if enc < 0 && -1-enc < len(in.Bosses) {
			at = -1 - enc
		}
		if at < 0 {
			if trash < 0 {
				trash = len(v.Bosses)
				v.Bosses = append(v.Bosses, LootBoss{Kind: "trash", Items: []LootItem{}})
			}
			at = trash
		}
		b := &v.Bosses[at]
		look := v.Bosses[at : at+1]
		if enc == 0 {
			look = v.Bosses // of other creatures only what is on nobody's list
		}
		var more []LootItem
		for id := range items {
			if slices.ContainsFunc(look, func(b LootBoss) bool {
				return slices.ContainsFunc(b.Items, func(i LootItem) bool { return i.ID == id || slices.Contains(i.Also, id) })
			}) {
				continue
			}
			i, _ := d.lootItem(r, c, id, 0)
			if i.ID == 0 {
				i = d.sideItem(c, id, 0)
			}
			if i.ID == 0 && names[id] != "" {
				i = LootItem{ID: id, Name: nm(names[id], names[id]), Q: d.quality(id), Kind: "other"}
			}
			if i.ID != 0 {
				more = append(more, i)
			}
		}
		slices.SortFunc(more, func(x, y LootItem) int {
			return cmp.Or(cmp.Compare(items[y.ID].N, items[x.ID].N), cmp.Compare(items[y.ID].Last, items[x.ID].Last), cmp.Compare(x.ID, y.ID))
		})
		b.Items = append(b.Items, more[:min(most, len(more))]...)
		sortLoot(b.Items)
	}
}

// oneEach puts together what looks the same to the player: the head of Rend Blackhand is in the game once for each quest
// that asks for it. The more likely one stands for all.
func oneEach(l []LootItem) (out []LootItem) {
	out = []LootItem{}
	for _, x := range l {
		k := slices.IndexFunc(out, func(o LootItem) bool {
			return o.Kind != "" && o.Kind != "recipe" && o.Kind != "mat" && o.Kind == x.Kind && o.Q == x.Q && o.Name.En == x.Name.En
		})
		if k < 0 {
			out = append(out, x)
			continue
		}
		o := &out[k]
		if x.Goal && !o.Goal || x.Goal == o.Goal && x.Chance > o.Chance {
			x.Also, *o = append(append([]int{}, o.Also...), o.ID), x
		} else {
			o.Also = append(o.Also, x.ID)
		}
	}
	return
}

func sortLoot(l []LootItem) {
	g := func(x LootItem) float64 {
		if x.Gain == nil {
			return -1
		}
		if x.Beaten != nil {
			return x.Gain.V / 1e4
		}
		return x.Gain.V
	}
	sort.SliceStable(l, func(a, b int) bool { return g(l[a]) > g(l[b]) })
}

// instView: with all, also what is of no use to the character, for the live page.
func (d *DB) instView(c *Char, r *Rater, in *fInst, all bool) *InstView {
	v := &InstView{Dungeon: *d.dungeonOf(in, -1), Key: in.Name, Reqs: []Req{}, Bosses: []LootBoss{}, Quests: []LootQuest{}}
	if r != nil {
		v.Unit = r.Unit
		p, a := d.runChance(in, upgradeFor(r))
		v.Chance, v.Avg = round2(p), round2(a)
	}
	if in.Min > 1 {
		q := levelReq(c, in.Min, "dungeon")
		if in.Kind == "raid" {
			q.Note = "raid"
		} else if q.S == "miss" {
			q.S = "note"
		}
		v.Reqs = append(v.Reqs, q)
	}
	v.Reqs = append(v.Reqs, d.access(c, drop{inst: in, boss: len(in.Bosses)})...)
	seen := map[int]bool{}
	for bi, b := range in.Bosses {
		d.missingBoss(b)
		x := LootBoss{Name: nm(b.Name, b.Names["deDE"]), Enc: b.Encounter, Look: b.look(), Kind: b.Kind, Seen: b.Seen, Items: []LootItem{}}
		for _, l := range d.bossLoot[instRef{in, bi}] {
			i, ok := d.lootItem(r, c, l.id, l.chance)
			if all && i.ID == 0 {
				i = d.sideItem(c, l.id, l.chance)
			}
			if ok || all && i.ID != 0 {
				i.Token = l.token
				x.Items = append(x.Items, i)
				if i.Gain != nil && i.Beaten == nil && !seen[l.id] {
					v.Total++
				}
				seen[l.id] = true
			}
		}
		x.Items = oneEach(x.Items)
		sortLoot(x.Items)
		x.Opt = b.Kind == "boss" && !onRoute(in, b)
		if b.Kind == "boss" || b.Kind == "rare" {
			p, _ := d.chanceOf(in, bi, upgradeFor(r))
			x.Chance = round2(p)
		}
		v.Bosses = append(v.Bosses, x)
	}
	for _, id := range d.instQuests(c, in) {
		x := LootQuest{}
		for _, it := range rewardsOf(d.q.Quests[strconv.Itoa(id)]) {
			if i, ok := d.lootItem(r, c, it, 0); ok {
				x.Items = append(x.Items, i)
				if i.Gain != nil && i.Beaten == nil && !seen[it] {
					v.Total++
				}
				seen[it] = true
			}
		}
		if x.Items == nil {
			continue
		}
		sortLoot(x.Items)
		ch := d.chain(c, id)
		x.Step = ch[len(ch)-1]
		for _, s := range ch[:len(ch)-1] {
			if s.S != "done" {
				x.Left++
			}
		}
		v.Quests = append(v.Quests, x)
	}
	return v
}

func (d *DB) instList(c *Char, r *Rater) []InstSum {
	out := []InstSum{}
	for _, in := range d.l.Instances {
		s := InstSum{Dungeon: *d.dungeonOf(in, -1), Key: in.Name}
		if c != nil && c.Level > 0 {
			if c.Level < in.Min {
				s.Fit = 2
			} else if c.Level > in.Max && in.Kind != "raid" {
				s.Fit = 1
			}
		}
		ids := map[int]bool{}
		for bi := range in.Bosses {
			for _, l := range d.bossLoot[instRef{in, bi}] {
				ids[l.id] = true
			}
		}
		for _, q := range d.instQuests(c, in) {
			for _, it := range rewardsOf(d.q.Quests[strconv.Itoa(q)]) {
				ids[it] = true
			}
		}
		best := map[int]float64{}
		for id := range ids {
			if g, ok := r.gain(id); ok && g.Beaten == 0 {
				s.Ups++
				best[id] = g.V
			}
			if c != nil && !c.has(id) {
				if e, on := c.List[id]; on && e.G == 0 {
					s.Goals++
				}
			}
		}
		l := sortedKeys(best)
		sort.SliceStable(l, func(i, j int) bool { return best[l[i]] > best[l[j]] })
		for i, id := range l {
			if i < 4 {
				x, _ := d.lootItem(r, c, id, 0)
				s.Top = append(s.Top, x)
			}
		}
		p, a := d.runChance(in, upgradeFor(r))
		s.Chance, s.Avg = round2(p), round2(a)
		out = append(out, s)
	}
	return out
}

// ---------------------------------------------------------------- the character page
type SlotView struct {
	Slot   int     `json:"slot"`
	ID     int     `json:"id,omitempty"`
	Name   *Name   `json:"name,omitempty"`
	Q      int     `json:"q"`
	IL     int     `json:"il"`
	V      float64 `json:"v"`
	Pic    int     `json:"pic,omitempty"`
	Better *struct {
		ID   int     `json:"id"`
		Name Name    `json:"name"`
		Q    int     `json:"q"`
		Bank bool    `json:"bank"`
		V    float64 `json:"v"`
	} `json:"better,omitempty"`
}

func (d *DB) character(r *Rater, look map[int]gMat) []SlotView {
	out := []SlotView{}
	if r == nil {
		return out
	}
	worth := r.per / 2      // less than half a point is not worth a word
	better := map[int]int{} // slot -> item
	val := map[int]float64{}
	for _, sl := range [][]int{{1}, {2}, {3}, {15}, {5}, {9}, {10}, {6}, {7}, {8}, {11, 12}, {13, 14}, {18}} {
		best := r.top(sl)
		if len(best) > len(sl) {
			best = best[:len(sl)]
		}
		worn := r.c.Worn()
		var fresh []int // best items that are not worn yet
		for _, id := range best {
			if worn[id] > 0 {
				worn[id]--
			} else {
				fresh = append(fresh, id)
			}
		}
		order := append([]int(nil), sl...)
		sort.SliceStable(order, func(a, b int) bool { return r.slot[order[a]] < r.slot[order[b]] })
		for i, id := range fresh {
			if x := r.val(id).main - r.slot[order[i]]; x >= worth {
				better[order[i]], val[order[i]] = id, x
			}
		}
	}
	if x := r.hOwned.v - r.hands.v; x >= worth {
		if r.hOwned.main != r.hands.main && r.hOwned.main != 0 {
			better[16], val[16] = r.hOwned.main, x
			x = 0
		}
		if r.hOwned.off != r.hands.off && r.hOwned.off != 0 {
			better[17], val[17] = r.hOwned.off, x
		}
	}
	round := func(f float64) float64 { return math.Floor(f/r.per*10+0.5001) / 10 }
	for _, s := range []int{1, 2, 3, 15, 5, 4, 19, 9, 10, 6, 7, 8, 11, 12, 13, 14, 16, 17, 18} {
		v := SlotView{Slot: s, ID: r.c.Equip[s], V: round(r.slot[s])}
		if s == 17 && v.ID != 0 {
			v.V = round(r.val(v.ID).off)
		}
		if v.ID != 0 {
			n := r.c.ownName(d, v.ID)
			v.Name = &n
			if g := d.g.Items[strconv.Itoa(v.ID)]; g != nil {
				v.Q, v.IL = g.Q, g.IL
			} else {
				v.Q = 1
				if x, ok := look[s]; ok && r.c.Equip[s] == v.ID && x.N != "" { // the game told its name
					v.Name, v.Q, v.Pic = &Name{x.N, x.N}, x.Q, x.Ic
				}
			}
		}
		if id := better[s]; id != 0 {
			v.Better = &struct {
				ID   int     `json:"id"`
				Name Name    `json:"name"`
				Q    int     `json:"q"`
				Bank bool    `json:"bank"`
				V    float64 `json:"v"`
			}{id, r.c.ownName(d, id), d.g.Items[strconv.Itoa(id)].Q, r.c.Bag[id] == 0 && r.c.Bank[id] > 0, round(val[s])}
		}
		out = append(out, v)
	}
	return out
}

// ---------------------------------------------------------------- files for the addon
// indexLua: names of all items for the search in the game, plus the ids worth counting in the bank.
func (d *DB) indexLua() []byte {
	var b bytes.Buffer
	b.WriteString("-- Written by the GearCompass app. Item names: Zenial Gear Data (GPL-3.0).\nlocal _, ns = ...\nns.factionIDs = {")
	for i, f := range d.f.Factions {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprint(&b, f.ID)
	}
	b.WriteString("}\nns.craftItems = {")
	m := map[int]bool{}
	for k := range d.g.Materials {
		m[atoi(k)] = true
	}
	for k := range d.g.Ritems {
		m[atoi(k)] = true
	}
	for _, r := range d.recipes {
		for _, x := range r.mats {
			m[x[0]] = true
		}
	}
	for i, k := range sortedKeys(m) {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprint(&b, k)
	}
	b.WriteString("}\nns.index = [==[\n")
	clean := strings.NewReplacer("\n", " ", "|", "/", "]==]", "")
	for _, e := range d.search {
		g := d.g.Items[strconv.Itoa(e.id)]
		sp := 0
		if l := d.crafted[e.id]; len(l) > 0 {
			sp = l[0]
		}
		de := g.De
		if de == g.N {
			de = ""
		}
		fmt.Fprintf(&b, "%d:%d:%d:%d:%d:%s|%s\n", e.id, g.Q, g.S, g.RL, sp, clean.Replace(g.N), clean.Replace(de))
	}
	for _, e := range d.goods {
		n, q := d.itemName(e.id), 1
		if m := d.g.Materials[strconv.Itoa(e.id)]; m != nil && m.Q > 0 {
			q = m.Q
		} else if m := d.g.Ritems[strconv.Itoa(e.id)]; m != nil && m.Q > 0 {
			q = m.Q
		}
		de := n.De
		if de == n.En {
			de = ""
		}
		fmt.Fprintf(&b, "%d:%d:0:0:0:%s|%s\n", e.id, q, clean.Replace(n.En), clean.Replace(de))
	}
	b.WriteString("]==]\n")
	return b.Bytes()
}

// what a random ending can add; the addon reads the same (SUFFIX in Core.lua)
var suffixStats = []string{"str", "agi", "sta", "int", "spi", "ap", "rap", "sp", "heal", "mp5", "hp5", "sp_arcane", "sp_fire", "sp_frost", "sp_holy", "sp_nature", "sp_shadow"}

// dataLua: loot of every instance, and what each item is worth for the specializations of the synced characters.
func (d *DB) dataLua(chars map[string]*Char, loadouts func(*Char) []*Loadout) []byte {
	var b bytes.Buffer
	q := luaQuote
	b.WriteString("-- Written by the GearCompass app. Do not edit.\nGearCompass_Data = {\ninst = {\n")
	for _, in := range d.l.Instances {
		fmt.Fprintf(&b, "{ map = %d, en = %s, de = %s, min = %d, max = %d, raid = %t,", in.Map, q(in.Name), q(nm(in.Name, in.Names["deDE"]).De), in.Min, in.Max, in.Kind == "raid")
		if g := guide().Inst[in.Name]; g != nil {
			z := d.areaName(g.Zone)
			fmt.Fprintf(&b, " art = %d, wide = %t, z = %s, zd = %s,", g.Load, g.Load > 1e6, q(z.En), q(z.De))
		}
		b.WriteString(" b = {\n")
		for bi, x := range in.Bosses {
			var l []string
			for _, e := range d.bossLoot[instRef{in, bi}] {
				if d.g.Items[strconv.Itoa(e.id)] != nil {
					ch := strconv.FormatFloat(e.chance, 'f', -1, 64)
					if e.token {
						ch = "-1"
					}
					l = append(l, strconv.Itoa(e.id), ch)
				}
			}
			if len(l) > 0 {
				more := "" // for the chance of a run: how often the boss is in it, pieces per kill, and kills this is known from
				if r := d.rate(in, bi); r > 0 {
					drops, kills := d.dropsOf(in, bi)
					more = fmt.Sprintf(" r = %.4g, d = %g, s = %g,", r, drops, kills)
				}
				fmt.Fprintf(&b, " { en = %s, de = %s, k = %s, look = %d,%s %s },\n", q(x.Name), q(nm(x.Name, x.Names["deDE"]).De), q(x.Kind), x.look(), more, strings.Join(l, ","))
			}
		}
		b.WriteString("}, q = {\n")
		for _, id := range d.questsIn[in.Map] {
			x := d.q.Quests[strconv.Itoa(id)]
			var l []string
			for _, it := range rewardsOf(x) {
				if d.g.Items[strconv.Itoa(it)] != nil {
					l = append(l, strconv.Itoa(it))
				}
			}
			if len(l) > 0 {
				n := d.questName(id)
				fmt.Fprintf(&b, " { id = %d, en = %s, de = %s, side = %d, cl = %d, min = %d, rep = %t, %s },\n", id, q(n.En), q(n.De), x.Side, x.Classes, x.Min, x.Repeatable, strings.Join(l, ","))
			}
		}
		b.WriteString("} },\n")
	}
	b.WriteString("},\nchars = {\n")
	var keys []string
	for k := range chars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		c := chars[k]
		cl := d.class(c.Class)
		if cl == nil {
			continue
		}
		fmt.Fprintf(&b, "[%s] = { top = %t,\n", q(k), c.Level >= 60)
		// loadouts of the same specialization share their numbers, unless the kind of weapon makes a difference
		known, at := map[string]int{}, ""
		for _, l := range loadouts(c) {
			bd, r := l.b, l.r
			same := fmt.Sprint(bd.ID, r.inUse)
			if known[same] == 0 {
				known[same] = len(known) + 1
			} else {
				at += fmt.Sprintf(" [%s] = %d,", q(l.Key), known[same])
				continue
			}
			at += fmt.Sprintf(" [%s] = %d,", q(l.Key), known[same])
			fmt.Fprintf(&b, "{ id = %s, en = %s, de = %s, unit = %s, per = %g, hands = {", q(bd.ID), q(bd.N), q(bd.De), q(r.Unit), r.per)
			for _, h := range bd.Hands {
				fmt.Fprintf(&b, " [%s] = true,", q(h))
			}
			b.WriteString(" }, w = {")
			for _, s := range suffixStats {
				if r.w[s] != 0 {
					fmt.Fprintf(&b, " %s = %g,", s, r.w[s])
				}
			}
			b.WriteString(" },\nv = \"")
			for _, e := range d.search {
				if v := d.value(c.Class, cl, bd, c.Level, c.Race, e.id, r.inUse); v.ok && v.main > 0 {
					fmt.Fprintf(&b, "%d:%d:%.4f:%.4f;", e.id, v.min, v.main, v.off)
				}
			}
			b.WriteString("\" },\n")
		}
		fmt.Fprintf(&b, "at = {%s } },\n", at)
	}
	b.WriteString("} }\n")
	return b.Bytes()
}
