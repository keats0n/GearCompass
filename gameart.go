package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Maps, routes and rooms of the dungeons, and what the quests are about. Built by tools/guide.py from
// Forever Dungeon Routes (GPL-3.0-or-later, Checkov23), QuestieDB (GPL-3.0) and classic-db (GPL-3.0).
//
//go:embed data/guide.json.gz
var guideRaw []byte

type gFloor struct {
	ID    int         `json:"id"`
	N     string      `json:"n"`
	De    string      `json:"de"`
	World []float64   `json:"w"` // south, east, north, west of the picture in yards
	Tiles []int       `json:"t"` // the drawn map: 4 x 3 files
	Mini  [][]float64 `json:"m"` // the pictures of the minimap: file, place and size, texture corners, level
}
type gStop struct {
	Floor    int         `json:"f"`
	X        float64     `json:"x"`
	Y        float64     `json:"y"`
	Kind     string      `json:"k"`
	Enc      []int       `json:"e"`
	N        string      `json:"n"`
	De       string      `json:"de"`
	Note     string      `json:"t"`
	NoteDe   string      `json:"td"`
	Optional bool        `json:"optional"`
	was      *[3]float64 // where our map has it, if the player has found it elsewhere
}
type gPath struct {
	Floor int       `json:"f"`
	Kind  string    `json:"k"`
	Pts   []float64 `json:"p"`
}
type gRoom struct {
	N     string      `json:"n"`
	De    string      `json:"de"`
	Boxes [][]float64 `json:"b"` // floor, then four corners
}
type gInst struct {
	Load   int       `json:"load"`
	Zone   int       `json:"zone"`
	Floors []*gFloor `json:"floors"`
	Paths  []gPath   `json:"paths"`
	Stops  []gStop   `json:"stops"`
	Rooms  []gRoom   `json:"rooms"`
}
type gQuestInfo struct {
	En    string              `json:"en"`
	De    string              `json:"de"`
	Rep   []int               `json:"rep"`
	Ob    [][]any             `json:"ob"`
	Start []string            `json:"s"`
	End   []string            `json:"e"`
	From  map[string][]string `json:"from"`
	Give  int                 `json:"give"` // the item handed out at the start
	Need  []int               `json:"need"` // items that help on the way
	Ex    []int               `json:"ex"`   // quests it rules out
	Par   int                 `json:"par"`  // the quest it is a part of
	Grp   []int               `json:"grp"`  // quests that belong together
	Sk    []int               `json:"sk"`   // profession and skill
	Rmin  []int               `json:"rmin"` // faction and least reputation
	Rmax  []int               `json:"rmax"` // faction and the reputation that is too much
	Go    *struct {
		N string           `json:"n"`
		S map[string][]int `json:"s"`
	} `json:"go"`
}
type guideFile struct {
	Inst    map[string]*gInst      `json:"inst"`
	Quests  map[string]*gQuestInfo `json:"quests"`
	Npcs    map[string]*farmNpc    `json:"npcs"`
	Objects map[string]*farmNpc    `json:"objects"`
	Look    map[string]int         `json:"look"` // creature -> its model
}

var guide = sync.OnceValue(func() *guideFile {
	g := &guideFile{}
	if b, err := gunzip(guideRaw); err == nil {
		if err := json.Unmarshal(b, g); err != nil {
			log.Print(err)
		}
	}
	return g
})

// art makes pictures out of the player's own game files and keeps them on disk.
type art struct {
	mu   sync.Mutex
	g    *gameFiles
	wow  string
	used time.Time
	bad  time.Time // when opening failed last
	Err  string
}

// file reads a file of the game. Opening the game takes a few seconds and some memory, so it stays open for a while.
func (x *art) file(wow string, id int) ([]byte, error) {
	if x.g == nil || x.wow != wow {
		if x.wow == wow && time.Since(x.bad) < 5*time.Minute {
			return nil, errors.New(x.Err)
		}
		g, err := openGame(wow)
		if x.wow = wow; err != nil {
			x.g, x.bad, x.Err = nil, time.Now(), err.Error()
			return nil, err
		}
		x.g, x.Err = g, ""
		time.AfterFunc(time.Minute, x.close)
	}
	x.used = time.Now()
	return x.g.read(id)
}

func (x *art) close() {
	x.mu.Lock()
	defer x.mu.Unlock()
	if time.Since(x.used) < time.Minute {
		time.AfterFunc(time.Minute, x.close)
		return
	}
	x.g = nil
	debug.FreeOSMemory()
}

// kept gives a finished picture from disk, or has it made.
func (a *App) kept(name string, make func(read func(int) ([]byte, error)) ([]byte, error)) ([]byte, error) {
	a.mu.Lock()
	wow := a.cfg.WowDir
	a.mu.Unlock()
	if wow == "" {
		return nil, os.ErrNotExist
	}
	build, err := installedBuild(filepath.Dir(filepath.Clean(wow)))
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(a.dir, "game", build[:12]) // pictures change with the game
	if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
		return b, nil
	}
	a.art.mu.Lock()
	defer a.art.mu.Unlock()
	if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
		return b, nil // somebody else just made it
	}
	b, err := make(func(id int) ([]byte, error) { return a.art.file(wow, id) })
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(dir); err != nil {
		old, _ := filepath.Glob(filepath.Join(a.dir, "game", "*"))
		for _, o := range old {
			os.RemoveAll(o)
		}
		os.MkdirAll(dir, 0o755)
	}
	writeFile(filepath.Join(dir, name), b)
	return b, nil
}

// loadArt is the picture the game shows while it loads a dungeon, without its empty bands and the logo.
func loadArt(b []byte, wide bool) ([]byte, error) {
	m, err := decodeBLP(b)
	if err != nil {
		return nil, err
	}
	ratio, top, bottom := 4./3, .235, .795
	if wide { // the ones made for Forever
		ratio, top, bottom = 16./9, .164, .836
	}
	s, w := m.Bounds().Size(), 1280
	h := int(float64(w) / ratio * (bottom - top))
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := smooth(m, (float64(x)+.5)*float64(s.X)/float64(w)-.5, (top+(float64(y)+.5)/float64(h)*(bottom-top))*float64(s.Y)-.5)
			out.SetRGBA(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
		}
	}
	var o bytes.Buffer
	err = jpeg.Encode(&o, out, &jpeg.Options{Quality: 86})
	return o.Bytes(), err
}

// smooth reads a picture between its pixels; colors weighted by how solid they are.
func smooth(m *image.NRGBA, x, y float64) (out [4]float64) {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	for i, f := range [4]float64{(1 - fx) * (1 - fy), fx * (1 - fy), (1 - fx) * fy, fx * fy} {
		px, py := min(max(int(x0)+i%2, 0), w-1), min(max(int(y0)+i/2, 0), h-1)
		p := m.Pix[py*m.Stride+px*4:]
		a := f * float64(p[3])
		out[0] += float64(p[0]) * a
		out[1] += float64(p[1]) * a
		out[2] += float64(p[2]) * a
		out[3] += a
	}
	if out[3] > 0 {
		out[0], out[1], out[2] = out[0]/out[3], out[1]/out[3], out[2]/out[3]
	}
	return
}

const mapW, mapH, mapScale = 1002, 668, 2

// floorArt puts the map of one floor together: drawn from its 12 tiles, or from the pictures of the minimap.
func floorArt(f *gFloor, drawn bool, read func(int) ([]byte, error)) ([]byte, error) {
	out := image.NewNRGBA(image.Rect(0, 0, mapW*mapScale, mapH*mapScale))
	pieces := f.Mini
	if drawn {
		pieces = nil
		for i, t := range f.Tiles {
			pieces = append(pieces, []float64{float64(t), float64(i%4) * 256, float64(i/4) * 256, 256, 256, 0, 0, 0, 1, 1, 0, 1, 1, 0})
		}
	}
	pieces = append([][]float64{}, pieces...)
	sort.SliceStable(pieces, func(i, j int) bool { return pieces[i][13] < pieces[j][13] })
	n := 0
	for _, p := range pieces {
		b, err := read(int(p[0]))
		if err != nil {
			continue // one picture less is still a map
		}
		if !drawn && len(b) > 10 && b[8] == 2 && b[9] == 0 {
			b[9] = 1 // the minimap leaves out what is not floor, even where the file does not say so
		}
		m, err := decodeBLP(b)
		if err != nil {
			continue
		}
		n++
		w, h := float64(m.Rect.Dx()), float64(m.Rect.Dy())
		x0, y0, x1, y1 := p[1]*mapScale, p[2]*mapScale, (p[1]+p[3])*mapScale, (p[2]+p[4])*mapScale
		for y := max(0, int(y0)); y < min(mapH*mapScale, int(math.Ceil(y1))); y++ {
			for x := max(0, int(x0)); x < min(mapW*mapScale, int(math.Ceil(x1))); x++ {
				s, t := (float64(x)+.5-x0)/(x1-x0), (float64(y)+.5-y0)/(y1-y0)
				if s < 0 || t < 0 || s > 1 || t > 1 {
					continue
				}
				// corners in the texture: upper left 5 6, lower left 7 8, upper right 9 10
				u, v := p[5]+(p[9]-p[5])*s+(p[7]-p[5])*t, p[6]+(p[10]-p[6])*s+(p[8]-p[6])*t
				c := smooth(m, u*w-.5, v*h-.5)
				if a := c[3] / 255; a > 0 {
					q := out.Pix[y*out.Stride+x*4:]
					b := float64(q[3]) / 255 * (1 - a)
					for i := range 3 {
						q[i] = uint8((c[i]*a + float64(q[i])*b) / (a + b))
					}
					q[3] = uint8((a+b)*255 + .5)
				}
			}
		}
	}
	if n == 0 {
		return nil, os.ErrNotExist
	}
	var o bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&o, out)
	return o.Bytes(), err
}

func (a *App) serveLoad(w http.ResponseWriter, r *http.Request) {
	id, file := atoi(r.PathValue("map")), 0
	a.mu.Lock()
	for _, i := range a.db.l.Instances {
		if g := guide().Inst[i.Name]; i.Map == id && g != nil {
			file = g.Load
		}
	}
	a.mu.Unlock()
	a.sendArt(w, r, "image/jpeg", file > 0, "load_"+strconv.Itoa(file)+".jpg", func(read func(int) ([]byte, error)) ([]byte, error) {
		b, err := read(file)
		if err != nil {
			return nil, err
		}
		return loadArt(b, file > 1e6)
	})
}

func (a *App) serveFloor(w http.ResponseWriter, r *http.Request) {
	id, drawn := atoi(r.PathValue("id")), r.URL.RawQuery == "drawn"
	var f *gFloor
	for _, i := range guide().Inst {
		for _, x := range i.Floors {
			if x.ID == id {
				f = x
			}
		}
	}
	name := "floor_" + strconv.Itoa(id) + map[bool]string{true: "_drawn"}[drawn] + ".png"
	a.sendArt(w, r, "image/png", f != nil && (drawn && len(f.Tiles) == 12 || !drawn && len(f.Mini) > 0), name, func(read func(int) ([]byte, error)) ([]byte, error) { return floorArt(f, drawn, read) })
}

// The dice and the coin of a loot roll.
var rollArt = map[string]int{"need": 130772, "greed": 130769}

// snug gives a small picture without its empty edge, so that the text next to it sits close.
func snug(b []byte) ([]byte, error) {
	m, err := decodeBLP(b)
	if err != nil {
		return nil, err
	}
	var box image.Rectangle
	for y := range m.Rect.Dy() {
		for x := range m.Rect.Dx() {
			if m.NRGBAAt(x, y).A > 24 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if box.Empty() {
		return nil, errors.New("an empty picture")
	}
	var o bytes.Buffer
	err = png.Encode(&o, m.SubImage(box))
	return o.Bytes(), err
}

// serveRoll gives the picture of the game, or a drawn one where the game cannot be read.
func (a *App) serveRoll(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	id := rollArt[kind]
	if id == 0 {
		http.NotFound(w, r)
		return
	}
	b, err := a.kept("roll_"+kind+".png", func(read func(int) ([]byte, error)) ([]byte, error) {
		b, err := read(id)
		if err != nil {
			return nil, err
		}
		return snug(b)
	})
	if err != nil {
		b, _ = web.ReadFile("web/" + kind + ".svg")
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "max-age=60") // the real one may be there next time
		w.Write(b)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "max-age=86400")
	w.Write(b)
}

func (a *App) sendArt(w http.ResponseWriter, r *http.Request, kind string, ok bool, name string, make func(func(int) ([]byte, error)) ([]byte, error)) {
	if !ok {
		http.NotFound(w, r)
		return
	}
	b, err := a.kept(name, make)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "max-age=86400")
	w.Write(b)
}

// Pictures of creatures by the number of their model, as Wowhead renders them for Forever.
var modelBase = "https://wow.zamimg.com/modelviewer/classicplus/webthumbs/npc/"

func isWebP(b []byte) bool {
	return len(b) > 100 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP"
}

func (a *App) serveModelPic(w http.ResponseWriter, r *http.Request) {
	id := atoi(r.PathValue("id"))
	if id <= 0 || a.noNet() {
		http.NotFound(w, r)
		return
	}
	n := strconv.Itoa(id) + ".webp"
	b, err := cached(filepath.Join(a.dir, "npc", n), 1<<62, modelBase+strconv.Itoa(id%256)+"/"+n, 4<<20, isWebP)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "max-age=604800")
	w.Write(b)
}

// Floorplan is what the window needs to draw the map of a dungeon.
type Floorplan struct {
	Key    string      `json:"key"`
	Floors []PlanFloor `json:"floors"`
	Paths  []gPath     `json:"paths"`
	Stops  []PlanStop  `json:"stops"`
	Rooms  []gRoom     `json:"rooms"`
}
type PlanFloor struct {
	ID    int     `json:"id"`
	Name  Name    `json:"name"`
	Drawn bool    `json:"drawn"`
	Mini  bool    `json:"mini"`
	Wide  float64 `json:"wide"` // yards from west to east
}
type PlanStop struct {
	F    int     `json:"f"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Kind string  `json:"k"`
	Enc  []int   `json:"e"`
	Name Name    `json:"name"`
	Note Name    `json:"note"`
	Look int     `json:"look,omitempty"`
	N    int     `json:"n"` // number on the way, 0 for what lies beside it
}

func (d *DB) floorplan(key string) *Floorplan {
	g, in := guide().Inst[key], d.instance(key)
	if g == nil || in == nil {
		return nil
	}
	p := &Floorplan{Key: key, Paths: g.Paths, Rooms: g.Rooms, Floors: []PlanFloor{}, Stops: []PlanStop{}}
	for _, f := range g.Floors {
		x := PlanFloor{ID: f.ID, Name: nm(f.N, f.De), Drawn: len(f.Tiles) == 12, Mini: len(f.Mini) > 0}
		if len(f.World) == 4 {
			x.Wide = f.World[3] - f.World[1]
		}
		p.Floors = append(p.Floors, x)
	}
	n := 0
	for _, s := range g.Stops {
		x := PlanStop{F: s.Floor, X: s.X, Y: s.Y, Kind: s.Kind, Enc: s.Enc, Name: nm(s.N, s.De), Note: nm(s.Note, s.NoteDe)}
		if x.Enc == nil {
			x.Enc = []int{}
		}
		known := false
		for _, b := range in.Bosses {
			if slices.Contains(s.Enc, b.Encounter) && b.Encounter != 0 || b.Name == s.N {
				known = true
				if x.Look == 0 {
					x.Look = b.look()
				}
				if len(s.Enc) == 1 { // the name the loot list has, which is also German
					x.Name = nm(b.Name, b.Names["deDE"])
				}
			}
		}
		if s.Kind == "optional" && !known {
			continue // somebody to talk to, a door and the like: not what the list is for
		}
		if s.Kind == "boss" {
			n++
			x.N = n
		}
		p.Stops = append(p.Stops, x)
	}
	return p
}
