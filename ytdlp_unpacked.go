package main

// yt-dlp: ТЯГА keeps the official "unpacked" build (yt-dlp_win.zip: yt-dlp.exe and its _internal
// folder; on Linux yt-dlp_linux.zip with yt-dlp_linux) in bin/yt-dlp, and uses it even when
// another yt-dlp is installed (a distribution's package lags behind YouTube's changes). The
// usual one-file yt-dlp unpacks itself into a temp folder at every start: 2–2.5 s before it
// does anything (and 30 MB written each time); this one starts in 0.8 s. Measured on the
// owner's PC: a link's look went from 4.2 s to 2.5, and every download starts that much sooner.
//
// It can't update itself (-U), so ТЯГА does: when it starts, once a day while it runs, and when a
// download fails as if YouTube had changed something (mend). The release's checksum list (a small
// file) says whether there's a new one; only then is the archive downloaded. Nobody waits for that:
// what's there is used meanwhile, and the new one as soon as it's unpacked.

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ytdlpRelease: where the release files are (a variable for the tests).
var ytdlpRelease = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/"

func ytdlpDir() string { return filepath.Join(binDir, "yt-dlp") }

// ytdlpBuild is an unpacked build of yt-dlp: the release's archive and the program inside it.
type ytdlpBuild struct{ zip, exe string }

// ytdlpUnpacked: the unpacked build for this system, if yt-dlp publishes one.
func ytdlpUnpacked() (ytdlpBuild, bool) {
	// (The test stand gives ТЯГА its fake yt-dlp in PATH, FAKE_YTDLP set: the real one isn't brought in.)
	if os.Getenv("FAKE_YTDLP") != "" {
		return ytdlpBuild{}, false
	}
	b, ok := map[string]ytdlpBuild{
		"windows/amd64": {"yt-dlp_win.zip", "yt-dlp.exe"},
		"windows/arm64": {"yt-dlp_win_arm64.zip", "yt-dlp.exe"},
		"linux/amd64":   {"yt-dlp_linux.zip", "yt-dlp_linux"},
		"linux/arm64":   {"yt-dlp_linux_aarch64.zip", "yt-dlp_linux_aarch64"},
	}[runtime.GOOS+"/"+runtime.GOARCH]
	return b, ok
}

// ytdlpRuns counts the runs of yt-dlp that are going on: downloads, looks, searches. While there
// are any, its folder keeps its name: Windows doesn't rename a folder in use, and on Linux a
// running yt-dlp would load the rest of itself from the new one.
var ytdlpRuns struct {
	sync.Mutex
	n int
}

// useYtdlp is the yt-dlp to run now. Whoever runs it says when that's over.
func useYtdlp() (exe string, over func()) {
	ytdlpRuns.Lock()
	defer ytdlpRuns.Unlock()
	ytdlpRuns.n++
	return tools.ytdlp, func() {
		ytdlpRuns.Lock()
		defer ytdlpRuns.Unlock()
		ytdlpRuns.n--
	}
}

func ytdlpNow() string {
	ytdlpRuns.Lock()
	defer ytdlpRuns.Unlock()
	return tools.ytdlp
}

// Kept in yt-dlp's folder: which release it is (its archive's SHA-256), and the list of its files.
const ytdlpStampFile, ytdlpListFile = "release.sha256", "release.files"

// ytdlpStamp says which yt-dlp exe is: its release, or where it is when it isn't ТЯГА's own.
func ytdlpStamp(exe string) string {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), ytdlpStampFile))
	if exe == "" || err != nil {
		return exe
	}
	return strings.ToLower(strings.TrimSpace(string(b)))
}

// toolsNow says what a download would run with now: which yt-dlp, and Deno or not.
func toolsNow() string {
	return ytdlpStamp(ytdlpNow()) + strings.Join(denoArgs(), " ")
}

// whole: the yt-dlp in dir has all its files. An older ТЯГА's has no list of them: it's run, once.
func (b ytdlpBuild) whole(dir string) bool {
	if all, known := ytdlpListed(dir); known {
		return all
	}
	return ytdlpAge(filepath.Join(dir, b.exe)) >= 0 && listYtdlp(dir) == nil
}

// ytdlpBroken: a file of ТЯГА's own yt-dlp has gone, or isn't what it was.
func ytdlpBroken() bool {
	all, known := ytdlpListed(filepath.Dir(ytdlpNow()))
	return known && !all
}

// ytdlpListed: every file on the list of the yt-dlp in dir is there, if it has a list. Not in the
// middle of a swap, when for a moment there's no yt-dlp.
func ytdlpListed(dir string) (all, known bool) {
	ytdlpRuns.Lock()
	defer ytdlpRuns.Unlock()
	list := filepath.Join(dir, ytdlpListFile)
	return listed(list, dir), fileExists(list)
}

func listYtdlp(dir string) error {
	var names []string
	err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			names = append(names, strings.TrimPrefix(p, dir+string(filepath.Separator)))
		}
		return err
	})
	if err != nil {
		return err
	}
	return writeList(filepath.Join(dir, ytdlpListFile), dir, names)
}

// ytdlpAge runs a yt-dlp to see whether it works, and says how old it is: its version is a date. -1:
// it doesn't run.
func ytdlpAge(exe string) time.Duration {
	version, err := tryTool(exe, "--ignore-config", "--version")
	if err != nil {
		return -1
	}
	made, _ := time.Parse("2006.01.02", version[:min(10, len(version))]) // (not a date: as old as can be)
	return max(0, time.Since(made))
}

// otherYtdlp is a yt-dlp that isn't ТЯГА's own build: a one-file one in bin (an older ТЯГА's, or put
// there by hand), or the one in PATH.
func otherYtdlp() string {
	if p := binFile("yt-dlp"); fileExists(p) {
		return p
	}
	p, err := exec.LookPath("yt-dlp")
	if err != nil {
		return ""
	}
	return p
}

// findYtdlp: ТЯГА's own yt-dlp is in place, whole. Until it is, another one does, so that nobody
// waits. Not one that's too old for YouTube by now: yt-dlp itself warns after 90 days.
func findYtdlp() bool {
	b, own := ytdlpUnpacked()
	if now := filepath.Dir(ytdlpNow()); own && now == ytdlpDir()+".new" && b.whole(now) {
		return true // it only waits for its place (settle)
	}
	exe := filepath.Join(ytdlpDir(), b.exe)
	if !own || !b.whole(ytdlpDir()) {
		exe = otherYtdlp()
		if exe != "" && own {
			if age := ytdlpAge(exe); age < 0 || age > 90*24*time.Hour {
				exe = ""
			}
		}
	}
	if exe != "" {
		tools.put(&tools.ytdlp, exe)
	}
	return exe != ""
}

// getYtdlp downloads ТЯГА's own yt-dlp. If it can't be had, another one will have to do after all,
// however old: keepYtdlpNew goes on trying.
func getYtdlp(ctx context.Context) error {
	err := errNoBuild
	if b, own := ytdlpUnpacked(); own {
		err = b.update(ctx)
	}
	if err == nil || ctx.Err() != nil {
		return err
	}
	exe := otherYtdlp()
	if exe == "" || ytdlpAge(exe) < 0 {
		return err
	}
	logf("yt-dlp couldn't be downloaded (%v): for now it's %s", err, exe)
	tools.put(&tools.ytdlp, exe)
	return nil
}

var (
	ytdlpInstall sync.Mutex   // one at a time: who has waited for it finds the work done
	ytdlpWaits   atomic.Bool  // a new one is unpacked and used, and waits for its place (settle)
	ytdlpAskedAt atomic.Int64 // when GitHub was asked for the newest, whatever it said (Unix time)
	ytdlpNewAt   atomic.Int64 // when what's here was the newest, as far as was known
)

// update brings in yt-dlp's newest release, if it isn't the one that's here.
func (b ytdlpBuild) update(ctx context.Context) error {
	sum, err := publishedSum(ctx, ytdlpRelease+"SHA2-256SUMS", b.zip)
	ytdlpAskedAt.Store(time.Now().Unix())
	if err != nil {
		return err
	}
	return b.install(ctx, sum)
}

// install brings in the release with this checksum, if it isn't the one that's here. It's used from
// the moment it's unpacked, and gets its place as soon as no yt-dlp runs (settle).
func (b ytdlpBuild) install(ctx context.Context, sum string) error {
	ytdlpInstall.Lock()
	defer ytdlpInstall.Unlock()
	now, fresh := ytdlpNow(), ytdlpDir()+".new"
	if ytdlpStamp(now) == sum && b.whole(filepath.Dir(now)) {
		ytdlpNewAt.Store(time.Now().Unix())
		return nil
	}
	if ytdlpWaits.Load() {
		return errors.New("the one before it still waits for its place")
	}
	archive, err := download(ctx, binDir, "yt-dlp", ytdlpRelease+b.zip, sum)
	if err != nil {
		return err
	}
	defer os.Remove(archive)
	os.RemoveAll(fresh)
	if err := b.unpack(archive, fresh, sum); err != nil {
		os.RemoveAll(fresh)
		return err
	}
	tools.put(&tools.ytdlp, filepath.Join(fresh, b.exe))
	tools.unpacked("yt-dlp", 0, 0)
	ytdlpNewAt.Store(time.Now().Unix())
	logf("yt-dlp is brought up to date")
	if !b.settle() {
		ytdlpWaits.Store(true)
		go func() {
			defer ytdlpWaits.Store(false)
			for wait := 200 * time.Millisecond; !b.settle(); wait = min(2*wait, 10*time.Second) {
				time.Sleep(wait)
			}
		}()
	}
	return nil
}

// unpack unpacks the archive into dir. The list of its files comes last: with it, it's complete.
func (b ytdlpBuild) unpack(archive, dir, sum string) error {
	if err := unzipAll(archive, dir); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, b.exe)); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ytdlpStampFile), []byte(sum+"\n"), 0o644); err != nil {
		return err
	}
	return listYtdlp(dir)
}

// settle puts the new yt-dlp in the place of the one before. False: not now, one runs. (Or an
// antivirus holds a file of it, on Windows.)
func (b ytdlpBuild) settle() bool {
	ytdlpRuns.Lock()
	if !newYtdlpWhole() { // it has lost a file meanwhile: the one before stays (findYtdlp)
		ytdlpRuns.Unlock()
		return true
	}
	done := ytdlpRuns.n == 0 && swapYtdlp() == nil
	if done {
		tools.mu.Lock()
		tools.ytdlp = filepath.Join(ytdlpDir(), b.exe)
		tools.mu.Unlock()
	}
	ytdlpRuns.Unlock()
	if done {
		os.RemoveAll(ytdlpDir() + ".old")
		if runtime.GOOS == "windows" { // the one-file yt-dlp.exe of an older ТЯГА isn't needed any more
			os.Remove(binFile("yt-dlp")) // (on Linux it had the folder's name, and is gone with .old)
		}
	}
	return done
}

// newYtdlpWhole: there's a new yt-dlp, unpacked to the end.
func newYtdlpWhole() bool {
	dir := ytdlpDir() + ".new"
	return listed(filepath.Join(dir, ytdlpListFile), dir)
}

// swapYtdlp keeps the one before until the new one is in its place.
func swapYtdlp() error {
	dir := ytdlpDir()
	if _, err := os.Stat(dir); err == nil {
		os.RemoveAll(dir + ".old")
		if err := os.Rename(dir, dir+".old"); err != nil {
			return err
		}
	}
	err := os.Rename(dir+".new", dir)
	if err != nil {
		os.Rename(dir+".old", dir)
	}
	return err
}

// keepYtdlpNew looks for a newer yt-dlp as soon as ТЯГА is ready, and then once a day: YouTube
// changes things often, an old yt-dlp stops working, and ТЯГА lives in the tray for weeks. Every
// hour it's seen whether a day has gone by, by the clock: sleep counts too. What fails is tried
// again an hour later.
func keepYtdlpNew() {
	b, own := ytdlpUnpacked()
	for ; own; time.Sleep(time.Hour) {
		if ago := time.Now().Unix() - ytdlpNewAt.Load(); ago >= 0 && ago < 24*60*60 {
			continue
		}
		if err := b.update(context.Background()); err != nil {
			logf("yt-dlp: couldn't look for a newer one (%v), using the one there is", err)
		}
	}
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// unzipAll unpacks the whole archive into dir, keeping its folders. A name that would land
// outside dir ("../…", a drive) stops it.
func unzipAll(archive, dir string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	var out, all int64
	for _, f := range zr.File {
		all += int64(f.UncompressedSize64)
	}
	for _, f := range zr.File {
		dst := filepath.Join(root, filepath.FromSlash(f.Name))
		if rel, err := filepath.Rel(root, dst); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(f.Name) {
			return fmt.Errorf("a file in the archive points outside it: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := extract(f, dst); err != nil {
			return err
		}
		out += int64(f.UncompressedSize64)
		tools.unpacked("yt-dlp", out, all)
	}
	return nil
}
