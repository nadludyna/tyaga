//go:build linux && purego

package main

// ТЯГА's own window on Linux, as on Windows: the page in a frameless, transparent window (the
// cards are the window), GTK4 with WebKitGTK through Wails' purego backend. Nothing is linked:
// GTK4 and WebKitGTK are loaded when ТЯГА starts, so the one file still runs anywhere, and
// without them (webkitgtk-6.0 not installed) the window is a browser's app window as before
// (window_linux.go). TYAGA_WINDOW=browser asks for that one too.
//
//   - The window shows once the page has said how tall it is, and follows the page's height
//     (askHeight in ui/page.js). On Hyprland it's floated, centred and sized through Hyprland's
//     socket, as the browser's window is (placeWindow, fitWindow).
//   - × and the desktop's close hide it to the tray (tray_linux.go); the tray's click and a second
//     launch bring it back. The pin works only on Hyprland (a Wayland program can't keep its
//     window on top elsewhere), minimise everywhere but Hyprland (it has none): data-gtk in
//     ui/page.css.
//   - WebKit keeps its data (the page's switches, its cache) in tyaga-data/webkit, not in the
//     user's ~/.local/share and ~/.cache (gtkEnv).
//   - A download that ends while the window is hidden is said in a desktop notification
//     (WebKitGTK gives the page no notifications of its own).

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func init() { gtkStart = startGTKPage }

// gtkAvailable: a desktop to show a window on, and GTK4 and WebKitGTK 6.0 there to show it.
func gtkAvailable() bool {
	switch {
	case os.Getenv("TYAGA_WINDOW") == "browser":
		return false
	case os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("DISPLAY") == "":
		return false
	}
	for _, lib := range []string{"libgtk-4.so.1", "libwebkitgtk-6.0.so.4"} {
		if _, err := purego.Dlopen(lib, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			logf("Window: no %s (%v): the window is a browser's. For ТЯГА's own window install GTK4 and WebKitGTK 6.0 (Arch: webkitgtk-6.0)", lib, err)
			return false
		}
	}
	return true
}

var gtkShown atomic.Bool // the window is on the screen (not hidden to the tray)

// startGTKPage opens ТЯГА's own window and runs it until ТЯГА quits. False if it can't be had.
func startGTKPage(address string) bool {
	if !gtkAvailable() {
		return false
	}
	gtkEnv()
	token := ""
	if i := strings.Index(address, "?t="); i >= 0 {
		token = address[i+3:]
	}
	page := "/?t=" + token + "&w=1&gtk=1"
	hyprland := hyprSocket() != ""
	if hyprland {
		page += "&wm=hypr"
	}
	pickFolder = portalFolder
	canLogin = true
	tray := startTray()

	app := application.New(application.Options{
		Name: "ТЯГА",
		Assets: application.AssetOptions{
			Handler:        handler(token),
			DisableLogging: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true, // × hides it to the tray
			ProgramName:                   "tyaga",
			ApplicationID:                 "io.github.nadludyna.tyaga.f" + folderID(),
		},
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		application.InvokeSync(transparentWindows)
	})
	gw := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:          "ТЯГА",
		Width:          winWidth,
		Height:         firstHeight(loadSettings().Height),
		Hidden:         true, // shown once the page has said how tall it is
		URL:            page,
		Frameless:      true,
		BackgroundType: application.BackgroundTypeTransparent,
	})
	hide := func() {
		gtkShown.Store(false)
		gw.Hide()
		windowClosed()
	}
	gw.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel() // the desktop's close (Super+W, Alt+F4): to the tray, as ×
		hide()
	})
	show := func() {
		gw.Show()
		gw.Focus()
		if !gtkShown.Swap(true) && hyprland { // shown again: a new window for Hyprland, floated again
			go placeWindow(os.Getpid())
		}
	}
	gtkOpen = func() {
		win.Lock()
		win.opened++ // a window that comes back stops a quit with no tray (windowClosed)
		win.Unlock()
		show()
	}
	asked := false
	gtkControl = func(action string, n int) bool {
		switch action {
		case "height":
			// At most the screen's height less room for a panel (KWin maximises a window as tall
			// as the free part of the screen, and then it can't be made shorter).
			if s, err := gw.GetScreen(); err == nil && s != nil && s.WorkArea.Height > 0 {
				n = min(n, s.WorkArea.Height-16)
			}
			n = max(120, min(n, winHeight))
			if !hyprland || !asked {
				gw.SetSize(winWidth, n)
			}
			if !asked {
				asked = true
				show()
			}
			return false // window_linux.go keeps it for next time (and on Hyprland sizes the window)
		case "close":
			hide()
			return true
		case "min":
			gw.Minimise()
			return true
		}
		return false // the pin: Hyprland's (window_linux.go)
	}
	windowHidden = func() bool { return !gtkShown.Load() }
	// Shown anyway if the page doesn't say its height (it failed to load: its error shows).
	time.AfterFunc(3*time.Second, func() {
		if !asked {
			asked = true
			show()
		}
	})
	go notifyEnded()
	logf("Window: ТЯГА's own (GTK4, WebKitGTK)")
	if !tray {
		logf("No tray: ТЯГА quits once its window is closed and nothing is downloading")
	}
	if err := app.Run(); err != nil {
		fail("Could not open the window: " + err.Error())
	}
	return true
}

// gtkEnv points WebKit's data and cache into tyaga-data: WebKitGTK puts them under
// $XDG_DATA_HOME and $XDG_CACHE_HOME (~/.local/share, ~/.cache) by the program's name.
func gtkEnv() {
	os.Setenv("XDG_DATA_HOME", filepath.Join(dataDir, "webkit", "data"))
	os.Setenv("XDG_CACHE_HOME", filepath.Join(dataDir, "webkit", "cache"))
}

// transparentWindows clears the windows' own background (Wails' GTK4 backend leaves
// setTransparent empty; a GTK4 window's background comes from CSS), so what's around the
// page's cards is the desktop, as on Windows.
func transparentWindows() {
	gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	var newProvider func() uintptr
	var load func(uintptr, string, int)
	var display func() uintptr
	var add func(uintptr, uintptr, uint32)
	purego.RegisterLibFunc(&newProvider, gtk, "gtk_css_provider_new")
	purego.RegisterLibFunc(&load, gtk, "gtk_css_provider_load_from_data")
	purego.RegisterLibFunc(&display, gtk, "gdk_display_get_default")
	purego.RegisterLibFunc(&add, gtk, "gtk_style_context_add_provider_for_display")
	p := newProvider()
	load(p, "window, window.background { background: transparent; box-shadow: none; }", -1)
	add(display(), p, 800) // GTK_STYLE_PROVIDER_PRIORITY_USER: over the theme's
}

// notifyEnded says in a desktop notification that a download ended while the window was hidden,
// as the page does on Windows.
func notifyEnded() {
	last := map[int]string{}
	for range time.Tick(time.Second) {
		mu.Lock()
		type end struct {
			done  bool
			title string
		}
		var ends []end
		for _, j := range jobs {
			was := last[j.ID]
			last[j.ID] = j.Status
			if was == "running" && (j.Status == "done" || j.Status == "error") {
				t := j.Title
				if t == "" {
					t = j.URL
				}
				ends = append(ends, end{j.Status == "done", t})
			}
		}
		mu.Unlock()
		if gtkShown.Load() {
			continue
		}
		for _, e := range ends {
			if e.done {
				notify(trayText("Done ✓"), e.title)
			} else {
				notify(trayText("Failed"), e.title)
			}
		}
	}
}
