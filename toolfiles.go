package main

// Putting a downloaded tool in place. ТЯГА can be quit, the power can go and the disk can fill up at
// any moment, and half of ffmpeg under ffmpeg's name looks like ffmpeg: ТЯГА called itself ready, and
// every song failed, for ever. So nothing gets its name before it's whole. A download is *.part, what
// comes out of its archive *.new, and only when every file is out and written through to the disk
// are they renamed, the one ТЯГА looks for last. What's left of a go that was broken off is deleted
// at the next start (sweepLeftovers).
//
// A tool that was whole can lose a file later: an antivirus takes it. So next to it there's a list
// of its files with their sizes (ffmpeg.files), and every start compares. That takes no time, unlike
// reading 300 MB through.

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ulikunitz/xz"
)

// pack is a tool that comes in an archive of its own: ffmpeg with ffprobe, Deno.
type pack struct {
	name    string
	files   []string // its programs; the first is the one ТЯГА looks for
	version string   // what makes them say their version
	at      *string  // where it is (toolSet)
	asset   func() (asset, bool)
}

// binFile is where a program goes in bin, newFile where it waits until all of them are out.
func binFile(name string) string { return filepath.Join(binDir, exeName(name)) }
func newFile(name string) string { return binFile(name) + ".new" }

// find looks for the tool in bin, then in PATH.
func (p pack) find() bool {
	exe := binFile(p.files[0])
	if !p.inBin() {
		exe = p.inPath()
	}
	if exe != "" {
		tools.put(p.at, exe)
	}
	return exe != ""
}

// inBin: the tool is in bin, whole. Without a list that says so (an older ТЯГА's, which could leave
// half a file; one put there by hand) its programs are run, once. If they don't work, they go: the
// tool is downloaded again.
func (p pack) inBin() bool {
	if listed(toolList(p.name), binDir) {
		return true
	}
	if slices.ContainsFunc(p.files, func(f string) bool { return !fileExists(binFile(f)) }) {
		return false
	}
	for _, f := range p.files {
		if _, err := tryTool(binFile(f), p.version); err != nil {
			logf("%s is there but doesn't run (%v)", f, err)
			for _, f := range p.files {
				os.Remove(binFile(f))
			}
			return false
		}
	}
	p.list()
	return true
}

// inPath finds the tool in PATH, working and with all its programs in one folder: yt-dlp is told one
// folder for ffmpeg and ffprobe.
func (p pack) inPath() string {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		var found []string
		for _, f := range p.files {
			exe, err := exec.LookPath(filepath.Join(dir, f))
			if err != nil || !filepath.IsAbs(dir) { // (an empty one would look through all of PATH)
				break
			}
			if _, err := tryTool(exe, p.version); err == nil {
				found = append(found, exe)
			}
		}
		if len(found) == len(p.files) {
			return found[0]
		}
	}
	return ""
}

// tryTool runs a program with what makes it say its version: does it work at all? It has a minute:
// an antivirus takes its time over a big program it sees for the first time.
func tryTool(exe string, args ...string) (said string, err error) {
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Env = toolEnv()
	hideWindow(cmd)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// get downloads the tool into bin.
func (p pack) get(ctx context.Context) error {
	a, ok := p.asset()
	if !ok {
		return errNoBuild
	}
	sum, err := publishedSum(ctx, a.sums, path.Base(a.url))
	if err != nil {
		return err
	}
	archive, err := download(ctx, binDir, p.name, a.url, sum)
	if err != nil {
		return err
	}
	defer os.Remove(archive)
	unpack := unzipFiles
	if a.tarxz {
		unpack = untarFiles
	}
	err = unpack(p.name, archive, p.files)
	if err == nil {
		err = p.place()
	}
	if err != nil {
		for _, f := range p.files {
			os.Remove(newFile(f))
		}
		return err
	}
	tools.put(p.at, binFile(p.files[0]))
	tools.unpacked(p.name, 0, 0)
	return nil
}

// place gives the unpacked files their names, the one that's looked for last.
func (p pack) place() error {
	os.Remove(toolList(p.name)) // it's about the files that go now
	for _, f := range slices.Backward(p.files) {
		if os.Rename(newFile(f), binFile(f)) == nil {
			continue
		}
		// On Windows a program that runs can't be replaced or deleted, but it can make room.
		old := binFile(f) + ".old"
		os.Rename(binFile(f), old)
		if err := renameTool(newFile(f), binFile(f)); err != nil {
			os.Rename(old, binFile(f))
			return err
		}
		os.Remove(old) // (one that still runs goes at the next start: sweepLeftovers)
	}
	return p.list()
}

// keep gets a tool nobody waits for, and goes on trying until it's there.
func (p pack) keep() {
	for wait := setupSoon; !p.find(); {
		err := p.get(context.Background())
		if err == nil {
			return
		}
		logf("%s couldn't be downloaded: %v. %s", p.name, err, installHint(p.name))
		if errors.Is(err, errNoBuild) {
			return
		}
		time.Sleep(wait)
		wait = longer(wait, err)
	}
}

// toolList is where the list of a tool's files is.
func toolList(name string) string { return filepath.Join(binDir, name+".files") }

func (p pack) list() error {
	var names []string
	for _, f := range p.files {
		names = append(names, exeName(f))
	}
	return writeList(toolList(p.name), binDir, names)
}

// writeList writes down how big these files in dir are, a line for each: "173012345 ffmpeg".
func writeList(list, dir string, names []string) error {
	var b strings.Builder
	for _, n := range names {
		st, err := os.Stat(filepath.Join(dir, n))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%d %s\n", st.Size(), n)
	}
	return os.WriteFile(list, []byte(b.String()), 0o644)
}

// listed: there is a list, and every file on it is in dir, as big as it was.
func listed(list, dir string) bool {
	b, err := os.ReadFile(list)
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if err != nil {
			return false
		}
		size, name, _ := strings.Cut(line, " ")
		var st os.FileInfo
		if st, err = os.Stat(filepath.Join(dir, name)); err != nil || strconv.FormatInt(st.Size(), 10) != size {
			return false
		}
	}
	return true
}

// sweepLeftovers deletes what a go that was broken off left: of a tool, of ТЯГА's own new version, and
// the sign-ins of yt-dlp's runs.
func sweepLeftovers() {
	// A new yt-dlp that only waited for its place when ТЯГА closed takes it now: nothing runs yet.
	if newYtdlpWhole() {
		swapYtdlp()
	}
	if _, err := os.Stat(ytdlpDir()); err != nil { // closed in the middle of that: the one before comes back
		os.Rename(ytdlpDir()+".old", ytdlpDir())
	}
	sweep(binDir, ".part", ".new", ".old")
	sweep(updateDir(), ".part")
	os.RemoveAll(cookieDir())
}

// sweep deletes the files and folders in dir whose names end so.
func sweep(dir string, endings ...string) {
	left, _ := os.ReadDir(dir)
	for _, e := range left {
		if slices.Contains(endings, filepath.Ext(e.Name())) {
			os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}

// renameFor is how long a rename that fails is tried again: an antivirus on Windows holds a file it
// has just seen, and until it lets go the file can't be renamed. (A variable for the tests.)
var renameFor = func() time.Duration {
	if runtime.GOOS == "windows" {
		return 5 * time.Second
	}
	return 0
}()

func renameTool(from, to string) error {
	err := os.Rename(from, to)
	for end := time.Now().Add(renameFor); err != nil && !errors.Is(err, fs.ErrNotExist) && time.Now().Before(end); {
		time.Sleep(100 * time.Millisecond)
		err = os.Rename(from, to)
	}
	return err
}

// unzipFiles takes a tool's programs out of its archive, wherever they are inside.
func unzipFiles(tool, archive string, want []string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	var found []*zip.File
	var out, all int64
	for _, w := range want {
		i := slices.IndexFunc(zr.File, func(f *zip.File) bool { return filepath.Base(f.Name) == exeName(w) && !f.FileInfo().IsDir() })
		if i < 0 {
			return fmt.Errorf("the archive has no %s", w)
		}
		found = append(found, zr.File[i])
		all += int64(zr.File[i].UncompressedSize64)
	}
	for i, f := range found {
		r, err := f.Open()
		if err != nil {
			return err
		}
		err = writeExe(counter{r, func(n int) { out += int64(n); tools.unpacked(tool, out, all) }}, newFile(want[i]))
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// untarFiles is unzipFiles for a .tar.xz. How far it is goes by the packed bytes: what's in it, and
// how big, only shows on the way.
func untarFiles(tool, archive string, want []string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	var in int64
	packed := counter{f, func(n int) { in += int64(n); tools.unpacked(tool, in, st.Size()) }}
	// Buffered: xz takes its input byte by byte, and straight from the file that was three quarters
	// of the time. ffmpeg's builds are packed with a 256 MB dictionary, twice the reader's default.
	xr, err := xz.ReaderConfig{DictCap: 1 << 28}.NewReader(bufio.NewReaderSize(packed, 1<<16))
	if err != nil {
		return err
	}
	tr := tar.NewReader(xr)
	for left := slices.Clone(want); len(left) > 0; {
		h, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("the archive has no %s", strings.Join(left, ", "))
		}
		if err != nil {
			return err
		}
		i := slices.IndexFunc(left, func(w string) bool { return exeName(w) == path.Base(h.Name) })
		if h.Typeflag != tar.TypeReg || i < 0 {
			continue
		}
		// Named by the list, not by the archive: nothing in it chooses where a file goes.
		if err := writeExe(tr, newFile(left[i])); err != nil {
			return err
		}
		left = slices.Delete(left, i, i+1)
	}
	return nil
}

// counter tells how many bytes have been read through it, with every read.
type counter struct {
	io.Reader
	add func(n int)
}

func (c counter) Read(b []byte) (int, error) {
	n, err := c.Reader.Read(b)
	c.add(n)
	return n, err
}

func extract(f *zip.File, dst string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	return writeExe(r, dst)
}

// writeExe writes a program (or a file next to it) out of an archive, runnable, and through to the
// disk: one that's only renamed can turn out empty after a power cut. It does so on the way, not all
// at the end: ТЯГА may live on a slow USB stick, and the page would show 100% for a minute.
func writeExe(r io.Reader, dst string) error {
	w, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	for err == nil {
		if _, err = io.CopyN(w, r, 32<<20); err == nil || err == io.EOF {
			if e := w.Sync(); e != nil {
				err = e
			}
		}
	}
	if e := w.Close(); err == io.EOF {
		err = e
	}
	return err
}
