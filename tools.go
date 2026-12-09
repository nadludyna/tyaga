package main

// Finding and auto-downloading the programs ТЯГА can't work without:
//   yt-dlp — the downloading itself;
//   ffmpeg — merging video and audio, converting, covers;
//   Deno   — yt-dlp uses it to run YouTube's JavaScript.
//
// First look in tyaga-data\bin next to the program, then in PATH. (yt-dlp: ТЯГА keeps its own
// unpacked build, which starts faster, and keeps it up to date: ytdlp_unpacked.go.) Whatever is
// missing gets downloaded into bin from the official GitHub release pages, on Windows and Linux
// alike. The Linux test stand (FAKE_YTDLP set) downloads nothing: its tools come from PATH.

import (
	"archive/tar"
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ulikunitz/xz"
)

type toolSet struct {
	ytdlp, ffmpeg, deno string

	mu     sync.Mutex
	status string // what's happening right now (for the page)
	err    string // what went wrong
	ok     bool   // everything is in place, downloads can start
}

var tools toolSet

func (t *toolSet) ready() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.ok
}

func (t *toolSet) setStatus(s string) {
	t.mu.Lock()
	t.status = s
	t.mu.Unlock()
	if s != "" {
		logf("%s", s)
	}
}

func (t *toolSet) state() (status, err string, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.status, t.err, t.ok
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// find looks for a program in bin, then in PATH.
func find(name string) string {
	local := filepath.Join(binDir, exeName(name))
	if fileExists(local) {
		return local
	}
	if p, err := exec.LookPath(name); err == nil {
		if abs, err := filepath.Abs(p); err == nil {
			return abs
		}
	}
	return ""
}

// asset is where to download a program for this system from.
// zipped: the archive contains the needed file (and maybe more), it's extracted by name.
// tarxz: the archive is a .tar.xz instead of a zip (ffmpeg's Linux builds).
// sums: the release's checksum file, to make sure the download is exactly what was published.
type asset struct {
	url    string
	zipped []string // which files to extract from the archive; empty means the download is the file itself
	tarxz  bool
	sums   string
}

// ownTools: whether ТЯГА downloads what's missing. Not on the Linux test stand (FAKE_YTDLP set):
// it runs against the fake yt-dlp and takes the rest from PATH, the same every run.
func ownTools() bool {
	return runtime.GOOS == "windows" || os.Getenv("FAKE_YTDLP") == ""
}

func ytdlpAsset() (asset, bool) {
	base := "https://github.com/yt-dlp/yt-dlp/releases/latest/download/"
	file := map[string]string{
		"windows/amd64": "yt-dlp.exe",
		"windows/arm64": "yt-dlp.exe",
		"linux/amd64":   "yt-dlp_linux",
		"linux/arm64":   "yt-dlp_linux_aarch64",
	}[runtime.GOOS+"/"+runtime.GOARCH]
	if file == "" || !ownTools() {
		return asset{}, false
	}
	return asset{url: base + file, sums: base + "SHA2-256SUMS"}, true
}

func denoAsset() (asset, bool) {
	base := "https://github.com/denoland/deno/releases/latest/download/"
	file := map[string]string{
		"windows/amd64": "deno-x86_64-pc-windows-msvc.zip",
		"windows/arm64": "deno-aarch64-pc-windows-msvc.zip",
		"linux/amd64":   "deno-x86_64-unknown-linux-gnu.zip",
		"linux/arm64":   "deno-aarch64-unknown-linux-gnu.zip",
	}[runtime.GOOS+"/"+runtime.GOARCH]
	if file == "" || !ownTools() {
		return asset{}, false
	}
	return asset{url: base + file, zipped: []string{exeName("deno")}, sums: base + file + ".sha256sum"}, true
}

func ffmpegAsset() (asset, bool) {
	base := "https://github.com/yt-dlp/FFmpeg-Builds/releases/download/latest/"
	sums := base + "checksums.sha256"
	if !ownTools() {
		return asset{}, false
	}
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return asset{url: base + "ffmpeg-master-latest-win64-gpl.zip", zipped: []string{"ffmpeg.exe", "ffprobe.exe"}, sums: sums}, true
	case "windows/arm64":
		return asset{url: base + "ffmpeg-master-latest-winarm64-gpl.zip", zipped: []string{"ffmpeg.exe", "ffprobe.exe"}, sums: sums}, true
	case "linux/amd64":
		return asset{url: base + "ffmpeg-master-latest-linux64-gpl.tar.xz", zipped: []string{"ffmpeg", "ffprobe"}, tarxz: true, sums: sums}, true
	case "linux/arm64":
		return asset{url: base + "ffmpeg-master-latest-linuxarm64-gpl.tar.xz", zipped: []string{"ffmpeg", "ffprobe"}, tarxz: true, sums: sums}, true
	}
	return asset{}, false
}

// toolEnv is the environment yt-dlp runs in: UTF-8 (non-Latin titles without mojibake), and
// every cache in tyaga-data: Deno's (DENO_DIR; yt-dlp runs Deno) and anything that goes by the
// usual cache folder (XDG_CACHE_HOME). yt-dlp's own is set with --cache-dir (cacheArgs).
func toolEnv() []string {
	return append(userEnviron(), "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1",
		"DENO_DIR="+filepath.Join(cacheDir, "deno"), "XDG_CACHE_HOME="+cacheDir)
}

// ownEnv holds what ТЯГА changed in its own environment for itself (gtkEnv) and the value each
// had before (nil: unset). Programs it starts get the user's values back (userEnviron): a file
// manager opened by ТЯГА must not keep its settings in tyaga-data.
var (
	ownEnvMu sync.Mutex
	ownEnv   = map[string]*string{}
)

func setOwnEnv(name, value string) {
	ownEnvMu.Lock()
	defer ownEnvMu.Unlock()
	if _, done := ownEnv[name]; !done {
		if old, ok := os.LookupEnv(name); ok {
			ownEnv[name] = &old
		} else {
			ownEnv[name] = nil
		}
	}
	os.Setenv(name, value)
}

// userEnviron is the environment for programs ТЯГА starts: its own, less what it set for itself.
func userEnviron() []string {
	ownEnvMu.Lock()
	defer ownEnvMu.Unlock()
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if _, own := ownEnv[name]; !own {
			env = append(env, kv)
		}
	}
	for name, old := range ownEnv {
		if old != nil {
			env = append(env, name+"="+*old)
		}
	}
	return env
}

// cacheArgs: yt-dlp's cache (what it worked out of YouTube's player code) in tyaga-data.
func cacheArgs() []string {
	if cacheDir == "" {
		return nil
	}
	return []string{"--cache-dir", filepath.Join(cacheDir, "yt-dlp")}
}

// installHint is what to tell the user if a program couldn't be obtained.
func installHint(name string) string {
	if !ownTools() {
		return "Put " + name + " into PATH." // the test stand
	}
	if runtime.GOOS == "linux" {
		return "Install " + name + " with your package manager, or put it into tyaga-data/bin next to the program."
	}
	return "Download " + name + " manually and put it into the bin folder next to the program."
}

// setupTools finds or downloads everything needed. Runs in the background while the page is already open.
func setupTools() {
	need := []struct {
		name  string
		dst   *string
		asset func() (asset, bool)
	}{
		{"yt-dlp", &tools.ytdlp, ytdlpAsset},
		{"ffmpeg", &tools.ffmpeg, ffmpegAsset},
		{"deno", &tools.deno, denoAsset},
	}
	var problems []string
	for _, n := range need {
		// yt-dlp: its own unpacked copy first (ytdlp_unpacked.go), the old way if that fails.
		if b, ok := ytdlpUnpacked(); n.name == "yt-dlp" && ok {
			p, err := setupUnpackedYtdlp(b)
			if err == nil {
				*n.dst = p
				continue
			}
			logf("yt-dlp: the unpacked build couldn't be set up (%v): the old way", err)
		}
		path := find(n.name)
		if path == "" {
			if a, ok := n.asset(); !ok {
				problems = append(problems, n.name+" not found. "+installHint(n.name))
			} else if err := download(n.name, a); err != nil {
				logf("Error downloading %s: %v", n.name, err)
				problems = append(problems, "Could not download "+n.name+". Check your internet and restart ТЯГА. "+installHint(n.name))
			} else {
				path = find(n.name)
			}
		}
		*n.dst = path
	}

	// A one-file yt-dlp of our own (the old way, when the unpacked one couldn't be had) is updated
	// on every start: YouTube changes things often, and an old yt-dlp stops working. A system one
	// (from PATH) is left alone; the unpacked one was brought up to date above.
	if tools.ytdlp == filepath.Join(binDir, exeName("yt-dlp")) {
		tools.setStatus("Checking for yt-dlp updates…")
		cmd := exec.Command(tools.ytdlp, append(cacheArgs(), "-U")...)
		cmd.Env = toolEnv()
		hideWindow(cmd)
		cmd.Run()
	}

	tools.mu.Lock()
	tools.status = ""
	tools.err = strings.Join(problems, "\n")
	tools.ok = tools.ytdlp != "" && tools.ffmpeg != "" // without Deno some videos won't download, but the rest works
	tools.mu.Unlock()
	if tools.err != "" {
		logf("%s", tools.err)
	}
	pump() // in case links were added during setup
}

// fetch downloads yt-dlp, ffmpeg and Deno. No overall time limit (ffmpeg is big and the
// internet may be slow), but a server that stops answering is given up on instead of leaving
// "Downloading…" on the page forever: no connection in 30 s, no answer in 30 s, or (see
// stallReader) nothing arriving for a minute.
var fetch = &http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	DialContext:           (&net.Dialer{Timeout: 30 * time.Second}).DialContext,
	TLSHandshakeTimeout:   30 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
}}

// stallReader fails a download when nothing has arrived for a while.
type stallReader struct {
	r     io.ReadCloser
	t     *time.Timer
	quiet time.Duration
}

func newStallReader(r io.ReadCloser, quiet time.Duration) *stallReader {
	// When it fires, closing the body makes the waiting Read return an error.
	return &stallReader{r: r, quiet: quiet, t: time.AfterFunc(quiet, func() { r.Close() })}
}

func (s *stallReader) Read(b []byte) (int, error) {
	n, err := s.r.Read(b)
	if n > 0 {
		s.t.Reset(s.quiet)
	}
	return n, err
}

// download downloads a program into bin.
func download(name string, a asset) error {
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(binDir, name+"-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	resp, err := fetch.Get(a.url)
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
	_, err = io.Copy(io.MultiWriter(tmp, hash), &progressReader{r: body, total: resp.ContentLength, name: name})
	tmp.Close()
	if err != nil {
		return err
	}
	if err := verify(a, hex.EncodeToString(hash.Sum(nil))); err != nil {
		return err
	}

	if a.tarxz {
		return untarFiles(tmp.Name(), a.zipped)
	}
	if len(a.zipped) == 0 {
		dst := filepath.Join(binDir, exeName(name))
		if err := os.Rename(tmp.Name(), dst); err != nil {
			return err
		}
		return os.Chmod(dst, 0o755)
	}
	return unzipFiles(tmp.Name(), a.zipped)
}

var sha256Re = regexp.MustCompile(`(?i)\b[0-9a-f]{64}\b`)

// verify compares the downloaded file's SHA-256 with the one the release publishes.
// The checksum file is either a list ("<hash>  <file>" per line) or a single hash
// (Deno's Windows files are PowerShell output with "Hash : …").
func verify(a asset, got string) error {
	if a.sums == "" {
		return nil
	}
	resp, err := fetch.Get(a.sums)
	if err != nil {
		return fmt.Errorf("could not get the checksum: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("could not get the checksum: server replied %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	want := expectedSum(string(body), path.Base(a.url))
	if want == "" {
		return errors.New("the checksum file doesn't mention " + path.Base(a.url))
	}
	if !strings.EqualFold(want, got) {
		return errors.New("the download is damaged or not the published file (checksum mismatch)")
	}
	return nil
}

// expectedSum finds the hash for file in a checksum file.
func expectedSum(text, file string) string {
	all := sha256Re.FindAllString(text, -1)
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && sha256Re.MatchString(fields[0]) && strings.TrimPrefix(fields[len(fields)-1], "*") == file {
			return fields[0]
		}
	}
	if len(all) == 1 { // a file with a single hash is for this one download
		return all[0]
	}
	return ""
}

// unzipFiles extracts the needed files from the archive (wherever they are inside) right into bin.
func unzipFiles(archive string, want []string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	found := 0
	for _, f := range zr.File {
		base := filepath.Base(f.Name)
		for _, w := range want {
			if base != w || f.FileInfo().IsDir() {
				continue
			}
			if err := extract(f, filepath.Join(binDir, w)); err != nil {
				return err
			}
			found++
		}
	}
	if found == 0 {
		return fmt.Errorf("the archive has no %s", strings.Join(want, ", "))
	}
	return nil
}

// untarFiles is unzipFiles for a .tar.xz: the needed files (by name, wherever they are inside) into bin.
func untarFiles(archive string, want []string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	// ffmpeg's builds are packed with a 256 MB dictionary, twice the reader's default.
	xr, err := xz.ReaderConfig{DictCap: 1 << 28}.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(xr)
	found := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		i := slices.Index(want, path.Base(h.Name))
		if h.Typeflag != tar.TypeReg || i < 0 {
			continue
		}
		// Named by the list, not by the archive: nothing in it chooses where a file goes.
		if err := writeExe(tr, filepath.Join(binDir, want[i])); err != nil {
			return err
		}
		found++
	}
	if found == 0 {
		return fmt.Errorf("the archive has no %s", strings.Join(want, ", "))
	}
	return nil
}

func extract(f *zip.File, dst string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	return writeExe(r, dst)
}

// writeExe writes a program (or a file next to it) out of an archive, runnable.
func writeExe(r io.Reader, dst string) error {
	w, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}

// progressReader shows on the page and in the console how much has been downloaded.
type progressReader struct {
	r           io.Reader
	total, done int64
	name        string
	lastPct     int64
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	mb := float64(p.done) / 1048576
	if p.total > 0 {
		pct := p.done * 100 / p.total
		if pct != p.lastPct {
			p.lastPct = pct
			tools.mu.Lock() // no console print for every percent
			tools.status = fmt.Sprintf("Downloading %s… %d%% (%.0f of %.0f MB)", p.name, pct, mb, float64(p.total)/1048576)
			tools.mu.Unlock()
		}
	}
	if err == io.EOF {
		logf("Downloaded %s (%.0f MB)", p.name, mb)
	}
	return n, err
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
