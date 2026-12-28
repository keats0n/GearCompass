package main

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Reads pictures and models straight from the player's own game files (CASC). Read only: nothing is ever written there.
//
// Ported to Go from src/casc.cpp of "OBS Forever Dungeon Live Map", Copyright (C) 2026 catubba, GPL-3.0-or-later,
// https://github.com/catubba/obs-forever-dungeon-live-map
//
// The way from the number of a file to its bytes:
//
//	.build.info            the installed build and its key
//	Data/config/../<key>   where the "encoding" and "root" files are
//	Data/data/*.idx        first 9 bytes of an encoded key -> archive, offset, size
//	Data/data/data.NNN     the archives: a header of 30 bytes, then a BLTE container
//	encoding               content key -> encoded key
//	root                   number of the file -> content key
const gameProduct = "wowf" // World of Warcraft: Forever, as the game's own files call it

type cascEntry struct {
	id, at uint32 // number of the file, and where its content key is in root
	en     bool
}
type gameFiles struct {
	data     string
	idx      map[int]string // bucket -> newest index file
	buckets  map[int][]byte
	encoding []byte
	root     []byte
	pageSize int
	pages    int
	index    int
	first    int
	files    []cascEntry
	keys     map[uint32][]byte
	names    map[string]uint32
}

var errLocked = errors.New("the game keeps this file encrypted")

// installedBuild gives the key of the installed build. The file .build.info lies next to the folder _forever_.
func installedBuild(root string) (string, error) {
	f, err := os.Open(filepath.Join(root, ".build.info"))
	if err != nil {
		return "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var head []string
	for sc.Scan() {
		cells := strings.Split(strings.TrimRight(sc.Text(), "\r"), "|")
		if head == nil {
			for _, c := range cells {
				head = append(head, strings.SplitN(c, "!", 2)[0])
			}
			continue
		}
		get := func(n string) string {
			if i := slices.Index(head, n); i >= 0 && i < len(cells) {
				return cells[i]
			}
			return ""
		}
		if k := get("Build Key"); get("Product") == gameProduct && len(k) == 32 {
			return k, nil
		}
	}
	return "", errors.New("no Forever in .build.info")
}

var idxRe = regexp.MustCompile(`(?i)^([0-9a-f]{2})[0-9a-f]{8}\.idx$`)
var le, be = binary.LittleEndian, binary.BigEndian

// openGame opens the files of the game; wow is the folder _forever_. This reads two large tables, so keep the result.
func openGame(wow string) (g *gameFiles, err error) {
	defer func() { // a damaged file must not take the app down
		if x := recover(); x != nil {
			g, err = nil, fmt.Errorf("game files: %v", x)
		}
	}()
	root := filepath.Dir(filepath.Clean(wow))
	key, err := installedBuild(root)
	if err != nil {
		return nil, err
	}
	conf, err := os.ReadFile(filepath.Join(root, "Data", "config", key[:2], key[2:4], key))
	if err != nil {
		return nil, err
	}
	var enc, rk []byte
	for l := range strings.SplitSeq(string(conf), "\n") {
		n, v, _ := strings.Cut(strings.TrimSpace(l), " = ")
		p := strings.Fields(v)
		if n == "encoding" && len(p) > 1 {
			enc, _ = hex.DecodeString(p[1])
		} else if n == "root" && len(p) > 0 {
			rk, _ = hex.DecodeString(p[0])
		}
	}
	if len(enc) != 16 || len(rk) != 16 {
		return nil, errors.New("game files: the build names no encoding or root file")
	}
	g = &gameFiles{data: filepath.Join(root, "Data", "data"), idx: map[int]string{}, buckets: map[int][]byte{}, keys: sentKeys(wow)}
	dir, err := os.ReadDir(g.data)
	if err != nil {
		return nil, err
	}
	for _, f := range dir { // sorted by name: a later version replaces an earlier one
		if m := idxRe.FindStringSubmatch(f.Name()); m != nil {
			b, _ := strconv.ParseInt(m[1], 16, 32)
			g.idx[int(b)] = f.Name()
		}
	}
	if g.encoding, err = g.encoded(enc); err != nil {
		return nil, err
	}
	e := g.encoding
	if len(e) < 22 || string(e[:2]) != "EN" {
		return nil, errors.New("game files: no encoding table")
	}
	g.pageSize, g.pages = (int(e[5])<<8|int(e[6]))*1024, int(be.Uint32(e[9:]))
	g.index = 22 + int(be.Uint32(e[18:]))
	g.first = g.index + g.pages*32
	if g.pageSize == 0 || g.first+g.pages*g.pageSize > len(e) {
		return nil, errors.New("game files: the encoding table is cut short")
	}
	if g.root, err = g.content(rk); err != nil {
		return nil, err
	}
	return g, g.readRoot()
}

func (g *gameFiles) readRoot() error {
	r := g.root
	if len(r) < 20 {
		return errors.New("game files: no root table")
	}
	at, version, total, named := 12, uint32(0), le.Uint32(r[4:]), le.Uint32(r[8:])
	if le.Uint32(r[4:]) < 0x100 {
		at, version, total, named = int(le.Uint32(r[4:])), le.Uint32(r[8:]), le.Uint32(r[12:]), le.Uint32(r[16:])
	}
	for at+12 <= len(r) {
		n, flags, locale := int(le.Uint32(r[at:])), uint32(0), uint32(0)
		if version >= 2 {
			if at+17 > len(r) {
				break
			}
			locale = le.Uint32(r[at+4:])
			flags = le.Uint32(r[at+8:]) | le.Uint32(r[at+12:]) | uint32(r[at+16])<<17
			at += 17
		} else {
			flags, locale = le.Uint32(r[at+4:]), le.Uint32(r[at+8:])
			at += 12
		}
		keys := at + n*4
		if n < 0 || keys+n*16 > len(r) {
			return errors.New("game files: the root table is cut short")
		}
		id := uint32(0xffffffff)
		for i := range n {
			id += le.Uint32(r[at+i*4:]) + 1
			g.files = append(g.files, cascEntry{id, uint32(keys + i*16), locale&2 != 0})
		}
		at = keys + n*16
		if total == named || flags&0x10000000 == 0 { // a block may leave out the hashes of the names
			at += n * 8
		}
	}
	sort.SliceStable(g.files, func(i, j int) bool { return g.files[i].id < g.files[j].id })
	return nil
}

func (g *gameFiles) bucket(n int) []byte {
	if b, ok := g.buckets[n]; ok {
		return b
	}
	var out []byte
	if f, err := os.ReadFile(filepath.Join(g.data, g.idx[n])); err == nil && len(f) >= 4 {
		if at := (8 + int(le.Uint32(f)) + 15) &^ 15; at+8 <= len(f) {
			out = f[at+8 : at+8+min(int(le.Uint32(f[at:])), len(f)-at-8)]
		}
	}
	g.buckets[n] = out
	return out
}

const idxRow = 18 // 9 of the key, 5 of archive and offset, 4 of the size

// encoded reads a file by its encoded key.
func (g *gameFiles) encoded(key []byte) ([]byte, error) {
	x := byte(0)
	for _, b := range key[:9] {
		x ^= b
	}
	l := g.bucket(int(x&15 ^ x>>4))
	i := sort.Search(len(l)/idxRow, func(i int) bool { return bytes.Compare(l[i*idxRow:i*idxRow+9], key[:9]) >= 0 })
	if (i+1)*idxRow > len(l) || !bytes.Equal(l[i*idxRow:i*idxRow+9], key[:9]) {
		return nil, os.ErrNotExist
	}
	e := l[i*idxRow:]
	low := be.Uint32(e[10:])
	archive, offset, size := uint32(e[9])<<2|low>>30, low&0x3fffffff, le.Uint32(e[14:])
	f, err := os.Open(filepath.Join(g.data, fmt.Sprintf("data.%03d", archive)))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if size > 1<<30 {
		return nil, errors.New("game files: a record that can not be this large")
	}
	rec := make([]byte, size)
	if _, err := f.ReadAt(rec, int64(offset)); err != nil {
		return nil, fmt.Errorf("game files: %s ends too early: %w", f.Name(), err)
	}
	if len(rec) >= 34 && string(rec[30:34]) == "BLTE" {
		rec = rec[30:]
	}
	return g.blte(rec)
}

func (g *gameFiles) blte(b []byte) ([]byte, error) {
	if len(b) < 8 || string(b[:4]) != "BLTE" {
		return nil, errors.New("game files: not a BLTE container")
	}
	head := int(be.Uint32(b[4:]))
	if head == 0 {
		return g.chunk(b[8:], 0)
	}
	if len(b) < 12 || head > len(b) {
		return nil, errors.New("game files: a BLTE container cut short")
	}
	var out []byte
	at := head
	for i := range int(b[9])<<16 | int(b[10])<<8 | int(b[11]) {
		e := 12 + i*24
		if e+8 > head {
			return nil, errors.New("game files: a BLTE header cut short")
		}
		n := int(be.Uint32(b[e:]))
		if n < 0 || at+n > len(b) {
			return nil, errors.New("game files: a BLTE container cut short")
		}
		p, err := g.chunk(b[at:at+n], i)
		if err != nil {
			return nil, err
		}
		if out == nil && i == 0 {
			out = make([]byte, 0, len(p)*2)
		}
		out = append(out, p...)
		at += n
	}
	return out, nil
}

func (g *gameFiles) chunk(c []byte, i int) ([]byte, error) {
	if len(c) == 0 {
		return nil, errors.New("game files: an empty chunk")
	}
	switch c[0] {
	case 'N':
		return c[1:], nil
	case 'Z':
		z, err := zlib.NewReader(bytes.NewReader(c[1:]))
		if err != nil {
			return nil, err
		}
		return io.ReadAll(io.LimitReader(z, 1<<30))
	case 'E': // size and name of the key, size and bytes of the nonce, the cipher, the data
		if len(c) < 12 {
			return nil, errors.New("game files: a short encrypted chunk")
		}
		name := slices.Clone(c[2:10])
		slices.Reverse(name)
		n := int(c[10])
		if c[1] != 8 || n > 8 || 12+n > len(c) || c[11+n] != 'S' {
			return nil, errLocked
		}
		key := g.key(hex.EncodeToString(name))
		if key == nil {
			return nil, errLocked
		}
		var nonce [8]byte
		copy(nonce[:], c[11:11+n])
		for k := range 4 {
			nonce[k] ^= byte(i >> (8 * k))
		}
		return g.chunk(salsa20(key, nonce, c[12+n:]), i)
	}
	return nil, fmt.Errorf("game files: a chunk of unknown kind %q", c[0])
}

// content reads a file by its content key.
func (g *gameFiles) content(key []byte) ([]byte, error) {
	e := g.encoding
	p := sort.Search(g.pages, func(i int) bool { return bytes.Compare(e[g.index+i*32:g.index+i*32+16], key) > 0 }) - 1
	if p < 0 {
		return nil, os.ErrNotExist
	}
	at := g.first + p*g.pageSize
	for end := at + g.pageSize; at+38 <= end && e[at] != 0; at += 22 + int(e[at])*16 {
		if bytes.Equal(e[at+6:at+22], key) {
			return g.encoded(e[at+22 : at+38])
		}
	}
	return nil, os.ErrNotExist
}

// read gives a file by its number. One that comes in several languages is read in English, or in what is installed.
func (g *gameFiles) read(id int) (b []byte, err error) {
	defer func() {
		if x := recover(); x != nil {
			b, err = nil, fmt.Errorf("game files: file %d: %v", id, x)
		}
	}()
	i := sort.Search(len(g.files), func(i int) bool { return g.files[i].id >= uint32(id) })
	var l []cascEntry
	for ; i < len(g.files) && g.files[i].id == uint32(id); i++ {
		l = append(l, g.files[i])
	}
	sort.SliceStable(l, func(i, j int) bool { return l[i].en && !l[j].en })
	err = os.ErrNotExist
	for _, e := range l {
		if b, err = g.content(g.root[e.at : e.at+16]); err == nil {
			return b, nil
		}
	}
	return nil, err
}

// sentKeys: some files are locked until the server hands out their key. The game keeps those it got in its cache.
func sentKeys(wow string) map[uint32][]byte {
	out := map[uint32][]byte{}
	l, _ := filepath.Glob(filepath.Join(globEscape(wow), "Cache", "ADB", "*", "DBCache.bin"))
	table := []byte{0xcf, 0x53, 0x2f, 0xdf}
	for _, f := range l {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for at := 0; ; at++ {
			i := bytes.Index(b[at:], table)
			if i < 0 {
				break
			}
			at += i
			if at < 16 || at+32 > len(b) || string(b[at-16:at-12]) != "XFTH" {
				continue
			}
			if id := le.Uint32(b[at+4:]); le.Uint32(b[at+8:]) == 16 && b[at+12] == 1 {
				out[id] = slices.Clone(b[at+16 : at+32])
			} else {
				delete(out, id)
			}
		}
	}
	return out
}

func (g *gameFiles) key(name string) []byte {
	if len(g.keys) == 0 {
		return nil
	}
	if g.names == nil {
		g.names = map[string]uint32{} // set first: reading the table must not ask for a key itself
		if b, err := g.read(1302851); err == nil && len(b) >= 204 && string(b[:4]) == "WDC5" && le.Uint32(b[144:]) == 8 {
			for s := range int(le.Uint32(b[200:])) {
				p := 204 + s*40
				if p+20 > len(b) {
					break
				}
				rows, n := int(le.Uint32(b[p+8:])), int(le.Uint32(b[p+12:]))
				ids := rows + n*8 + int(le.Uint32(b[p+16:]))
				for i := 0; i < n && ids+i*4+4 <= len(b); i++ {
					k := slices.Clone(b[rows+i*8 : rows+i*8+8])
					slices.Reverse(k)
					g.names[hex.EncodeToString(k)] = le.Uint32(b[ids+i*4:])
				}
			}
		}
	}
	if n, ok := g.names[name]; ok {
		return g.keys[n]
	}
	return nil
}

// salsa20 with a key of 16 and a nonce of 8 bytes, the cipher of the game.
func salsa20(key []byte, nonce [8]byte, data []byte) []byte {
	c := []byte("expand 16-byte k")
	w := func(b []byte, i int) uint32 { return le.Uint32(b[i*4:]) }
	st := [16]uint32{w(c, 0), w(key, 0), w(key, 1), w(key, 2), w(key, 3), w(c, 1), w(nonce[:], 0), w(nonce[:], 1), 0, 0, w(c, 2), w(key, 0), w(key, 1), w(key, 2), w(key, 3), w(c, 3)}
	out := make([]byte, len(data))
	rot := func(v uint32, n int) uint32 { return v<<n | v>>(32-n) }
	for at := 0; at < len(data); at += 64 {
		x := st
		q := func(a, b, c, d int) {
			x[b] ^= rot(x[a]+x[d], 7)
			x[c] ^= rot(x[b]+x[a], 9)
			x[d] ^= rot(x[c]+x[b], 13)
			x[a] ^= rot(x[d]+x[c], 18)
		}
		for range 10 {
			q(0, 4, 8, 12)
			q(5, 9, 13, 1)
			q(10, 14, 2, 6)
			q(15, 3, 7, 11)
			q(0, 1, 2, 3)
			q(5, 6, 7, 4)
			q(10, 11, 8, 9)
			q(15, 12, 13, 14)
		}
		var block [64]byte
		for i := range x {
			le.PutUint32(block[i*4:], x[i]+st[i])
		}
		for i := 0; i < 64 && at+i < len(data); i++ {
			out[at+i] = data[at+i] ^ block[i]
		}
		if st[8]++; st[8] == 0 {
			st[9]++
		}
	}
	return out
}
