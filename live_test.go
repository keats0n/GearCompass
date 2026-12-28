package main

import (
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// drawStrip paints a frame as Live.lua does, with squares of any size, somewhere near the corner of a picture.
func drawStrip(seq, ch byte, data []byte, size, x0, y0 int, dark, light byte, noise int) []byte {
	b := append([]byte{0xA6, 0x35, stripVersion, seq, ch}, append(append([]byte{}, data...), make([]byte, 41-len(data))...)...)
	c := crc16(b[2:46])
	b = append(b, byte(c>>8), byte(c))
	px := make([]byte, cornerW*cornerH)
	for i := range px {
		px[i] = byte(60 + rand.Intn(90))
	}
	for i := range stripBytes * 8 {
		v := dark
		if b[i/8]&(0x80>>(i%8)) != 0 {
			v = light
		}
		for y := range size {
			for x := range size {
				n := 0
				if noise > 0 {
					n = rand.Intn(2*noise+1) - noise
				}
				px[(y0+i/stripCols*size+y)*cornerW+x0+i%stripCols*size+x] = byte(max(0, min(255, int(v)+n)))
			}
		}
	}
	return px
}

func TestStrip(t *testing.T) {
	for size := 1; size <= stripMax; size++ {
		for _, at := range [][2]int{{0, 0}, {1, 2}, {3, 3}} {
			var s stripReader
			for seq := range byte(5) {
				f, ok := s.read(drawStrip(seq, 2, []byte("hello"), size, at[0], at[1], 13, 87, 9), cornerW, cornerH)
				if !ok || f.seq != seq || f.ch != 2 || string(f.data[:5]) != "hello" {
					t.Fatal(size, at, seq, ok, f)
				}
			}
		}
	}
	var s stripReader
	bad := 0
	for range 400 { // a picture without a strip, or with something over it
		px := drawStrip(1, 0, nil, 3, 0, 0, 13, 87, 0)
		for x := range 40 {
			for y := 3; y < 6; y++ {
				px[y*cornerW+100+x] = byte(rand.Intn(255))
			}
		}
		if _, ok := s.read(px, cornerW, cornerH); ok {
			bad++
		}
	}
	if bad > 1 {
		t.Error("covered strips were read", bad)
	}
	// texts come in pages, in any order, and once is enough
	var st strip
	text := strings.Repeat("Te\"st-Realm|60|1=13404;", 6)
	pages := (len(text) + 36) / 37
	got := 0
	for i := pages - 1; i >= 0; i-- {
		p := text[i*37 : min(len(text), i*37+37)]
		if st.feed(frame{byte(i + 1), 1, append([]byte{7, byte(i), byte(pages), byte(len(p))}, append([]byte(p), make([]byte, 41)...)[:41]...)}) == 1 {
			got++
		}
	}
	if got != 1 || st.texts[1] != text {
		t.Error("pages", got, st.texts[1])
	}
}

func TestLiveLog(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	line := func(s string) string { return now.Format("1/2/2006 15:04:05.000") + "  " + s + "\n" }
	var l Live
	l.feedLog(d, line(`ZONE_CHANGE,329,"Stratholme",1`), 60, now)
	if !strings.HasPrefix(l.name, "Stratholme") {
		t.Fatal(l.name)
	}
	// Baron Rivendare stands in the other wing
	l.feedLog(d, line(`ENCOUNTER_START,484,"Baron Rivendare",1,5,329`), 60, now)
	var enc int
	for _, i := range d.l.Instances {
		if i.Name == "Stratholme (Service Gate)" {
			enc = i.Bosses[len(i.Bosses)-1].Encounter
			for _, b := range i.Bosses {
				if b.Kind == "boss" {
					enc = b.Encounter
				}
			}
		}
	}
	l.feedLog(d, line(`ENCOUNTER_START,`+strconv.Itoa(enc)+`,"x",1,5,329`)+line(`ENCOUNTER_END,`+strconv.Itoa(enc)+`,"x",1,5,1,1000`), 60, now)
	if l.name != "Stratholme (Service Gate)" || !slices.Contains(l.down, enc) || l.fight != 0 {
		t.Error("wing", l.name, enc, l.down, l.fight)
	}
	// broken and half-written lines do no harm
	for range 3000 {
		s := line(`SPELL_DAMAGE,Player-1-2,"a, b",0x511,0x0,Creature-0-1-329-1-10440-0,"Baron",0x10a48,0x0,1,"y",0x1,Player-1-2,0000000000000000,1,1,1,1,1,0,0,0,0,1,1,0,3500.1,-3300.2,0,1.5,60`)
		b := []byte(s)
		for range 1 + rand.Intn(6) {
			b[rand.Intn(len(b))] = byte(32 + rand.Intn(90))
		}
		l.feedLog(d, string(b[:rand.Intn(len(b))])+"\n", 60, now)
	}
	l.view(now)
	l.feedLog(d, line(`ZONE_CHANGE,0,"Eastern Kingdoms",0`), 60, now)
	if l.name != "" {
		t.Error("still inside", l.name)
	}
}

// A run goes on after a death or a trip to the vendor, and is over once the instance was reset.
func TestRun(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	enc := func(inst string) (l []int) {
		for _, i := range d.l.Instances {
			if i.Name == inst {
				for _, b := range i.Bosses {
					if b.Encounter != 0 && !slices.Contains(l, b.Encounter) {
						l = append(l, b.Encounter)
					}
				}
			}
		}
		return
	}
	now := time.Now().Truncate(time.Second)
	in := func(m int, kills ...int) stripStatus {
		return stripStatus{Map: m, In: true, Face: math.NaN(), Kills: kills, Total: len(kills)}
	}
	out := stripStatus{Map: 0, Face: math.NaN()}
	var l Live
	strip := func(after int, s stripStatus) {
		now = now.Add(time.Duration(after) * time.Second)
		l.feedStrip(d, s, 60, now)
	}
	lines := func(ago int, s ...string) {
		var b strings.Builder
		for _, x := range s {
			b.WriteString(now.Add(-time.Duration(ago)*time.Second).Format("1/2/2006 15:04:05.000") + "  " + x + "\n")
		}
		l.feedLog(d, b.String(), 60, now)
	}
	is := func(what, name string, down ...int) {
		t.Helper()
		if l.name != name || !slices.Equal(l.down, down) && len(l.down)+len(down) > 0 {
			t.Errorf("%s: %q %v, want %q %v", what, l.name, l.down, name, down)
		}
	}
	const gate = "Stratholme (Main Gate)"
	k := enc(gate)
	strip(0, in(329))
	is("in", l.name)
	strip(60, in(329, k[0]))
	is("first kill", gate, k[0])
	ghost := out
	ghost.Dead = true
	strip(5, ghost)
	is("ghost", gate, k[0])
	lines(3, `ZONE_CHANGE,0,"Eastern Kingdoms",0`)
	is("the log does not end it either", gate, k[0])
	strip(90, in(329, k[0]))
	is("back in", gate, k[0])
	strip(60, in(329, k[0], k[1]))
	strip(9, out)
	is("out", "")
	now = now.Add(40 * time.Second) // the strip is gone, the log comes late
	lines(60, `ENCOUNTER_END,`+strconv.Itoa(k[2])+`,"x",1,5,1,1000`, `SWING_DAMAGE,Player-1-9,"z",0x512,0x0,Creature-0-1-329-77-10440-0,"x",0x10a48,0x0,5,5,-1`)
	is("late lines do not bring it back", "")
	strip(200, in(329, k[0], k[1]))
	is("back from the vendor", gate, k[0], k[1])
	strip(10, in(329))
	is("the addon knows it was reset", gate)
	strip(10, in(329, k[0]))
	strip(10, out)
	strip(1900, in(329))
	if len(l.down) != 0 {
		t.Error("half an hour later it is another run", l.down)
	}

	// only the log
	l = Live{}
	mob := func(copy string) string {
		return `SWING_DAMAGE,Player-1-9,"z",0x512,0x0,Creature-0-1-329-` + copy + `-1-0,"x",0x10a48,0x0,5,5,-1`
	}
	end := `ENCOUNTER_END,` + strconv.Itoa(k[0]) + `,"x",1,5,1,1000`
	begin := `ENCOUNTER_START,` + strconv.Itoa(k[0]) + `,"x",1,5,329`
	now = now.Add(time.Hour)
	lines(0, `ZONE_CHANGE,329,"Stratholme",1`, mob("77"), begin, end)
	is("log: first kill", gate, k[0])
	lines(0, mob("78"), mob("77"))
	is("log: two numbers in one stay", gate, k[0])
	now = now.Add(time.Minute)
	lines(0, `ZONE_CHANGE,0,"Eastern Kingdoms",0`)
	is("log: out", "")
	now = now.Add(time.Minute)
	lines(0, `ZONE_CHANGE,329,"Stratholme",1`, mob("77"))
	is("log: same copy", gate, k[0])
	now = now.Add(time.Minute)
	lines(0, `ZONE_CHANGE,0,"Eastern Kingdoms",0`)
	now = now.Add(time.Minute)
	lines(0, `ZONE_CHANGE,329,"Stratholme",1`, mob("90"), mob("90"))
	is("log: another copy", gate)

	// Scarlet Monastery: one wing after the other, all on the same map
	l = Live{}
	now = now.Add(time.Hour)
	room := func(s stripStatus, n string) stripStatus { s.Room = roomHash(n); return s }
	var wings []string
	for _, i := range d.l.Instances {
		if g := guide().Inst[i.Name]; i.Map == 189 && g != nil && len(g.Rooms) > 0 {
			wings = append(wings, i.Name)
		}
	}
	if len(wings) < 2 {
		t.Skip("wings", wings)
	}
	own := func(w string) string { // a room no other wing has
		for _, r := range guide().Inst[w].Rooms {
			if !slices.ContainsFunc(wings, func(o string) bool {
				return o != w && (&Live{g: guide().Inst[o]}).roomOf(roomHash(r.N)) != nil
			}) {
				return r.N
			}
		}
		return ""
	}
	a, b := wings[0], wings[1]
	if own(a) == "" || own(b) == "" {
		t.Skip("rooms", a, own(a), b, own(b))
	}
	ka := enc(a)[0]
	strip(0, room(in(189), own(a)))
	strip(60, room(in(189, ka), own(a)))
	is("first wing", a, ka)
	strip(60, out)
	strip(60, in(189, ka))
	strip(1, room(in(189, ka), own(b)))
	is("the next wing", b, ka)
}

// Every place on every map can be found again from the coordinates of the world, and every boss of the loot list has one.
func TestPlaces(t *testing.T) {
	bad, n := 0, 0
	for name, g := range guide().Inst {
		l := Live{g: g, name: name}
		for _, s := range g.Stops {
			for _, f := range g.Floors {
				if f.ID != s.Floor || len(f.World) != 4 {
					continue
				}
				n++
				p := l.place(f.World[2]-s.Y*(f.World[2]-f.World[0]), f.World[3]-s.X*(f.World[3]-f.World[1]))
				if p == nil {
					t.Error(name, s.N, "lies nowhere")
				} else if p.f != s.Floor {
					bad++
				}
			}
		}
	}
	t.Log(n, "places, on another floor:", bad)
	if bad > n/8 {
		t.Error("too many on the wrong floor", bad, n)
	}
}

func TestQuestPages(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	c := &Char{Key: "a-b", Class: 7, Race: 2, Level: 60, Side: 2, HasQuests: true, Done: map[int]bool{4903: true}, Log: map[int]bool{4941: true}, Prog: map[int][]QProg{}, List: map[int]Entry{}, Count: map[int]int{}, Rep: map[int]int{}, Skills: map[int]int{}}
	n, text, start, zone := 0, 0, 0, 0
	for k := range d.q.Quests {
		v := d.questView(c, nil, atoi(k), 0)
		if v == nil || v.Name.En == "" || len(v.Chain) == 0 || !slices.ContainsFunc(v.Chain, func(s QStep) bool { return s.ID == v.ID }) {
			t.Fatal(k, v)
		}
		for _, z := range v.Zones {
			if z.Name.En == "" || len(z.Pins) == 0 {
				t.Error(k, "zone without a name or pins", z.Area)
			}
		}
		n++
		if v.Text != nil {
			text++
		}
		if len(v.Start) > 0 {
			start++
		}
		if len(v.Zones) > 0 {
			zone++
		}
	}
	t.Log(n, "quests, with text", text, "with a start", start, "with a map", zone)
	v := d.questView(c, nil, 4903, 4974)
	if v.Now != 4941 || v.Goal != 4974 || v.S != "done" || len(v.Chain) != 3 {
		t.Error("chain", v.Now, v.Goal, v.S, len(v.Chain))
	}
}
