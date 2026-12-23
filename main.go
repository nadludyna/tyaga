// ТЯГА (TYAGA) downloads video and audio from YouTube with yt-dlp.
//
// How it works: one page (ui/) and a small API behind it. The page sends links,
// the program runs yt-dlp for them, two at a time, and reads its output, and the page asks
// for progress every 0.7 s.
// On Windows the page lives in ТЯГА's own window with a tray icon (window_windows.go),
// served straight to the window with no network port. On Linux the program starts a tiny web
// server on this computer and the page opens as an app window of a Chromium-family browser,
// with a tray icon too (window_linux.go). With -no-browser (the test stand, stand/) it's just
// the server; otherwise without a window it opens in a browser tab and quits by itself once
// the page is closed and the downloads are finished (see app.go).
//
// Only this computer can reach the server, and only the page that knows the token.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The page, in ui/: its markup, look and script are three files to read and change apart
// (index.html, page.css, page.js), and one document when served: inlinePage puts the style
// and the script back inside it once, at start, so the window loads one page with nothing
// to wait for, as when it was one file.
//
//go:embed ui/index.html ui/page.css ui/page.js
var pageFiles embed.FS
var page = inlinePage(pageFiles)

// The tray icon's menu on Windows, a little page of its own (window_windows.go).
//
//go:embed ui/menu.html
var menuPage []byte

// The page's font, Onest (SIL Open Font License, ui/fonts/OFL.txt): inside the program, so
// the window looks the same on every computer and needs no internet.
//
//go:embed ui/fonts/*.woff2
var fontFiles embed.FS

// inlinePage: ui/index.html with ui/page.css and ui/page.js put in place of the tags that
// load them. A tag missing or there twice is a mistake in the page: ТЯГА doesn't start
// (TestPage says which).
func inlinePage(files embed.FS) []byte {
	read := func(name string) string {
		b, err := files.ReadFile("ui/" + name)
		if err != nil {
			panic(err)
		}
		return string(b)
	}
	html := read("index.html")
	for _, in := range []struct{ tag, open, file, close string }{
		{`<link rel="stylesheet" href="page.css">`, "<style>\n", "page.css", "</style>"},
		{`<script src="page.js"></script>`, "<script>\n", "page.js", "</script>"},
	} {
		if strings.Count(html, in.tag) != 1 {
			panic("ui/index.html must load " + in.file + " exactly once: " + in.tag)
		}
		html = strings.Replace(html, in.tag, in.open+read(in.file)+in.close, 1)
	}
	return []byte(html)
}

// windowHidden: ТЯГА's window is in the tray or minimised (Windows). The page asks with every
// round and stops its animations meanwhile; when it comes back the page hears it at once
// (visibilitychange, focus: wake in ui/page.js) and asks again.
var windowHidden = func() bool { return false }

// closesToTray: with its window closed ТЯГА stays in the tray. Without one (a desktop with no tray,
// the test stand) it quits once everything is downloaded. The hint on the page's × says which.
var closesToTray = func() bool { return false }

// trayAction is what the tray menu's buttons do. Without ТЯГА's window (the test stand) only
// what isn't about the window (trayCommon), so the menu's page can be tried in a browser.
var trayAction = func(what string) any { r, _ := trayCommon(what); return r }

// pickFolder asks where downloads should go, with Windows' own folder dialog. Only ТЯГА's
// window has one (window_windows.go); "" = nothing picked.
var pickFolder func() string

// version is set when a release is built (see .github/workflows/release.yml).
var version = "dev"

// named is ТЯГА with its version, as the tray, its tooltip and -version show it: the way to
// tell which copy is running after an update. The window has it after its name.
func named() string { return "ТЯГА " + version }

var (
	appDir      string // folder the program lives in
	dataDir     string // everything ТЯГА keeps (data.go)
	binDir      string // yt-dlp, ffmpeg and Deno get downloaded here
	cacheDir    string // the caches of yt-dlp and Deno (toolEnv, --cache-dir): in tyaga-data, not the profile
	cookiesFile string // youtube-cookies.txt: from the sign-in window, or put next to the program by hand
	outDir      string // the downloads folder picked (or -out); see dirFor
	outPicked   bool   // a folder was picked (or -out given): else Windows' Music and Videos
	lastAudio   = true // what was downloaded last (the tray's "open the folder")
	lastLang    = "en" // the language the Audio and Video folders are named in (typeDir)
)

func main() {
	consoleUTF8()
	home, _ := os.UserHomeDir()
	// The downloads folder when one is picked or given (sorted into Видео and Аудио inside it, see
	// typeDir). Not picked: Windows' own Music and Videos (dirFor). Until build 28 the default
	// was Downloads\YouTube, until build 45 Downloads\ТЯГА.
	out := flag.String("out", filepath.Join(home, "Downloads", "ТЯГА"), "folder for downloads")
	noBrowser := flag.Bool("no-browser", false, "no window and no browser: just the server, its address is in the log")
	loginWin := flag.Bool("login", false, "only the window for signing in to YouTube (the page opens it)")
	desktop := flag.Bool("desktop", false, "Linux: print a launcher (.desktop file) for this copy of ТЯГА, to save where the desktop looks for them")
	showVersion := flag.Bool("version", false, "print the version and quit")
	after := 0 // the first one counts: the releases until 2026-12 leave the one from the update before behind their own
	flag.Func("after", "wait for the process with this `number` to quit first (ТЯГА restarting itself for an update)", func(pid string) (err error) {
		if after == 0 {
			after, err = strconv.Atoi(pid)
		}
		return err
	})
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: tyaga [flags] [links]\nThe links become cards in the window. The flags:")
		flag.PrintDefaults()
	}
	parseFlags(flag.CommandLine, os.Args[1:])
	if *showVersion {
		fmt.Println(named())
		return
	}

	appDir = programDir()
	dataDir = makeDataDir()
	binDir = filepath.Join(dataDir, "bin")
	cacheDir = filepath.Join(dataDir, "cache")
	cookiesFile = filepath.Join(dataDir, "youtube-cookies.txt")
	if byHand := filepath.Join(appDir, "youtube-cookies.txt"); fileExists(byHand) {
		cookiesFile = byHand
	}
	outDir = *out
	// A folder picked on the page (settings.json) counts, unless -out was given (the stand).
	outGiven := false
	flag.Visit(func(f *flag.Flag) { outGiven = outGiven || f.Name == "out" })
	s := loadSettings()
	if !outGiven && s.Out != "" && filepath.IsAbs(s.Out) {
		outDir, outPicked = s.Out, true
	}
	if outGiven {
		os.MkdirAll(outDir, 0o755) // (makeDir takes a picked one to be there)
		outPicked = true
	}
	useLang(s.Lang)

	// A launcher for the desktop's app menu: printed, not installed (ТЯГА writes only to its own
	// folder; README has the command that saves it).
	if *desktop {
		fmt.Print(desktopEntry())
		return
	}

	// The sign-in window (login.go): started by ТЯГА itself, closes when you close it.
	if *loginWin {
		runLogin()
		return
	}

	// A new version downloaded last time (update.go) goes in place now and starts instead.
	if after != 0 {
		waitGone(after)
	}
	setSelfExe()
	if applyUpdate() && startAgain(false) == nil {
		return
	}
	go keepUpdated()

	// Windows: ТЯГА's own window. It returns when ТЯГА quits.
	if !*noBrowser && runWindow(randomToken()) {
		return
	}

	// Launched again while already running: just bring up the page of the running one. One that has only
	// just been launched too, or is quitting, is given time to have its page or to be gone.
	for from := time.Now(); ; time.Sleep(50 * time.Millisecond) {
		if alreadyRunning() {
			return
		}
		if !folderTaken() || time.Since(from) > 5*time.Second {
			break
		}
	}
	giveOwnLinks()
	openLog()

	// Local server: 127.0.0.1 only.
	ln, err := listenLocal()
	if err != nil {
		failToOpen(err)
	}
	localToken := randomToken()
	address := fmt.Sprintf("http://%s/?t=%s", ln.Addr(), localToken)
	pageAddress = address

	os.WriteFile(instanceFile(), []byte(address), 0o600)

	logf("ТЯГА %s is running. Files go to %s", version, filesGoTo())
	// The token stays out of the log, which other people on the computer may read: only with
	// -no-browser (the stand), where the address in the log is how the page is found.
	if *noBrowser {
		logf("The page: %s", address)
	} else {
		logf("The page: http://%s/", ln.Addr())
	}

	loadQueue()
	go keepQueue()
	go setupTools()
	go func() { fail(http.Serve(ln, handler(localToken)).Error()) }()
	if !*noBrowser {
		startPage(address) // with -no-browser nobody promised to keep a page open
	}
	select {} // (Linux, ТЯГА's own window: startPage runs it here, on the main thread, as GTK needs)
}

// pageAddress is the running server's page, with its token.
var pageAddress string

// startPage shows the page and keeps ТЯГА running while it's needed. Without a window of its
// own: a browser tab, and ТЯГА quits once it's closed and nothing is downloading. Linux:
// window_linux.go.
var startPage = func(address string) {
	logf("To quit: just close the page.")
	openURL(address)
	go quitWhenAbandoned()
}

// showPage brings the page up again (a second launch, see alreadyRunning).
var showPage = func() { openURL(pageAddress) }

// listenLocal opens the server's port on 127.0.0.1: the same port every time for the same
// folder (one of ten picked from folderID), so the page's address stays the same and so does
// what it remembers (theme, language, switches: the browser keeps them per address). If all
// ten are taken, any free one.
func listenLocal() (net.Listener, error) {
	base := 20000 + int(binary.BigEndian.Uint16(sum16(folderID())))%40000
	for i := range 10 {
		if ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", base+i)); err == nil {
			return ln, nil
		}
	}
	return net.Listen("tcp", "127.0.0.1:0")
}

func sum16(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:2]
}

// programDir is the folder with the exe. Under "go run" the exe sits in a temp folder,
// so the current folder is used instead.
func programDir() string {
	exe, err := os.Executable()
	if err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
		dir := filepath.Dir(exe)
		if !strings.Contains(dir, "go-build") {
			return dir
		}
	}
	dir, _ := os.Getwd()
	return dir
}

// fail shows the error (a message box on Windows, where there's no console) and exits.
func fail(msg string) {
	logf("%s", msg)
	if dataDir != "" { // (not made yet: a folder ТЯГА can't write to)
		os.Remove(instanceFile())
	}
	showError(msg)
	os.Exit(1)
}

// failToOpen: ТЯГА can't show its window. The error itself comes last, for whoever is asked to help.
func failToOpen(err error) {
	fail(trayText("ТЯГА couldn't open its window. Restart the computer and try again.") + "\n\n" + err.Error())
}

func randomToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ---------------------------------------------------------------------------
//  Server
// ---------------------------------------------------------------------------

// handler serves the page and its API.
func handler(token string) http.Handler {
	writeJSON := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	// opened answers for what was to be opened in another program.
	opened := func(w http.ResponseWriter, ok bool) {
		if !ok {
			writeJSON(w, map[string]any{"ok": false, "error": "Couldn't open it."})
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The page itself is served to anyone: there is nothing secret in it, the token comes in the URL.
		if r.URL.Path == "/" || r.URL.Path == "/menu" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			if r.URL.Path == "/menu" {
				w.Write(menuPage)
			} else {
				pageAway.Store(false)
				w.Write(page)
			}
			return
		}

		if strings.HasPrefix(r.URL.Path, "/fonts/") { // nothing secret either
			b, err := fontFiles.ReadFile("ui" + r.URL.Path) // /fonts/x.woff2: ui/fonts/x.woff2
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "font/woff2")
			w.Header().Set("Cache-Control", "max-age=31536000")
			w.Write(b)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") { // favicon and such don't count as break-in attempts
			http.NotFound(w, r)
			return
		}

		// Everything else only for the page that knows the token. Normal requests send it in a
		// header (another website can't do that); sendBeacon can't, so /api/bye has it in the URL.
		got := r.Header.Get("X-Token")
		if r.URL.Path == "/api/bye" || r.URL.Path == "/api/cover" { // sendBeacon and <img> can't send headers
			got = r.URL.Query().Get("t")
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		if r.Method == http.MethodGet {
			switch r.URL.Path {
			case "/api/state":
				pageSeen()
				setup, problem, ready := tools.state()
				hidden := windowHidden() // before mu: it asks the window's thread
				mu.Lock()
				defer mu.Unlock()
				music, videos := "", "" // the names of the standard ones; a picked folder isn't asked about: it may be on a drive that doesn't answer
				if !outPicked {
					music, videos = folderName(dirFor(true, lastLang)), folderName(dirFor(false, lastLang))
				}
				writeJSON(w, map[string]any{
					"version": version, "update": updateReady(), "ready": ready, "setup": setup, "problem": problem,
					"out": outDir, "outName": folderName(outDir), "picked": outPicked, "canPick": pickFolder != nil,
					"musicName": music, "videoName": videos,
					"jobs": jobs, "login": loginState(), "hidden": hidden, "given": givenLinks(), "tray": closesToTray(),
				})
			case "/api/cover":
				id, _ := strconv.Atoi(r.URL.Query().Get("id"))
				pic := jobCover(id)
				if pic == nil {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", http.DetectContentType(pic))
				w.Header().Set("Cache-Control", "max-age=86400") // the page adds ?v= when it changes
				w.Write(pic)
			default:
				http.NotFound(w, r)
			}
			return
		}

		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Text string
			Options
			ID     int
			N      int    // file number within a download
			Artist string // the pencil: the author typed in (the title is Text)
		}
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body)

		switch r.URL.Path {
		case "/api/add":
			links := strings.Fields(body.Text)
			if len(links) == 0 {
				writeJSON(w, map[string]string{"error": "Add at least one link."})
				return
			}
			for i, l := range links {
				if !isWebLink(l) {
					writeJSON(w, map[string]string{"error": "This doesn't look like a link: " + l})
					return
				}
				read := readLink(l)
				if read.stop != "" { // YouTube's home page, a search (links.go)
					writeJSON(w, map[string]string{"error": read.stop})
					return
				}
				links[i] = read.url
			}
			// As they came: cleanOptions makes a download of the whole video of times that make no sense.
			if _, _, ok := cutRange(body.From, body.To); !ok {
				writeJSON(w, map[string]string{"error": "The fragment times look wrong. Examples: 1:20, 0:45, 1:02:03; \"to\" after \"from\"."})
				return
			}
			o := cleanOptions(body.Options) // only known values get through
			left, there, status := notYet(links, o)
			if len(left) == 0 {
				writeJSON(w, map[string]any{"there": there, "status": status})
				return
			}
			addJobs(left, o)
		case "/api/inspect": // what a link is, before it's downloaded (inspect.go)
			link := strings.TrimSpace(body.Text)
			if !isWebLink(link) {
				writeJSON(w, Facts{Error: "not a link"})
				return
			}
			writeJSON(w, inspect(link))
			return
		case "/api/peek": // a link's title and channel in a moment, before the full look (inspect.go)
			writeJSON(w, peek(strings.TrimSpace(body.Text)))
			return
		case "/api/search": // videos by words (search.go)
			hits, problem := search(body.Text)
			writeJSON(w, map[string]any{"hits": hits, "error": problem})
			return
		case "/api/clip": // the Paste button: the text on the clipboard, read only on that click
			text, ok := clipText()
			writeJSON(w, map[string]any{"text": text, "ok": ok})
			return
		case "/api/setup": // Retry after the tools couldn't be downloaded (tools.go)
			retrySetup()
		case "/api/cancel":
			cancelJob(body.ID)
		case "/api/retry":
			retryJob(body.ID)
		case "/api/stopall": // everything that's downloading or waiting
			writeJSON(w, map[string]int{"n": stopQueue()})
			return
		case "/api/retryall": // everything that was stopped or failed
			writeJSON(w, map[string]int{"n": resumeQueue(true)})
			return
		case "/api/login":
			startLogin()
		case "/api/logout":
			logout()
		case "/api/clear": // one row (its id), the finished ones ("done"), or everything that's over
			n := 0
			switch {
			case body.ID != 0:
				n = clearOne(body.ID)
			case body.Text == "done":
				n = clearDone()
			default:
				n = clearFinished()
			}
			writeJSON(w, map[string]int{"n": n})
			return
		case "/api/unclear": // Undo after either
			unclear()
		case "/api/std": // back to Windows' own Music and Videos
			mu.Lock()
			outPicked = false
			mu.Unlock()
			changeSettings(func(s *settings) { s.Out = "" })
			logf("Downloads go to Music and Videos again")
		case "/api/folder": // pick another downloads folder
			writeJSON(w, map[string]string{"out": chooseFolder()})
			return
		case "/api/bye":
			pageClosed()
		case "/api/seen": // the page is on the screen now (1), or isn't (0)
			pageAway.Store(body.N == 0)
		case "/api/lang": // the page's language (words.go)
			setLang(body.Text)
		case "/api/window": // the buttons of ТЯГА's own window, which has no system title bar
			windowControl(body.Text, body.N)
		case "/api/tray": // the tray menu's buttons
			writeJSON(w, trayAction(body.Text))
			return
		case "/api/show": // a second launch: bring up the page of this one, with that one's links
			giveLinks([]string{body.Text})
			go showPage() // (the second launch waits for the answer no longer than 2 s)
		case "/api/given": // the links from the command line, for the cards (given.go)
			writeJSON(w, map[string][]string{"links": takeGiven()})
			return
		case "/api/link": // a row's link, in the browser
			link := jobLink(body.ID)
			opened(w, isWebLink(link) && openURL(link)) // (queue.json can be edited by hand)
			return
		case "/api/update": // the window's "Update to vX": the same restart as the tray's (update.go)
			if problem := updateNow(); problem != "" {
				writeJSON(w, map[string]string{"error": problem})
				return
			}
			writeJSON(w, map[string]bool{"ok": true})
			go func() { time.Sleep(200 * time.Millisecond); quit() }() // let the answer reach the page first
			return
		case "/api/quit":
			writeJSON(w, map[string]bool{"ok": true})
			go func() { time.Sleep(200 * time.Millisecond); quit() }() // let the answer reach the page first
			return
		case "/api/open": // the folder of the kind the page is set to (audio: Music, video: Videos)
			dir := dirNow(body.Text == "audio", body.Lang)
			if err := makeDir(dir); err != nil {
				writeJSON(w, map[string]string{"error": noFolder(dir, err)})
				return
			}
			opened(w, openFolder(dir))
			return
		case "/api/reveal", "/api/play": // Show file; a double-click on a finished row: in its player
			paths, ok := rowFiles(body.ID, body.N)
			switch {
			case !ok:
				writeJSON(w, map[string]any{"ok": false, "error": saidFileGone})
			// Only sound and video: yt-dlp also takes plain links to any file, and a "song" that's
			// really an .exe or a .bat would run (security check, build 47). Others: Show file.
			case r.URL.Path == "/api/play" && isMedia(paths[0]):
				opened(w, openFile(paths[0]))
			default:
				opened(w, revealFile(paths[0]))
			}
			return
		case "/api/edit": // the pencil on a finished row: its title and author, into the file (edit.go)
			if msg := editJob(body.ID, body.Text, body.Artist); msg != "" {
				writeJSON(w, map[string]string{"error": msg})
				return
			}
		case "/api/copyall": // every finished file onto the clipboard at once
			paths := finishedFiles()
			writeJSON(w, map[string]any{"ok": len(paths) > 0 && copyFiles(paths), "n": len(paths)})
			return
		case "/api/copyfile": // a finished file onto the clipboard, to paste into a chat; n = -1: all of the row's
			paths, ok := rowFiles(body.ID, body.N)
			if !ok {
				writeJSON(w, map[string]any{"ok": false, "error": saidFileGone})
				return
			}
			writeJSON(w, map[string]any{"ok": copyFiles(paths), "n": len(paths)})
			return
		default:
			http.NotFound(w, r)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
}

// maxClip: how many bytes of the clipboard's text the Paste button takes. A long chat with its
// links fits; a copied book isn't worth sending to the page.
const maxClip = 1 << 19

// isWebLink: an http or https address with a host, the only kind of link ТЯГА takes.
func isWebLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// jobLink: a row's link; "" when there's no such row.
func jobLink(id int) string {
	mu.Lock()
	defer mu.Unlock()
	for _, j := range jobs {
		if j.ID == id {
			return j.URL
		}
	}
	return ""
}

// filesGoTo says where downloads go, for the log.
func filesGoTo() string {
	mu.Lock()
	defer mu.Unlock()
	if outPicked {
		return outDir
	}
	return dirFor(true, "en") + " (audio), " + dirFor(false, "en") + " (video)"
}

// cleanOptions keeps only the values ТЯГА knows: what comes from the page (or from queue.json)
// can't put anything else on yt-dlp's command line. The fragment times are checked by cutRange.
func cleanOptions(o Options) Options {
	if o.Mode != "audio" {
		o.Mode = "video"
	}
	if o.Format != "mp3" {
		o.Format = "m4a"
	}
	if o.Quality < 0 || o.Quality > 4320 { // (an old vertical video is 608p: not only the usual ones)
		o.Quality = 0
	}
	o.Edit = false
	if o.Lang != "en" {
		o.Lang = "ru"
	}
	if _, _, ok := cutRange(o.From, o.To); !ok {
		o.From, o.To = "", ""
	}
	if !o.Playlist || len(o.Items) > 4000 || !itemsRe.MatchString(o.Items) {
		o.Items = ""
	}
	if o.Items == "" || len(o.Picked) > maxPick || slices.ContainsFunc(o.Picked, func(id string) bool { return !videoIDRe.MatchString(id) }) {
		o.Picked = nil
	}
	return o
}

// videoIDRe: a YouTube video's id.
var videoIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// itemsRe: the picked videos of a playlist, numbers and ranges ("1-3,5,9"), nothing else.
var itemsRe = regexp.MustCompile(`^[1-9][0-9]{0,4}(-[1-9][0-9]{0,4})?(,[1-9][0-9]{0,4}(-[1-9][0-9]{0,4})?)*$`)

// isMedia: a file a player opens (what yt-dlp makes of a video or a song), not a program.
func isMedia(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp4", ".m4a", ".mp3", ".webm", ".mkv", ".mov", ".opus", ".ogg", ".oga", ".flac", ".wav", ".aac", ".m4v":
		return true
	}
	return false
}

// downloadsDir is where downloads go now (it can change while ТЯГА runs).
func downloadsDir() string {
	mu.Lock()
	defer mu.Unlock()
	return outDir
}

// chooseFolder shows the folder dialog and, if a folder was picked, sends the next downloads
// there and remembers it. What's downloading now finishes where it started. Returns the
// folder's short name for the page, or "" if nothing changed.
func chooseFolder() string {
	if pickFolder == nil {
		return ""
	}
	dir := pickFolder()
	if dir == "" || !filepath.IsAbs(dir) {
		return ""
	}
	mu.Lock()
	outDir, outPicked = dir, true
	mu.Unlock()
	changeSettings(func(s *settings) { s.Out = dir })
	logf("Downloads now go to %s", dir)
	return folderName(dir)
}

// folderName is how the page names a folder: its last two parts ("Downloads › YouTube"),
// not the whole path.
func folderName(dir string) string {
	dir = filepath.Clean(dir)
	base, parent := filepath.Base(dir), filepath.Base(filepath.Dir(dir))
	if parent == "" || parent == "." || parent == string(filepath.Separator) || strings.HasSuffix(parent, ":\\") || parent == dir {
		return base
	}
	return parent + " › " + base
}
