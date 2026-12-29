package main

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Char struct {
	Runs                      []*Run // latest runs, from the addon
	Key, Name, Realm, Faction string
	Class, Race, Level, Side  int
	Updated, Money            int
	Skills, Rep, Count        map[int]int
	Recipes, Scanned          map[int]bool
	Done, Log                 map[int]bool
	Prog                      map[int][]QProg // how far the quests of the log are
	HasQuests, HasGear        bool
	List                      map[int]Entry
	Lists                     []string // besides "To Get"
	Equip, Bag, Bank          map[int]int
	Extra                     map[int]map[string]float64 // what a random ending ("of the Bear") adds
	Names                     map[int]string             // and the full name with it, as the game shows it
	Tree                      int
	Points                    [3]int
	Sets                      []GearSet
	HasSets                   bool         // the addon has looked for saved sets
	Look                      map[int]gMat // shirt and tabard, which the item data does not know
	file                      string
}

// Req is one precondition. S: ok, miss, unknown, group (someone in the group is enough), note.
type Req struct {
	K     string  `json:"k"`
	S     string  `json:"s"`
	N     int     `json:"n,omitempty"`
	H     int     `json:"h,omitempty"`
	Name  *Name   `json:"name,omitempty"`
	ID    int     `json:"id,omitempty"`
	Mask  int     `json:"mask,omitempty"`
	Quest []QStep `json:"quests,omitempty"`
	From  []Brief `json:"from,omitempty"`
	Note  string  `json:"note,omitempty"`
	RepQ  []RepQ  `json:"repq,omitempty"`
}
type RepQ struct {
	ID     int    `json:"id"`
	Name   Name   `json:"name"`
	Amount int    `json:"amount"`
	Min    int    `json:"min"`
	Place  *Place `json:"place,omitempty"`
}
type Brief struct {
	Name   Name    `json:"name"`
	Place  *Place  `json:"place,omitempty"`
	Chance float64 `json:"chance,omitempty"`
	Kind   string  `json:"kind"`
	ID     int     `json:"id,omitempty"`
	Look   int     `json:"look,omitempty"`
}
type Obj struct {
	Kind string  `json:"kind"`
	ID   int     `json:"id"`
	N    int     `json:"n"`
	Name Name    `json:"name"`
	From []Brief `json:"from,omitempty"`
}
type QStep struct {
	ID    int     `json:"id"`
	Name  Name    `json:"name"`
	Level int     `json:"level"`
	Min   int     `json:"min"`
	S     string  `json:"s"` // done, log, open, unknown
	Kind  string  `json:"kind,omitempty"`
	Start []Brief `json:"start,omitempty"`
	End   []Brief `json:"end,omitempty"`
	Objs  []Obj   `json:"objs,omitempty"`
	Alt   bool    `json:"alt,omitempty"`
}
type Mat struct {
	ID     int    `json:"id"`
	Name   Name   `json:"name"`
	Need   int    `json:"need"`
	Have   int    `json:"have"`
	Vendor int    `json:"vendor,omitempty"`
	Craft  *Name  `json:"craft,omitempty"`
	From   *Brief `json:"from,omitempty"`
	Zones  []Name `json:"zones,omitempty"`
}
type Pattern struct {
	ID   int   `json:"id"`
	Name Name  `json:"name"`
	Have bool  `json:"have"`
	Ways []Way `json:"ways"`
}

// DBoss is the boss something drops from.
type DBoss struct {
	N    int    `json:"n"` // place in the list of the instance
	Name Name   `json:"name"`
	Kind string `json:"kind"`
	Look int    `json:"look,omitempty"`
	Enc  int    `json:"enc,omitempty"`
}
type Dungeon struct {
	Map  int    `json:"map"`
	Name Name   `json:"name"`
	Min  int    `json:"min"`
	Max  int    `json:"max"`
	Raid bool   `json:"raid"`
	Size []int  `json:"size"`
	Pos  int    `json:"pos,omitempty"`
	Of   int    `json:"of,omitempty"`
	Zone *Name  `json:"zone,omitempty"`
	Inst string `json:"inst,omitempty"` // key of the instance
	Art  bool   `json:"art,omitempty"`  // there is a loading screen
	Boss *DBoss `json:"boss,omitempty"`
}
type Way struct {
	Who     string    `json:"who,omitempty"` // key of the page of whoever has it
	T       string    `json:"t"`             // quest vendor craft drop pvp trade
	ID      int       `json:"id"`
	Name    Name      `json:"name"`
	Kind    string    `json:"kind,omitempty"`
	Place   *Place    `json:"place,omitempty"`
	Dungeon *Dungeon  `json:"dungeon,omitempty"`
	Chance  float64   `json:"chance,omitempty"`
	Seen    int       `json:"seen,omitempty"`
	Conf    string    `json:"conf,omitempty"`
	Lo      int       `json:"lo,omitempty"`
	Hi      int       `json:"hi,omitempty"`
	Rank    int       `json:"rank,omitempty"`
	Price   int       `json:"price,omitempty"`
	Reals   int       `json:"reals,omitempty"`
	T05     bool      `json:"t05,omitempty"` // comes packed with other pieces of the set
	Choice  bool      `json:"choice,omitempty"`
	Order   bool      `json:"order,omitempty"`
	Prof    *Name     `json:"prof,omitempty"`
	Reqs    []Req     `json:"reqs"`
	Quests  []QStep   `json:"quests,omitempty"`
	Mats    []Mat     `json:"mats,omitempty"`
	Pats    []Pattern `json:"pats,omitempty"`
	Train   []Brief   `json:"train,omitempty"`
	Learned string    `json:"learned,omitempty"`
	Block   string    `json:"block,omitempty"` // why this can not work at all
	Closed  *Name     `json:"closed,omitempty"`
	Look    int       `json:"look,omitempty"` // model of the creature or vendor
	Missing int       `json:"missing"`
	Open    int       `json:"open,omitempty"` // conditions that can not be checked
	score   float64
}
type ItemView struct {
	ID       int            `json:"id"`
	Name     Name           `json:"name"`
	Q        int            `json:"q"`
	IL       int            `json:"il"`
	RL       int            `json:"rl"`
	Slot     int            `json:"slot"`
	Class    int            `json:"class"`
	Sub      int            `json:"sub"`
	Bind     int            `json:"bind"`
	Armor    int            `json:"armor,omitempty"`
	Dmg      []float64      `json:"dmg,omitempty"`
	Stats    map[string]any `json:"stats,omitempty"`
	Fx       []gFx          `json:"fx,omitempty"`
	Set      *Name          `json:"set,omitempty"`
	Est      bool           `json:"est,omitempty"`
	Reqs     []Req          `json:"reqs"`
	Ways     []Way          `json:"ways"`
	Owned    int            `json:"owned"`
	OnList   bool           `json:"onList"`
	Added    int            `json:"added"`
	List     string         `json:"list,omitempty"`
	Need     int            `json:"need,omitempty"`
	Got      int            `json:"got,omitempty"`    // when it was won
	Mat      bool           `json:"mat,omitempty"`    // a trade good
	Kind     string         `json:"kind,omitempty"`   // mat, recipe, quest: what it is, if it can not be worn
	Vendor   int            `json:"vendor,omitempty"` // price of a trade good that vendors always have
	How      string         `json:"how,omitempty"`    // enchant, fish, skin: how a trade good is made, if no place is known
	Farm     *Farm          `json:"farm,omitempty"`
	Zones    []Name         `json:"zones,omitempty"`
	State    string         `json:"state"` // owned, ready, missing, unsure, closed, blocked, unknown
	MapHints []int          `json:"maps,omitempty"`

	Gain   *Gain  `json:"gain,omitempty"` // what it is worth for the gear the window looks at, else for the other specialization
	Beaten *Name  `json:"beaten,omitempty"`
	Unit   string `json:"unit,omitempty"`
	Off    *Name  `json:"off,omitempty"` // the specialization, if it is not the one looked at

	Quests []QuestRow `json:"quests,omitempty"` // that need it, start with it or hand it out
}

var standingFloor = []int{0, -42000, -6000, -3000, 0, 3000, 9000, 21000, 42000}

func (d *DB) questOK(c *Char, q *fQuest) string {
	if c == nil {
		return ""
	}
	if q.Side != 0 && c.Side != 0 && q.Side != c.Side {
		return "faction"
	}
	if q.Classes != 0 && c.Class > 0 && q.Classes&(1<<(c.Class-1)) == 0 {
		return "class"
	}
	if len(q.Races) > 0 && c.Race > 0 {
		for _, r := range q.Races {
			if r == c.Race {
				return ""
			}
		}
		return "race"
	}
	return ""
}

// chain lists every quest that has to be done before id, in order, then id itself.
func (d *DB) chain(c *Char, id int) []QStep {
	var out []QStep
	seen := map[int]bool{}
	var walk func(id, depth int, alt bool)
	walk = func(id, depth int, alt bool) {
		q := d.q.Quests[strconv.Itoa(id)]
		if q == nil || seen[id] || depth > 60 {
			return
		}
		seen[id] = true
		done := c != nil && c.Done[id]
		if !done || depth == 0 {
			for _, r := range q.Requires {
				if rq := d.q.Quests[strconv.Itoa(r)]; rq != nil && d.questOK(c, rq) == "" {
					walk(r, depth+1, false)
				}
			}
			if len(q.RequiresAny) > 0 {
				pick := 0
				for _, r := range q.RequiresAny {
					rq := d.q.Quests[strconv.Itoa(r)]
					if rq == nil || d.questOK(c, rq) != "" {
						continue
					}
					if pick == 0 || c != nil && (c.Done[r] || c.Log[r] && !c.Done[pick]) {
						pick = r
					}
				}
				if pick != 0 {
					walk(pick, depth+1, true)
				}
			}
		}
		out = append(out, d.questStep(c, id, q, alt))
	}
	walk(id, 0, false)
	return out
}

// pvpWay: some PvP items need no rank, or the data does not name it.
func pvpWay(rank int) Way {
	w := Way{T: "pvp", Rank: rank, Reqs: []Req{}}
	if rank > 0 {
		w.Reqs = append(w.Reqs, Req{K: "pvp", N: rank, S: "unknown"})
	}
	return w
}

func (d *DB) questName(id int) Name {
	k := strconv.Itoa(id)
	if q := d.q.Quests[k]; q != nil {
		if d.de.Quests[k] == "" {
			d.missing("quest", id, q.Title)
		}
		return nm(q.Title, d.de.Quests[k])
	}
	if g := d.g.Quests[k]; g != nil {
		if g.De == "" {
			d.missing("quest", id, g.N)
		}
		return nm(g.N, g.De)
	}
	return nm("Quest "+k, "")
}

func (d *DB) refs(l []string) []Brief {
	var out []Brief
	for _, s := range l {
		if len(s) < 2 || len(out) >= 3 {
			continue
		}
		id := atoi(s[1:])
		switch s[0] {
		case 'n', 'o':
			n, p, _ := d.thing(s[0] == 'o', id)
			b := Brief{Name: n, Place: p, Kind: map[byte]string{'n': "npc", 'o': "obj"}[s[0]], ID: id}
			if s[0] == 'n' {
				b.Look = lookOf(id)
			}
			out = append(out, b)
		case 'i':
			b := Brief{Name: d.itemName(id), Kind: "item", ID: id}
			if f := d.briefs(id, 1); len(f) > 0 {
				b.Place = f[0].Place
			}
			out = append(out, b)
		}
	}
	return out
}

func (d *DB) questStep(c *Char, id int, q *fQuest, alt bool) QStep {
	s := QStep{ID: id, Name: d.questName(id), Level: q.Level, Min: q.Min, S: "unknown", Kind: q.Kind, Alt: alt}
	if c != nil && c.HasQuests {
		s.S = "open"
		if c.Log[id] {
			s.S = "log"
		} else if c.Done[id] {
			s.S = "done"
		}
	}
	if s.S == "done" {
		return s
	}
	s.Start, s.End = d.refs(q.Starts), d.refs(q.Ends)
	ob := q.Objectives
	if g := guide().Quests[strconv.Itoa(id)]; g != nil { // gaps of the first source
		if len(ob) == 0 {
			ob = g.Ob
		}
		if s.Start == nil {
			s.Start = d.refs(g.Start)
		}
		if s.End == nil {
			s.End = d.refs(g.End)
		}
	}
	for _, o := range ob {
		if len(o) < 2 {
			continue
		}
		x := Obj{Kind: str(o[0]), ID: anyInt(o[1]), N: 1}
		if len(o) > 2 && anyInt(o[2]) > 0 {
			x.N = anyInt(o[2])
		}
		switch x.Kind {
		case "item":
			x.Name, x.From = d.itemName(x.ID), d.briefs(x.ID, 2)
		case "npc", "talk", "object":
			n, p, _ := d.thing(x.Kind == "object", x.ID)
			x.Name = n
			if p != nil {
				x.From = []Brief{{Name: n, Place: p, Kind: "npc"}}
			}
		default:
			continue
		}
		s.Objs = append(s.Objs, x)
	}
	return s
}

// briefs is the short answer to "where does this come from", for quest items and materials.
func (d *DB) briefs(item, n int) []Brief {
	ds := append([]drop(nil), d.drops[item]...)
	sort.SliceStable(ds, func(a, b int) bool { return ds[a].chance > ds[b].chance })
	var out []Brief
	for _, x := range ds {
		if len(out) >= n || x.kind == "world" {
			break
		}
		d.missingDrop(x)
		out = append(out, Brief{Name: x.name, Place: d.dropPlace(x), Chance: x.chance, Kind: x.kind})
	}
	if len(out) == 0 {
		for _, v := range d.vendors[item] {
			if v.npc != 0 {
				nme, p, _ := d.thing(false, v.npc)
				return []Brief{{Name: nme, Place: p, Kind: "vendor"}}
			}
		}
	}
	return out
}

func (d *DB) dropPlace(x drop) *Place {
	if x.inst != nil {
		return &Place{Zone: nm(x.inst.Name, x.inst.Names["deDE"]), Inst: x.inst.Map}
	}
	return x.place
}

func (d *DB) questReqs(c *Char, steps []QStep) []Req {
	var out []Req
	top := 0
	for _, s := range steps {
		if s.S != "done" && s.Min > top {
			top = s.Min
		}
		if s.S == "done" {
			continue
		}
		x := d.de.Questx[strconv.Itoa(s.ID)]
		if g := guide().Quests[strconv.Itoa(s.ID)]; g != nil && len(x.Rep) == 0 {
			x.Rep = g.Rep // to hand it in
		}
		if len(x.Sk) == 2 {
			out = append(out, d.skillReq(c, x.Sk[0], x.Sk[1]))
		}
		if len(x.Rep) == 2 {
			st := 1
			for i := 1; i <= 8; i++ {
				if x.Rep[1] >= standingFloor[i] {
					st = i
				}
			}
			out = append(out, d.repReq(c, x.Rep[0], st))
		}
	}
	if top > 1 {
		out = append([]Req{levelReq(c, top, "quest")}, out...)
	}
	return out
}

func levelReq(c *Char, n int, note string) Req {
	r := Req{K: "level", N: n, S: "unknown", Note: note}
	if c != nil && c.Level > 0 {
		r.H, r.S = c.Level, "miss"
		if c.Level >= n {
			r.S = "ok"
		}
	}
	return r
}

func (d *DB) profName(id int) *Name {
	for _, p := range d.p.Professions {
		if p.ID == id {
			n := nm(p.Name, p.Names["deDE"])
			return &n
		}
	}
	extra := map[int]Name{356: {"Fishing", "Angeln"}, 186: {"Mining", "Bergbau"}, 182: {"Herbalism", "Kräuterkunde"}, 393: {"Skinning", "Kürschnerei"}}
	if n, ok := extra[id]; ok {
		return &n
	}
	n := nm("Skill "+strconv.Itoa(id), "")
	return &n
}

func (d *DB) skillReq(c *Char, prof, n int) Req {
	r := Req{K: "skill", N: n, ID: prof, Name: d.profName(prof), S: "unknown"}
	if c != nil && c.Level > 0 {
		r.H, r.S = c.Skills[prof], "miss"
		if r.H >= n && r.H > 0 {
			r.S = "ok"
		}
	}
	return r
}

func (d *DB) repReq(c *Char, fid, st int) Req {
	n := nm("Faction "+strconv.Itoa(fid), "")
	if f := d.factions[fid]; f != nil {
		n = nm(f.Name, f.Names["deDE"])
	}
	if st < 1 || st > 8 {
		st = 4
	}
	r := Req{K: "rep", N: st, ID: fid, Name: &n, S: "unknown", Mask: standingFloor[st]}
	if c != nil {
		if v, ok := c.Rep[fid]; ok {
			r.H, r.S = v, "miss"
			if v >= standingFloor[st] {
				r.S = "ok"
			}
		}
	}
	if r.S != "ok" {
		for _, q := range d.repq[fid] {
			fq := d.q.Quests[strconv.Itoa(q[0])]
			if fq == nil || len(r.RepQ) >= 6 || d.questOK(c, fq) != "" || c != nil && c.Done[q[0]] && !fq.Repeatable {
				continue
			}
			x := RepQ{ID: q[0], Name: d.questName(q[0]), Amount: q[1], Min: fq.Min}
			if s := d.refs(fq.Starts); len(s) > 0 {
				x.Place = s[0].Place
			}
			r.RepQ = append(r.RepQ, x)
		}
	}
	return r
}

// access: keys and entry quests. Checked by hand in December 2026.
func (d *DB) access(c *Char, x drop) []Req {
	if x.inst == nil {
		return nil
	}
	key := func(item int, each bool, qa, qh int, note string, from ...int) Req {
		n := d.itemName(item)
		r := Req{K: "key", ID: item, Name: &n, S: "group", Note: note}
		if each {
			r.S = "miss"
		}
		if c == nil {
			if each {
				r.S = "unknown"
			}
		} else if c.Count[item] > 0 {
			r.S = "ok"
			return r
		}
		q := qa
		if c != nil && c.Side == 2 {
			q = qh
		}
		if q != 0 {
			r.Quest = d.chain(c, q)
		}
		for _, f := range from {
			nn, p, _ := d.thing(f < 0, int(math.Abs(float64(f))))
			r.From = append(r.From, Brief{Name: nn, Place: p, Kind: "npc"})
		}
		if len(from) == 0 && q == 0 {
			r.From = d.briefs(item, 1)
		}
		return r
	}
	switch x.inst.Name {
	case "Onyxia's Lair":
		return []Req{key(16309, true, 6502, 6602, "each")}
	case "Upper Blackrock Spire":
		return []Req{key(12344, false, 4743, 4743, "ubrs")}
	case "Scarlet Monastery - Armory", "Scarlet Monastery - Cathedral":
		return []Req{key(7146, false, 0, 0, "rogue")}
	case "Scholomance":
		return []Req{key(13704, false, 5505, 5511, "rogue")}
	case "Dire Maul (West)", "Dire Maul (North)":
		return []Req{key(18249, false, 0, 0, "rogue", 14354)}
	case "City of Dalaran":
		qa := 92458
		if c != nil && c.Side == 2 {
			qa = 96984
		}
		n := nm("Dalaran Sewer Key", "Schlüssel zur Kanalisation von Dalaran")
		r := Req{K: "key", Name: &n, S: "group", Note: "dalaran", Quest: d.chain(c, qa)}
		if c != nil && c.Log[qa] {
			r.S = "ok"
		}
		return []Req{r}
	case "The Barrow Deeps":
		if x.boss >= 5 {
			r := key(277136, false, 97252, 97252, "brooch")
			return []Req{r}
		}
	}
	return nil
}

func lookOf(npc int) int { return guide().Look[strconv.Itoa(npc)] }

func (d *DB) dungeonOf(in *fInst, boss int) *Dungeon {
	if in == nil {
		return nil
	}
	x := &Dungeon{Map: in.Map, Name: nm(in.Name, in.Names["deDE"]), Min: in.Min, Max: in.Max, Raid: in.Kind == "raid", Size: in.Sizes}
	x.Inst = in.Name
	if g := guide().Inst[in.Name]; g != nil {
		x.Art = g.Load != 0
		if z := d.areaName(g.Zone); z.En != "" {
			x.Zone = &z
		}
	}
	if boss >= 0 {
		b := in.Bosses[boss]
		x.Boss = &DBoss{boss, nm(b.Name, b.Names["deDE"]), b.Kind, b.look(), b.Encounter}
	}
	if boss >= 0 && x.Raid && in.Bosses[boss].Kind == "boss" { // only raids are listed in the order they are fought
		for i, b := range in.Bosses {
			if b.Kind == "boss" {
				x.Of++
				if i <= boss {
					x.Pos++
				}
			}
		}
	}
	return x
}

func (d *DB) ways(c *Char, item int, bind int, depth int) []Way {
	var out []Way
	seenLive := false
	for _, x := range d.drops[item] {
		if x.conf == "seen" || x.conf == "listed" && x.inst != nil {
			seenLive = true
		}
	}
	// quests
	for _, id := range d.rewards[item] {
		w := Way{T: "quest", ID: id, Name: d.questName(id), Choice: d.choice[[2]int{item, id}], T05: d.t05quest[id], Reqs: []Req{}}
		q := d.q.Quests[strconv.Itoa(id)]
		if q == nil {
			g := d.g.Quests[strconv.Itoa(id)]
			if g == nil {
				continue
			}
			if c != nil && (g.F == "A" && c.Side == 2 || g.F == "H" && c.Side == 1) {
				w.Block = "faction"
			}
			if c != nil && g.Cl != 0 && c.Class > 0 && g.Cl&(1<<(c.Class-1)) == 0 {
				w.Block = "class"
			}
			if g.Rl > 1 {
				w.Reqs = append(w.Reqs, levelReq(c, g.Rl, "quest"))
			}
			s := QStep{ID: id, Name: w.Name, Level: g.L, Min: g.Rl, S: "unknown"}
			if c != nil && c.HasQuests {
				s.S = "open"
				if c.Done[id] {
					s.S = "done"
				}
			}
			if len(g.S) == 2 {
				s.Start = d.refs([]string{str(g.S[0]) + strconv.Itoa(anyInt(g.S[1]))})
			}
			w.Quests = []QStep{s}
		} else {
			w.Block = d.questOK(c, q)
			w.Quests = d.chain(c, id)
			w.Reqs = append(w.Reqs, d.questReqs(c, w.Quests)...)
			w.Kind = q.Kind
			if len(q.Instances) > 0 {
				for _, in := range d.l.Instances {
					if in.Map == q.Instances[0] {
						w.Dungeon = d.dungeonOf(in, -1)
						break
					}
				}
			}
			if c != nil && c.Done[id] && !q.Repeatable {
				w.Block = "questdone"
			}
		}
		if n := d.gone[id]; n != nil && w.Block == "" {
			w.Block, w.Closed = "closed", n
		}
		if n := len(w.Quests); n > 0 && len(w.Quests[n-1].Start) > 0 {
			w.Place = w.Quests[n-1].Start[0].Place
		}
		out = append(out, w)
	}
	// vendors
	for _, v := range d.vendors[item] {
		w := Way{T: "vendor", ID: v.npc, Price: v.price, Reals: v.reals, Look: lookOf(v.npc), Reqs: []Req{}}
		if w.Price == 0 && v.reals == 0 {
			w.Price = d.de.Prices[strconv.Itoa(item)]
		}
		if v.npc != 0 {
			n, p, g := d.thing(false, v.npc)
			w.Name, w.Place = n, p
			if g != nil && c != nil && (g.F == "A" && c.Side == 2 || g.F == "H" && c.Side == 1) {
				w.Block = "faction"
			}
		}
		if v.faction != 0 {
			r := d.repReq(c, v.faction, v.standing)
			if v.npc == 0 {
				w.Name = *r.Name
			}
			w.Reqs = append(w.Reqs, r)
			if f := d.factions[v.faction]; f != nil && f.Side != 0 && c != nil && c.Side != 0 && f.Side != c.Side {
				w.Block = "faction"
			}
		}
		if d.noSeller(v) && w.Block == "" {
			w.Block, w.Closed = "closed", &Name{}
		}
		if p := d.l.Pvp[strconv.Itoa(item)]; p != nil {
			if p.Rank > 0 {
				w.Reqs = append(w.Reqs, Req{K: "pvp", N: p.Rank, S: "unknown"})
			}
			if c != nil && p.Side != 0 && c.Side != 0 && p.Side != c.Side {
				w.Block = "faction"
			}
		}
		if w.Price == 0 {
			if r := d.g.Ritems[strconv.Itoa(item)]; r != nil {
				w.Price = r.Vp
			}
		}
		out = append(out, w)
	}
	// crafting
	for _, sp := range d.crafted[item] {
		r := d.recipes[sp]
		w := Way{T: "craft", ID: sp, Name: r.name, Prof: d.profName(r.prof), Reqs: []Req{}, Learned: "unknown"}
		sk := d.skillReq(c, r.prof, max(1, r.skill))
		can := sk.H > 0
		if c != nil {
			if c.Recipes[sp] {
				w.Learned = "yes"
			} else if c.Scanned[r.prof] || c.Level > 0 && !can {
				w.Learned = "no"
			}
		}
		if c != nil && !can && bind != 1 {
			w.Order = true // anybody can craft it and hand it over
		} else {
			w.Reqs = append(w.Reqs, sk)
		}
		for _, m := range r.mats {
			if len(m) == 2 {
				w.Mats = append(w.Mats, d.mat(c, m[0], m[1]))
			}
		}
		if w.Learned != "yes" {
			if r.auto {
				w.Kind = "auto"
			} else if r.trained {
				w.Kind = "trainer"
				for _, t := range r.trainers {
					n, p, g := d.thing(false, t)
					if g != nil && c != nil && (g.F == "A" && c.Side == 2 || g.F == "H" && c.Side == 1) || len(w.Train) >= 3 || p == nil {
						continue
					}
					w.Train = append(w.Train, Brief{Name: n, Place: p, Kind: "npc"})
				}
			}
			if depth == 0 && !r.auto {
				for _, ri := range r.recipeItems {
					p := Pattern{ID: ri, Name: d.itemName(ri), Have: c != nil && c.Count[ri] > 0, Ways: d.ways(c, ri, 0, depth+1)}
					if len(p.Ways) > 5 {
						p.Ways = p.Ways[:5]
					}
					w.Pats = append(w.Pats, p)
				}
				if len(w.Pats) > 0 && w.Kind == "" {
					w.Kind = "pattern"
				}
			}
		}
		if !w.Order && w.Learned != "yes" && w.Kind != "auto" {
			q := Req{K: "recipe", S: "miss", ID: sp}
			if w.Learned == "unknown" {
				q.S = "unknown"
			}
			for _, p := range w.Pats {
				if p.Have {
					q.S, q.Note = "ok", "learnit"
				}
			}
			w.Reqs = append(w.Reqs, q)
		} else if w.Learned == "yes" {
			w.Reqs = append(w.Reqs, Req{K: "recipe", S: "ok", ID: sp})
		}
		if n := d.craftGone[sp]; n != nil && w.Learned != "yes" {
			w.Block, w.Closed = "closed", n
		}
		out = append(out, w)
	}
	// drops
	for _, x := range d.drops[item] {
		d.missingDrop(x)
		w := Way{T: "drop", ID: x.id, Name: x.name, Kind: x.kind, Chance: x.chance, Seen: x.seen, Conf: x.conf, Lo: x.lo, Hi: x.hi,
			Rank: x.rank, Place: d.dropPlace(x), Dungeon: d.dungeonOf(x.inst, x.boss), Reqs: []Req{}, Closed: x.closed}
		if x.kind == "npc" {
			w.Look = lookOf(x.id)
		}
		if w.Look == 0 && w.Dungeon != nil && w.Dungeon.Boss != nil {
			w.Look = w.Dungeon.Boss.Look
		}
		if x.kind == "npc" && x.bkind == "rare" {
			w.Rank = 4
		}
		if x.closed != nil {
			w.Block = "closed"
		}
		if x.inst != nil {
			if x.inst.Min > 1 {
				r := levelReq(c, x.inst.Min, "dungeon")
				if x.inst.Kind == "raid" {
					r.Note = "raid"
				} else if r.S == "miss" {
					r.S = "note"
				}
				w.Reqs = append(w.Reqs, r)
			}
			w.Reqs = append(w.Reqs, d.access(c, x)...)
		}
		if x.conf == "classic" && seenLive && x.inst != nil {
			w.Kind = "old" // Forever's own loot list for this place does not have it
		}
		out = append(out, w)
	}
	if p := d.l.Pvp[strconv.Itoa(item)]; p != nil {
		w := pvpWay(p.Rank)
		if c != nil && p.Side != 0 && c.Side != 0 && p.Side != c.Side {
			w.Block = "faction"
		}
		out = append(out, w)
	} else if g := d.g.Items[strconv.Itoa(item)]; g != nil {
		for _, s := range g.Src {
			if s.T == "pvp" {
				out = append(out, pvpWay(s.Rk))
			}
		}
	}
	k := strconv.Itoa(item)
	if depth == 0 && bind != 1 && bind != 4 && slices.ContainsFunc(out, func(w Way) bool { return w.Block != "closed" }) && (d.g.Items[k] != nil || d.g.Ritems[k] != nil || d.g.Materials[k] != nil) {
		w := Way{T: "trade", Reqs: []Req{}}
		if bind != 2 {
			w.Kind = "maybe" // the data does not say whether it can be traded
		}
		out = append(out, w)
	}
	for i := range out {
		out[i].rate(c)
		if seenLive && out[i].T == "drop" && out[i].Conf == "classic" && out[i].Kind != "old" {
			out[i].score += 40
		}
	}
	// what the character's own profession makes comes before buying it: that way the page shows what is still missing
	for i := range out {
		if w := &out[i]; w.T == "craft" && c != nil && !w.Order && w.Block == "" {
			for j := range out {
				if out[j].T == "trade" {
					out[j].score = math.Max(out[j].score, w.score+1)
				}
			}
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].score < out[b].score })
	return out
}

func (d *DB) mat(c *Char, id, need int) Mat {
	m := Mat{ID: id, Name: d.itemName(id), Need: need}
	if c != nil {
		m.Have = c.Count[id]
	}
	if g := d.g.Materials[strconv.Itoa(id)]; g != nil {
		m.Vendor = g.Vp
	}
	if m.Vendor == 0 {
		m.Zones = d.farmZones(c, id)
		if s := d.crafted[id]; len(s) > 0 {
			m.Craft = d.profName(d.recipes[s[0]].prof)
		} else if len(m.Zones) > 0 {
		} else if b := d.briefs(id, 1); len(b) > 0 {
			m.From = &b[0]
		}
	}
	return m
}

// rate orders the ways: what works now first, then by effort. The numbers are a rule of thumb.
func (w *Way) rate(c *Char) {
	s := map[string]float64{"vendor": 2, "quest": 6, "craft": 9, "drop": 10, "pvp": 80, "trade": 38}[w.T]
	for _, r := range w.Reqs {
		if c != nil && r.S == "unknown" {
			w.Open++
			if r.K == "rep" {
				s += 10
			}
		}
		if r.S != "miss" {
			continue
		}
		w.Missing++
		switch r.K {
		case "level":
			s += 8 + float64(r.N-r.H)/2
		case "rep":
			s += 10 + math.Min(50, float64(r.Mask-r.H)/700)
		case "skill":
			s += 15 + float64(r.N-r.H)/10
			if r.H == 0 {
				s += 60
			}
		case "recipe":
			s += 8
			if len(w.Pats) > 0 && len(w.Pats[0].Ways) > 0 {
				s += math.Min(20, w.Pats[0].Ways[0].score/2)
			}
		case "key":
			s += 30
		}
	}
	if c != nil {
		for _, m := range w.Mats {
			if m.Have < m.Need {
				w.Missing++
				break
			}
		}
	}
	for _, q := range w.Quests {
		if q.S == "open" || q.S == "unknown" {
			s += 1.5
			if q.Kind == "dungeon" || q.Kind == "raid" {
				s += 4
			}
		}
	}
	if w.Reals > 0 {
		s += 10
	} else if w.T == "vendor" && w.Price == 0 { // he wants something the data does not name
		s += 20
		if c != nil {
			w.Open++
		}
	}
	if w.Order {
		s += 12
	}
	if w.Kind == "world" {
		s += 60
	}
	if w.Kind == "trash" {
		s += 10
	}
	if w.Kind == "old" {
		s += 45
	}
	if w.Conf == "classic" {
		s += 4
	}
	if w.T == "drop" && w.Kind != "world" {
		if w.Chance > 0 {
			s += math.Min(45, 100/w.Chance)
		} else {
			s += 12
		}
	}
	if w.Dungeon != nil && w.Dungeon.Raid {
		s += 14
		if w.T == "drop" && w.Dungeon.Boss == nil && w.Chance == 0 { // any creature on the way to the bosses: buying it is easier
			s += 10
		}
	}
	if w.Block != "" {
		s += 1000
	}
	w.score = s
}

func (d *DB) view(c *Char, id int) *ItemView {
	g := d.g.Items[strconv.Itoa(id)]
	v := &ItemView{ID: id, Name: d.itemName(id), Reqs: []Req{}}
	if g != nil {
		v.Q, v.IL, v.RL, v.Slot, v.Class, v.Sub, v.Bind = g.Q, g.IL, g.RL, g.S, g.C, g.K, g.B
		v.Armor, v.Dmg, v.Stats, v.Fx, v.Est = g.Ar, g.D, g.St, g.Fx, g.E == 1
		if s := d.g.Sets[strconv.Itoa(g.Set)]; s != nil {
			n := nm(s.N, s.De)
			v.Set = &n
		}
		if g.RL > 1 {
			v.Reqs = append(v.Reqs, levelReq(c, g.RL, "wear"))
		}
		if g.Cl > 0 {
			r := Req{K: "class", Mask: g.Cl, S: "unknown"}
			if c != nil && c.Class > 0 {
				r.S = "miss"
				if g.Cl&(1<<(c.Class-1)) != 0 {
					r.S = "ok"
				}
			}
			v.Reqs = append(v.Reqs, r)
		}
	} else {
		v.Q = 1
		if r := d.g.Ritems[strconv.Itoa(id)]; r != nil {
			v.Q = r.Q
		} else {
			for _, m := range []map[string]*fThing{d.q.Items, d.l.Items, d.p.Items, d.f.Items} {
				if t := m[strconv.Itoa(id)]; t != nil {
					v.Q = t.Quality
					break
				}
			}
		}
	}
	v.Ways = d.ways(c, id, v.Bind, 0)
	if len(v.Ways) > 14 {
		v.Ways = v.Ways[:14]
	}
	if v.Ways == nil {
		v.Ways = []Way{}
	}
	maps := map[int]bool{}
	for _, w := range v.Ways {
		if w.Block == "" && w.Dungeon != nil && !maps[w.Dungeon.Map] {
			maps[w.Dungeon.Map] = true
			v.MapHints = append(v.MapHints, w.Dungeon.Map)
		}
	}
	if c != nil {
		v.Owned = c.Count[id]
		if e, on := c.List[id]; on {
			v.onList(e)
		}
	}
	if g == nil {
		k := strconv.Itoa(id)
		if m := d.g.Materials[k]; m != nil {
			v.Mat, v.Kind, v.Vendor = true, "mat", m.Vp
			if m.Q > 0 {
				v.Q = m.Q
			}
			v.Zones = d.farmZones(c, id)
			if len(v.Zones) == 0 && len(d.crafted[id]) == 0 {
				v.How = d.how(id)
			}
		} else if d.g.Ritems[k] != nil {
			v.Kind = "recipe"
		} else if d.q.Items[k] != nil {
			v.Kind = "quest"
		}
	}
	switch {
	case v.Owned >= max(1, v.Need), v.Got > 0:
		v.State = "owned"
	case len(v.Ways) == 0 && (v.Vendor > 0 || len(v.Zones) > 0): // materials with a zone or a vendor, but no single source
		v.State = "ready"
	case len(v.Ways) == 0 && v.How != "":
		v.State = "unsure"
	case len(v.Ways) == 0:
		v.State = "unknown"
	case v.Ways[0].Block == "closed":
		v.State = "closed"
	case v.Ways[0].Block != "":
		v.State = "blocked"
	case v.Ways[0].Missing > 0 || c != nil && hasMiss(v.Reqs):
		v.State = "missing"
	case v.Ways[0].Open > 0:
		v.State = "unsure"
	default:
		v.State = "ready"
	}
	return v
}

// how: enchanting materials, fish and leather say what they are by their picture or name. The data has no places for these.
func (d *DB) how(id int) string {
	m := d.g.Materials[strconv.Itoa(id)]
	ic := d.de.Icons[strconv.Itoa(m.Ic)]
	switch {
	case strings.HasPrefix(ic, "inv_enchant_"):
		return "enchant"
	case strings.HasPrefix(m.N, "Raw ") || strings.HasPrefix(m.N, "Large Raw ") || strings.HasPrefix(ic, "inv_misc_fish_"):
		return "fish"
	case strings.HasSuffix(m.N, "Leather") || strings.HasSuffix(m.N, "Hide") || strings.HasSuffix(m.N, "scale") || strings.HasSuffix(m.N, "Scale") || m.N == "Scale of Onyxia":
		return "skin"
	}
	return ""
}

func (v *ItemView) onList(e Entry) {
	v.Got = e.G
	v.OnList, v.Added, v.List, v.Need = true, e.T, e.L, e.N
}

func hasMiss(l []Req) bool {
	for _, r := range l {
		if r.S == "miss" {
			return true
		}
	}
	return false
}
