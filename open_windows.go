package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func hidden(name string, a ...string) *exec.Cmd {
	c := exec.Command(name, a...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

// openWindow prefers Edge or Chrome in app mode: a plain window without tabs or address bar.
func openWindow(url, size string) {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		for _, p := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			exe := filepath.Join(root, p)
			if _, err := os.Stat(exe); root != "" && err == nil {
				if exec.Command(exe, "--app="+url, "--window-size="+size).Start() == nil {
					return
				}
			}
		}
	}
	hidden("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func registryWow() []string {
	var out []string
	for _, k := range []string{`HKLM\SOFTWARE\WOW6432Node\Blizzard Entertainment\World of Warcraft`, `HKLM\SOFTWARE\Blizzard Entertainment\World of Warcraft`} {
		b, err := hidden("reg", "query", k, "/v", "InstallPath").Output()
		if err != nil {
			continue
		}
		for _, l := range strings.Split(string(b), "\n") {
			if i := strings.Index(l, "REG_SZ"); i >= 0 {
				out = append(out, strings.TrimSpace(l[i+6:]))
			}
		}
	}
	return out
}
