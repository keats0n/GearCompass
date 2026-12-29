package main

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// drawStrip paints a frame as Live.lua does, with squares of any size, somewhere near the corner of a picture.
func drawStrip(seq, ch byte, data []byte, cols, size, x0, y0 int, dark, light byte, noise int) []byte {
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
				px[(y0+i/cols*size+y)*cornerW+x0+i%cols*size+x] = byte(max(0, min(255, int(v)+n)))
			}
		}
	}
	return px
}

func TestStrip(t *testing.T) {
	for _, k := range stripShapes {
		for size := 1; size <= k.max; size++ {
			for _, at := range [][2]int{{0, 0}, {1, 2}, {3, 3}} {
				for _, tone := range [][3]byte{{0, 51, 0}, {0, 30, 4}, {13, 87, 9}} { // as it is, dimmed by the screen, larger
					var s stripReader
					for seq := range byte(5) {
						f, ok := s.read(drawStrip(seq, 2, []byte("hello"), k.cols, size, at[0], at[1], tone[0], tone[1], int(tone[2])), cornerW, cornerH)
						if !ok || f.seq != seq || f.ch != 2 || string(f.data[:5]) != "hello" || s.cols != k.cols {
							t.Fatal(k, size, at, seq, ok, f)
						}
					}
				}
			}
		}
	}
	var s stripReader
	bad := 0
	for range 400 { // a picture without a strip, or with something over it
		px := drawStrip(1, 0, nil, 96, 3, 0, 0, 13, 87, 0)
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
	// somebody else logs in: the numbers start again, and no page of the one before may get into the new text
	send := func(who string) (out []string) {
		text := who + strings.Repeat("|"+who, 20)
		for i := 0; i*37 < len(text); i++ {
			p := text[i*37 : min(len(text), i*37+37)]
			if st.feed(frame{byte(5 - i), 1, append([]byte{1, byte(i), byte((len(text) + 36) / 37), byte(len(p))}, append([]byte(p), make([]byte, 41)...)[:41]...)}) == 1 {
				out = append(out, st.texts[1])
			}
		}
		return
	}
	for _, who := range []string{"Anna-X", "Bertram-X", "Anna-X", "Anna-X"} {
		st.fresh()
		if g := send(who); len(g) != 1 || strings.ReplaceAll(strings.ReplaceAll(g[0], who, ""), "|", "") != "" {
			t.Errorf("%s: %q", who, g)
		}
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

// Somebody runs through every dungeon, turns round now and then, fights, and the log comes in chunks. The place shown must
// not run away on its own, and the player has to be within the circle around it, whichever way they went.
func TestReach(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(1))
	runs := 0
	for _, in := range d.l.Instances {
		g := guide().Inst[in.Name]
		if g == nil {
			continue
		}
		now := time.Date(2026, 12, 28, 20, 0, 0, 0, time.Local)
		var l Live
		l.enter(d, in.Name, in.Map, now)
		way := l.chain()
		if len(way) < 2 || way[len(way)-1].s < 250 {
			continue
		}
		world := func(p wayPoint) (x, y float64) {
			for _, f := range g.Floors {
				if f.ID == p.f {
					return f.World[2] - p.y*(f.World[2]-f.World[0]), f.World[3] - p.x*(f.World[3]-f.World[1])
				}
			}
			return
		}
		var pending strings.Builder
		var off []float64
		done, foot, pause, back := 0., 0., 0, 0
		seen, out, arrows := 0, 0, 0
		flush, told := now.Add(10*time.Second), false
		for tick := 0; done < way[len(way)-1].s && tick < 40000; tick++ {
			now = now.Add(250 * time.Millisecond)
			fight := pause > 0
			switch {
			case fight:
				pause--
				foot += 7 * .25 * rng.Float64() * .5
			case back > 0: // forgot somebody, ran past something
				back--
				done = max(0, done-7*.25)
				foot += 7 * .25
			default:
				done += 7 * .25
				foot += 7 * .25
				if rng.Intn(90) == 0 {
					pause = 50
				} else if rng.Intn(150) == 0 {
					back = 60
				}
			}
			p, _ := l.onWay(done)
			w, h := l.scale(p.f)
			was, fromLog := l.spot, l.log
			l.feedStrip(d, stripStatus{Map: in.Map, In: true, Face: math.NaN(), Combat: fight, Walk: int(foot*2) % 256}, 60, now)
			if fight && tick%8 == 0 {
				x, y := world(p)
				pending.WriteString(now.Format("1/2/2006 15:04:05.000") + fmt.Sprintf(`  SPELL_CAST_SUCCESS,Player-1-2,"x",0x511,0x0,0000000000000000,nil,0x80000000,0x80000000,331,"Healing Wave",0x8,Player-1-2,0000000000000000,1,1,1,1,1,0,0,0,0,1,1,0,%.2f,%.2f,0,1.5,60`, x, y) + "\n")
			}
			if now.After(flush) {
				l.feedLog(d, pending.String(), 60, now)
				pending.Reset()
				flush, told = now.Add(time.Duration(10+rng.Intn(4))*time.Second), told || l.exact != nil
			}
			if l.log == fromLog && l.spot != was {
				t.Fatal(in.Name, "the place moved by itself")
			}
			if !told || l.spot.f != p.f {
				continue
			}
			dist := math.Hypot((l.spot.x-p.x)*w, (l.spot.y-p.y)*h)
			seen++
			off = append(off, dist)
			if dist > l.reach()+4 {
				out++
			}
			if v := l.view(now); v["face"] != nil {
				if arrows++; dist > near+4 {
					t.Errorf("%s: an arrow %.0f yards off", in.Name, dist)
				}
			}
		}
		if seen == 0 {
			continue
		}
		runs++
		if float64(out) > .02*float64(seen) || arrows == 0 {
			t.Errorf("%s: outside of the circle %d times of %d, %d arrows", in.Name, out, seen, arrows)
		}
		slices.Sort(off)
		t.Logf("%-32s half the time within %3.0f yards of the last place, 90%% within %3.0f; an arrow %2d%% of the time", in.Name, off[len(off)/2], off[len(off)*9/10], 100*arrows/seen)
	}
	if runs < 15 {
		t.Error("only", runs)
	}
}

// The log tells where a boss was pulled. If our map has it elsewhere, the map gives way; one odd pull does not count later.
func TestPlacesLearned(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	const in = "Ragefire Chasm"
	g := guide().Inst[in]
	stop := func() *gStop {
		for i := range g.Stops {
			if g.Stops[i].N == "Oggleflint" {
				return &g.Stops[i]
			}
		}
		return nil
	}
	x0, y0 := stop().X, stop().Y
	if math.Abs(x0-.5605) > .001 || math.Abs(y0-.38) > .001 {
		t.Error("Oggleflint stands", x0, y0)
	}
	w := g.Floors[0].World
	now := time.Now()
	pull := func(p Places, u, v float64) bool {
		var l Live
		l.enter(d, in, 389, now.Add(-time.Hour))
		line := func(s string) string { return now.Format("1/2/2006 15:04:05.000") + "  " + s + "\n" }
		at := fmt.Sprintf("%.2f,%.2f", w[2]-v*(w[2]-w[0]), w[3]-u*(w[3]-w[1]))
		hit := func(npc, at string) string {
			return line(`SWING_DAMAGE,Creature-0-1-389-7-` + npc + `-0,"x",0x10a48,0x0,Player-1-2,"y",0x511,0x0,Creature-0-1-389-7-` + npc + `-0,0000000000000000,1,1,1,1,1,0,0,0,0,1,1,0,` + at + `,0,1.5,16,5,5,-1,1,0,0,0,nil,nil,nil`)
		}
		l.feedLog(d, hit("11517", "-100.00,50.00")+line(`ENCOUNTER_START,2732,"Oggleflint",1,5,389`)+hit("11318", "-90.00,40.00")+hit("11517", at)+hit("11517", "-60.00,20.00")+line(`ENCOUNTER_END,2732,"Oggleflint",1,5,1,1000`), 60, now)
		if len(l.found) != 1 || l.found[0].enc != 2732 {
			t.Fatal("found", l.found)
		}
		p.add(l.found[0].inst, l.found[0].enc, l.found[0].at)
		return p.apply(in)
	}
	p := Places{}
	if pull(p, x0+.01, y0) || stop().X != x0 {
		t.Error("a few yards do not matter")
	}
	p = Places{}
	if !pull(p, .3, .3) || math.Abs(stop().X-.3) > .001 {
		t.Error("not learned", stop().X)
	}
	dir := t.TempDir()
	p.save(dir)
	if q := loadPlaces(dir); len(q[in][2732]) != 1 {
		t.Error("not kept", q)
	}
	pull(p, x0, y0)
	pull(p, x0+.01, y0)
	if math.Abs(stop().X-x0) > .001 || math.Abs(stop().Y-y0) > .001 {
		t.Error("the odd one still counts", stop().X, stop().Y)
	}
}

// The live map gets a window of its own if that is wanted, once per dungeon and not if one is there already.
func TestPopout(t *testing.T) {
	opened := make(chan string, 9)
	defer func(f func(string, string)) { showWindow = f }(showWindow)
	showWindow = func(u, _ string) { opened <- u }
	n := func() int {
		time.Sleep(20 * time.Millisecond)
		k := len(opened)
		for range k {
			<-opened
		}
		return k
	}
	a := &App{port: "1", clients: map[chan string]bool{}, pops: map[chan string]bool{}}
	go_ := func(here string) { a.here = here; a.notify("here") }
	go_("X")
	if n() != 0 {
		t.Error("nobody asked for it")
	}
	go_("")
	a.cfg.Popout = true
	go_("X")
	go_("X")
	go_("Y")
	if n() != 1 {
		t.Error("once per dungeon")
	}
	go_("")
	a.pops[make(chan string)] = true
	go_("X")
	if n() != 0 {
		t.Error("it is open already")
	}
	go_("")
	clear(a.pops)
	a.cfg.NoAuto = true
	go_("X")
	if n() != 0 {
		t.Error("nothing opens by itself")
	}
}

// Where the thin line can not be read the addon draws larger, but only if it could never be read.
func TestDrawBig(t *testing.T) {
	now := time.Now()
	base := func() *App {
		return &App{dir: t.TempDir(), clients: map[chan string]bool{}, db: &DB{}, sv: &saved{addon: []string{version}}, live: Live{name: "X", since: now.Add(-time.Minute), log: now}}
	}
	a := base()
	if a.drawBig(); !a.cfg.Big {
		t.Error("should draw larger")
	}
	for what, f := range map[string]func(*App){
		"it was read once":   func(a *App) { a.cfg.Thin = true },
		"it is there":        func(a *App) { a.live.strip = now },
		"just came in":       func(a *App) { a.live.since = now.Add(-10 * time.Second) },
		"outside":            func(a *App) { a.live.name = "" },
		"an older addon":     func(a *App) { a.sv.addon = []string{"0.9.0"} },
		"nothing in the log": func(a *App) { a.live.log = now.Add(-5 * time.Minute) },
	} {
		a := base()
		f(a)
		if a.drawBig(); a.cfg.Big {
			t.Error("no reason to draw larger:", what)
		}
	}
	c := Config{}
	if c.liveMode() != `"dungeon"` {
		t.Error("live is on from the start")
	}
}

// The list of bosses holds bosses and rare ones, nobody to talk to.
func TestStops(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, in := range d.l.Instances {
		p := d.floorplan(in.Name)
		if p == nil {
			continue
		}
		for _, s := range p.Stops {
			kinds[s.Kind]++
			if slices.Contains([]string{"Commander Folkar", "Old Ironbark", "Bijou", "Zalfan Moonshadow", "Tunk"}, s.Name.En) {
				t.Error(in.Name, s.Name.En, "is no boss")
			}
		}
		for i, s := range p.Stops {
			if s.Kind == "boss" && s.N != 1+len(slices.DeleteFunc(slices.Clone(p.Stops[:i]), func(s PlanStop) bool { return s.Kind != "boss" })) {
				t.Error(in.Name, "numbers", s.Name.En, s.N)
			}
		}
	}
	t.Log(kinds)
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
				p := l.place(f.World[2]-s.Y*(f.World[2]-f.World[0]), f.World[3]-s.X*(f.World[3]-f.World[1]), 0)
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
