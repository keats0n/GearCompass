package main

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// overlay is what the addon has shown since it last saved: worn gear and changes of the lists. It counts until the
// saved file is newer.
type overlay struct {
	t    time.Time
	gear *liveGear
	list []string // "+id|list|n", "-id", "!id" (won)
	log  string   // quests: "id:3/10,0/1;..." and, after a line break, those handed in since
}

const cornerW, cornerH = 384*2 + 4, 4*6 + 4

// watchStrip reads the corner of the game's window while the player wants it.
func (a *App) watchStrip() {
	var c *corner
	var s strip
	lastSent, seen, missed := time.Time{}, time.Now(), time.Duration(0)
	for {
		a.mu.Lock()
		on := !a.cfg.NoLive
		a.mu.Unlock()
		if !on {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		if c == nil {
			c = newCorner(cornerW, cornerH)
		}
		px, game := c.grab()
		if !game {
			a.sawGame(false)
			a.mu.Lock()
			if a.live.name != "" && a.live.strip.After(a.live.since) && time.Since(a.live.strip) > 20*time.Second && time.Since(a.live.log) > 20*time.Second {
				a.live.enter(a.db, "", 0, time.Now()) // the game was closed inside
				a.here = ""
				a.notify("here")
			}
			a.mu.Unlock()
			time.Sleep(1500 * time.Millisecond)
			continue
		}
		a.sawGame(true)
		if px == nil {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		f, ok := s.reader.read(px, cornerW, cornerH)
		if !ok {
			wait := 60 * time.Millisecond
			if time.Since(seen) > 5*time.Second { // outside of dungeons there is nothing to read
				wait = 400 * time.Millisecond
			}
			if c.front() { // nothing lies over the game
				missed += wait
			}
			if missed > 20*time.Second {
				a.drawBig()
			}
			time.Sleep(wait)
			continue
		}
		now := time.Now()
		if now.Sub(seen) > 2*time.Second {
			s.fresh()
		}
		ch := s.feed(f)
		seen, missed = now, 0
		a.mu.Lock()
		if s.reader.cols == 384 && !a.cfg.Thin {
			a.cfg.Thin = true
			a.save()
		}
		quiet := now.Sub(a.live.strip) > 3*time.Second
		a.live.strip = now
		switch ch {
		case 0:
			a.live.feedStrip(a.db, s.status, a.level(), now)
			if a.here != a.live.name {
				a.here = a.live.name
				a.notify("here")
			}
		case 1:
			if g, ok := parseGear(s.texts[1]); ok {
				a.over(g.key).gear, a.over(g.key).t = &g, now
				a.reload()
				a.plays(g.key, false)
				a.notify("gear")
			}
		case 2:
			if key, text, ok := strings.Cut(s.texts[2], "\n"); ok || key != "" {
				a.over(key).list, a.over(key).t = strings.Fields(strings.ReplaceAll(text, " ", "\x00")), now
				a.reload()
				a.plays(key, false)
				a.notify("gear")
			}
		case 4:
			if key, text, ok := strings.Cut(s.texts[4], "\n"); ok {
				a.over(key).log, a.over(key).t = text, now
				a.reload()
				a.plays(key, false)
				a.notify("gear")
			}
		case 5:
			if r := parseRun(s.texts[5]); r != nil && a.hist.merge(r) {
				a.hist.save()
				a.notify("runs")
			}
		case 6:
			if a.hist.addRolls(s.texts[6]) {
				a.hist.save()
				a.notify("runs")
			}
		case 3:
			a.live.loot = nil
			for _, x := range strings.Split(s.texts[3], ",") {
				if n := atoi(x); n > 0 {
					a.live.loot = append(a.live.loot, n)
				}
			}
		}
		if ch == 0 || ch == 3 || ch == 5 || quiet || now.Sub(lastSent) > 2*time.Second {
			lastSent = now
			a.notify("live")
		}
		a.mu.Unlock()
		time.Sleep(35 * time.Millisecond)
	}
}

// drawBig: if the thin line has never been readable on this computer although the player is in a dungeon with this version
// of the addon, the addon is told to draw larger. That is so when the game scales its picture to the screen.
func (a *App) drawBig() {
	a.mu.Lock()
	defer a.mu.Unlock()
	l := &a.live
	if a.cfg.Thin || a.cfg.Big || l.name == "" || l.strip.After(l.since) || time.Since(l.since) < 45*time.Second || time.Since(l.log) > 90*time.Second ||
		a.sv == nil || !slices.Contains(a.sv.addon, version) {
		return
	}
	a.cfg.Big = true
	a.save()
	a.writeAppData()
	a.notify("live")
}

func (a *App) sawGame(yes bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.game != yes {
		a.game = yes
		a.notify("live")
	}
}

func (a *App) level() int {
	if c := a.char(""); c != nil {
		return c.Level
	}
	return 0
}

func (a *App) over(key string) *overlay {
	if a.overs == nil {
		a.overs = map[string]*overlay{}
	}
	if a.overs[key] == nil {
		a.overs[key] = &overlay{}
	}
	return a.overs[key]
}

// lay puts what the strip has told over what the game has saved.
func (o *overlay) lay(c *Char) {
	if g := o.gear; g != nil {
		c.Equip, c.HasGear = map[int]int{}, true
		for s, id := range g.equip {
			c.Equip[s] = id
			c.Count[id] = max(1, c.Count[id])
		}
		for id, m := range g.extra {
			c.Extra[id] = m
		}
		for id, n := range g.names {
			c.Names[id] = n
		}
		if g.level > 0 {
			c.Level = g.level
		}
		for i := range c.Sets { // the set that is worn follows
			s := &c.Sets[i]
			s.On = len(s.Items) > 0
			for slot, id := range s.Items {
				s.On = s.On && (s.Skip[slot] || c.Equip[slot] == id)
			}
		}
	}
	if o.log != "" {
		open, done, _ := strings.Cut(o.log, "\n")
		was := c.Prog
		c.Log, c.Prog = map[int]bool{}, map[int][]QProg{}
		for _, x := range strings.Split(open, ";") {
			k, p, _ := strings.Cut(x, ":")
			id := atoi(k)
			if id == 0 {
				continue
			}
			c.Log[id] = true
			for i, y := range strings.Split(p, ",") {
				if y != "" {
					n := progress(y)
					if i < len(was[id]) {
						n.Text = was[id][i].Text
					}
					c.Prog[id] = append(c.Prog[id], n)
				}
			}
		}
		for _, x := range strings.Split(done, ",") {
			if id := atoi(x); id != 0 {
				c.Done[id] = true
			}
		}
	}
	list := slices.Clone(o.list)
	slices.SortStableFunc(list, func(a, b string) int { // what is won may have been put on the list just before
		return cmp.Compare(strings.IndexByte("-+!", a[0]), strings.IndexByte("-+!", b[0]))
	})
	for _, x := range list {
		p := strings.Split(strings.ReplaceAll(x[1:], "\x00", " "), "|")
		id := atoi(p[0])
		if id == 0 {
			continue
		}
		e, on := c.List[id]
		switch x[0] {
		case '-':
			delete(c.List, id)
		case '!':
			if on {
				e.G = int(o.t.Unix())
				c.List[id] = e
			}
		case '+':
			if !on {
				e.T = int(o.t.Unix())
			}
			if len(p) == 3 {
				e.L, e.N = p[1], atoi(p[2])
				if e.L != "" && !slices.Contains(c.Lists, e.L) {
					c.Lists = append(c.Lists, e.L)
				}
			}
			c.List[id] = e
		}
	}
}

func newestLog(wow string) (string, os.FileInfo) {
	l, _ := filepath.Glob(filepath.Join(globEscape(wow), "Logs", "WoWCombatLog*.txt"))
	var best string
	var info os.FileInfo
	for _, f := range l {
		if st, err := os.Stat(f); err == nil && (info == nil || st.ModTime().After(info.ModTime())) {
			best, info = f, st
		}
	}
	return best, info
}

// watchLog follows the combat log. The game writes it in chunks, so it lags behind, but it knows exact places.
func (a *App) watchLog() {
	var t logTail
	for range time.Tick(400 * time.Millisecond) {
		a.mu.Lock()
		wow, off := a.cfg.WowDir, a.cfg.NoLog
		a.mu.Unlock()
		if wow == "" || off {
			continue
		}
		file, st := newestLog(wow)
		if st == nil || time.Since(st.ModTime()) > 10*time.Minute {
			a.mu.Lock()
			if a.live.name != "" && time.Since(a.live.strip) > time.Minute { // long gone
				a.live.enter(a.db, "", 0, time.Now())
				a.here = ""
				a.notify("here")
			}
			a.mu.Unlock()
			if st != nil {
				t.pos, t.file = st.Size(), file
			}
			continue
		}
		text := t.next(file, st.Size())
		if text == "" {
			continue
		}
		a.mu.Lock()
		if a.live.feedLog(a.db, text, a.level(), time.Now()) {
			was := a.here
			a.here = a.live.name
			if a.here != was {
				a.notify("here")
			}
			a.notify("live")
		}
		a.learn()
		a.mu.Unlock()
	}
}

// learn keeps where bosses stood when they were pulled, and corrects the map if it has them elsewhere.
func (a *App) learn() {
	moved := false
	for _, f := range a.live.found {
		a.places.add(f.inst, f.enc, f.at)
		moved = a.places.apply(f.inst) || moved
	}
	if len(a.live.found) > 0 {
		a.live.found = nil
		a.places.save(a.dir)
	}
	if moved {
		a.notify("plan")
	}
}
