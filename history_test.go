package main

import "testing"

// The game writes one person in several ways. An item somebody got must show up once, two of the same item twice.
func TestPersons(t *testing.T) {
	r := &Run{Char: "Gadulu-", Start: 1000, Group: [][2]string{{"Gadulu-Zozag", "SHAMAN"}, {"Hexana-Moor", "MAGE"}, {"Gadulu-Hill", "WARRIOR"}, {"Gadulu", "SHAMAN"}}}
	for in, want := range map[string]string{"Gadulu": "Gadulu", "Gadulu Zozag": "Gadulu", "Gadulu-Zozag": "Gadulu", "Gadulu Hill": "Gadulu Hill", "Hexana": "Hexana Moor", "Hexana Moor": "Hexana Moor", "Hexana-Moor": "Hexana Moor", "Bram": "Bram", "Bram Low": "Bram Low", "": ""} {
		if got := r.person(in); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
	r.Drops = []*RunDrop{
		{ID: 1, T: 1100, Who: "Gadulu", N: 1},
		{ID: 1, T: 1101, Who: "Gadulu Zozag", Class: "SHAMAN", Enc: 5, N: 1, Roll: "n87"}, // the same crossbow
		{ID: 2, T: 1100, Who: "Hexana Moor", N: 1},
		{ID: 2, T: 1100, Who: "Hexana Moor", N: 1}, // two of them in the same loot
		{ID: 3, T: 1100, Who: "Gadulu", N: 1},
		{ID: 3, T: 1101, Who: "Gadulu Hill", N: 1}, // one each
		{ID: 4, T: 1100, N: 1},
		{ID: 4, T: 1100, N: 1},
	}
	n := map[int]int{}
	for _, x := range r.drops() {
		n[x.ID]++
		if x.ID == 1 && (x.Who != "Gadulu" || x.Enc != 5 || x.Class != "SHAMAN" || x.Roll != "n87" || x.T != 1100) {
			t.Error(x)
		}
	}
	if n[1] != 1 || n[2] != 2 || n[3] != 2 || n[4] != 2 || len(r.Drops) != 8 {
		t.Error(n)
	}
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	if v := d.runView(r); len(v.Group) != 3 || v.Group[0].Name != "Gadulu" || len(v.Rest) != 7 || !v.Rest[0].Me {
		t.Errorf("%+v", v)
	}
}
