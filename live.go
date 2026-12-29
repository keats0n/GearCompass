package main

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Live is what is known about the dungeon the player is in right now. Two sources feed it: the strip on the screen
// (strip.go), at once but only as exact as a room, and the combat log, exact but written by the game in chunks.
type Live struct {
	name  string // instance, "" outside
	g     *gInst
	since time.Time
	mapID int
	room  *gRoom
	roomT time.Time
	spot  *spot            // where the player was last seen
	exact *spot            // the last exact place
	trail map[int][]spot   // floor -> where the player walked
	group map[string]*spot // others, by GUID
	fight int              // encounter, 0 if none
	foe   int              // creature that is being fought, if it has no encounter
	start time.Time
	down  []int // encounters that are done
	dead  bool
	hot   bool // in combat
	face  float64
	strip time.Time // last frame read
	log   time.Time // last line of the log that says something
	me    string    // GUID of the player
	loot  []int     // what is being rolled for
	known int       // how many kills the strip has told of
	past  *past     // the run before, in case the player comes back
	back  bool      // came back to it: it may be another wing by now
	copy  []string  // which copy of the instance it is, from the names of its creatures
	check bool      // came back to it: the instance may have been reset
	out   bool      // a ghost on the way back

	way    []wayPoint
	steps  []step
	stepN  int
	stepAt time.Time

	pull  int      // the fight in the log whose boss has not been seen yet
	found []pulled // where bosses stood
}
type pulled struct {
	inst string
	enc  int
	at   *spot
}

// past is a run that was left. A death outside or a trip to the vendor does not end it.
type past struct {
	name  string
	m     int
	down  []int
	trail map[int][]spot
	copy  []string
	known int
	t     time.Time
}
type spot struct {
	f     int
	x, y  float64 // on the map of the floor, 0 to 1
	exact bool
	t     time.Time
}

func (l *Live) enter(d *DB, name string, m int, t time.Time) {
	if name == l.name {
		return
	}
	p := l.past
	if l.name != "" && (name == "" || l.mapID != m) {
		p = &past{l.name, l.mapID, l.down, l.trail, l.copy, l.known, t}
	}
	again := name != "" && l.name == "" && p != nil && p.m == m && t.Sub(p.t) < 30*time.Minute
	if again {
		name = p.name // the same wing, until a room or a boss tells otherwise
	}
	was := *l
	*l = Live{name: name, mapID: m, strip: l.strip, log: l.log, me: l.me, trail: map[int][]spot{}, group: map[string]*spot{}, face: math.NaN(), since: t, past: p, found: l.found}
	if again {
		l.down, l.trail, l.copy, l.known, l.back, l.check = p.down, p.trail, p.copy, p.known, true, true
	} else if name != "" && was.name != "" && was.mapID == m { // only the wing was wrong
		l.down, l.copy, l.known, l.check, l.since = was.down, was.copy, was.known, was.check, was.since
	}
	if l.g = guide().Inst[name]; l.g != nil {
		if p := l.first(); p != nil {
			l.spot = &spot{p.Floor, p.Pts[0], p.Pts[1], false, t}
		}
	}
}

func (l *Live) first() *gPath {
	for i := range l.g.Paths {
		if p := &l.g.Paths[i]; p.Kind == "main" && len(p.Pts) > 1 {
			return p
		}
	}
	return nil
}

func (l *Live) stopOf(enc int) *gStop {
	if l.g != nil && enc != 0 {
		for i := range l.g.Stops {
			if slices.Contains(l.g.Stops[i].Enc, enc) {
				return &l.g.Stops[i]
			}
		}
	}
	return nil
}

func (s *gStop) isDown(down []int) bool {
	return slices.ContainsFunc(s.Enc, func(e int) bool { return slices.Contains(down, e) })
}

// next is the boss that comes after what is done. Bosses left out on the way do not hold it up.
func (l *Live) next() *gStop {
	if l.g == nil {
		return nil
	}
	last := -1
	for i := range l.g.Stops {
		if l.g.Stops[i].isDown(l.down) {
			last = i
		}
	}
	for _, r := range [][2]int{{last + 1, len(l.g.Stops)}, {0, last + 1}} {
		for i := r[0]; i < r[1]; i++ {
			if s := &l.g.Stops[i]; s.Kind == "boss" && !s.isDown(l.down) {
				return s
			}
		}
	}
	return nil
}

func inBox(b []float64, x, y float64) bool {
	in := false
	for i, j := 1, 7; i < 9; j, i = i, i+2 {
		if (b[i+1] > y) != (b[j+1] > y) && x < (b[j]-b[i])*(y-b[i+1])/(b[j+1]-b[i+1])+b[i] {
			in = !in
		}
	}
	return in
}

// place finds floor and point for world coordinates (x north, y west). Floors lie on top of each other and the log does
// not say how high somebody stands, so the way through the dungeon decides, and where the player was before.
func (l *Live) place(x, y float64, enc int) *spot {
	if l.g == nil {
		return nil
	}
	want := 0
	if s := l.stopOf(enc); s != nil {
		want = s.Floor
	}
	var best *spot
	score := math.Inf(1)
	for _, f := range l.g.Floors {
		if len(f.World) != 4 || x < f.World[0] || x > f.World[2] || y < f.World[1] || y > f.World[3] {
			continue
		}
		u, v := (f.World[3]-y)/(f.World[3]-f.World[1]), (f.World[2]-x)/(f.World[2]-f.World[0])
		w, h := f.World[3]-f.World[1], f.World[2]-f.World[0]
		d := 200. // yards to the way
		for _, p := range l.g.Paths {
			if p.Floor != f.ID {
				continue
			}
			for i := 0; i+3 < len(p.Pts); i += 2 {
				d = min(d, segment(u*w, v*h, p.Pts[i]*w, p.Pts[i+1]*h, p.Pts[i+2]*w, p.Pts[i+3]*h))
			}
		}
		if f.ID == want {
			d -= 300
		}
		if l.room != nil && slices.ContainsFunc(l.room.Boxes, func(b []float64) bool { return int(b[0]) == f.ID && inBox(b, u, v) }) {
			d -= 100
		}
		if l.spot != nil && l.spot.f == f.ID {
			d -= 12
		}
		if d < score {
			best, score = &spot{f: f.ID, x: u, y: v, exact: true}, d
		}
	}
	return best
}

func segment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := 0.
	if n := dx*dx + dy*dy; n > 0 {
		t = min(1, max(0, ((px-ax)*dx+(py-ay)*dy)/n))
	}
	return math.Hypot(px-ax-t*dx, py-ay-t*dy)
}

func (l *Live) at(s *spot, t time.Time) {
	if s == nil || l.exact != nil && t.Before(l.exact.t) {
		return
	}
	s.t = t
	l.exact = s
	// an exact place from before the player changed rooms draws the way, but no longer says where the player is
	if l.spot == nil || !t.Before(l.spot.t) || l.spot.exact {
		l.spot = s
	}
	tr := l.trail[s.f]
	if n := len(tr); n == 0 || math.Hypot(tr[n-1].x-s.x, tr[n-1].y-s.y) > .004 {
		if n > 0 {
			tr = append(tr, l.between(&tr[n-1], s)...)
		}
		if tr = append(tr, *s); len(tr) > 1500 {
			tr = tr[len(tr)-1200:]
		}
		l.trail[s.f] = tr
	}
}

func (l *Live) enterRoom(r *gRoom, t time.Time) {
	if l.room == r {
		return
	}
	l.room, l.roomT = r, t
	if r == nil {
		return
	}
	// a room can lie on several floors: the one of the next boss, or the one the player is on
	var b []float64
	want := 0
	if n := l.next(); n != nil {
		want = n.Floor
	}
	for _, x := range r.Boxes {
		if b == nil || l.spot != nil && int(x[0]) == l.spot.f && int(b[0]) != l.spot.f || int(x[0]) == want && int(b[0]) != want && (l.spot == nil || int(b[0]) != l.spot.f) {
			b = x
		}
	}
	if l.exact != nil && t.Sub(l.exact.t) < 15*time.Second && l.exact.f == int(b[0]) && inBox(b, l.exact.x, l.exact.y) {
		return // known better
	}
	// the nearest part of the way that lies in the room
	c := &spot{int(b[0]), (b[1] + b[3] + b[5] + b[7]) / 4, (b[2] + b[4] + b[6] + b[8]) / 4, false, t}
	if q := l.spot; q != nil {
		if q.f == int(b[0]) && inBox(b, q.x, q.y) {
			return
		}
		if at, _ := l.passes(q.f, q.x, q.y); len(at) > 0 {
			far, w := math.Inf(1), l.chain()
			for s := 0.; s <= w[len(w)-1].s; s += 4 {
				if p, ok := l.onWay(s); ok && p.f == int(b[0]) && inBox(b, p.x, p.y) && math.Abs(s-at[0]) < far {
					far = math.Abs(s - at[0])
					c.x, c.y = p.x, p.y
				}
			}
		}
	}
	l.spot = c
}

func (l *Live) begin(enc int, t time.Time) {
	if l.fight == enc && enc != 0 {
		return
	}
	l.fight, l.foe, l.start = enc, 0, t
	if s := l.stopOf(enc); s != nil && (l.exact == nil || t.Sub(l.exact.t) > 20*time.Second) {
		l.spot = &spot{s.Floor, s.X, s.Y, false, t}
	}
}

func (l *Live) killed(enc int) {
	if enc != 0 && !slices.Contains(l.down, enc) {
		l.down = append(l.down, enc)
	}
}

// fields splits a line of the combat log; names stand in quotes.
func logFields(s string) []string {
	var out []string
	quoted, from := false, 0
	for i := range len(s) {
		switch s[i] {
		case '"':
			quoted = !quoted
		case ',':
			if !quoted {
				out = append(out, strings.Trim(s[from:i], `"`))
				from = i + 1
			}
		}
	}
	return append(out, strings.Trim(s[from:], "\"\r"))
}

// logTime reads "12/28/2026 17:03:11.234+1"; older clients leave out year and zone.
func logTime(s string, now time.Time) (time.Time, bool) {
	d, c, ok := strings.Cut(s, " ")
	p := strings.Split(d, "/")
	if !ok || len(p) < 2 {
		return now, false
	}
	loc := now.Location()
	if i := strings.IndexAny(c, "+-"); i > 0 {
		h, err := strconv.ParseFloat(c[i:], 64)
		if err == nil {
			loc = time.FixedZone("", int(h*3600))
		}
		c = c[:i]
	}
	year := now.Year()
	if len(p) == 3 {
		year = atoi(p[2])
	}
	t, err := time.ParseInLocation("15:04:05.999", c, loc)
	if err != nil {
		return now, false
	}
	return time.Date(year, time.Month(atoi(p[0])), atoi(p[1]), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc), true
}

func creatureOf(guid string) (npc, m int) {
	p := strings.Split(guid, "-")
	if len(p) < 7 || p[0] != "Creature" && p[0] != "Vehicle" {
		return 0, 0
	}
	return atoi(p[5]), atoi(p[3])
}

// copyOf: creatures carry the number of the copy of the instance they stand in.
func copyOf(guid string, m int) string {
	if p := strings.Split(guid, "-"); len(p) >= 7 && (p[0] == "Creature" || p[0] == "Vehicle") && atoi(p[3]) == m {
		return p[4]
	}
	return ""
}

// feedLog takes in new lines of the combat log. It says whether anything worth showing has changed.
func (l *Live) feedLog(d *DB, text string, level int, now time.Time) (changed bool) {
	told := now.Sub(l.strip) < 10*time.Second // the strip says where the player is, and says it sooner
	for line := range strings.SplitSeq(text, "\n") {
		stamp, rest, ok := strings.Cut(line, "  ")
		if !ok {
			continue
		}
		t, ok := logTime(stamp, now)
		if !ok || now.Sub(t) > 30*time.Minute || t.Before(l.since) {
			continue // the log comes late: what happened before the last change of place is over
		}
		f := logFields(rest)
		n := func(i int) int {
			if i < len(f) {
				return atoi(f[i])
			}
			return 0
		}
		switch f[0] {
		case "ZONE_CHANGE":
			m := n(1)
			if m != l.mapID && !told {
				if name := d.whichInst(m, nil, level); name != "" {
					l.enter(d, name, m, t)
				} else {
					l.enter(d, "", m, t)
					l.mapID = m
				}
				changed = true
			}
			continue
		case "ENCOUNTER_START":
			l.wing(d, n(1), n(5), t)
			l.begin(n(1), t)
			l.pull = n(1)
			changed, l.log = true, now
			continue
		case "ENCOUNTER_END":
			if n(5) == 1 {
				l.killed(n(1))
			}
			if l.fight == n(1) {
				l.fight = 0
			}
			l.pull = 0
			changed, l.log = true, now
			continue
		}
		if len(f) < 9 {
			continue
		}
		if l.name != "" {
			for _, g := range []string{f[1], f[5]} {
				c := copyOf(g, l.mapID)
				if c == "" {
					continue
				}
				if !slices.Contains(l.copy, c) {
					if l.check && len(l.copy) > 0 { // the instance was reset
						l.down, l.trail, l.copy, changed = nil, map[int][]spot{}, nil, true
					}
					l.copy = append(slices.Clone(l.copy), c)
				}
				l.check = false
			}
		}
		if f[0] == "UNIT_DIED" || f[0] == "PARTY_KILL" {
			if npc, _ := creatureOf(f[5]); npc != 0 {
				if e := d.encounterOf(l.name, npc); e != 0 {
					l.killed(e)
					changed = true
				}
			}
			continue
		}
		if l.name == "" && !told { // logging began inside, or the line with the zone is long gone
			for _, g := range []string{f[1], f[5]} {
				if npc, m := creatureOf(g); npc != 0 {
					if name := d.whichInst(m, map[int]bool{npc: true}, level); name != "" {
						l.enter(d, name, m, t)
						changed = true
						break
					}
				}
			}
		} else {
			for _, g := range []string{f[1], f[5]} { // a wing is told by its bosses
				if npc, m := creatureOf(g); npc != 0 && m == l.mapID {
					if e := d.encounterOf("", npc); e != 0 && l.stopOf(e) == nil {
						if name := d.whichInst(m, map[int]bool{npc: true}, level); name != "" && name != l.name {
							l.enter(d, name, m, t)
							changed = true
						}
					}
				}
			}
		}
		for i := 1; i <= 5; i += 4 { // player, friendly, me
			if v, err := strconv.ParseUint(strings.TrimPrefix(f[i+2], "0x"), 16, 64); err == nil && v&0x511 == 0x511 && strings.HasPrefix(f[i], "Player-") {
				l.me = f[i]
			}
		}
		a := 12
		if strings.HasPrefix(f[0], "SWING_") {
			a = 9
		}
		if len(f) < a+19 {
			continue
		}
		boss := false
		if npc, m := creatureOf(f[a]); l.pull != 0 && npc != 0 && m == l.mapID {
			boss = d.encounterOf(l.name, npc) == l.pull
		}
		if !boss && !strings.HasPrefix(f[a], "Player-") {
			continue
		}
		x, e1 := strconv.ParseFloat(f[a+14], 64)
		y, e2 := strconv.ParseFloat(f[a+15], 64)
		if e1 != nil || e2 != nil || x == 0 && y == 0 || l.name == "" {
			continue
		}
		if boss {
			if s := l.place(x, y, l.pull); s != nil {
				s.t = t
				l.found = append(l.found, pulled{l.name, l.pull, s})
			}
			l.pull = 0
			continue
		}
		s := l.place(x, y, l.fight)
		if s == nil {
			continue
		}
		l.log, changed = now, true
		if f[a] == l.me {
			l.at(s, t)
			if v, err := strconv.ParseFloat(f[a+17], 64); err == nil {
				l.face = v
			}
		} else {
			s.t = t
			l.group[f[a]] = s
		}
	}
	return
}

// wing: several dungeons share a map; the boss that is pulled tells them apart.
func (l *Live) wing(d *DB, enc, m int, t time.Time) {
	if l.stopOf(enc) != nil {
		return
	}
	for _, i := range d.l.Instances {
		if m != 0 && i.Map != m || m == 0 && i.Map != l.mapID {
			continue
		}
		for _, b := range i.Bosses {
			if b.Encounter == enc && enc != 0 && i.Name != l.name {
				l.enter(d, i.Name, i.Map, t)
				return
			}
		}
	}
}

// encounterOf gives the fight a creature belongs to, in one instance or ("") in any.
func (d *DB) encounterOf(inst string, npc int) int {
	for _, i := range d.l.Instances {
		if inst != "" && i.Name != inst {
			continue
		}
		for _, b := range i.Bosses {
			if b.Encounter != 0 && slices.Contains(b.Creatures, npc) {
				return b.Encounter
			}
		}
	}
	return 0
}

// feedStrip takes in what the addon shows right now.
func (l *Live) feedStrip(d *DB, s stripStatus, level int, now time.Time) {
	if !s.In {
		if s.Dead && l.name != "" { // on the way back to the body
			l.strip, l.dead, l.fight, l.out = now, true, 0, true
			return
		}
		l.enter(d, "", s.Map, now)
	} else if l.name == "" || l.mapID != s.Map {
		l.enter(d, d.whichInst(s.Map, nil, level), s.Map, now)
	}
	l.strip = now
	l.dead, l.hot = s.Dead, s.Combat
	l.walk(s.Walk, now)
	if l.out && l.name != "" { // through the door again
		l.out, l.room = false, nil
		if p := l.first(); p != nil {
			l.spot = &spot{p.Floor, p.Pts[0], p.Pts[1], false, now}
		}
	}
	if !math.IsNaN(s.Face) {
		l.face = s.Face
	}
	if l.name == "" {
		return
	}
	if s.Total < l.known { // the addon knows of another run
		l.down, l.trail = nil, map[int][]spot{}
	}
	l.known = s.Total
	for _, k := range s.Kills {
		if l.wing(d, k, s.Map, now); k != 0 {
			l.killed(k)
		}
	}
	if s.Enc != 0 {
		l.wing(d, s.Enc, s.Map, now)
		l.begin(s.Enc, now)
	} else {
		l.fight = 0
	}
	r := l.roomOf(s.Room)
	if r == nil { // the room may belong to another wing on the same map
		for _, i := range d.l.Instances {
			if g := guide().Inst[i.Name]; i.Map == s.Map && i.Name != l.name && g != nil && (len(l.down) == 0 || l.back) {
				if x := (&Live{g: g}).roomOf(s.Room); x != nil {
					l.enter(d, i.Name, s.Map, now)
					r = l.roomOf(s.Room)
					break
				}
			}
		}
	}
	if r != nil {
		l.back = false
	}
	l.enterRoom(r, now)
}

func (l *Live) roomOf(h uint32) *gRoom {
	if l.g == nil || h == 0 {
		return nil
	}
	for i := range l.g.Rooms {
		if r := &l.g.Rooms[i]; roomHash(r.N) == h || roomHash(r.De) == h {
			return r
		}
	}
	return nil
}

const near, lost = 8., 80. // yards: still there, and too far away for a circle to say much

type spotView struct {
	F     int     `json:"f"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Exact bool    `json:"exact"`
	Age   int     `json:"age"` // seconds
}

func (s *spot) view(now time.Time) *spotView {
	if s == nil {
		return nil
	}
	r := func(v float64) float64 { return math.Round(v*1e4) / 1e4 }
	return &spotView{s.f, r(s.x), r(s.y), s.exact, max(0, int(now.Sub(s.t).Seconds()))}
}

// view is what the window draws; small enough to be sent many times a second.
func (l *Live) view(now time.Time) map[string]any {
	out := map[string]any{"inst": l.name, "strip": now.Sub(l.strip) < 4*time.Second, "log": now.Sub(l.log) < 3*time.Minute, "fight": l.fight, "down": append([]int{}, l.down...), "dead": l.dead, "hot": l.hot, "loot": append([]int{}, l.loot...)}
	if l.name == "" {
		return out
	}
	out["pos"] = l.spot.view(now)
	if l.spot != nil {
		far := l.reach()
		out["moved"] = int(l.walkedSince(l.spot.t))
		if w, _ := l.scale(l.spot.f); w > 0 && (far > near || !l.spot.exact) && far <= lost {
			out["reach"] = math.Round(far/w*1e4) / 1e4
		}
		// which way somebody looks is only known where the log has just told it
		if l.spot.exact && far <= near && !math.IsNaN(l.face) {
			out["face"] = math.Round(l.face*100) / 100
		}
	}
	if l.room != nil {
		out["room"] = nm(l.room.N, l.room.De)
	}
	if n := l.next(); n != nil {
		out["next"] = n.Enc
	}
	tr := map[string][]float64{}
	for f, t := range l.trail {
		var p []float64
		for i, s := range t {
			if len(t) < 400 || i%(len(t)/400+1) == 0 || i == len(t)-1 {
				p = append(p, math.Round(s.x*1e4)/1e4, math.Round(s.y*1e4)/1e4)
			}
		}
		tr[strconv.Itoa(f)] = p
	}
	out["trail"] = tr
	g := []*spotView{}
	for _, k := range slices.Sorted(maps.Keys(l.group)) {
		if s := l.group[k]; now.Sub(s.t) < 90*time.Second {
			g = append(g, s.view(now))
		}
	}
	out["group"] = g
	out["secs"] = int(now.Sub(l.since).Seconds())
	return out
}
