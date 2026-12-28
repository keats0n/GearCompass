package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

//go:embed addon/GearCompass
var addonFiles embed.FS

type Op struct {
	ID   int64  `json:"id"`
	Char string `json:"char"`
	Item int    `json:"item"`
	Op   string `json:"op"`
	T    int64  `json:"t"`
}

type Config struct {
	WowDir string `json:"wowDir"` // the flavor folder, e.g. ...\World of Warcraft\_forever_
	Lang   string `json:"lang"`
	Char   string `json:"char"`
	Ops    []Op   `json:"ops"`

	Specs map[string][2]string `json:"specs"` // character -> main and second specialization
	NoLog bool                 `json:"noLog"` // do not use the combat log
	Theme string               `json:"theme"`
	Repo  string               `json:"repo"` // where updates come from, if the build does not say
}

func writeFile(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func loadConfig(path string) Config {
	var c Config
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &c)
	}
	return c
}

func isDir(p string) bool { s, err := os.Stat(p); return err == nil && s.IsDir() }

var flavorRe = regexp.MustCompile(`^_[a-z0-9_]+_$`)

// flavorDir accepts the WoW folder, the flavor folder or anything inside it.
func flavorDir(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), `"`)
	if p == "" || !isDir(p) {
		return "", fmt.Errorf("nofolder")
	}
	p = filepath.Clean(p)
	for q := p; ; q = filepath.Dir(q) {
		if flavorRe.MatchString(filepath.Base(q)) {
			if filepath.Base(q) != "_forever_" {
				return "", fmt.Errorf("wrongflavor")
			}
			return q, nil
		}
		if filepath.Dir(q) == q {
			break
		}
	}
	if isDir(filepath.Join(p, "_forever_")) {
		return filepath.Join(p, "_forever_"), nil
	}
	if isDir(filepath.Join(p, "World of Warcraft")) {
		return flavorDir(filepath.Join(p, "World of Warcraft"))
	}
	return "", fmt.Errorf("noflavor")
}

func detectWow() string {
	var c []string
	if runtime.GOOS == "windows" {
		c = append(c, registryWow()...)
		for d := 'C'; d <= 'Z'; d++ {
			r := string(d) + `:\`
			if !isDir(r) {
				continue
			}
			for _, s := range []string{`Program Files (x86)\World of Warcraft`, `Program Files\World of Warcraft`, `World of Warcraft`,
				`Games\World of Warcraft`, `Spiele\World of Warcraft`, `Blizzard\World of Warcraft`, `Battle.net\World of Warcraft`} {
				c = append(c, r+s)
			}
		}
	} else {
		c = append(c, "/Applications/World of Warcraft")
	}
	for _, p := range c {
		if f, err := flavorDir(p); err == nil {
			return f
		}
	}
	return ""
}

func addonDir(wow string) string { return filepath.Join(wow, "Interface", "AddOns", "GearCompass") }

func addonInstalled(wow string) bool {
	_, err := os.Stat(filepath.Join(addonDir(wow), "GearCompass.toc"))
	return wow != "" && err == nil
}

// installAddon only ever touches its own folder. AppData.lua holds unsent changes and is kept.
// restart is true if the game has to be started again: it reads the list of an addon's files only then.
func installAddon(wow string, index []byte) (restart bool, err error) {
	dst, fresh := addonDir(wow), false
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return false, err
	}
	if err := writeIfNew(filepath.Join(dst, "ItemIndex.lua"), index); err != nil {
		return false, err
	}
	err = fs.WalkDir(addonFiles, "addon/GearCompass", func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		to := filepath.Join(dst, filepath.FromSlash(strings.TrimPrefix(p, "addon/GearCompass")))
		if e.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		if e.Name() == "AppData.lua" || e.Name() == "Data.lua" {
			if _, err := os.Stat(to); err == nil {
				return nil
			}
		}
		b, err := addonFiles.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.HasSuffix(e.Name(), ".toc") {
			old, _ := os.ReadFile(to)
			restart = tocFiles(old) != tocFiles(b)
		}
		if _, err := os.Stat(to); err != nil {
			fresh = true
		}
		return writeIfNew(to, b)
	})
	return restart || fresh, err
}

func tocFiles(b []byte) string {
	s := ""
	for l := range strings.SplitSeq(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && l[0] != '#' {
			s += l + "\n"
		}
	}
	return s
}

func writeIfNew(p string, b []byte) error {
	if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, b) {
		return nil
	}
	return writeFile(p, b)
}

func savedFiles(wow string) []string {
	l, _ := filepath.Glob(filepath.Join(globEscape(wow), "WTF", "Account", "*", "SavedVariables", "GearCompass.lua"))
	sort.Strings(l)
	return l
}

func globEscape(p string) string {
	if runtime.GOOS == "windows" {
		return p // backslash is the separator there; [ and * can not be escaped
	}
	return strings.NewReplacer("[", "\\[", "*", "\\*", "?", "\\?").Replace(p)
}

func stamp(files []string) string {
	s := ""
	for _, f := range files {
		if st, err := os.Stat(f); err == nil {
			s += f + st.ModTime().String() + strconv.FormatInt(st.Size(), 10)
		}
	}
	return s
}

func idSet(s string) map[int]bool {
	m := map[int]bool{}
	for _, x := range strings.Split(s, ",") {
		if n := atoi(x); n != 0 {
			m[n] = true
		}
	}
	return m
}

func intMap(t table) map[int]int {
	m := map[int]int{}
	for k, v := range t {
		m[atoi(k)] = num(v)
	}
	return m
}

func boolMap(t table) map[int]bool {
	m := map[int]bool{}
	for k, v := range t {
		if v != nil && v != false {
			m[atoi(k)] = true
		}
	}
	return m
}

type saved struct {
	chars  map[string]*Char
	lastOp map[string]int64 // per SavedVariables file
	addon  string           // version of the addon that wrote last
}

func readSaved(files []string) (*saved, error) {
	out := &saved{chars: map[string]*Char{}, lastOp: map[string]int64{}}
	var first error
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err == nil {
			var v table
			if v, err = parseSaved(string(b)); err == nil {
				db := tab(v["GearCompassDB"])
				lo, _ := db["lastOp"].(float64)
				out.lastOp[f] = int64(lo)
				if v := str(db["addon"]); newer(v, out.addon) || out.addon == "" {
					out.addon = v
				}
				for k, x := range tab(db["chars"]) {
					t := tab(x)
					c := &Char{Key: k, Name: str(t["name"]), Realm: str(t["realm"]), Faction: str(t["faction"]), Class: num(t["class"]),
						Race: num(t["race"]), Level: num(t["level"]), Updated: num(t["updated"]), Skills: intMap(tab(t["skills"])),
						Rep: intMap(tab(t["rep"])), Count: intMap(tab(t["count"])), Recipes: boolMap(tab(t["recipes"])),
						Scanned: boolMap(tab(t["scanned"])), Done: idSet(str(t["quests"])), Log: idSet(str(t["log"])), List: map[int]int{}, file: f}
					c.Equip, c.Bag, c.Bank, c.Tree = intMap(tab(t["equip"])), intMap(tab(t["bag"])), intMap(tab(t["bank"])), num(t["tree"])
					c.HasGear, c.Money = t["equip"] != nil, num(t["money"])
					for i, p := range strings.SplitN(str(t["points"]), ",", 3) {
						c.Points[i] = atoi(p)
					}
					c.Extra = map[int]map[string]float64{}
					for id, e := range tab(t["extra"]) {
						m := map[string]float64{}
						for k, n := range tab(e) {
							m[k], _ = n.(float64)
						}
						c.Extra[atoi(id)] = m
					}
					c.HasQuests = c.Level > 0
					c.Side = map[string]int{"Alliance": 1, "Horde": 2}[c.Faction]
					for i, e := range tab(t["list"]) {
						c.List[atoi(i)] = num(tab(e)["t"])
					}
					if old := out.chars[k]; old == nil || old.Updated < c.Updated {
						out.chars[k] = c
					}
				}
			}
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return out, first
}

// applyPending shows changes made here right away, and drops those the game has already taken over.
func applyPending(s *saved, ops []Op) (keep []Op) {
	for _, o := range ops {
		c := s.chars[o.Char]
		if c == nil || o.ID <= s.lastOp[c.file] {
			continue
		}
		keep = append(keep, o)
		if o.Op == "add" {
			if _, ok := c.List[o.Item]; !ok {
				c.List[o.Item] = int(o.T)
			}
		} else {
			delete(c.List, o.Item)
		}
	}
	return keep
}

var classRe = regexp.MustCompile(`\s+`)

func pct(p float64, de bool) string {
	s := strconv.FormatFloat(p, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	if de {
		return strings.Replace(s, ".", ",", 1) + " %"
	}
	return s + "%"
}

// short is the one-line summary shown inside the game.
func (w *Way) short(de bool) string {
	n := func(x Name) string {
		if de {
			return x.De
		}
		return x.En
	}
	p := func(a, b string) string {
		if de {
			return a
		}
		return b
	}
	if w.Block == "closed" {
		return p("Raid noch nicht geöffnet: ", "Raid not open yet: ") + n(*w.Closed)
	} else if w.Block != "" {
		return p("Für diesen Charakter nicht zu bekommen", "Out of reach for this character")
	}
	at := ""
	if w.Dungeon != nil {
		at = ", " + n(w.Dungeon.Name)
	} else if w.Place != nil {
		at = ", " + n(w.Place.Zone)
	}
	s := ""
	switch w.T {
	case "quest":
		s = "Quest: " + n(w.Name) + at
		open := 0
		for _, q := range w.Quests {
			if q.S == "open" {
				open++
			}
		}
		if open > 1 {
			s += fmt.Sprintf(p(" (noch %d Quests)", " (%d quests left)"), open)
		}
	case "vendor":
		s = p("Händler: ", "Vendor: ") + n(w.Name) + at
	case "craft":
		s = n(*w.Prof) + ": " + n(w.Name)
	case "pvp":
		s = p("PvP-Händler", "PvP vendor")
		if w.Rank > 0 {
			s = fmt.Sprintf(p("PvP-Rang %d", "PvP rank %d"), w.Rank)
		}
	case "trade":
		s = p("Auktionshaus", "Auction house")
	default:
		switch w.Kind {
		case "world":
			s = p("World Drop", "World drop")
			if w.Lo > 0 {
				s += fmt.Sprintf(p(", Mobs Stufe %d–%d", ", mobs level %d–%d"), w.Lo, w.Hi)
			}
		case "trash":
			s = p("Trash", "Trash") + at
		case "shared":
			s = p("Mehrere Bosse", "Several bosses") + at
		default:
			s = n(w.Name) + at
		}
		if w.Chance > 0 {
			s += " (" + pct(w.Chance, de) + ")"
		}
	}
	for _, r := range w.Reqs {
		if r.S == "miss" && r.K == "rep" {
			s += fmt.Sprintf(p(" – Ruf fehlt: %s", " – needs %s reputation"), n(*r.Name))
		}
		if r.S == "miss" && r.K == "key" {
			s += p(" – fehlt: ", " – missing: ") + n(*r.Name)
		}
	}
	return classRe.ReplaceAllString(s, " ")
}

// appData is the file the addon reads on the next interface reload.
func (d *DB) appData(chars map[string]*Char, ops []Op, noLog bool) []byte {
	var b bytes.Buffer
	b.WriteString("-- Written by the GearCompass app. Do not edit.\nGearCompass_AppData = {\n")
	fmt.Fprintf(&b, "log = %t,\nops = {\n", !noLog)
	for _, o := range ops {
		fmt.Fprintf(&b, "{ id = %d, char = %s, item = %d, op = %s, t = %d },\n", o.ID, luaQuote(o.Char), o.Item, luaQuote(o.Op), o.T)
	}
	b.WriteString("},\ninfo = {\n")
	track, spells := map[int]bool{}, map[int]bool{}
	done := map[int]bool{}
	var cs []*Char
	for _, c := range chars {
		cs = append(cs, c)
	}
	// one text per item: the character played last wins
	sort.Slice(cs, func(i, j int) bool {
		return cs[i].Updated > cs[j].Updated || cs[i].Updated == cs[j].Updated && cs[i].Key < cs[j].Key
	})
	for _, c := range cs {
		for _, id := range sortedKeys(c.List) {
			track[id] = true
			v := d.view(c, id)
			for _, w := range v.Ways {
				if w.T == "craft" {
					spells[w.ID] = true
				}
				for _, m := range w.Mats {
					track[m.ID] = true
				}
				for _, p := range w.Pats {
					track[p.ID] = true
				}
				for _, r := range w.Reqs {
					if r.K == "key" && r.ID != 0 {
						track[r.ID] = true
					}
				}
			}
			if done[id] || len(v.Ways) == 0 {
				continue
			}
			done[id] = true
			var maps []string
			for _, m := range v.MapHints {
				maps = append(maps, strconv.Itoa(m))
			}
			fmt.Fprintf(&b, "[%d] = { de = %s, en = %s, m = { %s } },\n", id, luaQuote(v.Ways[0].short(true)), luaQuote(v.Ways[0].short(false)), strings.Join(maps, ", "))
		}
	}
	list := func(m map[int]bool) string {
		var s []string
		for _, k := range sortedKeys(m) {
			s = append(s, strconv.Itoa(k))
		}
		return strings.Join(s, ", ")
	}
	fmt.Fprintf(&b, "},\ntrack = { %s },\nspells = { %s },\n}\n", list(track), list(spells))
	return b.Bytes()
}

func sortedKeys[V any](m map[int]V) []int {
	l := make([]int, 0, len(m))
	for k := range m {
		l = append(l, k)
	}
	sort.Ints(l)
	return l
}
