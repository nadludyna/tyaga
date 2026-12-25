package app

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"v2.7.6", "v2.7.5", true},
		{"v2.10.0", "v2.9.9", true},
		{"v3.0.0", "v2.99.99", true},
		{"v2.7.5", "v2.7.5", false},
		{"v2.7.4", "v2.7.5", false},
		{"v2.7.6", "dev", false}, // go run, the stand: never updated
		{"dev", "v2.7.5", false},
		{"v2.7", "v2.6.0", false},
		{"v2.7.x", "v2.6.0", false},
	} {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// packProgram makes a release archive as the release workflow does: tyaga/<program> inside.
func packProgram(t *testing.T, body string) []byte {
	var b bytes.Buffer
	name := "tyaga/" + exeName("tyaga")
	if strings.HasSuffix(updateArchive("v"), ".zip") {
		zw := zip.NewWriter(&b)
		w, _ := zw.Create(name)
		w.Write([]byte(body))
		zw.Close()
		return b.Bytes()
	}
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "tyaga/", Typeflag: tar.TypeDir, Mode: 0o755})
	tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(body))})
	tw.Write([]byte(body))
	tw.Close()
	gz.Close()
	return b.Bytes()
}

// fakeTyagaRelease is GitHub's API and download for one release; digest "" is the archive's own.
func fakeTyagaRelease(t *testing.T, tag string, archive []byte, digest string) {
	if digest == "" {
		h := sha256.Sum256(archive)
		digest = "sha256:" + hex.EncodeToString(h[:])
	}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": []map[string]string{
				{"name": "tyaga-" + tag + "-other-arch.zip", "browser_download_url": srv.URL + "/other", "digest": digest},
				{"name": updateArchive(tag), "browser_download_url": srv.URL + "/file", "digest": digest},
			}})
		case "/file":
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	old := latestRelease
	latestRelease = srv.URL + "/latest"
	t.Cleanup(func() { latestRelease = old })
}

// updateSandbox: this program is v2.7.5, its file and its tyaga-data are in a temp folder.
func updateSandbox(t *testing.T) (exe string) {
	dir := t.TempDir()
	exe = filepath.Join(dir, exeName("tyaga"))
	os.WriteFile(exe, []byte("old"), 0o755)
	oldData, oldVersion, oldExe := dataDir, version, selfExe
	dataDir, version, selfExe = filepath.Join(dir, "tyaga-data"), "v2.7.5", exe
	upd.tag = ""
	t.Cleanup(func() { dataDir, version, selfExe, upd.tag = oldData, oldVersion, oldExe, "" })
	return exe
}

func TestUpdate(t *testing.T) {
	exe := updateSandbox(t)
	fakeTyagaRelease(t, "v2.7.6", packProgram(t, "new"), "")
	if err := checkUpdate(); err != nil {
		t.Fatal(err)
	}
	if updateReady() != "v2.7.6" {
		t.Fatalf("the tray offers %q, want v2.7.6", updateReady())
	}
	if !applyUpdate() {
		t.Fatal("not applied")
	}
	if b, _ := os.ReadFile(exe); string(b) != "new" {
		t.Errorf("the program is %q after the update, want the new one", b)
	}
	if updateReady() != "" || fileExists(updateExe()) || fileExists(updateTag()) {
		t.Error("the update is still waiting after it went in")
	}
	if b, _ := os.ReadFile(updateOld()); string(b) != "old" {
		t.Errorf("the replaced program is %q, want it kept aside until the next start", b)
	}
	if applyUpdate() || fileExists(updateOld()) {
		t.Error("the next start applied something again, or left the old program")
	}
}

// A new version is said in a desktop notification, and the window's Update button restarts into
// it only when there's one and nothing downloads.
func TestUpdateFromWindow(t *testing.T) {
	updateSandbox(t)
	var told []string
	oldNotice := desktopNotice
	desktopNotice = func(title, text string) { told = append(told, title) }
	t.Cleanup(func() { desktopNotice = oldNotice })
	h := handler("tok")
	click := func() string {
		req := httptest.NewRequest("POST", "/api/update", strings.NewReader("{}"))
		req.Header.Set("X-Token", "tok")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var r struct{ Error string }
		json.NewDecoder(rec.Body).Decode(&r)
		return r.Error
	}
	if e := click(); e != "There's no new version to update to." {
		t.Errorf("with no update, the button says %q", e)
	}
	fakeTyagaRelease(t, "v2.7.6", packProgram(t, "new"), "")
	if err := checkUpdate(); err != nil {
		t.Fatal(err)
	}
	if len(told) != 1 || told[0] != "ТЯГА v2.7.6 is out" {
		t.Errorf("notifications: %q, want one about v2.7.6", told)
	}
	if err := checkUpdate(); err != nil || len(told) != 1 {
		t.Errorf("the same version again: %v, notifications %q", err, told)
	}
	mu.Lock()
	saved := jobs
	jobs = []*Job{{ID: 1, Status: "running"}}
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); jobs = saved; mu.Unlock() })
	if e := click(); e != "Wait for the downloads to finish, then update." {
		t.Errorf("while downloading, the button says %q", e)
	}
}

func TestUpdateRefused(t *testing.T) {
	exe := updateSandbox(t)
	// The download isn't the file GitHub lists: nothing is staged.
	fakeTyagaRelease(t, "v2.7.6", packProgram(t, "evil"), "sha256:"+strings.Repeat("0", 64))
	if err := checkUpdate(); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("a wrong checksum: %v", err)
	}
	if updateReady() != "" || applyUpdate() {
		t.Error("a file with the wrong checksum was offered or applied")
	}
	// Not newer: nothing downloaded.
	fakeTyagaRelease(t, "v2.7.5", packProgram(t, "same"), "")
	if err := checkUpdate(); err != nil || updateReady() != "" || fileExists(updateExe()) {
		t.Errorf("the same version was downloaded (%v)", err)
	}
	// A version waiting that isn't newer any more (ТЯГА was replaced by hand): cleared away.
	os.MkdirAll(updateDir(), 0o755)
	os.WriteFile(updateExe(), []byte("older"), 0o755)
	os.WriteFile(updateTag(), []byte("v2.7.4"), 0o644)
	if applyUpdate() || fileExists(updateExe()) {
		t.Error("an older version went in, or was left waiting")
	}
	if b, _ := os.ReadFile(exe); string(b) != "old" {
		t.Errorf("the program is %q, want it untouched", b)
	}
}

// The real release: an older ТЯГА finds it, its checksum matches, and what's unpacked runs.
// Off by default (needs the internet): TYAGA_LIVE=1 go test ./app -run Live -v
func TestLiveUpdate(t *testing.T) {
	if os.Getenv("TYAGA_LIVE") == "" {
		t.Skip("set TYAGA_LIVE=1 to ask the real GitHub")
	}
	updateSandbox(t)
	version = "v0.0.1"
	if err := checkUpdate(); err != nil {
		t.Fatal(err)
	}
	if !newer(updateReady(), "v2.7.4") {
		t.Fatalf("found %q, want the latest release", updateReady())
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		return
	}
	out, err := exec.Command(updateExe(), "-version").Output()
	if err != nil || strings.TrimSpace(string(out)) != "ТЯГА "+updateReady() {
		t.Errorf("the new program says %q (%v), want ТЯГА %s", out, err, updateReady())
	}
}
