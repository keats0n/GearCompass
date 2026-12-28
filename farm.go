package main

import (
	"math"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Where materials and recipes come from: creatures, veins, herbs and vendors with their places.
// Drop rates: forever-db. Places: Questie. Built by tools/prep.py.
type farmItem struct {
	N, De string
	Q, Ic int
	D     [][2]int // creature, chance in hundredths of a percent; 0 if nobody has counted
	S     [][2]int // the same for skinning
	O     [][2]int // vein, herb, chest, school of fish
	V     []int    // vendors
}
type farmNpc struct {
	N, De  string
	T, Td  string // what stands below the name
	Lo, Hi int
	R      int              // rank
	F      string           // sides it is friendly to
	S      map[string][]int // zone -> number of places, then x, y in tenths of a percent
	I      int              // instance map, if it stands inside one
}
type farmFile struct {
	Items   map[string]*farmItem
	Npcs    map[string]*farmNpc
	Objects map[string]*farmNpc
	Zones   map[string]struct {
		N, De string
		M     int
	}
	Icons map[string]string
}

type Spot struct {
	ID     int     `json:"id"`
	Name   Name    `json:"name"`
	Kind   string  `json:"kind"` // mob, skin, node, vendor
	Lo     int     `json:"lo,omitempty"`
	Hi     int     `json:"hi,omitempty"`
	Rank   int     `json:"rank,omitempty"`
	Chance float64 `json:"chance,omitempty"`
	N      int     `json:"n,omitempty"`
	Pts    []int   `json:"pts,omitempty"`
	Price  int     `json:"price,omitempty"`
	score  float64
}
type FarmZone struct {
	Area  int    `json:"area"`
	Name  Name   `json:"name"`
	Spots []Spot `json:"spots"`
	score float64
}
type FarmInst struct {
	Name  Name   `json:"name"`
	Map   int    `json:"map"`
	Spots []Spot `json:"spots"`
}
type Farm struct {
	Zones   []FarmZone `json:"zones"`
	Inst    []FarmInst `json:"inst"`
	Vendors int        `json:"vendors,omitempty"` // so many that they are not worth a map
}

// parts of a zone that the game draws on the zone's own map
var zoneParts = map[string]bool{"9": true, "132": true, "133": true, "154": true, "188": true, "19": true, "220": true, "363": true, "978": true, "1116": true, "1517": true, "1717": true, "1769": true}

// joinZones: which zone a map of the game shows.
func (d *DB) joinZones() {
	d.areas, d.zoneName = map[int]int{}, map[int]Name{}
	for k, z := range d.g.Zones {
		if z.De == "Sturmwind" {
			z.De = "Stormwind" // as the game says
		}
		if z.M != 0 {
			d.zoneName[atoi(k)] = nm(z.N, z.De)
			if !zoneParts[k] {
				d.areas[z.M] = atoi(k)
			}
		}
	}
	for k, z := range d.farm.Zones {
		d.zoneName[atoi(k)] = nm(z.N, z.De)
		d.areas[z.M] = atoi(k)
	}
}

// joinFarm makes the trade goods known everywhere and fills gaps of the other sources.
func (d *DB) joinFarm() {
	if d.g.Materials == nil {
		d.g.Materials = map[string]*gMat{}
	}
	if d.de.Icons == nil {
		d.de.Icons = map[string]string{}
	}
	for k, n := range d.farm.Icons {
		if d.de.Icons[k] == "" {
			d.de.Icons[k] = n
		}
	}
	for k, f := range d.farm.Items {
		id := atoi(k)
		if f.N != "" && d.g.Items[k] == nil && d.g.Ritems[k] == nil && d.g.Materials[k] == nil {
			d.g.Materials[k] = &gMat{N: f.N, De: f.De, Q: f.Q, Ic: f.Ic}
		}
		if len(d.drops[id]) == 0 {
			for i, x := range f.D {
				if i == 8 {
					break
				}
				d.drops[id] = append(d.drops[id], d.dropBy(false, x[0], float64(x[1])/100, "listed"))
			}
		}
		if len(d.vendors[id]) == 0 && len(f.V) > 0 && len(f.V) <= 12 && d.g.Materials[k] == nil {
			for _, v := range f.V {
				d.vendors[id] = append(d.vendors[id], vendorRef{npc: v})
			}
		}
	}
}

func (d *DB) farmName(kind string, id int, n *farmNpc) Name {
	de := n.De
	if de == "" {
		if kind == "npc" {
			de = d.de.Npcs[strconv.Itoa(id)]
		} else {
			de = d.de.Objects[strconv.Itoa(id)]
		}
		if de == "" {
			d.missing(kind, id, n.N)
		}
	}
	return nm(n.N, de)
}

// farmOf lists the best zones for an item, each with its creatures and places.
func (d *DB) farmOf(c *Char, item int) *Farm {
	f := d.farm.Items[strconv.Itoa(item)]
	if f == nil {
		f = &farmItem{}
		for _, x := range d.drops[item] { // gear: the creatures that drop it out in the world
			if x.inst != nil || x.closed != nil || x.id == 0 {
				continue
			}
			p := [2]int{x.id, int(x.chance * 100)}
			if x.kind == "npc" {
				f.D = append(f.D, p)
			} else if x.kind == "obj" {
				f.O = append(f.O, p)
			}
		}
	}
	zones, inst := map[int]*FarmZone{}, map[int]*FarmInst{}
	add := func(kind, what string, id, rate int, n *farmNpc) {
		if n == nil {
			return
		}
		s := Spot{ID: id, Kind: kind, Lo: n.Lo, Hi: n.Hi, Rank: n.R, Chance: float64(rate) / 100}
		if len(n.S) == 0 {
			if n.I == 0 || !d.openInst(n.I) {
				return
			}
			if inst[n.I] == nil {
				if name := d.instName(n.I); name != nil {
					inst[n.I] = &FarmInst{Name: *name, Map: n.I}
				} else {
					return
				}
			}
			s.Name = d.farmName(what, id, n)
			inst[n.I].Spots = append(inst[n.I].Spots, s)
			return
		}
		s.Name = d.farmName(what, id, n)
		for k, p := range n.S {
			a := atoi(k)
			if zoneParts[k] {
				if z := d.g.Zones[k]; z != nil {
					a = d.areas[z.M]
				}
			}
			if a == 0 || len(p) < 3 {
				continue
			}
			z := zones[a]
			if z == nil {
				z = &FarmZone{Area: a, Name: d.zoneName[a]}
				zones[a] = z
			}
			x := s
			x.N, x.Pts = p[0], p[1:]
			w := math.Min(float64(rate), 5000) / 1e4
			if rate == 0 {
				w = .006
			}
			if n.R >= 1 && n.R <= 3 {
				w *= .25 // elites take a group or a lot of time
			}
			if c != nil && c.Level > 0 && n.Lo > c.Level+3 {
				w *= .1
			}
			x.score = w * float64(p[0])
			z.score += x.score
			z.Spots = append(z.Spots, x)
		}
	}
	for _, x := range f.D {
		add("mob", "npc", x[0], x[1], d.farm.Npcs[strconv.Itoa(x[0])])
	}
	for _, x := range f.S {
		add("skin", "npc", x[0], x[1], d.farm.Npcs[strconv.Itoa(x[0])])
	}
	for _, x := range f.O {
		add("node", "object", x[0], x[1], d.farm.Objects[strconv.Itoa(x[0])])
	}
	out := &Farm{Zones: []FarmZone{}, Inst: []FarmInst{}}
	var sell []int
	for _, v := range f.V {
		if n := d.farm.Npcs[strconv.Itoa(v)]; n != nil && (c == nil || c.Side == 0 || n.F == "" || strings.Contains(n.F, []string{"", "A", "H"}[c.Side])) {
			sell = append(sell, v)
		}
	}
	if len(sell) > 8 {
		out.Vendors = len(sell)
	} else {
		for _, v := range sell {
			price := 0
			if m := d.g.Materials[strconv.Itoa(item)]; m != nil {
				price = m.Vp
			}
			add("vendor", "npc", v, 0, d.farm.Npcs[strconv.Itoa(v)])
			for _, z := range zones {
				for i := range z.Spots {
					if s := &z.Spots[i]; s.Kind == "vendor" && s.ID == v && s.score > 0 {
						z.score += .5
						s.score, s.Price, s.Rank = 1e6, price, 0
					}
				}
			}
		}
	}
	for _, z := range zones {
		// the same vein can have several ids
		by := map[string]int{}
		var l []Spot
		sort.SliceStable(z.Spots, func(i, j int) bool { return z.Spots[i].score > z.Spots[j].score })
		for _, s := range z.Spots {
			k := s.Kind + s.Name.En
			if i, ok := by[k]; ok && s.Kind == "node" {
				l[i].N += s.N
				l[i].Pts = append(append([]int{}, l[i].Pts...), s.Pts...)
				continue
			}
			by[k] = len(l)
			l = append(l, s)
		}
		if len(l) > 8 {
			l = l[:8]
		}
		z.Spots = l
		out.Zones = append(out.Zones, *z)
	}
	sort.Slice(out.Zones, func(i, j int) bool {
		a, b := out.Zones[i], out.Zones[j]
		return a.score > b.score || a.score == b.score && a.Area < b.Area
	})
	for i := range out.Zones { // a zone that yields next to nothing is no tip
		if i == 6 || out.Zones[i].score < out.Zones[0].score*.02 {
			out.Zones = out.Zones[:i]
			break
		}
	}
	for _, i := range inst {
		sort.SliceStable(i.Spots, func(a, b int) bool { return i.Spots[a].Chance > i.Spots[b].Chance })
		if len(i.Spots) > 5 {
			i.Spots = i.Spots[:5]
		}
		out.Inst = append(out.Inst, *i)
	}
	sort.Slice(out.Inst, func(i, j int) bool {
		a, b := out.Inst[i], out.Inst[j]
		return len(a.Spots) > len(b.Spots) || len(a.Spots) == len(b.Spots) && a.Map < b.Map
	})
	if len(out.Inst) > 4 {
		out.Inst = out.Inst[:4]
	}
	if len(out.Zones)+len(out.Inst)+out.Vendors == 0 {
		return nil
	}
	return out
}

// farmZones names the best two zones, for lists of materials.
func (d *DB) farmZones(c *Char, item int) []Name {
	f := d.farmOf(c, item)
	if f == nil {
		return nil
	}
	var out []Name
	for i, z := range f.Zones {
		if i < 2 {
			out = append(out, z.Name)
		}
	}
	if len(out) == 0 {
		for i, z := range f.Inst {
			if i < 2 {
				out = append(out, z.Name)
			}
		}
	}
	return out
}

// Zone maps come from Wowhead like the icons, in German where there is one.
var mapBase = "https://wow.zamimg.com/images/wow/classicplus/maps/"

func (a *App) serveMap(w http.ResponseWriter, r *http.Request) {
	id := atoi(r.PathValue("id"))
	a.mu.Lock()
	_, ok := a.db.zoneName[id]
	a.mu.Unlock()
	if !ok || a.offline && !strings.HasPrefix(mapBase, "http://127.0.0.1") {
		http.NotFound(w, r)
		return
	}
	langs := []string{"enus"}
	if r.URL.RawQuery == "de" {
		langs = []string{"dede", "enus"}
	}
	for _, l := range langs {
		n := strconv.Itoa(id) + ".jpg"
		if b, err := cached(filepath.Join(a.dir, "maps", l, n), 1<<62, mapBase+l+"/original/"+n, 8<<20, isJPEG); err == nil {
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write(b)
			return
		}
	}
	http.NotFound(w, r)
}
