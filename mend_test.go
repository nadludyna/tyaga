package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A download that failed because of the tools goes again by itself once they're put right.

const (
	// yt-dlp's own words (2026.12.12).
	saysChanged  = `echo "ERROR: [youtube] dQw4w9WgXcQ: Unable to extract yt initial data; please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= , filling out the appropriate issue template. Confirm you are on the latest version using  yt-dlp -U" >&2; exit 1`
	saysNoFfmpeg = `echo "ERROR: Postprocessing: ffprobe and ffmpeg not found. Please install or provide the path using --ffmpeg-location" >&2; exit 1`
	itWorks      = `echo ok > "$home/Song.mp4"; say "FILE|$home/Song.mp4"`
)

// mendSandbox is the queue with ТЯГА's own tools in place, its yt-dlp being this script (standIn), and
// what fetches the ones that go (setupTools). publish releases another yt-dlp.
func mendSandbox(t *testing.T, script string) (g *fakeGitHub, publish func(script string)) {
	standIn(t, script)
	stand, _ := os.ReadFile(tools.ytdlp)
	g = setupSandbox(t)
	publish = func(other string) { g.releaseYtdlp(strings.Replace(string(stand), script, other, 1)) }
	publish(script)
	if err := getTools(); err != nil {
		t.Fatal(err)
	}
	ytdlpAskedAt.Store(0) // (that was long ago)
	stop, ended := make(chan bool), make(chan bool)
	go func() {
		defer close(ended)
		for {
			select {
			case <-setupAgain:
				getTools()
				pump()
			case <-stop:
				return
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-ended })
	return g, publish
}

// runsSoFar: how often this yt-dlp was run for a link.
func runsSoFar() int {
	b, _ := os.ReadFile(ytdlpNow() + ".runs")
	return strings.Count(string(b), "\n")
}

const aVideo = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"

// ffprobe disappears in the middle of a download: it's fetched again, and so is the video. Once: a
// row whose yt-dlp doesn't find ffmpeg for another reason fails, until its Retry.
func TestMendFfmpeg(t *testing.T) {
	where := `for a; do [ "$was" = --ffmpeg-location ] && ff=$a; was=$a; done; `
	g, _ := mendSandbox(t, where+`[ $n -gt 1 ] || rm "$ff/ffprobe"; [ -x "$ff/ffprobe" ] || { `+saysNoFfmpeg+`; }; `+itWorks)
	j := add(aVideo)[0]
	until(t, "done", is(j, "done"))
	if runs, got := runsSoFar(), g.asked(ffmpegPath()); runs != 2 || got != 2 {
		t.Errorf("%d runs, ffmpeg downloaded %d times; want 2 and 2", runs, got)
	}
}

func TestMendOnce(t *testing.T) {
	g, _ := mendSandbox(t, saysNoFfmpeg)
	j := add(aVideo)[0]
	for _, runs := range []int{2, 4} {
		until(t, "failed", is(j, "error"))
		if n := runsSoFar(); n != runs || !strings.Contains(j.ErrorRaw, "ffprobe and ffmpeg not found") {
			t.Errorf("%d runs, want %d; %q", n, runs, j.ErrorRaw)
		}
		retryJob(j.ID)
	}
	if n := g.asked(ffmpegPath()); n != 1 {
		t.Errorf("ffmpeg is there and works, and was downloaded %d times", n)
	}
}

// YouTube has changed something and there's a newer yt-dlp: the row says that it's being updated,
// and downloads with the new one.
func TestMendChanged(t *testing.T) {
	g, publish := mendSandbox(t, saysChanged)
	publish(itWorks)
	arrived, open := gate(t)
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == ytdlpPath() {
			<-arrived
		}
		return false
	})
	j := add(aVideo)[0]
	until(t, "the step", func() bool {
		return len(j.Log) > 0 && j.Log[len(j.Log)-1] == "YouTube changed something. Updating and trying again"
	})
	mu.Lock()
	if j.Status != "running" || j.Error != "" || j.ErrorRaw != "" {
		t.Errorf("meanwhile the row is %s with %q (%q)", j.Status, j.Error, j.ErrorRaw)
	}
	mu.Unlock()
	open()
	until(t, "done", is(j, "done"))
	if n := runsSoFar(); n != 1 {
		t.Errorf("%d runs of the new one", n)
	}
}

// The third time YouTube refuses, a newer yt-dlp may be what's missing.
func TestMendRefused(t *testing.T) {
	saved := refusedWaits
	refusedWaits = []time.Duration{10 * time.Millisecond, 10 * time.Millisecond}
	t.Cleanup(func() { refusedWaits = saved })
	_, publish := mendSandbox(t, refusal)
	j := add(aVideo)[0]
	until(t, "given up", is(j, "error"))
	if n := runsSoFar(); n != 3 || j.Error != saidGaveUp || !strings.Contains(j.ErrorRaw, "HTTP Error 403") {
		t.Errorf("with nothing newer: %d runs, %q (%q)", n, j.Error, j.ErrorRaw)
	}
	publish(itWorks)
	ytdlpAskedAt.Store(time.Now().Add(-2 * time.Minute).Unix())
	retryJob(j.ID)
	until(t, "done", is(j, "done"))
}

// YouTube changes something, and all that run fail together: one asks GitHub, the others wait for
// it, and they all go again. Those that fail a moment later with nothing newer to be had don't ask
// once more: where GitHub doesn't answer, each row of a long list would take that much longer.
func TestMendTogether(t *testing.T) {
	links := []string{aVideo, "https://www.youtube.com/watch?v=aaaaaaaaaaa", "https://www.youtube.com/watch?v=bbbbbbbbbbb", "https://www.youtube.com/watch?v=ccccccccccc"}
	sums := "/yt-dlp/SHA2-256SUMS"

	g, publish := mendSandbox(t, saysChanged)
	publish(strings.ReplaceAll(itWorks, "Song", "$$")) // (a name for each)
	arrived, open := gate(t)
	coming := make(chan bool, 9)
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == ytdlpPath() {
			coming <- true
			<-arrived
		}
		return false
	})
	asked := g.asked(sums)
	js := add(links[0])
	<-coming
	js = append(js, add(links[1:]...)...) // these fail while the newer one is still on its way
	for _, j := range js {
		until(t, "waiting", func() bool { return len(j.Log) > 0 && strings.Contains(j.Log[len(j.Log)-1], "Updating") })
	}
	open()
	for _, j := range js {
		until(t, "done", is(j, "done"))
	}
	if n, got := g.asked(sums)-asked, g.asked(ytdlpPath())-1; n != 1 || got != 1 {
		t.Errorf("four rows: GitHub was asked %d times, yt-dlp downloaded %d times", n, got)
	}

	publish(saysChanged + " # newer")
	ytdlpAskedAt.Store(0)
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		http.Error(w, "no", http.StatusBadGateway)
		return true
	})
	asked = g.asked(sums)
	mu.Lock()
	for i, u := range links {
		js[i] = &Job{ID: 100 + i, URL: u, Status: "running", ran: toolsNow(), ErrorRaw: "ERROR: [youtube] x: No video formats found!", mark: "m"}
		jobs = append(jobs, js[i])
	}
	first := js[0].mend("Something")
	mu.Unlock()
	until(t, "failed", is(js[0], "error"))
	mu.Lock()
	for _, j := range js[1:] {
		if j.mend("Something") {
			t.Error("the next one asks again")
		}
	}
	mu.Unlock()
	if n := g.asked(sums) - asked; !first || n != 1 || js[0].Error != "Something" {
		t.Errorf("GitHub is closed: asked %d times, the first says %q", n, js[0].Error)
	}
}

// What isn't the tools' doing, or can't be mended, fails as before.
func TestNotMended(t *testing.T) {
	for _, c := range []struct {
		name, script, link string
		newer, closed      bool
		asks               bool // GitHub is asked for a newer yt-dlp
		runs               int
	}{
		{"nothing newer", saysChanged, aVideo, false, false, true, 1},
		{"GitHub is closed", saysChanged, aVideo, true, true, true, 1},
		{"the newer one can't either", saysChanged, aVideo, true, false, true, 1}, // (one run of each)
		{"a private video", `echo "ERROR: [youtube] dQw4w9WgXcQ: Private video. Sign in if you've been granted access to this video" >&2; exit 1`, aVideo, true, false, false, 1},
		{"another site", saysChanged, "https://example.com/video", true, false, false, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, publish := mendSandbox(t, c.script)
			if c.newer {
				publish(c.script + " # newer")
			}
			if c.closed {
				g.answer(func(w http.ResponseWriter, r *http.Request) bool { panic(http.ErrAbortHandler) })
			}
			asked := g.asked("/yt-dlp/SHA2-256SUMS")
			j := add(c.link)[0]
			until(t, "failed", is(j, "error"))
			if want := j.why(j.ErrorRaw); j.Error != want || !strings.HasPrefix(j.ErrorRaw, "ERROR: ") {
				t.Errorf("it says %q (%q), want %q", j.Error, j.ErrorRaw, want)
			}
			if asks := g.asked("/yt-dlp/SHA2-256SUMS") > asked; asks != c.asks {
				t.Errorf("GitHub was asked for a newer yt-dlp: %v", asks)
			}
			if n := runsSoFar(); n != c.runs {
				t.Errorf("%d runs, want %d", n, c.runs)
			}
		})
	}
}

// Stopped while a newer yt-dlp is on its way, it stays stopped. Its Retry runs with the new one.
func TestMendStopped(t *testing.T) {
	g, publish := mendSandbox(t, saysChanged)
	publish(itWorks)
	arrived, open := gate(t)
	g.answer(func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == ytdlpPath() {
			<-arrived
		}
		return false
	})
	before := ytdlpStamp(ytdlpNow())
	j := add(aVideo)[0]
	until(t, "updating", func() bool { return len(j.Log) > 0 && strings.Contains(j.Log[len(j.Log)-1], "Updating") })
	cancelJob(j.ID)
	open()
	soon(t, "the newer yt-dlp", func() bool { return ytdlpStamp(ytdlpNow()) != before })
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if j.Status != "cancelled" || !j.Stopped {
		t.Errorf("stopped, and it's %s", j.Status)
	}
	mu.Unlock()
	retryJob(j.ID)
	until(t, "done", is(j, "done"))
}

// Stopped and resumed while a newer yt-dlp is on its way, a row with picked videos looks them up first.
// That it didn't get a newer one is the last run's trouble, not this one's.
func TestMendResumed(t *testing.T) {
	standIn(t, "")
	j := &Job{ID: 1, Status: "running", mark: "~a~", mended: true, Files: []string{}}
	mu.Lock()
	jobs = append(jobs, j)
	mu.Unlock()
	cancelJob(1)
	mu.Lock()
	requeue(j)
	j.Status, j.asking = "running", true // (pump, getReady)
	tools.ok = false
	mu.Unlock()
	j.renew(saidRefused, "raw", "~a~", toolsNow())
	mu.Lock()
	defer mu.Unlock()
	if j.Status != "running" {
		t.Errorf("resumed, and it's %s: %q", j.Status, j.Error)
	}
	j.asking = false
}

// The first download of a first start can run before Deno has come, and fail for want of it. Then
// it goes again with it: no newer yt-dlp is needed.
func TestMendDeno(t *testing.T) {
	g, _ := mendSandbox(t, `case "$*" in *--js-runtimes*) `+itWorks+`; exit ;; esac; sleep 0.2; `+saysChanged)
	j := add(aVideo)[0]
	until(t, "running", func() bool { return len(procs) > 0 })
	tools.put(&tools.deno, "/somewhere/deno")
	until(t, "done", is(j, "done"))
	if n := g.asked(ytdlpPath()); n != 1 || runsSoFar() != 2 {
		t.Errorf("%d runs, yt-dlp was downloaded %d times", runsSoFar(), n)
	}
}

// A part of yt-dlp has gone, so it falls over: it's fetched again.
func TestMendYtdlp(t *testing.T) {
	g, _ := mendSandbox(t, `cat "${0%/*}/_internal/part" >/dev/null || { echo "ModuleNotFoundError: No module named 'websockets'" >&2; exit 1; }; `+itWorks)
	os.Remove(filepath.Join(ytdlpDir(), "_internal", "part"))
	j := add(aVideo)[0]
	until(t, "done", is(j, "done"))
	if n := g.asked(ytdlpPath()); n != 2 {
		t.Errorf("yt-dlp was downloaded %d times", n)
	}
}

// The words of yt-dlp that say it's the tools' doing, and ones that don't.
func TestMendWords(t *testing.T) {
	for _, s := range []string{
		"ERROR: Postprocessing: ffprobe and ffmpeg not found. Please install or provide the path using --ffmpeg-location",
		"ERROR: Postprocessing: ffmpeg not found. Please install or provide the path using --ffmpeg-location",
		"ERROR: You have requested merging of multiple formats but ffmpeg is not installed. Aborting due to --abort-on-error",
		"ERROR: m3u8 download detected but ffmpeg could not be found. Please install",
	} {
		if !noFfmpegRe.MatchString(s) {
			t.Errorf("not about ffmpeg: %s", s)
		}
	}
	for _, s := range []string{
		"ERROR: [youtube] dQw4w9WgXcQ: Unable to extract yt initial data; please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= , filling out the appropriate issue template.",
		"ERROR: [youtube] dQw4w9WgXcQ: An extractor error has occurred. (caused by KeyError('title')); please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= ,",
		"ERROR: [youtube] dQw4w9WgXcQ: Requested format is not available. Use --list-formats for a list of available formats",
		"ERROR: [youtube] dQw4w9WgXcQ: No video formats found!; please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= ,",
		"ERROR: [youtube] dQw4w9WgXcQ: Failed to extract any player response",
		"ERROR: [youtube] dQw4w9WgXcQ: Signature extraction failed: Some formats may be missing",
		"ERROR: [youtube] dQw4w9WgXcQ: The following content is not available on this app. Watch on the latest version of YouTube.",
		"ERROR: [youtube] dQw4w9WgXcQ: The page needs to be reloaded.",
		"ERROR: [youtube] dQw4w9WgXcQ: Unable to download API page: HTTP Error 400: Bad Request (caused by <HTTPError 400: Bad Request>)",
	} {
		if !changedRe.MatchString(s) {
			t.Errorf("not a change of YouTube's: %s", s)
		}
	}
	for _, s := range []string{
		"ERROR: [youtube] dQw4w9WgXcQ: Private video. Sign in if you've been granted access to this video",
		"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video is not available",
		"ERROR: unable to download video data: HTTP Error 403: Forbidden",
		"ERROR: Postprocessing: Conversion failed!",
		"ERROR: [youtube] dQw4w9WgXcQ: Unable to download API page: <urlopen error timed out> (caused by TransportError)",
		"ERROR: [youtube] dQw4w9WgXcQ: All player responses are invalid. Your IP is likely being blocked by Youtube",
	} {
		if noFfmpegRe.MatchString(s) || changedRe.MatchString(s) {
			t.Errorf("that isn't the tools' doing: %s", s)
		}
	}
}
