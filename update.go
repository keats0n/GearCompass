package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// repo is the GitHub project the updates come from. The release workflow sets it at build time.
var repo = ""

var githubBase = "https://github.com/"
var rawBase = "https://raw.githubusercontent.com/"

var repoRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

// cleanRepo accepts "name/project" or the address of the project page.
func cleanRepo(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "github.com/"); i >= 0 {
		s = s[i+len("github.com/"):]
	}
	p := strings.Split(strings.Trim(s, "/"), "/")
	if len(p) >= 2 {
		s = p[0] + "/" + strings.TrimSuffix(p[1], ".git")
	}
	if !repoRe.MatchString(s) {
		return ""
	}
	return s
}

// Release is latest.json, which the workflow puts next to every version.
type Release struct {
	Version string `json:"version"`
	Sha256  string `json:"sha256"`
	Notes   Name   `json:"notes"`
}

var versionRe = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(x), len(y)) {
		if atoi(x[i]) != atoi(y[i]) {
			return atoi(x[i]) > atoi(y[i])
		}
	}
	return false
}

func fetch(url string, limit int64) ([]byte, error) {
	c := &http.Client{Timeout: 5 * time.Minute}
	q, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", "GearCompass/"+version)
	r, err := c.Do(q)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("%s", r.Status)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = fmt.Errorf("file is too large")
	}
	return b, err
}

func latestRelease(repo string) (*Release, error) {
	b, err := fetch(githubBase+repo+"/releases/latest/download/latest.json", 1<<20)
	if err != nil {
		return nil, err
	}
	var r Release
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	if !versionRe.MatchString(r.Version) || len(r.Sha256) != 64 {
		return nil, fmt.Errorf("bad release")
	}
	return &r, nil
}

func ownExe() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	if q, err := filepath.EvalSymlinks(p); err == nil {
		p = q
	}
	return p, nil
}

// swapExe downloads the new version, checks it and puts it in the place of the running file.
// Windows does not let a running program be overwritten, but it does allow renaming it.
func swapExe(repo string, r *Release, exe string) error {
	b, err := fetch(githubBase+repo+"/releases/download/v"+r.Version+"/GearCompass.exe", 100<<20)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != strings.ToLower(r.Sha256) {
		return fmt.Errorf("checksum does not match")
	}
	disk.RLock()
	defer disk.RUnlock()
	next, old := exe+".new", exe+".old"
	if err := os.WriteFile(next, b, 0o755); err != nil {
		return err
	}
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		os.Remove(next)
		return err
	}
	if err := os.Rename(next, exe); err != nil {
		os.Rename(old, exe)
		os.Remove(next)
		return err
	}
	return nil
}

func (a *App) repo() string {
	if repo != "" {
		return repo
	}
	return a.cfg.Repo
}

// checkUpdate asks GitHub for a newer version. It only reports it; installing takes a click.
func (a *App) checkUpdate() {
	a.mu.Lock()
	rp := a.repo()
	a.mu.Unlock()
	if rp == "" {
		return
	}
	r, err := latestRelease(rp)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.updErr = ""
	if err != nil {
		a.updErr = err.Error()
	} else if newer(r.Version, version) {
		a.update = r
	} else {
		a.update = nil
	}
	a.notify("update")
}

// applyUpdate swaps the program and starts the new one, which takes over this port and the open window.
func (a *App) applyUpdate() {
	a.mu.Lock()
	r, rp, port, dir := a.update, a.repo(), a.port, a.dir
	if r == nil || a.updating {
		a.mu.Unlock()
		return
	}
	a.updating = true
	a.notify("update")
	a.mu.Unlock()
	exe, err := ownExe()
	if err == nil {
		err = swapExe(rp, r, exe)
	}
	a.mu.Lock()
	alone := a.alone()
	a.mu.Unlock()
	if err == nil && !alone { // with the window closed in the meantime the new version waits for the next start
		err = exec.Command(exe, "-takeover", "-port", port, "-dir", dir).Start()
	}
	if err != nil {
		a.mu.Lock()
		a.updating, a.updErr = false, err.Error()
		a.notify("update")
		a.mu.Unlock()
		return
	}
	quit()
}
