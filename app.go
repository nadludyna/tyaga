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
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

// alreadyRunning: if ТЯГА from this folder is already running, have it show its page and say true.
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
	// The running one brings its own page up: on Linux it knows whether its window is open.
	req, _ := http.NewRequest("POST", "http://"+u.Host+"/api/show", strings.NewReader("{}"))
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

// busy: something is downloading or waiting, or the first-start setup is still going.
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

func busy() bool {
	if status, _, _ := tools.state(); status != "" {
		return true
	}
	mu.Lock()
	defer mu.Unlock()
	for _, j := range jobs {
		if j.Status == "queued" || j.Status == "running" {
			return true
		}
	}
	return false
}

// quitWhenAbandoned quits when there's no page anymore and nothing to download:
// close the tab, and ТЯГА finishes the downloads and leaves by itself.
func quitWhenAbandoned() {
	pageSeen()
	for range time.Tick(2 * time.Second) {
		seen.Lock()
		gone := time.Since(seen.last) > noPageFor
		seen.Unlock()
		if gone && !busy() {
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

// stopAll stops everything ТЯГА is doing before it quits (or restarts for an update):
// what's unfinished is written down for next time.
func stopAll() {
	mu.Lock()
	quitting = true
	left := unfinished() // written down before it's stopped: it comes back next time (queue.go)
	for _, j := range jobs {
		if j.Status == "queued" || j.Status == "running" {
			j.Status = "cancelled"
		}
	}
	for _, cmd := range procs {
		stopRun(cmd)
	}
	mu.Unlock()
	last := ""
	queueMu.Lock()
	writeQueue(left, &last)
	queueMu.Unlock()
	os.Remove(instanceFile())
	if logFile != nil {
		logFile.Close()
	}
}

// trayInfo is what the tray menu shows on top, live while it's open: the download now (its
// numbers as the window's row has them, and how far it is: in a playlist, the video it's on),
// how far everything in this go is, and the folder the files go to.
type trayInfo struct {
	Busy     int     `json:"busy"` // downloading and waiting in the queue
	Title    string  `json:"title"`
	Progress float64 `json:"progress"` // the download now, all of it (a whole playlist)
	Item     float64 `json:"item"`     // the video it's on, 0…100 (one video: the same as progress)
	Pos      int     `json:"pos"`      // a playlist: which video of how many
	Count    int     `json:"count"`
	Audio    bool    `json:"audio"`
	Size     string  `json:"size"`
	Speed    string  `json:"speed"`
	ETA      string  `json:"eta"`
	Wait     int     `json:"wait"`
	Step     string  `json:"step"` // the last step ("Converting to MP3"), as the window's row has it
	All      float64 `json:"all"`  // everything in this go, 0…100
	N        int     `json:"n"`    // the download now is the N-th of Of in this go
	Of       int     `json:"of"`
	Folder   string  `json:"folder"`
	Std      bool    `json:"std"` // not picked: Windows' Music and Videos
	CanPick  bool    `json:"canPick"`
	Update   string  `json:"update"` // a new version is downloaded: the menu offers a restart into it (update.go)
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

func trayStatus() trayInfo {
	mu.Lock()
	defer mu.Unlock()
	t := trayInfo{Folder: folderName(outDir), Std: !outPicked && mediaDir(true) != "", CanPick: pickFolder != nil, Update: updateReady()}
	var sum float64
	for _, j := range jobs {
		switch j.Status {
		case "running":
			t.Busy++
			if t.Title != "" {
				break // two at once: the menu's line is the first of them, as in the window's list
			}
			t.Title, t.Progress, t.Item = j.Title, j.Progress, j.Progress
			if t.Title == "" {
				t.Title = j.URL
			}
			if j.Of > 1 && j.Pos >= 1 { // a playlist: the video it's on, from its share of the list
				t.Pos, t.Count = j.Pos, j.Of
				t.Item = min(100, max(0, j.Progress/100*float64(j.Of)-float64(j.Pos-1))*100)
			}
			t.Audio, t.Size, t.Speed, t.ETA, t.Wait = j.Mode == "audio", j.Size, j.Speed, j.ETA, j.Wait
			if len(j.Log) > 0 {
				t.Step = j.Log[len(j.Log)-1]
			}
		case "queued":
			t.Busy++
		}
		if j.goNo != goNow || goNow == 0 {
			continue
		}
		t.Of++
		switch j.Status {
		case "running":
			if t.N == 0 {
				t.N = t.Of // the first one running, the one the menu shows
			}
			sum += j.Progress
		case "queued":
		default: // over: done, failed or cancelled, nothing more to wait for
			sum += 100
		}
	}
	if t.Of > 0 {
		t.All = sum / float64(t.Of)
	}
	return t
}

// trayCommon: what the tray menu asks that isn't about ТЯГА's window, so the test stand can
// answer it too: what's going on, and cancelling the download now.
func trayCommon(what string) (any, bool) {
	switch what {
	case "busy":
		return trayStatus(), true
	case "cancel":
		// The one the menu shows (trayStatus: the first running).
		mu.Lock()
		var j *Job
		for _, x := range jobs {
			if x.Status == "running" {
				j = x
				break
			}
		}
		mu.Unlock()
		if j != nil {
			cancelJob(j.ID)
		}
		return trayStatus(), true
	}
	return nil, false
}
