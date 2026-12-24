//go:build linux

package app

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/nadludyna/tyaga/winres"
)

// The sign-in window closes once it gets to YouTube (Google sends it there only when you're in),
// and not on Google's own pages.
func TestWatchSignIn(t *testing.T) {
	toBrowser, fromTyaga := io.Pipe()
	fromBrowser, toTyaga := io.Pipe()
	done := make(chan struct{})
	go func() { watchSignIn(fromTyaga, fromBrowser); close(done) }()
	rd := bufio.NewReader(toBrowser)
	next := func() map[string]any {
		b, err := rd.ReadBytes(0)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		json.Unmarshal(bytes.TrimSuffix(b, []byte{0}), &m)
		return m
	}
	if m := next(); m["method"] != "Target.setDiscoverTargets" {
		t.Fatalf("first it asks to hear about pages: %v", m)
	}
	page := func(u string) {
		b, _ := json.Marshal(map[string]any{"method": "Target.targetInfoChanged", "params": map[string]any{"targetInfo": map[string]any{"type": "page", "url": u}}})
		toTyaga.Write(append(b, 0))
	}
	page("https://accounts.google.com/v3/signin/identifier?continue=https%3A%2F%2Fwww.youtube.com%2F")
	page("https://www.youtube.com.evil.example/")
	page("http://www.youtube.com/") // not https
	page("https://www.youtube.com/")
	if m := next(); m["method"] != "Browser.close" {
		t.Fatalf("on YouTube it closes the browser: %v", m)
	}
	<-done
}

// The window opens at a height that fits a small screen when none is saved (KWin maximises a
// window as tall as the free part of the screen, and the page can't resize it then: seen at
// 1280×800 with a panel, 756 px free), and at the page's last height when there is one.
func TestFirstHeight(t *testing.T) {
	const titleBar, free = 36, 756 - 80 // KDE's title bar; 1280×800 with a 44 px panel, less the page's margin (askHeight)
	for _, c := range []struct{ saved, want int }{
		{0, winFirst}, {50, winFirst}, {5000, winFirst}, {459, 459}, {650, 650},
	} {
		if got := firstHeight(c.saved); got != c.want {
			t.Errorf("saved %d: opens at %d, want %d", c.saved, got, c.want)
		}
	}
	if winFirst+titleBar > free {
		t.Errorf("with no saved height the window opens %d px tall: more than a 1280×800 screen with a panel has room for", winFirst+titleBar)
	}
}

// The window's browser doesn't bring back a size of its own: Chromium keeps the app window's last
// size in its profile and opens at that, not at --window-size. After a window KWin had maximised,
// that was the whole height of the screen, and KWin maximised it again.
func TestPrepareProfile(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "Default"), 0o700)
	old := `{"browser":{"app_window_placement":{"tyaga":{"localhost_/":{"top":0,"bottom":756,"left":10,"right":663,"maximized":false}}},"has_seen_welcome_page":true},"spellcheck":{"dictionaries":["en-US"]}}`
	os.WriteFile(filepath.Join(dir, "Default", "Preferences"), []byte(old), 0o600)
	prepareProfile(dir, false)
	b, _ := os.ReadFile(filepath.Join(dir, "Default", "Preferences"))
	var prefs struct {
		Browser    map[string]any `json:"browser"`
		Spellcheck struct {
			Dictionaries []string `json:"dictionaries"`
		} `json:"spellcheck"`
	}
	if err := json.Unmarshal(b, &prefs); err != nil {
		t.Fatal(err)
	}
	if _, ok := prefs.Browser["app_window_placement"]; ok {
		t.Errorf("the browser's own window size is kept: %s", b)
	}
	if prefs.Browser["has_seen_welcome_page"] != true {
		t.Errorf("the browser's other settings are lost: %s", b)
	}
	if len(prefs.Spellcheck.Dictionaries) != 0 { // it fetches one from Google for each
		t.Errorf("the browser has dictionaries to fetch: %s", b)
	}
}

func TestIsYouTube(t *testing.T) {
	for link, want := range map[string]bool{
		"https://www.youtube.com/": true, "https://youtube.com/feed": true, "https://m.youtube.com/": true,
		"https://accounts.google.com/?continue=https://www.youtube.com/": false,
		"https://notyoutube.com/": false, "https://youtube.com.example/": false, "http://www.youtube.com/": false,
	} {
		if isYouTube(link) != want {
			t.Errorf("isYouTube(%s) != %v", link, want)
		}
	}
}

// The real browser on its DevTools pipe (fds 3 and 4, as runLogin passes them): it hears about
// the page and closes when told. TYAGA_BROWSER=<chromium> to run it.
func TestBrowserPipe(t *testing.T) {
	browser := os.Getenv("TYAGA_BROWSER")
	if browser == "" {
		t.Skip("TYAGA_BROWSER=<a Chromium-family browser> to run it")
	}
	in, toBrowser, _ := os.Pipe()
	fromBrowser, out, _ := os.Pipe()
	// An https page that's "YouTube" as far as the address goes: the browser is told its address
	// is this computer, so nothing reaches the real one.
	cmd := exec.Command(browser, "--headless=new", "--no-sandbox", "--user-data-dir="+t.TempDir(), "--remote-debugging-pipe",
		"--host-resolver-rules=MAP www.youtube.com 127.0.0.1:9", "https://www.youtube.com/")
	cmd.ExtraFiles = []*os.File{in, out}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	in.Close()
	out.Close()
	go watchSignIn(toBrowser, fromBrowser)
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	select {
	case <-exited:
	case <-time.After(30 * time.Second):
		cmd.Process.Kill()
		t.Fatal("the browser wasn't closed")
	}
}

// fakePortal answers the folder dialog the way the desktop portal does: a request object named
// from handle_token, and its Response signal with the folder picked (or cancelled).
type fakePortal struct {
	conn    *dbus.Conn
	answers chan string // the next answer; "" = cancelled
	asked   chan dialog
}

// dialog is what the portal was asked to show.
type dialog struct {
	title string
	opts  map[string]dbus.Variant
}

func (p *fakePortal) OpenFile(sender dbus.Sender, parent, title string, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	p.asked <- dialog{title, opts}
	token, _ := opts["handle_token"].Value().(string)
	path := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + strings.ReplaceAll(strings.TrimPrefix(string(sender), ":"), ".", "_") + "/" + token)
	go func() {
		time.Sleep(100 * time.Millisecond)
		code, res := uint32(1), map[string]dbus.Variant{}
		if dir := <-p.answers; dir != "" {
			code, res["uris"] = 0, dbus.MakeVariant([]string{"file://" + dir})
		}
		p.conn.Emit(path, "org.freedesktop.portal.Request.Response", code, res)
	}()
	return path, nil
}

// The folder dialog through the desktop portal (a session bus with a stand-in portal), titled in
// the page's language.
func TestPortalFolder(t *testing.T) {
	speak(t, "ru")
	p := &fakePortal{conn: ownBus(t), answers: make(chan string, 1), asked: make(chan dialog, 1)}
	p.conn.Export(p, "/org/freedesktop/portal/desktop", "org.freedesktop.portal.FileChooser")
	ownName(t, p.conn, "org.freedesktop.portal.Desktop")
	for _, dir := range []string{"/home/me/Музыка/New folder", ""} {
		p.answers <- dir
		if got := portalFolder(); got != dir {
			t.Errorf("picked %q, got %q", dir, got)
		}
		d := comes(t, "the dialog", p.asked)
		if only, _ := d.opts["directory"].Value().(bool); !only {
			t.Error("it must ask for a folder, not a file")
		}
		if d.title != "Куда ТЯГЕ сохранять загрузки?" {
			t.Errorf("the dialog's title: %q", d.title)
		}
	}
}

// The dialog is asked for again while it's open: the new one takes the old one's place, and nobody waits
// for that any more. The portal ends before there's an answer: that's as if nothing was picked.
func TestPortalFolderAgain(t *testing.T) {
	p := &fakePortal{conn: ownBus(t), answers: make(chan string), asked: make(chan dialog, 1)}
	p.conn.Export(p, "/org/freedesktop/portal/desktop", "org.freedesktop.portal.FileChooser")
	ownName(t, p.conn, "org.freedesktop.portal.Desktop")
	ask := func() <-chan string {
		got := make(chan string, 1)
		go func() { got <- portalFolder() }()
		comes(t, "the dialog", p.asked)
		return got
	}
	first := ask()
	second := ask()
	if got := comes(t, "the end of the first dialog", first); got != "" {
		t.Errorf("the first one: %q", got)
	}
	p.answers <- "/home/me/A" // (to the first one: nobody's there)
	p.answers <- "/home/me/A"
	if got := comes(t, "the answer to the second", second); got != "/home/me/A" {
		t.Errorf("the second one: %q", got)
	}

	third := ask()
	p.conn.ReleaseName("org.freedesktop.portal.Desktop")
	if got := comes(t, "the end without the portal", third); got != "" {
		t.Errorf("the portal has ended: %q", got)
	}
	p.answers <- ""
}

// fakeFiles stands in for a file manager.
type fakeFiles struct{ shown chan []string }

func (f *fakeFiles) ShowItems(uris []string, id string) *dbus.Error {
	f.shown <- uris
	return nil
}

// Show file with the desktop's file manager: it gets the one file, whatever its name. dbus-send takes
// a comma for the end of one address and the start of the next.
func TestRevealFile(t *testing.T) {
	if _, err := exec.LookPath("dbus-send"); err != nil {
		t.Skip("no dbus-send")
	}
	conn, f := ownBus(t), &fakeFiles{shown: make(chan []string, 1)}
	conn.Export(f, "/org/freedesktop/FileManager1", "org.freedesktop.FileManager1")
	ownName(t, conn, "org.freedesktop.FileManager1")
	for _, file := range []string{"/home/me/Музыка/Queen, David Bowie - Under Pressure.mp3", "/home/me/100% #1?,.mp3"} {
		if !revealFile(file) {
			t.Errorf("%s: it says it couldn't", file)
		}
		got := comes(t, "the file", f.shown)
		if len(got) != 1 {
			t.Errorf("%s is shown as %q", file, got)
			continue
		}
		if u, err := url.Parse(got[0]); err != nil || u.Scheme != "file" || u.Path != file {
			t.Errorf("%s is shown as %q", file, got[0])
		}
	}
}

// A stand-in for Hyprland's control socket: one window (tiled until floated), one screen at 125 %
// with a bar on top, and every dispatch written down in one form ("resize 625 500"), whichever
// language it came in. lua: Hyprland 0.57, where the socket's dispatches are Lua and the old
// form is an error (the answer is copied from a real one); else before 0.55, with no eval.
func fakeHyprland(t *testing.T, pid int, lua, retile bool) *[]string {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	os.MkdirAll(dir+"/hypr/test", 0o700)
	ln, err := net.Listen("unix", dir+"/hypr/test/.socket.sock")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { ln.Close() })
	luaDsp := regexp.MustCompile(`^dispatch hl\.dsp\.(window\.\w+|focus)\(\{(.*)\}\)$`)
	luaField := regexp.MustCompile(`(\w+)=("[^"]*"|-?\d+)`)
	var mu sync.Mutex
	done := []string{}
	c := hyprClient{Address: "0x5", Mapped: true, At: [2]int{0, 30}, Size: [2]int{1536, 834}, Pid: pid, Class: "chrome-tyaga.localhost__-Default"}
	// one dispatch, done to c: what it did ("" = not understood), and the socket's answer
	do := func(d string) (string, string) {
		var x, y int
		var addr string
		if lua {
			m := luaDsp.FindStringSubmatch(d)
			if m == nil {
				return "", "error: 3 [string \"return hl.dispatch(...\"]:1: ')' expected near 'address'\n\n → Note: dispatch in lua is a shorthand for hl.dispatch(...), your syntax might need to be updated."
			}
			f := map[string]string{}
			for _, kv := range luaField.FindAllStringSubmatch(m[2], -1) {
				f[kv[1]] = strings.Trim(kv[2], `"`)
			}
			if f["window"] != "address:"+c.Address {
				return "", "error: window not found"
			}
			x, _ = strconv.Atoi(f["x"])
			y, _ = strconv.Atoi(f["y"])
			switch m[1] {
			case "window.float":
				c.Floating = f["action"] == "enable"
				return "float", "ok"
			case "window.resize":
				c.Size = [2]int{x, y}
				return fmt.Sprintf("resize %d %d", x, y), "ok"
			case "window.move":
				c.At = [2]int{x, y}
				return fmt.Sprintf("move %d %d", x, y), "ok"
			case "window.pin":
				c.Pinned = f["action"] == "enable"
				return "pin " + f["action"], "ok"
			case "window.close":
				return "close", "ok"
			case "focus":
				return "focus", "ok"
			}
			return "", "error"
		}
		if _, err := fmt.Sscanf(d, "dispatch resizewindowpixel exact %d %d,address:%s", &x, &y, &addr); err == nil && addr == "0x5" {
			c.Size = [2]int{x, y}
			return fmt.Sprintf("resize %d %d", x, y), "ok"
		}
		if _, err := fmt.Sscanf(d, "dispatch movewindowpixel exact %d %d,address:%s", &x, &y, &addr); err == nil && addr == "0x5" {
			c.At = [2]int{x, y}
			return fmt.Sprintf("move %d %d", x, y), "ok"
		}
		switch d {
		case "dispatch setfloating address:0x5":
			c.Floating = true
			return "float", "ok"
		case "dispatch pin address:0x5":
			c.Pinned = !c.Pinned
			return map[bool]string{true: "pin enable", false: "pin disable"}[c.Pinned], "ok"
		case "dispatch closewindow address:0x5":
			return "close", "ok"
		case "dispatch focuswindow address:0x5":
			return "focus", "ok"
		}
		return "", "Invalid dispatcher"
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			b := make([]byte, 4096)
			n, _ := conn.Read(b)
			req := string(b[:n])
			mu.Lock()
			switch {
			case req == "j/clients":
				if retile && c.Floating { // a desktop's rule puts it back in the tiles, once
					c.Floating, retile = false, false
					done = append(done, "tiled")
				}
				json.NewEncoder(conn).Encode([]hyprClient{c})
			case req == "j/monitors":
				conn.Write([]byte(`[{"id":0,"x":0,"y":0,"width":1920,"height":1080,"scale":1.25,"transform":0,"reserved":[0,30,0,0]}]`))
			case req == "eval return true":
				conn.Write([]byte(map[bool]string{true: "ok", false: "unknown request"}[lua]))
			default:
				replies := []string{}
				for _, d := range strings.Split(strings.TrimPrefix(req, "[[BATCH]]"), ";") {
					what, answer := do(d)
					if what != "" {
						done = append(done, what)
					}
					replies = append(replies, answer)
				}
				conn.Write([]byte(strings.Join(replies, "\n\n\n")))
			}
			mu.Unlock()
			conn.Close()
		}
	}()
	return &done
}

// On Hyprland the window floats at the page's size once the page has said it, centred in the
// screen's free area (a 125 % laptop: 1536×864, a 30 px bar), later sizes keep its top edge, and
// the pin and × work it: on Hyprland 0.57, whose socket only takes Lua (the old dispatches all
// failed there: the window stayed a tile and × did nothing), and before 0.55. Put back in the
// tiles by a desktop's rule right after (as on Omarchy), it's floated again.
func TestHyprWindow(t *testing.T) {
	for _, lua := range []bool{true, false} {
		t.Run(map[bool]string{true: "0.57 Lua", false: "0.54 hyprlang"}[lua], func(t *testing.T) { testHyprWindow(t, lua) })
	}
}

func testHyprWindow(t *testing.T, lua bool) {
	done := fakeHyprland(t, 4242, lua, true)
	savedData, savedWatch := dataDir, hyprWatch
	dataDir, hyprWatch = t.TempDir(), 300*time.Millisecond
	t.Cleanup(func() {
		dataDir, hyprWatch = savedData, savedWatch
		win.addr, win.height, win.asked, win.pinned = "", 0, false, false
	})
	check := func(what string, want ...string) {
		t.Helper()
		if strings.Join(*done, "|") != strings.Join(want, "|") {
			t.Fatalf("%s:\n got %q\nwant %q", what, *done, want)
		}
		*done = nil
	}
	windowControl("height", 500) // the page, before the window is found: it floats at this
	check("before it's placed")
	placeWindow(4242)
	check("placing", "float", "resize 625 500", "move 455 197", "tiled", "float", "resize 625 500", "move 455 197")
	windowControl("height", 600)  // the top edge stays
	windowControl("height", 2000) // more than the screen has: moved up to fit
	check("sizing", "resize 625 600", "resize 625 818", "move 455 38")
	windowControl("top", 1)
	windowControl("top", 1) // pinned already: nothing more
	windowControl("top", 0)
	windowControl("close", 0)
	check("pin and ×", "pin enable", "pin disable", "close")
	if loadSettings().Height != 2000 {
		t.Error("the page's height should be kept for the next start")
	}
}

// The launcher's icon lies next to the program, in no hidden folder: KDE's KRunner shows no icon
// from one, and the data folder is hidden on Linux. The icon an older version wrote there goes.
func TestDesktopIcon(t *testing.T) {
	oldApp, oldData := appDir, dataDir
	t.Cleanup(func() { appDir, dataDir = oldApp, oldData })
	appDir = t.TempDir()
	dataDir = filepath.Join(appDir, ".tyaga-data")
	os.MkdirAll(dataDir, 0o755)
	os.WriteFile(filepath.Join(dataDir, "icon.png"), []byte("old"), 0o644)

	var icon string
	for _, l := range strings.Split(desktopEntry(), "\n") {
		if v, ok := strings.CutPrefix(l, "Icon="); ok {
			icon = v
		}
	}
	if want := filepath.Join(appDir, "tyaga.png"); icon != want {
		t.Fatalf("Icon=%s, want %s", icon, want)
	}
	for _, part := range strings.Split(icon, string(filepath.Separator)) {
		if strings.HasPrefix(part, ".") {
			t.Errorf("the icon is in a hidden folder: %s", icon)
		}
	}
	if b, err := os.ReadFile(icon); err != nil || !bytes.HasPrefix(b, []byte("\x89PNG")) {
		t.Errorf("no PNG at %s (%v)", icon, err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "icon.png")); !os.IsNotExist(err) {
		t.Errorf("the old icon in the data folder is still there (%v)", err)
	}
}

// An update brings the launcher the new icon, and doesn't write one where there was none.
func TestFreshIcon(t *testing.T) {
	oldApp, oldData := appDir, dataDir
	t.Cleanup(func() { appDir, dataDir = oldApp, oldData })
	appDir, dataDir = t.TempDir(), t.TempDir()
	freshIcon()
	for _, dir := range []string{appDir, dataDir} {
		if files, _ := os.ReadDir(dir); len(files) > 0 {
			t.Errorf("it wrote %s where there was no icon", files[0].Name())
		}
	}
	os.WriteFile(launcherIcon(), []byte("an older version's"), 0o644)
	freshIcon()
	if b, _ := os.ReadFile(launcherIcon()); !bytes.Equal(b, icoPNG(winres.Icon, 256)) {
		t.Error("the launcher still has the old icon")
	}
}

// With no browser to sign in with, Sign in says what's missing: it did nothing at all.
func TestSignInWithoutBrowser(t *testing.T) {
	standInYtdlp(t, "exit 1")
	t.Setenv("PATH", t.TempDir())
	if got := signIn(); !strings.Contains(got, "install Firefox") {
		t.Errorf("it said %q", got)
	}
}

// signInWindow presses Sign in where only ТЯГА's own sign-in window is left. In the place of that is a
// shell script, which runs in dir; said is what comes of signing in.
func signInWindow(t *testing.T, script string) (dir string, said <-chan string) {
	t.Helper()
	standInYtdlp(t, "exit 1")
	bin := t.TempDir()
	for name, does := range map[string]string{"xdg-settings": "exit 1", "chromium": "exit 0"} {
		os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+does+"\n"), 0o755)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	savedExe, savedApp := selfExe, appDir
	t.Cleanup(func() { selfExe, appDir = savedExe, savedApp })
	dir = t.TempDir()
	selfExe, appDir = filepath.Join(dir, "tyaga"), dir
	os.WriteFile(selfExe, []byte("#!/bin/sh\n"+script+"\n"), 0o755)
	got := make(chan string, 1)
	go func() { got <- signIn() }()
	return dir, got
}

// The sign-in window is started from where ТЯГА is, not from where the file it was started from went: a
// second launch puts a waiting update in its place and moves that one aside, and the next deletes it.
func TestSignInWindowAfterUpdate(t *testing.T) {
	dir, said := signInWindow(t, `echo "$@" > args`)
	comes(t, "the end of signing in", said)
	if args, _ := os.ReadFile(filepath.Join(dir, "args")); string(args) != "-login\n" {
		t.Errorf("started with %q", args)
	}
}

// Quit closes the sign-in window with its browser: nobody would take the sign-in from it any more.
func TestQuitClosesSignInWindow(t *testing.T) {
	dir, said := signInWindow(t, "touch started; (sleep 0.5; touch browser) & sleep 0.5; touch window; wait")
	soon(t, "the window is open", func() bool { return fileExists(filepath.Join(dir, "started")) })
	mu.Lock()
	saved := quitting
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); quitting = saved; mu.Unlock() })
	stopAll()
	comes(t, "the end of signing in", said)
	time.Sleep(700 * time.Millisecond)
	if got := files(dir); !slices.Equal(got, []string{"started", "tyaga"}) {
		t.Errorf("after Quit it was still open: %q", got)
	}
}
