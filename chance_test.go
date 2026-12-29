package main

import (
	"math"
	"testing"
)

func TestChance(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	all, none := func(int) bool { return true }, func(int) bool { return false }
	runs, low := 0, 0
	for _, in := range d.l.Instances {
		if p, a := d.runChance(in, none); p != 0 || a != 0 {
			t.Errorf("%s: %v %v without a wish", in.Name, p, a)
		}
		bosses := 0.
		for bi, b := range in.Bosses {
			r := d.rate(in, bi)
			if r < 0 || r > 1 || b.Kind == "rare" && r > .8 || b.Kind == "trash" && r > 0 {
				t.Errorf("%s, %s: in %v of the runs", in.Name, b.Name, r)
			}
			if r == 0 {
				continue
			}
			p, a := d.chanceOf(in, bi, all)
			most, kills := d.dropsOf(in, bi)
			if most < 1 || most > 4 {
				t.Errorf("%s, %s: %v pieces per kill", in.Name, b.Name, most)
			}
			if most > 1 {
				t.Logf("%s, %s: %v pieces per kill, %v kills", in.Name, b.Name, most, kills)
			}
			if p < 0 || p > 1 || a < 0 || a < p-1e-9 {
				t.Errorf("%s, %s: chance %v, average %v", in.Name, b.Name, p, a)
			}
			if a > most+1e-9 {
				t.Errorf("%s, %s: %v pieces per kill", in.Name, b.Name, a)
			}
			if len(d.bossLoot[instRef{in, bi}]) > 2 && b.Seen > 20 && p < .6 {
				low++
				t.Logf("%s, %s: only %.2f for the whole list, %d kills", in.Name, b.Name, p, b.Seen)
			}
			// a single piece: with many kills what they show, with few something in between
			for _, l := range d.bossLoot[instRef{in, bi}] {
				if _, one := d.chanceOf(in, bi, func(id int) bool { return id == l.id }); !l.token && b.Seen > 200 && l.chance > 0 && math.Abs(one-l.chance/100) > .03 {
					t.Errorf("%s, %s, %d: %.3f, but %.1f %% were seen", in.Name, b.Name, l.id, one, l.chance)
				}
			}
			bosses += a * r
		}
		p, a := d.runChance(in, all)
		if math.Abs(a-bosses) > 1e-9 || p > 1 {
			t.Errorf("%s: %v pieces, the bosses alone %v", in.Name, a, bosses)
		}
		if a > 0 {
			runs++
			t.Logf("%-40s %5.1f pieces a run", in.Name, a)
		}
	}
	if runs < 25 || low > 5 {
		t.Errorf("%d instances with a chance, %d bosses that hardly drop anything", runs, low)
	}
}

// A set called "enhance" that was once looked at as Restoration is Enhancement again, one with a silent name stays.
func TestMendSets(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	sets := func() map[string]map[string]string {
		return map[string]map[string]string{"A": {"enhance": "restoration", "Resto": "restoration", "PvP": "elemental"}, "gone": {"Heal": "enhancement"}}
	}
	a := &App{db: d, dir: t.TempDir()}
	a.cfg.Sets = sets()
	a.mendSets() // nothing read from the game yet
	if a.cfg.SetsMended || len(a.cfg.Sets["A"]) != 3 {
		t.Fatal("too early")
	}
	a.sv = &saved{chars: map[string]*Char{"A": {Class: 7}}}
	a.mendSets()
	if s := a.cfg.Sets["A"]; !a.cfg.SetsMended || len(s) != 2 || s["enhance"] != "" || s["PvP"] != "elemental" || len(a.cfg.Sets["gone"]) != 1 {
		t.Fatal(a.cfg.Sets)
	}
	a.cfg.Sets = sets() // chosen by hand from now on: it stays
	a.mendSets()
	if a.cfg.Sets["A"]["enhance"] != "restoration" {
		t.Fatal("undid a choice")
	}
}
