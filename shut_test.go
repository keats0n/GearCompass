package main

import (
	"reflect"
	"strconv"
	"testing"
)

// What Forever does not have yet must not be offered, and what it has must not be hidden.
func TestNotYet(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	horde := &Char{Class: 7, Race: 8, Level: 60, Side: 2, HasQuests: true, List: map[int]Entry{}}
	for _, x := range []struct {
		id    int
		where string // the raid it belongs to
		name  string
	}{
		{22465, "Naxxramas", "Earthshatter Legguards"}, {21372, "Ahn'Qiraj", "Stormcaller's Diadem"}, {20581, "", "Staff of Rampant Growth"}, {19019, "", "Thunderfury"},
		{16947, "", "Helmet of Ten Storms"}, {23664, "", "Pauldrons of Elemental Fury"}, {16838, "", "Earthfury Belt"}, {19162, "Molten Core", "Corehound Belt"},
	} {
		v := d.view(horde, x.id)
		if v.State != "closed" || v.Ways[0].Closed == nil || v.Ways[0].Closed.En != x.where {
			t.Errorf("%s: %s, %+v", x.name, v.State, v.Ways[0].Closed)
		}
		if w := v.Ways[0]; w.short(true) == "" || w.short(false) == "" {
			t.Errorf("%s: nothing to say about it", x.name)
		}
	}
	for id, name := range map[int]string{19426: "Orb of the Darkmoon", 20682: "Elemental Focus Band", 227004: "Vest of The Five Thunders", 22403: "Diana's Pearl Necklace", 18510: "Hide of the Wild", 14553: "Sash of Mercy", 252561: "Living Crown"} {
		if v := d.view(horde, id); v.State == "closed" || v.State == "blocked" {
			t.Errorf("%s should be within reach: %s", name, v.State)
		}
	}
	if v := d.view(horde, 23453); v.State != "blocked" || v.Ways[0].Block != "faction" {
		t.Errorf("Grand Marshal's Tome of Restoration is not for the Horde: %s %s", v.State, v.Ways[0].Block)
	}
	if v := d.view(horde, 23469); v.Ways[0].T != "vendor" || !reflect.DeepEqual(v.Ways[0].Reqs, []Req{{K: "pvp", N: 14, S: "unknown"}}) {
		t.Errorf("High Warlord's Tome of Mending takes rank 14: %+v", v.Ways[0].Reqs)
	}
	if d.twin[22102] != 227004 || d.twin[21995] != 226857 {
		t.Errorf("old pieces of the second dungeon set: %d %d", d.twin[22102], d.twin[21995])
	}
	e, _ := loadDB("")
	if !reflect.DeepEqual(d.itemGone, e.itemGone) || !reflect.DeepEqual(d.gone, e.gone) || !reflect.DeepEqual(d.craftGone, e.craftGone) || !reflect.DeepEqual(d.twin, e.twin) {
		t.Error("loading twice gives two results")
	}
	// The BiS lists were made for Forever by three different people. If two of them name something, it exists.
	sites := map[int]map[string]bool{}
	for src, a := range d.de.Bis {
		for _, b := range a {
			for _, s := range b {
				for _, l := range s {
					for _, id := range l {
						id = max(id, -id)
						if n := d.twin[id]; n != 0 {
							id = n
						}
						if sites[id] == nil {
							sites[id] = map[string]bool{}
						}
						sites[id][src[:6]] = true
					}
				}
			}
		}
	}
	for id, s := range sites {
		if len(s) > 1 && d.itemGone[id] != nil {
			t.Errorf("%d %s is on %d lists but counts as not in the game", id, d.itemName(id).En, len(s))
		}
	}
}

// The character page and the BiS page must say the same.
func TestOneAnswer(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []int{1, 2, 3, 4, 5, 7, 8, 9, 11} {
		for side := 1; side <= 2; side++ {
			c := &Char{Class: class, Level: 60, Side: side, Equip: map[int]int{16: 943}, Bag: map[int]int{13386: 1}, Count: map[int]int{943: 1, 13386: 1}, List: map[int]Entry{}}
			for _, b := range d.class(class).Builds {
				r := d.rater(c, b)
				for phase := range 2 {
					picks := map[int]*Gain{}
					slots, _ := d.bis(c, r, class, b.ID, phase)
					for _, s := range slots {
						for _, x := range s.Items {
							if x.State == "closed" && x.Pick {
								t.Errorf("%s: %s is a pick but not in the game", b.ID, x.Name.En)
							}
							if x.Pick {
								picks[x.ID] = x.Gain
							}
						}
					}
					ups, ok := d.bisUps(c, r, b.ID, phase)
					if ok != (len(slots) > 0) || ok && len(ups) < 5 {
						t.Errorf("%d %s phase %d: %d upgrades for somebody with nothing on", class, b.ID, phase, len(ups))
					}
					for _, u := range ups {
						if g := picks[u.ID]; g == nil || g.V != u.Gain.V || !u.Bis {
							t.Errorf("%s: %s is not on the BiS page like that", b.ID, u.Name.En)
						}
					}
				}
				for _, u := range d.slotUps(c, r, 0) {
					if d.itemGone[u.ID] != nil || u.Way.Block != "" {
						t.Errorf("%s: %s cannot be had", b.ID, u.Name.En)
					}
				}
			}
		}
	}
	// a hair's breadth is not worth a word
	c := &Char{Class: 7, Level: 60, Side: 2, Equip: map[int]int{15: 10224}, Bag: map[int]int{}, List: map[int]Entry{}}
	for _, b := range d.class(7).Builds {
		for id, g := range d.g.Items {
			if g.S != 16 || g.C != 4 || atoi(id) == 10224 {
				continue
			}
			c.Bag = map[int]int{atoi(id): 1}
			r := d.rater(c, b)
			more := (r.val(atoi(id)).main - r.val(10224).main) / r.per
			for _, s := range d.character(r, nil) {
				if s.Slot == 15 && (s.Better != nil) != (more >= .5 && r.usable(atoi(id))) {
					t.Fatalf("%s: %s is %.2f better, shown: %v", b.ID, d.g.Items[strconv.Itoa(atoi(id))].N, more, s.Better != nil)
				}
			}
		}
	}
}
