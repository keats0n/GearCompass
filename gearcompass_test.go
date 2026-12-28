package main

import (
	"os"
	"path/filepath"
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
		c := &Char{Class: 7, Race: 2, Level: 60, Side: side, HasQuests: true, List: map[int]Entry{}}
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
// What the page says about a character must be true: nothing unknown may count as done, and the own profession comes first.
func TestHonest(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	c := &Char{Key: "x", Class: 7, Race: 2, Side: 2, Level: 60, Skills: map[int]int{165: 285}, Rep: map[int]int{}, Count: map[int]int{},
		Recipes: map[int]bool{}, Scanned: map[int]bool{165: true}, Done: map[int]bool{}, Log: map[int]bool{}, HasQuests: true, HasGear: true}
	v := d.view(c, 252561) // Living Crown
	if w := v.Ways[0]; w.T != "craft" || w.Learned != "no" || len(w.Pats) == 0 || len(w.Pats[0].Ways) == 0 || v.State != "missing" {
		t.Errorf("Living Crown: %s %s %s", w.T, w.Learned, v.State)
	}
	c.Recipes[v.Ways[0].ID], c.Skills[165] = true, 300
	for _, m := range v.Ways[0].Mats {
		c.Count[m.ID] = m.Need
	}
	if v = d.view(c, 252561); v.Ways[0].T != "craft" || v.State != "ready" {
		t.Errorf("Living Crown with everything: %s %s", v.Ways[0].T, v.State)
	}
	for k := range d.g.Items {
		v := d.view(c, atoi(k))
		if v.State != "ready" {
			continue
		}
		for _, r := range v.Ways[0].Reqs {
			if r.S == "unknown" || r.S == "miss" {
				t.Fatalf("%s is called ready although %s is %s", k, r.K, r.S)
			}
		}
	}
	for id, how := range map[int]string{14344: "enchant", 13759: "fish", 8171: "skin", 13422: "fish", 14256: ""} {
		if v := d.view(c, id); v.How != how || !v.Mat {
			t.Errorf("%d: %q", id, v.How)
		}
	}
	if v := d.view(c, 14256); v.short(true) != "Teufelswald, Azshara" {
		t.Error(v.short(true))
	}
	for k := range d.g.Materials { // no material with a known place may stand under "source unknown"
		v := d.view(c, atoi(k))
		if v.State == "unknown" && (len(v.Zones) > 0 || v.Vendor > 0 || v.How != "") {
			t.Errorf("%s: %s", k, v.State)
		}
	}
	if v := d.view(c, 12562); v.Mat { // a quest item is no material
		t.Error("quest item")
	}
}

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
				c := &Char{Class: id, Level: lvl, Side: 1, Equip: map[int]int{16: 943}, Bag: map[int]int{12590: 1, 18380: 1, 2244: 2}, Bank: map[int]int{13098: 1}, List: map[int]Entry{}}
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

// The folder of the game is found in the binary file of the Battle.net app.
func TestLauncher(t *testing.T) {
	f := filepath.Join(t.TempDir(), "product.db")
	os.WriteFile(f, []byte("\x0a\x05wow_x\x12\x31\x0a\x20D:/Spiele/World of Warcraft\x12\x02eu\x1a\x04dede\x00C:/Program Files (x86)/World of Warcraft/_forever_\x1a"), 0o644)
	l := strings.Join(launcherWow(f), "|")
	for _, w := range []string{"D:/Spiele/World of Warcraft", "C:/Program Files (x86)/World of Warcraft"} {
		if !strings.Contains("|"+filepath.ToSlash(l)+"|", "|"+w+"|") {
			t.Errorf("%s not in %s", w, l)
		}
	}
}

// Every place on a map belongs to a known zone, and the usual materials are found where players farm them.
func TestFarm(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	for id, zone := range map[int]string{14256: "Felwood", 13468: "Burning Steppes", 2770: "Durotar", 248825: "Mount Hyjal"} {
		f := d.farmOf(nil, id)
		ok := false
		for _, z := range f.Zones {
			ok = ok || z.Name.En == zone
		}
		if !ok {
			t.Errorf("%d not in %s: %+v", id, zone, f.Zones)
		}
	}
	n := 0
	for k := range d.farm.Items {
		if f := d.farmOf(nil, atoi(k)); f != nil {
			n++
			for _, z := range f.Zones {
				if z.Name.En == "" {
					t.Errorf("%s: zone %d without a name", k, z.Area)
				}
				for _, s := range z.Spots {
					if strings.HasPrefix(s.Name.En, "#") || s.Name.En == "" || len(s.Pts)%2 != 0 {
						t.Errorf("%s: %+v", k, s)
					}
				}
			}
		}
	}
	if n < 1500 {
		t.Errorf("only %d items with a source", n)
	}
	v := d.view(nil, 252561) // Living Crown: without a character the recipe still has to be asked for
	ok := false
	for _, r := range v.Ways[0].Reqs {
		ok = ok || r.K == "recipe" && r.S == "unknown"
	}
	if !ok || len(v.Ways[0].Pats) == 0 || len(v.Ways[0].Pats[0].Ways) == 0 {
		t.Errorf("%+v", v.Ways[0])
	}
}
