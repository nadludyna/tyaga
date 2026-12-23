//go:build linux

package main

// ТЯГА's tray icon on Linux, and what else it asks the desktop for over D-Bus:
//   - the tray icon (StatusNotifierItem: waybar's tray in Omarchy, KDE, GNOME with the
//     AppIndicator extension): a click opens the window; its menu has what the one on Windows
//     has, in the same words (words.go), only the desktop draws it: it can't be ТЯГА's own little
//     page; its tooltip shows the progress;
//   - the folder dialog (the desktop portal's file chooser: the desktop's own dialog).
// Notifications go the same way: notices_linux.go.

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/systray"
	"github.com/godbus/dbus/v5"
)

//go:embed winres/icon.ico
var iconICO []byte

// trayOn: the tray icon is shown (a tray host is there to show it).
var trayOn atomic.Bool

// icoPNG takes the PNG picture of one size out of an .ico (all of ТЯГА's sizes are PNG inside).
func icoPNG(ico []byte, size int) []byte {
	if len(ico) < 6 {
		return nil
	}
	n := int(binary.LittleEndian.Uint16(ico[4:6]))
	for i := 0; i < n && 6+16*i+16 <= len(ico); i++ {
		e := ico[6+16*i:]
		w := int(e[0])
		if w == 0 {
			w = 256
		}
		ln, off := int(binary.LittleEndian.Uint32(e[8:12])), int(binary.LittleEndian.Uint32(e[12:16]))
		if w == size && off+ln <= len(ico) && bytes.HasPrefix(ico[off:], []byte("\x89PNG")) {
			return ico[off : off+ln]
		}
	}
	return nil
}

// trayHost: something on the desktop shows tray icons (a StatusNotifierWatcher is running).
func trayHost() bool {
	conn, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	var has bool
	err = conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher").Store(&has)
	return err == nil && has
}

// trayComes waits for the desktop to have a tray: ТЯГА may be started before the bar with it is, or
// while the bar restarts. False: that can't be told.
func trayComes() bool {
	conn, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	sig := make(chan *dbus.Signal, 4)
	conn.Signal(sig)
	defer conn.RemoveSignal(sig)
	if err := conn.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, "org.kde.StatusNotifierWatcher")); err != nil {
		return false
	}
	for !trayHost() { // (each signal may be about something else: this connection has others)
		if _, ok := <-sig; !ok {
			return false
		}
	}
	return true
}

// startTray shows the tray icon, if the desktop has a tray, or as soon as it has one. Says whether it
// did now.
func startTray() bool {
	if trayHost() {
		return showTray()
	}
	logf("No tray on this desktop: ТЯГА quits once its window is closed and nothing is downloading")
	go func() {
		if trayComes() {
			showTray()
		}
	}()
	return false
}

func showTray() bool {
	// Before the icon is there: the desktop is told only then what it's called (its id is the same
	// every time, so that KDE remembers to show it), and that a click is for ТЯГА to handle (else
	// waybar opens the menu on it).
	systray.SetTitle("tyaga")
	systray.SetOnTapped(openWindow)
	systray.SetIcon(icoPNG(iconICO, 64))
	ready := make(chan struct{})
	start, _ := systray.RunWithExternalLoop(func() { close(ready) }, nil)
	start()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		logf("Tray: not ready")
		return false
	}

	item := func() *systray.MenuItem { return systray.AddMenuItem("", "") } // its words come from show
	status := item()
	systray.AddSeparator()
	open, folder, pick, stop := item(), item(), item(), item()
	systray.AddSeparator()
	update, quitItem := item(), item()
	var resume atomic.Bool // stop says Resume now
	go func() {
		for { // (a click that comes while this isn't waiting is lost, so nothing is done in here)
			select {
			case <-open.ClickedCh:
				go openWindow()
			case <-folder.ClickedCh:
				go openLastFolder()
			case <-pick.ClickedCh:
				go chooseFolder()
			case <-stop.ClickedCh:
				if resume.Load() {
					go trayCommon("resume")
				} else {
					go trayCommon("stop")
				}
			case <-update.ClickedCh:
				go restartToUpdate()
			case <-quitItem.ClickedCh:
				go quit()
			}
		}
	}()

	// say gives an item its words ("": no such item now), and only when they change: after each
	// change the desktop reads the menu again.
	type look struct {
		words string
		on    bool
	}
	looks := map[*systray.MenuItem]look{}
	say := func(m *systray.MenuItem, words string, on bool) {
		now := look{words, on}
		was, known := looks[m]
		if known && was == now {
			return
		}
		looks[m] = now
		if words == "" {
			m.Hide()
			return
		}
		m.SetTitle(strings.ReplaceAll(words, "_", "__")) // (one _ isn't shown: it marks the item's key)
		if on && m.Disabled() {
			m.Enable()
		} else if !on && !m.Disabled() {
			m.Disable()
		}
		if was.words == "" {
			m.Show()
		}
	}
	tip := ""
	show := func() {
		t := trayStatus()
		line := trayLine(t)
		if line == "" {
			line = trayText("Nothing is downloading")
		}
		say(status, line, false)
		say(open, trayText("Open ТЯГА"), true)
		say(folder, trayText("Open the folder"), true)
		say(pick, trayText("Another folder…"), true)
		words, back := trayStop(t)
		resume.Store(back)
		say(stop, words, true)
		upd := ""
		if t.Update != "" {
			upd = fmt.Sprintf(trayText("Update to %s now"), t.Update)
		}
		// Not while something downloads: the restart would stop it (the new version goes in at the
		// next start anyway).
		say(update, upd, t.Busy == 0)
		say(quitItem, trayText("Quit ТЯГА"), true)
		if now := trayTip(t); now != tip {
			tip = now
			systray.SetTooltip(tip)
			systray.SetTitle(noMarkup.Replace(tip))
		}
	}
	show()
	go func() {
		for range time.Tick(700 * time.Millisecond) {
			show()
		}
	}()
	trayOn.Store(true)
	return true
}

// noMarkup: waybar shows the icon's title as its tooltip, and up to version 0.15 reads it as
// markup, which a bare & or < in a song's name breaks.
var noMarkup = strings.NewReplacer("&", "＆", "<", "‹")

// portal is the connection of the folder dialog that's open.
var portal struct {
	sync.Mutex
	conn *dbus.Conn
}

// portalFolder asks for the downloads folder with the desktop's own folder dialog, through the
// desktop portal. "" when nothing was picked (or there's no portal). Asked again while the dialog is
// open, it shows it anew: the old one may be on another workspace. The portal takes a dialog away as the
// connection it was asked for on goes.
func portalFolder() string {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		logf("The folder dialog: %v", err)
		return ""
	}
	defer conn.Close()
	portal.Lock()
	if portal.conn != nil {
		portal.conn.Close()
	}
	portal.conn = conn
	portal.Unlock()
	// The answer comes as a signal on a request object whose name can be worked out ahead
	// (handle_token): listen first, so it can't come before ТЯГА listens.
	token := "tyaga" + strconv.FormatInt(time.Now().UnixNano(), 36)
	sender := strings.ReplaceAll(strings.TrimPrefix(conn.Names()[0], ":"), ".", "_")
	req := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + sender + "/" + token)
	err = conn.AddMatchSignal(dbus.WithMatchObjectPath(req), dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response"))
	if err == nil { // and that the portal has ended: then no answer will come
		err = conn.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, "org.freedesktop.portal.Desktop"))
	}
	if err != nil {
		logf("The folder dialog: %v", err)
		return ""
	}
	sig := make(chan *dbus.Signal, 4)
	conn.Signal(sig)
	opts := map[string]dbus.Variant{
		"handle_token":   dbus.MakeVariant(token),
		"directory":      dbus.MakeVariant(true),
		"modal":          dbus.MakeVariant(true),
		"current_folder": dbus.MakeVariant(append([]byte(downloadsDir()), 0)),
	}
	call := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").Call(
		"org.freedesktop.portal.FileChooser.OpenFile", 0, "", trayText("Where should ТЯГА save downloads?"), opts)
	if call.Err != nil {
		logf("The folder dialog: %v", call.Err)
		return ""
	}
	for s := range sig {
		if s.Name == "org.freedesktop.DBus.NameOwnerChanged" && len(s.Body) == 3 && s.Body[2] == "" {
			logf("The folder dialog: the desktop portal has ended")
			return ""
		}
		if s.Path != req || len(s.Body) < 2 {
			continue
		}
		if code, _ := s.Body[0].(uint32); code != 0 {
			return "" // cancelled
		}
		res, _ := s.Body[1].(map[string]dbus.Variant)
		uris, _ := res["uris"].Value().([]string)
		if len(uris) == 0 {
			return ""
		}
		u, err := url.Parse(uris[0])
		if err != nil || u.Scheme != "file" {
			return ""
		}
		return u.Path
	}
	return ""
}
