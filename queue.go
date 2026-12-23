package main

// The queue outlives ТЯГА: what was still waiting or downloading when ТЯГА closed (Quit with
// something unfinished, the PC shutting down, a crash) is back in the list at the next start,
// as "not finished" with Retry, which goes on from the unfinished file. It's kept in
// tyaga-data/queue.json (see data.go), written every couple of seconds while it changes and
// removed when nothing is left unfinished. Finished rows don't come back, nor do the ones stopped
// with their own ✕: the list starts clean.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type savedJob struct {
	URL string `json:"url"`
	Options
	List     bool   `json:"list"`
	Mix      bool   `json:"mix,omitempty"`
	Note     string `json:"note,omitempty"`
	Title    string `json:"title,omitempty"`
	Channel  string `json:"channel,omitempty"`
	Thumb    string `json:"thumb,omitempty"`
	Progress *int   `json:"progress,omitempty"` // how far it got, in whole percents; not there: an older ТЯГА wrote it
	Work     string `json:"work,omitempty"`     // its working folder, to go on from (work.go)

	Chapter *chapter   `json:"chapter,omitempty"` // the fragment is this chapter of its video (tracks.go)
	Glued   *gluedFile `json:"glued,omitempty"`   // the one file its Retry was to replace (merge.go)

	// Not a download but a note, the last one of the list and without a link, so an older ТЯГА skips
	// it: working folders of rows that don't come back. Quit deletes them itself; they're here for
	// the start after a crash.
	Drop []string `json:"drop,omitempty"`
}

// quitting: ТЯГА is on its way out. The queue is written one last time by quit() itself, and
// nothing starts any more.
var quitting bool

func queueFile() string { return filepath.Join(dataDir, "queue.json") }

// comesBack: is this row in the list again at the next start? What was waiting or downloading, or
// was until everything was stopped at once (stopQueue), and what came back last time and hasn't
// been touched since. Not what was stopped with its own ✕.
func comesBack(j *Job) bool {
	return j.Status == "queued" || j.Status == "running" || j.Status == "cancelled" && j.Stopped && !j.byHand
}

// unfinished lists what has to come back next time. Call with mu held.
func unfinished() []savedJob {
	var s []savedJob
	for _, j := range jobs {
		if !comesBack(j) {
			continue
		}
		title := strings.TrimSpace(trackRe.ReplaceAllString(j.Title, ""))
		if j.List && j.ListTitle != "" {
			title = j.ListTitle // a playlist is its own name, not the video it was on
		}
		x := savedJob{URL: j.URL, Options: j.Options, List: j.List, Mix: j.mix, Note: j.Note,
			Title: title, Channel: j.Channel, Thumb: j.Thumb, Work: j.work, Chapter: j.chapter, Glued: j.glued}
		if !j.inPlace {
			done := int(j.Progress)
			x.Progress = &done
		}
		s = append(s, x)
	}
	return s
}

// doomed lists the working folders nobody will go on from at the next start. Call with mu held.
func doomed() []string {
	var out []string
	for _, j := range jobs {
		if j.work != "" && !comesBack(j) {
			out = append(out, j.work)
		}
	}
	for _, j := range cleared {
		if j.work != "" {
			out = append(out, j.work)
		}
	}
	for p := range dropped {
		out = append(out, p)
	}
	slices.Sort(out) // always in the same order: queue.json is written only when something changes
	return out
}

// withDoomed adds the note about those folders to what's written down.
func withDoomed(s []savedJob, folders []string) []savedJob {
	if len(folders) > 0 {
		s = append(slices.Clip(s), savedJob{Drop: folders})
	}
	return s
}

// queueMu: one writer of queue.json at a time, so that keepQueue's last round can't land
// after what Quit wrote.
var queueMu sync.Mutex

// writeQueue writes the list if it changed since last (an empty one: the file goes). Into a
// file of its own first, then in its place in one step: the PC switching off halfway through
// left half a file, which read as nothing, and every unfinished download was lost.
func writeQueue(s []savedJob, last *string) {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil || string(b) == *last {
		return
	}
	*last = string(b)
	if len(s) == 0 {
		os.Remove(queueFile())
		return
	}
	tmp := queueFile() + ".new"
	if os.WriteFile(tmp, b, 0o644) != nil || os.Rename(tmp, queueFile()) != nil {
		os.Remove(tmp)
	}
}

// keepQueue writes the queue down every couple of seconds while ТЯГА runs.
func keepQueue() {
	last := ""
	if b, err := os.ReadFile(queueFile()); err == nil {
		last = string(b)
	}
	for range time.Tick(2 * time.Second) {
		queueMu.Lock()
		mu.Lock()
		if quitting {
			mu.Unlock()
			queueMu.Unlock()
			return
		}
		s := withDoomed(unfinished(), doomed())
		mu.Unlock()
		writeQueue(s, &last)
		queueMu.Unlock()
	}
}

// loadQueue puts what was left unfinished last time back into the list, stopped: Retry
// goes on with each one. Nothing starts by itself: ТЯГА was closed on purpose, maybe. And it
// deletes what a crash kept ТЯГА from deleting.
func loadQueue() {
	b, err := os.ReadFile(queueFile())
	if err != nil {
		return
	}
	var s []savedJob
	if json.Unmarshal(b, &s) != nil {
		return
	}
	mu.Lock()
	n := 0
	for _, x := range s {
		for _, p := range x.Drop {
			if isWork(p) {
				dropped[p] = true
			}
		}
		if !isWebLink(x.URL) {
			continue // only what Download itself would take (a hand-edited file can't add more)
		}
		x.Options = cleanOptions(x.Options)
		j := &Job{ID: nextID, URL: x.URL, Options: x.Options, List: x.List, mix: x.Mix, Note: x.Note,
			Title: x.Title, Channel: x.Channel, Thumb: x.Thumb, Status: "cancelled", Stopped: true, Files: []string{}}
		if x.Progress != nil {
			j.Progress = float64(min(max(*x.Progress, 0), 99))
		}
		if j.List {
			j.ListTitle = x.Title
		}
		if j.cuts() {
			j.chapter = x.Chapter
		}
		if j.merges() { // (only a file in the downloads folder itself is replaced: mergePlaylist)
			j.glued = x.Glued
		}
		j.inPlace = x.Progress == nil
		if isWork(x.Work) {
			j.work = x.Work
		}
		jobs = append(jobs, j)
		nextID++
		n++
	}
	mu.Unlock()
	if n > 0 {
		logf("%d unfinished download(s) from last time are back in the list", n)
	}
	go deleteDropped() // not here: the folder may be on a slow drive, and the window waits for this
}
