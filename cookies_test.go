package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCookieRun: each yt-dlp run reads its own copy of the sign-in, and what it wrote back
// (YouTube's renewed cookies) replaces the file whole; unless the person signed out (or in)
// meanwhile: then the old sign-in must not come back.
func TestCookieRun(t *testing.T) {
	savedData, savedFile := dataDir, cookiesFile
	dataDir = t.TempDir()
	cookiesFile = filepath.Join(dataDir, "youtube-cookies.txt")
	t.Cleanup(func() { dataDir, cookiesFile = savedData, savedFile })
	line := func(v string) string { return ".youtube.com\tTRUE\t/\tTRUE\t0\tSAPISID\t" + v + "\n" }
	os.WriteFile(cookiesFile, []byte(line("old")), 0o600)

	a, doneA := cookieRun()
	b, doneB := cookieRun()
	if a == "" || b == "" || a == b || a == cookiesFile {
		t.Fatalf("each run needs its own copy: %q, %q", a, b)
	}
	os.WriteFile(a, []byte(line("renewed")), 0o600) // yt-dlp writing back as it ends
	doneA()
	if got, _ := os.ReadFile(cookiesFile); !strings.Contains(string(got), "renewed") {
		t.Errorf("the renewed cookies didn't reach the file: %q", got)
	}
	if _, err := os.Stat(a); err == nil {
		t.Errorf("the run's copy is still there")
	}
	doneB() // the other run ends later with what it read: the file takes it, still signed in
	if got, _ := os.ReadFile(cookiesFile); !hasSignIn(got) {
		t.Errorf("signed out by a run ending: %q", got)
	}

	c, doneC := cookieRun()
	logout()
	os.WriteFile(c, []byte(line("stale")), 0o600)
	doneC()
	if fileExists(cookiesFile) {
		t.Errorf("signed out, but a run brought the sign-in back")
	}
	if _, err := os.Stat(c); err == nil {
		t.Errorf("the run's copy is still there after sign-out")
	}
	if p, _ := cookieRun(); p != "" {
		t.Errorf("a copy with no sign-in at all: %q", p)
	}
}
