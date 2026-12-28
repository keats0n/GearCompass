package main

import (
	"errors"
	"image"
	"image/color"
)

// decodeBLP turns a picture of the game (BLP2) into one the window can show.
func decodeBLP(b []byte) (*image.NRGBA, error) {
	if len(b) < 148 || string(b[:4]) != "BLP2" {
		return nil, errors.New("blp: not a picture of the game")
	}
	kind, depth, alpha := b[8], b[9], b[10]
	w, h := int(le.Uint32(b[12:])), int(le.Uint32(b[16:]))
	at, size := int(le.Uint32(b[20:])), int(le.Uint32(b[84:]))
	if w < 1 || h < 1 || w > 8192 || h > 8192 || at < 0 || size < 0 || at+size > len(b) {
		return nil, errors.New("blp: impossible size")
	}
	d, m := b[at:at+size], image.NewNRGBA(image.Rect(0, 0, w, h))
	switch kind {
	case 1: // a palette of 256 colors, then the alpha values
		if len(b) < 1172 || len(d) < w*h+(w*h*int(depth)+7)/8 {
			return nil, errors.New("blp: cut short")
		}
		for i := range w * h {
			p, a := b[148+int(d[i])*4:], byte(255)
			switch depth {
			case 1:
				a = d[w*h+i/8] >> (i % 8) & 1 * 255
			case 4:
				a = d[w*h+i/2] >> (i % 2 * 4) & 15 * 17
			case 8:
				a = d[w*h+i]
			}
			copy(m.Pix[i*4:], []byte{p[2], p[1], p[0], a})
		}
	case 2:
		n := 16
		if alpha == 0 {
			n = 8
		}
		if len(d) < (w+3)/4*((h+3)/4)*n {
			return nil, errors.New("blp: cut short")
		}
		for y := 0; y < h; y += 4 {
			for x := 0; x < w; x += 4 {
				var px [16]color.NRGBA
				dxt(d, alpha, depth > 0, &px)
				for i, c := range px {
					if x+i%4 < w && y+i/4 < h {
						m.SetNRGBA(x+i%4, y+i/4, c)
					}
				}
				d = d[n:]
			}
		}
	case 3, 4:
		if len(d) < w*h*4 {
			return nil, errors.New("blp: cut short")
		}
		for i := range w * h {
			copy(m.Pix[i*4:], []byte{d[i*4+2], d[i*4+1], d[i*4], d[i*4+3]})
		}
	default:
		return nil, errors.New("blp: unknown kind")
	}
	return m, nil
}

// dxt unpacks one block of 4 x 4 pixels: DXT1 (alpha 0), DXT3 (1) or DXT5 (7).
func dxt(d []byte, alpha byte, see bool, px *[16]color.NRGBA) {
	c := d
	if alpha != 0 {
		c = d[8:]
	}
	a, b := le.Uint16(c), le.Uint16(c[2:])
	rgb := func(v uint16) [3]int {
		r, g, b := int(v>>11), int(v>>5&63), int(v&31)
		return [3]int{r<<3 | r>>2, g<<2 | g>>4, b<<3 | b>>2}
	}
	p, q := rgb(a), rgb(b)
	var pal [4]color.NRGBA
	mix := func(x, y, n int) color.NRGBA {
		return color.NRGBA{uint8((p[0]*x + q[0]*y) / n), uint8((p[1]*x + q[1]*y) / n), uint8((p[2]*x + q[2]*y) / n), 255}
	}
	pal[0], pal[1] = mix(1, 0, 1), mix(0, 1, 1)
	if a > b || alpha != 0 {
		pal[2], pal[3] = mix(2, 1, 3), mix(1, 2, 3)
	} else {
		pal[2] = mix(1, 1, 2)
		if !see {
			pal[3] = color.NRGBA{0, 0, 0, 255}
		}
	}
	bits := le.Uint32(c[4:])
	for i := range px {
		px[i] = pal[bits>>(2*i)&3]
	}
	switch alpha {
	case 1:
		for i := range px {
			px[i].A = d[i/2] >> (i % 2 * 4) & 15 * 17
		}
	case 7:
		x, y := int(d[0]), int(d[1])
		t := [8]int{x, y}
		for i := 2; i < 8; i++ {
			if x > y {
				t[i] = (x*(8-i) + y*(i-1)) / 7
			} else if i < 6 {
				t[i] = (x*(6-i) + y*(i-1)) / 5
			} else {
				t[i] = (i - 6) * 255
			}
		}
		v := uint64(le.Uint32(d[2:])) | uint64(le.Uint16(d[6:]))<<32
		for i := range px {
			px[i].A = uint8(t[v>>(3*i)&7])
		}
	}
}
