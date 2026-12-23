package main

// Living without a console window. On Windows ТЯГА is built without a console,
// so everything that used to be the console's job is done here:
//   - messages go to tyaga-data\tyaga.log next to the program;
//   - with the local server (Linux, the test stand): a second launch doesn't start a second ТЯГА,
//     it asks the running one to bring up its page (showPage); in a browser tab ТЯГА quits by
//     itself when the page is closed and nothing is downloading anymore.
// (The Windows window does its own single instance and quitting: window_windows.go. The Linux
// window and its tray: window_linux.go.)

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var logFile *os.File

// logf writes a line to the console (if there is one) and to tyaga.log.
func logf(format string, a ...any) {
	line := fmt.Sprintf(format, a...)
	fmt.Println(line) // without a console this goes nowhere, and that's fine
	if logFile != nil {
		fmt.Fprintln(logFile, time.Now().Format("15:04:05"), line)
	}
}

func openLog() {
	// Only for this user (it names their files and folders); a read-only folder: just no log.
	logFile, _ = os.OpenFile(filepath.Join(dataDir, "tyaga.log"), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
}

// instanceFile holds the address of the running ТЯГА, so a second launch can find it.
func instanceFile() string { return filepath.Join(dataDir, ".tyaga-running") }

// alreadyRunning: if ТЯГА from this folder is already running, have it show its page, with the
// links given to this one, and say true.
func alreadyRunning() bool {
	data, err := os.ReadFile(instanceFile())
	if err != nil {
		return false
	}
	address := strings.TrimSpace(string(data))
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return false
	}
	// The running one brings its own page up: on Linux it knows whether its window is open. The
	// links this one was started with go along (given.go).
	body, _ := json.Marshal(map[string]string{"text": strings.Join(webLinks(os.Args[1:]), " ")})
	req, _ := http.NewRequest("POST", "http://"+u.Host+"/api/show", bytes.NewReader(body))
	req.Header.Set("X-Token", u.Query().Get("t"))
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return false // the file is left over from a ТЯГА that was killed
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// ---------------------------------------------------------------------------
//  Quitting by itself
// ---------------------------------------------------------------------------

// The page asks for the state every 0.7 s. A background tab gets slowed down by the browser
// to about once a minute, so "nobody asked for 3 minutes" safely means the page is closed.
const noPageFor = 3 * time.Minute

var seen struct {
	sync.Mutex
	last time.Time
}

// pageSeen: the page just asked for the state.
func pageSeen() {
	seen.Lock()
	seen.last = time.Now()
	seen.Unlock()
}

// pageClosed: the page said goodbye (closed or reloaded). If no page asks again
// within a few seconds, it was closed for real.
func pageClosed() {
	seen.Lock()
	seen.last = time.Now().Add(-noPageFor + 8*time.Second)
	seen.Unlock()
}

// pageGone: no page has asked for so long that there's none any more.
func pageGone() bool {
	seen.Lock()
	defer seen.Unlock()
	return time.Since(seen.last) > noPageFor
}

// pageAway: the page is open but not on the screen: minimised, on another workspace. The page
// says so (/api/seen); one that has just opened is there to see.
var pageAway atomic.Bool

// downloading is how many downloads are queued or running.
func downloading() int {
	mu.Lock()
	defer mu.Unlock()
	n := 0
	for _, j := range jobs {
		if j.Status == "queued" || j.Status == "running" {
			n++
		}
	}
	return n
}

// busy: something is downloading or waiting, or the first-start setup is still going.
func busy() bool {
	tools.mu.Lock()
	setup := tools.busy
	tools.mu.Unlock()
	return setup || downloading() > 0
}

// lastWords comes before ТЯГА leaves by itself: how the downloads went is said, if nobody has
// said it yet, and while that notification is up (true) ТЯГА stays, for a click on it. Only on
// Linux (notices_linux.go): on Windows ТЯГА leaves only when it's told to.
var lastWords = func() bool { return false }

// quitWhenAbandoned quits when there's no page anymore and nothing to download:
// close the tab, and ТЯГА finishes the downloads and leaves by itself.
func quitWhenAbandoned() {
	pageSeen()
	for range time.Tick(2 * time.Second) {
		if pageGone() && !busy() && !lastWords() {
			logf("The page is closed and nothing is downloading. Bye.")
			quit()
		}
	}
}

// quit stops the download (the unfinished file stays and resumes next time) and exits.
func quit() {
	stopAll()
	exitApp()
}

// helpers are the programs ТЯГА runs besides the downloads (procs), each with what stops it: a yt-dlp
// that looks at a link, searches or reads a browser's sign-in, and ТЯГА's own sign-in window. Quit
// stops them too. Guarded by mu.
var helpers = map[*exec.Cmd]func(){}

// askLimit is how long a yt-dlp that finds something out may take. (A variable for the tests.)
var askLimit = 40 * time.Second

// askingYtdlp readies a yt-dlp that finds something out. After askLimit it's stopped, with what it
// started (Deno), and once ТЯГА is quitting it doesn't start any more. over: call it when it has ended.
func askingYtdlp(args ...string) (cmd *exec.Cmd, over func()) {
	exe, free := useYtdlp()
	ctx, stop := context.WithTimeout(context.Background(), askLimit)
	cmd = exec.CommandContext(ctx, exe, args...)
	cmd.Env = toolEnv()
	hideWindow(cmd)
	cmd.Cancel = func() error { killTree(cmd); return nil }
	mu.Lock()
	defer mu.Unlock()
	helpers[cmd] = stop
	if quitting {
		stop()
	}
	return cmd, func() {
		stop()
		free()
		mu.Lock()
		delete(helpers, cmd)
		mu.Unlock()
	}
}

// stopHelpers stops them and waits until they have ended: they write into tyaga-data. Not for long,
// nobody waits for a program to close.
func stopHelpers() {
	mu.Lock()
	for _, stop := range helpers {
		stop()
	}
	n := len(helpers)
	mu.Unlock()
	for end := time.Now().Add(2 * time.Second); n > 0 && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
		mu.Lock()
		n = len(helpers)
		mu.Unlock()
	}
}

// stopAll stops everything ТЯГА is doing before it quits (or restarts for an update):
// what's unfinished is written down for next time, and of what won't come back (stopped by hand,
// failed, just taken off the list) nothing unfinished stays in the downloads folder.
func stopAll() {
	mu.Lock()
	quitting = true
	left, drop := unfinished(), doomed() // before it's all stopped (queue.go)
	for _, j := range jobs {
		if j.Status == "queued" || j.Status == "running" {
			j.Status, j.pending = "cancelled", false
		}
	}
	for _, cmd := range procs {
		stopRun(cmd)
	}
	mu.Unlock()
	last := ""
	queueMu.Lock()
	writeQueue(withDoomed(left, drop), &last) // the note first: ТЯГА may be killed while it deletes
	if len(drop) > 0 {
		writeQueue(withDoomed(left, deleteAtQuit(drop)), &last)
	}
	queueMu.Unlock()
	stopHelpers()
	os.RemoveAll(cookieDir())
	os.Remove(instanceFile())
	if logFile != nil {
		logFile.Close()
	}
}

// trayInfo is what the tray tells, live: the first start's downloads of yt-dlp and ffmpeg, the
// download now (its numbers as the window's row has them), how far everything in this go is, and
// the folder the files go to. On Windows ui/menu.html shows it; for the menu on Linux and the
// tooltips words.go puts it into words.
type trayInfo struct {
	Busy     int       `json:"busy"`     // downloading and waiting in the queue
	Running  int       `json:"running"`  // of those, downloading
	Stopped  int       `json:"stopped"`  // stopped, to go on with
	Ready    bool      `json:"ready"`    // yt-dlp and ffmpeg are here: nothing downloads before that
	Setup    toolSetup `json:"setup"`    // how getting them goes
	Problem  string    `json:"problem"`  // why they couldn't be got
	Title    string    `json:"title"`    // the download the tray tells about (trayShown); a playlist: its own name
	Item     string    `json:"item"`     // a playlist: the video it's on,
	Pos      int       `json:"pos"`      // which that is,
	Count    int       `json:"count"`    // and of how many
	Progress float64   `json:"progress"` // all of it (a whole playlist), 0…100
	Size     string    `json:"size"`
	Speed    string    `json:"speed"`
	ETA      string    `json:"eta"`
	Left     int       `json:"left"` // a playlist: seconds left for all of it
	Wait     int       `json:"wait"`
	Step     string    `json:"step"` // the last step ("Converting to MP3"), as the window's row has it
	All      float64   `json:"all"`  // everything in this go, 0…100
	N        int       `json:"n"`    // the download it tells about is the N-th of Of in this go
	Of       int       `json:"of"`
	Failed   int       `json:"failed"` // of this go: "Everything is downloaded" isn't said then
	Folder   string    `json:"folder"`
	Std      bool      `json:"std"` // not picked: Windows' Music and Videos
	CanPick  bool      `json:"canPick"`
	Update   string    `json:"update"` // a new version is downloaded: the menu offers a restart into it (update.go)
}

// A go: the downloads added since the queue was last empty. The tray's overall line counts
// these, not what finished an hour ago and is still in the list.
var goNow int

// joinGo puts a download that's just been queued into this go, or starts a new one when
// nothing else is waiting or downloading. Call with mu held, before its status is queued.
func joinGo(j *Job) {
	busy := false
	for _, o := range jobs {
		if o != j && (o.Status == "queued" || o.Status == "running") && o.goNo == goNow {
			busy = true
		}
	}
	if !busy || goNow == 0 {
		goNow++
	}
	j.goNo = goNow
}

// stoppedLast is the download the tray told about when everything was stopped: right after that
// it says how far that one got.
var stoppedLast *Job

// trayShown is the download the tray tells about: the first one downloading, as in the window's
// list; before anything has started, the first one waiting; and right after Stop the one it told
// about until then. nil: there's none. Call with mu held.
func trayShown() *Job {
	for _, status := range []string{"running", "queued"} {
		for _, j := range jobs {
			if j.Status == status {
				return j
			}
		}
	}
	if j := stoppedLast; j != nil && j.Status == "cancelled" && j.goNo == goNow && slices.Contains(jobs, j) {
		return j
	}
	return nil
}

// rowName is what a download is called outside the window's list: a playlist by its own name, not
// by the video it's on; with no name known yet, by its link.
func rowName(j *Job) string {
	switch title := trackRe.ReplaceAllString(j.Title, ""); {
	case j.ListTitle != "" && (j.List || j.Of > 1):
		return j.ListTitle
	case title != "":
		return title
	}
	_, link, _ := strings.Cut(j.URL, "://")
	return strings.TrimPrefix(link, "www.")
}

func trayStatus() trayInfo {
	setup, problem, ready := tools.state() // before mu, as in /api/state
	if ready {
		problem = "" // only an update didn't come: downloads work
	}
	mu.Lock()
	defer mu.Unlock()
	t := trayInfo{Ready: ready, Setup: setup, Problem: problem,
		Folder: folderName(outDir), Std: !outPicked && mediaDir(true) != "", CanPick: pickFolder != nil, Update: updateReady()}
	shown := trayShown()
	var sum float64
	for _, j := range jobs {
		going := j.Status == "running" || j.Status == "queued"
		if going {
			t.Busy++
		}
		if j.Status == "running" {
			t.Running++
		}
		if j.Status == "cancelled" && j.Stopped {
			t.Stopped++
		}
		if j.goNo != goNow || goNow == 0 {
			continue
		}
		t.Of++
		if j == shown {
			t.N = t.Of
		}
		if going {
			sum += j.Progress // (a waiting one's too: it may have been stopped halfway before)
		} else { // done, failed or stopped: nothing more to wait for
			sum += 100
		}
		if j.Status == "error" {
			t.Failed++
		}
	}
	if t.Of > 0 {
		t.All = sum / float64(t.Of)
	}
	if j := shown; j != nil {
		t.Title, t.Progress = rowName(j), j.Progress
		if j.Of > 1 && j.Pos >= 1 {
			t.Pos, t.Count = j.Pos, j.Of
		}
		if n := trackRe.FindString(j.Title); n != "" {
			t.Item = j.Title[len(n):]
		}
		t.Size, t.Speed, t.ETA, t.Left, t.Wait = j.Size, j.Speed, j.ETA, j.Left, j.Wait
		if len(j.Log) > 0 {
			t.Step = j.Log[len(j.Log)-1]
		}
	}
	return t
}

// openLastFolder opens the folder that what was downloaded last went to: the tray's "Open the folder".
func openLastFolder() {
	mu.Lock()
	audio, lang := lastAudio, lastLang
	mu.Unlock()
	dir := dirNow(audio, lang)
	if err := makeDir(dir); err != nil {
		desktopNotice(trayText("Couldn't open the folder"), trayText(noFolder(dir, err)))
		return
	}
	openFolder(dir)
}

// trayCommon: what the tray menu asks that isn't about ТЯГА's window, so the test stand can
// answer it too: what's going on, stopping everything and going on with it.
func trayCommon(what string) (any, bool) {
	switch what {
	case "busy":
	case "stop":
		stopQueue()
	case "resume":
		resumeQueue(false)
	default:
		return nil, false
	}
	return trayStatus(), true
}

// stopQueue stops everything that's downloading or waiting: Stop in the tray's menu, Stop all in
// the window. Every row stays, as stopped, the ones that hadn't started too, and can be resumed.
// Unlike ✕ on one row it isn't "by hand" (byHand): closed after it, ТЯГА has them all in the list
// again at the next start (comesBack). Says how many it stopped.
func stopQueue() int {
	mu.Lock()
	defer mu.Unlock()
	stoppedLast = trayShown()
	n := 0
	for _, j := range jobs {
		if j.Status != "queued" && j.Status != "running" {
			continue
		}
		j.Status, j.Stopped, j.byHand, j.pending, j.Again = "cancelled", true, false, false, 0
		j.Progress = min(j.Progress, 99) // (as in cancelJob)
		stopRun(procs[j])
		n++
	}
	return n
}

// resumeQueue puts everything that was stopped back into the queue, in the list's order; with
// failed, also everything that failed. Says how many went back.
func resumeQueue(failed bool) int {
	mu.Lock()
	var ids []int
	for _, j := range jobs {
		if j.Status == "cancelled" && j.Stopped || failed && j.Status == "error" {
			ids = append(ids, j.ID)
		}
	}
	mu.Unlock()
	for _, id := range ids {
		retryJob(id)
	}
	return len(ids)
}
