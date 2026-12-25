//go:build linux

package app

// ТЯГА's notifications on Linux, over D-Bus (org.freedesktop.Notifications: mako in Omarchy,
// GNOME's and KDE's own). ТЯГА shows them itself for both of its windows: closed to the tray, the
// window has no page to do it as on Windows, and WebKitGTK gives a page none.

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/nadludyna/tyaga/winres"
)

// desktopNotice shows a notification; a click on it opens the window.
var desktopNotice func(title, text string)

func init() { // (not above: openWindow leads back to desktopNotice)
	desktopNotice = func(title, text string) { notify(title, text, trayText("Open ТЯГА"), openWindow) }
	lastWords = func() bool {
		tellEnd()
		return noticeUp()
	}
}

// desktopError: an error at start that nobody would see (showError).
func desktopError(msg string) { notify(trayText("ТЯГА couldn't start"), msg, "", nil) }

// nobodyLooks: ТЯГА's window isn't on the screen. In a browser's tab (no Chromium-family browser)
// the page shows the notifications itself for as long as it's open.
// (ТЯГА's own window: window_gtk_linux.go.)
var nobodyLooks = func() bool {
	win.Lock()
	open, tab := win.cmd != nil, win.tab
	win.Unlock()
	if tab {
		return pageGone()
	}
	return !open || pageAway.Load()
}

// tellEnds says how the downloads went when they end while nobody looks.
func tellEnds() {
	for range time.Tick(time.Second) {
		tellEnd()
	}
}

var telling sync.Mutex // lastWords waits for what tellEnds is saying

func tellEnd() {
	telling.Lock()
	defer telling.Unlock()
	title, text, file := goEnd()
	switch {
	case title == "" || !nobodyLooks():
	case file == "":
		desktopNotice(title, text)
	default:
		notify(title, text, trayText("Show the file"), func() {
			if fileExists(file) {
				revealFile(file)
			} else { // moved or deleted since
				openWindow()
			}
		})
	}
}

// notices are the notifications that are up and what a click on each does. They have a connection
// of their own: the tray's (dbus.SessionBus) stops watching for a restarted panel when it hears a
// signal that isn't about that (systray's stayRegistered).
var notices struct {
	sync.Mutex
	conn  *dbus.Conn
	click map[uint32]func() // by the number the desktop gave it
	last  time.Time         // when the last one of those was shown
}

const busNotices = "org.freedesktop.Notifications"

// notify shows a notification from ТЯГА. click: what a click on it does, label says that (some
// desktops show it); nil: nothing.
func notify(title, text, label string, click func()) {
	notices.Lock()
	defer notices.Unlock()
	if notices.conn == nil || !notices.conn.Connected() {
		if err := listenNotices(); err != nil {
			logf("Notification: %v", err)
			return
		}
	}
	// A notification service that hangs would keep ТЯГА from quitting (lastWords).
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	desktop := notices.conn.Object(busNotices, "/org/freedesktop/Notifications")
	var can []string
	desktop.CallWithContext(ctx, busNotices+".GetCapabilities", 0).Store(&can)
	if slices.Contains(can, "body-markup") {
		text = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
	}
	actions := []string{}
	if click != nil {
		actions = []string{"default", label}
	}
	icon, hints := "", map[string]dbus.Variant{}
	if p := launcherIcon(); fileExists(p) { // the launcher's (desktopEntry)
		icon = (&url.URL{Scheme: "file", Path: p}).String()
	} else if pic, ok := noticeIcon(); ok {
		hints["image-data"] = dbus.MakeVariant(pic)
	}
	var id uint32
	if err := desktop.CallWithContext(ctx, busNotices+".Notify", 0, "ТЯГА", uint32(0), icon, title, text, actions,
		hints, int32(-1)).Store(&id); err != nil {
		logf("Notification: %v", err)
		return
	}
	if click != nil {
		notices.click[id], notices.last = click, time.Now()
	}
}

// listenNotices connects to the desktop and waits for clicks. Call with notices held.
func listenNotices() error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	if err := conn.AddMatchSignal(dbus.WithMatchInterface(busNotices)); err != nil {
		conn.Close()
		return err
	}
	sig := make(chan *dbus.Signal, 16)
	conn.Signal(sig)
	notices.conn, notices.click = conn, map[uint32]func(){}
	go func() {
		for s := range sig { // (until the desktop's bus is gone)
			if s.Name != busNotices+".ActionInvoked" && s.Name != busNotices+".NotificationClosed" || len(s.Body) < 2 {
				continue
			}
			id, _ := s.Body[0].(uint32)
			notices.Lock()
			click := notices.click[id]
			delete(notices.click, id)
			notices.Unlock()
			if click != nil && s.Name == busNotices+".ActionInvoked" {
				go click()
			}
		}
	}()
	return nil
}

// noticeUp: a notification that can be clicked is still up. Counted for a minute at most: some
// desktops keep them in a list until somebody clears it.
func noticeUp() bool {
	notices.Lock()
	defer notices.Unlock()
	return len(notices.click) > 0 && time.Since(notices.last) < time.Minute
}

// noticeImage is a picture inside a notification, as D-Bus takes it (the specification's
// image-data: RGBA bytes, row by row).
type noticeImage struct {
	Width, Height, Stride int32
	Alpha                 bool
	Bits, Channels        int32
	Data                  []byte
}

// noticeIcon is ТЯГА's icon for a notification when there's no file with it.
func noticeIcon() (noticeImage, bool) {
	p, err := png.Decode(bytes.NewReader(icoPNG(winres.Icon, 64)))
	i, ok := p.(*image.NRGBA)
	if err != nil || !ok {
		return noticeImage{}, false
	}
	return noticeImage{int32(i.Rect.Dx()), int32(i.Rect.Dy()), int32(i.Stride), true, 8, 4, i.Pix}, true
}
