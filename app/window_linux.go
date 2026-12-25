//go:build linux

package app

// ТЯГА's window on Linux: the page as an app window of a Chromium-family browser (chromium
// --app: no tabs, no address bar), the same engine as WebView2 on Windows, so the page looks and
// behaves the same and the test stand stays true. Wails has no Linux build without CGO and
// WebKitGTK, and its frameless, transparent, self-sizing window fights a tiling desktop.
//   - The browser runs with its own profile in tyaga-data/window: nothing in the person's own
//     browser profile, and no keyring (--password-store=basic: no "unlock your keyring" prompt).
//   - The page's address is http://tyaga.localhost:<port>: Chromium takes any *.localhost to
//     this computer, the port is the same every time for this folder (listenLocal), so the page
//     remembers its switches, and the window gets its own name for the desktop.
//   - On Hyprland (Omarchy) ТЯГА works the window through Hyprland's control socket: it floats,
//     625 px wide and as tall as the page asks, centred; × closes it, the pin keeps it on every
//     workspace. Elsewhere the window has the desktop's own title bar and the page sizes it.
//   - Closing the window leaves ТЯГА in the tray (tray_linux.go), downloads go on; a click on the
//     icon opens the window again, Quit is in its menu. Without a tray (no StatusNotifierItem
//     host) ТЯГА quits once the window is closed and nothing is downloading.
//   - No Chromium-family browser at all: the page opens in the default browser's tab, as before.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/nadludyna/tyaga/winres"
)

// runWindow: on Linux the window is a browser's, served by the local server (Run goes on to
// start it; startPage below opens the window).
func runWindow(token string) bool { return false }

var exitApp = func() {
	closeWindow()
	os.Exit(0)
}

func hideDataDir(string) {} // .tyaga-data: the dot hides it (dataName)

// The window's size: 653 wide as on Windows (the options row exactly); the height is the page's,
// up to 800.
const winWidth, winHeight = 653, 800

// browserWidth: the browser's window is 28 px narrower: its cards fill it, without Windows'
// 14 px margins, and that width went into an empty gap in the options row (the owner, on KDE).
// The page keeps it at this width (keepWidth in ui/page.js). windowWidth is what Hyprland is
// asked for: this, or winWidth for ТЯГА's own window (window_gtk_linux.go), which has margins.
const browserWidth = winWidth - 28

var windowWidth = browserWidth

// winFirst is the height the window opens at when the page hasn't said one yet: about the empty
// window's, which the page then fits. 800 was more than a small screen has room for: KWin
// maximised the window (Chromium under XWayland) and the page couldn't make it shorter (KDE
// Plasma, 1280×800 with a panel), or put its title bar above the screen (Wayland).
const winFirst = 400

// firstHeight is the height the window opens at: the one the page asked for last (it fits the
// screen the page saw: askHeight in ui/page.js), else winFirst.
func firstHeight(saved int) int {
	if saved < 120 || saved > winHeight+200 { // not a height the page asks for: from a window that was tiled
		return winFirst
	}
	return saved
}

func init() {
	startPage = startLinuxPage
	showPage = openWindow
	closesToTray = trayOn.Load
}

// ТЯГА's own window (window_gtk_linux.go, in a build with -tags purego): gtkStart runs it until
// ТЯГА quits, or says false (no GTK4 or WebKitGTK: the browser's window here takes its place);
// once it runs, gtkOpen brings it up and gtkControl does what the page's buttons ask (true:
// done, nothing more to do here). gtkClass is the window's name for the desktop, "" if ТЯГА's own
// window can't be had here.
var (
	gtkStart   func(address string) bool
	gtkOpen    func()
	gtkControl func(action string, n int) bool
	gtkClass   func() string
)

// win is the window and its browser.
var win struct {
	sync.Mutex
	page    string    // the page's address for the window
	cmd     *exec.Cmd // the browser while the window is open
	addr    string    // Hyprland's name for the window, once it's found
	height  int       // the height the page asked for last
	pinned  bool      // the page's pin: on every workspace (Hyprland)
	asked   bool      // the page has said how tall it is since the window opened (then it floats)
	tab     bool      // no Chromium-family browser: the page is in a browser tab
	closing bool      // ТЯГА is quitting: the window closing is not "to the tray"
	opened  int       // how many times it was opened (a closed window that comes back stops a quit)
}

func startLinuxPage(address string) {
	freshIcon()
	if gtkStart != nil && gtkStart(address) {
		return
	}
	u, _ := url.Parse(address)
	q := u.Query()
	q.Set("os", "linux")
	if hyprSocket() != "" {
		q.Set("wm", "hypr")
	}
	u.RawQuery = q.Encode()
	if _, port, err := net.SplitHostPort(u.Host); err == nil {
		u.Host = "tyaga.localhost:" + port
	}
	win.Lock()
	win.page = u.String()
	win.height = loadSettings().Height
	win.Unlock()
	pickFolder = portalFolder
	canLogin = true
	tray := startTray()
	openWindow()
	go tellEnds()
	win.Lock()
	tab := win.tab
	win.Unlock()
	if tab && !tray {
		go quitWhenAbandoned() // a tab with no tray: as before, ТЯГА leaves when it's closed
	}
}

// openWindow opens the window, or brings it up if it's open.
func openWindow() {
	if gtkOpen != nil {
		gtkOpen()
		return
	}
	win.Lock()
	if win.cmd != nil {
		addr := win.addr
		win.Unlock()
		if addr != "" {
			hyprDo(hyprFocus(addr))
		}
		return
	}
	page, h := win.page, firstHeight(win.height)
	if page == "" { // not started yet (a second launch this early): nothing to bring up
		win.Unlock()
		return
	}
	browser := chromiumProgram()
	if browser == "" {
		win.tab = true
		win.Unlock()
		logf("No Chromium-family browser found: the page opens in a browser tab")
		openURL(pageAddress)
		return
	}
	dir := filepath.Join(dataDir, "window")
	// One left by a ТЯГА that was killed still shows a page of a server that's gone: closed.
	if pid := profileOwner(dir); pid != 0 {
		syscall.Kill(pid, syscall.SIGTERM)
		time.Sleep(500 * time.Millisecond)
	}
	trimBrowser(dir)
	_, inHypr := hyprClientsOK()
	prepareProfile(dir, inHypr)
	cmd := exec.Command(browser, append(browserArgs(dir), "--app="+page, fmt.Sprintf("--window-size=%d,%d", browserWidth, h))...)
	if err := cmd.Start(); err != nil {
		win.tab = true
		win.Unlock()
		logf("The window's browser (%s) didn't start: %v. The page opens in a browser tab", browser, err)
		openURL(pageAddress)
		return
	}
	win.cmd, win.addr, win.asked = cmd, "", false
	win.opened++
	win.Unlock()
	logf("Window: %s", filepath.Base(browser))
	if inHypr {
		go placeWindow(cmd.Process.Pid)
	}
	go func() {
		cmd.Wait()
		win.Lock()
		if win.cmd == cmd {
			win.cmd, win.addr = nil, ""
		}
		closing := win.closing
		win.Unlock()
		if !closing {
			windowClosed()
		}
	}()
}

// windowClosed: the window was closed (×, Super+W). In the tray (said once, as on Windows), or
// with no tray, ТЯГА quits once nothing is downloading, unless the window is opened again or there's
// a tray by then.
func windowClosed() {
	if trayOn.Load() {
		told := false
		changeSettings(func(s *settings) { told, s.TrayTold = s.TrayTold, true })
		if !told {
			desktopNotice(closedNotice())
		}
		return
	}
	win.Lock()
	n := win.opened
	win.Unlock()
	go func() {
		for range time.Tick(2 * time.Second) {
			win.Lock()
			again := win.opened != n
			win.Unlock()
			if again || trayOn.Load() {
				return
			}
			if !busy() && !lastWords() {
				logf("The window is closed and nothing is downloading. Bye.")
				quit()
			}
		}
	}()
}

// closeWindow closes the window's browser as ТЯГА quits.
func closeWindow() {
	win.Lock()
	win.closing = true
	cmd := win.cmd
	win.Unlock()
	if cmd != nil && cmd.Process != nil {
		cmd.Process.Signal(syscall.SIGTERM)
	}
}

// browserArgs: the browser as ТЯГА's window, with everything it keeps in dir (tyaga-data) and
// nothing it does by itself: no sync, no component downloads (DRM, speech, ad-block lists), no
// first-run pages, no keyring, and nothing asked of Google (its AI search, what the page's fields are
// for, the time). With --log-net-log=<file> it writes down every address it asks for; prepareProfile
// has the rest of what turned up there.
func browserArgs(dir string) []string {
	return []string{
		"--user-data-dir=" + dir,
		"--disk-cache-dir=" + filepath.Join(dir, "cache"),
		"--no-first-run", "--no-default-browser-check", "--disable-default-apps",
		"--disable-sync", "--disable-background-networking", "--disable-component-update",
		"--disable-features=Translate,MediaRouter,OptimizationHints,AimEnabled,AutofillServerCommunication,NetworkTimeServiceQuerying",
		"--password-store=basic",
		"--disable-extensions", // a distribution's flags file can load some (Omarchy's loads three)
		"--ozone-platform-hint=auto",
		"--class=tyaga", // X11's name for the window (Wayland's comes from the address)
	}
}

// prepareProfile sets what the window's browser can't be told on its command line, in its
// Preferences (JSON, merged into what it keeps there): no "translate this page", no password
// saving, no connections to Google's search ahead of time (network_prediction_options 2: never), no
// spelling dictionaries from Google (the page's fields don't check spelling). On Hyprland no title bar of its own (the desktop frames the window; Chromium's own
// title bar only adds a second one). No size of its own: Chromium opens an app window at its last
// size, not at --window-size, and after a window KWin had maximised that was the screen's whole
// height, which KWin maximised again (the height is ТЯГА's: firstHeight).
func prepareProfile(dir string, noTitleBar bool) {
	p := filepath.Join(dir, "Default", "Preferences")
	prefs := map[string]any{}
	if b, err := os.ReadFile(p); err == nil {
		json.Unmarshal(b, &prefs)
	}
	sub := func(m map[string]any, key string) map[string]any {
		if v, ok := m[key].(map[string]any); ok {
			return v
		}
		v := map[string]any{}
		m[key] = v
		return v
	}
	sub(prefs, "translate")["enabled"] = false
	delete(sub(prefs, "browser"), "app_window_placement")
	prefs["credentials_enable_service"] = false
	sub(prefs, "net")["network_prediction_options"] = 2
	sub(prefs, "spellcheck")["dictionaries"], sub(prefs, "spellcheck")["dictionary"] = []string{}, "" // (without the second, an old setting, it takes the system's language)
	if noTitleBar {
		sub(prefs, "browser")["custom_chrome_frame"] = false
	} else {
		delete(sub(prefs, "browser"), "custom_chrome_frame")
	}
	b, err := json.Marshal(prefs)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(p), 0o700)
	os.WriteFile(p, b, 0o600)
}

// trimBrowser deletes what the window's browser only keeps to be faster next time (as
// trimWebview does on Windows). Call it while no browser has the profile.
func trimBrowser(dir string) {
	for _, d := range []string{"cache", "GrShaderCache", "ShaderCache", "GraphiteDawnCache", "component_crx_cache",
		"WidevineCdm", "Crashpad", "BrowserMetrics", "Default/Code Cache", "Default/GPUCache", "Default/DawnGraphiteCache", "Default/DawnWebGPUCache"} {
		os.RemoveAll(filepath.Join(dir, d))
	}
}

// profileOwner is the browser running with this profile, 0 if none. Chromium's SingletonLock
// names it ("host-pid"); a browser started on a profile that's in use only hands its window to
// that one and exits.
func profileOwner(dir string) int {
	l, err := os.Readlink(filepath.Join(dir, "SingletonLock"))
	if err != nil {
		return 0
	}
	i := strings.LastIndex(l, "-")
	if i < 0 {
		return 0
	}
	pid, err := strconv.Atoi(l[i+1:])
	if err != nil || pid <= 1 {
		return 0
	}
	if b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid)); !bytes.Contains(b, []byte("--user-data-dir="+dir)) {
		return 0 // gone, or the number is another program's now
	}
	return pid
}

// ---------------------------------------------------------------------------
//  Which browser
// ---------------------------------------------------------------------------

// browsers: the desktop file the desktop names as the default browser, its program, and how
// yt-dlp names it (for the sign-in, login.go). Chromium-family ones can be ТЯГА's window.
var browsers = []struct{ desktop, program, ytdlp string }{
	{"chromium", "chromium", "chromium"},
	{"chromium-browser", "chromium-browser", "chromium"},
	{"google-chrome", "google-chrome-stable", "chrome"},
	{"google-chrome", "google-chrome", "chrome"},
	{"brave-browser", "brave", "brave"},
	{"brave-browser", "brave-browser", "brave"},
	{"com.brave.browser", "brave", "brave"},
	{"microsoft-edge", "microsoft-edge-stable", "edge"},
	{"microsoft-edge", "microsoft-edge", "edge"},
	{"vivaldi-stable", "vivaldi-stable", "vivaldi"},
	{"vivaldi", "vivaldi", "vivaldi"},
	{"opera", "opera", "opera"},
	{"firefox", "", "firefox"},
	{"org.mozilla.firefox", "", "firefox"},
}

// defaultDesktop is the desktop file of the default browser ("chromium" for chromium.desktop),
// "" if the desktop doesn't say.
func defaultDesktop() string {
	out, err := exec.Command("xdg-settings", "get", "default-web-browser").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.TrimSpace(string(out)), ".desktop")
}

// defaultBrowser is the browser that opens links, as yt-dlp names it ("" = unknown).
func defaultBrowser() string {
	d := defaultDesktop()
	for _, b := range browsers {
		if b.desktop == d {
			return b.ytdlp
		}
	}
	return ""
}

// chromiumProgram is the browser for ТЯГА's window: the default one if it's Chromium-family,
// else the first Chromium-family one installed. "" if there's none.
func chromiumProgram() string {
	d := defaultDesktop()
	for _, own := range []bool{true, false} {
		for _, b := range browsers {
			if b.program == "" || own && b.desktop != d {
				continue
			}
			if p, err := exec.LookPath(b.program); err == nil {
				return p
			}
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
//  Hyprland
// ---------------------------------------------------------------------------

// hyprSocket is Hyprland's control socket, "" when the desktop isn't Hyprland.
func hyprSocket() string {
	sig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if sig == "" {
		return ""
	}
	for _, d := range []string{filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "hypr"), "/tmp/hypr"} {
		p := filepath.Join(d, sig, ".socket.sock")
		if st, err := os.Stat(p); err == nil && st.Mode()&os.ModeSocket != 0 {
			return p
		}
	}
	return ""
}

// hypr sends Hyprland one request ("dispatch …", "j/clients") and returns its answer.
func hypr(req string) (string, error) {
	sock := hyprSocket()
	if sock == "" {
		return "", errors.New("not Hyprland")
	}
	c, err := net.DialTimeout("unix", sock, time.Second)
	if err != nil {
		return "", err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(c, req); err != nil {
		return "", err
	}
	b, err := io.ReadAll(bufio.NewReader(c))
	return string(b), err
}

// A dispatch in both of Hyprland's languages. Up to 0.54 the socket took hyprlang
// ("dispatch setfloating address:0x…"); since 0.55 the config can be Lua, and from 0.57 it is
// only Lua: "dispatch X" runs hl.dispatch(X), and the old form is an error.
type hyprAct struct{ old, lua string }

func luaWindow(addr string) string { return `window="address:` + addr + `"` }

func hyprFloat(addr string) hyprAct {
	return hyprAct{"dispatch setfloating address:" + addr, `dispatch hl.dsp.window.float({action="enable",` + luaWindow(addr) + `})`}
}

func hyprResize(addr string, w, h int) hyprAct {
	return hyprAct{fmt.Sprintf("dispatch resizewindowpixel exact %d %d,address:%s", w, h, addr),
		fmt.Sprintf(`dispatch hl.dsp.window.resize({x=%d,y=%d,%s})`, w, h, luaWindow(addr))}
}

func hyprMove(addr string, x, y int) hyprAct {
	return hyprAct{fmt.Sprintf("dispatch movewindowpixel exact %d %d,address:%s", x, y, addr),
		fmt.Sprintf(`dispatch hl.dsp.window.move({x=%d,y=%d,%s})`, x, y, luaWindow(addr))}
}

// hyprPin flips the pin (send it only when the window's pin isn't what's wanted: the old
// dispatcher can only toggle).
func hyprPin(addr string, on bool) hyprAct {
	action := map[bool]string{true: "enable", false: "disable"}[on]
	return hyprAct{"dispatch pin address:" + addr, `dispatch hl.dsp.window.pin({action="` + action + `",` + luaWindow(addr) + `})`}
}

func hyprClose(addr string) hyprAct {
	return hyprAct{"dispatch closewindow address:" + addr, `dispatch hl.dsp.window.close({` + luaWindow(addr) + `})`}
}

func hyprFocus(addr string) hyprAct {
	return hyprAct{"dispatch focuswindow address:" + addr, `dispatch hl.dsp.focus({` + luaWindow(addr) + `})`}
}

// hyprLua: Hyprland's config is Lua, so dispatches are Lua too. Asked once per Hyprland: "eval"
// answers "ok" only with a Lua config (a hyprlang one says so; before 0.55 there's no eval).
func hyprLua() bool {
	sock := hyprSocket()
	if v, ok := hyprLuaSeen.Load(sock); ok {
		return v.(bool)
	}
	out, err := hypr("eval return true")
	if err != nil {
		return false
	}
	lua := strings.TrimSpace(out) == "ok"
	hyprLuaSeen.Store(sock, lua)
	return lua
}

var hyprLuaSeen sync.Map // Hyprland's socket → whether it speaks Lua

// hyprDo runs dispatches in one go, in the language this Hyprland speaks. Every one answers
// "ok"; anything else is logged, and the result is false.
func hyprDo(acts ...hyprAct) bool {
	if len(acts) == 0 {
		return true
	}
	cmds := make([]string, len(acts))
	for i, a := range acts {
		cmds[i] = a.old
		if hyprLua() {
			cmds[i] = a.lua
		}
	}
	out, err := hypr("[[BATCH]]" + strings.Join(cmds, ";"))
	if err != nil || strings.Trim(strings.ReplaceAll(out, "ok", ""), " \n") != "" {
		logf("Hyprland: %q → %q %v", cmds, out, err)
		return false
	}
	return true
}

type hyprClient struct {
	Address  string   `json:"address"`
	Mapped   bool     `json:"mapped"`
	At       [2]int   `json:"at"`
	Size     [2]int   `json:"size"`
	Floating bool     `json:"floating"`
	Pinned   bool     `json:"pinned"`
	Monitor  int      `json:"monitor"`
	Pid      int      `json:"pid"`
	Class    string   `json:"class"`
	First    string   `json:"initialClass"`
	Tags     []string `json:"tags"`
}

type hyprMonitor struct {
	ID        int     `json:"id"`
	X         int     `json:"x"`
	Y         int     `json:"y"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	Scale     float64 `json:"scale"`
	Transform int     `json:"transform"`
	Reserved  [4]int  `json:"reserved"` // left, top, right, bottom: bars (waybar)
}

func hyprClientsOK() ([]hyprClient, bool) {
	out, err := hypr("j/clients")
	if err != nil {
		return nil, false
	}
	var cs []hyprClient
	return cs, json.Unmarshal([]byte(out), &cs) == nil
}

// area is the part of a monitor windows can use, in Hyprland's layout pixels.
func (m hyprMonitor) area() (x, y, w, h int) {
	s := m.Scale
	if s <= 0 {
		s = 1
	}
	w, h = int(float64(m.Width)/s), int(float64(m.Height)/s)
	if m.Transform%2 == 1 {
		w, h = h, w
	}
	r := m.Reserved
	return m.X + r[0], m.Y + r[1], w - r[0] - r[2], h - r[1] - r[3]
}

func hyprMonitorOf(id int) (hyprMonitor, bool) {
	out, err := hypr("j/monitors")
	if err != nil {
		return hyprMonitor{}, false
	}
	var ms []hyprMonitor
	if json.Unmarshal([]byte(out), &ms) != nil {
		return hyprMonitor{}, false
	}
	for _, m := range ms {
		if m.ID == id {
			return m, true
		}
	}
	return hyprMonitor{}, false
}

// hyprClientOf is the window of a process, if Hyprland has one.
func hyprClientOf(pid int) (hyprClient, bool) {
	cs, _ := hyprClientsOK()
	for _, c := range cs {
		if c.Pid == pid && c.Mapped {
			return c, true
		}
	}
	return hyprClient{}, false
}

// myWindow is the window, as Hyprland has it now.
func myWindow() (hyprClient, bool) {
	win.Lock()
	addr := win.addr
	win.Unlock()
	cs, _ := hyprClientsOK()
	for _, c := range cs {
		if addr != "" && c.Address == addr {
			return c, true
		}
	}
	return hyprClient{}, false
}

// findWindow waits for the window the browser (pid) opens. Found by the process, not by its
// name: browsers name their app windows each their own way.
func findWindow(pid int) (hyprClient, bool) {
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if c, ok := hyprClientOf(pid); ok {
			return c, true
		}
	}
	logf("Hyprland: the window didn't show up")
	return hyprClient{}, false
}

// floatCentred floats the window, w×h (as much of h as the screen has), centred on its screen.
// It returns the height, and whether Hyprland did it all.
func floatCentred(c hyprClient, w, h int, pin bool) (int, bool) {
	m, _ := hyprMonitorOf(c.Monitor)
	ax, ay, aw, ah := m.area()
	if ah > 0 {
		h = min(h, ah-16)
	}
	acts := []hyprAct{}
	if !c.Floating {
		acts = append(acts, hyprFloat(c.Address))
	}
	acts = append(acts, hyprResize(c.Address, w, h))
	if aw > 0 {
		acts = append(acts, hyprMove(c.Address, ax+(aw-w)/2, ay+(ah-h)/2))
	}
	if pin != c.Pinned {
		acts = append(acts, hyprPin(c.Address, pin))
	}
	return h, hyprDo(acts...)
}

// placeWindow floats ТЯГА's window at the page's width and height, centred.
//
// It floats once the page has said how tall it is (as on Windows, where the window shows only
// then; 3 s at most), so it's centred at its real height, with its final name. Then it's watched
// for a moment: a desktop's rule can put it back in the tiles (Omarchy tiles Chromium's windows,
// and a browser's app window can be named like the browser for its first moment); it's floated
// again, and the log says what the window was.
func placeWindow(pid int) {
	c, ok := findWindow(pid)
	if !ok {
		return
	}
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		win.Lock()
		asked := win.asked
		win.Unlock()
		if asked {
			break
		}
	}
	if now, ok := hyprClientOf(pid); ok {
		c = now
	}
	float := func(c hyprClient) bool {
		win.Lock()
		win.addr = c.Address
		h, pin := win.height, win.pinned
		win.Unlock()
		if h < 120 || h > winHeight+200 {
			h = winHeight
		}
		h, ok := floatCentred(c, windowWidth, h, pin)
		if ok {
			logf("Window: floating on Hyprland, %d×%d (%s)", windowWidth, h, c.Class)
		} else {
			logf("Window: Hyprland didn't float it (%s)", c.Class)
		}
		return ok
	}
	if !float(c) {
		return
	}
	again := 0
	for end := time.Now().Add(hyprWatch); time.Now().Before(end) && again < 3; time.Sleep(hyprWatch / 15) {
		now, ok := hyprClientOf(pid)
		if !ok || now.Address != c.Address {
			return
		}
		if !now.Floating {
			again++
			logf("Window: put back in the tiles (class %s, first %s, tags %v): floating it again", now.Class, now.First, now.Tags)
			float(now)
		}
	}
}

// hyprWatch is how long the window is watched after it floats (shorter in the tests).
var hyprWatch = 3 * time.Second

// windowControl is what the page's own window buttons ask (Hyprland; elsewhere the desktop's
// title bar has them, and the page sizes its window itself: askHeight in ui/page.js).
func windowControl(action string, n int) {
	if gtkControl != nil && gtkControl(action, n) {
		return
	}
	switch action {
	case "height":
		win.Lock()
		changed, placed := n != win.height, win.addr != ""
		win.height, win.asked = n, true
		win.Unlock()
		if changed {
			changeSettings(func(s *settings) { s.Height = n })
		}
		if placed { // before that, placeWindow floats it at this height
			fitWindow(n)
		}
	case "close":
		if c, ok := myWindow(); ok {
			hyprDo(hyprClose(c.Address))
		}
	case "top": // the pin: on every workspace (a floating window is over the others already)
		win.Lock()
		win.pinned = n == 1
		win.Unlock()
		if c, ok := myWindow(); ok && c.Pinned != (n == 1) {
			hyprDo(hyprPin(c.Address, n == 1))
		}
	}
}

// fitWindow makes the window n tall (at most what the screen has), keeping its top edge unless
// the bottom would go under the screen's edge: then it moves up just enough.
func fitWindow(n int) {
	c, ok := myWindow()
	if !ok || !c.Floating {
		return
	}
	want := max(120, min(n, winHeight+200)) // the page's at most 800, and a bar the browser shows over it (askHeight in ui/page.js)
	m, ok := hyprMonitorOf(c.Monitor)
	_, ay, _, ah := m.area()
	if ok && ah > 0 {
		want = min(want, ah-16)
	}
	if want == c.Size[1] {
		return
	}
	acts := []hyprAct{hyprResize(c.Address, windowWidth, want)}
	if bottom := ay + ah - 8; ok && ah > 0 && c.At[1]+want > bottom {
		acts = append(acts, hyprMove(c.Address, c.At[0], max(ay+8, bottom-want)))
	}
	hyprDo(acts...)
}

// ---------------------------------------------------------------------------
//  The sign-in window (login.go)
// ---------------------------------------------------------------------------

// canLogin: signing in from ТЯГА, once its window is up (startLinuxPage); not on the test stand.
var canLogin = false

// loginDir is the sign-in window's browser profile, next to the main window's.
func loginDir() string { return filepath.Join(dataDir, "login") }

// hasLoginWindow: ТЯГА's sign-in window is a window of a Chromium-family browser. With none of them
// here Sign in did nothing at all.
func hasLoginWindow() bool { return chromiumProgram() != "" }

// runLogin is ТЯГА started with -login: Google's sign-in page in an app window of the browser,
// with its own profile and cookies kept with Chromium's basic password (so yt-dlp can read them
// without the keyring: loginCookies). It closes by itself once YouTube opens with an account
// (watched through the browser's DevTools pipe, which nothing else can reach), or when you
// close it.
func runLogin() {
	browser := chromiumProgram() // (hasLoginWindow)
	if browser == "" {
		logf("Sign-in window: no Chromium-family browser")
		return
	}
	dir := loginDir()
	if pid := profileOwner(dir); pid != 0 { // open already (Sign in clicked again): bring it up
		if c, ok := hyprClientOf(pid); ok {
			hyprDo(hyprFocus(c.Address))
		}
		return
	}
	trimBrowser(dir)
	in, toBrowser, err := os.Pipe() // ТЯГА writes, the browser reads (its fd 3)
	if err != nil {
		return
	}
	fromBrowser, out, err := os.Pipe() // the browser writes (its fd 4), ТЯГА reads
	if err != nil {
		return
	}
	args := append(browserArgs(dir), "--remote-debugging-pipe", "--app="+signInURL, "--window-size=520,760")
	cmd := exec.Command(browser, args...)
	cmd.Env = userEnviron()
	cmd.ExtraFiles = []*os.File{in, out}
	if err := cmd.Start(); err != nil {
		logf("Sign-in window: %v", err)
		return
	}
	in.Close()
	out.Close()
	go watchSignIn(toBrowser, fromBrowser)
	if hyprSocket() != "" { // over ТЯГА's window, as on Windows, not a tile
		go func() {
			if c, ok := findWindow(cmd.Process.Pid); ok {
				floatCentred(c, 520, 760, false)
			}
		}()
	}
	cmd.Wait()
}

// watchSignIn follows the pages the sign-in window opens and closes the browser once one is
// YouTube: Google's sign-in goes on to YouTube (the continue address) only when you're in.
func watchSignIn(w io.Writer, r io.Reader) {
	send := func(id int, method string, params any) {
		b, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
		w.Write(append(b, 0))
	}
	send(1, "Target.setDiscoverTargets", map[string]bool{"discover": true})
	rd := bufio.NewReader(r)
	for {
		msg, err := rd.ReadBytes(0)
		if err != nil {
			return
		}
		var m struct {
			Method string `json:"method"`
			Params struct {
				TargetInfo struct {
					Type string `json:"type"`
					URL  string `json:"url"`
				} `json:"targetInfo"`
			} `json:"params"`
		}
		if json.Unmarshal(bytes.TrimSuffix(msg, []byte{0}), &m) != nil {
			continue
		}
		t := m.Params.TargetInfo
		if (m.Method == "Target.targetInfoChanged" || m.Method == "Target.targetCreated") && t.Type == "page" && isYouTube(t.URL) {
			time.Sleep(time.Second) // the sign-in's cookies are written as the page loads
			send(2, "Browser.close", map[string]any{})
			return
		}
	}
}

func isYouTube(link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Scheme == "https" && (u.Host == "youtube.com" || strings.HasSuffix(u.Host, ".youtube.com"))
}

// loginCookies is where yt-dlp reads the sign-in window's cookies: its profile, decrypted with
// Chromium's basic password (--password-store=basic), not the keyring.
func loginCookies() string { return "chromium+basictext:" + loginProfile() }

// loginProfile is the sign-in window's profile (a folder), there once the window has loaded anything.
func loginProfile() string { return filepath.Join(loginDir(), "Default") }

// ---------------------------------------------------------------------------
//  A launcher for the desktop's app menu (tyaga -desktop)
// ---------------------------------------------------------------------------

func launcherIcon() string { return filepath.Join(appDir, "tyaga.png") }

// freshIcon brings the launcher's icon up to date where there is one: an update replaces only the
// program, and the launcher and the notifications kept the old picture.
func freshIcon() {
	icon := icoPNG(winres.Icon, 256)
	for _, p := range []string{launcherIcon(), filepath.Join(dataDir, "icon.png")} { // (the second: from older versions)
		if old, err := os.ReadFile(p); err == nil && !bytes.Equal(old, icon) {
			if err := os.WriteFile(p, icon, 0o644); err != nil {
				logf("The launcher's icon: %v", err)
			}
		}
	}
}

// desktopEntry is a .desktop file for this copy of ТЯГА: the program where it is, its icon
// (written next to it), and the window's name, so the desktop knows the window is this app's.
// The icon isn't in .tyaga-data: KDE's KRunner shows no icon from a hidden folder. The one older
// versions wrote there goes.
func desktopEntry() string {
	exe, err := os.Executable()
	if err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
	}
	icon := launcherIcon()
	if os.WriteFile(icon, icoPNG(winres.Icon, 256), 0o644) == nil {
		os.Remove(filepath.Join(dataDir, "icon.png"))
	}
	// Exec's rules: inside double quotes \, ", ` and $ get a backslash, % is doubled; then the
	// file's own string rules double every backslash.
	quote := func(p string) string {
		p = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%").Replace(p)
		return `"` + strings.ReplaceAll(p, `\`, `\\`) + `"`
	}
	class := "chrome-tyaga.localhost__-Default" // the browser's window: its name for this address
	if gtkClass != nil && gtkClass() != "" {
		class = gtkClass()
	}
	return "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=ТЯГА\n" +
		"Comment=Download video and music from YouTube\n" +
		"Comment[ru]=Скачать видео и музыку с YouTube\n" +
		"Exec=" + quote(exe) + "\n" +
		"Icon=" + icon + "\n" +
		"Terminal=false\n" +
		"Categories=AudioVideo;\n" +
		"StartupWMClass=" + class + "\n"
}
