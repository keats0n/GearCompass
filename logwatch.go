package main

import (
	"io"
	"os"
	"path/filepath"
)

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
