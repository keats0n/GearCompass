package main

import (
	"sort"
	"strconv"
	"strings"
)

// What Forever does not have yet. The gear data knows everything the original game had, also what belongs to raids that
// are not open, to bosses out in the world that nobody has met, and to quests the data of Forever does not list.
// Everything here follows from the data: once a raid opens and shows up in it, its loot is back by itself.
// A name says where it belongs; an empty one that nobody has seen it so far.

// notYet closes drops that only the data of the original game knows. battle: bosses of a battleground, which is open.
func (d *DB) notYet(x *drop, g *gNpc) {
	const battle = 2597
	switch {
	case x.closed != nil || x.conf == "token":
	case x.kind == "world":
		if x.lo > 60 { // creatures this strong are only found in raids, and their loot is part of the lists we have
			x.closed = &Name{}
		}
	case x.inst != nil:
		if x.inst.Kind == "raid" && x.boss >= 0 && len(x.inst.Bosses[x.boss].Loot) > 0 && x.conf == "classic" {
			x.closed = &Name{} // the raid is open and this is not on its list
		}
	case g != nil && g.R == 3 && g.Z != battle && (x.place == nil || x.place.Inst == 0) && !d.asked()["n"+strconv.Itoa(x.id)]:
		x.closed = &Name{}
	}
}

// asked: creatures that quests of Forever send people to.
func (d *DB) asked() map[string]bool {
	if d.wanted == nil {
		d.wanted = map[string]bool{}
		for k, g := range guide().Quests {
			if d.q.Quests[k] == nil {
				continue
			}
			for _, l := range g.From {
				for _, r := range l {
					d.wanted[r] = true
				}
			}
		}
	}
	return d.wanted
}

// joinShut finds the items, quests and recipes that cannot be had for lack of something from a closed place. Things
// need each other in circles, so it starts with nothing within reach and adds what is, until nothing new turns up.
func (d *DB) joinShut() {
	items, quests := map[int]bool{}, map[int]bool{}
	for k := range d.g.Items {
		items[atoi(k)] = true
	}
	for k := range d.g.Ritems {
		items[atoi(k)] = true
	}
	for _, m := range []map[int][]int{d.rewards, d.crafted} {
		for it := range m {
			items[it] = true
		}
	}
	for _, l := range d.rewards {
		for _, q := range l {
			quests[q] = true
			for _, it := range d.asks(q) {
				items[it] = true
			}
		}
	}
	for _, r := range d.recipes {
		for _, i := range r.recipeItems {
			items[i] = true
		}
		for _, m := range r.mats {
			items[m[0]] = true
		}
	}
	d.itemGone, d.gone, d.craftGone = map[int]*Name{}, map[int]*Name{}, map[int]*Name{}
	is, qs, rs := sortedKeys(items), sortedKeys(quests), sortedKeys(d.recipes)
	for _, x := range []struct {
		m map[int]*Name
		l []int
	}{{d.itemGone, is}, {d.gone, qs}, {d.craftGone, rs}} {
		for _, id := range x.l {
			x.m[id] = &Name{}
		}
	}
	for more := true; more; {
		more = false
		for _, x := range []struct {
			m map[int]*Name
			l []int
			f func(int) *Name
		}{{d.itemGone, is, d.itemShut}, {d.gone, qs, d.questShut}, {d.craftGone, rs, d.recipeShut}} {
			for _, id := range x.l {
				was := x.m[id]
				if was == nil {
					continue
				}
				now := x.f(id)
				if now == nil {
					delete(x.m, id)
					more = true
				} else if now.En != was.En && was.En == "" {
					x.m[id], more = now, true
				}
			}
		}
	}
	d.joinTwins()
}

// joinTwins: Forever made the second dungeon sets anew, several per class. The old pieces lead to the new ones.
func (d *DB) joinTwins() {
	d.twin = map[int]int{}
	name := map[string]int{}
	fresh := []int{}
	for k := range d.de.T05 {
		if g := d.g.Items[k]; g != nil {
			name[g.N] = atoi(k)
			fresh = append(fresh, atoi(k))
		}
	}
	sort.Ints(fresh)
	left := map[int][]int{}
	sib := map[int]int{} // old set -> one of its new pieces
	for k, g := range d.g.Items {
		if id := atoi(k); d.itemGone[id] != nil && g.Set != 0 {
			if t := name[g.N]; t != 0 {
				d.twin[id] = t
				sib[g.Set] = max(sib[g.Set], t)
			} else {
				left[g.Set] = append(left[g.Set], id)
			}
		}
	}
	for set, l := range left {
		if sib[set] == 0 {
			continue
		}
		for _, id := range l {
			best := 0
			for _, t := range fresh { // the pieces of one set have neighbouring numbers
				if equipSlot(d.g.Items[strconv.Itoa(t)].S) == equipSlot(d.g.Items[strconv.Itoa(id)].S) && abs(t-sib[set]) < 8 && (best == 0 || abs(t-sib[set]) < abs(best-sib[set])) {
					best = t
				}
			}
			if best != 0 {
				d.twin[id] = best
			}
		}
	}
}
func abs(n int) int { return max(n, -n) }

func better(a, b *Name) *Name { // the one that has a name
	if a == nil || a.En == "" && b != nil {
		return b
	}
	return a
}

// asks lists the items a quest wants.
func (d *DB) asks(id int) (out []int) {
	k := strconv.Itoa(id)
	ob := [][]any(nil)
	if g := guide().Quests[k]; g != nil {
		ob = g.Ob
	}
	if q := d.q.Quests[k]; q != nil && len(q.Objectives) > 0 {
		ob = q.Objectives
	}
	for _, o := range ob {
		if len(o) > 1 && str(o[0]) == "item" {
			out = append(out, anyInt(o[1]))
		}
	}
	return
}

// questShut: where a quest or what it asks for belongs, nil if it can be done.
func (d *DB) questShut(id int) (n *Name) {
	k := strconv.Itoa(id)
	if g := d.g.Quests[k]; d.q.Quests[k] == nil && !d.t05quest[id] && (g == nil || !strings.Contains(g.N, " Tickets - ")) { // tickets: the prizes of the Darkmoon Faire, which the lists of quests leave out
		n = &Name{}
		if g != nil {
			n = better(n, d.raidZone(g.Z))
		}
	}
	for _, it := range d.asks(id) {
		x := d.itemGone[it]
		if x == nil && len(d.drops[it])+len(d.rewards[it])+len(d.vendors[it])+len(d.crafted[it]) == 0 {
			if g := guide().Quests[k]; g != nil {
				x = d.refsShut(g.From[strconv.Itoa(it)])
			}
		}
		if x != nil && (x.En != "" || d.q.Quests[k] == nil) { // a quest that Forever lists needs a better reason than doubt
			n = better(n, x)
		}
	}
	return
}

// raidZone is the name of a raid that is not open, for its zone.
func (d *DB) raidZone(z int) *Name {
	g := d.g.Zones[strconv.Itoa(z)]
	if g == nil {
		return nil
	}
	for k, i := range d.g.Instances {
		if i.Raid != 0 && (strings.Contains(i.N, g.N) || strings.Contains(g.N, i.N)) && !d.openInst(atoi(k)) {
			n := nm(g.N, g.De)
			return &n
		}
	}
	return nil
}

// refsShut: all of these creatures are in places that are not open.
func (d *DB) refsShut(refs []string) (at *Name) {
	for _, r := range refs {
		if len(r) < 2 {
			return nil
		}
		_, p, _ := d.thing(r[0] == 'o', atoi(r[1:]))
		if p == nil || p.Inst == 0 || d.openInst(p.Inst) {
			return nil
		}
		z := p.Zone
		at = &z
	}
	return
}

// itemShut: an item that can only come from closed places. nil also if nobody knows where it comes from.
func (d *DB) itemShut(id int) *Name {
	k := strconv.Itoa(id)
	if g := d.g.Materials[k]; g != nil && (g.Vp > 0 || d.farm.Items[k] == nil && d.how(id) != "") || d.l.Pvp[k] != nil {
		return nil
	}
	var n *Name
	doubt := false // creatures whose place nobody has written down
	for _, x := range d.drops[id] {
		if x.closed != nil {
			n = better(n, x.closed)
		} else if x.kind == "npc" && x.inst == nil && x.place == nil && x.conf != "seen" {
			doubt = true
		} else {
			return nil
		}
	}
	if f := d.farm.Items[k]; f != nil {
		if len(f.O)+len(f.V) > 0 {
			return nil
		}
		for _, l := range append(append([][2]int{}, f.D...), f.S...) {
			_, p, _ := d.thing(false, l[0])
			if p == nil {
				doubt = true
			} else if p.Inst == 0 || d.openInst(p.Inst) {
				return nil
			} else {
				z := p.Zone
				n = better(n, &z)
			}
		}
	}
	for _, q := range d.rewards[id] {
		x := d.gone[q]
		if x == nil {
			return nil
		}
		n = better(n, x)
	}
	for _, v := range d.vendors[id] {
		if !d.noSeller(v) {
			return nil
		}
		n = better(n, &Name{})
	}
	for _, sp := range d.crafted[id] {
		x := d.craftGone[sp]
		if x == nil {
			return nil
		}
		n = better(n, x)
	}
	if doubt && n != nil && n.En == "" {
		return nil
	}
	return n
}

// recipeShut: nobody can learn it yet, or a material is out of reach.
func (d *DB) recipeShut(sp int) (n *Name) {
	r := d.recipes[sp]
	if !r.auto && !r.trained && len(r.recipeItems) > 0 {
		for _, i := range r.recipeItems {
			x := d.itemGone[i]
			if x == nil {
				n = nil
				break
			}
			n = better(n, x)
		}
	}
	for _, m := range r.mats {
		if x := d.itemGone[m[0]]; x != nil {
			n = better(n, x)
		}
	}
	return
}

// noSeller: known only by the reputation it takes, of a faction none of whose vendors is in the game.
func (d *DB) noSeller(v vendorRef) bool {
	f := d.factions[v.faction]
	return v.npc == 0 && f != nil && len(f.Vendors) == 0 && f.Header == nil && f.Side == 0
}
