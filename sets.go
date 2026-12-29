package main

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// GearSet is one of the sets saved in the game's character window.
type GearSet struct {
	Name  string
	Icon  int // number of the picture file
	On    bool
	Spec  int // specialization the player linked to it in the game, if any
	Items map[int]int
	Skip  map[int]bool // slots the set leaves alone
}

// Loadout is what upgrades are worked out for: the gear on the character or a saved set, seen by one specialization.
type Loadout struct {
	Key   string // "" worn, "2" worn, for the second specialization, "=name" a saved set, "@id" worn, for any other one
	Name  string // of the set
	Icon  int
	On    bool    // this is what the character wears
	Auto  bool    // the specialization was not chosen by hand
	guess *gBuild // what it would be then
	Gone  int     // pieces that are neither in the bags nor in the bank any more
	b     *gBuild
	r     *Rater
}

// worth tells how much of an upgrade an item on the list is: for the gear the window looks at, and if it is none there, for
// another gear of the player. Lists often hold things for both specializations.
func (v *ItemView) worth(d *DB, c *Char, at *Loadout, all []*Loadout) {
	if v.Mat || v.State == "owned" {
		return
	}
	for _, l := range append([]*Loadout{at}, all...) {
		g, ok := l.r.gain(v.ID)
		if !ok || g.Beaten != 0 && v.Gain != nil {
			continue
		}
		v.Gain, v.Unit, v.Beaten, v.Off = &g, l.r.Unit, nil, nil
		if l.b != at.b {
			n := nm(l.b.N, l.b.De)
			v.Off = &n
		}
		if g.Beaten == 0 {
			return
		}
		n := c.ownName(d, g.Beaten)
		v.Beaten = &n
	}
}

func (l *Loadout) label() Name {
	if l.Name != "" {
		return Name{l.Name, l.Name}
	}
	return nm(l.b.N, l.b.De)
}

// how players call their specializations; the beginning of a word is enough, but up to three letters have to be the whole word
var specWords = map[string]string{
	"restoration": "resto heal heil wieder rdruid rsham", "elemental": "ele elem", "enhancement": "enh enha verst melee nahk",
	"holy": "holy heal heil", "discipline": "disc diszi disz", "shadow": "shadow schatten",
	"balance": "balance gleich moonkin boomkin eule", "feral-cat": "cat kitty katze feral dps", "feral-bear": "bear bar baren tank",
	"protection": "prot tank schutz def deff", "retribution": "ret retri vergelt", "arms": "arms waffen ms", "fury": "fury furor",
	"arcane": "arcane arkan", "fire": "fire feuer", "frost": "frost", "assassination": "assa meuch mutil", "combat": "combat kampf",
	"subtlety": "sub subt tausch", "beast-mastery": "beast bm tierh", "marksmanship": "mark mm treff", "survival": "surv sv uberl",
	"affliction": "affli gebrech", "demonology": "demo damo", "destruction": "destro zerst",
}

// namedBuild is the specialization the name of a set speaks of, if any.
func namedBuild(cl *gClass, name string) *gBuild {
	words := strings.FieldsFunc(fold(name), func(r rune) bool { return !unicode.IsLetter(r) })
	for _, b := range cl.Builds {
		for _, k := range strings.Fields(specWords[b.ID]) {
			for _, w := range words {
				if w == k || len(k) > 3 && strings.HasPrefix(w, k) {
					return b
				}
			}
		}
	}
	return nil
}

// mendSets runs once. Up to 1.1.2 a look at a set as another specialization stuck to the set without a word about it.
// Where the name of the set plainly says something else, the name counts again.
func (a *App) mendSets() {
	if a.cfg.SetsMended || a.sv == nil || len(a.sv.chars) == 0 {
		return
	}
	for key, sets := range a.cfg.Sets {
		c := a.sv.chars[key]
		if c == nil {
			continue
		}
		if cl := a.db.class(c.Class); cl != nil {
			for name, id := range sets {
				if b := namedBuild(cl, name); b != nil && b.ID != id {
					delete(sets, name)
				}
			}
		}
	}
	a.cfg.SetsMended = true
	a.save()
}

// setBuild finds the specialization a set is meant for: chosen here, linked in the game, or taken from its name.
func setBuild(cl *gClass, s *GearSet, chosen string, main *gBuild) (b *gBuild, auto bool) {
	for _, b := range cl.Builds {
		if b.ID == chosen {
			return b, false
		}
	}
	if b := namedBuild(cl, s.Name); b != nil {
		return b, true
	}
	if s.Spec > 0 {
		if main != nil && main.Tree == s.Spec {
			return main, true
		}
		for _, b := range cl.Builds {
			if b.Tree == s.Spec {
				return b, true
			}
		}
	}
	return main, true
}

// wearing is the character as if it had a set on; what it wears instead goes to the bags.
func (c *Char) wearing(s *GearSet) (v *Char, gone []int) {
	x := *c
	x.Equip, x.Bag, x.Bank = map[int]int{}, map[int]int{}, map[int]int{}
	for id, n := range c.Bag {
		x.Bag[id] += n
	}
	for id, n := range c.Bank {
		x.Bank[id] += n
	}
	for _, id := range c.Equip {
		if id != 0 {
			x.Bag[id]++
		}
	}
	for slot := 1; slot <= 19; slot++ {
		id := s.Items[slot]
		if s.Skip[slot] {
			id = c.Equip[slot]
		}
		switch {
		case id == 0:
			continue
		case x.Bag[id] > 0:
			x.Bag[id]--
		case x.Bank[id] > 0:
			x.Bank[id]--
		case len(c.Bank) > 0: // sold or thrown away; without a look into the bank nobody can tell
			gone = append(gone, slot)
			continue
		}
		x.Equip[slot] = id
	}
	for _, m := range []map[int]int{x.Bag, x.Bank} {
		for id, n := range m {
			if n <= 0 {
				delete(m, id)
			}
		}
	}
	return &x, gone
}

// loadouts lists what the player can choose from, the worn gear first unless it is one of the sets.
func (d *DB) loadouts(c *Char, specs [2]string, sets map[string]string) []*Loadout {
	cl := d.class(c.Class)
	if cl == nil {
		return nil
	}
	b, auto := d.specs(c, specs)
	var out []*Loadout
	on, second := false, b[1] != nil
	for i := range c.Sets {
		s := &c.Sets[i]
		l := &Loadout{Key: "=" + s.Name, Name: s.Name, Icon: s.Icon, On: s.On && !on}
		l.b, l.Auto = setBuild(cl, s, sets[s.Name], b[0])
		l.guess, _ = setBuild(cl, s, "", b[0])
		v := c
		if !l.On {
			var gone []int
			v, gone = c.wearing(s)
			l.Gone = len(gone)
		}
		l.r = d.rater(v, l.b)
		on = on || l.On
		second = second && l.b != b[1]
		out = append(out, l)
	}
	if !on {
		out = append([]*Loadout{{On: true, Auto: auto || specs[0] == "", b: b[0], r: d.rater(c, b[0])}}, out...)
	}
	if second {
		out = append(out, &Loadout{Key: "2", b: b[1], r: d.rater(c, b[1])})
	}
	return out
}

// others are the specializations of the class that none of the loadouts is for.
func (d *DB) others(c *Char, l []*Loadout) (out []*gBuild) {
	cl := d.class(c.Class)
	if cl == nil {
		return
	}
	for _, b := range cl.Builds {
		if !slices.ContainsFunc(l, func(x *Loadout) bool { return x.b == b }) {
			out = append(out, b)
		}
	}
	return
}

// options are the loadouts, and one more if key asks for a specialization that is not among them.
func (a *App) options(c *Char, key string) []*Loadout {
	l := a.loadouts(c)
	if id, ok := strings.CutPrefix(key, "@"); ok {
		for _, b := range a.db.others(c, l) {
			if b.ID == id {
				l = append(l, &Loadout{Key: key, b: b, r: a.db.rater(c, b)})
			}
		}
	}
	return l
}

// pickLoadout: the chosen one, or what the character wears.
func pickLoadout(l []*Loadout, key string) *Loadout {
	var worn *Loadout
	for _, x := range l {
		if key != "" && x.Key == key {
			return x
		}
		if x.On && worn == nil {
			worn = x
		}
	}
	return worn
}

// ---------------------------------------------------------------- upgrades slot by slot
type SlotUp struct {
	LootItem
	At    int    `json:"at"` // slot of the character window; rings, trinkets and weapons under their first one
	State string `json:"state"`
	Way   *Way   `json:"way"`
	Bis   bool   `json:"bis,omitempty"` // a pick of the BiS list
}

func (d *DB) slotUp(c *Char, li LootItem) (SlotUp, bool) {
	v := d.view(c, li.ID)
	if len(v.Ways) == 0 || v.Ways[0].Block != "" {
		return SlotUp{}, false
	}
	w := v.Ways[0]
	w.Quests, w.Mats, w.Pats, w.Train = nil, nil, nil, nil
	return SlotUp{LootItem: li, At: equipSlot(li.Slot), State: v.State, Way: &w}, true
}

// bisUps are the picks of the BiS list that the character does not have and that improve on what it wears.
func (d *DB) bisUps(c *Char, r *Rater, build string, phase int) ([]SlotUp, bool) {
	out := []SlotUp{}
	slots, n := d.bis(c, r, c.Class, build, phase)
	for _, s := range slots {
		for _, x := range s.Items {
			if !x.Pick || x.State == "owned" || x.Gain == nil || x.Gain.Beaten != 0 {
				continue
			}
			if u, ok := d.slotUp(c, x.LootItem); ok {
				u.Bis = true
				out = append(out, u)
			}
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Gain.V > out[b].Gain.V })
	return out, n > 0
}

func equipSlot(inv int) int {
	if s := slotsOf(inv); s != nil {
		return s[0]
	}
	if inv == 14 || inv == 22 || inv == 23 {
		return 17
	}
	return 16
}

// slotUps: the best thing one can get for every slot, or the best ones for a single slot.
func (d *DB) slotUps(c *Char, r *Rater, slot int) []SlotUp {
	out := []SlotUp{}
	if c == nil || r == nil {
		return out
	}
	var l []LootItem
	for _, e := range d.search {
		if slot != 0 && equipSlot(d.g.Items[strconv.Itoa(e.id)].S) != slot {
			continue
		}
		if g, ok := r.gain(e.id); !ok || g.Beaten != 0 {
			continue
		}
		if li, ok := d.lootItem(r, c, e.id, 0); ok && li.Gain != nil {
			l = append(l, li)
		}
	}
	sort.SliceStable(l, func(a, b int) bool { return l[a].Gain.V > l[b].Gain.V })
	have := map[int]int{}
	for _, li := range l {
		at := equipSlot(li.Slot)
		if slot == 0 && have[at] > 0 {
			continue
		}
		u, ok := d.slotUp(c, li)
		if !ok {
			continue
		}
		have[at]++
		out = append(out, u)
		if len(out) == 25 {
			break
		}
	}
	return out
}
