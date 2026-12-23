package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/ulikunitz/xz"
)

// Getting the tools, from releases on this computer: a first start, and everything that can go wrong.

// fakeGitHub has the releases of yt-dlp, ffmpeg and Deno for this system, tiny, and is YouTube too.
type fakeGitHub struct {
	url     string
	mu      sync.Mutex
	files   map[string][]byte                                       // by path
	gets    map[string]int                                          // how often each was asked for
	instead func(w http.ResponseWriter, r *http.Request) (did bool) // answers in its place
}

func (g *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	g.gets[r.URL.Path]++
	body, ok := g.files[r.URL.Path]
	instead := g.instead
	g.mu.Unlock()
	switch {
	case instead != nil && instead(w, r):
	case ok:
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.Write(body)
	case r.URL.Path != "/youtube":
		http.NotFound(w, r)
	}
}

// serve puts a file in the place of what's there; served is what's there.
func (g *fakeGitHub) serve(path string, body []byte) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.files[path] = body
}

func (g *fakeGitHub) served(path string) []byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.files[path]
}

func (g *fakeGitHub) asked(path string) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.gets[path]
}

func (g *fakeGitHub) answer(f func(w http.ResponseWriter, r *http.Request) bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.instead = f
}

// Where this system's archives are.
func ffmpegPath() string {
	a, _ := ffmpegAsset()
	return strings.TrimPrefix(a.url, strings.TrimSuffix(ffmpegRelease, "/ffmpeg/"))
}
func denoPath() string {
	a, _ := denoAsset()
	return strings.TrimPrefix(a.url, strings.TrimSuffix(denoRelease, "/deno/"))
}
func ytdlpPath() string { b, _ := ytdlpUnpacked(); return "/yt-dlp/" + b.zip }

// release publishes an archive with these files (name, body, name, body…) and its checksum.
func (g *fakeGitHub) release(path string, files ...string) {
	archive := packFiles(strings.HasSuffix(path, ".tar.xz"), files...)
	g.serve(path, archive)
	sums := map[string]string{"/yt-dlp": "/yt-dlp/SHA2-256SUMS", "/ffmpeg": "/ffmpeg/checksums.sha256", "/deno": path + ".sha256sum"}
	g.serve(sums[filepath.Dir(path)], sumLine(path, archive))
}

func sumLine(path string, body []byte) []byte {
	h := sha256.Sum256(body)
	return []byte(hex.EncodeToString(h[:]) + "  " + filepath.Base(path) + "\n")
}

func (g *fakeGitHub) releaseYtdlp(body string) {
	b, _ := ytdlpUnpacked()
	g.release(ytdlpPath(), "_internal/", "", "_internal/part", "part of "+body, b.exe, body)
}

func packFiles(tarxz bool, files ...string) []byte {
	var buf bytes.Buffer
	if !tarxz {
		zw := zip.NewWriter(&buf)
		for i := 0; i < len(files); i += 2 {
			w, _ := zw.Create(files[i])
			w.Write([]byte(files[i+1]))
		}
		zw.Close()
		return buf.Bytes()
	}
	xw, _ := xz.NewWriter(&buf)
	tw := tar.NewWriter(xw)
	for i := 0; i < len(files); i += 2 {
		tw.WriteHeader(&tar.Header{Name: files[i], Mode: 0o755, Size: int64(len(files[i+1])), Typeflag: tar.TypeReg})
		tw.Write([]byte(files[i+1]))
	}
	tw.Close()
	xw.Close()
	return buf.Bytes()
}

// program is one that works: it says this version. What follows makes it bigger.
func program(version, more string) string {
	return "#!/bin/sh\necho " + version + "\nexit 0\n" + more
}

// noise is n bytes that are hard to unpack (what can't be packed at all xz only copies): the page
// must have something to see.
func noise(n int) string {
	r := rand.New(rand.NewPCG(uint64(n), 0)) // (another for each size: xz would find the repetition)
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32() & 63)
	}
	return string(b)
}

// setupSandbox gives the test an empty bin, nothing in PATH (what ТЯГА starts still has the real one)
// and releases of all three tools.
func setupSandbox(t *testing.T) *fakeGitHub {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in programs are shell scripts")
	}
	t.Setenv("FAKE_YTDLP", "")
	t.Setenv("PATH", os.Getenv("PATH")) // (so that it comes back)
	setOwnEnv("PATH", t.TempDir())
	savedData, savedBin, savedFfmpeg, savedDeno, savedYtdlp, savedHome := dataDir, binDir, ffmpegRelease, denoRelease, ytdlpRelease, youtubeHome
	savedSoon, savedQuiet, savedNewAt, savedAskedAt := setupSoon, setupQuiet, ytdlpNewAt.Load(), ytdlpAskedAt.Load()
	savedTools, savedOK := [3]string{tools.ytdlp, tools.ffmpeg, tools.deno}, tools.ok
	t.Cleanup(func() {
		// Until nothing goes on behind the test's back.
		ytdlpInstall.Lock()
		ytdlpInstall.Unlock()
		for end := time.Now().Add(3 * time.Second); ytdlpWaits.Load() && time.Now().Before(end); {
			time.Sleep(time.Millisecond)
		}
		dataDir, binDir, ffmpegRelease, denoRelease, ytdlpRelease, youtubeHome = savedData, savedBin, savedFfmpeg, savedDeno, savedYtdlp, savedHome
		setupSoon, setupQuiet = savedSoon, savedQuiet
		ownEnvMu.Lock()
		delete(ownEnv, "PATH")
		ownEnvMu.Unlock()
		ytdlpNewAt.Store(savedNewAt)
		ytdlpAskedAt.Store(savedAskedAt)
		tools.mu.Lock()
		defer tools.mu.Unlock()
		tools.ytdlp, tools.ffmpeg, tools.deno, tools.ok = savedTools[0], savedTools[1], savedTools[2], savedOK
		tools.was, tools.busy, tools.err, tools.again, tools.parts, tools.pct, tools.lost, tools.denoLost = false, false, "", false, nil, -1, 0, false
		select {
		case <-setupAgain:
		default:
		}
	})
	dataDir = filepath.Join(t.TempDir(), "tyaga-data")
	binDir = filepath.Join(dataDir, "bin")
	tools.ytdlp, tools.ffmpeg, tools.deno, tools.ok = "", "", "", false
	ytdlpNewAt.Store(0)

	g := &fakeGitHub{files: map[string][]byte{}, gets: map[string]int{}}
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	g.url = srv.URL
	ffmpegRelease, denoRelease, ytdlpRelease, youtubeHome = g.url+"/ffmpeg/", g.url+"/deno/", g.url+"/yt-dlp/", g.url+"/youtube"
	g.releaseYtdlp(program("2026.12.12", ""))
	g.release(ffmpegPath(), "ffmpeg-master/LICENSE.txt", "GPL", "ffmpeg-master/bin/ffmpeg", program("ffmpeg", ""),
		"ffmpeg-master/bin/ffplay", "ffplay", "ffmpeg-master/bin/ffprobe", program("ffprobe", ""))
	g.release(denoPath(), "deno", program("deno", ""))
	return g
}

// gate is what a server's answer waits for, until open: at the latest when the test ends, for the
// server is closed then, and that waits for its answers.
func gate(t *testing.T) (wait <-chan struct{}, open func()) {
	c := make(chan struct{})
	open = sync.OnceFunc(func() { close(c) })
	t.Cleanup(open)
	return c, open
}

// inBinNow lists what's in bin, with the folder of yt-dlp as one name.
func inBinNow() []string {
	var out []string
	es, _ := os.ReadDir(binDir)
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

// works: the program at p runs and says this.
func works(t *testing.T, p, says string) {
	t.Helper()
	if out, err := tryTool(p); err != nil || out != says {
		t.Errorf("%s says %q (%v), want %q", p, out, err, says)
	}
}

// The first start: yt-dlp and ffmpeg are fetched at the same time, the page's percentages go from 0
// to 100 and never back, the downloading's and then the unpacking's, and at the end everything is in
// its place and nothing else is left. The next start asks nobody.
func TestFirstStart(t *testing.T) {
	g := setupSandbox(t)
	g.releaseYtdlp(program("2026.12.12", noise(300_000)))
	g.release(ffmpegPath(), "f/bin/ffmpeg", program("ffmpeg", noise(700_000)), "f/bin/ffprobe", program("ffprobe", noise(400_000)))
	g.answer(func(w http.ResponseWriter, r *http.Request) bool { // in pieces, as from the internet
		body := g.served(r.URL.Path)
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		for ; len(body) > 0; time.Sleep(time.Millisecond) {
			n := min(len(body), 50_000)
			w.Write(body[:n])
			w.(http.Flusher).Flush()
			body = body[n:]
		}
		return true
	})

	stop, done := make(chan bool), make(chan bool)
	pcts, unpacks := map[int]bool{}, map[int]bool{}
	go func() {
		defer close(done)
		pct, unpack := -1, 0
		for {
			select {
			case <-stop:
				return
			case <-time.After(200 * time.Microsecond):
			}
			s, problem, ok := tools.state()
			if problem != "" || s.Retry || !s.First && !ok {
				t.Errorf("while it goes: %+v, %q", s, problem)
			}
			if s.Pct < pct || pct == 100 && s.Unpack < unpack && s.Unpack > 0 {
				t.Errorf("back from %d %% and %d %% to %d and %d", pct, unpack, s.Pct, s.Unpack)
			}
			pct, unpack = s.Pct, s.Unpack
			pcts[pct] = true
			if pct == 100 && s.Busy {
				unpacks[unpack] = true
				if s.Got != s.Size || s.Size < 1_000_000 {
					t.Errorf("downloaded: %d of %d bytes", s.Got, s.Size)
				}
			}
		}
	}()
	if err := getTools(); err != nil {
		t.Fatal(err)
	}
	stop <- true
	<-done
	if len(pcts) < 10 || !pcts[100] || len(unpacks) < 5 {
		t.Errorf("the page saw %d percentages of the downloading and %d of the unpacking", len(pcts), len(unpacks))
	}
	if s, problem, ok := tools.state(); !ok || s.Busy || s.Unpack != 0 || problem != "" {
		t.Errorf("at the end: %+v, %q, ready %v", s, problem, ok)
	}
	b, _ := ytdlpUnpacked()
	if want := []string{"ffmpeg", "ffmpeg.files", "ffprobe", "yt-dlp"}; !slices.Equal(inBinNow(), want) {
		t.Errorf("bin has %q, want %q", inBinNow(), want)
	}
	if tools.ytdlp != filepath.Join(binDir, "yt-dlp", b.exe) || tools.ffmpeg != filepath.Join(binDir, "ffmpeg") {
		t.Errorf("the tools are %q and %q", tools.ytdlp, tools.ffmpeg)
	}
	works(t, tools.ytdlp, "2026.12.12")
	works(t, tools.ffmpeg, "ffmpeg")
	works(t, filepath.Join(binDir, "ffprobe"), "ffprobe")

	g.mu.Lock()
	clear(g.gets)
	g.mu.Unlock()
	tools.ytdlp, tools.ffmpeg, tools.ok = "", "", false
	if err := getTools(); err != nil || !tools.ready() || len(g.gets) != 0 {
		t.Errorf("the next start: %v, asked for %v", err, g.gets)
	}
}

// Whatever goes wrong with a download, nothing half-made gets a tool's name, the page is told what it
// is in one sentence, and the next go gets only what's still missing.
func TestSetupFails(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(g *fakeGitHub)
		says  string
	}{
		{"cut off", func(g *fakeGitHub) {
			g.answer(func(w http.ResponseWriter, r *http.Request) bool {
				if r.URL.Path != ffmpegPath() {
					return false
				}
				body := g.served(ffmpegPath())
				w.Header().Set("Content-Length", strconv.Itoa(len(body)))
				w.Write(body[:len(body)/2])
				w.(http.Flusher).Flush()
				panic(http.ErrAbortHandler)
			})
		}, setupNoGitHub},
		{"GitHub is closed", func(g *fakeGitHub) {
			g.answer(func(w http.ResponseWriter, r *http.Request) bool {
				if strings.HasPrefix(r.URL.Path, "/ffmpeg/") {
					panic(http.ErrAbortHandler)
				}
				return false
			})
		}, setupNoGitHub},
		{"no internet", func(g *fakeGitHub) {
			g.answer(func(w http.ResponseWriter, r *http.Request) bool {
				if strings.HasPrefix(r.URL.Path, "/ffmpeg/") || r.URL.Path == "/youtube" {
					panic(http.ErrAbortHandler)
				}
				return false
			})
		}, setupOffline},
		{"not the published file", func(g *fakeGitHub) {
			g.serve("/ffmpeg/checksums.sha256", []byte(strings.Repeat("0", 64)+"  "+filepath.Base(ffmpegPath())+"\n"))
		}, setupDamaged},
		{"an archive that ends too soon", func(g *fakeGitHub) {
			body := g.served(ffmpegPath())
			body = body[:len(body)-len(body)/3]
			g.serve(ffmpegPath(), body)
			g.serve("/ffmpeg/checksums.sha256", sumLine(ffmpegPath(), body))
		}, setupDamaged},
		{"an archive without ffprobe", func(g *fakeGitHub) {
			g.release(ffmpegPath(), "f/bin/ffmpeg", program("ffmpeg", ""))
		}, setupDamaged},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := setupSandbox(t)
			good := maps.Clone(g.files)
			c.spoil(g)
			if err := getTools(); err == nil {
				t.Fatal("it went well")
			}
			s, problem, ok := tools.state()
			if problem != c.says || ok || s.Busy || !s.Retry || !s.First {
				t.Errorf("the page hears %q and %+v, ready %v; want %q", problem, s, ok, c.says)
			}
			if got := inBinNow(); !slices.Equal(got, []string{"yt-dlp"}) {
				t.Errorf("bin has %q, want yt-dlp alone", got)
			}
			g.answer(nil)
			for p, b := range good {
				g.serve(p, b)
			}
			if err := getTools(); err != nil || !tools.ready() {
				t.Errorf("the next go: %v", err)
			}
			if n := g.asked(ytdlpPath()); n != 1 {
				t.Errorf("yt-dlp was here after the first go, and was downloaded %d times", n)
			}
			if _, problem, _ := tools.state(); problem != "" {
				t.Errorf("it's all there, and the page says %q", problem)
			}
		})
	}
}

// The same for both kinds of archive (above it's the one this system gets; on Windows ffmpeg comes as
// a .zip): one that's damaged inside, or has only ffmpeg, leaves nothing in bin, and is called damaged.
func TestHalfUnpacked(t *testing.T) {
	ffmpeg, ffprobe := noise(1<<18), noise(1<<18+1)
	for kind, tarxz := range map[string]bool{"zip": false, "tar.xz": true} {
		whole := packFiles(tarxz, "f/bin/ffmpeg", ffmpeg, "f/bin/ffprobe", ffprobe)
		damaged := func(at int) []byte {
			b := bytes.Clone(whole)
			if tarxz { // read from the start, so it can end too soon; what a .zip has in it is at its end
				return b[:at]
			}
			for i := range 1000 {
				b[at+i] ^= 0xff
			}
			return b
		}
		for what, first := range map[string][]byte{
			"damaged in ffmpeg": damaged(len(whole) / 4), "damaged in ffprobe": damaged(len(whole) * 3 / 4),
			"no ffprobe in it": packFiles(tarxz, "f/bin/ffmpeg", ffmpeg),
		} {
			t.Run(kind+", "+what, func(t *testing.T) {
				g := setupSandbox(t)
				p := ffmpegPack
				p.asset = func() (asset, bool) {
					return asset{url: g.url + "/builds/ffmpeg", tarxz: tarxz, sums: g.url + "/builds/sums"}, true
				}
				get := func(archive []byte) error {
					g.serve("/builds/ffmpeg", archive)
					g.serve("/builds/sums", sumLine("ffmpeg", archive))
					return p.get(context.Background())
				}
				if err := get(first); err == nil || setupProblem("ffmpeg", err) != setupDamaged || len(inBinNow()) > 0 {
					t.Errorf("the first go: %v, bin has %q", err, inBinNow())
				}
				if err := get(whole); err != nil {
					t.Errorf("the next go: %v", err)
				}
				for name, want := range map[string]string{"ffmpeg": ffmpeg, "ffprobe": ffprobe} {
					if b, _ := os.ReadFile(binFile(name)); string(b) != want {
						t.Errorf("%s has %d bytes of %d, or other ones", name, len(b), len(want))
					}
				}
			})
		}
	}
}

// What the errors of files and downloads mean to a person.
func TestSetupProblem(t *testing.T) {
	setupSandbox(t)
	file := func(e error) error { return &fs.PathError{Op: "write", Path: "/somewhere/bin/ffmpeg.new", Err: e} }
	for _, c := range []struct {
		err  error
		says string
	}{
		{file(syscall.ENOSPC), setupFull},
		{file(syscall.EDQUOT), setupFull},
		{file(syscall.EACCES), setupNoWrite},
		{file(syscall.EROFS), setupNoWrite},
		{&os.LinkError{Op: "rename", Old: "a", New: "b", Err: syscall.EPERM}, setupNoWrite},
		{&os.LinkError{Op: "rename", Old: "a", New: "b", Err: syscall.ENOENT}, setupEaten},
		{errEaten, setupEaten},
		{errors.New("xz: checksum error"), setupDamaged},
		{errLost{&os.SyscallError{Syscall: "connect", Err: syscall.EACCES}}, setupNoGitHub}, // the internet's, not the folder's
		{errNoBuild, "There's no ready-made ffmpeg for this computer. Install it, and ТЯГА will find it."},
	} {
		if got := setupProblem("ffmpeg", c.err); got != c.says {
			t.Errorf("%v: %q, want %q", c.err, got, c.says)
		}
	}
}

// Behind a proxy that takes connections and says nothing, or a filter that lets nothing through, the
// page says so soon, long before the connection is given up on. Try again drops it for a new one.
func TestSetupSilent(t *testing.T) {
	g := setupSandbox(t)
	setupQuiet = 150 * time.Millisecond
	var youtube atomic.Bool
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/youtube" {
			if !youtube.Load() {
				panic(http.ErrAbortHandler)
			}
			return false
		}
		<-r.Context().Done()
		return true
	})
	for _, says := range []string{setupOffline, setupNoGitHub} {
		youtube.Store(says == setupNoGitHub)
		over := make(chan error, 1)
		go func() { over <- getTools() }()
		for end := time.Now().Add(3 * time.Second); ; time.Sleep(time.Millisecond) {
			s, problem, _ := tools.state()
			if problem != "" {
				if problem != says || s.Busy || !s.Retry {
					t.Errorf("the page hears %q and %+v, want %q", problem, s, says)
				}
				break
			}
			if time.Now().After(end) {
				t.Fatalf("nothing is said: %+v", s)
			}
		}
		select {
		case <-over:
			t.Error("the connection was given up on")
		case <-time.After(50 * time.Millisecond):
		}
		retrySetup()
		if s, problem, _ := tools.state(); problem != "" || !s.Busy {
			t.Errorf("right after Try again: %+v, %q", s, problem)
		}
		select {
		case err := <-over:
			if err == nil || <-setupAgain != struct{}{} {
				t.Errorf("broken off for another go: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("Try again didn't break it off")
		}
		if s, problem, _ := tools.state(); problem != "" || !s.Busy {
			t.Errorf("between the two goes: %+v, %q", s, problem)
		}
	}
	g.answer(nil)
	if err := getTools(); err != nil || !tools.ready() {
		t.Errorf("the go after that: %v", err)
	}
}

// A download that's slow but alive isn't cut off, and one that comes after all takes the problem off
// the page.
func TestSetupSlow(t *testing.T) {
	g := setupSandbox(t)
	setupQuiet = 150 * time.Millisecond
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != ffmpegPath() {
			return false
		}
		body := g.served(ffmpegPath())
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		time.Sleep(300 * time.Millisecond)
		for part := len(body)/5 + 1; len(body) > 0; time.Sleep(50 * time.Millisecond) {
			n := min(len(body), part)
			w.Write(body[:n])
			w.(http.Flusher).Flush()
			body = body[n:]
		}
		return true
	})
	over := make(chan error, 1)
	go func() { over <- getTools() }()
	var said []string // what the page shows, one after the other
	for going := true; going; {
		select {
		case err := <-over:
			if err != nil {
				t.Fatal(err)
			}
			going = false
		case <-time.After(time.Millisecond):
		}
		s, now, ok := tools.state()
		if ok {
			now = "ready"
		} else if s.Busy {
			now = "busy"
		}
		if len(said) == 0 || said[len(said)-1] != now {
			said = append(said, now)
		}
	}
	// (A slow computer can be silent once more in between.)
	left := said
	for _, want := range []string{"busy", setupNoGitHub, "busy", "ready"} {
		i := slices.Index(left, want)
		if i < 0 {
			t.Fatalf("the page showed %q, and not %q when it should", said, want)
		}
		left = left[i+1:]
	}
	if n := g.asked(ffmpegPath()); n != 1 {
		t.Errorf("it was cut off: %d downloads", n)
	}
}

// An older ТЯГА could leave half of ffmpeg behind, and called itself ready. It has no list of its
// tools either: they're run, once, and what doesn't work is downloaded again.
func TestToolsOfBefore(t *testing.T) {
	half := "\x7fELF\x02\x01\x01" + strings.Repeat("\x00", 3000)
	ran := func(what string) string { return "#!/bin/sh\necho x >> \"$0.ran\"\necho " + what + "\n" }
	for _, c := range []struct {
		name            string
		ffmpeg, ffprobe string // "" = not there
		again           bool   // it's downloaded again
	}{
		{"half of ffmpeg", half, ran("ffprobe"), true},
		{"half of ffprobe", ran("ffmpeg"), half, true},
		{"no ffprobe", ran("ffmpeg"), "", true},
		{"both work", ran("ffmpeg"), ran("ffprobe"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := setupSandbox(t)
			os.MkdirAll(binDir, 0o755)
			for name, body := range map[string]string{"ffmpeg": c.ffmpeg, "ffprobe": c.ffprobe} {
				if body != "" {
					os.WriteFile(filepath.Join(binDir, name), []byte(body), 0o755)
				}
			}
			for start := range 2 {
				tools.ffmpeg, tools.ok = "", false
				if err := getTools(); err != nil || !tools.ready() {
					t.Fatalf("start %d: %v", start+1, err)
				}
			}
			if again := g.asked(ffmpegPath()); again == 1 != c.again || again > 1 {
				t.Errorf("ffmpeg was downloaded %d times", again)
			}
			works(t, tools.ffmpeg, "ffmpeg")
			works(t, filepath.Join(binDir, "ffprobe"), "ffprobe")
			if runs, _ := os.ReadFile(filepath.Join(binDir, "ffmpeg.ran")); !c.again && string(runs) != "x\nx\n" { // (works ran it as well)
				t.Errorf("ffmpeg was run %d times to see that it works, want once", len(runs)/2-1)
			}
		})
	}
}

// ffmpeg from PATH is used only with a working ffprobe next to it.
func TestToolsInPath(t *testing.T) {
	for _, c := range []struct {
		name, ffprobe string
		elsewhere     bool // ffprobe is in another folder
		want          string
	}{
		{"both", program("ffprobe", ""), false, "path"},
		{"no ffprobe", "", false, "bin"},
		{"ffprobe doesn't run", "#!/bin/sh\nexit 127\n", false, "bin"},
		{"in two folders", program("ffprobe", ""), true, "bin"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := setupSandbox(t)
			dir, other := t.TempDir(), t.TempDir()
			setOwnEnv("PATH", strings.Join([]string{"", "relative", dir, other}, string(filepath.ListSeparator)))
			os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(program("ffmpeg", "")), 0o755)
			if c.elsewhere {
				os.WriteFile(filepath.Join(other, "ffprobe"), []byte(c.ffprobe), 0o755)
			} else if c.ffprobe != "" {
				os.WriteFile(filepath.Join(dir, "ffprobe"), []byte(c.ffprobe), 0o755)
			}
			if err := getTools(); err != nil {
				t.Fatal(err)
			}
			want := filepath.Join(dir, "ffmpeg")
			if c.want == "bin" {
				want = filepath.Join(binDir, "ffmpeg")
			}
			if tools.ffmpeg != want || (g.asked(ffmpegPath()) > 0) != (c.want == "bin") {
				t.Errorf("ffmpeg is %s (downloaded %d times), want %s", tools.ffmpeg, g.asked(ffmpegPath()), want)
			}
		})
	}
}

// An antivirus takes ffprobe away while ТЯГА runs: downloads wait, and it's fetched again at once.
// When it goes a second time, that's said instead of downloading 200 MB over and over. It coming
// back is enough, and so is Try again.
func TestToolGone(t *testing.T) {
	g := setupSandbox(t)
	if err := getTools(); err != nil {
		t.Fatal(err)
	}
	probe := filepath.Join(binDir, "ffprobe")
	take := func() {
		t.Helper()
		os.Remove(probe)
		if tools.ready() {
			t.Error("ffprobe is gone, and ТЯГА is ready")
		}
		select {
		case <-setupAgain:
		default:
			t.Error("nobody is told to get it again")
		}
	}
	take()
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		if tools.ffmpeg != binFile("ffmpeg") {
			t.Errorf("only ffprobe is gone, and ffmpeg is %q: what needs it now fails", tools.ffmpeg)
		}
		return false
	})
	if err := getTools(); err != nil || !tools.ready() || g.asked(ffmpegPath()) != 2 {
		t.Fatalf("not fetched again: %v, %d downloads", err, g.asked(ffmpegPath()))
	}
	g.answer(nil)
	take()
	if s, _, _ := tools.state(); s.First {
		t.Error("it had worked already: that's no first start")
	}
	for range 2 {
		if err := getTools(); !errors.Is(err, errEaten) {
			t.Errorf("the second time: %v", err)
		}
	}
	if s, problem, _ := tools.state(); problem != setupEaten || !s.Retry || g.asked(ffmpegPath()) != 2 {
		t.Errorf("the page hears %q and %+v, after %d downloads", problem, s, g.asked(ffmpegPath()))
	}
	os.WriteFile(probe, []byte(program("ffprobe", "")), 0o755) // out of quarantine
	if err := getTools(); err != nil || !tools.ready() || g.asked(ffmpegPath()) != 2 {
		t.Errorf("it's back: %v, %d downloads", err, g.asked(ffmpegPath()))
	}
	take()
	getTools()
	retrySetup()
	if err := getTools(); err != nil || !tools.ready() || g.asked(ffmpegPath()) != 3 {
		t.Errorf("after Try again: %v, %d downloads", err, g.asked(ffmpegPath()))
	}
}

// Deno is taken away while ТЯГА runs: nothing waits for it, and it's fetched again. Once: an antivirus
// that took it twice would take it every time.
func TestDenoGone(t *testing.T) {
	g := setupSandbox(t)
	if err := getTools(); err != nil {
		t.Fatal(err)
	}
	denoPack.keep()
	for _, want := range []int{2, 2} {
		os.Remove(binFile("deno"))
		if !tools.ready() || !tools.ready() {
			t.Error("without Deno ТЯГА isn't ready")
		}
		soon(t, "deno is fetched again", func() bool { return g.asked(denoPath()) >= want })
		time.Sleep(50 * time.Millisecond)
		if n := g.asked(denoPath()); n != want {
			t.Errorf("deno was downloaded %d times, want %d", n, want)
		}
	}
}

// Without Deno and with GitHub closed, ТЯГА with yt-dlp and ffmpeg in place is ready at once.
func TestReadyAtOnce(t *testing.T) {
	g := setupSandbox(t)
	if err := getTools(); err != nil {
		t.Fatal(err)
	}
	g.answer(func(w http.ResponseWriter, r *http.Request) bool { <-r.Context().Done(); return true })
	tools.ytdlp, tools.ffmpeg, tools.ok = "", "", false
	t0 := time.Now()
	if err := getTools(); err != nil || !tools.ready() {
		t.Fatal(err)
	}
	if took := time.Since(t0); took > time.Second {
		t.Errorf("it took %v", took)
	}
	if s, problem, _ := tools.state(); s.Busy || problem != "" {
		t.Errorf("the page hears %q and %+v", problem, s)
	}
}

// What a broken-off go left is deleted at the next start. A swap of yt-dlp that was broken off is
// finished, or taken back.
func TestSweepLeftovers(t *testing.T) {
	b, _ := ytdlpUnpacked()
	put := func(name, body string) {
		p := filepath.Join(binDir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o755)
	}
	for _, c := range []struct {
		name string
		make func()
		want string // the yt-dlp that's there then
	}{
		{"in the middle of unpacking", func() {
			put("yt-dlp/"+b.exe, "1")
			put("yt-dlp.new/"+b.exe, "half of 2")
		}, "1"},
		{"waiting for its place", func() {
			put("yt-dlp/"+b.exe, "1")
			put("yt-dlp.new/"+b.exe, "2")
			listYtdlp(filepath.Join(binDir, "yt-dlp.new"))
		}, "2"},
		{"between the two renames", func() {
			put("yt-dlp.old/"+b.exe, "1")
			put("yt-dlp.new/"+b.exe, "2")
			listYtdlp(filepath.Join(binDir, "yt-dlp.new"))
		}, "2"},
		{"only the old one", func() { put("yt-dlp.old/"+b.exe, "1") }, "1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			setupSandbox(t)
			put("download-123.part", "half")
			put("../update/download-123.part", "half")
			put("../update/version", "v2.7.6")
			put("../cookies-runs/1.txt", "a sign-in")
			put("ffmpeg.new", "half")
			put("ffmpeg", "whole")
			c.make()
			sweepLeftovers()
			if got := inBinNow(); !slices.Equal(got, []string{"ffmpeg", "yt-dlp"}) {
				t.Errorf("bin has %q", got)
			}
			if es, _ := os.ReadDir(updateDir()); len(es) != 1 || es[0].Name() != "version" {
				t.Errorf("update has %v, want the version that waits", es)
			}
			if fileExists(filepath.Join(cookieDir(), "1.txt")) {
				t.Error("a run's sign-in is still there")
			}
			if got, _ := os.ReadFile(filepath.Join(binDir, "yt-dlp", b.exe)); string(got) != c.want {
				t.Errorf("yt-dlp is %q, want %q", got, c.want)
			}
		})
	}
}

// A file that's held for a moment (on Windows, by an antivirus) is renamed once it's let go.
func TestRenameTool(t *testing.T) {
	saved := renameFor
	defer func() { renameFor = saved }()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "ffmpeg.new"), filepath.Join(dir, "ffmpeg")
	hold := func() { os.WriteFile(from, []byte("new"), 0o644); os.MkdirAll(filepath.Join(to, "held"), 0o755) }
	renameFor = 0
	hold()
	if renameTool(from, to) == nil {
		t.Fatal("this rename should fail")
	}
	renameFor = 5 * time.Second
	time.AfterFunc(150*time.Millisecond, func() { os.RemoveAll(to) })
	if err := renameTool(from, to); err != nil {
		t.Error(err)
	}
	t0 := time.Now()
	if err := renameTool(from, to); err == nil || time.Since(t0) > time.Second {
		t.Errorf("a file that isn't there is waited for: %v after %v", err, time.Since(t0))
	}
}

// On Windows an ffmpeg that runs can't be replaced, only moved. (Here it's a folder, with which it's
// the same.)
func TestPlaceMakesRoom(t *testing.T) {
	setupSandbox(t)
	os.MkdirAll(filepath.Join(binFile("ffmpeg"), "in use"), 0o755)
	for _, f := range ffmpegPack.files {
		os.WriteFile(newFile(f), []byte("new"), 0o755)
	}
	if err := ffmpegPack.place(); err != nil || !ffmpegPack.inBin() {
		t.Errorf("not placed: %v", err)
	}
	// If the new one can't have the place after all, the one before keeps it.
	os.RemoveAll(binFile("ffmpeg") + ".old")
	os.WriteFile(newFile("ffprobe"), []byte("newer"), 0o755)
	if err := ffmpegPack.place(); err == nil {
		t.Error("placed without a file")
	}
	if b, _ := os.ReadFile(binFile("ffmpeg")); string(b) != "new" {
		t.Errorf("ffmpeg is %q", b)
	}
}

// ТЯГА as it really starts, in a process of its own: setupTools with everything it sets going. It
// prints what the page would hear, each time that changes, and ends once ТЯГА is ready and Deno has
// come (or when it's killed, or after half a minute: then something's wrong).
func TestSetupChild(t *testing.T) {
	url := os.Getenv("TYAGA_SETUP_CHILD")
	if url == "" {
		t.Skip("it's run by the tests that need it")
	}
	binDir = os.Getenv("TYAGA_SETUP_BIN")
	ffmpegRelease, denoRelease, ytdlpRelease, youtubeHome = url+"/ffmpeg/", url+"/deno/", url+"/yt-dlp/", url+"/youtube"
	setupSoon = 100 * time.Millisecond
	go setupTools()
	time.AfterFunc(30*time.Second, func() { os.Exit(1) })
	for last := ""; ; time.Sleep(time.Millisecond) {
		s, problem, ok := tools.state()
		deno := len(denoArgs()) > 0 // asked once: it can come between the line and the end, which would then go unsaid
		line, _ := json.Marshal(map[string]any{"busy": s.Busy, "retry": s.Retry, "problem": problem, "ready": ok, "deno": deno})
		if string(line) != last {
			last = string(line)
			fmt.Println("STATE " + last)
		}
		if ok && deno {
			return
		}
	}
}

// startChild starts it. What the page hears comes line by line, until it ends.
func startChild(t *testing.T, g *fakeGitHub) (cmd *exec.Cmd, heard <-chan string) {
	cmd = exec.Command(os.Args[0], "-test.run=^TestSetupChild$", "-test.v")
	cmd.Env = append(os.Environ(), "TYAGA_SETUP_CHILD="+g.url, "TYAGA_SETUP_BIN="+binDir)
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := make(chan string, 1000)
	go func() {
		defer close(lines)
		for sc := bufio.NewScanner(out); sc.Scan(); {
			if l, ok := strings.CutPrefix(sc.Text(), "STATE "); ok {
				lines <- l
			}
		}
		cmd.Wait()
	}()
	t.Cleanup(func() {
		cmd.Process.Kill()
		for range lines { // until it has ended
		}
	})
	return cmd, lines
}

// ТЯГА is killed (quit, a power cut) in the middle of unpacking ffmpeg: that must not look like
// ffmpeg to the next start, which gets it whole.
func TestKilledWhileUnpacking(t *testing.T) {
	g := setupSandbox(t)
	g.release(ffmpegPath(), "f/bin/ffmpeg", program("ffmpeg", strings.Repeat("\x00", 32<<20)), "f/bin/ffprobe", program("ffprobe", ""))
	ffmpeg := filepath.Join(binDir, "ffmpeg")
	caught := false
	for range 5 {
		cmd, heard := startChild(t, g)
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end) && !fileExists(ffmpeg); time.Sleep(time.Millisecond) {
			if st, err := os.Stat(ffmpeg + ".new"); err == nil && st.Size() > 1<<20 {
				break
			}
		}
		cmd.Process.Kill()
		for range heard {
		}
		if caught = fileExists(ffmpeg+".new") && !fileExists(ffmpeg); caught {
			break
		}
		os.RemoveAll(binDir) // too late: it was unpacked already
	}
	if !caught {
		t.Fatal("couldn't be killed in time")
	}
	last := ""
	_, heard := startChild(t, g)
	for last = range heard {
	}
	if !strings.Contains(last, `"ready":true`) {
		t.Errorf("the next start ends with %s", last)
	}
	if st, err := os.Stat(ffmpeg); err != nil || st.Size() < 32<<20 {
		t.Errorf("ffmpeg after the next start: %v, %v", st, err)
	}
	if got, want := inBinNow(), []string{"deno", "deno.files", "ffmpeg", "ffmpeg.files", "ffprobe", "yt-dlp"}; !slices.Equal(got, want) {
		t.Errorf("bin has %q, want %q", got, want)
	}
}

// A first start without GitHub goes on by itself once it answers. Deno isn't waited for.
func TestSetupGoesOnByItself(t *testing.T) {
	g := setupSandbox(t)
	var tries atomic.Int32
	deno, openDeno := gate(t)
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		switch {
		case r.URL.Path == "/ffmpeg/checksums.sha256" && tries.Add(1) < 3:
			http.Error(w, "no", http.StatusBadGateway)
			return true
		case r.URL.Path == denoPath():
			<-deno
		}
		return false
	})
	want := []string{ // (one after the other, whatever comes in between)
		`{"busy":true,"deno":false,"problem":"","ready":false,"retry":false}`,
		`{"busy":false,"deno":false,"problem":"` + setupNoGitHub + `","ready":false,"retry":true}`,
		`{"busy":false,"deno":false,"problem":"","ready":true,"retry":false}`,
		`{"busy":false,"deno":true,"problem":"","ready":true,"retry":false}`,
	}
	_, heard := startChild(t, g)
	for l := range heard {
		if len(want) > 0 && l == want[0] {
			want = want[1:]
			if len(want) == 1 { // ready without Deno
				openDeno()
			}
		}
	}
	if len(want) > 0 {
		t.Fatalf("the page doesn't hear\n%s", strings.Join(want, "\n"))
	}
	if n := g.asked(ytdlpPath()); n != 1 {
		t.Errorf("yt-dlp was downloaded %d times", n)
	}
}

// How often a tool is tried again in a day, Deno too, which nobody waits for: asking a server that doesn't
// answer costs nothing, every other failure (a full disk, an antivirus) has cost a whole download.
func TestHowOftenAgain(t *testing.T) {
	for err, most := range map[error]int{errLost{errors.New("no answer")}: 24*12 + 5, syscall.ENOSPC: 24 + 8} {
		n, wait := 0, setupSoon
		for day := time.Duration(0); day < 24*time.Hour; day += wait {
			n++
			wait = longer(wait, err)
		}
		if n > most || n < most-5 {
			t.Errorf("%v: %d times, want about %d", err, n, most)
		}
	}
}
