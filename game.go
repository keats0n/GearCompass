package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
)

//go:embed addon/GearCompass
var addonFiles embed.FS

type Op struct {
	ID   int64  `json:"id"`
	Char string `json:"char"`
	Item int    `json:"item,omitempty"`
	Op   string `json:"op"` // add, remove, newlist, rename, dellist
	T    int64  `json:"t"`
	List string `json:"list,omitempty"` // empty: the first list, "To Get"
	N    int    `json:"n,omitempty"`    // how many
	To   string `json:"to,omitempty"`   // new name
}

// Entry is an item on one of the lists.
type Entry struct {
	T int    `json:"t"`
	L string `json:"l,omitempty"`
	N int    `json:"n,omitempty"`
	G int    `json:"g,omitempty"` // when it was won or found; it then counts as done, wherever it is now
}

// Local is the list of somebody who has not connected the game yet.
type Local struct {
	List  map[int]Entry `json:"list,omitempty"`
	Lists []string      `json:"lists,omitempty"`
}

type Config struct {
	Local  Local  `json:"local"`
	WowDir string `json:"wowDir"` // the flavor folder, e.g. ...\World of Warcraft\_forever_
	Lang   string `json:"lang"`
	Char   string `json:"char"`
	Ops    []Op   `json:"ops"`

	Specs      map[string][2]string         `json:"specs"`          // character -> main and second specialization
	Sets       map[string]map[string]string `json:"sets,omitempty"` // character -> saved gear set -> specialization
	SetsMended bool                         `json:"setsMended,omitempty"`
	Mats       map[string][]int             `json:"mats,omitempty"`       // character -> recipes whose materials were put on a list
	NoLog      bool                         `json:"noLog"`                // do not use the combat log
	NoLive     bool                         `json:"noLive,omitempty"`     // the addon draws no strip and the app reads none
	Thin       bool                         `json:"thin,omitempty"`       // the thin line can be read on this computer
	Big        bool                         `json:"big,omitempty"`        // it could not be: the addon draws larger
	Popout     bool                         `json:"popout,omitempty"`     // the live map comes up in a window of its own
	LiveAlways bool                         `json:"liveAlways,omitempty"` // also outside of dungeons
	NoAuto     bool                         `json:"noAuto,omitempty"`     // the live page does not open by itself
	Theme      string                       `json:"theme"`
	Repo       string                       `json:"repo"` // where updates come from, if the build does not say
}

// liveMode is what the addon is told: false, "dungeon" or "always".
func (c *Config) liveMode() string {
	switch {
	case c.NoLive:
		return "false"
	case c.LiveAlways:
		return `"always"`
	}
	return `"dungeon"`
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
		c = append(c, launcherWow(filepath.Join(os.Getenv("ProgramData"), "Battle.net", "Agent", "product.db"))...)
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

var productRe = regexp.MustCompile(`(?i)[a-z]:[/\\\\][^\x00-\x1f<>"|?*]*`)

// launcherWow reads where the Battle.net app has installed its games. The file is binary, the folders in it are plain text.
func launcherWow(file string) []string {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range productRe.FindAll(b, 200) {
		p := string(m)
		for i := strings.Index(strings.ToLower(p), "warcraft"); i > 0; i = -1 { // cut what follows the name of the folder
			if j := strings.IndexAny(p[i:], `/\`); j >= 0 {
				out = append(out, filepath.FromSlash(p[:i+j]))
			}
			out = append(out, filepath.FromSlash(p[:i+len("warcraft")]))
		}
		out = append(out, filepath.FromSlash(p))
	}
	return out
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
	addon  []string         // versions of the addon that wrote these files
}

// readSaved reads what the addon has saved. The game empties or removes a file for a moment while it writes it, so the
// last good content of each file is kept in good and stands in until the new one is complete.
func readSaved(files []string, good map[string][]byte) (*saved, error) {
	out := &saved{chars: map[string]*Char{}, lastOp: map[string]int64{}}
	var first error
	for _, f := range files {
		v, b, err := readTable(f)
		if err == nil {
			good[f] = b
		} else if old := good[f]; old != nil {
			if errors.Is(err, os.ErrNotExist) {
				err = nil
			}
			v, _ = parseSaved(string(old))
		}
		if v != nil {
			db := tab(v["GearCompassDB"])
			lo, _ := db["lastOp"].(float64)
			out.lastOp[f] = int64(lo)
			out.addon = append(out.addon, str(db["addon"]))
			for k, x := range tab(db["chars"]) {
				t := tab(x)
				c := &Char{Key: k, Name: str(t["name"]), Realm: str(t["realm"]), Faction: str(t["faction"]), Class: num(t["class"]),
					Race: num(t["race"]), Level: num(t["level"]), Updated: num(t["updated"]), Skills: intMap(tab(t["skills"])),
					Rep: intMap(tab(t["rep"])), Count: intMap(tab(t["count"])), Recipes: boolMap(tab(t["recipes"])),
					Scanned: boolMap(tab(t["scanned"])), Done: idSet(str(t["quests"])), Log: idSet(str(t["log"])), List: map[int]Entry{}, file: f}
				c.Equip, c.Bag, c.Bank, c.Tree = intMap(tab(t["equip"])), intMap(tab(t["bag"])), intMap(tab(t["bank"])), num(t["tree"])
				c.HasGear, c.Money = t["equip"] != nil, num(t["money"])
				c.Runs = runsOf(k, tab(t["runs"]))
				for i, p := range strings.SplitN(str(t["points"]), ",", 3) {
					c.Points[i] = atoi(p)
				}
				c.Extra, c.Names = map[int]map[string]float64{}, map[int]string{}
				for id, e := range tab(t["extra"]) {
					m := map[string]float64{}
					for k, n := range tab(e) {
						if s, ok := n.(string); ok && k == "n" {
							c.Names[atoi(id)] = s
							continue
						}
						m[k], _ = n.(float64)
					}
					c.Extra[atoi(id)] = m
				}
				c.HasQuests = c.Level > 0
				c.Side = map[string]int{"Alliance": 1, "Horde": 2}[c.Faction]
				for i, e := range tab(t["list"]) {
					e := tab(e)
					c.List[atoi(i)] = Entry{num(e["t"]), str(e["l"]), num(e["n"]), num(e["g"])}
				}
				c.Prog = map[int][]QProg{}
				for id, l := range tab(t["prog"]) {
					l := tab(l)
					for i := 1; i <= len(l); i++ {
						c.Prog[atoi(id)] = append(c.Prog[atoi(id)], progress(str(l[strconv.Itoa(i)])))
					}
				}
				c.HasSets = t["sets"] != nil
				sets := tab(t["sets"])
				for i := 1; i <= len(sets); i++ {
					x := tab(sets[strconv.Itoa(i)])
					if n := str(x["n"]); n != "" {
						c.Sets = append(c.Sets, GearSet{Name: n, Icon: num(x["i"]), On: x["on"] == true, Spec: num(x["spec"]), Items: intMap(tab(x["it"])), Skip: boolMap(tab(x["skip"]))})
					}
				}
				c.Look = map[int]gMat{}
				for slot, x := range tab(t["look"]) {
					c.Look[atoi(slot)] = gMat{N: str(tab(x)["n"]), Ic: num(tab(x)["i"]), Q: num(tab(x)["q"])}
				}
				lists := tab(t["lists"])
				for i := 1; i <= len(lists); i++ {
					if s := str(lists[strconv.Itoa(i)]); s != "" {
						c.Lists = append(c.Lists, s)
					}
				}
				if old := out.chars[k]; old == nil || old.Updated < c.Updated {
					out.chars[k] = c
				}
			}
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return out, first
}

func readTable(f string) (table, []byte, error) {
	b, err := os.ReadFile(f)
	if err != nil {
		return nil, nil, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return nil, nil, errors.New("saved variables: empty file")
	}
	v, err := parseSaved(string(b))
	if err != nil {
		return nil, nil, err
	}
	return v, b, nil
}

// applyPending shows changes made here right away, and drops those the game has already taken over.
// If not everything could be read (partial), changes for characters that are missing stay.
func applyPending(s *saved, ops []Op, partial bool) (keep []Op) {
	for _, o := range ops {
		c := s.chars[o.Char]
		if c == nil {
			if partial {
				keep = append(keep, o)
			}
			continue
		}
		if o.ID <= s.lastOp[c.file] {
			continue
		}
		keep = append(keep, o)
		c.apply(o)
	}
	return keep
}

// apply does here what applyOps in Core.lua does in the game.
func (c *Char) apply(o Op) {
	at := slices.Index(c.Lists, o.List)
	switch o.Op {
	case "add":
		e, on := c.List[o.Item]
		if !on {
			e.T = int(o.T)
		}
		if e.L, e.N = o.List, o.N; at < 0 {
			e.L = ""
		}
		c.List[o.Item] = e
	case "remove":
		delete(c.List, o.Item)
	case "newlist":
		if at < 0 && o.List != "" {
			c.Lists = append(c.Lists, o.List)
		}
	case "rename", "dellist": // the items of a deleted list go to the first one
		if at < 0 {
			return
		}
		if o.Op == "rename" {
			c.Lists[at] = o.To
		} else {
			c.Lists = slices.Delete(c.Lists, at, at+1)
		}
		for id, e := range c.List {
			if e.L == o.List {
				e.L = o.To
				c.List[id] = e
			}
		}
	}
}

var listRe = regexp.MustCompile(`^[^\x00-\x1f|"\\]{1,30}$`)

// listName checks a name for a new list. old is the list that gets the name, if there is one.
func (c *Char) listName(s, old string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if !listRe.MatchString(s) || strings.EqualFold(s, "To Get") {
		return "", fmt.Errorf("listname")
	}
	for _, l := range c.Lists {
		if l != old && strings.EqualFold(l, s) {
			return "", fmt.Errorf("listname")
		}
	}
	return s, nil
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
		if w.Closed == nil || w.Closed.En == "" {
			return p("In Forever bisher nicht aufgetaucht", "Not seen in Forever so far")
		}
		return p("Noch nicht offen: ", "Not open yet: ") + n(*w.Closed)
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
			if q.S == "open" || q.S == "log" {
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
		if r.S == "miss" && r.K == "recipe" {
			s += p(" – Rezept fehlt", " – recipe missing")
		}
	}
	return classRe.ReplaceAllString(s, " ")
}

// short is the same line for an item: materials name their zones, as in the app.
func (v *ItemView) short(de bool) string {
	if v.Mat && v.Vendor > 0 {
		if de {
			return "Händler"
		}
		return "Vendor"
	}
	if v.Mat && len(v.Zones) > 0 {
		var l []string
		for _, z := range v.Zones {
			if de {
				l = append(l, z.De)
			} else {
				l = append(l, z.En)
			}
		}
		return strings.Join(l, ", ")
	}
	if len(v.Ways) > 0 {
		return v.Ways[0].short(de)
	}
	s := map[string][2]string{"enchant": {"Entzaubern", "Disenchanting"}, "fish": {"Angeln", "Fishing"}, "skin": {"Kürschnern", "Skinning"}, "": {"Quelle unbekannt", "Source unknown"}}[v.How]
	if de {
		return s[0]
	}
	return s[1]
}

// appData is the file the addon reads on the next interface reload.
func (d *DB) appData(chars map[string]*Char, ops []Op, noLog bool, live string, big bool) []byte {
	var b bytes.Buffer
	b.WriteString("-- Written by the GearCompass app. Do not edit.\nGearCompass_AppData = {\n")
	fmt.Fprintf(&b, "log = %t,\nlive = %s,\nbig = %t,\nops = {\n", !noLog, live, big)
	for _, o := range ops {
		fmt.Fprintf(&b, "{ id = %d, char = %s, item = %d, op = %s, t = %d, l = %s, n = %d, to = %s },\n", o.ID, luaQuote(o.Char), o.Item, luaQuote(o.Op), o.T, luaQuote(o.List), o.N, luaQuote(o.To))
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
			if done[id] {
				continue
			}
			done[id] = true
			var maps []string
			for _, m := range v.MapHints {
				maps = append(maps, strconv.Itoa(m))
			}
			fmt.Fprintf(&b, "[%d] = { de = %s, en = %s, m = { %s }", id, luaQuote(v.short(true)), luaQuote(v.short(false)), strings.Join(maps, ", "))
			if len(v.Ways) > 0 { // where to sort it in
				w := v.Ways[0]
				k := w.T
				if k == "drop" && w.Dungeon == nil {
					k = map[bool]string{true: "world", false: "mob"}[w.Kind == "world"]
				}
				fmt.Fprintf(&b, ", k = %s", luaQuote(k))
				if g := w.Dungeon; g != nil {
					fmt.Fprintf(&b, ", z = %s, zd = %s", luaQuote(g.Name.En), luaQuote(g.Name.De))
					if g.Boss != nil {
						fmt.Fprintf(&b, ", i = %s, b = %d, be = %s, bd = %s, bk = %s, look = %d, c = %s", luaQuote(g.Inst), g.Boss.N, luaQuote(g.Boss.Name.En), luaQuote(g.Boss.Name.De), luaQuote(g.Boss.Kind), g.Boss.Look, strconv.FormatFloat(w.Chance, 'f', -1, 64))
					}
				} else if w.Place != nil {
					fmt.Fprintf(&b, ", z = %s, zd = %s", luaQuote(w.Place.Zone.En), luaQuote(w.Place.Zone.De))
				}
			}
			b.WriteString(" },\n")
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

var portal = regexp.MustCompile(`(?mi)^\s*SET\s+portal\s+"(\w+)"`)

// region says where the player plays, "eu" or "us", as the game has written it down; the armory asks for it.
func region(wow string) string {
	if wow == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(wow, "WTF", "Config.wtf"))
	if err != nil {
		return ""
	}
	if m := portal.FindSubmatch(b); m != nil {
		return strings.ToLower(string(m[1]))
	}
	return ""
}
