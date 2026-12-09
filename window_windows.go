//go:build windows

package main

// ТЯГА's own window on Windows (Wails, on the Edge WebView2 that comes with Windows 10/11).
// The page and its API are the same as in the browser; Wails just serves them to the window
// itself, with no network port at all. The window lives next to a tray icon:
//   - the window is the page's cards themselves: no frame and no background, the desktop
//     shows around them; the first card's top row (logo, buttons) and the gaps drag it;
//   - its size is fixed, so nothing jumps: the download list scrolls inside its card;
//   - the close button hides the window to the tray, downloads go on;
//   - a click on the tray icon brings the window back;
//   - Quit in the tray menu stops everything and exits.

import (
	_ "embed"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows/registry"
)

// place shows the window for the first time, in the middle of the screen (see runWindow).
var place = func() {}

//go:embed winres/icon.ico
var trayIcon []byte

// exitApp is how quit() leaves: through Wails when there's a window, so the tray icon
// disappears with it instead of hanging around until the mouse passes over it.
var exitApp = func() { os.Exit(0) }

// windowControl is what the page's own window buttons do (the window has no system title bar).
var windowControl = func(action string, n int) {}

// runWindow opens ТЯГА in its own window and returns when ТЯГА quits.
// A second launch from the same folder doesn't start a second ТЯГА: it brings up the window
// of the running one (a copy in another folder is a different ТЯГА and runs side by side).
func runWindow(token string) bool {
	trimWebview(webviewDataDir())
	var win *application.WebviewWindow
	showWin := func() {
		if win == nil {
			return
		}
		place()
		win.Show()
		if win.IsMinimised() {
			win.UnMinimise()
		}
		win.Focus()
	}

	app := application.New(application.Options{
		Name:        "ТЯГА",
		Description: "YouTube video and audio downloader",
		Assets: application.AssetOptions{
			Handler:        handler(token),
			DisableLogging: true,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               "tyaga-" + folderID(),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { showWin() },
		},
		Windows: application.WindowsOptions{
			WebviewUserDataPath:           webviewDataDir(),
			AdditionalBrowserArgs:         lightWebview,
			DisableQuitOnLastWindowClosed: true, // the window only hides; Quit is in the tray
		},
	})
	// Past this point this is the only ТЯГА from this folder: a second one has already exited above.
	openLog()
	logf("ТЯГА %s is running. Files go to %s", version, filesGoTo())
	exitApp = func() { app.Quit() }

	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:           "ТЯГА",
		Width:           winWidth,
		Height:          winHeight,
		DisableResize:   true,
		InitialPosition: application.WindowCentered,
		Hidden:          true,                    // shown by place() once the page has set the height, centred
		URL:             "/?t=" + token + "&w=1", // w: the page is the window (see html.app in ui/page.css)
		Frameless:       true,
		BackgroundType:  application.BackgroundTypeTransparent,
		DevToolsEnabled: os.Getenv("TYAGA_DEVTOOLS") == "1",
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionNotifications: application.PermissionAllow,
		},
		Windows: application.WindowsWindow{
			Theme:                             application.SystemDefault,
			DisableFramelessWindowDecorations: true, // no frame or square shadow around the cards
			NonClientRegionSupport:            true, // the page's "app-region: drag" parts drag it like a title bar
		},
	})
	// The window's full height: the page's, or less on a small screen (or with big scaling),
	// so it doesn't go under the taskbar. The page asks for it when the list unfolds and for
	// just the cards' height when it folds; the top edge stays where it is.
	var fullHeight atomic.Int64
	fullHeight.Store(winHeight)
	win.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		if sc, err := win.GetScreen(); err == nil && sc != nil && sc.WorkArea.Height > 0 {
			fullHeight.Store(int64(min(winHeight, sc.WorkArea.Height-16)))
		}
	})
	// At start the window stays hidden until the page has told it how tall it is (the list
	// folds when it's empty), then it appears in the middle of the screen. Centring it at its
	// first size and then shrinking it left it high up. If the page never asks, it shows anyway.
	windowHidden = func() bool { return !win.IsVisible() || win.IsMinimised() }
	var placed atomic.Bool
	place = func() {
		if placed.CompareAndSwap(false, true) {
			win.Center()
			win.Show()
			win.Focus()
		}
	}
	go func() { time.Sleep(3 * time.Second); place() }()
	// Growing keeps the top edge where it is, unless the bottom would go under the taskbar:
	// then the window moves up just enough (a folded window sits in the middle of the screen,
	// so unfolding it usually does need that).
	onScreen := func() {
		sc, err := win.GetScreen()
		if err != nil || sc == nil || sc.WorkArea.Height == 0 {
			return
		}
		b, wa := win.Bounds(), sc.WorkArea
		if bottom := wa.Y + wa.Height - 8; b.Y+b.Height > bottom {
			b.Y = max(wa.Y+8, bottom-b.Height)
			win.SetBounds(b)
		}
	}
	// × (or Alt+F4) hides the window to the tray, and says so the first time only: downloads go
	// on there. Every time was annoying (the owner).
	toTray := func() {
		win.Hide()
		told := false
		changeSettings(func(s *settings) { told, s.TrayTold = s.TrayTold, true })
		if told {
			return
		}
		trayBalloon("ТЯГА is in the tray", "Downloads go on. Click the icon to open ТЯГА; Quit is in its menu.")
	}
	windowControl = func(action string, n int) {
		full := int(fullHeight.Load())
		switch action {
		case "min":
			win.Minimise()
		case "close":
			toTray()
		case "drag": // the page got a press on the header that Windows didn't take as the title bar
			// WebView2 tells Windows which parts of the page drag the window (app-region). With
			// a scrolling links box it stopped doing so (builds 38, 39: ten links pasted, the
			// window couldn't be moved), so the page asks, and the drag starts the way Windows'
			// own title bars start it (as Wails does for its --wails-draggable).
			application.InvokeSync(func() {
				if h := w32.HWND(uintptr(win.NativeWindow())); h != 0 {
					w32.ReleaseCapture()
					w32.PostMessage(h, w32.WM_NCLBUTTONDOWN, w32.HTCAPTION, 0)
				}
			})
		case "top": // the pin: ТЯГА stays over every other window (or not), as the page asks
			win.SetAlwaysOnTop(n == 1)
		case "full":
			win.SetSize(winWidth, full)
			onScreen()
			place()
		case "height":
			want := max(120, min(n, full))
			t0, y0 := time.Now(), win.Bounds().Y
			win.SetSize(winWidth, want)
			onScreen()
			place()
			b := win.Bounds()
			if b.Height != want {
				logf("Window: the page asked for %d (limit %d) and got %d", n, full, b.Height)
			}
			// How long Windows takes and whether the window had to move up: to see what a
			// stutter on his PC is made of (the stand can't show real window resizing).
			if took := time.Since(t0); took > 30*time.Millisecond || b.Y != y0 {
				logf("Window: resized to %d in %d ms, moved by %d", want, took.Milliseconds(), b.Y-y0)
			}
		}
	}
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		toTray()
	})

	// The tray icon's menu (right click): a little window of ТЯГА's own (ui/menu.html) in the same
	// look as the main one, instead of Windows' grey menu. It opens by the mouse, over the
	// taskbar, and goes away when you click anywhere else. Quitting while something downloads
	// asks in the menu itself.
	menuWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:          "ТЯГА",
		Width:          menuWidth,
		Height:         menuHeight,
		DisableResize:  true,
		Hidden:         true,
		AlwaysOnTop:    true,
		URL:            "/menu?t=" + token,
		Frameless:      true,
		BackgroundType: application.BackgroundTypeTransparent,
		Windows: application.WindowsWindow{
			Theme:                             application.SystemDefault,
			DisableFramelessWindowDecorations: true,
			HiddenOnTaskbar:                   true,
		},
	})
	// Shown: when. Windows sends a right click twice (button up, then "context menu"), and the
	// taskbar takes the focus back for a moment right after the click; neither may close it.
	var menuShown atomic.Int64
	menuWin.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) {
		// A moment later: the menu fades its card out first (ui/menu.html, away), then it's hidden.
		time.AfterFunc(120*time.Millisecond, func() {
			if time.Since(time.UnixMilli(menuShown.Load())) > 500*time.Millisecond {
				menuWin.Hide()
			}
		})
	})
	showMenu := func() {
		if time.Since(time.UnixMilli(menuShown.Load())) < 400*time.Millisecond {
			return
		}
		menuShown.Store(time.Now().UnixMilli())
		hwnd := w32.HWND(uintptr(menuWin.NativeWindow()))
		if hwnd == 0 {
			logf("Tray menu: its window isn't there")
		} else {
			if x, y, ok := w32.GetCursorPos(); ok {
				// In screen pixels: above the mouse (the taskbar is usually at the bottom),
				// centred on it, kept inside the screen's free area.
				r := w32.GetWindowRect(hwnd)
				w, h := int(r.Right-r.Left), int(r.Bottom-r.Top)
				mi := w32.MONITORINFO{}
				mi.CbSize = uint32(unsafe.Sizeof(mi))
				w32.GetMonitorInfo(w32.MonitorFromPoint(x, y, w32.MONITOR_DEFAULTTONEAREST), &mi)
				wa := mi.RcWork
				nx, ny := x-w/2, y-h
				if ny < int(wa.Top) {
					ny = y // taskbar on top
				}
				nx = max(int(wa.Left), min(nx, int(wa.Right)-w))
				ny = max(int(wa.Top), min(ny, int(wa.Bottom)-h))
				w32.SetWindowPos(hwnd, 0, nx, ny, 0, 0, w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOACTIVATE)
				logf("Tray menu: at %d,%d, %dx%d (mouse %d,%d)", nx, ny, w, h, x, y)
			}
		}
		menuWin.Show()
		menuWin.Focus()
		if hwnd != 0 {
			w32.SetForegroundWindow(hwnd)
		}
	}
	pickFolder = func() string {
		dir, err := app.Dialog.OpenFile().CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(true).
			SetTitle("Where should ТЯГА save downloads?").SetDirectory(downloadsDir()).AttachToWindow(win).PromptForSingleSelection()
		if err != nil {
			logf("The folder dialog failed: %v", err)
		}
		return dir
	}
	trayAction = func(what string) any {
		if r, ok := trayCommon(what); ok {
			return r
		}
		switch what {
		case "open":
			menuWin.Hide()
			showWin()
		case "folder":
			menuWin.Hide()
			mu.Lock()
			dir := dirFor(lastAudio, lastLang)
			mu.Unlock()
			os.MkdirAll(dir, 0o755)
			openFolder(dir)
		case "pick":
			menuWin.Hide()
			go chooseFolder()
		case "update":
			menuWin.Hide()
			go func() { time.Sleep(100 * time.Millisecond); restartToUpdate() }()
		case "quit":
			menuWin.Hide()
			go func() { time.Sleep(100 * time.Millisecond); quit() }() // let the answer reach the menu first
		case "hide":
			if time.Since(time.UnixMilli(menuShown.Load())) > 500*time.Millisecond {
				menuWin.Hide()
			}
		}
		return map[string]bool{"ok": true}
	}

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip(named())
	tray.OnClick(showWin)
	tray.OnRightClick(showMenu)

	go showProgress(win, tray)
	loadQueue()
	go keepQueue()
	go setupTools()
	if err := app.Run(); err != nil {
		fail("Could not open the window: " + err.Error())
	}
	return true
}

// The window's size: the page's cards plus a little room for their shadows.
const winWidth, winHeight = 653, 800 // exactly the options row, the same 8 px between every button (the owner); the page gets ~10 px less than this (Windows' edges, measured on the owner's PC, 23.11)

// The tray menu's window: the menu card (ui/menu.html) plus room for its shadow.
const menuWidth, menuHeight = 296, 284 // measured: the card is 280×207 with the corner of sky on top and the "what's going on" lines, 28 px more with several downloads (the current one's line and "40 % of all"), 30 more with "Update to … now", plus room for the shadow; 280 wide fits the longest lines ("123 МБ из 456 МБ · ещё 12:34", "99 % от всего · загрузка 10 из 12") beside the ✕

// lightWebview: WebView2 is Edge inside, and by itself it downloads Edge's add-ons into its
// data folder (DRM for Netflix, speech recognition, ad-block lists: some 60 MB) and phones home.
// ТЯГА's page needs none of it.
var lightWebview = []string{"--disable-component-update", "--disable-background-networking"}

// trimWebview deletes what WebView2 only keeps to be faster next time or downloaded by itself,
// before it starts (while it runs, its files are locked). What's left is a few MB: the
// page's switches and the sign-in.
func trimWebview(dir string) {
	ebw := filepath.Join(dir, "EBWebView")
	for _, d := range []string{"GrShaderCache", "ShaderCache", "GraphiteDawnCache", "component_crx_cache",
		"WidevineCdm", "Subresource Filter", "Speech Recognition", "hyphen-data", "BrowserMetrics", "Crashpad",
		"OnDeviceHeadSuggestModel", "ZxcvbnData", "SafetyTips", "TrustTokenKeyCommitments"} {
		os.RemoveAll(filepath.Join(ebw, d))
	}
	for _, d := range []string{"Cache", "Code Cache", "GPUCache", "DawnGraphiteCache", "DawnWebGPUCache"} {
		os.RemoveAll(filepath.Join(ebw, "Default", d))
	}
}

// hideDataDir makes tyaga-data a hidden folder: it's ТЯГА's business, not something to look at.
func hideDataDir(d string) {
	if p, err := syscall.UTF16PtrFromString(d); err == nil {
		if a, err := syscall.GetFileAttributes(p); err == nil {
			syscall.SetFileAttributes(p, a|syscall.FILE_ATTRIBUTE_HIDDEN)
		}
	}
}

// webviewDataDir is where WebView2 keeps its cache and the page's remembered switches: in
// tyaga-data (data.go), so every copy of ТЯГА has its own.
func webviewDataDir() string { return filepath.Join(dataDir, "webview") }

// ---------------------------------------------------------------------------
//  The sign-in window (login.go)
// ---------------------------------------------------------------------------

const canLogin = true

// defaultBrowser is the browser that opens links, as yt-dlp names it ("" = unknown).
func defaultBrowser() string {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	id, _, _ := k.GetStringValue("ProgId")
	for _, p := range []struct{ prefix, name string }{
		{"Brave", "brave"}, {"Firefox", "firefox"}, {"ChromeHTML", "chrome"}, {"MSEdge", "edge"},
		{"Vivaldi", "vivaldi"}, {"Opera", "opera"}, {"Chromium", "chromium"}, {"Whale", "whale"},
	} {
		if strings.HasPrefix(id, p.prefix) {
			return p.name
		}
	}
	return ""
}

// signedInJS runs on every page of the sign-in window: once YouTube is open with an account
// (SAPISID is the cookie YouTube's own scripts read to make signed-in requests), it tells ТЯГА.
// It keeps checking, since the cookie can arrive a moment after the page.
const signedInJS = `(function () {
  if (window.__tyaga) return; window.__tyaga = 1;
  var t = setInterval(function () {
    if (/(^|\.)youtube\.com$/.test(location.hostname) && /(^|; )(__Secure-3PAPISID|SAPISID)=/.test(document.cookie)) {
      clearInterval(t);
      window.chrome.webview.postMessage('tyaga:signed-in');
    }
  }, 500);
})()`

// runLogin is ТЯГА started with -login: one ordinary window with Google's sign-in page, in a
// web view with its own data folder, so its cookies can be read once it's closed. It closes by
// itself once you're signed in (or when you close it). Started again while open, it brings up
// the open one.
func runLogin() {
	trimWebview(loginDir())
	var win *application.WebviewWindow
	var app *application.App
	app = application.New(application.Options{
		Name:   "ТЯГА",
		Assets: application.AssetOptions{Handler: http.NotFoundHandler(), DisableLogging: true},
		RawMessageHandler: func(_ application.Window, msg string, from *application.OriginInfo) {
			if msg == "tyaga:signed-in" && from != nil && strings.HasSuffix(strings.SplitN(strings.TrimPrefix(from.Origin, "https://"), "/", 2)[0], "youtube.com") {
				app.Quit()
			}
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "tyaga-login-" + folderID(),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if win != nil {
					win.Show()
					win.Focus()
				}
			},
		},
		Windows: application.WindowsOptions{WebviewUserDataPath: loginDir(), AdditionalBrowserArgs: lightWebview},
	})
	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:           "ТЯГА · sign in to YouTube",
		Width:           520,
		Height:          760,
		InitialPosition: application.WindowCentered,
		// Not URL + ExecJS: Wails holds ExecJS back until its own page script says it's ready,
		// which never happens on Google's and YouTube's pages, so the check never ran. A start
		// page with JS instead: Wails then adds the JS as a script that runs at the start of
		// every page the window opens, and the start page goes on to Google's sign-in.
		HTML:    `<!doctype html><meta charset="utf-8"><script>location.replace(` + strconv.Quote(signInURL) + `)</script>`,
		JS:      signedInJS,
		Windows: application.WindowsWindow{Theme: application.SystemDefault},
	})
	app.Run()
}

// loginDir is the sign-in window's web view data, next to the main window's.
func loginDir() string { return filepath.Join(dataDir, "login") }

// loginProfile is the sign-in window's browser profile (a folder), where yt-dlp finds the cookies.
func loginProfile() string { return filepath.Join(loginDir(), "EBWebView", "Default") }

// loginCookies is how yt-dlp is told to read them.
func loginCookies() string { return "chrome:" + loginProfile() }

// ---------------------------------------------------------------------------
//  A message from the tray icon
// ---------------------------------------------------------------------------

var findWindowEx = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowExW")

// desktopNotice: a notification that isn't about a download (update.go).
var desktopNotice = trayBalloon

// trayBalloon shows a Windows notification from ТЯГА's tray icon. Wails has no call for it,
// so this finds the icon itself: Wails keeps it on a hidden message window of its window
// class, with id 1 for the first (and only) tray icon. Windows says no to every other window.
func trayBalloon(title, text string) {
	class := w32.MustStringToUTF16Ptr("WailsWebviewWindow")
	var after uintptr
	for i := 0; i < 16; i++ {
		h, _, _ := findWindowEx.Call(uintptr(w32.HWND_MESSAGE), after, uintptr(unsafe.Pointer(class)), 0)
		if h == 0 {
			// Found by Wails' window class name: if a Wails update renames it, say so in the log.
			logf("No tray notification: the tray icon's window wasn't found (%d tried)", i)
			return
		}
		after = h
		nid := w32.NOTIFYICONDATA{HWnd: w32.HWND(h), UID: 1, UFlags: w32.NIF_INFO, DwInfoFlags: w32.NIIF_INFO}
		nid.CbSize = uint32(unsafe.Sizeof(nid))
		copy(nid.SzInfoTitle[:len(nid.SzInfoTitle)-1], w32.MustStringToUTF16(title))
		copy(nid.SzInfo[:len(nid.SzInfo)-1], w32.MustStringToUTF16(text))
		if w32.ShellNotifyIcon(w32.NIM_MODIFY, &nid) {
			return
		}
	}
}

// ---------------------------------------------------------------------------
//  Progress on the taskbar button and the tray icon
// ---------------------------------------------------------------------------

// showProgress puts the download's progress on ТЯГА's taskbar button (a bar across the icon,
// like a browser's download), so it can be watched with the window out of the way, and in
// the tray icon's tooltip. Yellow while YouTube makes it wait, moving while there's no number
// yet, nothing when nothing downloads.
func showProgress(win *application.WebviewWindow, tray *application.SystemTray) {
	time.Sleep(2 * time.Second) // the window is up by then
	var tb *taskbarList
	application.InvokeSync(func() { tb = newTaskbarList() })
	if tb == nil {
		logf("Taskbar progress: not available")
	}
	last := ""
	for range time.Tick(700 * time.Millisecond) {
		state, value, tip := 0, 0, named()
		mu.Lock()
		for _, j := range jobs {
			if j.Status != "running" {
				continue
			}
			p := int(j.Progress)
			switch {
			case j.Wait > 0 && p <= 0:
				state, tip = 8, "ТЯГА · waiting for YouTube" // TBPF_PAUSED
			case p <= 0:
				state, tip = 1, "ТЯГА · starting" // TBPF_INDETERMINATE
			default:
				state, value, tip = 2, p, "ТЯГА · "+strconv.Itoa(p)+"%" // TBPF_NORMAL
			}
			if j.Wait > 0 && p > 0 {
				state = 8
			}
			break
		}
		mu.Unlock()
		now := fmt.Sprint(state, value)
		if now == last {
			continue
		}
		last = now
		tray.SetTooltip(tip)
		if tb != nil {
			hwnd := uintptr(win.NativeWindow())
			application.InvokeSync(func() { tb.set(hwnd, state, value) })
		}
	}
}

// taskbarList is Windows' ITaskbarList3, just the two calls for the progress bar.
type taskbarList struct{ vtbl *[21]uintptr }

func newTaskbarList() *taskbarList {
	clsid := syscall.GUID{Data1: 0x56FDF344, Data2: 0xFD6D, Data3: 0x11D0, Data4: [8]byte{0x95, 0x8A, 0x00, 0x60, 0x97, 0xC9, 0xA0, 0x90}}
	iid := syscall.GUID{Data1: 0xEA1AFB91, Data2: 0x9E28, Data3: 0x4B86, Data4: [8]byte{0x90, 0xE9, 0x9E, 0x9F, 0x8A, 0x5E, 0xEF, 0xAF}}
	var t *taskbarList
	const inprocServer = 0x1
	if hr := w32.CoCreateInstance(&clsid, inprocServer, &iid, uintptr(unsafe.Pointer(&t))); hr != 0 || t == nil {
		return nil
	}
	if r, _, _ := syscall.SyscallN(t.vtbl[3], uintptr(unsafe.Pointer(t))); r != 0 { // HrInit
		return nil
	}
	return t
}

// set: state 0 = no bar, 1 = moving (no number), 2 = value of 100, 8 = paused (yellow).
func (t *taskbarList) set(hwnd uintptr, state, value int) {
	self := uintptr(unsafe.Pointer(t))
	syscall.SyscallN(t.vtbl[10], self, hwnd, uintptr(state)) // SetProgressState
	if state == 2 || state == 8 {
		syscall.SyscallN(t.vtbl[9], self, hwnd, uintptr(value), 100) // SetProgressValue
	}
}

// desktopEntry: a Linux launcher; Windows has none to print.
func desktopEntry() string { return "" }
