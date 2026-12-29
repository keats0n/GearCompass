package main

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Some people and things of new quests have no name or place in the data yet. Wowhead often knows them:
// they are looked up when a page that shows them is open, and kept on disk.

type sighting struct {
	N string `json:"n,omitempty"`
	A int    `json:"a,omitempty"` // zone
	C []int  `json:"c,omitempty"` // x, y in tenths of a percent
	T int64  `json:"t"`
}

func loadFinds(dir string) map[string]sighting {
	m := map[string]sighting{}
	if b, err := os.ReadFile(filepath.Join(dir, "finds.json")); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
}

// readFind takes name and places out of Wowhead's tooltip of a creature or a thing.
func readFind(b []byte) (f sighting, ok bool) {
	var t struct {
		Name string `json:"name"`
		Map  struct {
			Zone   int             `json:"zone"`
			Coords json.RawMessage `json:"coords"`
		} `json:"map"`
	}
	if json.Unmarshal(b, &t) != nil || t.Name == "" {
		return
	}
	f.N = strings.TrimSpace(html.UnescapeString(t.Name))
	if strings.ContainsAny(f.N, "<>|[]") || len(f.N) > 200 {
		f.N = ""
	}
	var c map[string][][]float64
	if json.Unmarshal(t.Map.Coords, &c) == nil && t.Map.Zone > 0 {
		for _, k := range []string{"0", "1"} { // floors
			for _, p := range c[k] {
				if len(p) == 2 && len(f.C) < 60 && p[0] > 0 && p[0] < 100 && p[1] > 0 && p[1] < 100 {
					f.C = append(f.C, int(p[0]*10+.5), int(p[1]*10+.5))
				}
			}
		}
		if len(f.C) > 0 {
			f.A = t.Map.Zone
		}
	}
	return f, true
}

// seek looks up what a page could not name or place. Call with the lock held.
func (a *App) seek(m map[string]bool) {
	if a.names == nil || a.noNet() || len(m) == 0 || a.seeking || time.Now().Before(a.names.pause) {
		return
	}
	var l []string
	for k := range m {
		if f, ok := a.db.finds[k]; len(l) < 24 && (!ok || time.Since(time.Unix(f.T, 0)) > askAgain) {
			l = append(l, k)
		}
	}
	if len(l) == 0 {
		return
	}
	a.seeking = true
	go func() {
		got, bad := map[string]sighting{}, 0
		for _, k := range l {
			b, err := fetch(nameBase+map[byte]string{'n': "npc", 'o': "object"}[k[0]]+"/"+k[1:]+"?dataEnv=16&locale=0", 1<<20)
			f, ok := sighting{}, false
			if err == nil {
				f, ok = readFind(b)
			}
			if !ok && (err == nil || strings.HasPrefix(err.Error(), "404")) {
				ok = true // nobody knows it
			}
			if !ok {
				if bad++; bad > 2 {
					break
				}
				continue
			}
			f.T = time.Now().Unix()
			got[k] = f
			time.Sleep(150 * time.Millisecond)
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		a.seeking = false
		news := false
		for k, f := range got {
			a.db.finds[k] = f
			news = news || f.N != "" || f.A != 0
			if q := a.db.qbook; q != nil && f.N != "" && q.fold[k] == "" && len(q.by[k]) > 0 {
				q.fold[k] = fold(f.N)
			}
		}
		if len(got) > 0 {
			if b, err := json.Marshal(a.db.finds); err == nil {
				writeFile(filepath.Join(a.dir, "finds.json"), b)
			}
		}
		if news {
			a.notify("names")
		}
	}()
}

// lookUp gives what has been found about somebody, and notes who is still missing.
func (d *DB) lookUp(key string, w *QuestWho) {
	if !w.Name.blank() && (w.spots != nil || w.Inst != nil || w.Place != nil) {
		return
	}
	f, ok := d.finds[key]
	if d.lack != nil {
		d.lack[key] = true
	}
	if !ok {
		return
	}
	if w.Name.blank() && f.N != "" {
		w.Name = nm(f.N, "")
	}
	if w.spots != nil || w.Inst != nil || w.Place != nil || f.A == 0 {
		return
	}
	a := f.A
	if g := d.g.Zones[strconv.Itoa(a)]; g != nil && g.M != 0 && zoneParts[strconv.Itoa(a)] {
		return // the places count for the map of the part, which is not the one the window has
	}
	if d.zoneName[a].En != "" {
		w.spots = map[int][]int{a: f.C}
	}
}
