//go:build linux

package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// notice is a notification as the desktop got it.
type notice struct {
	id                     uint32
	app, icon, title, text string
	actions                []string
	hints                  map[string]dbus.Variant
}

// fakeNotices stands in for the desktop's notifications (mako, GNOME's, KDE's).
type fakeNotices struct {
	conn   *dbus.Conn
	markup atomic.Bool // it reads <b> and &amp; in the text
	last   atomic.Uint32
	got    chan notice
}

func (f *fakeNotices) GetCapabilities() ([]string, *dbus.Error) {
	if f.markup.Load() {
		return []string{"actions", "body", "body-markup"}, nil
	}
	return []string{"actions", "body"}, nil
}

func (f *fakeNotices) Notify(app string, replaces uint32, icon, title, text string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	id := f.last.Add(1)
	f.got <- notice{id, app, icon, title, text, actions, hints}
	return id, nil
}

// say: the person did something with a notification: "ActionInvoked", "NotificationClosed".
func (f *fakeNotices) say(what string, args ...any) {
	f.conn.Emit("/org/freedesktop/Notifications", busNotices+"."+what, args...)
}

// next is the notification that comes now.
func (f *fakeNotices) next(t *testing.T) notice {
	t.Helper()
	return comes(t, "a notification", f.got)
}

// none: there's no notification.
func (f *fakeNotices) none(t *testing.T, what string) {
	t.Helper()
	select {
	case n := <-f.got:
		t.Errorf("%s: a notification %+v", what, n)
	default:
	}
}

func notifications(t *testing.T) *fakeNotices {
	f := &fakeNotices{conn: ownBus(t), got: make(chan notice, 8)}
	f.conn.Export(f, "/org/freedesktop/Notifications", busNotices)
	ownName(t, f.conn, busNotices)
	forget := func() {
		notices.Lock()
		if notices.conn != nil {
			notices.conn.Close()
		}
		notices.conn, notices.click = nil, nil
		notices.Unlock()
	}
	forget() // another test's
	t.Cleanup(forget)
	return f
}

// A notification has ТЯГА's name and icon, says its words as they are, whatever the desktop makes
// of < and &, and a click on it does what it's for, once.
func TestNotify(t *testing.T) {
	savedDir := appDir
	appDir = t.TempDir()
	defer func() { appDir = savedDir }()
	f := notifications(t)
	f.markup.Store(true)
	clicks := make(chan string, 8)
	click := func(name string) func() { return func() { clicks <- name } }

	notify("Downloaded", "Tom & Jerry <3", "Show the file", click("first"))
	n := f.next(t)
	if n.app != "ТЯГА" || n.title != "Downloaded" || n.text != "Tom &amp; Jerry &lt;3" || !slices.Equal(n.actions, []string{"default", "Show the file"}) {
		t.Errorf("got %+v", n)
	}
	var icon noticeImage
	if err := n.hints["image-data"].Store(&icon); err != nil || n.icon != "" {
		t.Errorf("no icon file next to the program: %q, image-data %v", n.icon, err)
	} else if icon.Width != 64 || icon.Height != 64 || icon.Stride != 256 || !icon.Alpha || icon.Bits != 8 || icon.Channels != 4 || len(icon.Data) != 256*64 {
		t.Errorf("the icon: %d×%d, %d bytes a row, alpha %v, %d×%d bits, %d bytes", icon.Width, icon.Height, icon.Stride, icon.Alpha, icon.Channels, icon.Bits, len(icon.Data))
	}

	f.markup.Store(false)
	os.WriteFile(filepath.Join(appDir, "tyaga.png"), nil, 0o644)
	notify("Downloaded", "Tom & Jerry <3", "Show the file", click("second"))
	n2 := f.next(t)
	if n2.text != "Tom & Jerry <3" || n2.icon != "file://"+filepath.Join(appDir, "tyaga.png") || len(n2.hints) != 0 {
		t.Errorf("without markup and with an icon file: %+v", n2)
	}
	notify("ТЯГА couldn't start", "why", "", nil)
	if n := f.next(t); len(n.actions) != 0 {
		t.Errorf("nothing to click for: %+v", n)
	}

	if !noticeUp() {
		t.Error("two are up, waiting for a click")
	}
	f.say("ActionInvoked", n2.id+100, "default") // another program's
	f.say("ActionInvoked", n2.id, "default")
	f.say("NotificationClosed", n2.id, uint32(2))
	f.say("ActionInvoked", n2.id, "default")
	if got := comes(t, "a click", clicks); got != "second" {
		t.Errorf("clicked the second one: %s", got)
	}
	if !noticeUp() {
		t.Error("the first one is still up")
	}
	notices.Lock()
	notices.last = time.Now().Add(-time.Minute)
	notices.Unlock()
	if noticeUp() {
		t.Error("nobody clicked for a minute: ТЯГА doesn't wait for it any more")
	}
	notices.Lock()
	notices.last = time.Now()
	notices.Unlock()
	f.say("NotificationClosed", n.id, uint32(1))
	until(t, "both are gone", func() bool { return !noticeUp() })
	if len(clicks) != 0 {
		t.Errorf("closed or clicked twice, it did something again: %s", <-clicks)
	}
}

// With no desktop to show it, a notification is given up at once.
func TestNotifyNobody(t *testing.T) {
	f := notifications(t)
	f.conn.ReleaseName(busNotices)
	notify("Downloaded", "Song", "Show the file", func() {})
	if noticeUp() {
		t.Error("nothing was shown, but ТЯГА waits for a click on it")
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nonexistent")
	notices.Lock()
	notices.conn.Close()
	notices.Unlock()
	notify("Downloaded", "Song", "Show the file", func() {})
	if noticeUp() {
		t.Error("there's no bus, but ТЯГА waits for a click")
	}
}

// Downloads that end while ТЯГА's window isn't on the screen are told in one notification, and a
// click on it shows the file, or the window if the file isn't there any more. When the window is
// there to see, there's no notification, not later either.
func TestTellEnd(t *testing.T) {
	f := notifications(t)
	speak(t, "ru")
	freshGo(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	os.WriteFile(filepath.Join(dir, "dbus-send"), []byte("#!/bin/sh\nfor a; do case \"$a\" in array:string:*) echo \"${a#array:string:file://}\" >> \"$0.log\";; esac; done\n"), 0o755)
	opened := make(chan bool, 8)
	savedOpen, savedLooks, savedSeen := gtkOpen, nobodyLooks, goSeen
	defer func() { gtkOpen, nobodyLooks, goSeen = savedOpen, savedLooks, savedSeen }()
	gtkOpen, goSeen = func() { opened <- true }, 0
	away := true
	nobodyLooks = func() bool { return away }

	file := filepath.Join(dir, "song.m4a")
	os.WriteFile(file, nil, 0o644)
	j := &Job{ID: 1, Title: "Song", paths: []string{file}}
	theseJobs(t, j)
	again := func() {
		mu.Lock()
		joinGo(j)
		j.Status = "done"
		mu.Unlock()
		tellEnd()
	}

	again()
	n := f.next(t)
	if n.title != "Скачано" || n.text != "Song" || !slices.Equal(n.actions, []string{"default", "Показать файл"}) {
		t.Errorf("got %+v", n)
	}
	tellEnd()
	f.none(t, "told already")
	f.say("ActionInvoked", n.id, "default")
	until(t, "the file is shown in its folder", func() bool {
		b, _ := os.ReadFile(filepath.Join(dir, "dbus-send.log"))
		return string(b) == file+"\n"
	})

	again()
	n = f.next(t)
	os.Remove(file)
	f.say("ActionInvoked", n.id, "default")
	comes(t, "the window", opened)

	mu.Lock()
	j.paths = nil
	mu.Unlock()
	again()
	n = f.next(t)
	if !slices.Equal(n.actions, []string{"default", "Открыть ТЯГУ"}) {
		t.Errorf("no file to show: %+v", n)
	}
	f.say("ActionInvoked", n.id, "default")
	comes(t, "the window", opened)

	away = false
	again()
	f.none(t, "the window is on the screen")
	away = true
	tellEnd()
	f.none(t, "the window was on the screen when it ended")
}

// When a browser is ТЯГА's window: nobody looks when it's closed or when its page says that it
// isn't on the screen; a page that has just opened is. In a browser's tab the page says itself how
// the downloads went, for as long as it's there.
func TestNobodyLooks(t *testing.T) {
	savedAway := pageAway.Load()
	win.Lock()
	savedCmd, savedTab := win.cmd, win.tab
	win.cmd, win.tab = nil, false
	win.Unlock()
	seen.Lock()
	savedLast := seen.last
	seen.Unlock()
	defer func() {
		pageAway.Store(savedAway)
		win.Lock()
		win.cmd, win.tab = savedCmd, savedTab
		win.Unlock()
		seen.Lock()
		seen.last = savedLast
		seen.Unlock()
	}()
	check := func(what string, want bool) {
		t.Helper()
		if got := nobodyLooks(); got != want {
			t.Errorf("%s: nobody looks: %v, want %v", what, got, want)
		}
	}
	pageAway.Store(false)
	check("no window", true)
	win.Lock()
	win.cmd = &exec.Cmd{}
	win.Unlock()
	check("the window is open", false)
	askPage(t, "/api/seen", `{"n":0}`)
	check("on another workspace", true)
	askPage(t, "/api/seen", `{"n":1}`)
	check("back", false)
	askPage(t, "/api/seen", `{"n":0}`)
	handler("tok").ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	check("closed there and opened anew", false)

	win.Lock()
	win.cmd, win.tab = nil, true
	win.Unlock()
	askPage(t, "/api/seen", `{"n":0}`)
	pageSeen()
	check("a tab that's open, whichever one is in front", false)
	seen.Lock()
	seen.last = time.Now().Add(-2 * noPageFor)
	seen.Unlock()
	check("the tab is closed", true)
}

// The window was closed (×). With a tray that's said once, and ТЯГА stays; the page's × says so.
func TestClosedToTray(t *testing.T) {
	speak(t, "ru")
	ownData(t)
	theseJobs(t)
	savedNotice := desktopNotice
	var said []string
	desktopNotice = func(title, text string) { said = append(said, title+" / "+text) }
	trayOn.Store(true)
	defer func() { desktopNotice = savedNotice; trayOn.Store(false) }()

	windowClosed()
	windowClosed()
	if want := []string{"ТЯГА спряталась в трее / Нажми на значок, чтобы открыть."}; !slices.Equal(said, want) {
		t.Errorf("said %q, want %q", said, want)
	}
	if got := askPage(t, "/api/state", "")["tray"]; got != true {
		t.Errorf("the page is told there's a tray: %v", got)
	}
	trayOn.Store(false)
	if got := askPage(t, "/api/state", "")["tray"]; got != false {
		t.Errorf("the page is told there's a tray where there's none: %v", got)
	}
}

// The window was closed and there's no tray: ТЯГА finishes the downloads, says how they went, and
// leaves once that has been clicked or closed.
func TestClosedWithNoTray(t *testing.T) {
	f := notifications(t)
	speak(t, "en")
	standIn(t, `sleep 0.5; touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"`)
	savedExit, savedSeen := exitApp, goSeen
	left := make(chan bool, 8)
	exitApp = func() { left <- true }
	goSeen = 0
	defer func() {
		win.Lock()
		win.opened++ // it was opened again: the wait for the end is over
		win.Unlock()
		exitApp, goSeen = savedExit, savedSeen
	}()

	add(watch("a"))
	windowClosed()
	n := f.next(t)
	if n.title != "Downloaded" {
		t.Errorf("got %+v", n)
	}
	select {
	case <-left:
		t.Error("it left with the notification up: a click on it would do nothing")
	case <-time.After(2500 * time.Millisecond):
	}
	f.say("NotificationClosed", n.id, uint32(2))
	comes(t, "the end", left)
}
