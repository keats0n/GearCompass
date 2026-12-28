package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Opens the real dialog and presses its button, or closes it.
func TestPickFolder(t *testing.T) {
	find, post := user32.NewProc("FindWindowW"), user32.NewProc("PostMessageW")
	for _, x := range []struct {
		title string
		key   uintptr
	}{{"GearCompass test ok", 1}, {"GearCompass test cancel", 2}} {
		dir := t.TempDir()
		go func() {
			w, _ := syscall.UTF16PtrFromString(x.title)
			for range 100 {
				time.Sleep(200 * time.Millisecond)
				if h, _, _ := find.Call(0, uintptr(unsafe.Pointer(w))); h != 0 {
					time.Sleep(time.Second)
					post.Call(h, 0x111, x.key, 0) // WM_COMMAND with IDOK or IDCANCEL
				}
			}
		}()
		p, err := pickFolder(x.title, dir)
		want := dir
		if x.key == 2 {
			want = ""
		}
		if err != nil || !strings.EqualFold(filepath.Base(p), filepath.Base(want)) && p != want {
			t.Errorf("%s: %q %v, want %q", x.title, p, err, want)
		}
	}
}
