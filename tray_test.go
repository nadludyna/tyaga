package main

import (
	"math"
	"testing"
)

// freshGo: no go has begun yet, for one test.
func freshGo(t *testing.T) {
	mu.Lock()
	saved := goNow
	goNow = 0
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); goNow = saved; mu.Unlock() })
}

// The first start is something going on, and so is a queue where nothing has started: the tray
// used to say that nothing was downloading while 270 MB of yt-dlp and ffmpeg came.
func TestTrayFirstStart(t *testing.T) {
	theseJobs(t)
	freshGo(t)
	tools.mu.Lock()
	parts, pct, busy, problem := tools.parts, tools.pct, tools.busy, tools.err
	tools.parts, tools.pct, tools.busy, tools.err = map[string]*toolPart{"yt-dlp": {done: 45, total: 100}}, 45, true, ""
	tools.mu.Unlock()
	defer func() {
		tools.mu.Lock()
		tools.parts, tools.pct, tools.busy, tools.err = parts, pct, busy, problem
		tools.mu.Unlock()
	}()

	askPage(t, "/api/add", `{"text":"https://youtu.be/dQw4w9WgXcQ https://example.com/some/video"}`)
	got := askPage(t, "/api/tray", `{"text":"busy"}`)
	setup, _ := got["setup"].(map[string]any)
	if got["busy"] != 2.0 || got["running"] != 0.0 || got["ready"] != false ||
		setup["busy"] != true || setup["pct"] != 45.0 || setup["got"] != 45.0 || setup["size"] != 100.0 {
		t.Errorf("the first start with two links waiting: %v", got)
	}
	if got["title"] != "youtu.be/dQw4w9WgXcQ" || got["n"] != 1.0 || got["of"] != 2.0 || got["all"] != 0.0 {
		t.Errorf("the first one waiting is what it tells about: %v", got)
	}

	tools.mu.Lock()
	tools.err = "no network"
	tools.mu.Unlock()
	if s := trayStatus(); s.Problem != "no network" {
		t.Errorf("they can't be got: problem %q", s.Problem)
	}
	tools.ok = true // (theseJobs puts it back)
	if s := trayStatus(); s.Problem != "" || !s.Ready {
		t.Errorf("only an update can't be got, downloads work: %+v", s)
	}
}

// A playlist is told by its own name, with the video it's on, which one that is, and the time left
// for all of it.
func TestTrayPlaylist(t *testing.T) {
	freshGo(t)
	j := &Job{ID: 1, URL: "https://www.youtube.com/playlist?list=PLx", Status: "running", Title: "[2/12] Song [live]", List: true, ListTitle: "My list",
		Pos: 2, Of: 12, Progress: 9.5, Size: "≈ 48 MB", Speed: "6.2 MB/s", ETA: "0:07", Left: 312, Wait: 3, Log: []string{"Looking at the video", "Converting to MP3"}}
	theseJobs(t, j)
	mu.Lock()
	joinGo(j)
	mu.Unlock()
	got := askPage(t, "/api/tray", `{"text":"busy"}`)
	for name, want := range map[string]any{"title": "My list", "item": "Song [live]", "pos": 2.0, "count": 12.0, "progress": 9.5, "left": 312.0,
		"size": "≈ 48 MB", "speed": "6.2 MB/s", "eta": "0:07", "wait": 3.0, "step": "Converting to MP3"} {
		if got[name] != want {
			t.Errorf("%s: %v, want %v", name, got[name], want)
		}
	}

	for _, c := range []struct {
		j    Job
		want string
	}{
		{Job{URL: "https://www.youtube.com/watch?v=x", Title: "Song", ListTitle: "A channel"}, "Song"},       // one video of a list
		{Job{URL: "https://www.youtube.com/watch?v=x", Title: "[1/3] Song", Of: 3, ListTitle: "Set"}, "Set"}, // a post with three videos
		{Job{URL: "https://www.youtube.com/playlist?list=PLx", Title: "[1/3] Song", List: true}, "Song"},
		{Job{URL: "https://www.youtube.com/playlist?list=PLx", Title: "My list", List: true}, "My list"}, // looked up, not started
		{Job{URL: "https://example.com/some/video"}, "example.com/some/video"},
	} {
		if got := rowName(&c.j); got != c.want {
			t.Errorf("%+v: %q, want %q", c.j.Title, got, c.want)
		}
	}
}

// Stop in the tray's menu: it says how far what it told about got, and Resume goes on from there.
// That a new download has begun, or that row is off the list, puts an end to it.
func TestTrayStopResume(t *testing.T) {
	freshGo(t)
	first := &Job{ID: 1, Status: "running", Title: "First", Progress: 60, work: "/music/.tyaga-1234"} // (what's unfinished is there)
	second := &Job{ID: 2, Status: "queued", Title: "Second"}
	theseJobs(t, first, second)
	mu.Lock()
	joinGo(first)
	joinGo(second)
	mu.Unlock()

	got := askPage(t, "/api/tray", `{"text":"stop"}`)
	if got["busy"] != 0.0 || got["stopped"] != 2.0 || got["title"] != "First" || got["progress"] != 60.0 {
		t.Errorf("Stop: %v", got)
	}
	got = askPage(t, "/api/tray", `{"text":"resume"}`)
	if got["busy"] != 2.0 || got["stopped"] != 0.0 || got["title"] != "First" || got["progress"] != 60.0 {
		t.Errorf("Resume: %v", got)
	}
	if all := got["all"].(float64); math.Abs(all-30) > 0.01 {
		t.Errorf("Resume: all of it %.1f%%, want 30%%: one of the two is at 60%%", all)
	}

	stopQueue()
	mu.Lock()
	third := &Job{ID: 3, Status: "queued", Title: "Third"}
	jobs = append(jobs, third)
	joinGo(third)
	mu.Unlock()
	if s := trayStatus(); s.Title != "Third" || s.Busy != 1 || s.Stopped != 2 {
		t.Errorf("a new download: %+v", s)
	}
	mu.Lock()
	third.Status = "done"
	mu.Unlock()
	if s := trayStatus(); s.Title != "" || s.Stopped != 2 {
		t.Errorf("the new one is done; the tray goes back to what was stopped before it: %+v", s)
	}
	mu.Lock()
	jobs, goNow = []*Job{second}, second.goNo // the first one off the list
	mu.Unlock()
	if s := trayStatus(); s.Title != "" || s.Stopped != 1 {
		t.Errorf("it tells about a row that isn't there: %+v", s)
	}
}

// The tray's "cancel" is no more; the menu's other words are for the window.
func TestTrayWordsForTheWindow(t *testing.T) {
	for _, what := range []string{"cancel", "open", ""} {
		if got, ok := trayCommon(what); ok {
			t.Errorf("%q: %+v", what, got)
		}
	}
}
