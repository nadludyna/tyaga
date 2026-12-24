package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// These tests run whole downloads: the real queue around a yt-dlp that is a few lines of shell.
// What it prints and leaves behind are the real one's (measured, in the state it was killed in).

// standIn makes the script ТЯГА's yt-dlp and gives the test an empty list and folders of its own.
// It returns the downloads folder (videos go to its Видео) and the links yt-dlp was run for so far.
//
// The script has $link; $n, which run for that link this is; $home and $work, where a finished file
// goes and an unfinished one; $skip, the archive's file; $cut, set when the sponsors are to be cut
// out; $merge, set for "one file"; and say, for a service line of ТЯГА's. It doesn't get to run
// without the two folders: its paths would begin at the root of the disk.
func standIn(t *testing.T, script string) (home string, runs func() []string) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in yt-dlp is a shell script")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "yt-dlp")
	os.WriteFile(exe, []byte(`#!/bin/sh
work= home= skip= cut= merge= last=
for a; do
	case "$last" in
	-P) case "$a" in temp:*) work=${a#temp:} ;; *) home=$a ;; esac ;;
	--download-archive) skip=$a ;;
	--sponsorblock-remove) cut=yes ;;
	esac
	case "$a" in
	before_dl:*POS*) mark=${a#before_dl:}; mark=${mark%%POS*} ;;
	after_move:*TRACK*) merge=yes ;;
	esac
	last=$a
done
link=$last
[ -d "$home" ] || { echo "ERROR: no downloads folder" >&2; exit 1; }
[ -d "$work" ] || [ -n "$IN_PLACE" ] || { echo "ERROR: no working folder" >&2; exit 1; }
printf '%s\n' "$link" >> "$0.runs"
n=$(grep -cxF -- "$link" "$0.runs")
say() { printf '%s\n' "$mark$1"; }
`+script), 0o755)

	mu.Lock()
	savedJobs, savedID, savedGo, savedCleared, savedDropped, savedProcs := jobs, nextID, goNow, cleared, dropped, procs
	savedOut, savedPicked, savedUndo, savedQuitting := outDir, outPicked, undoFor, quitting
	savedData, savedCookies := dataDir, cookiesFile
	savedArch, savedLoaded := arch, archLoaded
	savedTools := [3]string{tools.ytdlp, tools.ffmpeg, tools.deno}
	savedOK := tools.ok
	jobs, nextID, goNow, cleared, dropped, procs = []*Job{}, 1, 0, nil, map[string]bool{}, map[*Job]*exec.Cmd{}
	outDir, outPicked, quitting = filepath.Join(dir, "out"), true, false
	dataDir = filepath.Join(dir, "data")
	os.MkdirAll(dataDir, 0o755)
	os.MkdirAll(outDir, 0o755) // (ТЯГА doesn't make a folder that was picked: makeDir)
	cookiesFile = filepath.Join(dataDir, "youtube-cookies.txt")
	arch, archLoaded = nil, false
	tools.ytdlp, tools.ffmpeg, tools.deno, tools.ok = exe, "", "", true
	mu.Unlock()
	t.Setenv("FAKE_YTDLP", "1") // the waits after a refusal are 10 times shorter: 0.3 s and 1 s

	t.Cleanup(func() {
		mu.Lock()
		ids := []int{}
		for _, j := range jobs {
			ids = append(ids, j.ID)
		}
		mu.Unlock()
		for _, id := range ids {
			cancelJob(id)
		}
		until(t, "all runs ended", func() bool {
			return len(procs) == 0 && !slices.ContainsFunc(jobs, func(j *Job) bool { return j.asking })
		})
		time.Sleep(50 * time.Millisecond) // the last lines after that (the archive's file)
		mu.Lock()
		jobs, nextID, goNow, cleared, dropped, procs = savedJobs, savedID, savedGo, savedCleared, savedDropped, savedProcs
		outDir, outPicked, undoFor, quitting = savedOut, savedPicked, savedUndo, savedQuitting
		dataDir, cookiesFile = savedData, savedCookies
		arch, archLoaded = savedArch, savedLoaded
		tools.ytdlp, tools.ffmpeg, tools.deno, tools.ok = savedTools[0], savedTools[1], savedTools[2], savedOK
		clearNo++ // no timer of this test's clears any more
		mu.Unlock()
	})
	return filepath.Join(outDir, "Видео"), func() []string {
		b, _ := os.ReadFile(exe + ".runs")
		return strings.Fields(string(b))
	}
}

// until waits until the queue is where it should be. ok is called with mu held.
func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(15 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		mu.Lock()
		done := ok()
		state := ""
		for _, j := range jobs {
			state += fmt.Sprintf("\n  %d %s again=%d stopped=%v %.0f%% %q %q", j.ID, j.Status, j.Again, j.Stopped, j.Progress, j.Error, j.ErrorRaw)
		}
		mu.Unlock()
		if done {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("not reached: %s; the list:%s", what, state)
		}
	}
}

// add puts links into the queue as videos and returns their rows.
func add(links ...string) []*Job {
	addJobs(links, Options{Mode: "video"})
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(jobs[len(jobs)-len(links):])
}

// is: the row's status, for until.
func is(j *Job, status string) func() bool { return func() bool { return j.Status == status } }

// at36: it has 40 % of the picture, which is 90 % of a video.
func at36(j *Job) func() bool { return func() bool { return math.Round(j.Progress) == 36 } }

// files lists what's in the folder, with the working folders' names made the same.
func files(dir string) []string {
	var out []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && p != dir {
			rel, _ := filepath.Rel(dir, p)
			parts := strings.Split(filepath.ToSlash(rel), "/")
			if workRe.MatchString(parts[0]) {
				parts[0] = "WORK"
			}
			out = append(out, strings.Join(parts, "/"))
		}
		return nil
	})
	return out
}

// yt-dlp ends with "all well" after a live stream it left out (--match-filter), an empty playlist
// or YouTube's home page. The row was green and "done", with no file.
func TestNothingToDownload(t *testing.T) {
	home, _ := standIn(t, `
case "$link" in
*live*) echo "[download] 24/7 radio: beats to relax to 2026-12-22 18:31 does not pass filter (!is_live), skipping .." ;;
*empty*) echo "[youtube:tab] Playlist My list: Downloading 0 items" ;;
*there*) grep -q "youtube therethere1" "$skip" && echo "[download] therethere1: has already been recorded in the archive" ;;
esac
`)
	put(t, home, "Song.mp4")
	archiveAdd((&Job{Options: Options{Mode: "video"}, dir: home}).archiveWay(), "youtube therethere1", filepath.Join(home, "Song.mp4"), nil)
	js := add("https://www.youtube.com/watch?v=livelivelive", "https://www.youtube.com/playlist?list=PLempty", "https://www.youtube.com/watch?v=therethere1")
	until(t, "all over", func() bool { return js[2].Status == "done" && js[1].Status == "error" && js[0].Status == "error" })
	mu.Lock()
	defer mu.Unlock()
	if js[0].Error != saidLive || js[1].Error != saidNothing {
		t.Errorf("live: %q, empty: %q", js[0].Error, js[1].Error)
	}
	if !js[2].Already || js[2].Error != "" {
		t.Errorf("a video that was in the folder already: %+v", *js[2])
	}
}

// yt-dlp can also fall over without an ERROR line: what's known is said, and what it was stays for
// "Copy error".
func TestFellOver(t *testing.T) {
	standIn(t, `
case "$link" in
*full*) printf 'Traceback (most recent call last):\n  File "YoutubeDL.py", line 4551, in _write_thumbnails\nOSError: [Errno 28] No space left on device\n' >&2; exit 1 ;;
*) exit 3 ;;
esac
`)
	js := add("https://www.youtube.com/watch?v=fullfullful", "https://www.youtube.com/watch?v=silentsilen")
	until(t, "both failed", func() bool { return js[0].Status == "error" && js[1].Status == "error" })
	mu.Lock()
	defer mu.Unlock()
	if js[0].Error != saidFull || !strings.Contains(js[0].ErrorRaw, "Errno 28") {
		t.Errorf("the disk is full: %q (%q)", js[0].Error, js[0].ErrorRaw)
	}
	if js[1].Error != saidUnknown || js[1].ErrorRaw != "yt-dlp: exit status 3" {
		t.Errorf("not a word: %q (%q)", js[1].Error, js[1].ErrorRaw)
	}
}

// Getting a download ready asks the disk about every file that was downloaded before: seconds, on a
// drive that's asleep. (Here: the archive doesn't answer.) The list and the buttons go on meanwhile.
func TestReadyingHoldsNothing(t *testing.T) {
	_, runs := standIn(t, `touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"`)
	archMu.Lock()
	free := make(chan bool)
	go func() {
		add("https://www.youtube.com/watch?v=aaaaaaaaaaa", "https://www.youtube.com/watch?v=bbbbbbbbbbb")
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		close(free)
	}()
	select {
	case <-free:
	case <-time.After(5 * time.Second):
		archMu.Unlock()
		<-free
		t.Fatal("the list couldn't be asked for while a download was getting ready")
	}
	mu.Lock()
	js := slices.Clone(jobs)
	mu.Unlock()
	if row(js[0]) != "running " || row(js[1]) != "running " {
		t.Errorf("getting ready: %q, %q", row(js[0]), row(js[1]))
	}
	cancelJob(js[0].ID) // it doesn't start then
	archMu.Unlock()
	over(t)
	if js[0].Status != "cancelled" || js[1].Status != "done" || len(runs()) != 1 {
		t.Errorf("then: %q, %q after %d runs", row(js[0]), row(js[1]), len(runs()))
	}
	retryJob(js[0].ID)
	over(t)
	wantRow(t, "resumed", js[0], "done Song (2).mp4")
}

const refusal = `echo "ERROR: unable to download video data: HTTP Error 403: Forbidden" >&2; exit 1`

// yt-dlp itself doesn't start: said plainly, and its empty working folder doesn't stay.
func TestCantStart(t *testing.T) {
	home, _ := standIn(t, "")
	os.Remove(tools.ytdlp)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	over(t)
	mu.Lock()
	defer mu.Unlock()
	if j.Status != "error" || j.Error != saidUnknown || j.ErrorRaw == "" || len(files(home)) != 0 {
		t.Errorf("%s: %q (%q), in the folder %q", j.Status, j.Error, j.ErrorRaw, files(home))
	}
}

// YouTube refuses twice, then lets it through: ТЯГА asks again by itself, in 3 s and then in 10
// (here 0.3 and 1), goes on from what it has, and meanwhile the others in the queue download.
func TestRefusedThenFine(t *testing.T) {
	home, runs := standIn(t, `
case "$link" in *other*) touch "$home/${link##*=}.mp4"; say "FILE|$home/${link##*=}.mp4"; exit ;; esac
date +%s%N >> "$0.times"
if [ $n = 1 ]; then echo half > "$work/Song.f137.mp4.part"; say "PROG|400|1000|NA|1|1|NA|NA"; fi
[ -s "$work/Song.f137.mp4.part" ] || { echo "ERROR: started over" >&2; exit 1; }
if [ $n -lt 3 ]; then `+refusal+`; fi
sleep 0.2
mv "$work/Song.f137.mp4.part" "$home/Song.mp4"; say "FILE|$home/Song.mp4"
`)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "waiting for the 2nd attempt", func() bool { return j.Status == "queued" && j.Again == 2 })
	mu.Lock()
	if !at36(j)() || j.Error != "" {
		t.Errorf("while it waits: %.0f%%, error %q; want the 36%% it had, no error", j.Progress, j.Error)
	}
	mu.Unlock()
	others := add("https://www.youtube.com/watch?v=otherother1", "https://www.youtube.com/watch?v=otherother2")
	until(t, "the others done while it waits", func() bool {
		return others[0].Status == "done" && others[1].Status == "done" && j.Status == "queued"
	})
	until(t, "waiting for the 3rd", func() bool { return j.Status == "queued" && j.Again == 3 })
	until(t, "the 3rd attempt running", func() bool { return j.Status == "running" && j.Again == 3 })
	until(t, "done", is(j, "done"))
	mu.Lock()
	if j.Again != 0 || j.Error != "" || !slices.Equal(j.Files, []string{"Song.mp4"}) {
		t.Errorf("at the end: again %d, error %q, files %v", j.Again, j.Error, j.Files)
	}
	mu.Unlock()
	if n := len(runs()); n != 5 {
		t.Errorf("%d runs of yt-dlp, want 3 for it and 1 for each of the others", n)
	}
	b, _ := os.ReadFile(tools.ytdlp + ".times")
	var at []int64
	for _, s := range strings.Fields(string(b)) {
		var ns int64
		fmt.Sscan(s, &ns)
		at = append(at, ns)
	}
	if len(at) != 3 || time.Duration(at[1]-at[0]) < 300*time.Millisecond || time.Duration(at[2]-at[1]) < time.Second {
		t.Errorf("the attempts came at %v: too early", at)
	}
	until(t, "the working folder deleted", func() bool { return len(procs) == 0 && len(dropped) == 0 })
	if got := files(home); !slices.Equal(got, []string{"Song.mp4", "otherother1.mp4", "otherother2.mp4"}) {
		t.Errorf("in the folder: %q", got)
	}
}

// What isn't tried again by itself: too many requests (that makes it worse), another site, a
// playlist that got some of its videos, and anything after the third refusal. Retry by hand
// starts from the first attempt.
func TestRefusedForGood(t *testing.T) {
	_, runs := standIn(t, `
case "$link" in
*many*) echo "ERROR: [youtube] many: Unable to download API page: HTTP Error 429: Too Many Requests" >&2; exit 1 ;;
*list*) echo "[download] Downloading item 1 of 2"; touch "$home/1.mp4"; say "FILE|$home/1.mp4"; echo "[download] Downloading item 2 of 2" ;;
esac
`+refusal)
	song := "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	js := add(song, "https://www.youtube.com/watch?v=manymanyman", "https://www.youtube.com/playlist?list=PLx", "https://vimeo.com/76979871")
	until(t, "all over", func() bool {
		return !slices.ContainsFunc(js, func(j *Job) bool { return j.Status != "error" && j.Status != "done" })
	})
	mu.Lock()
	for i, want := range []string{saidGaveUp, saidTooMany, "1 video was skipped. " + saidRefused, saidUnknown} {
		if js[i].Error != want || js[i].Again != 0 {
			t.Errorf("%s: %q, again %d; want %q", js[i].URL, js[i].Error, js[i].Again, want)
		}
	}
	mu.Unlock()
	count := func(link string) (n int) {
		for _, l := range runs() {
			if l == link {
				n++
			}
		}
		return n
	}
	if n := count(song); n != 3 {
		t.Errorf("%d attempts, want 3", n)
	}
	if n := len(runs()); n != 6 {
		t.Errorf("%d runs in all, want 3 for the video and 1 for each of the others", n)
	}
	retryJob(js[0].ID)
	until(t, "Retry: the 2nd attempt again", func() bool { return js[0].Again == 2 })
	until(t, "Retry: refused three times again", is(js[0], "error"))
	if n := count(song); n != 6 {
		t.Errorf("%d attempts after Retry, want 3 more", n)
	}
}

// Stopped by hand while it waits for the next attempt: out of the queue, and nothing starts later.
// Retry then doesn't wait for what was left of that time, and has all three attempts again.
func TestStopBetweenAttempts(t *testing.T) {
	_, runs := standIn(t, refusal)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "waiting", func() bool { return j.Again == 2 && j.Status == "queued" })
	mu.Lock()
	if s := unfinished(); len(s) != 1 || s[0].URL != j.URL {
		t.Errorf("Quit now would lose it: %+v", s)
	}
	mu.Unlock()
	cancelJob(j.ID)
	time.Sleep(500 * time.Millisecond)
	mu.Lock()
	if j.Status != "cancelled" || j.Stopped || j.Again != 0 || len(runs()) != 1 { // (nothing came yet: there's nothing to go on from)
		t.Errorf("after it was stopped: %s, stopped %v, again %d, %d runs", j.Status, j.Stopped, j.Again, len(runs()))
	}
	mu.Unlock()
	retryJob(j.ID)
	until(t, "refused twice after Retry", func() bool { return j.Again == 3 && j.Status == "queued" }) // 1 s till the next one
	cancelJob(j.ID)
	retryJob(j.ID)
	mu.Lock()
	if j.Status == "queued" && j.Again == 0 {
		t.Errorf("Retry waits %v more", time.Until(j.notUntil))
	}
	mu.Unlock()
	until(t, "refused for good", is(j, "error"))
	if n := len(runs()); n != 6 {
		t.Errorf("%d runs in all, want 1 + 2 + 3", n)
	}
}

// SponsorBlock doesn't answer. The real yt-dlp says so twice, downloads the video whole and exits
// with 1; one that gives up on the video is run again without cutting. Either way it's done, with
// a note, and the archive doesn't take the file for a cut one. Not even when ТЯГА, on a busy
// computer, reads about the file first: the two come through different pipes.
func TestSponsorBlockSilent(t *testing.T) {
	home, runs := standIn(t, `
down() { echo "ERROR: Preprocessing: Unable to communicate with SponsorBlock API: HTTP Error 500: Internal Server Error" >&2; }
case "$link$cut" in *readlast*) ;; *yes) down; sleep 0.1 ;; esac # (the real one says it seconds before the file)
case "$link$cut" in *givesup*yes) exit 1 ;; esac
sleep 0.1 # (the real one says it seconds before the file)
id=${link##*=}
say "PROG|10|10|NA|1|1|NA|NA"
touch "$home/$id.mp4"; say "GOT|Youtube $id|$home/$id.mp4"; say "FILE|$home/$id.mp4"
[ -z "$cut" ] || { sleep 0.1; down; exit 1; }
`)
	ids := []string{"goesonwhole", "givesupgive", "readlastone"}
	for _, id := range ids {
		addJobs([]string{"https://www.youtube.com/watch?v=" + id}, Options{Mode: "video", Sponsors: true})
	}
	mu.Lock()
	js := slices.Clone(jobs)
	mu.Unlock()
	until(t, "all done", func() bool {
		return !slices.ContainsFunc(js, func(j *Job) bool { return j.Status != "done" }) && len(procs) == 0
	})
	time.Sleep(100 * time.Millisecond) // the archive is written after that
	mu.Lock()
	defer mu.Unlock()
	for i, id := range ids {
		j := js[i]
		if j.Note != saidWhole || j.Error != "" || !j.Sponsors {
			t.Errorf("%s: note %q, error %q, sponsors %v", id, j.Note, j.Error, j.Sponsors)
		}
		cut := (&Job{Options: Options{Mode: "video", Sponsors: true}, dir: home}).archiveWay()
		whole := (&Job{Options: Options{Mode: "video"}, dir: home}).archiveWay()
		archMu.Lock()
		has := func(way string) bool {
			return slices.ContainsFunc(arch, func(a archived) bool { return a.Key == "youtube "+id+"|"+way })
		}
		if has(cut) || !has(whole) {
			t.Errorf("%s in the archive: with the sponsors cut out %v, whole %v; want whole only", id, has(cut), has(whole))
		}
		archMu.Unlock()
	}
	if n := len(runs()); n != 4 {
		t.Errorf("%d runs, want two for the second and one for each of the others", n)
	}
}

// SponsorBlock was silent when the link was looked at. ТЯГА asks it once more before the download, and
// yt-dlp, which would wait for it up to 100 s, only when it has said that there is something to cut.
func TestSponsorBlockAskedBeforeDownload(t *testing.T) {
	standIn(t, `
echo "${link##*=} ${cut:-no}" >> "$0.cuts"
say "PROG|10|10|NA|1|1|NA|NA"
f="$home/${link##*=}.mp4"; touch "$f"; say "GOT|Youtube ${link##*=}|$f"; say "FILE|$f"
`)
	t.Setenv("TYAGA_SPONSORBLOCK", "")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("videoID") {
		case "stillsilent":
			http.Error(w, "down", http.StatusInternalServerError)
		case "nothingther":
			http.NotFound(w, r)
		default:
			io.WriteString(w, `[{"segment":[0,15],"category":"sponsor"}]`)
		}
	}))
	defer srv.Close()
	defer func(was string) { sponsorBlock = was }(sponsorBlock)
	sponsorBlock = srv.URL
	for _, c := range []struct{ id, list, cut, note string }{
		{"stillsilent", "", "no", saidWhole},
		{"nothingther", "", "no", ""},
		{"hassomeads1", "", "yes", ""},
		{"insidealist", "&list=PLaaa", "yes", ""}, // looked at with its playlist, downloaded alone
	} {
		link := "https://www.youtube.com/watch?v=" + c.id
		factsMu.Lock()
		factsCache[link+c.list] = Facts{ID: c.id, Kind: "video", Duration: 200, Ads: -1}
		factsMu.Unlock()
		defer func() { factsMu.Lock(); delete(factsCache, link+c.list); factsMu.Unlock() }()
		addJobs([]string{link}, Options{Mode: "video", Sponsors: true})
		mu.Lock()
		j := jobs[len(jobs)-1]
		mu.Unlock()
		until(t, c.id+" done", func() bool { return j.Status == "done" && len(procs) == 0 })
		mu.Lock()
		note := j.Note
		mu.Unlock()
		runs, _ := os.ReadFile(tools.ytdlp + ".cuts")
		os.Remove(tools.ytdlp + ".cuts")
		if got, want := string(runs), c.id+" "+c.cut+"\n"; got != want || note != c.note {
			t.Errorf("%s: yt-dlp's runs %q, note %q; want %q, %q", c.id, got, note, want, c.note)
		}
	}
}

// A row resumed after a restart knows nothing of the look at its video, so yt-dlp is asked to cut, and the
// file is remembered as a cut one. Asked for again when it's known that there is nothing to cut, it's the
// same file. One with the ads left in is another.
func TestCutOfNothingIsWhole(t *testing.T) {
	home, _ := standIn(t, `
id=${link##*=}
grep -qs "youtube $id" "$skip" && { echo "[download] $id: has already been recorded in the archive"; exit 0; }
say "PROG|10|10|NA|1|1|NA|NA"
touch "$home/$id.mp4"; say "GOT|Youtube $id|$home/$id.mp4"; say "FILE|$home/$id.mp4"
`)
	const link = "https://www.youtube.com/watch?v=nothingther"
	download := func(sponsors bool) (already bool) {
		addJobs([]string{link}, Options{Mode: "video", Sponsors: sponsors})
		mu.Lock()
		j := jobs[len(jobs)-1]
		mu.Unlock()
		until(t, "done", func() bool { return j.Status == "done" && len(procs) == 0 })
		mu.Lock()
		defer mu.Unlock()
		return j.Already
	}
	download(true)
	first, renamed := filepath.Join(home, "nothingther.mp4"), filepath.Join(home, "Renamed.mp4")
	if err := os.Rename(first, renamed); err != nil {
		t.Fatal(err)
	}
	archiveMoved(first, renamed)
	factsMu.Lock()
	factsCache[link] = Facts{ID: "nothingther", Kind: "video", Duration: 200}
	factsMu.Unlock()
	defer func() { factsMu.Lock(); delete(factsCache, link); factsMu.Unlock() }()
	if !download(true) {
		t.Error("with nothing to cut: downloaded again")
	}
	if download(false) {
		t.Error("with the ads left in: taken for the one they were to be cut out of")
	}
}

// The same link once more, when SponsorBlock works again and has nothing to cut: it's the file that's
// there, and that doesn't make the archive take it for a cut one.
func TestWholeStaysWhole(t *testing.T) {
	home, _ := standIn(t, `
[ $n = 2 ] || silent="ERROR: Preprocessing: Unable to communicate with SponsorBlock API: HTTP Error 500: Internal Server Error"
[ -z "$silent" ] || echo "$silent" >&2
sleep 0.1
say "PROG|10|10|NA|1|1|NA|NA"
cp "$0.media" "$home/Song.mp4"; say "GOT|Youtube dQw4w9WgXcQ|$home/Song.mp4"; say "FILE|$home/Song.mp4"
[ -z "$silent" ]
`)
	media(t, tools.ytdlp+".media", "-f", "lavfi", "-i", "testsrc=s=64x64:d=1", "-pix_fmt", "yuv420p", "-f", "mp4")
	keys := func() (keys []string) {
		archMu.Lock()
		defer archMu.Unlock()
		for _, a := range arch {
			keys = append(keys, a.Key)
		}
		return keys
	}
	whole := "youtube dQw4w9WgXcQ|" + home + "|one|video 0 false"
	for i, already := range []bool{false, true} {
		addJobs([]string{"https://www.youtube.com/watch?v=dQw4w9WgXcQ"}, Options{Mode: "video", Sponsors: true})
		mu.Lock()
		j := jobs[i]
		mu.Unlock()
		until(t, "done", func() bool { return j.Status == "done" && len(procs) == 0 })
		time.Sleep(100 * time.Millisecond) // the archive is written after that
		mu.Lock()
		if j.Already != already {
			t.Errorf("download %d: already there %v", i+1, j.Already)
		}
		mu.Unlock()
		if got := keys(); !slices.Equal(got, []string{whole}) {
			t.Errorf("the archive after download %d: %q, want %q", i+1, got, whole)
		}
	}
}

// In a playlist yt-dlp would ask SponsorBlock again for every video, up to 100 s each: it's
// stopped the first time and goes on without asking, past what it has. The videos cut before that
// are remembered as cut, the others as whole.
func TestSponsorBlockSilentPlaylist(t *testing.T) {
	home, runs := standIn(t, `
for i in 1 2 3; do
	if [ -n "$skip" ] && grep -q "youtube vid0000000$i" "$skip"; then echo "[download] vid0000000$i: Song has already been recorded in the archive"; continue; fi
	echo "[download] Downloading item $i of 3"
	if [ -n "$cut" ] && [ $i -ge 2 ]; then
		sleep 0.2 # asking SponsorBlock takes the real one several seconds
		echo "ERROR: Preprocessing: Unable to communicate with SponsorBlock API: HTTP Error 500: Internal Server Error" >&2
		sleep 30 # asking again, or downloading: nobody waits for that
	fi
	say "PROG|10|10|NA|1|1|NA|NA"
	touch "$home/$i.mp4"; say "GOT|Youtube vid0000000$i|$home/$i.mp4"; say "FILE|$home/$i.mp4"
done
`)
	addJobs([]string{"https://www.youtube.com/playlist?list=PLx"}, Options{Mode: "video", Sponsors: true})
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	until(t, "done", func() bool { return j.Status == "done" && len(procs) == 0 })
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if j.Note != saidWhole || j.Error != "" || !slices.Equal(j.Files, []string{"1.mp4", "2.mp4", "3.mp4"}) || j.Already {
		t.Errorf("note %q, error %q, files %q, already %v", j.Note, j.Error, j.Files, j.Already)
	}
	if n := len(runs()); n != 2 {
		t.Errorf("%d runs, want 2", n)
	}
	archMu.Lock()
	defer archMu.Unlock()
	got := map[string]bool{} // the file: was it cut
	for _, a := range arch {
		got[strings.TrimPrefix(a.Path, home+"/")] = strings.HasSuffix(a.Key, sponsorsCut)
	}
	if len(got) != 3 || !got["1.mp4"] || got["2.mp4"] || got["3.mp4"] {
		t.Errorf("cut, as the archive has it: %v; want only 1.mp4", got)
	}
}

// Stopped after SponsorBlock fell silent, a playlist goes on when it answers again: what came whole
// isn't downloaded a second time or taken for a cut one, and the rest is cut.
func TestSponsorBlockIsBack(t *testing.T) {
	home, runs := standIn(t, `
for i in 1 2; do
	if [ -n "$skip" ] && grep -q "youtube vid0000000$i" "$skip"; then echo "[download] vid0000000$i: Song has already been recorded in the archive"; continue; fi
	echo "run $n: $i" >> "$0.asked"
	echo "[download] Downloading item $i of 2"
	if [ $n = 1 ]; then
		echo "ERROR: Preprocessing: Unable to communicate with SponsorBlock API: HTTP Error 500: Internal Server Error" >&2
		sleep 30
	fi
	say "PROG|10|10|NA|1|1|NA|NA"
	[ $n$i = 22 ] && sleep 30
	touch "$home/$i.mp4"; say "GOT|Youtube vid0000000$i|$home/$i.mp4"; say "FILE|$home/$i.mp4"
done
`)
	addJobs([]string{"https://www.youtube.com/playlist?list=PLx"}, Options{Mode: "video", Sponsors: true})
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	until(t, "the first is there, whole; the second is coming", func() bool { return len(runs()) == 2 && j.Pos == 2 && j.lastB > 0 })
	cancelJob(j.ID)
	until(t, "stopped", func() bool { return len(procs) == 0 })
	time.Sleep(100 * time.Millisecond) // the archive is written after that
	retryJob(j.ID)
	until(t, "done", func() bool { return j.Status == "done" && len(procs) == 0 })
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	if j.Note != saidWhole || !slices.Equal(j.Files, []string{"1.mp4", "2.mp4"}) || j.Already {
		t.Errorf("note %q, files %q, already %v", j.Note, j.Files, j.Already)
	}
	mu.Unlock()
	archMu.Lock()
	defer archMu.Unlock()
	got := map[string]bool{} // the file: was it cut
	for _, a := range arch {
		got[strings.TrimPrefix(a.Path, home+"/")] = strings.HasSuffix(a.Key, sponsorsCut)
	}
	if len(got) != 2 || got["1.mp4"] || !got["2.mp4"] {
		t.Errorf("cut, as the archive has it: %v; want only 2.mp4", got)
	}
	if asked, _ := os.ReadFile(tools.ytdlp + ".asked"); string(asked) != "run 1: 1\nrun 2: 1\nrun 2: 2\nrun 3: 2\n" {
		t.Errorf("which videos were asked for:\n%swant the 1st no more once it's there", asked)
	}
}

// A video came with the ads in it, was deleted and is downloaded again when SponsorBlock works: the
// file of the same name is a cut one now, and the row doesn't say otherwise. The same with a playlist
// as one file, which Retry (for a private one) puts in the old one's place.
func TestWholeNoMore(t *testing.T) {
	music, _ := songs3(t)
	videos := filepath.Join(filepath.Dir(music), "Видео")
	songs, _ := os.ReadFile(tools.ytdlp)
	script := strings.Replace(string(songs), "\nid=${link", `
silent() { [ -n "$cut" ] && [ $n = 1 ] && echo "ERROR: Preprocessing: Unable to communicate with SponsorBlock API: HTTP Error 500: Internal Server Error" >&2; }
case "$link" in *watch*)
	silent; sleep 0.1; echo $n > "$home/Song.mp4"; say "GOT|Youtube x|$home/Song.mp4"; say "FILE|$home/Song.mp4"; exit ;;
esac
silent && sleep 30
id=${link`, 1)
	os.WriteFile(tools.ytdlp, []byte(script), 0o755)

	j := run(t, Options{Mode: "video", Sponsors: true}, "https://www.youtube.com/watch?v=x")[0]
	if j.Status != "done" || j.Note != saidWhole {
		t.Errorf("SponsorBlock was silent: %s, the note %q", row(j), j.Note)
	}
	os.Remove(filepath.Join(videos, "Song.mp4"))
	rowFiles(j.ID, -1)
	retryJob(j.ID)
	over(t)
	if j.Status != "done" || j.Note != "" {
		t.Errorf("downloaded again without the ads: %s, the note %q", row(j), j.Note)
	}

	os.WriteFile(tools.ytdlp+".private2", nil, 0o644)
	o := glued
	o.Sponsors = true
	j = run(t, o, list3)[0]
	if j.Status != "done" || j.Note != saidWhole || j.Error == "" {
		t.Errorf("one file: %s, the note %q", row(j), j.Note)
	}
	os.Remove(tools.ytdlp + ".private2")
	retryJob(j.ID)
	over(t)
	if j.Status != "done" || j.Note != "" {
		t.Errorf("one file, joined again without the ads: %s, the note %q", row(j), j.Note)
	}
	wantFiles(t, music, "Band - My list.mp3")
}

// halfway: a download that gets to 40 %, then waits to be stopped; run again it goes on from the
// unfinished file and is done, or fails if that isn't there.
const halfway = `
if [ -e "$work/Song.f137.mp4.part" ]; then
	rm "$work/Song.f137.mp4.part"; echo whole > "$home/Song.mp4"; say "FILE|$home/Song.mp4"; exit
fi
[ $n = 1 ] || { echo "ERROR: started over" >&2; exit 1; }
echo half > "$work/Song.f137.mp4.part"
echo picture > "$work/Song.webp"
say "PROG|400|1000|NA|1|1|NA|NA"
sleep 30
`

// A stopped download can go on: the row says how far it got, and Retry starts from there. Nothing
// of it lies in the person's folder under a name of its own.
func TestStopAndGoOn(t *testing.T) {
	home, _ := standIn(t, halfway)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "40 % of the picture", at36(j))
	cancelJob(j.ID)
	until(t, "stopped", func() bool { return len(procs) == 0 })
	mu.Lock()
	if j.Status != "cancelled" || !j.Stopped || !at36(j)() {
		t.Errorf("stopped: %s, stopped %v, %.0f%%", j.Status, j.Stopped, j.Progress)
	}
	if s := unfinished(); len(s) != 0 {
		t.Errorf("stopped by hand, but it would come back at the next start: %+v", s)
	}
	mu.Unlock()
	if got := files(home); !slices.Equal(got, []string{"WORK", "WORK/Song.f137.mp4.part"}) {
		t.Errorf("while it's stopped: %q, want only the unfinished file, in its working folder", got)
	}
	retryJob(j.ID)
	mu.Lock()
	if !at36(j)() || j.Stopped {
		t.Errorf("after Retry: %.0f%%, stopped %v; want it to go on from 36%%", j.Progress, j.Stopped)
	}
	mu.Unlock()
	until(t, "done", is(j, "done"))
	until(t, "the working folder deleted", func() bool { return len(procs) == 0 && len(dropped) == 0 })
	if got := files(home); !slices.Equal(got, []string{"Song.mp4"}) {
		t.Errorf("at the end: %q", got)
	}
}

// Stopped before anything came: it's a stopped download all the same, and starts from the beginning.
func TestStopAtOnce(t *testing.T) {
	home, runs := standIn(t, `[ $n = 1 ] && sleep 30; touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"`)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "running", func() bool { return len(runs()) == 1 })
	cancelJob(j.ID)
	mu.Lock()
	if j.Status != "cancelled" || !j.Stopped || j.Progress != 0 {
		t.Errorf("%s, stopped %v, %.0f%%", j.Status, j.Stopped, j.Progress)
	}
	mu.Unlock()
	until(t, "stopped", func() bool { return len(procs) == 0 && len(dropped) == 0 })
	if got := files(home); len(got) != 0 {
		t.Errorf("nothing was downloaded, but there's %q", got)
	}
	retryJob(j.ID)
	until(t, "done", is(j, "done"))
}

// What ✕ says about a row: one that has something to go on from is stopped, not just taken out.
func TestWhatStopSays(t *testing.T) {
	standIn(t, "")
	for _, c := range []struct {
		j       Job
		stopped bool
		pct     float64
	}{
		{Job{Status: "queued"}, false, 0},
		{Job{Status: "queued", Again: 2, Progress: 36, work: filepath.Join(t.TempDir(), ".tyaga-1a2b")}, true, 36}, // waiting for the 2nd attempt
		{Job{Status: "running", Progress: 100}, true, 99},                                                          // at the last step: "100 %, not finished" makes no sense
	} {
		c.j.ID = 1
		mu.Lock()
		jobs = []*Job{&c.j}
		mu.Unlock()
		cancelJob(1)
		if c.j.Status != "cancelled" || c.j.Stopped != c.stopped || c.j.Progress != c.pct {
			t.Errorf("%s, stopped %v, %.0f%%; want stopped %v, %.0f%%", c.j.Status, c.j.Stopped, c.j.Progress, c.stopped, c.pct)
		}
	}
	mu.Lock()
	jobs = nil
	mu.Unlock()
}

// A finished download leaves no working folder, whatever is still in it: here the piece of a format
// that an earlier attempt began with.
func TestDoneLeavesNothing(t *testing.T) {
	home, _ := standIn(t, `echo half > "$work/Song.f137.mp4.part"; touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"`)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "done", func() bool { return j.Status == "done" && len(procs) == 0 && len(dropped) == 0 })
	if got := files(home); !slices.Equal(got, []string{"Song.mp4"}) {
		t.Errorf("in the folder: %q", got)
	}
}

// The time left for a playlist goes with the download it was about.
func TestStoppedHasNoTimeLeft(t *testing.T) {
	standIn(t, `
for i in 1 2 3; do
	echo "[download] Downloading item $i of 40"; say "PROG|10|10|NA|1|1|NA|NA"; sleep 0.05
	touch "$home/$i.mp4"; say "FILE|$home/$i.mp4"
done
sleep 30`)
	j := add("https://www.youtube.com/playlist?list=PLx")[0]
	until(t, "a time left", func() bool { return j.Left > 0 })
	cancelJob(j.ID)
	until(t, "stopped", func() bool { return len(procs) == 0 })
	mu.Lock()
	defer mu.Unlock()
	if j.Left != 0 {
		t.Errorf("stopped, and %d s left", j.Left)
	}
}

// The unfinished file is there as long as the row can come back: Undo in time brings both back.
// Then it's deleted: with the next clear, or by itself after a while (undoFor). What's finished
// stays, and so does everything else in the folder.
func TestUnfinishedGoesWithItsRow(t *testing.T) {
	home, _ := standIn(t, strings.ReplaceAll(halfway, "[ $n = 1 ]", "true"))
	put(t, home, "Old song.mp4", "Old song.webm.part")
	put(t, filepath.Join(home, ".tyaga-notes"), "a.txt") // the person's own, whatever it's called
	own := files(home)
	stopped := func(links ...string) (js []*Job) {
		js = add(links...)
		for _, j := range js {
			until(t, "some of it", at36(j))
			cancelJob(j.ID)
		}
		until(t, "stopped", func() bool { return len(procs) == 0 })
		return js
	}
	works := func() (n int) {
		d, _ := os.ReadDir(home)
		for _, e := range d {
			if workRe.MatchString(e.Name()) {
				n++
			}
		}
		return n
	}

	j := stopped("https://www.youtube.com/watch?v=aaaaaaaaaaa")[0]
	if n := clearOne(j.ID); n != 1 || works() != 1 {
		t.Fatalf("cleared %d; %d unfinished ones there, want 1 until Undo is over", n, works())
	}
	unclear()
	retryJob(j.ID)
	until(t, "done after Undo and Retry", is(j, "done"))

	js := stopped("https://www.youtube.com/watch?v=bbbbbbbbbbb", "https://www.youtube.com/watch?v=ccccccccccc")
	clearOne(js[0].ID)
	clearOne(js[1].ID) // the next clear: the first one can't come back now
	until(t, "the first one's file deleted", func() bool { return works() == 1 })
	unclear()
	mu.Lock()
	if len(jobs) != 2 || jobs[1] != js[1] {
		t.Errorf("Undo brings back the last clear only: %d rows", len(jobs))
	}
	undoFor = 50 * time.Millisecond
	mu.Unlock()

	clearFinished()
	until(t, "deleted by itself", func() bool { return works() == 0 && cleared == nil })
	unclear() // too late
	mu.Lock()
	if len(jobs) != 0 {
		t.Errorf("%d rows back after Undo was over", len(jobs))
	}
	mu.Unlock()
	if got, want := files(home), append(own, "Song.mp4"); !slices.Equal(got, want) {
		t.Errorf("in the folder: %q, want %q", got, want)
	}
}

// A clear's time running out doesn't end a later clear of the same row.
func TestUndoStartsTheTimeAnew(t *testing.T) {
	standIn(t, "")
	mu.Lock()
	jobs = []*Job{{ID: 1, Status: "done"}, {ID: 2, Status: "running"}, {ID: 3, Status: "queued", notUntil: time.Now().Add(time.Hour)}}
	undoFor = 100 * time.Millisecond
	mu.Unlock()
	clearOne(1)
	unclear()
	mu.Lock()
	undoFor = time.Hour
	mu.Unlock()
	clearOne(1)
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	if len(cleared) != 1 {
		t.Error("the first clear's time ended the second one's")
	}
	mu.Unlock()
	if n := clearOne(2); n != 0 {
		t.Errorf("a running one was taken off the list (%d)", n)
	}
	if n := clearOne(7); n != 0 {
		t.Errorf("a row that isn't there: %d", n)
	}
	mu.Lock()
	jobs = nil // (these rows have no runs to end)
	mu.Unlock()
}

// Another upload of the same song has the same name, "Band - Song". It isn't mixed up with the
// unfinished one, which can still go on afterwards.
func TestTwoUploadsOneName(t *testing.T) {
	home, _ := standIn(t, `
part=$work/Song.f137.mp4.part
case "$link$n" in
*first1) echo "first half" > "$part"; say "PROG|400|1000|NA|1|1|NA|NA"; sleep 30 ;;
*) echo "$link $n" >> "$part"; [ -e "$home/Song.mp4" ] || mv "$part" "$home/Song.mp4"; say "FILE|$home/Song.mp4" ;;
esac
`)
	first := add("https://www.youtube.com/watch?v=first")[0]
	until(t, "some of the first", at36(first))
	cancelJob(first.ID)
	second := add("https://www.youtube.com/watch?v=second")[0]
	until(t, "the second done", is(second, "done"))
	b, _ := os.ReadFile(filepath.Join(home, "Song.mp4"))
	if got := string(b); got != "https://www.youtube.com/watch?v=second 1\n" {
		t.Errorf("the second one's file has %q in it", got)
	}
	works, _ := filepath.Glob(filepath.Join(home, ".tyaga-*", "Song.f137.mp4.part"))
	if len(works) != 1 {
		t.Fatalf("the first one's unfinished file: %q", works)
	}
	if b, _ := os.ReadFile(works[0]); string(b) != "first half\n" {
		t.Errorf("the first one's unfinished file has %q in it", b)
	}
}

// outlive keeps a run's output open for a second after ✕: a process in a session of its own, which
// isn't stopped with yt-dlp. The run goes on once it's there (stopped before that, it went too).
const outlive = `setsid sh -c 'touch "$0"; sleep 1' "$work/own.jpg" & while [ ! -e "$work/own.jpg" ]; do sleep 0.01; done`

// Retry while the stopped run is still ending (here its output stays open for a second) isn't
// lost: the row is in the queue at once and starts when that's over.
func TestRetryWhileEnding(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("no setsid")
	}
	_, runs := standIn(t, `
if [ $n = 1 ]; then echo half > "$work/Song.f137.mp4.part"; `+outlive+`; say "PROG|400|1000|NA|1|1|NA|NA"; sleep 30; fi
[ -e "$work/Song.f137.mp4.part" ] && touch "$home/Song.mp4" && say "FILE|$home/Song.mp4"
`)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "some of it", at36(j))
	cancelJob(j.ID)
	retryJob(j.ID)
	mu.Lock()
	if j.Status != "queued" || procs[j] == nil || len(runs()) != 1 {
		t.Errorf("right after Retry: %s, still ending %v, %d runs", j.Status, procs[j] != nil, len(runs()))
	}
	mu.Unlock()
	until(t, "done", is(j, "done"))

	// Stopped again before that: it stays stopped.
	k := add("https://www.youtube.com/watch?v=kkkkkkkkkkk")[0]
	until(t, "some of it", at36(k))
	cancelJob(k.ID)
	retryJob(k.ID)
	cancelJob(k.ID)
	until(t, "ended", func() bool { return len(procs) == 0 })
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if k.Status != "cancelled" || !k.Stopped || k.pending {
		t.Errorf("stopped, retried, stopped: %s, stopped %v", k.Status, k.Stopped)
	}
}

// Off the list for good while its run is still ending: what's unfinished goes when that's over.
func TestClearWhileEnding(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("no setsid")
	}
	home, _ := standIn(t, `echo half > "$work/Song.f137.mp4.part"; `+outlive+`; say "PROG|400|1000|NA|1|1|NA|NA"; sleep 30`)
	mu.Lock()
	undoFor = 50 * time.Millisecond
	mu.Unlock()
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "some of it", at36(j))
	cancelJob(j.ID)
	clearOne(j.ID)
	until(t, "Undo is over", func() bool { return cleared == nil })
	mu.Lock()
	if procs[j] == nil {
		t.Error("the run has ended already: this checks nothing")
	}
	mu.Unlock()
	until(t, "ended, and the folder is clean", func() bool { return len(procs) == 0 && len(files(home)) == 0 })
}

// A waiting row can be taken off the list and brought back: it's in the queue again, and starts.
func TestClearWaiting(t *testing.T) {
	home, runs := standIn(t, `[ "$link" = https://www.youtube.com/watch?v=c ] || while [ ! -e "$0.go" ]; do sleep 0.02; done; touch "$home/x.mp4"; say "FILE|$home/x.mp4"`)
	js := add("https://www.youtube.com/watch?v=a", "https://www.youtube.com/watch?v=b", "https://www.youtube.com/watch?v=c")
	c := js[2]
	until(t, "two running, one waiting", func() bool { return js[1].Status == "running" && c.Status == "queued" })
	if got := askPage(t, "/api/clear", fmt.Sprintf(`{"id": %d}`, js[0].ID)); got["n"] != 0.0 {
		t.Errorf("a running row taken off the list: %v", got)
	}
	if got := askPage(t, "/api/clear", fmt.Sprintf(`{"id": %d}`, c.ID)); got["n"] != 1.0 {
		t.Errorf("a waiting row: %v, want 1", got)
	}
	os.WriteFile(tools.ytdlp+".go", nil, 0o644)
	until(t, "the others done", func() bool { return js[0].Status == "done" && js[1].Status == "done" })
	if n := len(runs()); n != 2 {
		t.Errorf("%d runs: a row that's off the list started", n)
	}
	askPage(t, "/api/unclear", "{}")
	mu.Lock()
	if len(jobs) != 3 || jobs[2] != c {
		t.Errorf("after Undo: %d rows", len(jobs))
	}
	mu.Unlock()
	until(t, "it started in its turn", is(c, "done"))
	if !fileExists(filepath.Join(home, "x.mp4")) {
		t.Error("no file")
	}
}

// Signing in sends the downloads YouTube wanted it for on their way again, once.
func TestAfterSignIn(t *testing.T) {
	_, runs := standIn(t, `echo "ERROR: [youtube] a: Sign in to confirm you're not a bot" >&2; exit 1`)
	j := add("https://www.youtube.com/watch?v=aaaaaaaaaaa")[0]
	until(t, "failed", is(j, "error"))
	other := &Job{ID: 50, URL: "https://www.youtube.com/watch?v=bbbbbbbbbbb", Status: "error", Error: saidPrivate}
	mu.Lock()
	if !asksSignIn(j.Error) {
		t.Errorf("error %q", j.Error)
	}
	jobs = append(jobs, other)
	mu.Unlock()
	loginOver("Couldn't open the sign-in window.")
	loginOver("") // the window was closed before anyone signed in
	time.Sleep(100 * time.Millisecond)
	if n := len(runs()); n != 1 {
		t.Errorf("nobody signed in, but it was tried again: %d runs", n)
	}
	os.WriteFile(cookiesFile, []byte(".youtube.com\tTRUE\t/\tTRUE\t0\tSAPISID\tx\n"), 0o600)
	loginOver("")
	until(t, "asked again", func() bool { return len(runs()) == 2 })
	until(t, "failed again", is(j, "error"))
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if got := runs(); len(got) != 2 || got[1] != j.URL || other.Error != saidPrivate {
		t.Errorf("after one sign-in: runs %q, the other row %q", got, other.Error)
	}
}

// Quit: what was downloading comes back at the next start and goes on. What was stopped by hand or
// failed doesn't, and leaves nothing in the person's folder.
func TestQuitAndComeBack(t *testing.T) {
	home, _ := standIn(t, `
case "$link" in *fails*) echo half > "$work/Song.f137.mp4.part"; echo "ERROR: unable to write data: [Errno 28] No space left on device" >&2; exit 1 ;; esac
`+halfway)
	js := add("https://www.youtube.com/watch?v=stopped", "https://www.youtube.com/watch?v=fails", "https://www.youtube.com/watch?v=running")
	until(t, "one failed, two halfway", func() bool {
		return at36(js[0])() && js[1].Status == "error" && at36(js[2])()
	})
	cancelJob(js[0].ID)
	until(t, "stopped", func() bool { return len(procs) == 1 })
	if got := len(files(home)); got != 7 { // three folders, three unfinished files, and the running one's picture
		t.Fatalf("before Quit: %q", files(home))
	}
	stopAll()
	until(t, "all ended", func() bool { return len(procs) == 0 })
	if got := files(home); !slices.Equal(got, []string{"WORK", "WORK/Song.f137.mp4.part"}) {
		t.Errorf("after Quit: %q, want only what comes back", got)
	}
	b, _ := os.ReadFile(queueFile())
	if strings.Contains(string(b), `"drop"`) {
		t.Errorf("all is deleted, but queue.json still asks for it:\n%s", b)
	}
	if late := add("https://www.youtube.com/watch?v=toolate")[0]; late.Status != "queued" {
		t.Errorf("ТЯГА is quitting, but a download starts: %s", late.Status)
	}

	mu.Lock()
	jobs, quitting = nil, false // the next start
	mu.Unlock()
	loadQueue()
	mu.Lock()
	if len(jobs) != 1 || jobs[0].URL != js[2].URL || !jobs[0].Stopped || !at36(jobs[0])() {
		t.Fatalf("back in the list: %+v", jobs)
	}
	j := jobs[0]
	mu.Unlock()
	retryJob(j.ID)
	until(t, "done", is(j, "done"))
}

// ТЯГА crashed: what it would have deleted at Quit is deleted at the next start, and nothing else,
// whatever queue.json says (all of it in this test's own folders). An older ТЯГА reads the same
// file and takes only the downloads.
func TestCrash(t *testing.T) {
	home, _ := standIn(t, halfway)
	j := add("https://www.youtube.com/watch?v=stopped")[0]
	until(t, "halfway", at36(j))
	cancelJob(j.ID)
	until(t, "stopped", func() bool { return len(procs) == 0 })
	mu.Lock()
	s := withDoomed(unfinished(), doomed()) // as keepQueue writes it
	mu.Unlock()
	if len(s) != 1 || len(s[0].Drop) != 1 {
		t.Fatalf("the note for the next start: %+v", s)
	}
	if isWebLink(s[0].URL) {
		t.Error("an older ТЯГА would take the note for a download")
	}
	other := t.TempDir()
	put(t, other, "precious.txt")
	put(t, home, "Old song.mp4", ".tyaga-0123") // (a file by such a name)
	os.Symlink(other, filepath.Join(home, ".tyaga-4567"))
	s[0].Drop = append(s[0].Drop, filepath.Join(home, ".tyaga-0123"), filepath.Join(home, ".tyaga-4567"), filepath.Join(home, "Old song.mp4"), home, other)
	last := ""
	writeQueue(s, &last)

	mu.Lock()
	jobs = nil
	mu.Unlock()
	loadQueue()
	until(t, "cleaned", func() bool { return len(dropped) == 0 })
	if got := files(home); !slices.Equal(got, []string{"WORK", "WORK", "Old song.mp4"}) {
		t.Errorf("in the folder: %q, want the file and the link by such a name, and the song", got)
	}
	if got := files(other); !slices.Equal(got, []string{"precious.txt"}) {
		t.Errorf("behind the link: %q", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(jobs) != 0 {
		t.Errorf("%d rows came back", len(jobs))
	}
}

// media makes a real file with ffmpeg. The test is skipped without it.
func media(t *testing.T, path string, args ...string) {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	mu.Lock()
	tools.ffmpeg = ffmpeg
	mu.Unlock()
	if out, err := exec.Command(ffmpeg, append(append([]string{"-v", "error", "-y"}, args...), path)...).CombinedOutput(); err != nil {
		t.Fatalf("making %s: %v %s", path, err, out)
	}
}

// queue.json of an older ТЯГА: no progress and no working folder; the unfinished file is in the
// downloads folder itself, and yt-dlp goes on from it there.
func TestOldQueueFile(t *testing.T) {
	standIn(t, `[ -z "$work" ] && touch "$home/Song.mp4" && say "FILE|$home/Song.mp4"`)
	t.Setenv("IN_PLACE", "1")
	os.WriteFile(queueFile(), []byte(`[
  {
    "url": "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
    "mode": "video", "format": "m4a", "quality": 0, "playlist": false, "split": false, "edit": false, "merge": false,
    "sponsors": false, "from": "", "to": "", "lang": "ru",
    "list": false, "title": "Song"
  }
]`), 0o644)
	loadQueue()
	mu.Lock()
	if len(jobs) != 1 || jobs[0].Title != "Song" || !jobs[0].Stopped || jobs[0].Progress != 0 {
		t.Fatalf("%+v", jobs)
	}
	j := jobs[0]
	b, _ := json.Marshal(unfinished())
	mu.Unlock()
	if strings.Contains(string(b), "progress") {
		t.Errorf("written again it looks like a new one: %s", b)
	}
	retryJob(j.ID)
	until(t, "done", is(j, "done"))
}

// A playlist as one file whose videos are there but can't be joined (here there's no ffprobe):
// the row says that much, not "couldn't download it".
func TestCantJoin(t *testing.T) {
	home, _ := standIn(t, `
mkdir -p "$home/All"
for i in 1 2; do
	echo "[download] Downloading item $i of 2"
	touch "$home/All/$i.mp4"; say "FILE|$home/All/$i.mp4"
	say 'TRACK|{"filepath": "'"$home/All/$i.mp4"'", "title": "Song", "playlist_title": "All", "playlist_index": '$i'}'
done
`)
	addJobs([]string{"https://www.youtube.com/playlist?list=PLx"}, Options{Mode: "video", Merge: true})
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	until(t, "failed", is(j, "error"))
	mu.Lock()
	defer mu.Unlock()
	if j.Error != saidNotOne || j.ErrorRaw == "" {
		t.Errorf("%q (%q)", j.Error, j.ErrorRaw)
	}
	if got := files(filepath.Join(home, "All")); !slices.Equal(got, []string{"1.mp4", "2.mp4"}) {
		t.Errorf("the videos: %q", got)
	}
}

// songs makes the stand-in download a playlist of three songs called List, a tenth of a second each.
// The song in $gone is private; at the one in $wait the first run of "one file" waits to be stopped.
const songs = `
i=0; mkdir -p "$home/List"
echo "[download] Downloading playlist: List"
for song in A B C; do
	i=$((i + 1)); name="List/00$i - $song.m4a"; p="$home/$name"
	echo "[download] Downloading item $i of 3"
	if [ "$song" = "$gone" ]; then echo "ERROR: [youtube] ccccccccccc: Private video. Sign in if you've been granted access to this video" >&2; continue; fi
	if [ -n "$skip" ] && grep -q "youtube aaaaaaaaaa$i" "$skip"; then echo "[download] aaaaaaaaaa$i: $song has already been recorded in the archive"; continue; fi
	if [ -e "$p" ]; then echo "[download] $p has already been downloaded"
	else
		say "PROG|10|10|NA|1|1|NA|NA"
		sleep 0.1; [ "$n$song$merge" != "1${wait}yes" ] || sleep 30
		cp "$0.m4a" "$p"
	fi
	say "GOT|Youtube aaaaaaaaaa$i|$p"; say "FILE|$p"
	[ -z "$merge" ] || say "TRACK|{\"filepath\": \"$p\", \"artist\": \"X\", \"title\": \"$song\", \"playlist_title\": \"List\", \"playlist_index\": $i}"
done
`

// standInSongs is standIn with a real ffmpeg and a real song for the script to hand out. It returns
// the folder the songs come to.
func standInSongs(t *testing.T, script string) (music string, runs func() []string) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe is not installed")
	}
	_, runs = standIn(t, script)
	if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "sine=d=1", "-c:a", "aac", "-metadata", "artist=X", tools.ytdlp+".m4a").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	mu.Lock()
	defer mu.Unlock()
	tools.ffmpeg = ffmpeg
	return filepath.Join(outDir, "Аудио"), runs
}

// addSongs puts a playlist into the queue, as separate songs or as one file, and returns its row.
func addSongs(link string, one bool) *Job {
	addJobs([]string{link}, Options{Mode: "audio", Format: "m4a", Playlist: true, Merge: one})
	mu.Lock()
	defer mu.Unlock()
	return jobs[len(jobs)-1]
}

// One playlist twice at once, as separate songs and as one file, in either order; and two playlists
// that only have everything named the same. Joining one row's songs never takes away the other's.
func TestOneFileAndSongs(t *testing.T) {
	const list = "https://www.youtube.com/playlist?list=PLaaa"
	for _, c := range []struct {
		name, second string
		oneFirst     bool
	}{
		{"the songs first", "https://music.youtube.com/playlist?list=PLaaa", false},
		{"one file first", "https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PLaaa", true},
		{"the songs first, another playlist", "https://www.youtube.com/playlist?list=PLbbb", false},
		{"one file first, another playlist", "https://www.youtube.com/playlist?list=PLbbb", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			music, _ := standInSongs(t, songs)
			first := addSongs(list, c.oneFirst)
			until(t, "the first song is coming", func() bool { return first.lastB > 0 })
			second := addSongs(c.second, !c.oneFirst)
			until(t, "both over", func() bool { return first.Status == "done" && second.Status == "done" && len(procs) == 0 })
			mu.Lock()
			defer mu.Unlock()
			for _, j := range []*Job{first, second} {
				if want := map[bool]int{true: 1, false: 3}[j.Merge]; len(j.paths) != want || j.Error != "" {
					t.Errorf("%s: files %q, error %q", j.URL, j.Files, j.Error)
				}
				if j.Already && j.Merge {
					t.Errorf("%s: made from songs that were there, but it's a new file", j.URL)
				}
				for _, p := range j.paths {
					if !fileExists(p) {
						t.Errorf("%s: %s isn't there; in the folder: %q", j.URL, filepath.Base(p), files(music))
					}
				}
			}
			// The same playlist once more waits for the first one: nothing comes twice.
			if got := files(music); c.second != "https://www.youtube.com/playlist?list=PLbbb" && !slices.Equal(got, []string{"List", "List/001 - A.m4a", "List/002 - B.m4a", "List/003 - C.m4a", "X - List.m4a"}) {
				t.Errorf("in the folder: %q", got)
			}
		})
	}
}

// Songs that another row has listed since are no longer pieces of "one file", whenever that was and
// even when that row is off the list: Retry doesn't delete them.
func TestSongsOfAnotherRow(t *testing.T) {
	const list = "https://www.youtube.com/playlist?list=PLaaa"
	all := []string{"List", "List/001 - A.m4a", "List/002 - B.m4a", "X - List.m4a"}

	t.Run("downloaded after the pieces were joined", func(t *testing.T) {
		music, _ := standInSongs(t, `gone=C; wait=B`+songs)
		one := addSongs(list, true)
		until(t, "the second is coming", func() bool { return one.Pos == 2 && one.lastB > 0 })
		cancelJob(one.ID)
		until(t, "stopped", func() bool { return len(procs) == 0 })
		retryJob(one.ID)
		until(t, "joined", func() bool { return one.Status == "done" && len(procs) == 0 })
		if got := files(music); !slices.Equal(got, []string{"X - List.m4a"}) {
			t.Errorf("joined: %q", got)
		}
		songs := addSongs(list, false)
		until(t, "the songs are there", func() bool { return songs.Status == "done" && len(procs) == 0 })
		retryJob(one.ID) // for the private one
		until(t, "joined again", func() bool { return one.Status == "done" && len(procs) == 0 })
		if got := files(music); !slices.Equal(got, all) {
			t.Errorf("after Retry: %q, want %q", got, all)
		}
	})

	t.Run("taken over while it was stopped", func(t *testing.T) {
		music, _ := standInSongs(t, `gone=C; wait=B`+songs)
		one := addSongs(list, true)
		until(t, "the second is coming", func() bool { return one.Pos == 2 && one.lastB > 0 })
		cancelJob(one.ID)
		until(t, "stopped", func() bool { return len(procs) == 0 })
		songs := addSongs(list, false)
		until(t, "the songs are there", func() bool { return songs.Status == "done" && len(procs) == 0 })
		mu.Lock()
		undoFor = time.Millisecond
		mu.Unlock()
		clearOne(songs.ID)
		until(t, "off the list for good", func() bool { return cleared == nil })
		retryJob(one.ID)
		until(t, "joined", func() bool { return one.Status == "done" && len(procs) == 0 })
		if got := files(music); !slices.Equal(got, all) {
			t.Errorf("after Retry: %q, want %q", got, all)
		}
	})
}

// ТЯГА crashed when a file was all there but still called .part. The server has nothing past its end
// to go on with (HTTP 416), and yt-dlp fails on it every time: it starts from the beginning, once.
func TestNothingToGoOnWith(t *testing.T) {
	home, runs := standIn(t, `
no='echo "ERROR: unable to download video data: HTTP Error 416: Range Not Satisfiable" >&2; exit 1'
case "$link" in *always*) eval "$no" ;; esac
[ ! -e "$work/Song.f137.mp4.part" ] || eval "$no"
if [ $n = 1 ]; then echo whole > "$work/Song.f137.mp4.part"; say "PROG|1000|1000|NA|1|1|NA|NA"; sleep 30; fi
touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"
`)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "all of the picture", func() bool { return j.Progress >= 90 })
	cancelJob(j.ID)
	until(t, "stopped", func() bool { return len(procs) == 0 })
	retryJob(j.ID)
	until(t, "over", func() bool {
		return (j.Status == "done" || j.Status == "error") && len(procs) == 0 && len(dropped) == 0
	})
	mu.Lock()
	if j.Status != "done" || len(runs()) != 3 {
		t.Errorf("%s, %q, %d runs; want it done in the third, from the beginning", j.Status, j.ErrorRaw, len(runs()))
	}
	mu.Unlock()
	if got := files(home); !slices.Equal(got, []string{"Song.mp4"}) {
		t.Errorf("in the folder: %q", got)
	}

	k := add("https://www.youtube.com/watch?v=alwaysalway")[0]
	until(t, "failed", is(k, "error"))
	if n := len(runs()); n != 4 {
		t.Errorf("there was nothing it went on from, but it was run %d times", n-3)
	}
}

// The same with a row an older ТЯГА left, whose unfinished file is in the downloads folder itself: from
// the beginning is in a working folder.
func TestNothingToGoOnWithInPlace(t *testing.T) {
	home, runs := standIn(t, `
[ ! -e "$home/Song.f137.mp4.part" ] || { echo "ERROR: unable to download video data: HTTP Error 416: Range Not Satisfiable" >&2; exit 1; }
touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"`)
	t.Setenv("IN_PLACE", "1")
	put(t, home, "Song.f137.mp4.part")
	j := comeBack(t, savedJob{URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", Options: Options{Mode: "video"}, Title: "Song"})
	if row(j) != "done Song.mp4" || len(runs()) != 2 {
		t.Errorf("%s after %d runs", row(j), len(runs()))
	}
}

// The drive with the downloads goes away in the middle of one (a USB stick, a network share). What's
// on it isn't forgotten: once it's back, Retry goes on from it.
func TestDriveGone(t *testing.T) {
	home, _ := standIn(t, `
[ ! -e "$work/Song.f137.mp4.part" ] || { rm "$work/Song.f137.mp4.part"; touch "$home/Song.mp4"; say "FILE|$home/Song.mp4"; exit; }
[ $n = 1 ] || { echo "ERROR: started over" >&2; exit 1; }
echo half > "$work/Song.f137.mp4.part"; say "PROG|400|1000|NA|1|1|NA|NA"
while [ -d "$home" ]; do sleep 0.02; done
echo "ERROR: unable to write data: [Errno 5] Input/output error" >&2; exit 1`)
	mu.Lock()
	drive := outDir
	mu.Unlock()
	goesAway := func() { os.Rename(drive, drive+".away") }
	isBack := func() { os.Rename(drive+".away", drive) }

	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "some of it", at36(j))
	goesAway()
	until(t, "failed", func() bool { return j.Status == "error" && len(procs) == 0 })
	mu.Lock()
	if !at36(j)() {
		t.Errorf("failed at %.0f%%, want the 36%% that are still there", j.Progress)
	}
	mu.Unlock()
	retryJob(j.ID) // too early
	until(t, "failed again", func() bool { return j.Status == "error" && len(procs) == 0 })
	mu.Lock()
	if j.Error != saidNoFolder {
		t.Errorf("without the drive: %q (%q)", j.Error, j.ErrorRaw)
	}
	mu.Unlock()
	isBack()
	mu.Lock()
	if j.work == "" || !dirExists(j.work) || len(dropped) != 0 {
		t.Errorf("the drive is back; its working folder is %q, to be deleted: %v, in the folder: %q", j.work, dropped, files(home))
	}
	mu.Unlock()
	retryJob(j.ID)
	until(t, "over", func() bool {
		return (j.Status == "done" || j.Status == "error") && len(procs) == 0 && len(dropped) == 0
	})
	mu.Lock()
	if j.Status != "done" {
		t.Errorf("%s: %q", j.Status, j.ErrorRaw)
	}
	mu.Unlock()
	if got := files(home); !slices.Equal(got, []string{"Song.mp4"}) {
		t.Errorf("at the end: %q", got)
	}

	// Something to delete there: it stays on the list, for this start and for the next one.
	work := filepath.Join(home, ".tyaga-1a2b")
	put(t, work, "Song.webm.part")
	goesAway()
	mu.Lock()
	dropped[work] = true
	mu.Unlock()
	deleteDropped()
	if still := deleteAtQuit([]string{work}); !slices.Equal(still, []string{work}) {
		t.Errorf("Quit without the drive: %q is written down for the next start", still)
	}
	isBack()
	deleteDropped()
	if dirExists(work) {
		t.Error("the drive is back, and the folder is still there")
	}
}
