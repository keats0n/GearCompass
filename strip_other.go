//go:build !windows

package main

import (
	"flag"
	"os"
)

// Without Windows there is no game window. For tests the corner comes from a file: width, height, then grey pixels.
var stripFile string

func init() { flag.StringVar(&stripFile, "strip", "", "picture of the corner of the game, for tests") }

type corner struct{ w, h int }

func newCorner(w, h int) *corner { return &corner{w, h} }

func (c *corner) front() bool { return true }

func (c *corner) grab() ([]byte, bool) {
	b, err := os.ReadFile(stripFile)
	if stripFile == "" || err != nil {
		return nil, false
	}
	if len(b) != c.w*c.h {
		return nil, true
	}
	return b, true
}
