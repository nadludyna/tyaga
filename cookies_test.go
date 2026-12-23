package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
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

// TestTakeCookies: the sign-in window was closed once YouTube opened with an account; yt-dlp
// reads its profile (a folder) into youtube-cookies.txt, and ТЯГА is signed in.
func TestTakeCookies(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in yt-dlp is a shell script")
	}
	savedData, savedFile, savedYtdlp, savedOK := dataDir, cookiesFile, tools.ytdlp, tools.ok
	t.Cleanup(func() { dataDir, cookiesFile, tools.ytdlp, tools.ok = savedData, savedFile, savedYtdlp, savedOK })
	t.Chdir(t.TempDir())
	dataDir = t.TempDir()
	cookiesFile = filepath.Join(dataDir, "youtube-cookies.txt")
	// yt-dlp as it is with --cookies-from-browser: the browser's cookies into the --cookies file.
	fake := filepath.Join(t.TempDir(), "yt-dlp")
	os.WriteFile(fake, []byte("#!/bin/sh\nwhile [ $# -gt 0 ]; do if [ \"$1\" = --cookies ]; then shift; "+
		"printf '.youtube.com\\tTRUE\\t/\\tTRUE\\t0\\tSAPISID\\tx\\n' > \"$1\"; fi; shift; done\n"), 0o755)
	tools.ytdlp, tools.ok = fake, true

	if msg := takeCookies(); msg != "" || signedIn() {
		t.Fatalf("no window profile yet: nothing to take, nothing to say (%q)", msg)
	}
	os.MkdirAll(loginProfile(), 0o700) // the window loaded Google's page
	if msg := takeCookies(); msg != "" {
		t.Fatalf("taking the sign-in: %q", msg)
	}
	if !signedIn() {
		t.Error("the sign-in window's cookies didn't become youtube-cookies.txt")
	}
}

// Reading a sign-in with yt-dlp goes as every other run of it: without the person's own config and
// plugins (one with --quiet, and the browser "couldn't be read"; one with a list of links, and they were
// downloaded), and not for ever when yt-dlp hangs: Sign in did nothing any more until the next start.
func TestSignInRuns(t *testing.T) {
	runs := standInYtdlp(t, `[ ! -e "$0.hangs" ] || exec sleep 5
while [ $# -gt 0 ]; do if [ "$1" = --cookies ]; then printf '.youtube.com\tTRUE\t/\tTRUE\t0\tSAPISID\tx\n' > "$2"; fi; shift; done
echo "Extracted 1 cookies from firefox"`)
	saved := askLimit
	t.Cleanup(func() { askLimit = saved })
	t.Chdir(t.TempDir())
	os.MkdirAll(loginProfile(), 0o700)
	reads := map[string]func() bool{
		"the browser's":        func() bool { in, ok := browserSignedIn("firefox"); return in && ok },
		"the sign-in window's": func() bool { return takeCookies() == "" },
	}
	for whose, read := range reads {
		if !read() {
			t.Errorf("%s sign-in wasn't read", whose)
		}
	}
	for _, args := range runs() {
		if !slices.Contains(args, "--ignore-config") || !slices.Contains(args, "--no-plugin-dirs") {
			t.Errorf("with the person's config and plugins: %q", args)
		}
	}
	os.WriteFile(tools.ytdlp+".hangs", nil, 0o644)
	askLimit = 100 * time.Millisecond
	for whose, read := range reads {
		if from := time.Now(); read() || time.Since(from) > 2*time.Second {
			t.Errorf("%s: with a yt-dlp that hangs it took %v", whose, time.Since(from))
		}
	}
}

// Both ways to sign in with the real yt-dlp: what it makes of the file it's given can't be seen with a
// stand-in. (Given an empty one it says "does not look like a Netscape format cookies file" and saves
// nothing: nobody could sign in, whatever browser they had.) Skipped where it isn't installed (CI has it).
func TestSignInForReal(t *testing.T) {
	standInYtdlp(t, "")
	ytdlp, err := exec.LookPath("yt-dlp")
	python, err2 := exec.LookPath("python3")
	if err != nil || err2 != nil {
		t.Skip("yt-dlp or python3 is not installed")
	}
	tools.ytdlp = ytdlp
	t.Chdir(t.TempDir())
	sql := func(db string, does ...string) {
		t.Helper()
		os.MkdirAll(filepath.Dir(db), 0o700)
		code := "import sqlite3, sys\nc = sqlite3.connect(sys.argv[1])\nfor s in sys.argv[2:]: c.execute(s)\nc.commit()"
		if out, err := exec.Command(python, append([]string{"-c", code, db}, does...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	profile := t.TempDir()
	firefox := filepath.Join(profile, "cookies.sqlite")
	sql(firefox, "CREATE TABLE moz_cookies (name, value, host, path, expiry, isSecure)",
		"INSERT INTO moz_cookies VALUES ('PREF', 'x', '.youtube.com', '/', 2000000000, 1)")
	if in, ok := browserSignedIn("firefox:" + profile); in || !ok {
		t.Errorf("a browser not signed in to YouTube: signed in %v, could be read %v", in, ok)
	}
	sql(firefox, "INSERT INTO moz_cookies VALUES ('SAPISID', 'x', '.youtube.com', '/', 2000000000, 1)")
	if in, ok := browserSignedIn("firefox:" + profile); !in || !ok {
		t.Errorf("a browser signed in to YouTube: signed in %v, could be read %v", in, ok)
	}

	sql(filepath.Join(loginProfile(), "Cookies"), "CREATE TABLE meta (key, value)", "INSERT INTO meta VALUES ('version', '24')",
		"CREATE TABLE cookies (host_key, name, value, encrypted_value, path, expires_utc, is_secure)",
		"INSERT INTO cookies VALUES ('.youtube.com', 'SAPISID', 'x', '', '/', 13644473600000000, 1)")
	if msg := takeCookies(); msg != "" || !signedIn() {
		t.Errorf("the sign-in window's: signed in %v, it says %q", signedIn(), msg)
	}
	if st, err := os.Stat(cookiesFile); err != nil || st.Mode().Perm()&0o077 != 0 {
		t.Errorf("others may read the sign-in: %v, %v", st.Mode(), err)
	}
}
