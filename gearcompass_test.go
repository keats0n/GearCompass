package main

import (
	"os"
	"path/filepath"
	"strconv"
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

// The game writes its file in place: whatever part of it the app catches, neither the list nor a change may get lost.
func TestHalfWritten(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	wow := filepath.Join(t.TempDir(), "_forever_")
	file := func(acc string) string {
		return filepath.Join(wow, "WTF", "Account", acc, "SavedVariables", "GearCompass.lua")
	}
	text := func(name string, op int) string {
		return "\nGearCompassDB = {\n[\"lastOp\"] = " + strconv.Itoa(op) + ",\n[\"chars\"] = {\n[\"" + name + "-X\"] = {\n[\"name\"] = \"" + name + "\",\n[\"class\"] = 7,\n[\"level\"] = 60,\n[\"updated\"] = 5,\n[\"list\"] = {\n[13404] = {\n[\"t\"] = 1,\n},\n},\n},\n},\n}\n"
	}
	put := func(f, s string) {
		os.MkdirAll(filepath.Dir(f), 0o755)
		if err := os.WriteFile(f, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := &App{dir: t.TempDir(), db: d, cfg: Config{WowDir: wow, Ops: []Op{{ID: 7, Char: "A-X", Op: "add", Item: 943}, {ID: 8, Char: "B-X", Op: "add", Item: 943}}}}
	check := func(what string, ops int) {
		t.Helper()
		a.reload()
		for _, k := range []string{"A-X", "B-X"} {
			c := a.sv.chars[k]
			if c == nil {
				t.Fatalf("%s: %s is gone", what, k)
			}
			if _, ok := c.List[13404]; !ok || len(c.List) != 2 {
				t.Fatalf("%s: list of %s is %v", what, k, c.List)
			}
		}
		if len(a.cfg.Ops) != ops {
			t.Fatalf("%s: %d changes, not %d", what, len(a.cfg.Ops), ops)
		}
	}
	A, B := text("A", 0), text("B", 0)
	put(file("1"), A)
	put(file("2"), B)
	check("both files", 2)
	for n := range len(B) {
		put(file("2"), B[:n])
		check("part of "+strconv.Itoa(n), 2)
	}
	os.Remove(file("2"))
	check("file is being replaced", 2)
	if a.svErr != "" {
		t.Error("a file that is gone for a moment is no error: ", a.svErr)
	}
	os.Remove(file("1"))
	check("both are being replaced", 2)
	put(file("1"), strings.Replace(text("A", 7), "[13404] = {\n[\"t\"] = 1,\n},", "[13404] = {\n[\"t\"] = 1,\n},\n[943] = {\n[\"t\"] = 2,\n},", 1))
	put(file("2"), "")
	check("one is done, one still empty", 1)
	if a.svErr == "" {
		t.Error("an empty file must be reported")
	}
	// started while one file is empty: nothing known about B, but its change stays
	b := &App{dir: t.TempDir(), db: d, cfg: Config{WowDir: wow, Ops: a.cfg.Ops}}
	if b.reload(); len(b.cfg.Ops) != 1 || b.sv.chars["A-X"] == nil {
		t.Error("start with an empty file", b.cfg.Ops)
	}
	// another folder: nothing of the old one is left
	if a.cfg.WowDir = t.TempDir(); true {
		if a.reload(); len(a.sv.chars) != 0 || len(a.good) != 0 {
			t.Error("another folder still shows the old characters")
		}
	}
}

// The name of a saved set usually says what it is for.
func TestSets(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		class int
		name  string
		spec  int
		want  string
	}{{7, "Resto", 0, "restoration"}, {7, "enhance", 0, "enhancement"}, {7, "HEAL raid", 0, "restoration"}, {7, "ele", 0, "elemental"}, {7, "Verstärker", 0, "enhancement"},
		{7, "Set 1", 0, "enhancement"}, {7, "Set 1", 3, "restoration"}, {7, "Feuerresi", 0, "enhancement"}, {7, "Elend", 0, "enhancement"}, {7, "Elementar", 0, "elemental"}, {2, "Retri PvP", 0, "retribution"}, {1, "Tank", 0, "protection"}, {1, "Furor", 0, "fury"},
		{11, "Bär", 0, "feral-bear"}, {11, "Katze", 0, "feral-cat"}, {11, "Eule", 0, "balance"}, {5, "Schatten", 0, "shadow"}, {5, "heal", 0, "holy"}, {3, "MM", 0, "marksmanship"}, {3, "Hammer", 0, "beast-mastery"}, {2, "Heilig", 0, "holy"}, {8, "Frostfeuer", 0, "frost"}, {4, "", 0, "combat"}} {
		c := &Char{Class: x.class, Level: 60}
		b, _ := d.specs(c, [2]string{})
		if got, _ := setBuild(d.class(x.class), &GearSet{Name: x.name, Spec: x.spec}, "", b[0]); got.ID != x.want {
			t.Errorf("%d %q: %s, not %s", x.class, x.name, got.ID, x.want)
		}
	}
	// two of the same ring, one of them in the set; a slot left alone; a piece from the bank; one that is gone
	c := &Char{Class: 7, Level: 60, Equip: map[int]int{1: 13404, 8: 12555, 11: 13098}, Bag: map[int]int{13098: 1}, Bank: map[int]int{943: 1}}
	v, gone := c.wearing(&GearSet{Items: map[int]int{11: 13098, 12: 13098, 16: 943, 5: 8126}, Skip: map[int]bool{8: true}})
	if v.Equip[8] != 12555 || v.Equip[12] != 13098 || v.Equip[16] != 943 || v.Bag[13404] != 1 || v.Bag[13098] != 0 || len(v.Bank) != 0 || len(gone) != 1 || gone[0] != 5 {
		t.Error(v.Equip, v.Bag, v.Bank, gone)
	}
	if c.Equip[1] != 13404 || c.Bag[13098] != 1 || c.Bank[943] != 1 {
		t.Error("the character itself must stay as it is")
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
					n += d.instView(c, r, in, false).Total
				}
				if n < 3 {
					t.Errorf("class %d %s level %d: only %d upgrades", id, b.ID, lvl, n)
				}
				if len(d.character(r, nil)) != 19 {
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

func TestRegion(t *testing.T) {
	wow := t.TempDir()
	if r := region(wow) + region(""); r != "" {
		t.Error(r)
	}
	os.MkdirAll(filepath.Join(wow, "WTF"), 0o755)
	os.WriteFile(filepath.Join(wow, "WTF", "Config.wtf"), []byte("SET locale \"enUS\"\r\nSET portalX \"US\"\r\nSET portal \"EU\"\r\nSET x \"1\"\r\n"), 0o644)
	if r := region(wow); r != "eu" {
		t.Error(r)
	}
}

// The head of Rend Blackhand is in the game under two numbers; the list shows it once, with a picture.
func TestOneEach(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range d.l.Instances {
		for _, b := range d.instView(nil, nil, i, true).Bosses {
			seen := map[string]int{}
			for _, x := range b.Items {
				if x.Kind == "quest" || x.Kind == "other" {
					seen[x.Name.En]++
				}
				if seen[x.Name.En] > 1 {
					t.Error(i.Name, b.Name.En, x.Name.En)
				}
				if x.Name.En == "Head of Rend Blackhand" && (x.ID != 12630 || len(x.Also) != 1 || x.Also[0] != 227911 || x.Chance != 10) {
					t.Error(x)
				}
			}
		}
	}
	for id, want := range map[int]string{12630: "inv_misc_head_orc_01", 227911: "inv_misc_head_orc_01", 285808: "inv_misc_eye_02", 262889: "inv_misc_note_02", 12590: "inv_sword_40"} {
		if n := d.iconName(id); n != want && (id != 12590 || n == "") {
			t.Error(id, n)
		}
	}
	none, all := 0, 0
	for k := range d.l.Items {
		if all++; d.iconName(atoi(k)) == "" {
			none++
		}
	}
	if none > all/50 {
		t.Errorf("%d of %d without a picture", none, all)
	}
}

func TestQuestIcons(t *testing.T) {
	d, err := loadDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]string{12630: "inv_misc_head_orc_01", 18422: "inv_misc_head_dragon_01", 262890: "inv_misc_note_02", 262889: "inv_misc_note_02", 12590: "inv_weapon_shortblade_25", 99999999: ""} {
		if got := d.iconName(id); got != want {
			t.Errorf("%d: %q, want %q", id, got, want)
		}
	}
}
