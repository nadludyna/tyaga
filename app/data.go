package app

// Portable: everything ТЯГА keeps lives in one hidden folder next to the program, tyaga-data
// (.tyaga-data on Linux, where a leading dot is what hides a folder).
// Copy the program somewhere and it starts clean; delete the folder and nothing of ТЯГА is
// left on the computer. The one file outside it is tyaga.png, the launcher's icon, which
// tyaga -desktop writes next to the program on Linux: KDE shows no icon from a hidden folder.
// What's in the folder, and why:
//
//	bin\              ffmpeg and Deno, downloaded once (only if they aren't installed), and for
//	                  each a list of its files with their sizes (ffmpeg.files): what an
//	                  antivirus takes away later is downloaded again (toolfiles.go)
//	bin\yt-dlp\       yt-dlp unpacked (it starts faster than the one-file one), kept up to
//	                  date while ТЯГА runs (ytdlp_unpacked.go)
//	webview\          the window's browser data: the switches you picked (Windows; WebView2
//	                  can't run without such a folder; its caches are deleted at every start)
//	login\            ТЯГА's own sign-in window, only for browsers yt-dlp can't read (Chrome
//	                  and Edge on Windows, a keyring-locked Chromium on Linux)
//	tyaga.log         what happened in the last run, for when something goes wrong
//	youtube-signin.txt  which browser the YouTube sign-in is read from
//	cookies-runs\     each yt-dlp run's own copy of the YouTube sign-in, gone when it ends:
//	                  two runs sharing one file read it half-written (cookieRun in login.go);
//	                  also the check of a browser's sign-in, only for a moment (privateFile)
//	downloads.json    what was downloaded, which video and how, and where its file is now:
//	                  the same video asked for again isn't fetched twice, even renamed
//	                  (archive.go); only files still there count, the oldest go after 5000
//	archive-runs\     a run's list of those for yt-dlp (--download-archive), gone when it ends
//	queue.json        what was still downloading or waiting when ТЯГА closed: it's back in
//	                  the list next time, to resume (queue.go); also the working folders of
//	                  stopped and failed downloads, for the start after a crash to delete;
//	                  gone once nothing is left
//	settings.json     what has to outlive the window: the downloads folder picked on the
//	                  page (the switches live in the window's own storage), the page's language
//	                  (the tray and an error at start speak before the page is there: words.go),
//	                  that the "ТЯГА is here" notice was shown (once is enough: every time annoys),
//	                  and on Linux the window's height, so it opens at the size it'll have
//	update\           a new version of ТЯГА, downloaded and checked, waiting to go in at the
//	                  next start (update.go); the program it replaced, until the start after
//	window/           Linux: the window's browser profile (window_linux.go; the browser
//	                  can't run without one); its caches are deleted at every start
//	webkit/           Linux, ТЯГА's own window: WebKitGTK's data (the page's switches) and
//	                  cache, which it would put in ~/.local/share and ~/.cache
//	                  (window_gtk_linux.go)
//
// Downloads go to Windows' Music and Videos unless another folder was picked (dirFor in jobs.go).
// While one isn't finished there's a hidden .tyaga-1a2b folder in there with its pieces (work.go),
// and .tyaga-copy while a finished file comes over from another disk (place.go).
// The tools ТЯГА runs keep their own caches here too, not in the user's profile:
//	cache\yt-dlp\      yt-dlp's (YouTube's player code it worked out), --cache-dir
//	cache\deno\        Deno's (yt-dlp runs it for YouTube's JavaScript), DENO_DIR
// (Without them yt-dlp wrote to %USERPROFILE%\.cache\yt-dlp and Deno to %LOCALAPPDATA%\deno.)

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// makeDataDir makes tyaga-data next to the program. Nowhere else: a folder ТЯГА can't write to
// (Program Files, /usr/bin) is said plainly at start, instead of keeping things in AppData or
// ~/.local (the owner: nothing of ТЯГА outside its own folder). See fail in server.go.
func makeDataDir() string {
	d := filepath.Join(appDir, dataName())
	if runtime.GOOS != "windows" {
		// Linux, until ТЯГА had its window there: a visible tyaga-data (the test stand's). Kept.
		if old := filepath.Join(appDir, "tyaga-data"); dirExists(old) && !dirExists(d) {
			os.Rename(old, d)
		}
	}
	if err := os.MkdirAll(d, 0o755); err != nil || !writable(d) {
		useLang(settingsIn(d).Lang) // (there may be some: the folder was moved to where nothing can be written)
		fail(fmt.Sprintf(trayText("ТЯГА can't write in its own folder:\n%s\n\nMove %s into a folder of your own (Desktop, Documents, a folder on another drive) and start it from there."),
			appDir, filepath.Base(os.Args[0])))
	}
	hideDataDir(d)
	return d
}

// dataName is tyaga-data's name: hidden on Linux by its leading dot, on Windows by the folder's
// hidden attribute (hideDataDir).
func dataName() string {
	if runtime.GOOS == "windows" {
		return "tyaga-data"
	}
	return ".tyaga-data"
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".write-test-*")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

// folderID tells copies of ТЯГА in different folders apart.
func folderID() string {
	sum := sha256.Sum256([]byte(strings.ToLower(appDir)))
	return hex.EncodeToString(sum[:8])
}

// settings are kept in tyaga-data/settings.json.
type settings struct {
	Out      string `json:"out,omitempty"`      // the downloads folder, if one was picked
	Lang     string `json:"lang,omitempty"`     // the page's language, "ru" or "en" (words.go); empty: English
	TrayTold bool   `json:"trayTold,omitempty"` // the "ТЯГА is here" notice was shown once
	Height   int    `json:"height,omitempty"`   // Linux: the window's last height, to open it at that (window_linux.go)
}

var settingsMu sync.Mutex

// changeSettings reads settings.json, changes it and writes it back, so one setting saved
// doesn't wipe the others.
func changeSettings(f func(*settings)) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	s := loadSettings()
	f(&s)
	saveSettings(s)
}

func settingsFile() string { return filepath.Join(dataDir, "settings.json") }

func loadSettings() settings { return settingsIn(dataDir) }

func settingsIn(dir string) settings {
	var s settings
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		json.Unmarshal(b, &s)
	}
	return s
}

func saveSettings(s settings) {
	if b, err := json.MarshalIndent(s, "", "  "); err == nil {
		os.WriteFile(settingsFile(), b, 0o644)
	}
}
