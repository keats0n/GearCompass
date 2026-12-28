package main

import (
	"os"
	"strings"
	"testing"
)

// Every item must resolve for both factions without a panic, and every shown way must have a name.
func TestAllItems(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	none := 0
	for _, side := range []int{1, 2} {
		c := &Char{Class: 7, Race: 2, Level: 60, Side: side, HasQuests: true, List: map[int]int{}}
		for _, e := range d.search {
			v := d.view(c, e.id)
			if len(v.Ways) == 0 {
				none++
			}
			for i := range v.Ways {
				w := &v.Ways[i]
				if w.short(true) == "" || w.short(false) == "" {
					t.Errorf("%d: way without text", e.id)
				}
			}
		}
	}
	t.Logf("%d items, %d without source", len(d.search), none/2)
}

func TestSavedVariablesNeverPanics(t *testing.T) {
	for _, s := range []string{"", "x", "x =", "x = {", "x = { [\"a\"] = ", "x = \"\\", "x = {[{}]=1}", "x = 1e", "x = {1,2,-- [1]\n}"} {
		parseSaved(s)
	}
}

// The addon reports its version to the app, so both must be raised together.
func TestVersions(t *testing.T) {
	b, err := os.ReadFile("addon/GearCompass/GearCompass.toc")
	if err != nil || !strings.Contains(string(b), "## Version: "+version+"\n") {
		t.Errorf("GearCompass.toc does not carry version %s", version)
	}
	if !versionRe.MatchString(version) || !newer("1.10.0", "1.9.9") || newer("1.1.0", "1.1.0") || newer("1.0.9", "1.1.0") {
		t.Error("version comparison")
	}
	for in, want := range map[string]string{"https://github.com/a-b/GearCompass/releases": "a-b/GearCompass", "x/y.git": "x/y", "nonsense": "", "a/b?c": ""} {
		if got := cleanRepo(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

// All classes and specializations, bare and with gear, must rate every instance without a panic.
func TestRating(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	for id := 1; id <= 11; id++ {
		cl := d.class(id)
		if cl == nil {
			continue
		}
		for _, b := range cl.Builds {
			for _, lvl := range []int{12, 45, 60} {
				c := &Char{Class: id, Level: lvl, Side: 1, Equip: map[int]int{16: 943}, Bag: map[int]int{12590: 1, 18380: 1, 2244: 2}, Bank: map[int]int{13098: 1}, List: map[int]int{}}
				r := d.rater(c, b)
				n := 0
				for _, in := range d.l.Instances {
					n += d.instView(c, r, in).Total
				}
				if n < 3 {
					t.Errorf("class %d %s level %d: only %d upgrades", id, b.ID, lvl, n)
				}
				if len(d.character(r)) != 17 {
					t.Error("slots")
				}
			}
		}
	}
}

// Places that share a map with an instance must keep the name of the land.
func TestMapNames(t *testing.T) {
	for range 3 {
		d, err := loadDB("")
		if err != nil {
			t.Fatal(err)
		}
		if n := d.maps[1434].En; n != "Stranglethorn Vale" {
			t.Errorf("map 1434 is %q", n)
		}
		if n := d.maps[1429].En; n != "Elwynn Forest" {
			t.Errorf("map 1429 is %q", n)
		}
		if w := d.ways(nil, 272411, 1, 0); len(w) == 0 || w[0].Reals != 75 || w[0].Place == nil || w[0].Place.Zone.En != "Stranglethorn Vale" {
			t.Errorf("Arcanoweave Cloak: %+v", w)
		}
		if n := len(d.de.Icons); n < 2000 {
			t.Errorf("only %d icons", n)
		}
	}
}
