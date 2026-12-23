package main

// Signing in to YouTube from ТЯГА itself, so nobody has to export cookies by hand.
//
// "Sign in to YouTube" on the page, in this order:
//  1. The browser you use (whatever opens links): if yt-dlp can read its cookies (Brave,
//     Firefox, most others) and you're signed in to YouTube there, ТЯГА remembers that
//     browser and reads its sign-in afresh before every download. A one-off copy would go
//     stale: YouTube keeps changing the cookies of an open browser, and an old copy stops
//     working after a while.
//  2. Not signed in there: Google's sign-in page opens in that browser (your saved password is
//     right there), and ТЯГА checks every few seconds until you're in. Nothing to close.
//  3. A browser yt-dlp can't read (Chrome and Edge lock their cookies on Windows since 2024; on
//     Linux a Chromium whose cookies are locked with the keyring, which yt-dlp's Linux build
//     can't open): ТЯГА's own sign-in window (runLogin, -login), a web view (Linux: an app
//     window of the browser) with its own data folder. It closes by itself once YouTube opens
//     with an account; then yt-dlp reads that folder (loginProfile, the same Chromium format as
//     Chrome's) into youtube-cookies.txt, which downloads use. The window has to be gone first:
//     while it's open, its cookie database is locked.
// A youtube-cookies.txt put next to the program by hand works too, as before.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Google's sign-in page, going on to YouTube once you're in.
const signInURL = "https://accounts.google.com/ServiceLogin?service=youtube&continue=https%3A%2F%2Fwww.youtube.com%2F"

var login struct {
	sync.Mutex
	open bool   // signing in is under way (a window, or waiting for the browser)
	msg  string // what came of the last try, for the page ("" = nothing to say)
	win  bool   // ТЯГА's own sign-in window is open
	step string // while open: "check" (reading the browser's sign-in), "page" (Google's page is open in the browser), "window" (ТЯГА's own window)
}

func setStep(s string) {
	login.Lock()
	login.step = s
	login.Unlock()
}

// startLogin signs in (see the top of the file). Clicked again while that's under way, it only
// brings ТЯГА's own sign-in window up again if that's what is open. It never opens YouTube in
// the browser a second time: a click while ТЯГА is still checking the browser's sign-in opened
// YouTube for someone who was signed in already (the owner, 22.11).
func startLogin() {
	if !canLogin {
		return
	}
	login.Lock()
	already, win := login.open, login.win
	if !already {
		login.open, login.msg = true, ""
	}
	login.Unlock()
	if already {
		if win {
			startLoginWindow() // the second copy finds the open one and brings it up
		}
		return
	}
	go func() { loginOver(signIn()) }()
}

// loginOver ends it, with what to tell the person ("" = signed in, or the window was closed
// before anything loaded). Once signed in, the downloads that failed for want of it go again.
func loginOver(msg string) {
	login.Lock()
	login.open, login.msg = false, msg
	login.Unlock()
	if msg == "" && signedIn() {
		retrySignIn()
	}
}

// signIn does the work of startLogin and returns what to tell the person ("" = signed in).
func signIn() string {
	if !tools.ready() {
		return "ТЯГА is still getting ready. Sign in again once it's done."
	}
	if b := defaultBrowser(); b != "" && browserReadable(b) {
		setStep("check")
		in, ok := browserSignedIn(b)
		if ok && !in {
			// Readable, but not signed in to YouTube there: the sign-in page in that browser.
			setStep("page")
			openURL(signInURL)
			for end := time.Now().Add(5 * time.Minute); time.Now().Before(end); {
				time.Sleep(3 * time.Second)
				if in, _ = browserSignedIn(b); in {
					break
				}
			}
			if !in {
				return "Didn't see you sign in to YouTube in " + browserName(b) + ". Sign in there, then click Sign in again."
			}
		}
		if in {
			os.WriteFile(signinFile(), []byte(b+"\n"), 0o644)
			logf("Signed in to YouTube: the sign-in comes from %s.", browserName(b))
			return ""
		}
		// Couldn't read it after all: ТЯГА's own window below.
	}
	if !hasLoginWindow() {
		return "ТЯГА takes the sign-in from a browser: install Firefox, sign in to YouTube in it and try again."
	}
	cmd := startLoginWindow()
	if cmd == nil {
		return "Couldn't open the sign-in window."
	}
	login.Lock()
	login.win, login.step = true, "window"
	login.Unlock()
	mu.Lock()
	helpers[cmd] = func() { killTree(cmd) } // (at Quit)
	mu.Unlock()
	cmd.Wait()
	mu.Lock()
	delete(helpers, cmd)
	mu.Unlock()
	login.Lock()
	login.win = false
	login.Unlock()
	return takeCookies()
}

func startLoginWindow() *exec.Cmd {
	cmd := exec.Command(selfExe, "-login") // (os.Executable may name a file that an update has moved aside)
	cmd.Dir = appDir
	cmd.Env = userEnviron()
	ownGroup(cmd)
	if err := cmd.Start(); err != nil {
		logf("Sign-in window: %v", err)
		return nil
	}
	return cmd
}

// browserReadable: Chrome and Edge are left out: on Windows their cookies can only be read by
// the browser itself (yt-dlp gets nothing), so trying would just wait for nothing.
func browserReadable(b string) bool { return b != "chrome" && b != "edge" }

// browserSignedIn reads the browser's cookies with yt-dlp (into a temporary file, removed
// right away) and says whether YouTube is signed in there. ok is false when they couldn't
// be read at all. The file holds every cookie of the browser: it's made in tyaga-data, for this
// user only (privateFile), not in the shared temp folder.
func browserSignedIn(b string) (in, ok bool) {
	tmp, err := privateFile("signin-check")
	if err != nil {
		return false, false
	}
	defer os.Remove(tmp)
	// No link: yt-dlp complains that a link is missing, but it still reads the cookies and
	// saves them to the --cookies file on the way out.
	cmd, over := askingYtdlp(append(cacheArgs(), "--ignore-config", "--no-plugin-dirs", "--cookies-from-browser", b, "--cookies", tmp)...)
	defer over()
	out, _ := cmd.CombinedOutput()
	s := string(out)
	if !strings.Contains(s, "Extracted ") || strings.Contains(s, "could not be decrypted") {
		logf("Sign-in: yt-dlp couldn't read %s's cookies:\n%s", b, s)
		return false, false
	}
	data, _ := os.ReadFile(tmp)
	return hasSignIn(data), true
}

// browserSource is the browser the sign-in comes from ("" = none, see signinFile).
func browserSource() string {
	b, _ := os.ReadFile(signinFile())
	return strings.TrimSpace(string(b))
}

// browserLostRe: yt-dlp couldn't read the browser's cookies, in its own words or its database's.
var browserLostRe = regexp.MustCompile(`(?i)\bcookies? database\b|\bcookies\.sqlite\b|[\\/]cookies'|\bDPAPI\b|\bnot a database\b|\bdatabase (?:is locked|disk image is malformed)\b`)

// forgetBrowser forgets the browser the sign-in comes from when that's what yt-dlp's error is about:
// it was uninstalled since, or keeps its cookies to itself now. Nothing could be downloaded any more,
// whether it needs a sign-in or not. args is how yt-dlp was started. True: the same can be asked
// again, without a sign-in (most videos need none, and for one that does the page offers it).
func forgetBrowser(args []string, said string) bool {
	if !slices.Contains(args, "--cookies-from-browser") || !browserLostRe.MatchString(said) {
		return false
	}
	if b := browserSource(); b != "" && os.Remove(signinFile()) == nil {
		logf("Sign-in: %s's cookies can't be read any more, going on without: %s", browserName(b), said)
		login.Lock()
		login.msg = "ТЯГА can't read the sign-in from your browser any more. Sign in again if a video asks for it."
		login.Unlock()
	}
	return browserSource() == ""
}

// signinFile remembers which browser to read the sign-in from.
func signinFile() string { return filepath.Join(dataDir, "youtube-signin.txt") }

func browserName(b string) string {
	if n, ok := map[string]string{"brave": "Brave", "firefox": "Firefox", "chrome": "Chrome", "edge": "Edge",
		"vivaldi": "Vivaldi", "opera": "Opera", "chromium": "Chromium", "whale": "Whale"}[b]; ok {
		return n
	}
	return b
}

// takeCookies turns the sign-in window's cookies into youtube-cookies.txt.
// It returns what to tell the person, or "" when it worked.
func takeCookies() string {
	if !tools.ready() {
		return "ТЯГА is still getting ready. Sign in again once it's done."
	}
	if !dirExists(loginProfile()) {
		return "" // the window was closed before anything loaded: nothing to say
	}
	tmp, err := privateFile("signin-window")
	if err != nil {
		logf("Sign-in: %v", err)
		return "Couldn't save the sign-in next to the program."
	}
	defer os.Remove(tmp)
	// No link: yt-dlp complains that a link is missing, but it still reads the cookies and
	// saves them to the --cookies file on the way out.
	cmd, over := askingYtdlp(append(cacheArgs(), "--ignore-config", "--no-plugin-dirs", "--cookies-from-browser", loginCookies(), "--cookies", tmp)...)
	defer over()
	out, _ := cmd.CombinedOutput()
	data, _ := os.ReadFile(tmp)
	if !hasSignIn(data) {
		if s := string(out); strings.Contains(s, "ERROR") && !strings.Contains(s, "provide at least one URL") {
			logf("Sign-in: yt-dlp couldn't read the cookies:\n%s", s)
			return "Couldn't take the sign-in from that window. Try once more."
		}
		return "Not signed in: the window was closed before YouTube opened with your account."
	}
	if err := os.Rename(tmp, cookiesFile); err != nil {
		logf("Sign-in: %v", err)
		return "Couldn't save the sign-in next to the program."
	}
	cookieGen.Add(1)
	logf("Signed in to YouTube.")
	return ""
}

// hasSignIn: does a cookies.txt hold a signed-in YouTube session (not just a visit)?
func hasSignIn(data []byte) bool {
	for _, l := range strings.Split(string(data), "\n") {
		f := strings.Split(strings.TrimPrefix(l, "#HttpOnly_"), "\t")
		if len(f) == 7 && strings.HasSuffix(f[0], "youtube.com") &&
			(f[5] == "SAPISID" || f[5] == "__Secure-3PSID" || f[5] == "LOGIN_INFO") {
			return true
		}
	}
	return false
}

// signedIn: is the sign-in taken from a browser, or is there a cookies file with a signed-in YouTube session? Read again only when the
// file changes (yt-dlp rewrites it after every download).
var signedCache struct {
	sync.Mutex
	stamp string
	in    bool
}

func signedIn() bool {
	if browserSource() != "" {
		return true
	}
	st, err := os.Stat(cookiesFile)
	if err != nil {
		return false
	}
	stamp := st.ModTime().String() + "|" + filepath.Base(cookiesFile)
	signedCache.Lock()
	defer signedCache.Unlock()
	if signedCache.stamp != stamp {
		data, _ := os.ReadFile(cookiesFile)
		signedCache.stamp, signedCache.in = stamp, hasSignIn(data)
	}
	return signedCache.in
}

// logout forgets the sign-in: which browser it came from, the cookies file and the sign-in
// window's data. (Your browser stays signed in, of course.)
func logout() {
	login.Lock()
	open := login.open
	login.msg = ""
	login.Unlock()
	os.Remove(signinFile())
	os.Remove(cookiesFile)
	cookieGen.Add(1)
	if canLogin && !open {
		os.RemoveAll(loginDir())
	}
	logf("Signed out of YouTube.")
}

// loginState is what the page gets about signing in.
func loginState() map[string]any {
	login.Lock()
	defer login.Unlock()
	via := ""
	if b := browserSource(); b != "" {
		via = browserName(b)
	}
	return map[string]any{"can": canLogin, "open": login.open, "step": login.step, "in": signedIn(), "via": via, "msg": login.msg}
}

// Each yt-dlp run gets its own copy of the cookies file. yt-dlp writes the cookies back when it
// ends (YouTube renews some of them), straight into the file: another yt-dlp starting at that
// moment (a second download, a link's preview) read it half-written and went without the
// sign-in. What a run wrote back then replaces the file in one step (a rename), unless the
// person signed in or out meanwhile (cookieGen): YouTube's renewed cookies keep the sign-in alive.
var (
	cookieGen  atomic.Int64 // signed in or out: a run's old copy must not come back over it
	cookieRuns atomic.Int64
	cookieMu   sync.Mutex
)

// cookieDir is where they are. What's in there goes with the runs that use it: at Quit (stopAll), and
// at start what a crash left (sweepLeftovers).
func cookieDir() string { return filepath.Join(dataDir, "cookies-runs") }

// privateFile makes a cookies file with no cookies in it, for yt-dlp to write a sign-in into, and
// returns its path: in cookieDir, and only this user can read it (yt-dlp keeps the mode of a file that's
// there). It has the first line of such a file: yt-dlp reads it before it writes, and with an empty one
// it only says that's no cookies file.
func privateFile(name string) (string, error) {
	if err := os.MkdirAll(cookieDir(), 0o700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(cookieDir(), name+"-*.txt")
	if err != nil {
		return "", err
	}
	f.Chmod(0o600)
	_, err = f.WriteString("# Netscape HTTP Cookie File\n")
	return f.Name(), errors.Join(err, f.Close())
}

// cookieRun: the copy of the cookies file for one yt-dlp run, and what to call when it has
// ended. "" when there's no cookies file.
func cookieRun() (string, func()) {
	data, err := os.ReadFile(cookiesFile)
	if err != nil || !hasSignIn(data) {
		return "", func() {}
	}
	os.MkdirAll(cookieDir(), 0o700)
	p := filepath.Join(cookieDir(), fmt.Sprintf("%d.txt", cookieRuns.Add(1)))
	if os.WriteFile(p, data, 0o600) != nil {
		return "", func() {}
	}
	gen := cookieGen.Load()
	return p, func() {
		cookieMu.Lock()
		defer cookieMu.Unlock()
		if b, _ := os.ReadFile(p); hasSignIn(b) && cookieGen.Load() == gen && fileExists(cookiesFile) && os.Rename(p, cookiesFile) == nil {
			return
		}
		os.Remove(p)
	}
}
