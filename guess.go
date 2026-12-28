package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// In dungeons the game tells neither place nor direction. The combat log has exact places, but it comes in chunks. In
// between the addon counts how far the player has come, and the arrow goes that far along the way to the next boss.

type step struct {
	t time.Time
	d float64 // yards on foot up to then
}

type wayPoint struct {
	f    int
	x, y float64
	s    float64 // yards from the entrance
}

func (l *Live) scale(f int) (w, h float64) {
	for _, x := range l.g.Floors {
		if x.ID == f && len(x.World) == 4 {
			return x.World[3] - x.World[1], x.World[2] - x.World[0]
		}
	}
	return 0, 0
}

// chain is the main way through the dungeon as one line.
func (l *Live) chain() []wayPoint {
	if l.way != nil || l.g == nil {
		return l.way
	}
	l.way = []wayPoint{}
	s := 0.
	for _, p := range l.g.Paths {
		w, h := l.scale(p.Floor)
		if p.Kind != "main" || w == 0 {
			continue
		}
		for i := 0; i+1 < len(p.Pts); i += 2 {
			x, y := p.Pts[i], p.Pts[i+1]
			if n := len(l.way); i > 0 {
				s += math.Hypot((x-l.way[n-1].x)*w, (y-l.way[n-1].y)*h)
			}
			l.way = append(l.way, wayPoint{p.Floor, x, y, s})
		}
	}
	return l.way
}

// passes gives where on the way a place lies. The way can pass a place more than once.
func (l *Live) passes(f int, x, y float64) (at []float64, off float64) {
	c := l.chain()
	w, h := l.scale(f)
	if w == 0 {
		return nil, 0
	}
	type hit struct{ d, s float64 }
	var all []hit
	off = math.Inf(1)
	for i := 0; i+1 < len(c); i++ {
		a, b := c[i], c[i+1]
		if a.f != f || b.f != f {
			continue
		}
		ax, ay, dx, dy := a.x*w, a.y*h, (b.x-a.x)*w, (b.y-a.y)*h
		t := 0.
		if n := dx*dx + dy*dy; n > 0 {
			t = min(1, max(0, ((x*w-ax)*dx+(y*h-ay)*dy)/n))
		}
		d := math.Hypot(x*w-ax-t*dx, y*h-ay-t*dy)
		off = min(off, d)
		all = append(all, hit{d, a.s + t*(b.s-a.s)})
	}
	slices.SortFunc(all, func(a, b hit) int {
		if a.d < b.d {
			return -1
		}
		return 1
	})
	for _, a := range all {
		if a.d <= off+8 && !slices.ContainsFunc(at, func(s float64) bool { return math.Abs(s-a.s) < 40 }) {
			at = append(at, a.s)
		}
	}
	return at, off
}

func (l *Live) onWay(s float64) (p wayPoint, ok bool) {
	c := l.chain()
	if len(c) == 0 {
		return
	}
	for i := 0; i+1 < len(c); i++ {
		a, b := c[i], c[i+1]
		if s <= b.s && a.f == b.f && b.s > a.s {
			t := max(0, (s-a.s)/(b.s-a.s))
			return wayPoint{a.f, a.x + t*(b.x-a.x), a.y + t*(b.y-a.y), s}, true
		}
	}
	return c[len(c)-1], true
}

func (l *Live) walkedSince(t time.Time) float64 {
	if len(l.steps) == 0 {
		return 0
	}
	i, _ := slices.BinarySearchFunc(l.steps, t, func(s step, t time.Time) int { return s.t.Compare(t) })
	return l.steps[len(l.steps)-1].d - l.steps[max(0, min(i, len(l.steps)-1))].d
}

// walk takes the counter of the strip: half yards, starting over at 256. Steps in a fight go nowhere.
func (l *Live) walk(n int, now time.Time) {
	d := 0.
	if len(l.steps) > 0 {
		d = l.steps[len(l.steps)-1].d
		if !l.hot && now.Sub(l.stepAt) < 10*time.Second {
			d += float64((n-l.stepN+256)%256) / 2
		}
	}
	l.stepN, l.stepAt = n, now
	if k := len(l.steps); k > 1 && l.steps[k-2].d == d {
		l.steps[k-1].t = now
	} else if l.steps = append(l.steps, step{now, d}); len(l.steps) > 4000 {
		l.steps = slices.Clone(l.steps[1000:])
	}
}

// guess is where the player should be by now; it is the last known place when there is nothing to go by.
func (l *Live) guess() *spot {
	b := l.spot
	if b == nil || l.g == nil || l.fight != 0 || l.out {
		return b
	}
	d := l.walkedSince(b.t) * .9 // nobody runs quite straight
	if d < 5 {
		return b
	}
	at, off := l.passes(b.f, b.x, b.y)
	if len(at) == 0 || off > 40 {
		return b
	}
	// the way can come by here several times: the pass that fits how far the player was before
	if l.base != b {
		if len(at) > 1 && l.base != nil {
			want := l.baseS + max(0, l.walkedSince(l.base.t)-l.walkedSince(b.t))*.9
			at = []float64{slices.MinFunc(at, func(x, y float64) int {
				if math.Abs(x-want) < math.Abs(y-want) {
					return -1
				}
				return 1
			})}
		}
	} else {
		at = []float64{l.baseS}
	}
	from, goal, far := at[0], 0., math.Inf(1)
	if n := l.next(); n != nil {
		if to, o := l.passes(n.Floor, n.X, n.Y); len(to) > 0 && o < 80 {
			for _, a := range at {
				for _, z := range to {
					c := z - a
					if c < 0 {
						c = -c * 3 // ahead rather than back
					}
					if c < far {
						from, goal, far = a, z, c
					}
				}
			}
		}
	}
	l.base, l.baseS = b, from
	s := from + min(d, 300)
	if !math.IsInf(far, 1) {
		if goal >= from {
			// the arrow waits at the boss; somebody who keeps on running has left it out
			s = max(min(s, goal), s-60)
		} else {
			s = max(from-min(d, 300), goal)
		}
	}
	p, ok := l.onWay(s)
	q, _ := l.onWay(from)
	if !ok {
		return b
	}
	x, y := p.x, p.y
	if k := 1 - math.Abs(s-from)/30; k > 0 && p.f == b.f { // from beside the way back onto it
		x, y = x+(b.x-q.x)*k, y+(b.y-q.y)*k
	}
	return &spot{f: p.f, x: x, y: y, t: b.t}
}

// between gives the part of the way that joins two places far apart, so the trail does not run through walls.
func (l *Live) between(a, b *spot) (out []spot) {
	w, h := l.scale(a.f)
	if a.f != b.f || w == 0 {
		return
	}
	d := math.Hypot((a.x-b.x)*w, (a.y-b.y)*h)
	if d < 30 {
		return
	}
	from, o1 := l.passes(a.f, a.x, a.y)
	to, o2 := l.passes(b.f, b.x, b.y)
	if len(from) == 0 || len(to) == 0 || o1 > 40 || o2 > 40 {
		return
	}
	s, e := from[0], to[0]
	for _, x := range from {
		for _, y := range to {
			if math.Abs(y-x) < math.Abs(e-s) {
				s, e = x, y
			}
		}
	}
	if n := math.Abs(e - s); n > d*5+60 || n < d/2 {
		return
	}
	for _, p := range l.chain() {
		if p.f == a.f && p.s > min(s, e)+4 && p.s < max(s, e)-4 {
			out = append(out, spot{f: p.f, x: p.x, y: p.y, t: b.t})
		}
	}
	if e < s {
		slices.Reverse(out)
	}
	return
}

// heading is which way the way goes there, as the game counts it: 0 is north, turning left.
func (l *Live) heading(at *spot) float64 {
	s, _ := l.passes(at.f, at.x, at.y)
	w, h := l.scale(at.f)
	if len(s) == 0 || w == 0 {
		return math.NaN()
	}
	a, _ := l.onWay(max(0, s[0]-3))
	b, _ := l.onWay(s[0] + 3)
	if a.f != b.f || a.x == b.x && a.y == b.y {
		return math.NaN()
	}
	return math.Atan2((a.x-b.x)*w, (a.y-b.y)*h)
}

// ------------------------------------------------------------------ places learned from the log

// Places are where bosses stood when they were pulled: dungeon, fight, and the latest places (floor, x, y).
type Places map[string]map[int][][3]float64

const placesKept = 5

func loadPlaces(dir string) Places {
	p := Places{}
	if b, err := os.ReadFile(filepath.Join(dir, "places.json")); err == nil {
		if json.Unmarshal(b, &p) != nil || p == nil {
			p = Places{}
		}
	}
	for inst := range p {
		p.apply(inst)
	}
	return p
}

func (p Places) save(dir string) {
	if b, err := json.Marshal(p); err == nil {
		writeFile(filepath.Join(dir, "places.json"), b)
	}
}

func (p Places) add(inst string, enc int, s *spot) {
	if p[inst] == nil {
		p[inst] = map[int][][3]float64{}
	}
	l := append(p[inst][enc], [3]float64{float64(s.f), s.x, s.y})
	p[inst][enc] = l[max(0, len(l)-placesKept):]
}

// apply puts bosses where they really stood, if our map has them elsewhere. It says whether anything moved.
func (p Places) apply(inst string) (moved bool) {
	g := guide().Inst[inst]
	if g == nil {
		return
	}
	l := &Live{g: g}
	for i := range g.Stops {
		s := &g.Stops[i]
		if len(s.Enc) != 1 || len(p[inst][s.Enc[0]]) == 0 {
			continue
		}
		seen := p[inst][s.Enc[0]]
		if s.was == nil {
			s.was = &[3]float64{float64(s.Floor), s.X, s.Y}
		}
		far := func(a, b [3]float64) float64 {
			w, h := l.scale(int(a[0]))
			if a[0] != b[0] || w == 0 {
				return 1000
			}
			return math.Hypot((a[1]-b[1])*w, (a[2]-b[2])*h)
		}
		best, sum := seen[len(seen)-1], math.Inf(1) // the one in the middle of them
		for _, a := range slices.Backward(seen) {
			n := 0.
			for _, b := range seen {
				n += far(a, b)
			}
			if n < sum {
				best, sum = a, n
			}
		}
		to, limit := *s.was, 25.
		if len(seen) > 2 {
			limit = 12
		}
		if far(best, *s.was) > limit {
			to = best
		}
		if now := [3]float64{float64(s.Floor), s.X, s.Y}; now != to {
			s.Floor, s.X, s.Y, moved = int(to[0]), to[1], to[2], true
		}
	}
	return
}
