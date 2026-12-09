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
//   - The window is moved by its header and the space around the cards: the page says where a
//     press landed (the mousedown handler in ui/page.js), GTK takes it from there.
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

// appID is the window's name for the desktop (Wayland's app_id): the launcher's StartupWMClass,
// so the taskbar shows ТЯГА's icon. One for every copy: GTK isn't asked to keep one per name.
const appID = "io.github.nadludyna.tyaga"

func init() {
	gtkStart = startGTKPage
	gtkClass = func() string {
		if gtkAvailable() == "" {
			return appID
		}
		return ""
	}
}

// gtkAvailable: a desktop to show a window on, and GTK4 and WebKitGTK 6.0 there to show it (every
// library Wails loads). Why not, for the log; "" if it can be had.
func gtkAvailable() string {
	switch {
	case os.Getenv("TYAGA_WINDOW") == "browser":
		return "TYAGA_WINDOW=browser"
	case os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("DISPLAY") == "":
		return "no desktop"
	}
	for _, lib := range []string{"libglib-2.0.so.0", "libgobject-2.0.so.0", "libgio-2.0.so.0",
		"libgtk-4.so.1", "libwebkitgtk-6.0.so.4", "libjavascriptcoregtk-6.0.so.1", "libsoup-3.0.so.0"} {
		if _, err := purego.Dlopen(lib, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return "no " + lib + ". For ТЯГА's own window install GTK4 and WebKitGTK 6.0 (Arch: webkitgtk-6.0)"
		}
	}
	return ""
}

var gtkShown atomic.Bool // the window is on the screen (not hidden to the tray)

// startGTKPage opens ТЯГА's own window and runs it until ТЯГА quits. False if it can't be had.
func startGTKPage(address string) bool {
	if why := gtkAvailable(); why != "" {
		logf("Window: a browser's app window (%s)", why)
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
	windowWidth = winWidth
	startTray()

	app := application.New(application.Options{
		Name: "ТЯГА",
		Assets: application.AssetOptions{
			Handler:        handler(token),
			DisableLogging: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true, // × hides it to the tray
			ProgramName:                   "tyaga",
			ApplicationID:                 appID,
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
		DisableResize:  true, // as on Windows: the page sets its size, the user doesn't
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
		case "drag": // a press on the header or around the cards (ui/page.js): GTK moves the window
			if hasPointer() {
				gw.HandleMessage("wails:drag")
			}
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
	if err := app.Run(); err != nil {
		fail("Could not open the window: " + err.Error())
	}
	// Run ends only when GTK does (SIGTERM, as when the desktop session ends): ТЯГА with it,
	// not left running with no window.
	logf("The window has ended. Bye.")
	quit()
	return true
}

// gtkEnv points WebKit's data and cache into tyaga-data: WebKitGTK puts them under
// $XDG_DATA_HOME and $XDG_CACHE_HOME (~/.local/share, ~/.cache) by the program's name and has no
// setting for it. Programs ТЯГА starts get the user's values back (userEnviron).
func gtkEnv() {
	setOwnEnv("XDG_DATA_HOME", filepath.Join(dataDir, "webkit", "data"))
	setOwnEnv("XDG_CACHE_HOME", filepath.Join(dataDir, "webkit", "cache"))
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

// hasPointer: the desktop has a mouse for GTK to move the window with. Without one (a headless
// compositor) Wails' drag hands GDK no device and ТЯГА crashes.
func hasPointer() bool {
	gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return false
	}
	var seat, pointer func(uintptr) uintptr
	var defaultDisplay func() uintptr
	purego.RegisterLibFunc(&defaultDisplay, gtk, "gdk_display_get_default")
	purego.RegisterLibFunc(&seat, gtk, "gdk_display_get_default_seat")
	purego.RegisterLibFunc(&pointer, gtk, "gdk_seat_get_pointer")
	ok := false
	application.InvokeSync(func() {
		if d := defaultDisplay(); d != 0 {
			if s := seat(d); s != 0 {
				ok = pointer(s) != 0
			}
		}
	})
	return ok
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
