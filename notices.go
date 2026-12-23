package main

// What ТЯГА says in a notification: where it went when its window was first closed, how the
// downloads ended while nobody was looking, that a new version is out (updateNotice in update.go).
// How a notification is shown is each system's own: notices_linux.go, trayBalloon in
// window_windows.go.

import (
	"fmt"
	"runtime"
	"strings"
)

// closedNotice is for the first time the window is closed: where ТЯГА is now, how to get it back,
// and that the downloads go on, if there are any. Windows' notification comes from the icon
// itself, by the clock; on Linux it appears where the desktop puts them all.
func closedNotice() (title, text string) {
	title = trayText("ТЯГА is here, by the clock")
	if runtime.GOOS == "linux" {
		title = trayText("ТЯГА is here, in the tray")
	}
	text = trayText("Click the icon to open it.")
	if downloading() > 0 {
		text += " " + trayText("Downloads go on.")
	}
	return title, text
}

// goSeen is the last go (joinGo in app.go) whose end goEnd has seen.
var goSeen int

// goEnd: what to say about a go that has just ended: ten links are one notification, not ten. One
// download is told by its name (and why it failed), several by how many there were. file is the
// one download's file, to show on a click. All empty when there's nothing to say: it isn't over,
// this was asked already, or everything was stopped, and whoever stopped it knows. For Linux: on
// Windows the page says it itself.
func goEnd() (title, text, file string) {
	mu.Lock()
	defer mu.Unlock()
	if goNow == goSeen {
		return "", "", ""
	}
	var ended []*Job
	failed := 0
	for _, j := range jobs {
		if j.goNo != goNow {
			continue
		}
		switch j.Status {
		case "queued", "running":
			return "", "", ""
		case "done":
			ended = append(ended, j)
		case "error":
			ended = append(ended, j)
			failed++
		}
	}
	goSeen = goNow
	done := len(ended) - failed
	switch {
	case len(ended) == 0:
		return "", "", ""
	case len(ended) > 1:
		var names []string
		for _, j := range ended[:min(len(ended), 3)] {
			names = append(names, shortName(rowName(j)))
		}
		text = strings.Join(names, ", ")
		if len(ended) > len(names) {
			text += "…"
		}
		switch {
		case failed == 0:
			return fmt.Sprintf(trayText("Downloaded: %d"), done), text, ""
		case done == 0:
			return fmt.Sprintf(trayText("Couldn't download: %d"), failed), text, ""
		}
		return fmt.Sprintf(trayText("Downloaded: %d, failed: %d"), done, failed), text, ""
	}
	j := ended[0]
	if failed == 0 {
		if n := len(j.paths); n > 0 {
			file = j.paths[n-1]
		}
		return trayText("Downloaded"), rowName(j), file
	}
	text = shortName(rowName(j))
	if inRussian[j.Error] != "" { // the others are about the row's own "Copy error"
		text += ": " + trayText(j.Error)
	}
	return trayText("Couldn't download"), text, ""
}
