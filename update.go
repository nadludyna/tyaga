package main

// ТЯГА updates itself. A few seconds after it starts, and then every 6 hours, it asks GitHub for its
// latest release. A newer one is downloaded in the background into tyaga-data/update, checked
// against the SHA-256 GitHub lists for the file, and unpacked there. A desktop notification says
// so, and the window (next to the version) and the tray menu offer a restart into it (not while
// something downloads: that would stop it); if that isn't clicked, the new version goes in at
// the next start (applyUpdate). A build without a version (go run, the stand) never updates.

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// latestRelease: GitHub's answer about ТЯГА's latest release (a variable for the tests).
var latestRelease = "https://api.github.com/repos/nadludyna/tyaga/releases/latest"

// selfExe is this program's file, as it was at start (setSelfExe): once it's been moved aside,
// os.Executable names the moved one (on Linux it follows the file), and that would be started
// again instead of the new version.
var selfExe string

func setSelfExe() {
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		logf("Update: where is ТЯГА? %v", err)
		return
	}
	selfExe = exe
}

func updateDir() string { return filepath.Join(dataDir, "update") }

// updateExe is the new version's program, unpacked and waiting; updateTag names its version.
func updateExe() string { return filepath.Join(updateDir(), exeName("tyaga")) }
func updateTag() string { return filepath.Join(updateDir(), "version") }

// updateOld is where the replaced program goes: a running exe can be renamed on Windows, not
// deleted. It's deleted at the next start.
func updateOld() string { return filepath.Join(updateDir(), "old-"+exeName("tyaga")) }

var upd struct {
	sync.Mutex
	tag string // a newer version is unpacked and waiting
}

// updateReady is the version waiting for a restart, "" if none.
func updateReady() string {
	upd.Lock()
	defer upd.Unlock()
	return upd.tag
}

// semver reads "v2.7.5" as {2, 7, 5}.
func semver(v string) ([3]int, bool) {
	var n [3]int
	p := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(p) != 3 {
		return n, false
	}
	for i, s := range p {
		x, err := strconv.Atoi(s)
		if err != nil || x < 0 {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

// newer: version a is a later release than b. A version that isn't one (dev) is never newer,
// and nothing is newer than it.
func newer(a, b string) bool {
	x, ok1 := semver(a)
	y, ok2 := semver(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// updateArchive is the release file for this system, as the release workflow names it.
func updateArchive(tag string) string {
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	return "tyaga-" + tag + "-" + runtime.GOOS + "-" + runtime.GOARCH + ext
}

// keepUpdated checks for a new version 3 seconds after the start (once the window is up), then
// every 6 hours.
func keepUpdated() {
	if _, ok := semver(version); !ok {
		return
	}
	time.Sleep(3 * time.Second)
	for {
		if err := checkUpdate(); err != nil {
			logf("Update: %v", err)
		}
		time.Sleep(6 * time.Hour)
	}
}

// checkUpdate downloads the latest release if it's newer than this one and than what's waiting.
func checkUpdate() error {
	req, _ := http.NewRequest("GET", latestRelease, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "TYAGA (github.com/nadludyna/tyaga)")
	c := http.Client{Timeout: 15 * time.Second, Transport: fetch.Transport}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub replied %s", resp.Status)
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"` // "sha256:<hex>"
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return err
	}
	if !newer(rel.Tag, version) || (updateReady() != "" && !newer(rel.Tag, updateReady())) {
		return nil
	}
	name := updateArchive(rel.Tag)
	for _, a := range rel.Assets {
		if a.Name != name {
			continue
		}
		sum, ok := strings.CutPrefix(a.Digest, "sha256:")
		if !ok || len(sum) != 64 {
			return errors.New(name + " has no checksum on GitHub")
		}
		if err := stageUpdate(a.URL, sum, rel.Tag); err != nil {
			return err
		}
		upd.Lock()
		upd.tag = rel.Tag
		upd.Unlock()
		logf("Update: ТЯГА %s is ready, it goes in at the next start (or Update in the window or the tray menu)", rel.Tag)
		updateNotice(rel.Tag)
		return nil
	}
	return errors.New("the release " + rel.Tag + " has no " + name)
}

// stageUpdate downloads the archive, checks it and unpacks its program into tyaga-data/update.
func stageUpdate(url, sum, tag string) error {
	if err := os.MkdirAll(updateDir(), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(updateDir(), "download-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	resp, err := fetch.Get(url)
	if err != nil {
		tmp.Close()
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return fmt.Errorf("server replied %s", resp.Status)
	}
	hash := sha256.New()
	body := newStallReader(resp.Body, time.Minute)
	defer body.t.Stop()
	_, err = io.Copy(io.MultiWriter(tmp, hash), body)
	tmp.Close()
	if err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), sum) {
		return errors.New("the download is damaged or not the published file (checksum mismatch)")
	}
	part := updateExe() + ".part"
	defer os.Remove(part)
	if err := unpackProgram(tmp.Name(), exeName("tyaga"), part); err != nil {
		return err
	}
	os.Remove(updateTag()) // no version file for a moment: never a version next to another's program
	if err := os.Rename(part, updateExe()); err != nil {
		return err
	}
	return os.WriteFile(updateTag(), []byte(tag), 0o644)
}

// unpackProgram writes the file named name (wherever it is in the .zip or .tar.gz) to dst.
func unpackProgram(archive, name, dst string) error {
	if strings.HasSuffix(updateArchive("v"), ".zip") {
		zr, err := zip.OpenReader(archive)
		if err != nil {
			return err
		}
		defer zr.Close()
		for _, f := range zr.File {
			if path.Base(f.Name) == name && !f.FileInfo().IsDir() {
				return extract(f, dst)
			}
		}
		return errors.New("the archive has no " + name)
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return errors.New("the archive has no " + name)
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg && path.Base(h.Name) == name {
			return writeExe(tr, dst)
		}
	}
}

// waitingUpdate is the version unpacked in tyaga-data/update, if it's newer than this one. An
// older or broken one (the person put a newer ТЯГА in place by hand) is cleared away.
func waitingUpdate() string {
	b, err := os.ReadFile(updateTag())
	tag := strings.TrimSpace(string(b))
	if err == nil && newer(tag, version) && fileExists(updateExe()) {
		return tag
	}
	if err == nil || fileExists(updateExe()) {
		os.Remove(updateTag())
		os.Remove(updateExe())
	}
	return ""
}

// applyUpdate puts the waiting version in place of this program. It says whether it did: then
// the caller starts the new one. At start, before anything else: nothing of this version runs yet.
func applyUpdate() bool {
	os.Remove(updateOld()) // the one replaced last time
	tag := waitingUpdate()
	if tag == "" {
		return false
	}
	exe := selfExe
	if exe == "" {
		return false
	}
	if err := os.Rename(exe, updateOld()); err != nil {
		logf("Update: couldn't move ТЯГА %s aside: %v", version, err)
		return false
	}
	if err := os.Rename(updateExe(), exe); err != nil {
		os.Rename(updateOld(), exe)
		logf("Update: couldn't put ТЯГА %s in place: %v", tag, err)
		return false
	}
	os.Remove(updateTag())
	upd.Lock()
	upd.tag = ""
	upd.Unlock()
	return true
}

// startAgain starts this program anew (the new version, after applyUpdate) with the same
// arguments; with after, it waits for this one to quit first (restartToUpdate).
func startAgain(after bool) error {
	if selfExe == "" {
		return errors.New("where ТЯГА is isn't known")
	}
	args := os.Args[1:]
	if after {
		args = append([]string{"-after", strconv.Itoa(os.Getpid())}, args...)
	}
	cmd := exec.Command(selfExe, args...) // (not hideWindow: on Windows that would hide its window)
	cmd.Env = userEnviron()
	return cmd.Start()
}

// waitGone waits until process pid has quit (10 s at most): the restarted ТЯГА needs the old
// one's port (the page's address, which its settings belong to) and, on Windows, its single
// instance.
func waitGone(pid int) {
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	end := time.Now().Add(10 * time.Second)
	if runtime.GOOS == "windows" { // FindProcess opened it: Wait waits for any process there
		done := make(chan struct{})
		go func() { p.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(time.Until(end)):
		}
		return
	}
	for time.Now().Before(end) && p.Signal(syscall.Signal(0)) == nil {
		time.Sleep(50 * time.Millisecond)
	}
}

// updateNotice says in a desktop notification that a new version is ready: the window and the
// tray menu show it only to someone who looks there, and ТЯГА lives in the tray for weeks.
func updateNotice(tag string) {
	mu.Lock()
	ru := lastLang == "ru"
	mu.Unlock()
	if ru {
		desktopNotice("Вышла ТЯГА "+tag, "Обнови кнопкой в окне, или она обновится при следующем запуске.")
	} else {
		desktopNotice("ТЯГА "+tag+" is out", "Update with the button in the window, or it goes in at the next start.")
	}
}

// restartToUpdate: "Update to vX" in the window or the tray. The new version goes in place, everything
// stops as on Quit, and the new version starts. (Nothing waiting any more: a second launch of
// ТЯГА put it in place already, so this restart just starts it.)
func restartToUpdate() {
	if updateReady() == "" || downloading() > 0 {
		return
	}
	if !applyUpdate() && waitingUpdate() != "" {
		return // it couldn't be put in place (the log says why): ТЯГА goes on as it is
	}
	// Started first (it waits for this one to quit): if it can't start, ТЯГА doesn't quit either.
	if err := startAgain(true); err != nil {
		logf("Update: couldn't start the new version: %v", err)
		return
	}
	logf("Update: restarting")
	stopAll()
	exitApp()
}
