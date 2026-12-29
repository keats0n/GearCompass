//go:build !windows

package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func openWindow(url, _ string) {
	c := "xdg-open"
	if runtime.GOOS == "darwin" {
		c = "open"
	}
	exec.Command(c, url).Start()
}

func registryWow() []string { return nil }

func pickFolder(title, start string) (string, error) {
	for _, c := range [][]string{{"osascript", "-e", `POSIX path of (choose folder)`}, {"zenity", "--file-selection", "--directory", "--title=" + title}, {"kdialog", "--getexistingdirectory", start}} {
		if _, err := exec.LookPath(c[0]); err == nil {
			b, _ := exec.Command(c[0], c[1:]...).Output()
			return strings.TrimSpace(string(b)), nil
		}
	}
	return "", fmt.Errorf("nodialog")
}
