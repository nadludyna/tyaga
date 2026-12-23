package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
)

// A release like yt-dlp's: the zip (yt-dlp.exe and _internal\) and the checksum list.
func fakeRelease(t *testing.T, files map[string]string) (zipBytes []byte, sum string) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	zw.Close()
	h := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(h[:])
}

// setupUnpackedYtdlp brings the newest release into bin and returns the program in it.
func setupUnpackedYtdlp(b ytdlpBuild) (string, error) {
	err := b.update(context.Background())
	return filepath.Join(ytdlpDir(), b.exe), err
}

func TestUnpackedYtdlp(t *testing.T) {
	for _, b := range []ytdlpBuild{{"yt-dlp_win.zip", "yt-dlp.exe"}, {"yt-dlp_linux.zip", "yt-dlp_linux"}} {
		t.Run(b.zip, func(t *testing.T) { testUnpackedYtdlp(t, b) })
	}
}

func testUnpackedYtdlp(t *testing.T, b ytdlpBuild) {
	oldBin, oldRel, oldExe := binDir, ytdlpRelease, tools.ytdlp
	defer func() { binDir, ytdlpRelease, tools.ytdlp = oldBin, oldRel, oldExe }()
	binDir, tools.ytdlp = t.TempDir(), ""

	var archive []byte
	var sums string
	var zipGets atomic.Int32
	down := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down {
			http.Error(w, "no", http.StatusBadGateway)
			return
		}
		switch r.URL.Path {
		case "/SHA2-256SUMS":
			w.Write([]byte(sums))
		case "/" + b.zip:
			zipGets.Add(1)
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ytdlpRelease = srv.URL + "/"
	release := func(version string) {
		var sum string
		archive, sum = fakeRelease(t, map[string]string{b.exe: "exe " + version, "_internal/base_library.zip": "lib " + version})
		sums = "1111111111111111111111111111111111111111111111111111111111111111  yt-dlp.exe\n" + sum + "  " + b.zip + "\n"
	}
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }

	// The first start: installed; the one-file yt-dlp of before goes.
	oneFile := filepath.Join(binDir, exeName("yt-dlp"))
	os.WriteFile(oneFile, []byte("old one-file"), 0o755)
	release("1")
	exe, err := setupUnpackedYtdlp(b)
	if err != nil || read(exe) != "exe 1" || read(filepath.Join(ytdlpDir(), "_internal", "base_library.zip")) != "lib 1" {
		t.Fatalf("not installed: %v, %q", err, read(exe))
	}
	if fileExists(oneFile) {
		t.Error("the old one-file yt-dlp should be gone")
	}
	// The next start, no new release: nothing downloaded.
	if _, err := setupUnpackedYtdlp(b); err != nil || zipGets.Load() != 1 {
		t.Errorf("downloaded again without a new release (%d), %v", zipGets.Load(), err)
	}
	// A new release: brought up to date, nothing of the old one left over.
	release("2")
	if exe, err := setupUnpackedYtdlp(b); err != nil || read(exe) != "exe 2" {
		t.Errorf("not updated: %v, %q", err, read(exe))
	}
	if dirExists(ytdlpDir()+".old") || dirExists(ytdlpDir()+".new") {
		t.Error("the swap left a folder behind")
	}
	// Offline: what's there stays.
	down = true
	if exe, err := setupUnpackedYtdlp(b); !isLost(err) || read(exe) != "exe 2" || ytdlpNow() != exe {
		t.Errorf("offline: %v, %q", err, read(exe))
	}
	down = false

	// A damaged download on a first install: an error (the old way takes over), nothing half-made.
	os.RemoveAll(ytdlpDir())
	release("3")
	sums = "2222222222222222222222222222222222222222222222222222222222222222  " + b.zip + "\n"
	if _, err := setupUnpackedYtdlp(b); err == nil || dirExists(ytdlpDir()) {
		t.Errorf("a checksum mismatch should fail and leave nothing: %v", err)
	}

	// An archive with a name pointing outside the folder is refused.
	names := []string{"../escaped.txt", "x/../../escaped.txt", "/escaped.txt"}
	if runtime.GOOS == "windows" {
		names = append(names, `..\escaped.txt`, `C:\escaped.txt`, "C:escaped.txt")
	}
	for _, name := range names {
		evil, sum := fakeRelease(t, map[string]string{b.exe: "x", name: "x"})
		archive, sums = evil, sum+"  "+b.zip+"\n"
		if _, err := setupUnpackedYtdlp(b); err == nil {
			t.Errorf("an archive with %q in it should be refused", name)
		}
	}
	if fileExists(filepath.Join(binDir, "escaped.txt")) || fileExists(filepath.Join(filepath.Dir(binDir), "escaped.txt")) {
		t.Error("a file got out of the folder")
	}
}
