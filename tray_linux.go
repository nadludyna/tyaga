//go:build linux

package main

// ТЯГА's tray icon on Linux, and what else it asks the desktop for over D-Bus:
//   - the tray icon (StatusNotifierItem: waybar's tray in Omarchy, KDE, GNOME with the
//     AppIndicator extension): a click opens the window; its menu says what's going on and has
//     the window, the folder, cancelling the download and Quit (the desktop draws the menu: it
//     can't be ТЯГА's own little page as on Windows); its tooltip shows the progress;
//   - notifications (org.freedesktop.Notifications: mako in Omarchy);
//   - the folder dialog (the desktop portal's file chooser: the desktop's own dialog).

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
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

// trayText is a tray or notification line in the page's language (lastLang).
func trayText(en string) string {
	mu.Lock()
	ru := lastLang == "ru"
	mu.Unlock()
	if !ru {
		return en
	}
	if t, ok := map[string]string{
		"Open ТЯГА":                         "Открыть ТЯГУ",
		"Open the folder":                   "Открыть папку",
		"Choose a folder…":                  "Выбрать папку…",
		"Cancel the download":               "Отменить загрузку",
		"Quit":                              "Выйти",
		"Done ✓":                            "Готово ✓",
		"Failed":                            "Ошибка",
		"Update to %s now":                  "Обновить до %s сейчас",
		"Nothing downloading":               "Ничего не качается",
		"Waiting for YouTube":               "Ждём YouTube",
		"Starting":                          "Начинаем",
		"ТЯГА is in the tray":               "ТЯГА в трее",
		"Where should ТЯГА save downloads?": "Куда ТЯГЕ сохранять загрузки?",
		"Downloads go on. Click the icon to open ТЯГА; Quit is in its menu.": "Загрузки идут. Нажмите на значок, чтобы открыть ТЯГУ; выход — в его меню.",
	}[en]; ok {
		return t
	}
	return en
}

// startTray shows the tray icon, if the desktop has a tray. Says whether it did.
func startTray() bool {
	if !trayHost() {
		logf("No tray on this desktop: ТЯГА quits once its window is closed and nothing is downloading")
		return false
	}
	ready := make(chan struct{})
	start, _ := systray.RunWithExternalLoop(func() { close(ready) }, nil)
	start()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		logf("Tray: not ready")
		return false
	}
	systray.SetIcon(icoPNG(iconICO, 64))
	systray.SetTitle("ТЯГА")
	systray.SetTooltip(named())
	systray.SetOnTapped(openWindow)

	name := systray.AddMenuItem(named(), "")
	name.Disable()
	status := systray.AddMenuItem(trayText("Nothing downloading"), "")
	status.Disable()
	systray.AddSeparator()
	open := systray.AddMenuItem(trayText("Open ТЯГА"), "")
	folder := systray.AddMenuItem(trayText("Open the folder"), "")
	pick := systray.AddMenuItem(trayText("Choose a folder…"), "")
	cancel := systray.AddMenuItem(trayText("Cancel the download"), "")
	cancel.Disable()
	systray.AddSeparator()
	update := systray.AddMenuItem("", "") // shown once a new version is downloaded (update.go)
	update.Hide()
	quitItem := systray.AddMenuItem(trayText("Quit"), "")
	go func() {
		for {
			select {
			case <-open.ClickedCh:
				openWindow()
			case <-folder.ClickedCh:
				mu.Lock()
				dir := dirFor(lastAudio, lastLang)
				mu.Unlock()
				os.MkdirAll(dir, 0o755)
				openFolder(dir)
			case <-pick.ClickedCh:
				go chooseFolder()
			case <-cancel.ClickedCh:
				trayCommon("cancel")
			case <-update.ClickedCh:
				go restartToUpdate()
			case <-quitItem.ClickedCh:
				go quit()
			}
		}
	}()
	go func() { // what's going on: the menu's top line and the tooltip, as the Windows tray has them
		last := ""
		for range time.Tick(700 * time.Millisecond) {
			t := trayStatus()
			line := trayText("Nothing downloading")
			switch {
			case t.Title == "":
			case t.Wait > 0 && t.Item <= 0:
				line = trayText("Waiting for YouTube") + " · " + t.Title
			case t.Item <= 0:
				line = trayText("Starting") + " · " + t.Title
			default:
				line = strconv.Itoa(int(t.Item)) + "% · " + t.Title
			}
			upd := ""
			if t.Update != "" {
				upd = fmt.Sprintf(trayText("Update to %s now"), t.Update)
			}
			labels := strings.Join([]string{line, trayText("Open ТЯГА"), trayText("Open the folder"), trayText("Choose a folder…"),
				trayText("Cancel the download"), trayText("Quit"), fmt.Sprint(t.Busy > 0), upd}, "\n")
			if labels == last {
				continue
			}
			last = labels
			status.SetTitle(line)
			open.SetTitle(trayText("Open ТЯГА"))
			folder.SetTitle(trayText("Open the folder"))
			pick.SetTitle(trayText("Choose a folder…"))
			cancel.SetTitle(trayText("Cancel the download"))
			quitItem.SetTitle(trayText("Quit"))
			// Not while something downloads: the restart would stop it (it goes in at the next
			// start anyway).
			if upd == "" {
				update.Hide()
			} else {
				update.SetTitle(upd)
				update.Show()
				if t.Busy > 0 {
					update.Disable()
				} else {
					update.Enable()
				}
			}
			if t.Title != "" {
				cancel.Enable()
				systray.SetTooltip("ТЯГА · " + line)
			} else {
				cancel.Disable()
				systray.SetTooltip(named())
			}
		}
	}()
	trayOn.Store(true)
	return true
}

// desktopNotice: a notification that isn't about a download (update.go).
var desktopNotice = notify

// notify shows a desktop notification from ТЯГА.
func notify(title, text string) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return
	}
	call := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications").Call(
		"org.freedesktop.Notifications.Notify", 0, "ТЯГА", uint32(0), "", title, text, []string{},
		map[string]dbus.Variant{}, int32(-1))
	if call.Err != nil {
		logf("Notification: %v", call.Err)
	}
}

// portalFolder asks for the downloads folder with the desktop's own folder dialog, through the
// desktop portal. "" when nothing was picked (or there's no portal).
func portalFolder() string {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		logf("The folder dialog: %v", err)
		return ""
	}
	defer conn.Close()
	// The answer comes as a signal on a request object whose name can be worked out ahead
	// (handle_token): listen first, so it can't come before ТЯГА listens.
	token := "tyaga" + strconv.FormatInt(time.Now().UnixNano(), 36)
	sender := strings.ReplaceAll(strings.TrimPrefix(conn.Names()[0], ":"), ".", "_")
	req := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + sender + "/" + token)
	if err := conn.AddMatchSignal(dbus.WithMatchObjectPath(req), dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response")); err != nil {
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
