package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// says gives a row these lines of yt-dlp's (and ffmpeg's, among them).
func says(j *Job, lines string) {
	eachLine(strings.NewReader(lines), func(l string) { onLine(j, l) })
}

// The words of the real yt-dlp 2026.12.12 and ffmpeg 6.1, of a 45-second fragment of a video that
// comes as two files: one run of ffmpeg for both.
const cutStart = `[youtube] Extracting URL: https://www.youtube.com/watch?v=abcdefghijk
[info] abcdefghijk: Downloading 1 format(s): 136+140
[info] abcdefghijk: Downloading 1 time ranges: 10.0-55.0
CUT|10|55
[download] Destination: /home/me/Видео/.tyaga-1a2b/One minute [10s-55s].mp4
`

// block is one of ffmpeg's, twice a second.
func block(us, size, speed, state string) string {
	return "frame=552\nfps=101.70\nstream_0_0_q=29.0\nbitrate=1824.9kbits/s\ntotal_size=" + size +
		"\nout_time_us=" + us + "\nout_time_ms=" + us + "\nout_time=00:00:18.400000\ndup_frames=0\ndrop_frames=0\nspeed=" + speed + "\nprogress=" + state + "\n"
}

func TestFragmentProgress(t *testing.T) {
	j := &Job{Options: Options{Mode: "video", From: "0:10", To: "0:55"}, Wait: 5}
	type row struct {
		pct              string
		speed, size, eta string
	}
	is := func(when string, want row) {
		t.Helper()
		if got := (row{fmt.Sprintf("%.1f", j.Progress), j.Speed, j.Size, j.ETA}); got != want {
			t.Errorf("%s: %+v, want %+v", when, got, want)
		}
	}
	says(j, cutStart)
	if !slices.Equal(j.Log[len(j.Log)-1:], []string{"Downloading the fragment"}) {
		t.Errorf("steps: %q", j.Log)
	}
	says(j, block("N/A", "0", "N/A", "continue"))
	is("connecting", row{"0.0", "", "", ""})
	if j.Wait != 0 {
		t.Error("it still waits")
	}
	says(j, block("1800000", "48", "2.19x", "continue"))
	is("the first pictures are being made", row{"4.0", "", "", ""})
	says(j, block("18400000", "4194352", "3.42x", "continue"))
	is("going", row{"40.9", "761 KB/s", "4 MB so far", "0:08"})
	if j.Now != "Downloading the fragment · 4 MB so far" {
		t.Errorf("now: %q", j.Now)
	}
	says(j, block("44100000", "10747952", " 3.5x", "continue"))
	is("nearly there", row{"98.0", "833 KB/s", "10 MB so far", "0:01"})
	says(j, block("44976961", "11520439", "3.44x", "end"))
	is("all there", row{"100.0", "", "", ""})
	// yt-dlp's only progress line comes now, as for a picture that's whole: 90 %, and a speed.
	says(j, `PROG|11520439|11520439|NA|874500.2776047034|NA|NA|NA
[VideoRemuxer] Not remuxing media file "/home/me/Видео/.tyaga-1a2b/One minute [10s-55s].mp4"; already is in target format mp4
`)
	is("after it", row{"100.0", "", "", ""})
}

// Up to the end of a video whose length isn't known: no progress, but it's seen to be going.
func TestFragmentOpenEnd(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio", From: "1:00"}}
	says(j, "CUT|60|\n[download] Destination: a.m4a\n"+block("18400000", "4194352", "3.42x", "continue"))
	if j.Progress != 0 || j.Size != "4 MB so far" || j.Speed != "761 KB/s" || j.ETA != "" {
		t.Errorf("%.1f %q %q %q", j.Progress, j.Size, j.Speed, j.ETA)
	}
}

// Such lines anywhere else mean nothing: ffmpeg's own information has the video's description in it.
func TestFragmentLinesElsewhere(t *testing.T) {
	j := &Job{Options: Options{Mode: "video"}, Speed: "1.0 MB/s", Size: "3 MB of 5 MB", Progress: 20}
	says(j, block("30000000", "9000000", "2x", "continue")+block("30000000", "9000000", "2x", "end"))
	if j.Progress != 20 || j.Speed != "1.0 MB/s" || j.Size != "3 MB of 5 MB" {
		t.Errorf("an ordinary download took them for its own: %.1f %q %q", j.Progress, j.Speed, j.Size)
	}
	list := &Job{List: true, Options: Options{Mode: "video", From: "0:10"}}
	if args := strings.Join(buildArgs(list), " "); strings.Contains(args, "ffmpeg:") || strings.Contains(args, "CUT|") {
		t.Errorf("a list has no fragment: %s", args)
	}
}

// ffmpeg knows why it couldn't, yt-dlp only that it couldn't. The address it was refused at has the
// person's own in it: it stays out of the error they copy.
func TestFragmentRefused(t *testing.T) {
	const refused = `[http @ 0x5620769bd540] HTTP error 403 Forbidden
[in#0 @ 0x562076a08680] Error opening input: Server returned 403 Forbidden (access denied)
Error opening input file https://rr3---sn-4g5e6nzz.googlevideo.com/videoplayback?ip=203.0.113.7&itag=136.
Error opening input files: Server returned 403 Forbidden (access denied)


ERROR: ffmpeg exited with code 8
`
	for _, c := range []struct{ name, lines, said, raw string }{
		{"refused", refused, saidRefused, "ERROR: ffmpeg exited with code 8: Error opening input files: Server returned 403 Forbidden (access denied)"},
		{"the disk is full", "[out#0/mp4 @ 0x5648f87cfc80] Error muxing a packet\n[out#0/mp4 @ 0x5648f87cfc80] Error writing trailer: No space left on device\nConversion failed!\n\n\nERROR: ffmpeg exited with code 228\n",
			saidFull, "ERROR: ffmpeg exited with code 228: [out#0/mp4 @ 0x5648f87cfc80] Error writing trailer: No space left on device"},
		{"no internet", "[tcp @ 0x55688335cf40] Failed to resolve hostname rr3---sn-4g5e6nzz.googlevideo.com: Name or service not known\n[in#0 @ 0x5568833a8680] Error opening input: Input/output error\n" +
			"Error opening input files: Input/output error\n\n\nERROR: ffmpeg exited with code 251\n",
			saidOffline, "ERROR: ffmpeg exited with code 251: [tcp @ 0x55688335cf40] Failed to resolve hostname rr3---sn-4g5e6nzz.googlevideo.com: Name or service not known"},
		{"something else", "    comment         : This video is private.\n[in#0 @ 0x5568833a8680] Error opening input: Invalid data found when processing input\nERROR: ffmpeg exited with code 183\n",
			saidUnknown, "ERROR: ffmpeg exited with code 183: [in#0 @ 0x5568833a8680] Error opening input: Invalid data found when processing input"},
	} {
		j := &Job{URL: "https://youtu.be/abcdefghijk", Options: Options{Mode: "video", From: "0:10", To: "0:55"}}
		says(j, cutStart+c.lines)
		if j.Error != c.said || j.ErrorRaw != c.raw {
			t.Errorf("%s: %q, %q", c.name, j.Error, j.ErrorRaw)
		}
	}
}

// The connection is gone for good: ffmpeg goes on with what it has, and yt-dlp finishes the file.
func TestFragmentBrokenOff(t *testing.T) {
	home, _ := standIn(t, `
say "CUT|10|55"
echo "[download] Destination: $work/One minute.mp4"
sleep 0.3
echo "[http @ 0x561973f3ee00] Stream ends prematurely at 4593254, should be 11268933" >&2
echo "[in#0/mov,mp4,m4a,3gp,3g2,mj2 @ 0x561973f3e680] Error during demuxing: Input/output error" >&2
sleep 1
touch "$home/One minute.mp4"; say "FILE|$home/One minute.mp4"
`)
	addJobs([]string{"https://youtu.be/abcdefghijk"}, Options{Mode: "video", From: "0:10", To: "0:55"})
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	over(t)
	if j.Status != "error" || j.Error != saidOffline || len(files(home)) != 0 {
		t.Errorf("%s, %q, in the folder: %q", j.Status, j.Error, files(home))
	}
}

// Stopped and started again, a fragment is downloaded from its beginning: so is its row.
func TestFragmentAgain(t *testing.T) {
	for from, want := range map[string]float64{"": 60, "0:10": 0} {
		j := &Job{Status: "cancelled", work: "/x/.tyaga-1a2b", Progress: 60, Options: Options{From: from}}
		if j.fresh(); j.Progress != want {
			t.Errorf("fragment from %q: %.0f %%, want %.0f", from, j.Progress, want)
		}
	}
}

// A video that comes as one file (YouTube's 360p) fills the line with it, instead of standing at 90 %
// and then jumping to the end.
func TestProgressOneFile(t *testing.T) {
	j := &Job{Options: Options{Mode: "video"}}
	says(j, `[info] abcdefghijk: Downloading 1 format(s): 18
[download] Destination: /home/me/Видео/.tyaga-1a2b/Song.mp4
PROG|500|1000|NA|1|1|NA|NA
`)
	if j.Progress != 50 || j.Now != "Downloading the video · 0 KB of 1 KB" || j.Log[len(j.Log)-1] != "Downloading the video" {
		t.Errorf("half: %v %q %q", j.Progress, j.Now, j.Log)
	}
	says(j, `PROG|1000|1000|NA|1|1|NA|NA
[VideoRemuxer] Not remuxing media file "/home/me/Видео/.tyaga-1a2b/Song.mp4"; already is in target format mp4
`)
	if j.Progress != 100 || j.Speed != "" || j.Size != "" {
		t.Errorf("whole: %v %q %q", j.Progress, j.Speed, j.Size)
	}
	says(j, "[info] abcdefghijk: Downloading 1 format(s): 299+140\n") // a playlist's next one
	if j.oneFile {
		t.Error("the next one comes as two files")
	}
}

// The real yt-dlp and ffmpeg download 4 seconds of a small video from a slow server here, which breaks
// off every connection on the way: ffmpeg took that for the end of the video. Skipped where they aren't
// installed; CI has both.
func TestFragmentForReal(t *testing.T) {
	ytdlp, err := exec.LookPath("yt-dlp")
	ffmpeg, err2 := exec.LookPath("ffmpeg")
	if err != nil || err2 != nil {
		t.Skip("yt-dlp or ffmpeg is not installed")
	}
	file := filepath.Join(t.TempDir(), "Clip.mp4")
	if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc2=s=320x240:d=12", "-f", "lavfi", "-i", "sine=d=12",
		"-c:v", "libx264", "-preset", "ultrafast", "-g", "50", "-c:a", "aac", "-movflags", "+faststart", file).CombinedOutput(); err != nil {
		t.Skipf("this ffmpeg can't make the video: %v: %s", err, out)
	}
	whole, _ := os.ReadFile(file)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Slow enough for ffmpeg to say several times how far it is: it does so twice a second, and only once
		// the encoder lets the first pictures out, which with ffmpeg 8.0 is two seconds of video later.
		http.ServeContent(&slowly{w, len(whole) / 8, len(whole) / 8}, r, "Clip.mp4", time.Time{}, strings.NewReader(string(whole)))
	}))
	defer srv.Close()
	t.Setenv("NO_PROXY", "127.0.0.1")

	home, _ := standIn(t, "")
	mu.Lock()
	tools.ytdlp, tools.ffmpeg = ytdlp, ffmpeg
	mu.Unlock()
	addJobs([]string{srv.URL + "/Clip.mp4"}, Options{Mode: "video", From: "0:03", To: "0:07"})
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	seen := []float64{}
	until(t, "done", func() bool {
		if n := len(seen); j.Status == "running" && j.Progress > 0 && (n == 0 || seen[n-1] != j.Progress) {
			seen = append(seen, j.Progress)
		}
		return j.Status == "done" || j.Status == "error"
	})
	mu.Lock()
	defer mu.Unlock()
	if j.Status != "done" || !slices.Equal(j.Files, []string{"Clip [3s-7s].mp4"}) {
		t.Fatalf("%s: %q (%s), files %q", j.Status, j.Error, j.ErrorRaw, j.Files)
	}
	if len(seen) < 3 || !slices.IsSorted(seen) || seen[0] > 90 {
		t.Errorf("the progress on its way: %.1f", seen)
	}
	if info, err := probe(ffprobePath(), filepath.Join(home, j.Files[0])); err != nil || info.duration < 3.9 || info.duration > 4.2 {
		t.Errorf("%.2f s long, want 4 (%v)", info.duration, err)
	}
}

// slowly is a server's answer that takes its time, rate bytes a second, and breaks off after left bytes.
type slowly struct {
	http.ResponseWriter
	rate, left int
}

func (w *slowly) Write(b []byte) (n int, err error) {
	for len(b) > 0 && err == nil {
		if w.left <= 0 {
			panic(http.ErrAbortHandler)
		}
		part := min(len(b), w.left, max(1, w.rate/20))
		var m int
		m, err = w.ResponseWriter.Write(b[:part])
		w.ResponseWriter.(http.Flusher).Flush()
		n, b, w.left = n+m, b[m:], w.left-m
		time.Sleep(50 * time.Millisecond)
	}
	return n, err
}
