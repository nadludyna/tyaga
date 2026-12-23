package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

// watch is a video's link.
func watch(id string) string { return "https://www.youtube.com/watch?v=" + id }

// Stop all stops what runs and what waits, the row that waits after YouTube's refusal too. Each
// stays in the list as stopped, and Resume all starts them again in the list's order. The row
// whose own ✕ took it out of the queue isn't touched, nor is what's done.
func TestStopAll(t *testing.T) {
	_, runs := standIn(t, `
case "$link" in
*done) touch "$home/Done.mp4"; say "FILE|$home/Done.mp4"; exit ;;
*fails) echo "ERROR: unable to write data: [Errno 28] No space left on device" >&2; exit 1 ;;
*refused) [ $n -gt 1 ] || { `+refusal+`; } ;;
esac
say "PROG|400|1000|NA|1|1|NA|NA"
while [ ! -e "$0.go" ]; do sleep 0.02; done
touch "$work/a.part"; mv "$work/a.part" "$home/${link##*=}.mp4"; say "FILE|$home/${link##*=}.mp4"
`)
	js := add(watch("done"), watch("fails"), watch("refused"), watch("a"), watch("b"), watch("c"), watch("d"))
	done, fails, refused, a, b, c, d := js[0], js[1], js[2], js[3], js[4], js[5], js[6]
	until(t, "two running, one refused, two waiting", func() bool {
		return done.Status == "done" && fails.Status == "error" && refused.Again == 2 && at36(a)() && at36(b)() && c.Status == "queued"
	})
	cancelJob(d.ID)

	if got := askPage(t, "/api/stopall", "{}"); got["n"] != 4.0 {
		t.Errorf("Stop all: %v, want 4: two running, one refused, one waiting", got)
	}
	mu.Lock()
	for _, j := range []*Job{refused, a, b, c} {
		if j.Status != "cancelled" || !j.Stopped || j.Again != 0 {
			t.Errorf("%s: %s, stopped %v, attempt %d", j.URL, j.Status, j.Stopped, j.Again)
		}
	}
	if d.Stopped || done.Status != "done" || fails.Status != "error" {
		t.Errorf("the others: stopped %v, %s, %s", d.Stopped, done.Status, fails.Status)
	}
	mu.Unlock()
	until(t, "their runs ended", func() bool { return len(procs) == 0 })
	time.Sleep(400 * time.Millisecond) // the refused one's time (0.3 s) comes
	if n := len(runs()); n != 5 {
		t.Errorf("%d runs, want 5: something started by itself after Stop all", n)
	}
	if got := askPage(t, "/api/stopall", "{}"); got["n"] != 0.0 {
		t.Errorf("Stop all with nothing going on: %v", got)
	}

	if got := askPage(t, "/api/retryall", "{}"); got["n"] != 5.0 {
		t.Errorf("Resume all: %v, want 5: the four stopped ones and the failed one", got)
	}
	until(t, "the first ones run, the others wait", func() bool {
		return len(runs()) == 8 && at36(refused)() && refused.Status == "running" && a.Status == "running" && b.Status == "queued" && c.Status == "queued"
	})
	os.WriteFile(tools.ytdlp+".go", nil, 0o644)
	until(t, "all done", func() bool { return b.Status == "done" && c.Status == "done" && len(procs) == 0 })
	mu.Lock()
	defer mu.Unlock()
	if refused.Status != "done" || a.Status != "done" || fails.Status != "error" || d.Status != "cancelled" {
		t.Errorf("at the end: %s, %s; the one that fails again: %s; the one off the queue: %s", refused.Status, a.Status, fails.Status, d.Status)
	}
}

// Everything stopped at once is in the list again after Quit, what hadn't started too: Stop all,
// then Quit loses nothing. What its own ✕ stopped doesn't come back, as before.
func TestStopAllThenQuit(t *testing.T) {
	standIn(t, halfway)
	js := add(watch("a"), watch("b"), watch("c"), watch("d"))
	until(t, "two halfway", func() bool { return at36(js[0])() && at36(js[1])() })
	cancelJob(js[0].ID)
	until(t, "the third one too", at36(js[2]))
	stopQueue()
	stopAll()
	until(t, "all ended", func() bool { return len(procs) == 0 })

	mu.Lock()
	jobs, quitting = nil, false // the next start
	mu.Unlock()
	loadQueue()
	mu.Lock()
	defer mu.Unlock()
	if len(jobs) != 3 || jobs[0].URL != js[1].URL || jobs[1].URL != js[2].URL || jobs[2].URL != js[3].URL {
		t.Fatalf("back in the list: %+v", jobs)
	}
	for i, want := range []float64{36, 36, 0} {
		if j := jobs[i]; !j.Stopped || j.Progress != want {
			t.Errorf("%s: stopped %v, %.0f%%, want %.0f%%", j.URL, j.Stopped, j.Progress, want)
		}
	}
}

// Stop all, Resume all, Stop all while the first stopped run is still ending (its output stays
// open for a second): the last one counts, and it can be resumed after that too.
func TestStopAllWhileEnding(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("no setsid")
	}
	_, runs := standIn(t, `
if [ $n = 1 ]; then say "PROG|400|1000|NA|1|1|NA|NA"; setsid sleep 1 & sleep 30; fi
touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"
`)
	j := add(watch("a"))[0]
	until(t, "some of it", at36(j))
	stopQueue()
	if n := resumeQueue(false); n != 1 {
		t.Errorf("%d resumed, want 1", n)
	}
	mu.Lock()
	if j.Status != "queued" || procs[j] == nil {
		t.Errorf("right after Resume: %s, still ending %v", j.Status, procs[j] != nil)
	}
	mu.Unlock()
	if n := stopQueue(); n != 1 {
		t.Errorf("%d stopped, want 1: the one that waits for its own end", n)
	}
	until(t, "ended", func() bool { return len(procs) == 0 })
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if j.Status != "cancelled" || !j.Stopped || len(runs()) != 1 {
		t.Errorf("after the last Stop: %s, stopped %v, %d runs", j.Status, j.Stopped, len(runs()))
	}
	mu.Unlock()
	resumeQueue(false)
	until(t, "done", is(j, "done"))
}

// Stop all while the picked videos of a playlist are being looked for, before it starts: it
// doesn't start when they're found, and Resume all looks for them anew.
func TestStopAllLookingUp(t *testing.T) {
	_, runs := standIn(t, `touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"`)
	run, _ := os.ReadFile(tools.ytdlp)
	os.WriteFile(tools.ytdlp, []byte(`#!/bin/sh
case " $* " in *" -J "*)
	echo look >> "$0.looks"
	while [ ! -e "$0.go" ]; do sleep 0.02; done
	echo '{"title": "My list", "entries": [{"id": "new"}, {"id": "one"}]}'; exit ;;
esac
`+string(run)), 0o755)
	looks := func() int { b, _ := os.ReadFile(tools.ytdlp + ".looks"); return len(b) / len("look\n") }
	addJobs([]string{"https://www.youtube.com/playlist?list=PLx"}, Options{Mode: "video", Playlist: true, Items: "1", Picked: []string{"one"}})
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	until(t, "being looked up", func() bool { return looks() == 1 })
	if n := stopQueue(); n != 1 {
		t.Errorf("%d stopped, want 1", n)
	}
	os.WriteFile(tools.ytdlp+".go", nil, 0o644)
	until(t, "looked up", func() bool { return !j.asking })
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if j.Status != "cancelled" || !j.Stopped || len(runs()) != 0 {
		t.Errorf("after it was found: %s, stopped %v, %d runs", j.Status, j.Stopped, len(runs()))
	}
	mu.Unlock()
	resumeQueue(false)
	until(t, "done", is(j, "done"))
	if looks() != 2 || j.Items != "2" {
		t.Errorf("looked up %d times, items %s; want it looked up anew, and the video in its second place", looks(), j.Items)
	}
}
