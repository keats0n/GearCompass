package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed data/*.gz
var embedded embed.FS

//go:embed data/date.txt
var dateFile string
var embeddedDate, _ = time.Parse("2006-01-02", strings.TrimSpace(dateFile))

type Name struct {
	En string `json:"en"`
	De string `json:"de"`
}

// blank: nothing but a number is known
func (n Name) blank() bool { return n.En == "" || n.En == "?" || n.En[0] == '#' && atoi(n.En[1:]) > 0 }

func nm(en, de string) Name {
	if de == "" {
		de = en
	}
	if en == "" {
		en = de
	}
	return Name{en, de}
}

// ---------------------------------------------------------------- Zenial Gear Data
type gSrc struct {
	T  string  `json:"t"`
	ID int     `json:"id"`
	P  float64 `json:"p"`
	Sk int     `json:"sk"`
	Lv int     `json:"lv"`
	Sp int     `json:"sp"`
	N  string  `json:"n"`
	De string  `json:"de"`
	Lo int     `json:"lo"`
	Hi int     `json:"hi"`
	F  int     `json:"f"`
	Rk int     `json:"rank"`
}
type gFx struct {
	T  string `json:"t"`
	En string `json:"en"`
	De string `json:"de"`
}
type gItem struct {
	N   string         `json:"n"`
	Ic  int            `json:"ic"`
	De  string         `json:"de"`
	Q   int            `json:"q"`
	IL  int            `json:"il"`
	RL  int            `json:"rl"`
	S   int            `json:"s"`
	C   int            `json:"c"`
	K   int            `json:"k"`
	Cl  int            `json:"cl"`
	Ra  int            `json:"ra"`
	B   int            `json:"b"`
	Set int            `json:"set"`
	Ar  int            `json:"ar"`
	D   []float64      `json:"d"`
	St  map[string]any `json:"st"`
	Fx  []gFx          `json:"fx"`
	Pd  float64        `json:"pd"`
	E   int            `json:"e"`
	Src []gSrc         `json:"src"`
}
type gNpc struct {
	N, De  string
	Lo, Hi int
	R      int
	Z, M   int
	X, Y   float64
	I      int
	F      string
}
type gQuest struct {
	N, De string
	L, Rl int
	F     string
	Cl    int
	S     []any
	Z     int
}
type gZone struct {
	N, De string
	M     int
	Raid  int
}
type gRecipe struct {
	N, De string
	Sk    int
	It    int
	Lv    int
	Au    int
	Ri    []int
	Tr    []int
	Rg    [][]int
}
type gRitem struct {
	N, De string
	Ic    int
	Q     int
	Sk    int
	Rk    int
	Sp    int
	Vp    int
	Src   []gSrc
}
type gMat struct {
	N, De string
	Ic    int
	Q     int
	Vp    int
}
type gearFile struct {
	Game      string              `json:"game"`
	Classes   map[string]*gClass  `json:"classes"`
	Npcs      map[string]*gNpc    `json:"npcs"`
	Objects   map[string]*gNpc    `json:"objects"`
	Quests    map[string]*gQuest  `json:"quests"`
	Zones     map[string]*gZone   `json:"zones"`
	Instances map[string]*gZone   `json:"instances"`
	Sets      map[string]*gZone   `json:"sets"`
	Items     map[string]*gItem   `json:"items"`
	Recipes   map[string]*gRecipe `json:"recipes"`
	Ritems    map[string]*gRitem  `json:"ritems"`
	Materials map[string]*gMat    `json:"materials"`
}

// ---------------------------------------------------------------- LibForever* datasets
type fNames map[string]string
type fThing struct {
	Name     string    `json:"name"`
	Names    fNames    `json:"names"`
	Quality  int       `json:"quality"`
	Place    []float64 `json:"place"`
	Map      int       `json:"map"`
	Lfg      int       `json:"lfg"`
	Instance any       `json:"instance"`
	Parent   int       `json:"parent"`
}
type fBoss struct {
	Creatures []int       `json:"creatures"`
	Objects   []int       `json:"objects"`
	Kind      string      `json:"kind"`
	Loot      [][]float64 `json:"loot"`
	Name      string      `json:"name"`
	Names     fNames      `json:"names"`
	Seen      int         `json:"seen"`
	Encounter int         `json:"encounter"`
	Portrait  int         `json:"portrait"` // number of the model
}
type fInst struct {
	Bosses []*fBoss `json:"bosses"`
	Kind   string   `json:"kind"`
	Lfg    []int    `json:"lfg"`
	Map    int      `json:"map"`
	Min    int      `json:"min"`
	Max    int      `json:"max"`
	Name   string   `json:"name"`
	Names  fNames   `json:"names"`
	Sizes  []int    `json:"sizes"`
}
type fPvp struct {
	Rank int `json:"rank"`
	Side int `json:"side"`
}
type lootFile struct {
	Build     string             `json:"build"`
	Creatures map[string]*fThing `json:"creatures"`
	Drops     map[string][][]any `json:"drops"`
	Instances []*fInst           `json:"instances"`
	Items     map[string]*fThing `json:"items"`
	Objects   map[string]*fThing `json:"objects"`
	Pvp       map[string]*fPvp   `json:"pvp"`
}
type fQuest struct {
	Title       string   `json:"title"`
	Level       int      `json:"level"`
	Min         int      `json:"min_level"`
	Side        int      `json:"side"`
	Races       []int    `json:"races"`
	Classes     int      `json:"classes"`
	Kind        string   `json:"kind"`
	Repeatable  bool     `json:"repeatable"`
	Zone        int      `json:"zone"`
	Instances   []int    `json:"instances"`
	Starts      []string `json:"starts"`
	Ends        []string `json:"ends"`
	Requires    []int    `json:"requires"`
	RequiresAny []int    `json:"requires_any"`
	Objectives  [][]any  `json:"objectives"`
	Rewards     [][]int  `json:"rewards"`
	Choices     [][]int  `json:"choices"`
	Money       int      `json:"money"`
	XP          int      `json:"xp"`
	Category    int      `json:"category"`
	LeadsIn     []int    `json:"leads_in"` // quests that only point here
	Spells      []int    `json:"spells"`   // what it teaches
	Cost        int      `json:"cost"`
	Reset       string   `json:"reset"`
}
type questFile struct {
	Quests  map[string]*fQuest `json:"quests"`
	Zones   map[string]*fThing `json:"zones"`
	Npcs    map[string]*fThing `json:"npcs"`
	Objects map[string]*fThing `json:"objects"`
	Items   map[string]*fThing `json:"items"`

	Categories map[string]*fThing `json:"categories"`
}
type fFaction struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Names   fNames  `json:"names"`
	Side    int     `json:"side"`
	Rewards [][]int `json:"rewards"`
	Vendors []int   `json:"vendors"`
	Header  any     `json:"header"`
}
type fRepQuest struct {
	Reputation [][]int `json:"reputation"`
	Side       int     `json:"side"`
	Caps       [][]int `json:"caps"`
}
type factionFile struct {
	Factions []*fFaction           `json:"factions"`
	Quests   map[string]*fRepQuest `json:"quests"`
	Npcs     map[string]*fThing    `json:"npcs"`
	Objects  map[string]*fThing    `json:"objects"`
	Items    map[string]*fThing    `json:"items"`
	Prices   map[string]int        `json:"prices"`
}
type fRecipe struct {
	Spell      int     `json:"spell"`
	Name       string  `json:"name"`
	Names      fNames  `json:"names"`
	Skill      int     `json:"skill"`
	Item       int     `json:"item"`
	RecipeItem int     `json:"recipe_item"`
	Trainer    *int    `json:"trainer"`
	Auto       bool    `json:"auto"`
	Reagents   [][]int `json:"reagents"`
}
type fProf struct {
	ID       int        `json:"id"`
	Name     string     `json:"name"`
	Names    fNames     `json:"names"`
	Trainers []int      `json:"trainers"`
	Recipes  []*fRecipe `json:"recipes"`
}
type profFile struct {
	Professions []*fProf           `json:"professions"`
	RecipeItems map[string][][]any `json:"recipe_items"`
	Npcs        map[string]*fThing `json:"npcs"`
	Objects     map[string]*fThing `json:"objects"`
	Items       map[string]*fThing `json:"items"`
	Prices      map[string]int     `json:"vendor_prices"`
}
type deFile struct {
	Items   map[string]string `json:"items"`
	Npcs    map[string]string `json:"npcs"`
	Quests  map[string]string `json:"quests"`
	Objects map[string]string `json:"objects"`
	Questx  map[string]struct {
		Sk  []int `json:"sk"`
		Rep []int `json:"rep"`
	} `json:"questx"`
	Maps   map[string]struct{ N, De string }                 `json:"maps"`
	Icons  map[string]string                                 `json:"icons"`
	T05    map[string][]int                                  `json:"t05"` // piece -> tier 0 item, quests
	Reals  map[string]int                                    `json:"reals"`
	Prices map[string]int                                    `json:"prices"`
	Bis    map[string]map[string]map[string]map[string][]int `json:"bis"` // source, class, build, slot
}

// ---------------------------------------------------------------- the joined database
type drop struct {
	kind   string // npc, obj, trash, shared, world, cont
	id     int
	name   Name
	chance float64
	seen   int
	conf   string // seen, listed, classic, token
	inst   *fInst
	boss   int // index of the boss inside the instance, -1 if none
	bkind  string
	lo, hi int
	rank   int
	place  *Place
	closed *Name // raid that is not open yet
}
type vendorRef struct{ npc, faction, standing, price, reals int }

const realsVendor = 227853 // Pix Xizzix, Booty Bay
type recipe struct {
	spell, prof, skill, item int
	name                     Name
	auto                     bool
	recipeItems, trainers    []int
	trained                  bool
	mats                     [][]int
}
type DB struct {
	g         *gearFile
	l         *lootFile
	q         *questFile
	f         *factionFile
	p         *profFile
	de        *deFile
	farm      *farmFile
	areas     map[int]int // map of the game -> zone
	zoneName  map[int]Name
	drops     map[int][]drop
	rewards   map[int][]int // item -> quests
	choice    map[[2]int]bool
	vendors   map[int][]vendorRef
	recipes   map[int]*recipe
	crafted   map[int][]int // item -> spells
	npcInst   map[int]instRef
	objInst   map[int]instRef
	factions  map[int]*fFaction
	repq      map[int][][2]int // faction -> quest, amount
	search    []searchEntry
	goods     []searchEntry // materials and recipes
	maps      map[int]Name
	Date      time.Time
	bossLoot  map[instRef][]bossItem
	t05quest  map[int]bool
	gone      map[int]*Name // quests, items and recipes that Forever does not have yet, with the raid they belong to
	itemGone  map[int]*Name
	craftGone map[int]*Name
	twin      map[int]int // old item -> the one of the same name that took its place
	wanted    map[string]bool
	questsIn  map[int][]int // instance map -> quests with rewards
	after     map[int][]int // quest -> quests it opens up
	qbook     *questBook
	finds     map[string]sighting // looked up at Wowhead: names and places the data lacks
	lack      map[string]bool     // collects who has no name or place while a page is made
	leads     map[int][]int       // quest -> the quests it only points to
	miss      map[nameKey]string  // collects names without a German one while a view is made
}
type bossItem struct {
	id     int
	chance float64
	token  bool
}
type instRef struct {
	inst *fInst
	boss int
}
type searchEntry struct {
	id   int
	fold string
}

var dataFiles = map[string]string{
	"gear":        "https://raw.githubusercontent.com/ZenialAddons/Zenial-Gear-Data/main/data/gear.json",
	"loot":        "https://raw.githubusercontent.com/Danpiel/foreverdata/main/loot.json",
	"quests":      "https://raw.githubusercontent.com/Danpiel/foreverdata/main/quests.json",
	"factions":    "https://raw.githubusercontent.com/Danpiel/foreverdata/main/factions.json",
	"professions": "https://raw.githubusercontent.com/Danpiel/foreverdata/main/professions.json",
}

func gunzip(b []byte) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(z, 80<<20))
}

// loadDB reads the downloaded files from dir if they are complete, else the embedded ones.
func loadDB(dir string) (*DB, error) {
	raw := map[string][]byte{}
	date := embeddedDate
	if dir != "" {
		if st, err := os.Stat(filepath.Join(dir, "gear.json.gz")); err == nil {
			ok := true
			for n := range dataFiles {
				b, err := os.ReadFile(filepath.Join(dir, n+".json.gz"))
				if err == nil {
					raw[n], err = gunzip(b)
				}
				ok = ok && err == nil
			}
			if ok && st.ModTime().After(embeddedDate) {
				date = st.ModTime()
				for _, n := range []string{"de", "farm"} {
					if b, err := os.ReadFile(filepath.Join(dir, n+".json.gz")); err == nil {
						if x, err := gunzip(b); err == nil {
							raw[n] = x
						}
					}
				}
			} else {
				raw = map[string][]byte{}
			}
		}
	}
	for _, n := range []string{"gear", "loot", "quests", "factions", "professions", "de", "farm"} {
		if raw[n] == nil {
			b, err := embedded.ReadFile("data/" + n + ".json.gz")
			if err != nil {
				return nil, err
			}
			if raw[n], err = gunzip(b); err != nil {
				return nil, err
			}
		}
	}
	db, err := buildDB(raw)
	if err == nil {
		db.Date = date
	} else if dir != "" {
		return loadDB("")
	}
	return db, err
}

// refreshData downloads all five files, checks that they still make a complete database and only then swaps.
func refreshData(dir string, old *DB, repo string) (*DB, error) {
	raw := map[string][]byte{}
	c := &http.Client{Timeout: 90 * time.Second}
	for n, u := range dataFiles {
		r, err := c.Get(u)
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 60<<20))
		r.Body.Close()
		if err != nil {
			return nil, err
		}
		if r.StatusCode != 200 {
			return nil, fmt.Errorf("%s: %s", n, r.Status)
		}
		raw[n] = b
	}
	// German names are rebuilt every day next to the updates; without them the built-in ones stay
	var deb []byte
	if repo != "" {
		if b, err := fetch(rawBase+repo+"/data/de.json.gz", 20<<20); err == nil {
			if x, err := gunzip(b); err == nil && len(x) > 100000 && json.Valid(x) {
				deb, raw["de"] = b, x
			}
		}
	}
	if deb == nil {
		b, err := os.ReadFile(filepath.Join(dir, "de.json.gz"))
		if err != nil {
			b, _ = embedded.ReadFile("data/de.json.gz")
		}
		if raw["de"], err = gunzip(b); err != nil {
			b, _ = embedded.ReadFile("data/de.json.gz")
			raw["de"], _ = gunzip(b)
		}
	}
	var farm []byte
	if repo != "" {
		if b, err := fetch(rawBase+repo+"/data/farm.json.gz", 20<<20); err == nil {
			if x, err := gunzip(b); err == nil && len(x) > 100000 && json.Valid(x) {
				farm, raw["farm"] = b, x
			}
		}
	}
	if farm == nil {
		b, err := os.ReadFile(filepath.Join(dir, "farm.json.gz"))
		if err != nil {
			b, _ = embedded.ReadFile("data/farm.json.gz")
		}
		if raw["farm"], err = gunzip(b); err != nil {
			b, _ = embedded.ReadFile("data/farm.json.gz")
			raw["farm"], _ = gunzip(b)
		}
	}
	db, err := buildDB(raw)
	if err != nil {
		return nil, err
	}
	if len(db.g.Items) < len(old.g.Items)*8/10 || len(db.q.Quests) < len(old.q.Quests)*8/10 || len(db.l.Instances) < len(old.l.Instances)*8/10 {
		return nil, fmt.Errorf("downloaded data is incomplete")
	}
	disk.RLock()
	defer disk.RUnlock()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if deb != nil {
		if err := writeFile(filepath.Join(dir, "de.json.gz"), deb); err != nil {
			return nil, err
		}
	}
	if farm != nil {
		if err := writeFile(filepath.Join(dir, "farm.json.gz"), farm); err != nil {
			return nil, err
		}
	}
	for _, n := range []string{"loot", "quests", "factions", "professions", "gear"} { // gear last: its date marks the set
		var z bytes.Buffer
		w := gzip.NewWriter(&z)
		w.Write(raw[n])
		w.Close()
		if err := writeFile(filepath.Join(dir, n+".json.gz"), z.Bytes()); err != nil {
			return nil, err
		}
	}
	db.Date = time.Now()
	return db, nil
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }
func anyInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case string:
		return atoi(x)
	}
	return 0
}

func fold(s string) string {
	return strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "ß", "ss", "’", "'", "`", "'").Replace(strings.ToLower(s))
}

func buildDB(raw map[string][]byte) (*DB, error) {
	d := &DB{g: &gearFile{}, l: &lootFile{}, q: &questFile{}, f: &factionFile{}, p: &profFile{}, de: &deFile{}, farm: &farmFile{},
		drops: map[int][]drop{}, rewards: map[int][]int{}, choice: map[[2]int]bool{}, vendors: map[int][]vendorRef{},
		recipes: map[int]*recipe{}, crafted: map[int][]int{}, npcInst: map[int]instRef{}, objInst: map[int]instRef{},
		factions: map[int]*fFaction{}, repq: map[int][][2]int{}, maps: map[int]Name{}, bossLoot: map[instRef][]bossItem{}, questsIn: map[int][]int{}, t05quest: map[int]bool{}}
	for n, dst := range map[string]any{"gear": d.g, "loot": d.l, "quests": d.q, "factions": d.f, "professions": d.p, "de": d.de} {
		if err := json.Unmarshal(raw[n], dst); err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
	}
	if raw["farm"] != nil {
		if err := json.Unmarshal(raw["farm"], d.farm); err != nil {
			d.farm = &farmFile{}
		}
	}
	d.joinZones()
	for k, m := range d.de.Maps {
		d.maps[atoi(k)] = nm(m.N, m.De)
	}
	// names the sources lack or spell differently from the German game client
	if d.de.Items != nil && d.de.Items["277136"] == "" {
		d.de.Items["277136"] = "Brosche der Wächterinnen"
	}
	// quest series repeat a title once per class or side: one known German title names them all
	if d.de.Quests != nil {
		title := map[string]string{}
		for _, q := range d.g.Quests {
			if q.De != "" {
				if old, ok := title[q.N]; ok && old != q.De {
					title[q.N] = "-"
				} else {
					title[q.N] = q.De
				}
			}
		}
		for k, q := range d.q.Quests {
			if g := d.g.Quests[k]; d.de.Quests[k] == "" && g != nil && g.De != "" {
				d.de.Quests[k] = g.De
			}
			if t := title[q.Title]; d.de.Quests[k] == "" && t != "" && t != "-" {
				d.de.Quests[k] = t
			}
		}
	}
	for _, z := range d.g.Zones {
		if z.De == "Sturmwind" {
			z.De = "Stormwind"
		}
	}
	// several zones can share one map, such as an instance and the land around it: the land names the map
	inst := map[string]bool{}
	for _, i := range d.g.Instances {
		inst[i.N] = true
	}
	zones := map[int]*gZone{}
	for k, z := range d.g.Zones {
		zones[atoi(k)] = z
	}
	// a vendor in the capital of one side that the data does not call neutral or anything else belongs to that side
	for _, n := range d.g.Npcs {
		if n.F == "" {
			n.F = map[int]string{1519: "A", 1537: "A", 1657: "A", 2918: "A", 1637: "H", 1638: "H", 1497: "H", 2917: "H"}[n.Z]
		}
	}
	taken := map[int]bool{}
	for _, k := range sortedKeys(zones) {
		if z := zones[k]; z.M != 0 && !taken[z.M] && !inst[z.N] && k != 9 { // 9: Northshire Valley, a part of Elwynn Forest
			d.maps[z.M], taken[z.M] = nm(z.N, z.De), true
		}
	}
	fixWings(d.l)
	// open instances and their bosses
	listed := map[[2]int]bool{} // creature or -object, item
	for _, in := range d.l.Instances {
		for bi, b := range in.Bosses {
			for _, c := range b.Creatures {
				d.npcInst[c] = instRef{in, bi}
			}
			for _, o := range b.Objects {
				d.objInst[o] = instRef{in, bi}
			}
			for _, l := range b.Loot {
				if len(l) == 0 {
					continue
				}
				dr := drop{kind: "npc", inst: in, boss: bi, bkind: b.Kind, name: nm(b.Name, b.Names["deDE"]), seen: b.Seen, conf: "listed"}
				if len(b.Creatures) > 0 {
					dr.id = b.Creatures[0]
				} else if len(b.Objects) > 0 {
					dr.kind, dr.id = "obj", b.Objects[0]
				}
				if b.Kind == "trash" || b.Kind == "shared" {
					dr.kind = b.Kind
					if b.Kind == "shared" {
						dr.name = nm("several bosses", "mehrere Bosse")
					}
				}
				if len(l) > 1 && l[1] > 0 {
					dr.chance, dr.conf = l[1], "seen"
				}
				it := int(l[0])
				d.bossLoot[instRef{in, bi}] = append(d.bossLoot[instRef{in, bi}], bossItem{it, dr.chance, false})
				d.drops[it] = append(d.drops[it], dr)
				for _, c := range b.Creatures {
					listed[[2]int{c, it}] = true
				}
				for _, o := range b.Objects {
					listed[[2]int{-o, it}] = true
				}
			}
		}
	}
	// what players saw drop anywhere else
	for k, ds := range d.l.Drops {
		it := atoi(k)
		for _, e := range ds {
			if len(e) < 2 {
				continue
			}
			t, id := str(e[0]), anyInt(e[1])
			ch := 0.0
			if len(e) > 2 {
				ch, _ = e[2].(float64)
			}
			conf := "listed"
			if ch > 0 {
				conf = "seen"
			}
			key := id
			if t == "o" {
				key = -id
			}
			if t == "w" || listed[[2]int{key, it}] {
				continue
			}
			listed[[2]int{key, it}] = true
			d.drops[it] = append(d.drops[it], d.dropBy(t == "o", id, ch, conf))
		}
	}
	add := func(it int, set int, src []gSrc) {
		for _, s := range src {
			switch s.T {
			case "drop", "obj":
				key := s.ID
				if s.T == "obj" {
					key = -s.ID
				}
				if listed[[2]int{key, it}] {
					continue
				}
				listed[[2]int{key, it}] = true
				conf := "classic"
				if s.P == 0 {
					conf = "listed"
				}
				if set >= 2098 && set <= 2115 {
					conf = "token"
				}
				x := d.dropBy(s.T == "obj", s.ID, s.P, conf)
				if s.T == "drop" {
					d.notYet(&x, d.g.Npcs[strconv.Itoa(s.ID)])
				}
				if conf == "token" && x.inst != nil && x.boss >= 0 {
					k := instRef{x.inst, x.boss}
					d.bossLoot[k] = append(d.bossLoot[k], bossItem{it, 0, true})
				}
				d.drops[it] = append(d.drops[it], x)
			case "cont":
				d.drops[it] = append(d.drops[it], drop{kind: "cont", id: s.ID, name: nm(s.N, s.De), conf: "classic", boss: -1})
			case "world":
				x := drop{kind: "world", lo: s.Lo, hi: s.Hi, conf: "classic", boss: -1}
				d.notYet(&x, nil)
				d.drops[it] = append(d.drops[it], x)
			case "vendor":
				d.addVendor(it, vendorRef{npc: s.ID})
			case "quest":
				d.addReward(it, s.ID)
			}
		}
	}
	for k, q := range d.q.Quests {
		for _, r := range q.Rewards {
			d.addReward(r[0], atoi(k))
		}
		for _, r := range q.Choices {
			d.addReward(r[0], atoi(k))
			d.choice[[2]int{r[0], atoi(k)}] = true
		}
	}
	for k, l := range d.de.T05 {
		for _, q := range l[1:] {
			d.addReward(atoi(k), q)
			d.t05quest[q] = true
		}
	}
	for k, n := range d.de.Reals {
		d.addVendor(atoi(k), vendorRef{npc: realsVendor, reals: n})
	}
	for _, f := range d.f.Factions {
		d.factions[f.ID] = f
		for _, r := range f.Rewards {
			for _, v := range f.Vendors {
				d.addVendor(r[1], vendorRef{v, f.ID, r[0], d.f.Prices[strconv.Itoa(r[1])], 0})
			}
			if len(f.Vendors) == 0 {
				d.addVendor(r[1], vendorRef{0, f.ID, r[0], d.f.Prices[strconv.Itoa(r[1])], 0})
			}
		}
	}
	for k, i := range d.g.Items {
		it := atoi(k)
		add(it, i.Set, i.Src)
		for _, s := range i.Src {
			if s.T == "rep" { // gear data counts from 0 (hated), the factions data from 1
				d.setRep(it, s.F, s.Lv+1)
			}
		}
	}
	for k, i := range d.g.Ritems {
		add(atoi(k), 0, i.Src)
		for _, s := range i.Src {
			if s.T == "rep" {
				d.setRep(atoi(k), s.F, s.Lv+1)
			}
		}
	}
	for k, es := range d.p.RecipeItems {
		it := atoi(k)
		for _, e := range es {
			if len(e) < 2 {
				continue
			}
			id := anyInt(e[1])
			ch := 0.0
			if len(e) > 2 {
				ch, _ = e[2].(float64)
			}
			switch t := str(e[0]); t {
			case "v":
				d.addVendor(it, vendorRef{npc: id, price: d.p.Prices[k]})
			case "q":
				d.addReward(it, id)
			case "d", "o":
				key := id
				if t == "o" {
					key = -id
				}
				if !listed[[2]int{key, it}] {
					listed[[2]int{key, it}] = true
					conf := "listed"
					if ch > 0 {
						conf = "seen"
					}
					d.drops[it] = append(d.drops[it], d.dropBy(t == "o", id, ch, conf))
				}
			case "w":
				if len(d.drops[it]) == 0 {
					d.drops[it] = append(d.drops[it], drop{kind: "world", conf: "listed", boss: -1})
				}
			}
		}
	}
	// recipes: Zenial for trainers, LibForeverProfessions for skill and materials
	for k, r := range d.g.Recipes {
		x := &recipe{spell: atoi(k), prof: r.Sk, skill: r.Lv, item: r.It, name: nm(r.N, r.De), auto: r.Au == 1,
			recipeItems: r.Ri, trainers: r.Tr, mats: r.Rg, trained: len(r.Tr) > 0}
		if len(r.Ri) > 0 && len(r.Tr) == 0 {
			if ri := d.g.Ritems[strconv.Itoa(r.Ri[0])]; ri != nil && ri.Rk > 0 {
				x.skill = ri.Rk
			}
		}
		d.recipes[x.spell] = x
	}
	for _, p := range d.p.Professions {
		for _, r := range p.Recipes {
			x := d.recipes[r.Spell]
			if x == nil {
				x = &recipe{spell: r.Spell, prof: p.ID, item: r.Item, name: nm(r.Name, r.Names["deDE"])}
				d.recipes[r.Spell] = x
			}
			if r.Skill > 0 {
				x.skill = r.Skill
			}
			if len(r.Reagents) > 0 {
				x.mats = r.Reagents
			}
			x.auto = x.auto || r.Auto
			if r.RecipeItem != 0 && len(x.recipeItems) == 0 {
				x.recipeItems = []int{r.RecipeItem}
			}
			if r.Trainer != nil {
				x.trained = true
				if len(x.trainers) == 0 {
					x.trainers = p.Trainers
				}
			}
		}
	}
	for sp, r := range d.recipes {
		if r.item != 0 {
			d.crafted[r.item] = append(d.crafted[r.item], sp)
		}
	}
	for k, q := range d.f.Quests {
		for _, r := range q.Reputation {
			if len(r) == 2 && r[1] > 0 {
				d.repq[r[0]] = append(d.repq[r[0]], [2]int{atoi(k), r[1]})
			}
		}
	}
	for _, l := range d.repq {
		sort.Slice(l, func(a, b int) bool { return l[a][1] > l[b][1] || l[a][1] == l[b][1] && l[a][0] < l[b][0] })
	}
	for _, m := range []map[int][]int{d.rewards, d.crafted} {
		for _, l := range m {
			sort.Ints(l)
		}
	}
	for _, l := range d.bossLoot {
		sort.Slice(l, func(a, b int) bool { return l[a].id < l[b].id })
	}
	for k, q := range d.q.Quests {
		if len(q.Rewards)+len(q.Choices) > 0 {
			for _, m := range q.Instances {
				d.questsIn[m] = append(d.questsIn[m], atoi(k))
			}
		}
	}
	d.joinAfter()
	for _, l := range d.questsIn {
		sort.Ints(l)
	}
	d.joinFarm()
	d.joinShut()
	for k, m := range d.g.Materials {
		if d.g.Items[k] == nil && m.N != "" {
			d.goods = append(d.goods, searchEntry{atoi(k), fold(m.N + "\n" + m.De)})
		}
	}
	for k, m := range d.g.Ritems {
		if d.g.Items[k] == nil && m.N != "" {
			d.goods = append(d.goods, searchEntry{atoi(k), fold(m.N + "\n" + m.De)})
		}
	}
	sort.Slice(d.goods, func(a, b int) bool { return d.goods[a].id < d.goods[b].id })
	for k, i := range d.g.Items {
		if d.twin[atoi(k)] == 0 {
			d.search = append(d.search, searchEntry{atoi(k), fold(i.N + "\n" + i.De)})
		}
	}
	sort.Slice(d.search, func(a, b int) bool { return d.search[a].id < d.search[b].id })
	if len(d.g.Classes) < 9 || len(d.g.Items) < 5000 || len(d.q.Quests) < 2000 || len(d.l.Instances) < 20 {
		return nil, fmt.Errorf("data is incomplete")
	}
	d.addNames(nil) // German names of bosses that only the creature lists know
	return d, nil
}

// fixWings: the loot data files two bosses behind the locked door of Upper Blackrock Spire under the lower wing.
func fixWings(l *lootFile) {
	var lower, upper *fInst
	for _, i := range l.Instances {
		switch i.Name {
		case "Lower Blackrock Spire":
			lower = i
		case "Upper Blackrock Spire":
			upper = i
		}
	}
	if lower == nil || upper == nil {
		return
	}
	var stay, move []*fBoss
	for _, b := range lower.Bosses {
		if b.Name == "Pyroguard Emberseer" || b.Name == "Goraluk Anvilcrack" {
			move = append(move, b)
		} else {
			stay = append(stay, b)
		}
	}
	lower.Bosses, upper.Bosses = stay, append(move, upper.Bosses...)
}

func (d *DB) addReward(it, q int) {
	if g := d.g.Quests[strconv.Itoa(q)]; g != nil && (strings.Contains(g.N, "<NYI>") || strings.Contains(g.N, "Ultimate Test Quest")) {
		return // left over from development, never in the game
	}
	for _, x := range d.rewards[it] {
		if x == q {
			return
		}
	}
	d.rewards[it] = append(d.rewards[it], q)
}

func (d *DB) addVendor(it int, v vendorRef) {
	for i, x := range d.vendors[it] {
		if x.npc == v.npc {
			if v.faction != 0 {
				d.vendors[it][i].faction, d.vendors[it][i].standing = v.faction, v.standing
			}
			if v.price != 0 {
				d.vendors[it][i].price = v.price
			}
			if v.reals != 0 {
				d.vendors[it][i].reals = v.reals
			}
			return
		}
	}
	d.vendors[it] = append(d.vendors[it], v)
}

func (d *DB) setRep(it, f, st int) {
	for i := range d.vendors[it] {
		if d.vendors[it][i].faction == 0 {
			d.vendors[it][i].faction, d.vendors[it][i].standing = f, st
		}
	}
	if len(d.vendors[it]) == 0 {
		d.addVendor(it, vendorRef{0, f, st, 0, 0})
	}
}

// ---------------------------------------------------------------- names and places
type Place struct {
	Zone Name    `json:"zone"`
	X    float64 `json:"x,omitempty"`
	Y    float64 `json:"y,omitempty"`
	Inst int     `json:"inst,omitempty"`
	Area int     `json:"area,omitempty"`
}

func (d *DB) itemName(id int) Name {
	k := strconv.Itoa(id)
	if i := d.g.Items[k]; i != nil {
		if i.De == "" {
			d.missing("item", id, i.N)
		}
		return nm(i.N, i.De)
	}
	if i := d.g.Ritems[k]; i != nil {
		if i.De == "" {
			d.missing("item", id, i.N)
		}
		return nm(i.N, i.De)
	}
	if i := d.g.Materials[k]; i != nil && i.N != "" {
		if i.De == "" {
			d.missing("item", id, i.N)
		}
		return nm(i.N, i.De)
	}
	for _, m := range []map[string]*fThing{d.q.Items, d.l.Items, d.p.Items, d.f.Items} {
		if t := m[k]; t != nil {
			if d.de.Items[k] == "" {
				d.missing("item", id, t.Name)
			}
			return nm(t.Name, d.de.Items[k])
		}
	}
	return nm("Item "+k, d.de.Items[k])
}

func (d *DB) instName(m int) *Name {
	k := strconv.Itoa(m)
	g := d.g.Instances[k]
	if g != nil {
		n := nm(g.N, g.De)
		return &n
	}
	for _, i := range d.l.Instances {
		if i.Map == m {
			n := nm(i.Name, i.Names["deDE"])
			return &n
		}
	}
	return nil
}

func (d *DB) openInst(m int) bool {
	for _, i := range d.l.Instances {
		if i.Map == m {
			return true
		}
	}
	return false
}

func (d *DB) thing(obj bool, id int) (Name, *Place, *gNpc) {
	k := strconv.Itoa(id)
	var gm map[string]*gNpc
	var fs []map[string]*fThing
	de := ""
	if obj {
		gm, fs, de = d.g.Objects, []map[string]*fThing{d.q.Objects, d.l.Objects, d.f.Objects, d.p.Objects}, d.de.Objects[k]
	} else {
		gm, fs, de = d.g.Npcs, []map[string]*fThing{d.q.Npcs, d.l.Creatures, d.f.Npcs, d.p.Npcs}, d.de.Npcs[k]
	}
	g := gm[k]
	var n Name
	var p *Place
	for _, m := range fs {
		t := m[k]
		if t == nil {
			continue
		}
		if n.En == "" {
			n = nm(t.Name, de)
		}
		if p != nil {
			continue
		}
		im := t.Map
		if im == 0 && t.Instance != nil {
			if s := str(t.Instance); s != "" {
				im = atoi(strings.SplitN(s, ":", 2)[0])
			} else {
				im = anyInt(t.Instance)
			}
		}
		if im != 0 {
			if in := d.instName(im); in != nil {
				p = &Place{Zone: *in, Inst: im}
			}
		} else if len(t.Place) == 3 {
			if z, ok := d.maps[int(t.Place[0])]; ok {
				p = &Place{Zone: z, X: t.Place[1] * 100, Y: t.Place[2] * 100, Area: d.areas[int(t.Place[0])]}
			}
		}
	}
	if g != nil {
		if g.De != "" {
			de = g.De
		}
		if n.En == "" {
			n = nm(g.N, de)
		} else if n.De == n.En {
			n = nm(n.En, de)
		}
		if p == nil {
			if g.I != 0 {
				if in := d.instName(g.I); in != nil {
					p = &Place{Zone: *in, Inst: g.I}
				}
			} else if z := d.g.Zones[strconv.Itoa(g.Z)]; z != nil {
				p = &Place{Zone: nm(z.N, z.De), X: g.X, Y: g.Y, Area: d.areas[z.M]}
			}
		}
	}
	if f := map[bool]map[string]*farmNpc{false: d.farm.Npcs, true: d.farm.Objects}[obj][k]; f != nil && n.En == "" {
		if de == "" {
			de = f.De
		}
		n = nm(f.N, de)
		if p == nil && f.I != 0 {
			if in := d.instName(f.I); in != nil {
				p = &Place{Zone: *in, Inst: f.I}
			}
		}
		if p == nil { // the zone with the most places
			top := 0
			for z, s := range f.S {
				if a := atoi(z); len(s) >= 3 && d.zoneName[a].En != "" && (p == nil || s[0] > top || s[0] == top && a < p.Area) {
					p, top = &Place{Zone: d.zoneName[a], X: float64(s[1]) / 10, Y: float64(s[2]) / 10, Area: a}, s[0]
				}
			}
		}
	}
	if f := map[bool]map[string]*farmNpc{false: guide().Npcs, true: guide().Objects}[obj][k]; f != nil && n.En == "" {
		if de == "" {
			de = f.De
		}
		n = nm(f.N, de)
	}
	if n.En == "" {
		n = nm("#"+k, "")
	} else if de == "" {
		d.missing(map[bool]string{false: "npc", true: "object"}[obj], id, n.En)
	}
	return n, p, g
}

func (d *DB) dropBy(obj bool, id int, ch float64, conf string) drop {
	x := drop{kind: "npc", id: id, chance: ch, conf: conf, boss: -1}
	ref, ok := d.npcInst[id]
	if obj {
		x.kind = "obj"
		ref, ok = d.objInst[id]
	}
	n, p, g := d.thing(obj, id)
	x.name, x.place = n, p
	if g != nil {
		x.lo, x.hi, x.rank = g.Lo, g.Hi, g.R
	}
	if ok {
		b := ref.inst.Bosses[ref.boss]
		x.inst, x.boss, x.bkind = ref.inst, ref.boss, b.Kind
		if b.Name != "" {
			x.name = nm(b.Name, b.Names["deDE"])
		}
		x.seen = b.Seen
		return x
	}
	if p != nil && p.Inst != 0 {
		if !d.openInst(p.Inst) {
			z := p.Zone
			x.closed = &z
		} else {
			for _, i := range d.l.Instances { // the wing is unknown unless the dungeon has only one
				if i.Map == p.Inst {
					if x.inst != nil {
						x.inst = nil
						break
					}
					x.inst = i
				}
			}
		}
	}
	return x
}
