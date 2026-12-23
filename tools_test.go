package main

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ulikunitz/xz"
)

// ffmpeg's Linux builds are a .tar.xz with bin/ffmpeg and bin/ffprobe inside a folder: both come
// out into bin, runnable and still under other names; the rest is left in the archive.
func TestUntarFiles(t *testing.T) {
	old := binDir
	defer func() { binDir = old }()
	binDir = t.TempDir()

	var buf bytes.Buffer
	xw, err := xz.NewWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(xw)
	add := func(name, body string, kind byte) {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: kind})
		tw.Write([]byte(body))
	}
	tw.WriteHeader(&tar.Header{Name: "ffmpeg-master-latest-linux64-gpl/bin/", Mode: 0o755, Typeflag: tar.TypeDir})
	add("ffmpeg-master-latest-linux64-gpl/bin/"+exeName("ffmpeg"), "ffmpeg", tar.TypeReg)
	add("ffmpeg-master-latest-linux64-gpl/bin/"+exeName("ffplay"), "ffplay", tar.TypeReg)
	add("ffmpeg-master-latest-linux64-gpl/bin/"+exeName("ffprobe"), "ffprobe", tar.TypeReg)
	add("ffmpeg-master-latest-linux64-gpl/LICENSE.txt", "GPL", tar.TypeReg)
	tw.Close()
	xw.Close()
	archive := filepath.Join(t.TempDir(), "ffmpeg.tar.xz")
	os.WriteFile(archive, buf.Bytes(), 0o644)

	if err := untarFiles("ffmpeg", archive, []string{"ffmpeg", "ffprobe"}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"ffmpeg", "ffprobe"} {
		b, err := os.ReadFile(newFile(n))
		if err != nil || string(b) != n {
			t.Errorf("%s: %q, %v", n, b, err)
		}
		if st, _ := os.Stat(newFile(n)); runtime.GOOS != "windows" && st.Mode()&0o111 == 0 {
			t.Errorf("%s is not runnable: %v", n, st.Mode())
		}
	}
	if es, _ := os.ReadDir(binDir); len(es) != 2 {
		t.Errorf("only the files asked for come out: %v", es)
	}
	if err := untarFiles("deno", archive, []string{"deno"}); err == nil {
		t.Error("a file the archive doesn't have should be an error")
	}
}

// Every system ТЯГА is released for gets all three tools from their releases.
func TestAssets(t *testing.T) {
	for _, f := range []func() (asset, bool){ffmpegAsset, denoAsset} {
		a, ok := f()
		if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
			continue
		}
		if !ok || a.url == "" || a.sums == "" {
			t.Errorf("no download for %s/%s: %+v", runtime.GOOS, runtime.GOARCH, a)
		}
	}
	if _, ok := ytdlpUnpacked(); !ok && (runtime.GOOS == "windows" || runtime.GOOS == "linux") {
		t.Errorf("no unpacked yt-dlp for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	t.Setenv("FAKE_YTDLP", "1") // the stand
	if _, ok := ffmpegAsset(); ok && runtime.GOOS != "windows" {
		t.Error("the Linux stand must not download anything")
	}
}

// The real ffmpeg and Deno for this system: downloaded, checked against their checksums, unpacked, and they run.
func TestLiveToolDownloads(t *testing.T) {
	if os.Getenv("TYAGA_LIVE") == "" {
		t.Skip("TYAGA_LIVE=1 to download the real ffmpeg and Deno")
	}
	old := binDir
	defer func() { binDir = old }()
	binDir = t.TempDir()
	saved := [2]string{tools.ffmpeg, tools.deno}
	defer func() { tools.ffmpeg, tools.deno = saved[0], saved[1] }()
	for _, tool := range []pack{ffmpegPack, denoPack} {
		if err := tool.get(context.Background()); err != nil {
			t.Fatalf("%s: %v", tool.name, err)
		}
		if !tool.inBin() {
			t.Errorf("%s isn't whole", tool.name)
		}
		for _, f := range tool.files {
			out, err := tryTool(binFile(f), tool.version)
			if err != nil {
				t.Fatalf("%s doesn't run: %v", f, err)
			}
			t.Logf("%s: %s", f, strings.SplitN(out, "\n", 2)[0])
		}
	}
}

// An archive whose entries point outside bin ("../", an absolute path) can't put a file there.
func TestUntarFilesStaysInBin(t *testing.T) {
	old := binDir
	defer func() { binDir = old }()
	root := t.TempDir()
	binDir = filepath.Join(root, "bin")
	os.MkdirAll(binDir, 0o755)
	var buf bytes.Buffer
	xw, _ := xz.NewWriter(&buf)
	tw := tar.NewWriter(xw)
	for _, name := range []string{"../" + exeName("ffmpeg"), "/tmp/" + exeName("ffprobe"), "x/../../" + exeName("ffmpeg")} {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: 4, Typeflag: tar.TypeReg})
		tw.Write([]byte("evil"))
	}
	tw.Close()
	xw.Close()
	archive := filepath.Join(root, "a.tar.xz")
	os.WriteFile(archive, buf.Bytes(), 0o644)
	untarFiles("ffmpeg", archive, []string{"ffmpeg", "ffprobe"})
	if es, _ := os.ReadDir(root); len(es) != 2 { // bin and the archive
		t.Fatalf("a file got out of bin: %v", es)
	}
	for _, n := range []string{"ffmpeg", "ffprobe"} { // by their names they're these: into bin
		if b, _ := os.ReadFile(newFile(n)); string(b) != "evil" {
			t.Errorf("%s should be in bin: %q", n, b)
		}
	}
}

// Programs ТЯГА starts get the user's environment, not what ТЯГА set for its own window (gtkEnv):
// a value it had comes back, one it didn't have stays unset.
func TestUserEnviron(t *testing.T) {
	t.Setenv("TYAGA_TEST_HAD", "user")
	os.Unsetenv("TYAGA_TEST_NEW")
	defer os.Unsetenv("TYAGA_TEST_NEW")
	defer func() {
		ownEnvMu.Lock()
		delete(ownEnv, "TYAGA_TEST_HAD")
		delete(ownEnv, "TYAGA_TEST_NEW")
		ownEnvMu.Unlock()
	}()
	setOwnEnv("TYAGA_TEST_HAD", "tyaga")
	setOwnEnv("TYAGA_TEST_HAD", "tyaga again") // the first value before ТЯГА's is the user's
	setOwnEnv("TYAGA_TEST_NEW", "tyaga")
	if os.Getenv("TYAGA_TEST_HAD") != "tyaga again" || os.Getenv("TYAGA_TEST_NEW") != "tyaga" {
		t.Fatal("ТЯГА's own environment wasn't set")
	}
	env := userEnviron()
	if !slices.Contains(env, "TYAGA_TEST_HAD=user") {
		t.Error("the user's value didn't come back")
	}
	for _, kv := range env {
		if kv == "TYAGA_TEST_HAD=tyaga again" || kv == "TYAGA_TEST_NEW=tyaga" {
			t.Errorf("ТЯГА's own value reached a program it starts: %s", kv)
		}
	}
	if !slices.Contains(toolEnv(), "TYAGA_TEST_HAD=user") {
		t.Error("yt-dlp's environment isn't the user's")
	}
}

// "212 of 291 MB": the bytes of everything being downloaded, added up; nothing while one of the
// sizes isn't known, or the sum would grow under the reader's eyes.
func TestSetupBytes(t *testing.T) {
	var set toolSet
	check := func(when string, got, size int64) {
		t.Helper()
		if s, _, _ := set.state(); s.Got != got || s.Size != size {
			t.Errorf("%s: %d of %d, want %d of %d", when, s.Got, s.Size, got, size)
		}
	}
	check("nothing to download", 0, 0)
	set.begin("ffmpeg")
	set.begin("deno")
	set.got("ffmpeg", 60, 200)
	check("Deno's size isn't known", 0, 0)
	set.got("deno", 10, 50)
	check("both known", 70, 250)
	set.got("ffmpeg", 200, 200)
	check("ffmpeg is here", 210, 250)
	set.dropPart("deno")
	check("Deno given up", 200, 200)
	b, _ := json.Marshal(toolSetup{Got: 1, Size: 2})
	if !strings.Contains(string(b), `"got":1,"size":2`) {
		t.Errorf("as the page gets it: %s", b)
	}
}

// Retry on the page wakes the waiting up at once; pressed twice, it's still one try, and with
// nothing wrong it's none.
func TestRetrySetup(t *testing.T) {
	defer func() { tools.err, tools.busy = "", false }()
	for _, c := range []struct {
		wrong string
		tries int
	}{{setupOffline, 1}, {"", 0}} {
		tools.err = c.wrong
		retrySetup()
		retrySetup()
		if n := len(setupAgain); n != c.tries {
			t.Errorf("with %q on the page, two clicks are %d tries, want %d", c.wrong, n, c.tries)
		}
		for len(setupAgain) > 0 {
			<-setupAgain
		}
	}
}
