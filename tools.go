package main

// Finding and auto-downloading the programs ТЯГА can't work without:
//   yt-dlp — the downloading itself;
//   ffmpeg — merging video and audio, converting, covers; ffprobe comes with it, and without that
//            one no ads are cut out and no playlist becomes one file;
//   Deno   — yt-dlp uses it to run YouTube's JavaScript.
//
// First look in tyaga-data\bin next to the program, then in PATH. (yt-dlp: ТЯГА keeps its own
// unpacked build, which starts faster, and keeps it up to date: ytdlp_unpacked.go.) Whatever is
// missing gets downloaded into bin from the official GitHub release pages, on Windows and Linux
// alike, and gets its name there only once it's whole (toolfiles.go). The Linux test stand
// (FAKE_YTDLP set) downloads nothing: its tools come from PATH.
//
// With yt-dlp and ffmpeg in place ТЯГА is ready. Deno, which only some videos need, and a newer
// yt-dlp are fetched meanwhile, and nobody waits for them.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

type toolSet struct {
	ytdlp, ffmpeg, deno string // where they are (put)

	mu    sync.Mutex
	ok    bool                 // everything needed is in place, downloads can start
	was   bool                 // it has been already, since ТЯГА started
	busy  bool                 // what's needed is being downloaded: the person waits for it
	err   string               // what went wrong, for the page: one sentence
	again bool                 // and it's tried again by itself (setupTools)
	parts map[string]*toolPart // what's being downloaded and unpacked for that, by name
	pct   int                  // how much of it all the page was told last: it never goes back
	moved time.Time            // when something of it came last
	stop  func()               // breaks it off: the page's Retry
	lost  int                  // how many times what had been in place was downloaded again

	denoLost bool // Deno too, once
}

// toolPart is one of the downloads: the bytes that are here, and how many there will be (0: the
// server hasn't said yet). Then, while its archive is being unpacked, how much of that is done.
type toolPart struct{ done, total, out, all int64 }

// toolSetup is how getting the tools goes, as the page shows it.
type toolSetup struct {
	Busy   bool  `json:"busy"`   // what's needed is being downloaded or unpacked (not Deno, not an update)
	Pct    int   `json:"pct"`    // how much of it all is here; -1: not known yet; 100: unpacking
	Unpack int   `json:"unpack"` // how much is unpacked; 0 when nothing is being unpacked
	Got    int64 `json:"got"`    // pct in bytes: what's here of everything being downloaded,
	Size   int64 `json:"size"`   // and how much there will be; both 0 until every size is known
	First  bool  `json:"first"`  // nothing has worked yet; false: something is fetched again
	Retry  bool  `json:"retry"`  // it failed, and is tried again by itself (at once with /api/setup)
}

var tools = toolSet{pct: -1}

// ready: everything needed is in place. In passing it sees to it that ТЯГА's own tools are still
// there: an antivirus can take one away at any moment, and a download notices that only at its end.
func (t *toolSet) ready() bool {
	ytdlpRuns.Lock() // not in the middle of a swap, when for a moment there's no yt-dlp
	defer ytdlpRuns.Unlock()
	t.mu.Lock()
	defer t.mu.Unlock()
	missing := func(p string) bool {
		if binDir == "" || !strings.HasPrefix(p, binDir) || fileExists(p) {
			return false
		}
		logf("%s is gone", filepath.Base(p))
		return true
	}
	for _, p := range []string{t.ytdlp, t.ffmpeg, filepath.Join(filepath.Dir(t.ffmpeg), exeName("ffprobe"))} {
		if t.ok && missing(p) {
			t.gone()
		}
	}
	if !t.denoLost && missing(t.deno) { // nothing waits for it, but some videos need it
		t.denoLost = true
		go denoPack.keep()
	}
	return t.ok
}

// gone: a tool that was in place isn't any more, or doesn't work. Downloads wait, and setupTools
// looks for it at once. Call with t.mu held.
func (t *toolSet) gone() {
	t.ok = false
	wakeSetup()
}

// put notes where a tool is, under both locks: useYtdlp reads it under the one, denoArgs under the
// other. Only when that has changed: what works on finished files reads ffmpeg's without any. (One
// that has gone keeps its place: often it's only ffprobe that went, and ffmpeg still does.)
func (t *toolSet) put(at *string, p string) {
	ytdlpRuns.Lock()
	defer ytdlpRuns.Unlock()
	t.mu.Lock()
	defer t.mu.Unlock()
	if *at != p {
		*at = p
	}
}

func (t *toolSet) state() (setup toolSetup, problem string, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	here, all := t.bytes()
	setup = toolSetup{Pct: t.pct, Unpack: t.unpacking(), Got: here, Size: all, First: !t.was}
	// What went wrong stays on the page while it's tried again, until something comes (got).
	setup.Busy, setup.Retry = t.busy && t.err == "", t.again && t.err != ""
	return setup, t.err, t.ok
}

// bytes adds up what's being downloaded: how much is here and how much there will be. Both 0
// while one of the sizes isn't known. Call with t.mu held.
func (t *toolSet) bytes() (here, all int64) {
	for _, p := range t.parts {
		if p.total <= 0 {
			return 0, 0
		}
		here, all = here+p.done, all+p.total
	}
	return here, all
}

// unpacking: how much of the archives being unpacked is out, in percent: of two, the one that's
// further behind. 0 when there are none. Once everything is downloaded no other archive can join
// them, so from there it only grows. Call with t.mu held.
func (t *toolSet) unpacking() int {
	least, some := int64(100), false
	for _, p := range t.parts {
		if p.all > 0 {
			least, some = min(least, p.out*100/p.all), true
		}
	}
	if !some {
		return 0
	}
	return int(least)
}

// begin: name is going to be downloaded. The page's percentage waits until the sizes of all that
// have begun are known: counted without one, it would jump back when that one's size came.
func (t *toolSet) begin(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.parts == nil {
		t.parts, t.pct = map[string]*toolPart{}, -1
	}
	if t.parts[name] == nil {
		t.parts[name] = &toolPart{}
	}
}

// got: this many of name's bytes are here. (Of Deno and a newer yt-dlp the page hears nothing: they
// haven't begun, nobody waits for them.)
func (t *toolSet) got(name string, done, total int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p := t.parts[name]
	if p == nil {
		return
	}
	p.done, p.total = done, total
	if done > 0 {
		t.moved, t.err = time.Now(), "" // it does come, so nothing's wrong any more
	}
	if done == total {
		p.out, p.all = 0, 1 // what comes now is the unpacking, and it's at its beginning
	}
	if here, all := t.bytes(); all > 0 {
		t.pct = max(t.pct, int(here*100/all))
	}
}

// unpacked: this much of name's archive is out, of so much; 0 of 0 once it's all in place.
func (t *toolSet) unpacked(name string, out, all int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if p := t.parts[name]; p != nil {
		p.out, p.all = out, all
	}
}

// gave up on name: it no longer counts in the percentage.
func (t *toolSet) dropPart(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.parts, name)
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// asset is where to download a program for this system from: an archive (a zip, or a .tar.xz:
// ffmpeg's Linux builds) with the needed files somewhere inside, and the release's checksum file,
// to make sure the download is exactly what was published.
type asset struct {
	url   string
	tarxz bool
	sums  string
}

// Where the releases are (variables for the tests); yt-dlp's is ytdlpRelease.
var (
	ffmpegRelease = "https://github.com/yt-dlp/FFmpeg-Builds/releases/download/latest/"
	denoRelease   = "https://github.com/denoland/deno/releases/latest/download/"
)

// ownTools: whether ТЯГА downloads what's missing. Not on the Linux test stand (FAKE_YTDLP set):
// it runs against the fake yt-dlp and takes the rest from PATH, the same every run.
func ownTools() bool {
	return runtime.GOOS == "windows" || os.Getenv("FAKE_YTDLP") == ""
}

func denoAsset() (asset, bool) {
	file := map[string]string{
		"windows/amd64": "deno-x86_64-pc-windows-msvc.zip",
		"windows/arm64": "deno-aarch64-pc-windows-msvc.zip",
		"linux/amd64":   "deno-x86_64-unknown-linux-gnu.zip",
		"linux/arm64":   "deno-aarch64-unknown-linux-gnu.zip",
	}[runtime.GOOS+"/"+runtime.GOARCH]
	return asset{url: denoRelease + file, sums: denoRelease + file + ".sha256sum"}, file != "" && ownTools()
}

func ffmpegAsset() (asset, bool) {
	file := map[string]string{
		"windows/amd64": "ffmpeg-master-latest-win64-gpl.zip",
		"windows/arm64": "ffmpeg-master-latest-winarm64-gpl.zip",
		"linux/amd64":   "ffmpeg-master-latest-linux64-gpl.tar.xz",
		"linux/arm64":   "ffmpeg-master-latest-linuxarm64-gpl.tar.xz",
	}[runtime.GOOS+"/"+runtime.GOARCH]
	return asset{url: ffmpegRelease + file, tarxz: strings.HasSuffix(file, ".tar.xz"), sums: ffmpegRelease + "checksums.sha256"},
		file != "" && ownTools()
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

// installHint is what the log says to do if a program couldn't be obtained: where to put it.
func installHint(name string) string {
	if !ownTools() {
		return "Put " + name + " into PATH." // the test stand
	}
	where := filepath.Join(dataName(), "bin") + " next to the program."
	if runtime.GOOS == "linux" {
		return "Install " + name + " with your package manager, or put it into " + where
	}
	return "Download " + name + " yourself and put it into " + where
}

// denoArgs tells yt-dlp where Deno is.
func denoArgs() []string {
	tools.mu.Lock()
	defer tools.mu.Unlock()
	if tools.deno == "" {
		return nil
	}
	return []string{"--js-runtimes", "deno:" + tools.deno}
}

// tool is one of the programs ТЯГА waits for: find looks whether it's in place, get downloads it.
type tool struct {
	name string
	find func() bool
	get  func(ctx context.Context) error
}

var (
	ffmpegPack = pack{"ffmpeg", []string{"ffmpeg", "ffprobe"}, "-version", &tools.ffmpeg, ffmpegAsset}
	denoPack   = pack{"deno", []string{"deno"}, "--version", &tools.deno, denoAsset}

	// needed: a variable for the tests.
	needed = []tool{{"yt-dlp", findYtdlp, getYtdlp}, {"ffmpeg", ffmpegPack.find, ffmpegPack.get}}
)

// What the page says when a tool couldn't be got: what happened and what to do. (Or that there's
// none for this system: setupProblem.)
const (
	setupOffline  = "Check your internet connection."
	setupNoGitHub = "GitHub doesn't answer from this network, and ТЯГА's tools are there. Try another network or a VPN."
	setupFull     = "There's no space left on the disk: ТЯГА needs about 700 MB."
	setupDamaged  = "The download came damaged. ТЯГА tries again."
	setupNoWrite  = "ТЯГА can't write in its own folder: move it somewhere else, to the Desktop for example."
	setupEaten    = "A part of ТЯГА keeps disappearing: an antivirus may be deleting it. Add ТЯГА's folder to its exceptions."
)

var (
	errNoBuild = errors.New("no build to download") // for this system (or this is the test stand)
	errEaten   = errors.New("it was here, and it's gone again")
)

// errLost: the server didn't answer, or stopped halfway.
type errLost struct{ error }

func (e errLost) Unwrap() error { return e.error }

func isLost(err error) bool { return errors.As(err, new(errLost)) }

// setupAgain wakes setupTools up: the page's Retry, or a tool that has gone.
var setupAgain = make(chan struct{}, 1)

func wakeSetup() {
	select {
	case setupAgain <- struct{}{}:
	default: // asked already
	}
}

// setupSoon is how long after a failure everything is tried again, the first time. setupQuiet is
// how long nothing may come before the page says so. (Variables for the tests.)
var setupSoon, setupQuiet = 15 * time.Second, 15 * time.Second

// setupTools finds or downloads everything needed, in the background while the page is already
// open. What couldn't be downloaded is tried again until it's there, less and less often, or at
// once when the page asks: "restart ТЯГА" was the only way out of a first start without internet.
// Then it waits: a tool can still go (ready) or turn out not to work (mend).
func setupTools() {
	sweepLeftovers()
	go denoPack.keep()
	looking := false
	for wait := setupSoon; ; {
		err := getTools()
		pump() // in case links were added meanwhile
		var later <-chan time.Time
		switch {
		case err == nil:
			if !looking {
				looking = true
				go keepYtdlpNew()
			}
		case errors.Is(err, errNoBuild), errors.Is(err, errEaten): // is it there by now? That costs nothing
			later = time.After(setupSoon)
		default:
			later = time.After(wait)
			wait = longer(wait, err)
		}
		select {
		case <-setupAgain:
			wait = setupSoon
		case <-later:
		}
	}
}

// longer is how long after the next failure like this one a tool is tried again. A server that doesn't
// answer is asked every 5 minutes; every other failure has cost a whole download, so up to an hour.
func longer(wait time.Duration, err error) time.Duration {
	if isLost(err) {
		return min(2*wait, 5*time.Minute)
	}
	return min(2*wait, time.Hour)
}

// retrySetup is the page's Retry. It may be trying already, over a connection that has gone
// quiet: then that's dropped for a new one.
func retrySetup() {
	tools.mu.Lock()
	defer tools.mu.Unlock()
	if tools.err == "" { // asked already
		return
	}
	tools.busy, tools.err, tools.lost = true, "", 0
	if tools.stop != nil {
		tools.stop()
	}
	wakeSetup()
}

// getTools looks for everything needed and downloads what isn't there.
func getTools() error {
	var missing []tool
	for _, n := range needed {
		if !n.find() {
			missing = append(missing, n)
		}
	}
	name, dropped, err := fetchTools(missing)
	problem := ""
	if err != nil && !dropped {
		problem = setupProblem(name, err)
	}

	tools.mu.Lock()
	defer tools.mu.Unlock()
	if err == nil && tools.was && len(missing) > 0 {
		tools.lost++
	}
	tools.ok, tools.was = err == nil, tools.was || err == nil
	tools.parts, tools.stop = nil, nil
	if dropped { // it begins again, and the page says so already
		return err
	}
	if err != nil && (isLost(err) || problem != tools.err) {
		logf("%s couldn't be downloaded: %v. %s", name, err, installHint(name))
	}
	if problem == setupEaten {
		tools.lost = 1
	}
	tools.busy, tools.err, tools.again = false, problem, !errors.Is(err, errNoBuild)
	return err
}

// fetchTools downloads these tools, all at the same time. It returns what went wrong and with which:
// of two, the one that isn't about the internet, for that's certain. dropped: the page's Retry broke
// it off.
func fetchTools(missing []tool) (name string, dropped bool, err error) {
	if len(missing) == 0 {
		return "", false, nil
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	tools.mu.Lock()
	tools.busy, tools.stop = true, stop
	tools.parts, tools.pct, tools.moved = nil, -1, time.Now()
	eaten := tools.lost > 0 // downloaded once more it would only go once more: 200 MB each time
	tools.mu.Unlock()
	for _, n := range missing {
		tools.begin(n.name)
	}
	var getting, watching sync.WaitGroup
	watching.Go(func() { watchSetup(ctx) })
	errs := make([]error, len(missing))
	for i, n := range missing {
		getting.Go(func() {
			if errs[i] = errEaten; !eaten {
				errs[i] = n.get(ctx)
			}
			if errs[i] != nil {
				tools.dropPart(n.name)
			}
		})
	}
	getting.Wait()
	dropped = ctx.Err() != nil
	stop()
	watching.Wait()
	for i, e := range errs {
		if e != nil && (err == nil || isLost(err)) {
			name, err = missing[i].name, e
		}
	}
	return name, dropped, err
}

// watchSetup says what's wrong when nothing has come for a while. It doesn't break anything off:
// behind a proxy that takes connections and says nothing it's minutes until fetch gives up, and a
// slow connection may still come through.
func watchSetup(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(setupQuiet / 15):
		}
		if !tools.quiet() {
			continue
		}
		said := lostProblem(ctx)
		tools.mu.Lock()
		if ctx.Err() == nil && time.Since(tools.moved) > setupQuiet {
			tools.err, tools.again = said, true
		}
		tools.mu.Unlock()
	}
}

// quiet: nothing has come for a while, and the page doesn't say so yet. (Unpacking isn't silence.)
func (t *toolSet) quiet() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, p := range t.parts {
		if p.all > 0 {
			return false
		}
	}
	return t.err == "" && time.Since(t.moved) > setupQuiet
}

// setupProblem says in one sentence why a tool couldn't be got.
func setupProblem(name string, err error) string {
	var errno syscall.Errno
	errors.As(err, &errno)
	windows := runtime.GOOS == "windows"
	switch {
	case errors.Is(err, errNoBuild):
		return "There's no ready-made " + name + " for this computer. Install it, and ТЯГА will find it."
	case isLost(err):
		return lostProblem(context.Background())
	case windows && (errno == 39 || errno == 112), !windows && (errno == syscall.ENOSPC || errno == syscall.EDQUOT):
		return setupFull
	case errors.Is(err, errEaten), errors.Is(err, fs.ErrNotExist), // (written a moment ago)
		windows && (errno == 225 || errno == 226): // what Windows says of a file with a virus
		return setupEaten
	case errno != 0:
		return setupNoWrite
	}
	return setupDamaged
}

// youtubeHome: a variable for the tests.
var youtubeHome = "https://www.youtube.com"

// lostProblem: GitHub doesn't answer. Does YouTube? Then the internet is there and GitHub is closed
// off (a country, an office): "check your internet" would send the person looking in the wrong place.
func lostProblem(ctx context.Context) string {
	ctx, stop := context.WithTimeout(ctx, 4*time.Second)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, youtubeHome, nil)
	if err != nil {
		return setupOffline
	}
	resp, err := fetch.Transport.RoundTrip(req) // (any answer will do, a redirect too)
	if err != nil {
		return setupOffline
	}
	resp.Body.Close()
	return setupNoGitHub
}

var (
	// yt-dlp didn't find ffmpeg or ffprobe, or found one that doesn't run (its words).
	noFfmpegRe = regexp.MustCompile(`\bff(?:mpeg|probe) (?:is )?(?:not (?:found|installed)|could not be found)\b`)
	// It couldn't make sense of what YouTube sent: YouTube has changed something, and this yt-dlp is
	// too old for that. (An error it didn't foresee ends with "please report this issue on …".)
	changedRe = regexp.MustCompile(`(?i)\bplease report this issue on\b|\brequested format is not available\b|\bno video formats found\b` +
		`|\bany player response\b|\bnsig\b|\bsignature (?:extraction|solving)\b|\bnot available on this app\b|\bneeds to be reloaded\b|HTTP Error 400\b`)
)

// mend: a download failed, and that may be the tools' doing. Then what's missing is fetched again,
// or a newer yt-dlp, and the download goes once more; once per row, until its Retry. False: it
// has failed for good. Call with mu held, at the end of its run.
func (j *Job) mend(problem string) bool {
	if j.mended || quitting || !ownTools() {
		return false
	}
	switch {
	case noFfmpegRe.MatchString(j.ErrorRaw):
		os.Remove(toolList("ffmpeg")) // it can be there and not run: now it's tried (inBin)
	case ytdlpBroken():
	case onYouTube(j.URL) && (problem == saidRefused || changedRe.MatchString(j.ErrorRaw)):
		if renewing.TryLock() { // nobody is at it now
			known := j.ran == toolsNow() && askedForYtdlp()
			renewing.Unlock()
			if known {
				return false
			}
		}
		j.mended = true
		go j.renew(problem, j.ErrorRaw, j.mark, j.ran)
		j.Error, j.ErrorRaw, j.Now, j.Speed, j.ETA, j.Size, j.Wait = "", "", "", "", "", "", 0
		j.Log = append(j.Log, "YouTube changed something. Updating and trying again")
		return true // (it stays "running" meanwhile)
	default:
		return false
	}
	j.mended = true
	tools.mu.Lock()
	tools.gone()
	tools.mu.Unlock()
	j.goAgain()
	return true
}

// goAgain puts a mended download back into the queue. Call with mu held.
func (j *Job) goAgain() {
	j.fresh()
	j.Status, j.Again = "queued", 0
}

// renewing: one download at a time asks for a newer yt-dlp. When YouTube changes something they all
// fail together: the others wait, and take what comes.
var renewing sync.Mutex

// askedForYtdlp: GitHub was asked for a newer yt-dlp a moment ago. It would say the same now, and where
// it doesn't answer at all, each row of a long list would wait for that.
func askedForYtdlp() bool {
	ago := time.Now().Unix() - ytdlpAskedAt.Load()
	return ago >= 0 && ago < 60
}

// renew gets a newer yt-dlp than the one this download failed with, if there is one, and the
// download goes again. (Or Deno, which wasn't there for it yet, has come meanwhile.) If not, it has
// failed: problem and raw say how.
func (j *Job) renew(problem, raw, mark, ran string) {
	renewing.Lock()
	if b, own := ytdlpUnpacked(); own && ran == toolsNow() && !askedForYtdlp() {
		if err := b.update(context.Background()); err != nil {
			logf("yt-dlp: couldn't get a newer one (%v)", err)
		}
	}
	newer := ran != toolsNow()
	renewing.Unlock()
	mu.Lock()
	if j.mark == mark && j.Status == "running" { // (else it was stopped, or runs again already)
		if newer {
			j.goAgain()
		} else {
			if problem == saidRefused {
				problem = saidGaveUp
			}
			j.Status, j.Error, j.ErrorRaw, j.Again = "error", problem, raw, 0
		}
	}
	mu.Unlock()
	pump()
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

// fetchBody asks for url: its body, and how big it is (-1: the server doesn't say). What goes wrong with
// either is an errLost: the internet's doing, not the disk's.
func fetchBody(ctx context.Context, url string) (*stallReader, int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := fetch.Do(req)
	if err == nil && resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		err = fmt.Errorf("server replied %s", resp.Status)
	}
	if err != nil {
		return nil, 0, errLost{err}
	}
	return newStallReader(resp.Body, time.Minute), resp.ContentLength, nil
}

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
	if err != nil && err != io.EOF {
		err = errLost{err}
	}
	return n, err
}

func (s *stallReader) Close() error {
	s.t.Stop()
	return s.r.Close()
}

// getSmall fetches a small text file (a checksum list).
func getSmall(ctx context.Context, url string) (string, error) {
	ctx, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	body, _, err := fetchBody(ctx, url)
	if err != nil {
		return "", err
	}
	defer body.Close()
	b, err := io.ReadAll(io.LimitReader(body, 1<<20))
	return string(b), err
}

// publishedSum asks a release's checksum file for the SHA-256 of one of its files.
func publishedSum(ctx context.Context, sums, file string) (string, error) {
	text, err := getSmall(ctx, sums)
	if err != nil {
		return "", fmt.Errorf("could not get the checksum: %w", err)
	}
	sum := expectedSum(text, file)
	if sum == "" {
		return "", errors.New("the checksum file doesn't mention " + file)
	}
	return strings.ToLower(sum), nil
}

var sha256Re = regexp.MustCompile(`(?i)\b[0-9a-f]{64}\b`)

// expectedSum finds the hash for file in a checksum file: either a list ("<hash>  <file>" per line)
// or a single hash (Deno's Windows files are PowerShell output with "Hash : …").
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

// download downloads the file at url into dir, showing how it goes, and makes sure it's the
// published one by its SHA-256. Whoever asked deletes it.
func download(ctx context.Context, dir, name, url, sum string) (file string, err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "download-*.part")
	if err != nil {
		return "", err
	}
	defer func() {
		tmp.Close()
		if err != nil {
			os.Remove(tmp.Name())
		}
	}()
	body, size, err := fetchBody(ctx, url)
	if err != nil {
		return "", err
	}
	defer body.Close()
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, hash), readTool(name, body, size)); err != nil {
		return "", err
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), sum) {
		return "", errors.New("the download is damaged or not the published file (checksum mismatch)")
	}
	return tmp.Name(), nil
}

// progressReader tells the page how much of a tool has been downloaded (toolSet.got).
type progressReader struct {
	r           io.Reader
	total, done int64
	name        string
}

// readTool reads name's download through a progressReader. size: what the server says, -1 when it doesn't.
func readTool(name string, r io.Reader, size int64) *progressReader {
	if size > 0 {
		logf("Downloading %s (%.0f MB)…", name, float64(size)/1048576)
	} else {
		logf("Downloading %s…", name)
	}
	tools.got(name, 0, size)
	return &progressReader{r: r, total: size, name: name}
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if err == io.EOF {
		p.total = p.done
		logf("Downloaded %s (%.0f MB)", p.name, float64(p.done)/1048576)
	}
	tools.got(p.name, p.done, p.total)
	return n, err
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
