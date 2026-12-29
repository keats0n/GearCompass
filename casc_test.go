package main

import (
	"bytes"
	"compress/zlib"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

// fakeGame writes a small installation of the game with the given files, the way the real one stores them.
func fakeGame(t testing.TB, root string, files map[int][]byte) string {
	data := filepath.Join(root, "Data", "data")
	os.MkdirAll(data, 0o755)
	var archive []byte
	idx := map[int][][]byte{}
	keyOf := func(b []byte) []byte { h := md5.Sum(b); return h[:] }
	pack := func(b []byte, how byte) []byte {
		switch how {
		case 'Z':
			var o bytes.Buffer
			o.WriteByte('Z')
			z := zlib.NewWriter(&o)
			z.Write(b)
			z.Close()
			return o.Bytes()
		case 'E':
			inner, nonce := append([]byte{'N'}, b...), [8]byte{1, 2, 3, 4}
			enc := salsa20(fakeKey, nonce, inner)
			name, _ := hex.DecodeString("1122334455667788")
			slices.Reverse(name)
			return append(append(append([]byte{'E', 8}, name...), 4, 1, 2, 3, 4, 'S'), enc...)
		}
		return append([]byte{'N'}, b...)
	}
	store := func(b []byte, how byte) []byte { // gives the encoded key
		var body, head []byte
		if how == 'M' { // two chunks, one plain, one packed
			half := len(b) / 2
			c := [][]byte{pack(b[:half], 'N'), pack(b[half:], 'Z')}
			head = append(head, 0x0f, 0, 0, 2)
			for i, x := range c {
				n := half
				if i == 1 {
					n = len(b) - half
				}
				head = binary.BigEndian.AppendUint32(head, uint32(len(x)))
				head = binary.BigEndian.AppendUint32(head, uint32(n))
				head = append(head, keyOf(x)...)
				body = append(body, x...)
			}
			head = append(binary.BigEndian.AppendUint32([]byte("BLTE"), uint32(len(head)+8)), head...)
		} else {
			head, body = []byte("BLTE\x00\x00\x00\x00"), pack(b, how)
		}
		blte := append(head, body...)
		key := keyOf(blte)
		rec := append(make([]byte, 30), blte...)
		e := slices.Clone(key[:9])
		e = append(e, 0)
		e = binary.BigEndian.AppendUint32(e, uint32(len(archive)))
		e = binary.LittleEndian.AppendUint32(e, uint32(len(rec)))
		archive = append(archive, rec...)
		x := byte(0)
		for _, v := range key[:9] {
			x ^= v
		}
		n := int(x&15 ^ x>>4)
		idx[n] = append(idx[n], e)
		return key
	}
	type pair struct{ c, e []byte }
	var enc []pair
	ids := sortedKeys(files)
	how := []byte{'N', 'Z', 'M'}
	var root1, root2 []byte
	prev := -1
	for i, id := range ids {
		h := how[i%3]
		if id == 999 {
			h = 'E'
		}
		c := keyOf(append(files[id], byte(i)))
		enc = append(enc, pair{c, store(files[id], h)})
		root1 = binary.LittleEndian.AppendUint32(root1, uint32(id-prev-1))
		root2 = append(root2, c...)
		prev = id
	}
	// root, version 2: one block without names
	rt := append([]byte("TSFM"), binary.LittleEndian.AppendUint32(nil, 24)...)
	for _, v := range []uint32{2, uint32(len(ids)), 1, 0} {
		rt = binary.LittleEndian.AppendUint32(rt, v)
	}
	rt = binary.LittleEndian.AppendUint32(rt, uint32(len(ids)))
	rt = binary.LittleEndian.AppendUint32(rt, 2)          // English
	rt = binary.LittleEndian.AppendUint32(rt, 0x10000000) // no names
	rt = append(rt, 0, 0, 0, 0, 0)
	rt = append(append(rt, root1...), root2...)
	rc := keyOf(rt)
	enc = append(enc, pair{rc, store(rt, 'Z')})
	sort.Slice(enc, func(i, j int) bool { return bytes.Compare(enc[i].c, enc[j].c) < 0 })
	const page = 1024
	var pages, index []byte
	for len(enc) > 0 {
		index = append(append(index, enc[0].c...), make([]byte, 16)...)
		p := []byte{}
		for len(enc) > 0 && len(p)+38 <= page {
			p = append(append(append(p, 1, 0, 0, 0, 0, 0), enc[0].c...), enc[0].e...)
			enc = enc[1:]
		}
		pages = append(append(pages, p...), make([]byte, page-len(p))...)
	}
	e := []byte{'E', 'N', 1, 16, 16, 0, 1, 0, 1}
	e = binary.BigEndian.AppendUint32(e, uint32(len(pages)/page))
	e = append(e, make([]byte, 9)...)
	e = append(append(e, index...), pages...)
	ek := store(e, 'Z')
	os.WriteFile(filepath.Join(data, "data.000"), archive, 0o644)
	for n, l := range idx {
		sort.Slice(l, func(i, j int) bool { return bytes.Compare(l[i], l[j]) < 0 })
		b := bytes.Join(l, nil)
		f := binary.LittleEndian.AppendUint32(nil, 16)
		f = append(f, make([]byte, 28)...) // header, filled up to 16
		f = binary.LittleEndian.AppendUint32(f, uint32(len(b)))
		f = append(append(f, 0, 0, 0, 0), b...)
		os.WriteFile(filepath.Join(data, fmt.Sprintf("%02x00000001.idx", n)), []byte("old"), 0o644)
		os.WriteFile(filepath.Join(data, fmt.Sprintf("%02x00000002.idx", n)), f, 0o644)
	}
	bk := hex.EncodeToString(keyOf([]byte("build")))
	dir := filepath.Join(root, "Data", "config", bk[:2], bk[2:4])
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, bk), []byte("# Build Configuration\n\nroot = "+hex.EncodeToString(rc)+"\ninstall = 00 11\nencoding = "+hex.EncodeToString(keyOf(e))+" "+hex.EncodeToString(ek)+"\n"), 0o644)
	os.WriteFile(filepath.Join(root, ".build.info"), []byte("Branch!STRING:0|Active!DEC:1|Build Key!HEX:16|Version!STRING:0|Product!STRING:0\nus|1|"+hex.EncodeToString(keyOf([]byte("other")))+"|12.1.0|wow\neu|1|"+bk+"|1.60.1.71619|wowf\n"), 0o644)
	wow := filepath.Join(root, "_forever_")
	os.MkdirAll(wow, 0o755)
	return wow
}

var fakeKey = []byte("0123456789abcdef")

func fakeBLP(w, h int, c [4]byte) []byte {
	b := append([]byte("BLP2\x01\x00\x00\x00\x03\x08\x08\x00"), binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint32(nil, uint32(w)), uint32(h))...)
	b = append(b, make([]byte, 128+1024)...)
	binary.LittleEndian.PutUint32(b[20:], uint32(len(b)))
	binary.LittleEndian.PutUint32(b[84:], uint32(w*h*4))
	for i := range w * h {
		b = append(b, c[2], c[1], byte(i%w), c[3])
	}
	return b
}

func TestGameFiles(t *testing.T) {
	big := bytes.Repeat([]byte("a longer file that packs well. "), 3000)
	files := map[int][]byte{5: []byte("five"), 131825: big, 7963784: fakeBLP(8, 4, [4]byte{9, 200, 50, 255}), 999: []byte("a locked file")}
	for i := range 90 {
		files[2000+i*7] = fmt.Appendf(nil, "file %d", i)
	}
	// the names of the keys, as the game lists them
	wdc := make([]byte, 204+40)
	copy(wdc, "WDC5")
	binary.LittleEndian.PutUint32(wdc[144:], 8)
	binary.LittleEndian.PutUint32(wdc[200:], 1)
	binary.LittleEndian.PutUint32(wdc[204+8:], uint32(len(wdc)))
	binary.LittleEndian.PutUint32(wdc[204+12:], 1)
	name, _ := hex.DecodeString("8877665544332211")
	files[1302851] = append(append(wdc, name...), 77, 0, 0, 0)
	wow := fakeGame(t, t.TempDir(), files)
	g, err := openGame(wow)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.read(999); err != errLocked {
		t.Error("a locked file without its key:", err)
	}
	// the key arrives with the game's cache
	c := filepath.Join(wow, "Cache", "ADB", "deDE")
	os.MkdirAll(c, 0o755)
	row := append([]byte("junkXFTH"), make([]byte, 12)...)
	row = append(row, 0xcf, 0x53, 0x2f, 0xdf, 77, 0, 0, 0, 16, 0, 0, 0, 1, 0, 0, 0)
	os.WriteFile(filepath.Join(c, "DBCache.bin"), append(row, fakeKey...), 0o644)
	if g, err = openGame(wow); err != nil {
		t.Fatal(err)
	}
	for id, want := range files {
		if b, err := g.read(id); err != nil || !bytes.Equal(b, want) {
			t.Errorf("file %d: %d bytes, %v", id, len(b), err)
		}
	}
	if _, err := g.read(4); err == nil {
		t.Error("a file that is not there")
	}
	m, err := decodeBLP(files[7963784])
	if err != nil || m.Rect.Dx() != 8 || m.NRGBAAt(3, 1).R != 3 || m.NRGBAAt(3, 1).G != 200 || m.NRGBAAt(3, 1).B != 50 {
		t.Error("picture", err)
	}
	// cut short anywhere, it must fail and not fall over
	for n := 0; n < len(files[7963784]); n += 97 {
		if _, err := decodeBLP(files[7963784][:n]); err == nil {
			t.Fatal("half a picture is no picture", n)
		}
	}
	d, _ := os.ReadFile(filepath.Join(filepath.Dir(wow), "Data", "data", "data.000"))
	os.WriteFile(filepath.Join(filepath.Dir(wow), "Data", "data", "data.000"), d[:len(d)/2], 0o644)
	if _, err := openGame(wow); err == nil {
		t.Error("half an archive opens")
	}
	if _, err := openGame(filepath.Join(t.TempDir(), "_forever_")); err == nil {
		t.Error("no game opens")
	}
}

// Need and greed: the pictures of the game without their empty edge, drawn ones where there is no game.
func TestRollArt(t *testing.T) {
	coin := fakeBLP(8, 8, [4]byte{30, 200, 250, 0})
	at := int(binary.LittleEndian.Uint32(coin[20:]))
	for y := 2; y < 6; y++ {
		for x := 1; x < 7; x++ {
			coin[at+(y*8+x)*4+3] = 255
		}
	}
	wow := fakeGame(t, t.TempDir(), map[int][]byte{130769: coin, 130772: fakeBLP(32, 32, [4]byte{9, 9, 9, 255})})
	get := func(a *App, kind string) *httptest.ResponseRecorder {
		r, w := httptest.NewRequest("GET", "/game/roll/"+kind, nil), httptest.NewRecorder()
		r.SetPathValue("kind", kind)
		a.serveRoll(w, r)
		return w
	}
	a := &App{dir: t.TempDir(), cfg: Config{WowDir: wow}}
	for _, again := range []bool{false, true} { // the second time from disk
		for kind, size := range map[string][2]int{"greed": {6, 4}, "need": {32, 32}} {
			w := get(a, kind)
			m, err := png.Decode(w.Body)
			if err != nil || w.Header().Get("Content-Type") != "image/png" || m.Bounds().Dx() != size[0] || m.Bounds().Dy() != size[1] {
				t.Error(kind, again, err, w.Code, w.Header())
			}
		}
	}
	for name, b := range map[string]*App{"no game": {dir: t.TempDir()}, "not in this game": {dir: t.TempDir(), cfg: Config{WowDir: fakeGame(t, t.TempDir(), map[int][]byte{5: []byte("five")})}}} {
		for kind := range rollArt {
			if w := get(b, kind); w.Code != 200 || w.Header().Get("Content-Type") != "image/svg+xml" || !bytes.HasPrefix(w.Body.Bytes(), []byte("<svg")) {
				t.Error(name, kind, w.Code, w.Header())
			}
		}
	}
	if w := get(a, "pass"); w.Code != 404 {
		t.Error("only what there is:", w.Code)
	}
}
