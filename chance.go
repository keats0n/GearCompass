package main

import (
	"math"
	"slices"
	"strconv"
)

// How likely a run brings something. Every boss drops a fixed number of pieces out of its own list; players' kills show
// how many. What the single pieces of a list share is known from few kills, so those numbers are pulled towards an even
// share, the more so the fewer kills there are. Set tokens are left out: which one drops is not known.

const evenKills = 4. // the even share counts as much as this many kills

// gearOf lists the pieces of gear of a boss, each once, and how many of them one kill gave on average.
func (d *DB) gearOf(in *fInst, bi int) (gear []bossItem, sum float64) {
	for _, l := range d.bossLoot[instRef{in, bi}] {
		if !l.token && d.g.Items[strconv.Itoa(l.id)] != nil && !slices.ContainsFunc(gear, func(x bossItem) bool { return x.id == l.id }) {
			gear = append(gear, l)
			sum += l.chance / 100
		}
	}
	return gear, sum
}

// drops tells how many pieces a kill gives, and from how many kills the shares are known. Where nobody has looked yet,
// it is what the other bosses of the same instance do.
func (d *DB) dropsOf(in *fInst, bi int) (drops, kills float64) {
	if _, sum := d.gearOf(in, bi); sum > 0 {
		if in.Bosses[bi].Kind == "shared" {
			return max(1, math.Round(sum)), 1e6 // a share per run, not per kill; taken as it is
		}
		return max(1, math.Round(sum)), float64(in.Bosses[bi].Seen)
	}
	var l []float64
	for i, b := range in.Bosses {
		if _, sum := d.gearOf(in, i); b.Kind == "boss" && b.Seen > 0 && sum > 0 {
			l = append(l, max(1, math.Round(sum)))
		}
	}
	if len(l) > 0 {
		slices.Sort(l)
		return l[(len(l)-1)/2], 0
	}
	if in.Kind == "raid" {
		return 2, 0
	}
	return 1, 0
}

// chanceOf gives the chance (0 to 1) that a kill drops at least one piece that is wanted, and how many it drops on average.
func (d *DB) chanceOf(in *fInst, bi int, want func(id int) bool) (p, avg float64) {
	gear, _ := d.gearOf(in, bi)
	if len(gear) == 0 {
		return 0, 0
	}
	drops, kills := d.dropsOf(in, bi)
	share := drops / float64(max(3, len(gear))) // a list of one or two is not complete yet
	for _, l := range gear {
		if want(l.id) {
			avg += (l.chance/100*kills + share*evenKills) / (kills + evenKills)
		}
	}
	avg = min(avg, drops)
	return 1 - math.Pow(1-avg/drops, drops), avg
}

// onRoute: the boss is there in every run and lies on the way.
func onRoute(in *fInst, b *fBoss) bool {
	if b.Kind != "boss" {
		return false
	}
	g := guide().Inst[in.Name]
	if g == nil {
		return true
	}
	for i := range g.Stops {
		if s := &g.Stops[i]; b.Encounter != 0 && slices.Contains(s.Enc, b.Encounter) || s.N == b.Name {
			return s.Kind == "boss"
		}
	}
	return false
}

// rate tells how often a boss is part of a run: always on the route, and rare or optional ones as often as players met them.
// What several bosses share has its own list, with what a run brought out of it.
func (d *DB) rate(in *fInst, bi int) float64 {
	b := in.Bosses[bi]
	if b.Kind == "shared" {
		if _, sum := d.gearOf(in, bi); sum > 0 {
			return 1
		}
		return 0
	}
	if onRoute(in, b) {
		return 1
	}
	most := 0
	for _, x := range in.Bosses {
		if x.Seen > most && onRoute(in, x) {
			most = x.Seen
		}
	}
	if most == 0 || b.Kind != "boss" && b.Kind != "rare" {
		return 0
	}
	return min(1, float64(b.Seen)/float64(most))
}

// runChance is the same for a whole run.
func (d *DB) runChance(in *fInst, want func(id int) bool) (p, avg float64) {
	none := 1.
	for bi := range in.Bosses {
		if r := d.rate(in, bi); r > 0 {
			q, a := d.chanceOf(in, bi, want)
			none *= 1 - r*q
			avg += r * a
		}
	}
	return 1 - none, avg
}

func upgradeFor(r *Rater) func(id int) bool {
	return func(id int) bool {
		if r == nil {
			return false
		}
		g, ok := r.gain(id)
		return ok && g.Beaten == 0
	}
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }
