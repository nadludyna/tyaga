package main

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// looksIn is standIn with a yt-dlp that answers looks (-J) too: look is that part of the script, with
// $link, and with $0.go, a file that lets go the looks that wait for it (openLooks). Its downloads
// go on until they're stopped, except of a link with SHORT in it, which ends at once.
func looksIn(t *testing.T, look string) (looked, started func() []string, openLooks func()) {
	standIn(t, `case "$link" in *SHORT*) echo "ERROR: [youtube] x: Private video. Sign in" >&2; exit 1;; esac; sleep 30`)
	t.Setenv("TYAGA_SPONSORBLOCK", "fake") // not asked over the network
	factsMu.Lock()
	savedFacts := factsCache
	factsCache = map[string]Facts{}
	factsMu.Unlock()
	mu.Lock()
	downloads := tools.ytdlp
	exe := downloads + "-J"
	tools.ytdlp = exe
	mu.Unlock()
	os.WriteFile(exe, []byte(`#!/bin/sh
what=started
for link; do [ "$link" = -J ] && what=looked; done
printf '%s\n' "$link $*" >> "$0.$what"
[ $what = looked ] || exec '`+downloads+`' "$@"
wait() { while [ ! -e "$0.go" ]; do sleep 0.02; done; }
`+look), 0o755)
	openLooks = func() { os.WriteFile(exe+".go", nil, 0o644) }
	t.Cleanup(func() {
		openLooks()
		until(t, "no looks under way", func() bool { factsMu.Lock(); defer factsMu.Unlock(); return len(looks) == 0 })
		factsMu.Lock()
		factsCache = savedFacts
		factsMu.Unlock()
	})
	lines := func(what string) func() []string {
		return func() []string {
			b, _ := os.ReadFile(exe + "." + what)
			return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")[:strings.Count(string(b), "\n")]
		}
	}
	return lines("looked"), lines("started"), openLooks
}

// video is what yt-dlp says about one: its category and how many chapters it has.
func video(category string, chapters int) string {
	c := strings.TrimSuffix(strings.Repeat(`{"title":"A part","start_time":0,"end_time":60},`, chapters), ",")
	return fmt.Sprintf(`echo '{"id":"x","title":"Its title","channel":"Its author","duration":600,"thumbnail":"https://i.ytimg.com/vi/x/hq.jpg","categories":["%s"],"chapters":[%s]}'`, category, c)
}

// addAuto puts a link into the queue the way the page does when it doesn't know yet what it is.
func addAuto(link string, o Options) *Job {
	o.Auto = true
	addJobs([]string{link}, o)
	mu.Lock()
	defer mu.Unlock()
	return jobs[len(jobs)-1]
}

// Download pressed before the look at the link has ended: the row takes by itself what the page would
// have offered. Only an album has anything to take, so nothing else waits for the look.
func TestAuto(t *testing.T) {
	audio := Options{Mode: "audio", Format: "mp3"}
	with := func(o Options, set func(*Options)) Options { set(&o); return o }
	const link = "https://www.youtube.com/watch?v=SHORTxxxxxx"
	for _, c := range []struct {
		name, look, link string
		o                Options
		looks            int
		split            bool
	}{
		{"an album", video("Music", 3), link, audio, 1, true},
		{"music in two parts", video("Music", 2), link, audio, 1, false},
		{"a lecture with chapters", video("Education", 12), link, audio, 1, false},
		{"a look that fails", `echo "ERROR: [youtube] x: Something new" >&2; exit 1`, link, audio, 1, false},
		{"a video", video("Music", 3), link, Options{Mode: "video"}, 0, false},
		{"a fragment", video("Music", 3), link, with(audio, func(o *Options) { o.From = "1:00" }), 0, false},
		{"split already", video("Music", 3), link, with(audio, func(o *Options) { o.Split = true }), 0, true},
		{"a playlist", video("Music", 3), link + "&list=PLx", with(audio, func(o *Options) { o.Playlist = true }), 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			looked, started, _ := looksIn(t, c.look)
			j := addAuto(c.link, c.o)
			until(t, "its run is over", func() bool { return j.Status == "error" && len(procs) == 0 })
			mu.Lock()
			defer mu.Unlock()
			if j.Split != c.split || j.Auto || len(looked()) != c.looks {
				t.Errorf("split %v (want %v), auto %v, looked at %d times (want %d)", j.Split, c.split, j.Auto, len(looked()), c.looks)
			}
			if runs := started(); len(runs) != 1 || strings.Contains(runs[0], "--split-chapters") != c.split {
				t.Errorf("%d runs, not what was asked for: %q", len(runs), runs)
			}
			if c.looks > 0 && !strings.Contains(c.look, "ERROR") && (j.Title != "Its title" || j.Channel != "Its author" || !strings.Contains(j.Thumb, "/vi/x/")) {
				t.Errorf("on the row: %q, %q, %q", j.Title, j.Channel, j.Thumb)
			}
		})
	}
}

// The page's own look is still going: it's waited for, not started twice. The row says "Getting
// ready": it's running, with nothing in its log.
func TestAutoJoinsLook(t *testing.T) {
	looked, started, open := looksIn(t, "wait; "+video("Music", 3))
	const link = "https://www.youtube.com/watch?v=SHORTxxxxxx"
	page := make(chan Facts)
	go func() { page <- inspect(link) }()
	until(t, "the page's look has begun", func() bool { return len(looked()) == 1 })
	j := addAuto(link, Options{Mode: "audio"})
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	if j.Status != "running" || len(j.Log) > 0 || len(started()) > 0 {
		t.Errorf("while it's looked at: %s, %q, %d runs", j.Status, j.Log, len(started()))
	}
	mu.Unlock()
	open()
	if f := <-page; f.Title != "Its title" {
		t.Errorf("the page got %+v", f)
	}
	until(t, "it's downloaded", func() bool { return len(started()) == 1 })
	mu.Lock()
	defer mu.Unlock()
	if !j.Split || len(looked()) != 1 {
		t.Errorf("split %v, looked at %d times", j.Split, len(looked()))
	}
}

// A look that takes too long isn't waited for: the download goes as asked.
func TestAutoGivesUp(t *testing.T) {
	saved := autoWait
	autoWait = 100 * time.Millisecond
	defer func() { autoWait = saved }()
	_, started, _ := looksIn(t, "wait; "+video("Music", 3))
	j := addAuto("https://www.youtube.com/watch?v=aaaaaaaaaaa", Options{Mode: "audio"})
	until(t, "it started", func() bool { return len(started()) == 1 })
	mu.Lock()
	defer mu.Unlock()
	if j.Status != "running" || j.Split || j.Auto {
		t.Errorf("%s, split %v, auto %v", j.Status, j.Split, j.Auto)
	}
}

// The look says why there's nothing to download: so does the row, and yt-dlp isn't started for it.
// Retry finds everything out anew.
func TestAutoStops(t *testing.T) {
	looked, started, open := looksIn(t, `[ -e "$0.go" ] && { `+video("Music", 3)+`; exit; }
echo "ERROR: [youtube] SHORTxxxxxx: Private video. Sign in if you've been granted access to this video." >&2; exit 1`)
	j := addAuto("https://www.youtube.com/watch?v=SHORTxxxxxx", Options{Mode: "audio"})
	until(t, "it says why", func() bool { return j.Status == "error" })
	mu.Lock()
	if j.Error != "This video is private." || len(started()) != 0 {
		t.Errorf("%q, %d runs", j.Error, len(started()))
	}
	mu.Unlock()
	open() // it's public now
	retryJob(j.ID)
	until(t, "it's downloaded", func() bool { return len(started()) == 1 })
	mu.Lock()
	defer mu.Unlock()
	if !j.Split || len(looked()) != 2 {
		t.Errorf("after Retry: split %v, looked at %d times", j.Split, len(looked()))
	}
}

// What waits for its look keeps its place: the other place takes the next row, nothing further down
// gets ahead. Stopped, it gives the place away at once.
func TestAutoKeepsPlace(t *testing.T) {
	saved := autoWait
	autoWait = time.Hour
	defer func() { autoWait = saved }()
	looked, started, open := looksIn(t, "wait; "+video("Music", 3))
	hold := func(on bool) { mu.Lock(); quitting = on; mu.Unlock() } // nothing starts until all are in the list
	hold(true)
	a := addAuto("https://www.youtube.com/watch?v=aaaaaaaaaaa", Options{Mode: "audio"})
	rest := add("https://youtu.be/bbbbbbbbbbb", "https://youtu.be/ccccccccccc", "https://youtu.be/ddddddddddd")
	b, c, d := rest[0], rest[1], rest[2]
	hold(false)
	pump()
	until(t, "the second one started", func() bool { return len(started()) == 1 })
	time.Sleep(100 * time.Millisecond)
	state := func() string {
		mu.Lock()
		defer mu.Unlock()
		return fmt.Sprint(a.Status, " ", b.Status, " ", c.Status, " ", d.Status, " ", len(started()))
	}
	if got := state(); got != "running running queued queued 1" {
		t.Errorf("while the first is looked at: %s", got)
	}

	cancelJob(a.ID)
	until(t, "the third has its place", func() bool { return len(started()) == 2 })
	if got := state(); got != "cancelled running running queued 2" || !a.Stopped {
		t.Errorf("the first stopped: %s", got)
	}
	retryJob(a.ID)
	open() // the answer comes while it's waiting for a place
	until(t, "the look is over", func() bool { return !a.asking })
	if got := state(); got != "queued running running queued 2" {
		t.Errorf("put back: %s", got)
	}
	cancelJob(b.ID)
	until(t, "the first has started", func() bool { return len(started()) == 3 && procs[a] != nil })
	if got := state(); got != "running cancelled running queued 3" || !a.Split || len(looked()) != 1 {
		t.Errorf("a place is free: %s, split %v, looked at %d times", got, a.Split, len(looked()))
	}
}

// Stopped and resumed while its look is still going: that look's answer is taken, once.
func TestAutoStoppedAndResumed(t *testing.T) {
	looked, started, open := looksIn(t, "wait; "+video("Music", 3))
	a := addAuto("https://www.youtube.com/watch?v=aaaaaaaaaaa", Options{Mode: "audio"})
	until(t, "it's looked at", func() bool { return len(looked()) == 1 })
	cancelJob(a.ID)
	retryJob(a.ID)
	open()
	until(t, "it started", func() bool { return len(started()) > 0 })
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if a.Status != "running" || !a.Split || len(looked()) != 1 || len(started()) != 1 {
		t.Errorf("%s, split %v, looked at %d times, started %d times", a.Status, a.Split, len(looked()), len(started()))
	}
}

// ТЯГА closed before it was found out: it still isn't known when the row is back.
func TestAutoIsSaved(t *testing.T) {
	standIn(t, "")
	mu.Lock()
	jobs = []*Job{{ID: 1, URL: "https://youtu.be/aaaaaaaaaaa", Status: "queued", Options: Options{Mode: "audio", Auto: true}}}
	last := ""
	writeQueue(unfinished(), &last)
	jobs = nil
	mu.Unlock()
	loadQueue()
	mu.Lock()
	defer mu.Unlock()
	if len(jobs) != 1 || !jobs[0].Auto {
		t.Errorf("came back as %+v", jobs)
	}
}

// The picked videos of a playlist are found again when its turn comes. The next download doesn't
// wait for that.
func TestPickedAgain(t *testing.T) {
	const list = "https://www.youtube.com/playlist?list=PLx"
	entries := func(ids ...string) string {
		var es []string
		for _, id := range ids {
			es = append(es, `{"id":"`+id+`"}`)
		}
		return `echo '{"id":"PLx","title":"My list","entries":[` + strings.Join(es, ",") + `]}'`
	}
	picked := Options{Mode: "video", Playlist: true, Items: "1,3", Picked: []string{"aaaaaaaaaaa", "ccccccccccc"}}
	for _, c := range []struct{ name, look, items, said string }{
		{"two new ones on top", entries("nnnnnnnnnnn", "mmmmmmmmmmm", "aaaaaaaaaaa", "bbbbbbbbbbb", "ccccccccccc"), "3,5", ""},
		{"none of them there", entries("nnnnnnnnnnn", "bbbbbbbbbbb"), "", "The picked videos are no longer in the playlist."},
		{"not read", "exit 1", "1,3", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, started, open := looksIn(t, "wait; "+c.look)
			addJobs([]string{list}, picked)
			next := add("https://youtu.be/bbbbbbbbbbb")[0]
			until(t, "the next one started", func() bool { return len(started()) == 1 && procs[next] != nil })
			mu.Lock()
			j := jobs[0]
			mu.Unlock()
			open()
			until(t, "it's found out", func() bool { return j.Status == "error" || procs[j] != nil })
			mu.Lock()
			defer mu.Unlock()
			items := ""
			if procs[j] != nil {
				items = value(procs[j].Args, "--playlist-items")
			}
			if items != c.items || j.Error != c.said {
				t.Errorf("items %q, %q; want %q, %q", items, j.Error, c.items, c.said)
			}
		})
	}
}

// Two asking about the same link at once: yt-dlp is run once, both get its answer.
func TestInspectTogether(t *testing.T) {
	looked, _, open := looksIn(t, "wait; "+video("Music", 3))
	got := make(chan Facts)
	for _, link := range []string{"https://youtu.be/aaaaaaaaaaa", "https://youtu.be/aaaaaaaaaaa", "https://youtu.be/bbbbbbbbbbb"} {
		go func() { got <- inspect(link) }()
	}
	until(t, "both links are looked at", func() bool { return len(looked()) == 2 })
	time.Sleep(100 * time.Millisecond)
	open()
	first := <-got
	if second, third := <-got, <-got; !reflect.DeepEqual(first, second) || !reflect.DeepEqual(first, third) || first.Chapters != 3 {
		t.Errorf("%+v\n%+v\n%+v", first, second, third)
	}
	if n := len(looked()); n != 2 {
		t.Errorf("yt-dlp was run %d times for 2 links", n)
	}
}
