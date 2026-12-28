package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// The folder dialog of Windows, called directly: IFileOpenDialog with the option to pick folders.
var (
	ole32    = syscall.NewLazyDLL("ole32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	coInit   = ole32.NewProc("CoInitializeEx")
	coUninit = ole32.NewProc("CoUninitialize")
	coCreate = ole32.NewProc("CoCreateInstance")
	coFree   = ole32.NewProc("CoTaskMemFree")
	fromPath = shell32.NewProc("SHCreateItemFromParsingName")
	frontWin = user32.NewProc("GetForegroundWindow")
)

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

var (
	clsidOpen = guid{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidOpen   = guid{0xD57C7288, 0xD4AD, 0x4768, [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	iidItem   = guid{0x43826D1E, 0xE718, 0x42EE, [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
)

type comObj struct{ vt *[32]uintptr }

func (o *comObj) call(n int, a ...uintptr) uint32 {
	r, _, _ := syscall.SyscallN(o.vt[n], append([]uintptr{uintptr(unsafe.Pointer(o))}, a...)...)
	return uint32(r)
}

const (
	fnRelease, fnShow, fnSetOptions, fnGetOptions, fnSetFolder, fnSetTitle, fnGetResult = 2, 3, 9, 10, 12, 17, 20
	fnItemPath                                                                          = 5
	cancelled                                                                           = 0x800704C7
)

// pickFolder returns "" if the user closes the dialog.
func pickFolder(title, start string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if r, _, _ := coInit.Call(0, 2|4); uint32(r) > 1 && uint32(r) != 0x80010106 { // one apartment for this thread
		return "", fmt.Errorf("CoInitializeEx %#x", uint32(r))
	} else if uint32(r) <= 1 {
		defer coUninit.Call()
	}
	var dlg *comObj
	if r, _, _ := coCreate.Call(uintptr(unsafe.Pointer(&clsidOpen)), 0, 1, uintptr(unsafe.Pointer(&iidOpen)), uintptr(unsafe.Pointer(&dlg))); uint32(r) != 0 || dlg == nil {
		return "", fmt.Errorf("CoCreateInstance %#x", uint32(r))
	}
	defer dlg.call(fnRelease)
	var opt uint32
	dlg.call(fnGetOptions, uintptr(unsafe.Pointer(&opt)))
	if r := dlg.call(fnSetOptions, uintptr(opt|0x20|0x40)); r != 0 { // folders only, and only real ones
		return "", fmt.Errorf("SetOptions %#x", r)
	}
	if t, err := syscall.UTF16PtrFromString(title); err == nil {
		dlg.call(fnSetTitle, uintptr(unsafe.Pointer(t)))
		runtime.KeepAlive(t)
	}
	if s, err := syscall.UTF16PtrFromString(start); err == nil && start != "" {
		var it *comObj
		if r, _, _ := fromPath.Call(uintptr(unsafe.Pointer(s)), 0, uintptr(unsafe.Pointer(&iidItem)), uintptr(unsafe.Pointer(&it))); uint32(r) == 0 && it != nil {
			dlg.call(fnSetFolder, uintptr(unsafe.Pointer(it)))
			it.call(fnRelease)
		}
	}
	owner, _, _ := frontWin.Call() // the app's window, so that the dialog opens in front of it
	if r := dlg.call(fnShow, owner); r == cancelled {
		return "", nil
	} else if r != 0 {
		return "", fmt.Errorf("Show %#x", r)
	}
	var it *comObj
	if r := dlg.call(fnGetResult, uintptr(unsafe.Pointer(&it))); r != 0 || it == nil {
		return "", fmt.Errorf("GetResult %#x", r)
	}
	defer it.call(fnRelease)
	var p *uint16
	if r := it.call(fnItemPath, 0x80058000, uintptr(unsafe.Pointer(&p))); r != 0 || p == nil {
		return "", fmt.Errorf("GetDisplayName %#x", r)
	}
	defer coFree.Call(uintptr(unsafe.Pointer(p)))
	n := 0
	for l := unsafe.Slice(p, 1<<15); n < len(l) && l[n] != 0; {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n)), nil
}
