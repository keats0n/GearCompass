//go:build windows

package main

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32p           = syscall.NewLazyDLL("user32.dll")
	gdi32p            = syscall.NewLazyDLL("gdi32.dll")
	enumWindows       = user32p.NewProc("EnumWindows")
	getWindowText     = user32p.NewProc("GetWindowTextW")
	isWindowVisible   = user32p.NewProc("IsWindowVisible")
	isIconic          = user32p.NewProc("IsIconic")
	getForeground     = user32p.NewProc("GetForegroundWindow")
	getClientRect     = user32p.NewProc("GetClientRect")
	clientToScreen    = user32p.NewProc("ClientToScreen")
	getDC             = user32p.NewProc("GetDC")
	releaseDC         = user32p.NewProc("ReleaseDC")
	setThreadDpi      = user32p.NewProc("SetThreadDpiAwarenessContext")
	createCompatDC    = gdi32p.NewProc("CreateCompatibleDC")
	createDIBSection  = gdi32p.NewProc("CreateDIBSection")
	selectObject      = gdi32p.NewProc("SelectObject")
	bitBlt            = gdi32p.NewProc("BitBlt")
	gdiFlush          = gdi32p.NewProc("GdiFlush")
	windowTitleWanted = "World of Warcraft"
)

type corner struct {
	hwnd    uintptr
	dc, bmp uintptr
	bits    unsafe.Pointer
	w, h    int
}

// newCorner must stay on one thread: the size of the screen is asked for in real pixels, whatever Windows scales.
func newCorner(w, h int) *corner {
	runtime.LockOSThread()
	if setThreadDpi.Find() == nil {
		setThreadDpi.Call(^uintptr(3)) // per monitor, version 2 (-4)
	}
	return &corner{w: w, h: h}
}

type bmpHeader struct {
	size          uint32
	width, height int32
	planes, bits  uint16
	compression   uint32
	image         uint32
	xppm, yppm    int32
	used, needed  uint32
}

var found uintptr
var onWindow = syscall.NewCallback(func(h, _ uintptr) uintptr {
	if v, _, _ := isWindowVisible.Call(h); v == 0 {
		return 1
	}
	var t [64]uint16
	n, _, _ := getWindowText.Call(h, uintptr(unsafe.Pointer(&t[0])), 64)
	if strings.TrimSpace(syscall.UTF16ToString(t[:n])) == windowTitleWanted {
		found = h
		return 0
	}
	return 1
})

// front: the player has the game in front of everything else.
func (c *corner) front() bool {
	h, _, _ := getForeground.Call()
	return c.hwnd != 0 && h == c.hwnd
}

// grab copies the upper left corner of the game's window from the screen, the blue of it. game is false if there is no such window.
func (c *corner) grab() (px []byte, game bool) {
	if v, _, _ := isWindowVisible.Call(c.hwnd); c.hwnd == 0 || v == 0 {
		found = 0
		enumWindows.Call(onWindow, 0)
		if c.hwnd = found; c.hwnd == 0 {
			return nil, false
		}
	}
	if v, _, _ := isIconic.Call(c.hwnd); v != 0 {
		return nil, true
	}
	var r struct{ l, t, r, b int32 }
	var p struct{ x, y int32 }
	getClientRect.Call(c.hwnd, uintptr(unsafe.Pointer(&r)))
	clientToScreen.Call(c.hwnd, uintptr(unsafe.Pointer(&p)))
	if int(r.r) < c.w || int(r.b) < c.h {
		return nil, true
	}
	screen, _, _ := getDC.Call(0)
	if screen == 0 {
		return nil, true
	}
	defer releaseDC.Call(0, screen)
	if c.dc == 0 {
		h := bmpHeader{size: 40, width: int32(c.w), height: -int32(c.h), planes: 1, bits: 32}
		c.dc, _, _ = createCompatDC.Call(screen)
		c.bmp, _, _ = createDIBSection.Call(c.dc, uintptr(unsafe.Pointer(&h)), 0, uintptr(unsafe.Pointer(&c.bits)), 0, 0)
		if c.dc == 0 || c.bmp == 0 || c.bits == nil {
			c.dc = 0
			return nil, true
		}
		selectObject.Call(c.dc, c.bmp)
	}
	if ok, _, _ := bitBlt.Call(c.dc, 0, 0, uintptr(c.w), uintptr(c.h), screen, uintptr(p.x), uintptr(p.y), 0x00CC0020); ok == 0 {
		return nil, true
	}
	gdiFlush.Call()
	b := unsafe.Slice((*byte)(c.bits), c.w*c.h*4)
	px = make([]byte, c.w*c.h)
	for i := range px {
		px[i] = b[i*4] // the blue in it is enough
	}
	return px, true
}
