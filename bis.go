package main

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// The lists of three independent sources, for the time before raids and with raids.
var bisSources = [2][3]string{{"wowhead_pre", "wowtbc", "wowsims_pre"}, {"wowhead", "wowtbc_t1", "wowsims"}}
var classKey = map[int]string{1: "WARRIOR", 2: "PALADIN", 3: "HUNTER", 4: "ROGUE", 5: "PRIEST", 7: "SHAMAN", 8: "MAGE", 9: "WARLOCK", 11: "DRUID"}
var bisSlots = []struct {
	key string
	n   int
}{{"head", 1}, {"neck", 1}, {"shoulder", 1}, {"back", 1}, {"chest", 1}, {"wrist", 1}, {"hands", 1}, {"waist", 1}, {"legs", 1}, {"feet", 1}, {"finger", 2}, {"trinket", 2}, {"weapon", 1}, {"offhand", 1}, {"ranged", 1}}

type BisItem struct {
	LootItem
	Best  int    `json:"best"`  // sources that name it as their pick
	Named int    `json:"named"` // sources that list it at all
	Srcs  []int  `json:"srcs"`  // for each source: 2 pick, 1 listed, 0 not
	Way   *Way   `json:"way,omitempty"`
	State string `json:"state"`
	Pick  bool   `json:"pick"`
}
type BisSlot struct {
	Slot  string    `json:"slot"`
	N     int       `json:"n"`
	Items []BisItem `json:"items"`
}

func (d *DB) bis(c *Char, r *Rater, class int, build string, phase int) (out []BisSlot, sources int) {
	has := [3]bool{}
	lists := [3]map[string][]int{}
	for i, s := range bisSources[phase] {
		lists[i] = d.de.Bis[s][classKey[class]][build]
		if has[i] = len(lists[i]) > 0; has[i] {
			sources++
		}
	}
	for _, sl := range bisSlots {
		m := map[int]*BisItem{}
		pos := map[int]float64{}
		for i, l := range lists {
			for n, id := range l[sl.key] {
				best := id < 0
				if best {
					id = -id
				}
				if t := d.twin[id]; t != 0 {
					id = t
				}
				if d.g.Items[strconv.Itoa(id)] == nil {
					continue
				}
				x := m[id]
				if x == nil {
					x = &BisItem{Srcs: make([]int, 3)}
					m[id] = x
				}
				if x.Srcs[i] != 0 {
					continue
				}
				x.Named++
				x.Srcs[i] = 1
				if best {
					x.Best++
					x.Srcs[i] = 2
				}
				pos[id] += 1 / float64(n+1)
			}
		}
		ids := sortedKeys(m)
		side := func(id int) bool { // the other faction's version of an item is no help
			if c == nil {
				return true
			}
			g := d.g.Items[strconv.Itoa(id)]
			return g.Ra == 0 || c.Race == 0 || c.Race > 31 || g.Ra&(1<<(c.Race-1)) != 0
		}
		sort.SliceStable(ids, func(a, b int) bool {
			x, y := m[ids[a]], m[ids[b]]
			if s, t := side(ids[a]), side(ids[b]); s != t {
				return s
			}
			if x.Best != y.Best {
				return x.Best > y.Best
			}
			if x.Named != y.Named {
				return x.Named > y.Named
			}
			return pos[ids[a]] > pos[ids[b]]
		})
		s := BisSlot{Slot: sl.key, N: sl.n, Items: []BisItem{}}
		for _, id := range ids {
			if len(s.Items) >= sl.n+4 {
				break
			}
			x := m[id]
			v := d.view(c, id)
			li, _ := d.lootItem(r, c, id, 0)
			x.LootItem, x.State = li, v.State
			x.Goal = v.OnList
			if len(v.Ways) > 0 {
				w := v.Ways[0]
				w.Quests, w.Mats, w.Pats, w.Reqs, w.Train = nil, nil, nil, nil, nil
				x.Way = &w
				if w.Block != "" && w.Block != "questdone" && v.Owned == 0 {
					x.State = "blocked"
				}
			}
			s.Items = append(s.Items, *x)
		}
		n := 0
		for i := range s.Items {
			if n < sl.n && s.Items[i].State != "blocked" && s.Items[i].State != "closed" {
				s.Items[i].Pick = true
				n++
			}
		}
		// picks first, so that a row starts with what to go for
		sort.SliceStable(s.Items, func(a, b int) bool { return s.Items[a].Pick && !s.Items[b].Pick })
		if len(s.Items) > 0 {
			out = append(out, s)
		}
	}
	return
}

// ---------------------------------------------------------------- quick upgrades
type QuickItem struct {
	LootItem
	T       string  `json:"t"` // quest vendor craft
	Name2   Name    `json:"src"`
	Place   *Place  `json:"place,omitempty"`
	Dungeon *Name   `json:"dungeon,omitempty"`
	Left    int     `json:"left"` // quests to go, including the last
	Price   int     `json:"price,omitempty"`
	Lack    int     `json:"lack"` // materials that are missing
	Effort  float64 `json:"effort"`
	Log     bool    `json:"log,omitempty"`
	Quest   int     `json:"quest,omitempty"`
	Step    int     `json:"step,omitempty"` // the quest to do next
	Look    int     `json:"look,omitempty"`
}

// quick lists what is better than anything owned and can be had soon without the auction house:
// quests with at most three open quests before them, vendors whose price and reputation fit, own recipes.
func (d *DB) quick(c *Char, r *Rater) []QuickItem {
	out := []QuickItem{}
	if c == nil || r == nil {
		return out
	}
	for _, e := range d.search {
		id := e.id
		if len(d.rewards[id]) == 0 && len(d.vendors[id]) == 0 && len(d.crafted[id]) == 0 {
			continue
		}
		li, ok := d.lootItem(r, c, id, 0)
		if !ok || li.Gain == nil || li.Gain.Beaten != 0 {
			continue
		}
		var best *QuickItem
		put := func(q QuickItem) {
			q.LootItem = li
			if best == nil || q.Effort < best.Effort {
				best = &q
			}
		}
		if c.HasQuests {
			for _, qid := range d.rewards[id] {
				q := d.q.Quests[strconv.Itoa(qid)]
				if q == nil || d.questOK(c, q) != "" || c.Done[qid] && !q.Repeatable || q.Kind == "raid" || d.t05quest[qid] || len(q.Starts) == 0 {
					continue
				}
				x := QuickItem{T: "quest", Name2: d.questName(qid), Quest: qid, Step: qid}
				bad := false
				steps := d.chain(c, qid)
				for _, s := range steps {
					if s.S == "done" {
						continue
					}
					x.Left++
					x.Effort += 1.5
					if s.S == "log" {
						x.Effort -= 0.7
					}
					if s.Kind == "dungeon" {
						x.Effort += 3
					} else if s.Kind != "" {
						x.Effort += 1.5
					}
					bad = bad || s.Min > c.Level || s.Kind == "raid"
				}
				if g := guide().Quests[strconv.Itoa(qid)]; g != nil && len(q.Objectives) == 0 { // badges and the like to collect
					for _, o := range g.Ob {
						if len(o) == 3 && str(o[0]) == "item" && c.Count[anyInt(o[1])] < anyInt(o[2]) {
							x.Effort += min(4, 1+.1*float64(anyInt(o[2])))
						}
					}
				}
				for _, rq := range d.questReqs(c, steps) {
					bad = bad || rq.S == "miss" || rq.S == "unknown"
				}
				if bad || x.Left > 4 {
					continue
				}
				x.Log = c.Log[qid]
				for _, s := range steps {
					if s.S != "done" && len(s.Start) > 0 {
						x.Place, x.Step, x.Look = s.Start[0].Place, s.ID, s.Start[0].Look
						break
					}
				}
				if len(q.Instances) > 0 {
					x.Dungeon = d.instName(q.Instances[0])
				}
				put(x)
			}
		}
		pvp := d.l.Pvp[strconv.Itoa(id)] != nil
		for _, s := range d.g.Items[strconv.Itoa(id)].Src {
			pvp = pvp || s.T == "pvp"
		}
		for _, v := range d.vendors[id] {
			price := v.price
			if price == 0 {
				price = d.de.Prices[strconv.Itoa(id)]
			}
			if pvp || v.npc == 0 || price == 0 || price > c.Money {
				continue
			}
			n, p, g := d.thing(false, v.npc)
			if g != nil && (g.F == "A" && c.Side == 2 || g.F == "H" && c.Side == 1) || p == nil {
				continue
			}
			if v.faction != 0 && d.repReq(c, v.faction, v.standing).S != "ok" {
				continue
			}
			put(QuickItem{T: "vendor", Name2: n, Place: p, Price: price, Effort: 1, Look: lookOf(v.npc)})
		}
		for _, sp := range d.crafted[id] {
			rc := d.recipes[sp]
			if !c.Recipes[sp] || c.Skills[rc.prof] < rc.skill {
				continue
			}
			x := QuickItem{T: "craft", Name2: *d.profName(rc.prof), Effort: 1}
			for _, m := range rc.mats {
				if len(m) == 2 && c.Count[m[0]] < m[1] {
					x.Lack++
				}
			}
			x.Effort += math.Min(6, 1.2*float64(x.Lack))
			put(x)
		}
		if best != nil {
			best.Effort = math.Round(best.Effort*10) / 10
			out = append(out, *best)
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].Effort != out[b].Effort {
			return out[a].Effort < out[b].Effort
		}
		return out[a].Gain.V > out[b].Gain.V
	})
	return out
}

// lowArmor: the class could wear something heavier in this slot.
func (cl *gClass) lowArmor(g *gItem, level int) bool {
	if g.C != 4 || g.K < 1 || g.K > 4 || g.S == 16 {
		return false
	}
	for k := g.K + 1; k <= 4; k++ {
		if l, ok := cl.Armor[strconv.Itoa(k)]; ok && l <= level {
			return true
		}
	}
	return false
}

func validBuild(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
