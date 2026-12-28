package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGoodName(t *testing.T) {
	for _, x := range []struct{ body, en, want string }{
		{`{"name":"Geteilte Wut"}`, "Shared Fury", "Geteilte Wut"},
		{`{"name":"[You're Hired!]"}`, "You're Hired!", ""},
		{`{"name":"Kresh"}`, "Kresh", ""},
		{`{"name":"<img src=x>"}`, "A", ""},
		{`{"name":"Max &amp; Moritz"}`, "Max and Moritz", "Max & Moritz"},
	} {
		if s, err := goodName([]byte(x.body), x.en); err != nil || s != x.want {
			t.Errorf("%s: %q %v", x.body, s, err)
		}
	}
	for _, b := range []string{"<html>", `{"error":1}`} {
		if _, err := goodName([]byte(b), "A"); err == nil {
			t.Errorf("%s must be an error", b)
		}
	}
}

func TestBossNames(t *testing.T) {
	d, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range d.l.Instances {
		for _, b := range in.Bosses {
			if b.Name == "Blind Hunter" && b.Names["deDE"] != "Blinder Jäger" {
				t.Error(b.Names)
			}
		}
	}
}

func TestFetchNames(t *testing.T) {
	var calls, refuse atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if refuse.Load() == 1 {
			http.Error(w, "no", 403)
			return
		}
		switch r.URL.Path {
		case "/quest/98418":
			fmt.Fprint(w, `{"name":"Geteilte Wut"}`)
		case "/npc/3653":
			fmt.Fprint(w, `{"name":"Kresh die Alte"}`)
		case "/quest/100360":
			fmt.Fprint(w, `{"name":"[You're Hired!]"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	old := nameBase
	nameBase = srv.URL + "/"
	defer func() { nameBase = old }()
	dir := t.TempDir()
	db, err := loadDB("")
	if err != nil {
		t.Fatal(err)
	}
	a := &App{dir: dir, db: db, offline: true, names: loadNames(dir), sv: &saved{}}
	c := make(chan string, 9)
	a.clients = map[chan string]bool{c: true}
	ask := func(first bool) {
		a.mu.Lock()
		a.db.miss = map[nameKey]string{}
		for _, q := range []int{98418, 100360, 84195} {
			a.db.questName(q)
		}
		a.db.thing(false, 3653)
		m := a.db.miss
		a.db.miss = nil
		if m[nameKey{"quest", 84195}] != "" {
			t.Error("a quest with a German name must not be looked up")
		}
		a.want(m, first)
		a.mu.Unlock()
	}
	wait := func() {
		for i := 0; i < 100; i++ {
			time.Sleep(50 * time.Millisecond)
			a.mu.Lock()
			b := a.names.busy
			a.mu.Unlock()
			if !b {
				return
			}
		}
		t.Fatal("still busy")
	}
	ask(true)
	ask(true) // twice at once must not ask twice
	wait()
	if n := calls.Load(); n != 3 {
		t.Errorf("%d calls, want 3", n)
	}
	check := func(d *DB) {
		if n := d.questName(98418); n.De != "Geteilte Wut" || n.En != "Shared Fury" {
			t.Error(n)
		}
		ok := false
		for _, in := range d.l.Instances {
			for _, b := range in.Bosses {
				ok = ok || b.Name == "Kresh" && b.Names["deDE"] == "Kresh die Alte"
			}
		}
		if !ok {
			t.Error("boss name missing")
		}
		drops := 0
		for _, l := range d.drops {
			for _, x := range l {
				if x.name.En == "Kresh" {
					drops++
					if x.name.De != "Kresh die Alte" {
						t.Error("drop", x.name)
					}
				}
			}
		}
		if drops == 0 {
			t.Error("no drops of the boss")
		}
	}
	check(a.db)
	if s := string(a.db.dataLua(map[string]*Char{}, nil)); !strings.Contains(s, "Kresh die Alte") {
		t.Error("the addon does not get the name")
	}
	if len(c) == 0 {
		t.Error("the window was not told")
	}
	ask(true)
	wait()
	if n := calls.Load(); n != 3 {
		t.Errorf("%d calls after a second look, want 3", n)
	}
	// a restart and newer data keep the names
	d2, _ := loadDB("")
	d2.addNames(loadNames(dir).got)
	check(d2)
	// refused: stop, keep nothing wrong
	refuse.Store(1)
	os.Remove(filepath.Join(dir, "names.json"))
	d3, _ := loadDB("")
	a.db, a.names = d3, loadNames(dir)
	ask(true)
	wait()
	if len(a.names.got) != 0 || !a.names.pause.After(time.Now()) {
		t.Error("a refusal must not count as an answer")
	}
	n := calls.Load()
	ask(true)
	time.Sleep(200 * time.Millisecond)
	if calls.Load() != n {
		t.Error("asked again during the pause")
	}
}
