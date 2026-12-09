package main

import (
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		link     string
		playlist bool
		fixed    string
		list     bool
		mix      bool
	}{
		{"https://www.youtube.com/watch?v=abc", true, "https://www.youtube.com/watch?v=abc", false, false},
		{"https://www.youtube.com/watch?v=abc&list=PLx", false, "https://www.youtube.com/watch?v=abc&list=PLx", false, false},
		{"https://www.youtube.com/watch?v=abc&list=PLx", true, "https://www.youtube.com/watch?v=abc&list=PLx", true, false},
		{"https://www.youtube.com/playlist?list=PLx", false, "https://www.youtube.com/playlist?list=PLx", true, false},
		{"https://www.youtube.com/@someone", false, "https://www.youtube.com/@someone/videos", true, false},
		{"https://youtube.com/channel/UC123/", false, "https://youtube.com/channel/UC123/videos", true, false},
		{"https://www.youtube.com/@someone/shorts", false, "https://www.youtube.com/@someone/shorts", true, false},
		{"https://m.youtube.com/watch?v=abc&list=RDabc", true, "https://m.youtube.com/watch?v=abc&list=RDabc", true, true},
		{"https://music.youtube.com/playlist?list=RDCLAK5uy_x", false, "https://music.youtube.com/playlist?list=RDCLAK5uy_x", true, false},
		{"https://youtu.be/abc?list=PLx", true, "https://youtu.be/abc?list=PLx", true, false},
		{"https://soundcloud.com/someone/sets/album", true, "https://soundcloud.com/someone/sets/album", true, false},
	}
	for _, c := range cases {
		fixed, list, mix := classify(c.link, c.playlist)
		if fixed != c.fixed || list != c.list || mix != c.mix {
			t.Errorf("classify(%q, %v) = %q %v %v, want %q %v %v", c.link, c.playlist, fixed, list, mix, c.fixed, c.list, c.mix)
		}
	}
}

// value returns what follows flag in args ("" if the flag isn't there).
func value(args []string, flag string) string {
	if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

func TestBuildArgs(t *testing.T) {
	video := &Job{URL: "https://youtu.be/abc", Options: Options{Mode: "video", Quality: 720}}
	args := buildArgs(video)
	if got := value(args, "-S"); got != "res:720" {
		t.Errorf("quality: -S %q", got)
	}
	if !slices.Contains(args, "--no-playlist") || slices.Contains(args, "--sponsorblock-remove") {
		t.Errorf("single video without sponsors: %v", args)
	}
	if got := value(args, "--concurrent-fragments"); got != "4" {
		t.Errorf("a video in fragments comes 4 at a time: --concurrent-fragments %q", got)
	}
	if args[len(args)-2] != "--" || args[len(args)-1] != video.URL {
		t.Errorf("the link must come last, after --: %v", args[len(args)-2:])
	}

	// "For editing": H.264 up to 1080p, where YouTube has it; above that the quality picked
	// wins, in VP9 (YouTube has no H.264 there). "Best" stays H.264.
	for _, c := range []struct {
		q    int
		sort string
	}{{0, "vcodec:h264,res,acodec:aac"}, {1080, "vcodec:h264,res:1080,acodec:aac"}, {2160, "res:2160,vcodec:vp9,acodec:aac"}} {
		edit := &Job{URL: "https://youtu.be/abc", Options: Options{Mode: "video", Quality: c.q, Edit: true}}
		if got := value(buildArgs(edit), "-S"); got != c.sort {
			t.Errorf("for editing at %d: -S %q, want %q", c.q, got, c.sort)
		}
	}

	merged := &Job{URL: "https://www.youtube.com/watch?v=a&list=RDa", List: true, mix: true,
		Options: Options{Mode: "video", Merge: true, Sponsors: true}}
	args = buildArgs(merged)
	if got := value(args, "-S"); got != "vcodec:h264,res,acodec:aac" {
		t.Errorf("merge prefers H.264: -S %q", got)
	}
	if got := value(args, "--playlist-items"); got != "1:25" {
		t.Errorf("mix limit: %q", got)
	}
	if got := value(args, "--sponsorblock-remove"); got != "sponsor,selfpromo,interaction" {
		t.Errorf("video sponsors: %q", got)
	}
	if !strings.Contains(strings.Join(args, " "), "after_move:TRACK|") {
		t.Error("merge must ask yt-dlp for TRACK lines")
	}

	picked := &Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true,
		Options: Options{Mode: "audio", Playlist: true, Items: "1-3,5"}}
	if got := value(buildArgs(picked), "--playlist-items"); got != "1-3,5" {
		t.Errorf("picked videos: --playlist-items %q", got)
	}
	picked.mix = true
	if got := value(buildArgs(picked), "--playlist-items"); got != "1:25" {
		t.Errorf("a mix keeps its limit: --playlist-items %q", got)
	}

	audio := &Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true,
		Options: Options{Mode: "audio", Format: "mp3", Split: true, Merge: true, Sponsors: true}}
	args = buildArgs(audio)
	if got := value(args, "--sponsorblock-remove"); !strings.HasSuffix(got, ",music_offtopic") {
		t.Errorf("audio sponsors: %q", got)
	}
	if slices.Contains(args, "--split-chapters") {
		t.Error("no splitting by chapters when gluing into one file")
	}
	if got := value(args, "--audio-format"); got != "mp3" {
		t.Errorf("audio format: %q", got)
	}
}

func TestOnLine(t *testing.T) {
	j := &Job{}
	onLine(j, "ITEM|3|12|A | title with bars")
	if j.Title != "[3/12] A | title with bars" {
		t.Errorf("title: %q", j.Title)
	}
	onLine(j, "PROG|68157440|136314880|NA|1048576|65|NA|NA") // 65 MB of 130 at 1 MB/s
	if j.Progress != 50 || j.Speed != "1.0 MB/s" || j.ETA != "1:05" {
		t.Errorf("progress: %v %q %q", j.Progress, j.Speed, j.ETA)
	}
	onLine(j, "PROG|NA|NA|NA|NA|NA|NA|NA") // unknown values must not break anything
	onLine(j, "FILE|/out/My list/003 - Song.m4a")
	if len(j.Files) != 1 || j.Files[0] != "003 - Song.m4a" {
		t.Errorf("files: %v", j.Files)
	}
	onLine(j, `TRACK|{"filepath": "/out/x.m4a", "title": "Song \"1\"", "artist": "Band", "playlist_title": "List"}`)
	if len(j.tracks) != 1 || j.tracks[0].Title != `Song "1"` {
		t.Errorf("tracks: %+v", j.tracks)
	}
	onLine(j, "ERROR: [youtube] abc: Sign in to confirm you're not a bot")
	if !strings.Contains(j.Error, "sign in") {
		t.Errorf("error: %q", j.Error)
	}
}

func TestEscapes(t *testing.T) {
	if got := metaEscape("a=b;c#d\\e\nf"); got != `a\=b\;c\#d\\e f` {
		t.Errorf("metaEscape: %q", got)
	}
	if got := concatEscape("It's"); got != `It'\''s` {
		t.Errorf("concatEscape: %q", got)
	}
}

func TestExpectedSum(t *testing.T) {
	list := "02f974af9f48745988fdf9eb07ba6bd1ee85a26fd240c79ba4ffec13ed32c882  a.zip\n" +
		"64bd76725aaf89def5d78ec79ea42b713324bde7a4634e115cd958f0e8ca02d2 *b.zip\n"
	if got := expectedSum(list, "b.zip"); got != "64bd76725aaf89def5d78ec79ea42b713324bde7a4634e115cd958f0e8ca02d2" {
		t.Errorf("list: %q", got)
	}
	if got := expectedSum(list, "c.zip"); got != "" {
		t.Errorf("a file that isn't listed: %q", got)
	}
	powershell := "\r\nAlgorithm : SHA256\r\nHash      : CBA84B26E0DF5AE7F74FC66B86A95B866872A86292EBD84FA1E959927EDD93BF\r\nPath      : C:\\a\\deno.zip\r\n"
	if got := expectedSum(powershell, "deno.zip"); got != "CBA84B26E0DF5AE7F74FC66B86A95B866872A86292EBD84FA1E959927EDD93BF" {
		t.Errorf("single hash: %q", got)
	}
}

func TestCut(t *testing.T) {
	good := []struct {
		from, to        string
		section, suffix string
	}{
		{"1:20", "3:45", "*80-225", " [1m20s-3m45s]"},
		{"90", "", "*90-inf", " [1m30s-end]"},
		{"", "0:45", "*0-45", " [0s-45s]"},
		{"1:02:03", "1:05:00.5", "*3723-3900.5", " [1h02m03s-1h05m00s]"},
	}
	for _, c := range good {
		section, suffix, ok := Options{From: c.from, To: c.to}.cut()
		if !ok || section != c.section || suffix != c.suffix {
			t.Errorf("cut(%q, %q) = %q %q %v", c.from, c.to, section, suffix, ok)
		}
	}
	if _, _, ok := (Options{}).cut(); ok {
		t.Error("no times must mean no fragment")
	}
	for _, bad := range [][2]string{{"3:00", "1:00"}, {"1:75", ""}, {"abc", ""}, {"-5", ""}, {"1:2:3:4", ""}, {"1:00", "1:00"}, {"1.5:20", ""}, {"1:2.5:00", ""}} {
		if _, _, ok := cutRange(bad[0], bad[1]); ok {
			t.Errorf("cutRange(%q, %q) should be rejected", bad[0], bad[1])
		}
	}

	args := buildArgs(&Job{URL: "https://youtu.be/a", Options: Options{Mode: "audio", Format: "m4a", Split: true, From: "1:20", To: "3:45"}})
	if value(args, "--download-sections") != "*80-225" || !slices.Contains(args, "--force-keyframes-at-cuts") {
		t.Errorf("fragment args: %v", args)
	}
	if slices.Contains(args, "--split-chapters") {
		t.Error("a fragment isn't split by chapters")
	}
	if !strings.Contains(value(args, "-o"), "[1m20s-3m45s]") {
		t.Errorf("fragment name: %q", value(args, "-o"))
	}
	list := buildArgs(&Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: Options{Mode: "video", From: "1:20"}})
	if slices.Contains(list, "--download-sections") {
		t.Error("no fragments for playlists")
	}
}

func TestRetryJob(t *testing.T) {
	mu.Lock()
	saved := jobs
	jobs = []*Job{
		{ID: 1, Status: "error", Error: "HTTP Error 403: Forbidden", Progress: 40, Files: []string{"a.mp3"}, paths: []string{"/x/a.mp3"}},
		{ID: 2, Status: "done", Files: []string{"b.mp3"}},
	}
	mu.Unlock()
	defer func() { mu.Lock(); jobs = saved; mu.Unlock() }()

	retryJob(1)
	retryJob(2) // a finished download stays as it is

	mu.Lock()
	defer mu.Unlock()
	if j := jobs[0]; j.Status != "queued" || j.Error != "" || j.Progress != 0 || len(j.Files) != 0 || j.paths != nil {
		t.Errorf("failed job after retry: %+v", *j)
	}
	if jobs[1].Status != "done" || len(jobs[1].Files) != 1 {
		t.Errorf("finished job was touched: %+v", *jobs[1])
	}
}

func TestThumbURL(t *testing.T) {
	cases := map[string]string{
		"Youtube|dQw4w9WgXcQ|https://i.ytimg.com/vi_webp/dQw4w9WgXcQ/maxresdefault.webp": "https://i.ytimg.com/vi/dQw4w9WgXcQ/mqdefault.jpg",
		"Soundcloud|123|https://i1.sndcdn.com/a.jpg":                                     "https://i1.sndcdn.com/a.jpg",
		"Generic|x|javascript:alert(1)":                                                  "",
		"Generic|x|NA":                                                                   "",
		"broken":                                                                         "",
	}
	for in, want := range cases {
		if got := thumbURL(in); got != want {
			t.Errorf("thumbURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLog(t *testing.T) {
	j := &Job{}
	for _, l := range []string{
		"[youtube] Extracting URL: https://www.youtube.com/watch?v=abc",
		"[youtube] dQw4w9WgXcQ: Downloading webpage",
		"[youtube] dQw4w9WgXcQ: Downloading tv client config",
		"[youtube] dQw4w9WgXcQ: Downloading player 4fcd6e4a",
		"[info] Downloading video thumbnail 44 ...",
		`[info] Writing video thumbnail 44 to: C:\Users\Me\Downloads\YouTube\My list\01 - Song.webp`,
		"[debug] noise",
		"[download] Sleeping 5.00 seconds as required by the site...",
		`[download] Destination: C:\Users\Me\Downloads\YouTube\My list\01 - Song.webm`,
		"[download] 100% of 4.00MiB in 00:00:08 at 4.61MiB/s",
		"WARNING: something odd",
		`[ThumbnailsConvertor] Converting thumbnail "C:\Users\Me\Song.webp" to jpg`,
		"[ExtractAudio] Destination: /home/me/Downloads/YouTube/Song.mp3",
		"Deleting original file /home/me/Song.webm (pass -k to keep)",
		`[EmbedThumbnail] ffmpeg: Adding thumbnail to "/home/me/Song.mp3"`,
	} {
		onLine(j, l)
	}
	want := []string{
		"Converting to MP3",
		"Adding the cover",
	}
	if !slices.Equal(j.Log[len(j.Log)-2:], want) || j.Log[len(j.Log)-3] != "Downloading the sound" || slices.ContainsFunc(j.Log, func(l string) bool { return strings.Contains(l, "odd") }) {
		t.Errorf("log = %q", j.Log)
	}
	for _, l := range j.Log {
		if strings.ContainsAny(l, `\/`) {
			t.Errorf("a path got into the log: %q", l)
		}
	}
	if logLine("[youtube] dQw4w9WgXcQ: Downloading webpage") != "Reading the video page" ||
		logLine("[download] Sleeping 5.00 seconds as required by the site...") != "" ||
		logLine(`[Merger] Merging formats into "/x/Video.mp4"`) != "Joining the picture and the sound" {
		t.Error("friendly lines changed")
	}
	// Real yt-dlp lines that used to reach the row as raw English: the step under a title is only
	// ever one of ТЯГА's plain phrases (translated on the page), or nothing.
	for line, want := range map[string]string{
		"[youtube] dQw4w9WgXcQ: Downloading MPD manifest":                                             "Asking YouTube for the formats",
		`[ExtractAudio] Not converting audio /home/me/Song.m4a; file is already in target format m4a`: "",
		"[download] Got error: HTTP Error 403: Forbidden. Retrying fragment 12 (1/10)...":             "",
		"[youtube] dQw4w9WgXcQ: Some line yt-dlp adds next year":                                      "",
	} {
		if got := logLine(line); got != want {
			t.Errorf("logLine(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestWaiting(t *testing.T) {
	j := &Job{Speed: "1.0 MB/s"}
	onLine(j, "[download] Sleeping 5.00 seconds as required by the site...")
	if j.Wait != 5 || j.Speed != "" || j.Now != "Waiting: YouTube asks for a 5 s pause" {
		t.Errorf("during the pause: wait %d speed %q", j.Wait, j.Speed)
	}
	onLine(j, "PROG|1|10|NA|1|1|NA|NA")
	if j.Wait != 0 {
		t.Errorf("still waiting after a progress line")
	}
}

func TestProgressWholePlaylist(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio"}}
	onLine(j, "POS|7|12")
	onLine(j, "ITEM|7|12|Song")
	if j.Progress != 50 {
		t.Errorf("start of the 7th of 12: %v, want 50", j.Progress)
	}
	onLine(j, "PROG|50|100|NA|1000|5|NA|NA")
	if j.Progress != 54.166666666666664 || j.ETA != "" {
		t.Errorf("7th half done: %v (eta %q), want ~54.2 and no eta", j.Progress, j.ETA)
	}
}

func TestProgressVideoTwoFiles(t *testing.T) {
	j := &Job{Options: Options{Mode: "video"}}
	onLine(j, "ITEM|||Video")
	onLine(j, "PROG|500|1000|NA|1|1|NA|NA")
	onLine(j, "PROG|1000|1000|NA|1|1|NA|NA")
	if j.Progress != 90 {
		t.Errorf("picture done: %v, want 90", j.Progress)
	}
	onLine(j, "PROG|10|100|NA|1|1|NA|NA") // the sound starts: must not jump back
	if j.Progress < 90 || j.Progress > 91 {
		t.Errorf("sound started: %v, want ~90.1", j.Progress)
	}
	onLine(j, "PROG|100|100|NA|1|1|NA|NA")
	if j.Progress != 100 {
		t.Errorf("all done: %v, want 100", j.Progress)
	}
}

func TestNextItem(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio"}, Speed: "0.2 MB/s"}
	onLine(j, "[download] Downloading item 2 of 3")
	if j.Pos != 2 || j.Of != 3 || j.Speed != "" || j.Progress < 33.3 || j.Progress > 33.4 {
		t.Errorf("item 2 of 3: pos %d/%d speed %q progress %v", j.Pos, j.Of, j.Speed, j.Progress)
	}
}

func TestExplain(t *testing.T) {
	if got := explain("ERROR: [youtube] FAILabcdefg: unable to download video data: HTTP Error 403: Forbidden"); !strings.HasPrefix(got, "YouTube refused") {
		t.Errorf("403: %q", got)
	}
	if got := explain("ERROR: [youtube] dQw4w9WgXcQ: Video unavailable"); got != "Removed or not available." {
		t.Errorf("unavailable: %q", got)
	}
	// "Private video. Sign in if you've been granted access": private, not "sign in".
	if got := explain("ERROR: [youtube] dQw4w9WgXcQ: Private video. Sign in if you've been granted access to this video"); got != "Private video." {
		t.Errorf("private: %q", got)
	}
	if got := explain("ERROR: [generic] dQw4w9WgXcQ: Unsupported URL here"); got != "Unsupported URL here" {
		t.Errorf("other error: %q", got)
	}
}

func TestSkippedText(t *testing.T) {
	if got := skippedText("audio", 1); got != "1 track was skipped." {
		t.Errorf("%q", got)
	}
	if got := skippedText("video", 3); got != "3 videos were skipped." {
		t.Errorf("%q", got)
	}
}

func TestSpeedText(t *testing.T) {
	if speedText(52428) != "51 KB/s" || speedText(4404019) != "4.2 MB/s" {
		t.Errorf("%q %q", speedText(52428), speedText(4404019))
	}
}

// A long video in pieces: the size guess starts far too low; the pieces count is what's true.
func TestProgressFragments(t *testing.T) {
	j := &Job{Options: Options{Mode: "video"}}
	onLine(j, "ITEM|||Long video")
	onLine(j, "PROG|3000000|NA|3100000|3000000|730|10|2041") // guess says 97%, pieces say 0.5%
	if j.Progress > 1 {
		t.Errorf("piece 10 of 2041: %v%%, want ~0.4", j.Progress)
	}
	onLine(j, "PROG|900000000|NA|950000000|3000000|300|1020|2041")
	if j.Progress < 44 || j.Progress > 46 {
		t.Errorf("piece 1020 of 2041: %v%%, want ~45 (half of the picture's 90)", j.Progress)
	}
	if logLine("[hlsnative] Total fragments: 2041") != "" || logLine("[info] dQw4w9WgXcQ: Downloading m3u8 manifest") != "" {
		t.Error("piece details got into the log")
	}
}

func TestNoRepeatedStep(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio"}}
	j.addLog("[youtube] dQw4w9WgXcQ: Downloading tv client config")
	j.addLog("[youtube] [jsc:deno] Solving JS challenges using deno")
	j.addLog("[youtube] dQw4w9WgXcQ: Downloading tv player API JSON")
	j.addLog(`[VideoRemuxer] Not remuxing media file "C:\\x\\Song.mp4"; already is in target format mp4`)
	want := []string{"Asking YouTube for the formats", "Passing YouTube's check"}
	if !slices.Equal(j.Log, want) {
		t.Errorf("%q", j.Log)
	}
}

func TestFormatNumberHidden(t *testing.T) {
	j := &Job{Options: Options{Mode: "video"}}
	j.addLog(`[download] Destination: C:\\x\\Song.f299.mp4`)
	j.addLog(`[download] Destination: C:\\x\\Song.f140.m4a`)
	j.addLog("[Merger] Merging formats into \"C:\\x\\Song.mp4\"")
	j.addLog(`[download] Destination: C:\\x\\Next.f299.mp4`)
	want := []string{"Downloading the picture", "Downloading the sound", "Joining the picture and the sound", "Downloading the picture"}
	if !slices.Equal(j.Log, want) {
		t.Errorf("%q", j.Log)
	}
}

func TestLiveLine(t *testing.T) {
	j := &Job{Options: Options{Mode: "video"}}
	onLine(j, "CHAN|Pilotredsky - Topic")
	onLine(j, "PROG|327155712|NA|9000000000|3000000|300|1020|2041")
	if j.Channel != "Pilotredsky" || j.Now != "Downloading the picture · part 1 020 of 2 041 · 312 MB so far" {
		t.Errorf("channel %q, now %q", j.Channel, j.Now)
	}
	onLine(j, "[Merger] Merging formats into \"/x/V.mp4\"")
	if j.Now != "" {
		t.Errorf("live line stays after the step ended: %q", j.Now)
	}
}

func TestJSChallenge(t *testing.T) {
	if got := logLine("[youtube] [jsc:deno] Solving JS challenges using deno"); got != "Passing YouTube's check" {
		t.Errorf("%q", got)
	}
}

func TestHasSignIn(t *testing.T) {
	visit := "# Netscape HTTP Cookie File\n.youtube.com\tTRUE\t/\tTRUE\t1893456000\tVISITOR_INFO1_LIVE\tx\n"
	in := visit + "#HttpOnly_.youtube.com\tTRUE\t/\tTRUE\t1893456000\t__Secure-3PSID\ty\n"
	google := visit + ".google.com\tTRUE\t/\tTRUE\t1893456000\tSAPISID\tz\n"
	if hasSignIn([]byte(visit)) || hasSignIn([]byte(google)) || !hasSignIn([]byte(in)) {
		t.Error("hasSignIn: a visit, Google only and a YouTube sign-in told apart wrongly")
	}
}

func TestClearAndUndo(t *testing.T) {
	mu.Lock()
	saved := jobs
	jobs = []*Job{{ID: 1, Status: "done"}, {ID: 2, Status: "running"}, {ID: 3, Status: "error"}, {ID: 4, Status: "queued"}}
	mu.Unlock()
	defer func() { mu.Lock(); jobs, cleared = saved, nil; mu.Unlock() }()

	if n := clearFinished(); n != 2 {
		t.Errorf("cleared %d, want 2", n)
	}
	// A second click on Clear (a double-click) finds nothing new: Undo still brings back the first.
	if n := clearFinished(); n != 0 {
		t.Errorf("second clear: %d, want 0", n)
	}
	mu.Lock()
	jobs = append(jobs, &Job{ID: 5, Status: "queued"}) // added in between
	mu.Unlock()
	unclear()
	mu.Lock()
	defer mu.Unlock()
	var ids []int
	for _, j := range jobs {
		ids = append(ids, j.ID)
	}
	if !slices.Equal(ids, []int{1, 2, 3, 4, 5}) {
		t.Errorf("after undo: %v", ids)
	}
}

func TestAlreadyThere(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio"}, Status: "running"}
	onLine(j, `[download] C:\Users\x\Downloads\YouTube\Song.m4a has already been downloaded`)
	if !j.had || j.got {
		t.Errorf("had %v got %v", j.had, j.got)
	}
	if last := j.Log[len(j.Log)-1]; last != "Already in the folder" {
		t.Errorf("log line %q: no paths on the page", last)
	}
	onLine(j, "PROG|1|10|NA|1|1|NA|NA")
	if !j.got {
		t.Error("a progress line means something was downloaded")
	}
}

func TestFolderName(t *testing.T) {
	sep := string(filepath.Separator)
	if got := folderName(filepath.Join(sep+"home", "me", "Downloads", "YouTube")); got != "Downloads › YouTube" {
		t.Errorf("folderName = %q", got)
	}
	if got := folderName(sep + "Music"); got != "Music" {
		t.Errorf("folderName = %q", got)
	}
}

func TestSmoothSpeed(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio"}, Status: "running"}
	onLine(j, "PROG|1000000|31000000|NA|3000000|10|NA|NA")
	j.avgAt = j.avgAt.Add(-time.Second) // a second later, a dip to 100 KB/s: 28 MB left
	onLine(j, "PROG|3000000|31000000|NA|100000|280|NA|NA")
	if j.avgV < 2000000 {
		t.Errorf("one slow second pulled the average down to %.0f", j.avgV)
	}
	if j.ETA != "0:11" {
		t.Errorf("time left %q: should follow the average speed, not the dip", j.ETA)
	}
}

// The stand's SponsorBlock: ids with SPON in them have two ads, 80 s together.
func TestFakeSponsorBlock(t *testing.T) {
	t.Setenv("TYAGA_SPONSORBLOCK", "fake")
	if n, sec, _ := sponsorSegments("SPONvideo01"); n != 2 || sec != 80 {
		t.Fatalf("SPON: %d ads, %v s", n, sec)
	}
	if n, _, _ := sponsorSegments("Ab3dEf5Gh7J"); n != 0 {
		t.Fatalf("plain: %d ads", n)
	}
}

// Downloads are sorted into Видео / Аудио (Video / Audio in English); a folder that's already
// there wins, so switching the language doesn't start a second pair.
func TestTypeDir(t *testing.T) {
	root := t.TempDir()
	if got := typeDir(root, true, "ru"); got != filepath.Join(root, "Аудио") {
		t.Errorf("audio, ru: %s", got)
	}
	if got := typeDir(root, false, "en"); got != filepath.Join(root, "Video") {
		t.Errorf("video, en: %s", got)
	}
	os.Mkdir(filepath.Join(root, "Audio"), 0o755)
	if got := typeDir(root, true, "ru"); got != filepath.Join(root, "Audio") {
		t.Errorf("audio, ru, with Audio already there: %s", got)
	}
}

// The tray menu: the download now (a playlist's: its current video), and how far everything
// added since the queue was last empty is. What's over (done, failed, cancelled) counts as
// all the way, so the overall line never goes back; downloads from an earlier go don't count.
func TestTrayStatus(t *testing.T) {
	mu.Lock()
	saved, savedGo := jobs, goNow
	jobs, goNow = nil, 0
	mu.Unlock()
	defer func() { mu.Lock(); jobs, goNow = saved, savedGo; mu.Unlock() }()

	add := func(j *Job) { joinGo(j); jobs = append(jobs, j) } // as addJobs does it
	old := &Job{ID: 1, Status: "queued"}
	mu.Lock()
	add(old)
	old.Status, old.Progress = "done", 100 // an earlier go, over
	a, b, c := &Job{ID: 2, Status: "queued"}, &Job{ID: 3, Status: "queued"}, &Job{ID: 4, Status: "queued"}
	for _, j := range []*Job{a, b, c} {
		add(j)
	}
	a.Status = "cancelled"
	b.Status, b.Progress, b.Pos, b.Of, b.Title = "running", 37.5, 2, 4, "Song" // 2nd video of 4, half of it: 37.5 % of the list
	mu.Unlock()

	s := trayStatus()
	if s.Title != "Song" || s.Busy != 2 || s.N != 2 || s.Of != 3 || s.Pos != 2 || s.Count != 4 {
		t.Errorf("what's going on: %+v", s)
	}
	if math.Abs(s.All-(100+37.5+0)/3) > 0.01 || math.Abs(s.Item-50) > 0.01 {
		t.Errorf("overall %.1f (want 45.8: the cancelled one is over), this video %.1f (want 50)", s.All, s.Item)
	}
	mu.Lock()
	b.Pos, b.Progress = 3, 50.5 // the 3rd video starts: its own line from 0, the list's goes on
	mu.Unlock()
	if s := trayStatus(); s.Item > 3 || s.All < 50 {
		t.Errorf("next video: this one %.1f, overall %.1f", s.Item, s.All)
	}
}

// TestAudioNames runs the real yt-dlp (offline, on a prepared info JSON) with ТЯГА's tag rules
// and file name for a single song. A channel named like its video used to give
// "Echo Point Nova OST - Echo Point Nova OST"; a song that really is named after its artist
// (YouTube Music knows the artist) keeps both. Skipped where yt-dlp isn't installed.
func TestAudioNames(t *testing.T) {
	ytdlp, err := exec.LookPath("yt-dlp")
	if err != nil {
		t.Skip("yt-dlp is not installed")
	}
	j := &Job{URL: "https://youtu.be/abc", Options: Options{Mode: "audio"}}
	name := strings.TrimSuffix(value(buildArgs(j), "-o"), ".%(ext)s")
	cases := []struct {
		info         map[string]any
		file, artist string
	}{
		{map[string]any{"title": "Echo Point Nova OST", "uploader": "Echo Point Nova OST"}, "Echo Point Nova OST", ""},
		{map[string]any{"title": "Echo Point Nova OST", "uploader": "echo point nova OST - Topic"}, "Echo Point Nova OST", ""},
		{map[string]any{"title": "Adele - Adele", "uploader": "Someone"}, "Adele", ""},
		{map[string]any{"title": "Black Sabbath", "track": "Black Sabbath", "artist": "Black Sabbath", "uploader": "Black Sabbath - Topic"},
			"Black Sabbath - Black Sabbath", "Black Sabbath"},
		{map[string]any{"title": "Adele - Hello (Official Video)", "uploader": "AdeleVEVO"}, "Adele - Hello", "Adele"},
		{map[string]any{"title": "Hello", "uploader": "Adele"}, "Adele - Hello", "Adele"},
		{map[string]any{"title": "Song"}, "Song", ""},
		// A soundtrack uploaded track by track: the numbering is not part of the name.
		{map[string]any{"title": "Echo Point Nova OST - Track 1 - Amethyst", "uploader": "VideoGameGut5"}, "Echo Point Nova OST - Amethyst", "Echo Point Nova OST"},
		{map[string]any{"title": "Echo Point Nova OST - Track 59 - 1", "uploader": "VideoGameGut5"}, "Echo Point Nova OST - 1", "Echo Point Nova OST"},
		{map[string]any{"title": "Hollow Knight OST - 01. Enter Hallownest", "uploader": "Someone"}, "Hollow Knight OST - Enter Hallownest", "Hollow Knight OST"},
		{map[string]any{"title": "Blur - Song 2", "uploader": "Blur"}, "Blur - Song 2", "Blur"},
	}
	for _, c := range cases {
		info := map[string]any{"id": "abc123def45", "extractor": "youtube", "extractor_key": "Youtube", "_type": "video",
			"webpage_url": "https://www.youtube.com/watch?v=abc123def45", "ext": "m4a",
			"formats": []map[string]any{{"format_id": "140", "url": "https://example.invalid/a.m4a", "ext": "m4a", "acodec": "aac", "vcodec": "none"}}}
		for k, v := range c.info {
			info[k] = v
		}
		f := filepath.Join(t.TempDir(), "info.json")
		b, _ := json.Marshal(info)
		os.WriteFile(f, b, 0o644)
		args := append([]string{"--ignore-config", "--load-info-json", f, "--skip-download", "--no-warnings"}, audioTags...)
		out, err := exec.Command(ytdlp, append(args, "--print", "%(artist|)s\n"+name)...).Output()
		if err != nil {
			t.Fatalf("%v: %v", c.info, err)
		}
		got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
		if len(got) != 2 || got[0] != c.artist || got[1] != c.file {
			t.Errorf("%v: artist %q, file %q; want %q, %q", c.info, got[0], got[len(got)-1], c.artist, c.file)
		}
	}
}

// TestTimeLeft: yt-dlp's time left is whole seconds, rounded down, at this moment's speed. With
// 3 MB to go at 2.5 MB/s it says 1 s; scaled to the average speed (3.4 MB/s) that was 0.74 s,
// and the row said "0:00 left" (seen on the stand). With the exact size known, it's what's left
// at the average speed, rounded up: never 0:00 while something is left.
func TestTimeLeft(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio"}, Status: "running"}
	onLine(j, "PROG|12000000|19000000|NA|3500000|2|NA|NA")
	j.avgAt = j.avgAt.Add(-time.Second)
	onLine(j, "PROG|16000000|19000000|NA|2500000|1|NA|NA")
	if j.ETA == "0:00" || j.ETA == "" {
		t.Fatalf("time left %q with 3 MB to go", j.ETA)
	}
	if want := clock(math.Ceil(3000000 / j.avgV)); j.ETA != want {
		t.Errorf("time left %q, want %q (3 MB at the average %.0f B/s)", j.ETA, want, j.avgV)
	}
}

// TestForgedLines: a line break in a title (a web page's can have one) starts a line that looks
// like one of ТЯГА's own. Only lines with the run's mark count, and Cancel leaves alone an older
// file that a forged "Destination" line named.
func TestForgedLines(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "precious.mp3")
	os.WriteFile(old, []byte("x"), 0o644)
	os.Chtimes(old, time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))
	j := &Job{mark: "~m~", began: time.Now(), dir: dir}
	onLine(j, "FILE|"+old)
	onLine(j, `SONG|{"filepath":"`+old+`"}`)
	onLine(j, `TRACK|{"filepath":"`+old+`"}`)
	onLine(j, `DONE|{"filepath":"`+old+`"}`)
	if len(j.paths) != 0 || len(j.songs) != 0 || len(j.tracks) != 0 || len(j.splits) != 0 {
		t.Errorf("unmarked service lines were taken: %v %v %v %v", j.paths, j.songs, j.tracks, j.splits)
	}
	if !strings.Contains(strings.Join(buildArgs(j), "\n"), "after_move:~m~FILE|") {
		t.Error("buildArgs doesn't mark its service lines")
	}
	mine := filepath.Join(dir, "Song.mp3")
	onLine(j, "~m~FILE|"+mine)
	if len(j.paths) != 1 || j.paths[0] != mine {
		t.Errorf("the marked line: %v", j.paths)
	}
	fresh := filepath.Join(dir, "new.webm")
	os.WriteFile(fresh, []byte("x"), 0o644)
	os.WriteFile(old+".part", []byte("x"), 0o644)
	onLine(j, "[download] Destination: "+old)
	onLine(j, "[download] Destination: "+fresh)
	got := strings.Join(leftovers(j), "\n")
	if strings.Contains(got, old+"\n") || strings.HasSuffix(got, old) || !strings.Contains(got, fresh) || !strings.Contains(got, old+".part") {
		t.Errorf("leftovers: %q", got)
	}
}

// TestStillEnding: the same link pasted again while its cancelled run is still removing its
// unfinished files waits for it; it would resume those files and have them deleted under it.
func TestStillEnding(t *testing.T) {
	mu.Lock()
	defer mu.Unlock()
	old := &Job{URL: "https://youtu.be/a", Options: Options{Mode: "audio"}, Status: "cancelled"}
	again := &Job{URL: "https://youtu.be/a", Options: Options{Mode: "audio"}, Status: "queued"}
	other := &Job{URL: "https://youtu.be/b", Options: Options{Mode: "audio"}, Status: "queued"}
	procs[old] = &exec.Cmd{}
	defer delete(procs, old)
	if !stillEnding(again) || stillEnding(other) {
		t.Errorf("stillEnding: the same link %v, another link %v", stillEnding(again), stillEnding(other))
	}
}
