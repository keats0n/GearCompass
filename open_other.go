//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openWindow(url string) {
	c := "xdg-open"
	if runtime.GOOS == "darwin" {
		c = "open"
	}
	exec.Command(c, url).Start()
}

func registryWow() []string { return nil }
