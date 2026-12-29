package main

import (
	"math"
	"strconv"
	"strings"
)

// The addon can not talk to other programs: what it saves reaches the disk only on a reload. So it draws what
// changes while you play as a line of black and nearly black dots along the upper edge of the game, and the
// app looks at that corner of the screen, as a stream or a recording would. Nothing of the game is touched, and
// nothing goes back. Keep this in step with Live.lua.
//
//	384 dots in a line, one pixel high, black or dark blue, which hardly anybody sees; or, where a pixel of the game is
//	not a pixel of the screen, 96 x 4 squares. A bit each, 48 bytes: 0xA6 0x35, version, counter, channel, 41 bytes of content, CRC-16
//	channel 0: where you are and what you fight; the others carry texts, a page at a time
const (
	stripBytes   = 48
	stripVersion = 1
)

type stripShape struct{ cols, rows, max int } // max: how many pixels a dot can have

var stripShapes = []stripShape{{384, 1, 2}, {96, 4, 6}}

type frame struct {
	seq, ch byte
	data    []byte
}

// stripReader finds the strip in a picture that starts at the corner of the window, and remembers how it was.
type stripReader struct{ cols, size, x, y int }

func (s *stripReader) read(px []byte, w, h int) (frame, bool) {
	if s.size > 0 {
		if f, ok := stripAt(px, w, h, s.cols, s.size, s.x, s.y); ok {
			return f, true
		}
	}
	for _, k := range stripShapes {
		for size := 1; size <= k.max; size++ {
			for y := range 4 {
				for x := range 4 {
					if f, ok := stripAt(px, w, h, k.cols, size, x, y); ok {
						s.cols, s.size, s.x, s.y = k.cols, size, x, y
						return f, true
					}
				}
			}
		}
	}
	return frame{}, false
}

func stripAt(px []byte, w, h, cols, size, x0, y0 int) (f frame, ok bool) {
	if x0+cols*size > w || y0+stripBytes*8/cols*size > h {
		return
	}
	at := func(i int) int {
		return int(px[(y0+i/cols*size+size/2)*w+x0+i%cols*size+size/2])
	}
	// the first two bytes are known: they tell how dark dark is
	const magic = 0xA635
	lo, hi := 0, 0
	for i := range 16 {
		if magic>>(15-i)&1 == 1 {
			hi += at(i)
		} else {
			lo += at(i)
		}
	}
	if hi-lo < 8*12 {
		return
	}
	mid := (lo + hi) / 16
	var b [stripBytes]byte
	for i := range stripBytes * 8 {
		if at(i) > mid {
			b[i/8] |= 0x80 >> (i % 8)
		}
	}
	if b[0] != magic>>8 || b[1] != magic&0xff || b[2] != stripVersion || crc16(b[2:46]) != uint16(b[46])<<8|uint16(b[47]) {
		return
	}
	return frame{b[3], b[4], append([]byte{}, b[5:46]...)}, true
}

func crc16(b []byte) uint16 {
	c := uint16(0xffff)
	for _, x := range b {
		c ^= uint16(x) << 8
		for range 8 {
			if c&0x8000 != 0 {
				c = c<<1 ^ 0x1021
			} else {
				c <<= 1
			}
		}
	}
	return c
}

// strip collects the frames into what they say.
type strip struct {
	reader stripReader
	seq    byte
	any    bool
	parts  map[byte]map[byte][]byte // channel -> pages of the text being received
	sid    map[byte]byte
	status stripStatus
	texts  map[byte]string
}
type stripStatus struct {
	Map, Enc                  int
	In, Combat, Dead, Resting bool
	Room                      uint32 // roomHash of the name above the minimap
	Face                      float64
	Kills                     []int
	Walk                      int // half yards on foot, starts over at 256
	Total                     int // how many there are; more than 14 take several frames
}

// fresh: the strip was gone for a while. Somebody else may be in the game now, whose texts are numbered from the start
// again, so nothing of what is half received may be put together with what comes.
func (s *strip) fresh() { s.any, s.parts, s.sid, s.texts = false, nil, nil, nil }

// feed takes in a frame; changed names the channel that has something new, or is -1.
func (s *strip) feed(f frame) (changed int) {
	if s.any && f.seq == s.seq {
		return -1
	}
	s.any, s.seq = true, f.seq
	if s.parts == nil {
		s.parts, s.sid, s.texts = map[byte]map[byte][]byte{}, map[byte]byte{}, map[byte]string{}
	}
	d := f.data
	if f.ch == 0 {
		u := func(i int) int { return int(d[i])<<8 | int(d[i+1]) }
		n := stripStatus{Map: u(0), Enc: u(2), In: d[4]&1 != 0, Combat: d[4]&2 != 0, Dead: d[4]&4 != 0, Resting: d[4]&8 != 0,
			Room: uint32(u(5))<<16 | uint32(u(7)), Face: math.NaN(), Walk: int(d[40])}
		if d[9] != 255 {
			n.Face = float64(d[9]) / 254 * 2 * math.Pi
		}
		n.Kills = s.status.Kills
		total, from := int(d[10]), int(d[11])
		if n.Map != s.status.Map || total < len(n.Kills) {
			n.Kills = nil
		}
		k := append([]int{}, n.Kills...)
		for i := range 14 {
			if from+i < total && from+i <= len(k) {
				if from+i == len(k) {
					k = append(k, 0)
				}
				k[from+i] = u(12 + i*2)
			}
		}
		n.Kills, n.Total = k, total
		old := s.status
		s.status = n
		if old.Map != n.Map || old.Enc != n.Enc || old.In != n.In || old.Combat != n.Combat || old.Dead != n.Dead || old.Room != n.Room || len(old.Kills) != len(k) || old.Total != n.Total || old.Walk != n.Walk ||
			math.Abs(old.Face-n.Face) > .05 || math.IsNaN(old.Face) != math.IsNaN(n.Face) {
			return 0
		}
		return -1
	}
	sid, page, pages, size := d[0], d[1], d[2], int(d[3])
	if pages == 0 || page >= pages || size > len(d)-4 {
		return -1
	}
	if s.parts[f.ch] == nil || s.sid[f.ch] != sid {
		s.parts[f.ch], s.sid[f.ch] = map[byte][]byte{}, sid
	}
	s.parts[f.ch][page] = d[4 : 4+size]
	if len(s.parts[f.ch]) < int(pages) {
		return -1
	}
	var b strings.Builder
	for i := range pages {
		b.Write(s.parts[f.ch][i])
	}
	if t := b.String(); t != s.texts[f.ch] {
		s.texts[f.ch] = t
		return int(f.ch)
	}
	return -1
}

// roomHash does the same as in Live.lua: the name of a room as a number.
func roomHash(name string) uint32 {
	h := uint32(5381)
	for i := range len(name) {
		h = h*33 + uint32(name[i])
	}
	return h
}

// liveGear is the text of channel 1: who, level, what is worn, and what random endings add.
//
//	name-realm|level|1=13404;5=943|10224=int:9,sta:9,n:Nightshade Cloak of the Eagle
type liveGear struct {
	key   string
	level int
	equip map[int]int
	extra map[int]map[string]float64
	names map[int]string
}

func parseGear(t string) (g liveGear, ok bool) {
	p := strings.SplitN(t, "|", 4)
	if len(p) != 4 || p[0] == "" {
		return
	}
	g = liveGear{p[0], atoi(p[1]), map[int]int{}, map[int]map[string]float64{}, map[int]string{}}
	for _, x := range strings.Split(p[2], ";") {
		if a, b, ok := strings.Cut(x, "="); ok && atoi(b) > 0 {
			g.equip[atoi(a)] = atoi(b)
		}
	}
	for _, x := range strings.Split(p[3], ";") {
		a, b, ok := strings.Cut(x, "=")
		if !ok {
			continue
		}
		m := map[string]float64{}
		for _, y := range strings.Split(b, ",") {
			k, v, _ := strings.Cut(y, ":")
			if k == "n" {
				g.names[atoi(a)] = v
			} else if n, err := strconv.ParseFloat(v, 64); err == nil {
				m[k] = n
			}
		}
		g.extra[atoi(a)] = m
	}
	return g, true
}
