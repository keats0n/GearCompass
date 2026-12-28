package main

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// The combat log is the only file the game writes while you play. Every creature in it carries the map it stands on:
// Creature-0-<server>-<map>-<zone>-<npc>-<spawn>
var creatureRe = regexp.MustCompile(`(?:Creature|Vehicle)-\d+-\d+-(\d+)-\d+-(\d+)-`)
var zoneRe = regexp.MustCompile(`ZONE_CHANGE,(\d+),`)

// lastPlace reads the end of a log: the map, and the creatures seen on it.
func lastPlace(text string) (m int, npcs map[int]bool) {
	npcs = map[int]bool{}
	m = -1
	for line := range strings.SplitSeq(text, "\n") {
		if z := zoneRe.FindStringSubmatch(line); z != nil {
			if n := atoi(z[1]); n != m {
				m, npcs = n, map[int]bool{}
			}
			continue
		}
		for _, c := range creatureRe.FindAllStringSubmatch(line, 4) {
			if n := atoi(c[1]); n != m {
				m, npcs = n, map[int]bool{}
			}
			npcs[atoi(c[2])] = true
		}
	}
	return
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

func logSize(wow string) (n int64) {
	l, _ := filepath.Glob(filepath.Join(globEscape(wow), "Logs", "WoWCombatLog*.txt"))
	for _, f := range l {
		if st, err := os.Stat(f); err == nil {
			n += st.Size()
		}
	}
	return
}

type logTail struct {
	file string
	pos  int64
}

// next returns what was added since the last look; at most the last 256 KB.
func (t *logTail) next(file string, size int64) string {
	if file != t.file || size < t.pos {
		t.file, t.pos = file, 0
	}
	if size == t.pos {
		return ""
	}
	from := max(t.pos, size-256<<10)
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, size-from)
	n, err := f.ReadAt(b, from)
	if err != nil && err != io.EOF {
		return ""
	}
	t.pos = from + int64(n)
	return string(b[:n])
}

// whichInst names the instance for a map. Several wings share one map, so the creatures decide, then the level.
func (d *DB) whichInst(m int, npcs map[int]bool, level int) string {
	var fit *fInst
	for _, i := range d.l.Instances {
		if i.Map != m {
			continue
		}
		for _, b := range i.Bosses {
			for _, c := range b.Creatures {
				if npcs[c] {
					return i.Name
				}
			}
		}
		if fit == nil || level >= i.Min && i.Min > fit.Min {
			fit = i
		}
	}
	if fit == nil {
		return ""
	}
	return fit.Name
}

func (a *App) watchLog() {
	var t logTail
	for range time.Tick(2 * time.Second) {
		a.mu.Lock()
		wow, off := a.cfg.WowDir, a.cfg.NoLog
		a.mu.Unlock()
		if wow == "" || off {
			continue
		}
		file, st := newestLog(wow)
		if st == nil || time.Since(st.ModTime()) > 5*time.Minute {
			a.setHere("")
			if st != nil {
				t.pos, t.file = st.Size(), file
			}
			continue
		}
		text := t.next(file, st.Size())
		if text == "" {
			continue
		}
		m, npcs := lastPlace(text)
		if m < 0 {
			continue
		}
		a.mu.Lock()
		lvl := 0
		if c := a.char(""); c != nil {
			lvl = c.Level
		}
		name := a.db.whichInst(m, npcs, lvl)
		a.mu.Unlock()
		a.setHere(name)
	}
}

func (a *App) setHere(name string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.here == name {
		return false
	}
	a.here = name
	a.notify("here")
	return true
}
