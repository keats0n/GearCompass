package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// The game writes one person in several ways. An item somebody got must show up once, two of the same item twice.
func TestPersons(t *testing.T) {
	r := &Run{Char: "Gadulu-", Start: 1000, Group: []Mate{{"Gadulu-Zozag", "SHAMAN"}, {"Hexana-Moor", "MAGE"}, {"Gadulu-Hill", "WARRIOR"}, {"Gadulu", "SHAMAN"}}}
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
	if v := d.runView(r); len(v.Group) != 3 || v.Group[2].Name != "Gadulu" || !v.Group[2].Me || len(v.Rest) != 7 || !v.Rest[0].Me {
		t.Errorf("%+v", v)
	}
}

// The addon tells role, talents and every roll; the app sorts the group by it and counts.
func TestGroup(t *testing.T) {
	g := "Gadulu:SHAMAN::0/10/41:Zozag,Bo Reed:WARRIOR:T:31/20/0,Cy Low:WARRIOR::17/34/0,Di Moor:PRIEST::5/0/46,Ed Fen:MAGE,Flo Hill:PALADIN:D:41/10/0"
	r := parseRun("Gadulu-\n1000|2000|229|Blackrock Spire\n3063:1500\n" + g + "\n0\n12590|3063|1510|Bo Reed|WARRIOR|1|n97|\n12939|3063|1511|Cy Low|WARRIOR|1|g41|\n12939|3063|1511||PRIEST|1|p|")
	h := &History{}
	if r == nil || len(r.Group) != 6 || !h.merge(r) {
		t.Fatal(r)
	}
	rolls := "Gadulu-\n1000\nGadulu,Bo Reed,Cy Low,Di Moor,Ed Fen,Flo Hill\n12590|1510|1p,2n97,3n12,5p\n12939|1511|1g40,3g41\n12939|1511|1p,2p,77p,x"
	if !h.addRolls(rolls) || h.addRolls(rolls) || h.addRolls("Gadulu-\n7\nx\n1|1|1p") || h.addRolls("") {
		t.Error("rolls")
	}
	if x := h.Runs[0].Drops; x[0].Rolls != "Gadulu:p,Bo Reed:n97,Cy Low:n12,Ed Fen:p" || x[1].Rolls != "Gadulu:g40,Cy Low:g41" || x[2].Rolls != "Gadulu:p,Bo Reed:p" {
		t.Error(x[0], x[1], x[2])
	}
	if again := parseRun("Gadulu-\n1000|2000|229|Blackrock Spire\n3063:1500\nGadulu:SHAMAN,Ed Fen:MAGE::0/0/51\n0\n12590|3063|1510|Bo Reed|WARRIOR|1|n97|"); !h.merge(again) || h.merge(again) || h.Runs[0].Group[0][3] != "0/10/41" || h.Runs[0].Group[4][3] != "0/0/51" || h.Runs[0].Drops[0].Rolls == "" {
		t.Error("less news must not take anything away:", h.Runs[0].Group, h.Runs[0].Drops[0])
	}
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(h) // through the file and back
	h = &History{}
	if err := json.Unmarshal(b, h); err != nil {
		t.Fatal(err)
	}
	v := d.runView(h.Runs[0])
	var got []string
	for _, m := range v.Group {
		got = append(got, m.Role+":"+m.Name)
	}
	if s := strings.Join(got, " "); s != "T:Bo Reed H:Gadulu D:Cy Low D:Flo Hill D:Di Moor D:Ed Fen" {
		t.Error(s)
	}
	at := func(n string) MateView {
		return v.Group[slices.IndexFunc(v.Group, func(m MateView) bool { return m.Name == n })]
	}
	if m := at("Gadulu"); m.Page != "Gadulu Zozag" || !m.Me || m.Tree != 3 || m.Need != 0 || m.Greed != 1 || m.Pass != 2 || m.Avg != 40 || len(m.Got) != 0 {
		t.Errorf("%+v", m)
	}
	if m := at("Cy Low"); m.Need != 1 || m.Greed != 1 || m.Pass != 0 || m.Avg != 27 || m.Top != 41 || len(m.Got) != 1 || m.Got[0].Roll != "g41" || m.Page != "Cy Low" {
		t.Errorf("%+v", m)
	}
	if !v.Full || !v.Art || v.Key != "Upper Blackrock Spire" {
		t.Error(v.Full, v.Art, v.Key)
	}
	// a run from an older version: only those who won are known, nothing is made up
	old := &History{}
	if err := json.Unmarshal([]byte(`{"runs":[{"char":"Gadulu-","start":5,"end":9,"map":229,"name":"x","kills":[[3063,6]],"group":[["Gadulu","SHAMAN"],["Ed Fen","MAGE"]],"drops":[{"id":12939,"enc":3063,"t":7,"who":"Ed Fen","class":"MAGE","n":1,"roll":"g41"}]}]}`), old); err != nil {
		t.Fatal(err)
	}
	if v = d.runView(old.Runs[0]); v.Full || v.Group[0].Name != "Ed Fen" || v.Group[0].Role != "D" || v.Group[0].Greed != 1 || v.Group[1].Role != "" || v.Group[1].Page != "" {
		t.Errorf("%+v", v.Group)
	}
}

func TestWonWith(t *testing.T) {
	for _, c := range [][3]string{{"Ana Smith", "Ana Smith:g88,Bo:n3", "g88"}, {"Bo", "Ana Bo:g88,Bo:p", ""}, {"", "Bo:n3", ""}, {"Bo", "", ""}, {"Bo", "Cy:p,Bo:n100", "n100"}} {
		if got := (&RunDrop{Who: c[0], Rolls: c[1]}).wonWith(); got != c[2] {
			t.Errorf("%s in %s: %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
