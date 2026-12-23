package main

import "time"

// autoWait: a download whose turn has come waits this long for the look at its link (Options.Auto).
// A look takes a few seconds; YouTube can keep it waiting for much longer.
var autoWait = 15 * time.Second

// findAlbum does what the page does for a card once it knows the video: an album uploaded as one
// video is split into tracks. That's music with three chapters or more (plan in ui/page.js). Download
// was pressed before the look at the link had ended, so its answer is waited for here (or it's looked
// at now, if the page hadn't come to that). When it says there's nothing to download, the row says so
// at once. A look that failed or takes too long changes nothing: the download goes as asked.
func findAlbum(j *Job) {
	found := make(chan Facts, 1)
	go func() { found <- inspect(j.URL) }()
	f := Facts{Error: "too long"}
	select {
	case f = <-found:
	case <-time.After(autoWait):
	}
	mu.Lock()
	defer mu.Unlock()
	switch {
	case j.Status != "running": // stopped meanwhile: found out when it goes on
		return
	case f.Stop != "": // (Retry finds out anew: it's still Auto)
		j.Status, j.Error = "error", f.Stop
		return
	case f.Error == "":
		j.Title, j.Channel, j.Thumb = f.Title, f.Channel, f.Thumb
		j.Split = f.album()
	}
	j.Auto = false
}

// album: is the video an album, to be split into tracks?
func (f Facts) album() bool { return f.Music && f.Chapters >= 3 }
