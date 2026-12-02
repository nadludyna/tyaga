//go:build linux

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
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
	conn   *dbus.Conn
	answer string // "" = cancelled
	asked  map[string]dbus.Variant
}

func (p *fakePortal) OpenFile(sender dbus.Sender, parent, title string, opts map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	p.asked = opts
	token, _ := opts["handle_token"].Value().(string)
	path := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + strings.ReplaceAll(strings.TrimPrefix(string(sender), ":"), ".", "_") + "/" + token)
	go func() {
		time.Sleep(100 * time.Millisecond)
		code, res := uint32(1), map[string]dbus.Variant{}
		if p.answer != "" {
			code, res["uris"] = 0, dbus.MakeVariant([]string{"file://" + p.answer})
		}
		p.conn.Emit(path, "org.freedesktop.portal.Request.Response", code, res)
	}()
	return path, nil
}

// The folder dialog through the desktop portal (a real session bus, a stand-in portal).
func TestPortalFolder(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("needs a D-Bus session bus (dbus-launch)")
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skip(err)
	}
	defer conn.Close()
	p := &fakePortal{conn: conn, answer: "/home/me/Музыка/New folder"}
	conn.Export(p, "/org/freedesktop/portal/desktop", "org.freedesktop.portal.FileChooser")
	if r, err := conn.RequestName("org.freedesktop.portal.Desktop", dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Skip("a portal is running already")
	}
	if got := portalFolder(); got != p.answer {
		t.Errorf("picked %q, got %q", p.answer, got)
	}
	if dir, _ := p.asked["directory"].Value().(bool); !dir {
		t.Error("it must ask for a folder, not a file")
	}
	p.answer = ""
	if got := portalFolder(); got != "" {
		t.Errorf("cancelled, got %q", got)
	}
}

type fakeNotifications struct{ got chan [2]string }

func (n *fakeNotifications) Notify(app string, id uint32, icon, title, body string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	n.got <- [2]string{title, body}
	return 1, nil
}

// A desktop notification (mako in Omarchy), in the page's language.
func TestNotify(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("needs a D-Bus session bus (dbus-launch)")
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skip(err)
	}
	defer conn.Close()
	n := &fakeNotifications{got: make(chan [2]string, 1)}
	conn.Export(n, "/org/freedesktop/Notifications", "org.freedesktop.Notifications")
	if r, err := conn.RequestName("org.freedesktop.Notifications", dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Skip("a notification daemon is running already")
	}
	saved := lastLang
	defer func() { lastLang = saved }()
	lastLang = "ru"
	notify(trayText("ТЯГА is in the tray"), trayText("Downloads go on. Click the icon to open ТЯГА; Quit is in its menu."))
	select {
	case got := <-n.got:
		if got[0] != "ТЯГА в трее" || !strings.HasPrefix(got[1], "Загрузки идут") {
			t.Errorf("got %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no notification")
	}
}

// A stand-in for Hyprland's control socket: one window (tiled until floated), one screen at 125 %
// with a bar on top, and every dispatch written down.
func fakeHyprland(t *testing.T, pid int) *[]string {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	os.MkdirAll(dir+"/hypr/test", 0o700)
	ln, err := net.Listen("unix", dir+"/hypr/test/.socket.sock")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	done := []string{}
	c := hyprClient{Address: "0x5", Mapped: true, At: [2]int{0, 30}, Size: [2]int{1536, 834}, Pid: pid, Class: "chrome-tyaga.localhost__-Default"}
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
				json.NewEncoder(conn).Encode([]hyprClient{c})
			case req == "j/monitors":
				conn.Write([]byte(`[{"id":0,"x":0,"y":0,"width":1920,"height":1080,"scale":1.25,"transform":0,"reserved":[0,30,0,0]}]`))
			default:
				for _, d := range strings.Split(strings.TrimPrefix(req, "[[BATCH]]"), ";") {
					done = append(done, d)
					var x, y int
					if _, err := fmt.Sscanf(d, "dispatch resizewindowpixel exact %d %d", &x, &y); err == nil {
						c.Size = [2]int{x, y}
					} else if _, err := fmt.Sscanf(d, "dispatch movewindowpixel exact %d %d", &x, &y); err == nil {
						c.At = [2]int{x, y}
					} else if strings.HasPrefix(d, "dispatch setfloating") {
						c.Floating = true
					} else if strings.HasPrefix(d, "dispatch pin") {
						c.Pinned = !c.Pinned
					}
					conn.Write([]byte("ok"))
				}
			}
			mu.Unlock()
			conn.Close()
		}
	}()
	return &done
}

// On Hyprland the window floats at the page's size, centred in the screen's free area (a 125 %
// laptop: 1536×864, a 30 px bar), the first size the page asks centres it again, later ones keep
// its top edge, and the pin and × work it.
func TestHyprWindow(t *testing.T) {
	done := fakeHyprland(t, 4242)
	savedData := dataDir
	dataDir = t.TempDir()
	t.Cleanup(func() { dataDir = savedData; win.addr, win.height, win.settled, win.pinned = "", 0, false, false })
	win.height = 500
	placeWindow(4242)
	want := []string{"dispatch setfloating address:0x5", "dispatch resizewindowpixel exact 653 500,address:0x5", "dispatch movewindowpixel exact 441 197,address:0x5"}
	if strings.Join(*done, "|") != strings.Join(want, "|") {
		t.Fatalf("placing:\n got %q\nwant %q", *done, want)
	}
	*done = nil
	windowControl("height", 600)  // the page's first size: centred
	windowControl("height", 700)  // then the top edge stays
	windowControl("height", 2000) // more than the screen has: moved up to fit
	want = []string{
		"dispatch resizewindowpixel exact 653 600,address:0x5", "dispatch movewindowpixel exact 441 147,address:0x5",
		"dispatch resizewindowpixel exact 653 700,address:0x5",
		"dispatch resizewindowpixel exact 653 818,address:0x5", "dispatch movewindowpixel exact 441 38,address:0x5",
	}
	if strings.Join(*done, "|") != strings.Join(want, "|") {
		t.Fatalf("sizing:\n got %q\nwant %q", *done, want)
	}
	*done = nil
	windowControl("top", 1)
	windowControl("top", 1) // pinned already: no second toggle
	windowControl("close", 0)
	want = []string{"dispatch pin address:0x5", "dispatch closewindow address:0x5"}
	if strings.Join(*done, "|") != strings.Join(want, "|") {
		t.Fatalf("pin and ×:\n got %q\nwant %q", *done, want)
	}
	if loadSettings().Height != 2000 {
		t.Error("the page's height should be kept for the next start")
	}
}
