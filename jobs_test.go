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
	if got := value(args, "-S"); got != "res:720,vcodec:h264,acodec:aac" {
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

	// "For editing" is no switch any more: every video is in H.264 where YouTube has it. A page or a
	// queue.json from before may still have it, and gets the same.
	edit := &Job{URL: "https://youtu.be/abc", Options: Options{Mode: "video", Edit: true}}
	if got := value(buildArgs(edit), "-S"); got != "res,vcodec:h264,acodec:aac" {
		t.Errorf("the best quality, asked for as for editing: -S %q", got)
	}
	if o := cleanOptions(edit.Options); o.Edit {
		t.Error("the old switch is still kept")
	}

	merged := &Job{URL: "https://www.youtube.com/watch?v=a&list=RDa", List: true, mix: true,
		Options: Options{Mode: "video", Merge: true, Sponsors: true}}
	args = buildArgs(merged)
	if got := value(args, "-S"); got != "res,vcodec:h264,acodec:aac" {
		t.Errorf("a playlist as one file, the same rule: -S %q", got)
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
	onLine(j, "POS||") // a single video: no place in any list
	if j.Pos != 0 || j.Of != 0 {
		t.Errorf("a single video is %d of %d", j.Pos, j.Of)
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

// Going on with a download, yt-dlp says of what is there already that it's there. That's the row's
// own: of a video the picture, which is 90 % of it; of a playlist what it finished before.
func TestOnLineGoingOn(t *testing.T) {
	j := &Job{Options: Options{Mode: "video"}, work: filepath.FromSlash("/music/.tyaga-1a2b")}
	onLine(j, "[download] "+filepath.FromSlash("/music/.tyaga-1a2b/Song.f137.mp4")+" has already been downloaded")
	if j.part != 1 || j.Progress != 90 || len(j.paths) != 0 {
		t.Errorf("the picture is there: part %d, %.0f%%, files %q", j.part, j.Progress, j.paths)
	}
	onLine(j, "PROG|50|100|NA|1|1|NA|NA")
	if j.Progress != 95 {
		t.Errorf("half of the sound: %.0f%%", j.Progress)
	}
	mine, other := filepath.FromSlash("/music/List/1.mp4"), filepath.FromSlash("/music/List/2.mp4")
	j = &Job{List: true, mine: map[string]string{mine: "youtube aaaaaaaaaaa"}, archived: map[string][]string{"aaaaaaaaaaa": {mine}, "bbbbbbbbbbb": {other}}}
	onLine(j, "[download] aaaaaaaaaaa: One has already been recorded in the archive")
	onLine(j, "[download] bbbbbbbbbbb: Two has already been recorded in the archive")
	if len(j.paths) != 2 || !j.kept[mine] || !j.kept[other] {
		t.Errorf("files %q, of them not to be touched %v", j.paths, j.kept)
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

	args := buildArgs(&Job{URL: "https://youtu.be/a", Options: Options{Mode: "audio", Format: "m4a", Split: true, Sponsors: true, From: "1:20", To: "3:45"}})
	if value(args, "--download-sections") != "*80-225" || !slices.Contains(args, "--force-keyframes-at-cuts") {
		t.Errorf("fragment args: %v", args)
	}
	if slices.Contains(args, "--split-chapters") {
		t.Error("a fragment isn't split by chapters")
	}
	if slices.Contains(args, "--sponsorblock-remove") {
		t.Error("the ads' times are counted from the video's start, not the fragment's: the wrong part would be cut out")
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
		"[youtube] dQw4w9WgXcQ: Downloading MPD manifest":                                             "Asking YouTube about the video",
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

// yt-dlp's errors as it words them (collected from its source and from real runs), and what the
// page says instead. An order that isn't obvious: a private video also says "sign in", too many
// requests also "isn't available", a members' video "Join this channel".
func TestExplain(t *testing.T) {
	for line, want := range map[string]string{
		"ERROR: [youtube] dQw4w9WgXcQ: Private video. Sign in if you've been granted access to this video. Use --cookies-from-browser or --cookies for the authentication": saidPrivate,
		"ERROR: [youtube] dQw4w9WgXcQ: This video is private":                                                                                                                                                     saidPrivate,
		"ERROR: [youtube] dQw4w9WgXcQ: Join this channel to get access to members-only content like this video, and other exclusive perks.":                                                                       saidMembers,
		"ERROR: [youtube] dQw4w9WgXcQ: This video is available to this channel's members on level: Fan (or any higher level). Join this channel to get access to members-only content and other exclusive perks.": saidMembers,
		"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable":                                                                                                                                                         saidGone,
		"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video is no longer available because the YouTube account associated with this video has been terminated.":                                          saidGone,
		"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video has been removed by the uploader":                                                                                                            saidGone,
		"ERROR: [youtube] dQw4w9WgXcQ: This video is not available":                                                                                                                                               saidGone,
		"ERROR: [youtube:tab] PLx: YouTube said: The playlist does not exist.":                                                                                                                                    saidNoList,
		"ERROR: [youtube:tab] PLx: YouTube said: This playlist is private.":                                                                                                                                       saidNoList,
		"ERROR: [youtube:tab] PLx: This playlist type is unviewable.":                                                                                                                                             saidNoList,
		"ERROR: [youtube:tab] @nobody: YouTube said: This channel does not exist.":                                                                                                                                saidNoList,
		"ERROR: [youtube:tab] @nobody: Unable to download webpage: HTTP Error 404: Not Found (caused by <HTTPError 404: Not Found>)":                                                                              saidNoList,
		"ERROR: [youtube:tab] UCx: YouTube said: This account has been terminated for violating YouTube's Community Guidelines.":                                                                                  saidNoList,
		"ERROR: [youtube:tab] @name: This channel does not have a shorts tab":                                                                                                                                     saidNoTab,
		"ERROR: [youtube] dQw4w9WgXcQ: The uploader has not made this video available in your country\nYou might want to use a VPN":                                                                               saidCountry,
		"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video contains content from SME, who has blocked it in your country on copyright grounds":                                                          saidCountry,
		"ERROR: [vimeo] 1: This video is not available from your location due to geo restriction":                                                                                                                 saidCountry,
		"ERROR: [youtube] dQw4w9WgXcQ: Please sign in":                                                                                                                                                            explain("Sign in"),
		"ERROR: [youtube] dQw4w9WgXcQ: Premieres in 3 hours":                                                                                                                                                      saidUpcoming,
		"ERROR: [youtube] dQw4w9WgXcQ: This live event will begin in 2 days.":                                                                                                                                     saidUpcoming,
		"ERROR: [youtube] dQw4w9WgXcQ: Unable to download API page: HTTP Error 429: Too Many Requests (caused by <HTTPError 429: Too Many Requests>)":                                                             saidTooMany,
		"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This content isn't available, try again later. The current session has been rate-limited by YouTube for up to an hour.":                                 saidTooMany,
		"ERROR: unable to download video data: HTTP Error 403: Forbidden":                                                                                                                                         saidRefused,
		"ERROR: \r[download] Got error: HTTP Error 403: Forbidden. Giving up after 10 retries":                                                                                                                    saidRefused,
		"ERROR: [youtube] a: Unable to download API page: HTTPSConnection(host='www.youtube.com', port=443): Failed to resolve 'www.youtube.com' ([Errno -3] Temporary failure in name resolution)":               saidOffline,
		"ERROR: [youtube] a: Unable to download API page: HTTPSConnection(host='www.youtube.com', port=443): Failed to resolve 'www.youtube.com' ([Errno 11001] getaddrinfo failed)":                              saidOffline,
		"ERROR: [generic] x: Unable to download webpage: HTTPConnection(host='127.0.0.1', port=1): Failed to establish a new connection: [Errno 111] Connection refused":                                          saidOffline,
		"ERROR: [generic] x: Unable to download webpage: HTTPConnectionPool(host='127.0.0.1', port=1): Read timed out. (read timeout=2.0)":                                                                        saidOffline,
		"ERROR: unable to download video data: ('Connection aborted.', ConnectionResetError(10054, 'Удаленный хост принудительно разорвал существующее подключение', None, 10054, None))":                         saidOffline,
		"ERROR: [generic] x: Unable to download webpage: [WinError 10060] Попытка установить соединение была безуспешной":                                                                                         saidOffline,
		"ERROR: [youtube] a: Unable to download webpage: ('Unable to connect to proxy', OSError('Tunnel connection failed: 403 Forbidden'))":                                                                      saidOffline,
		"ERROR: unable to download video data: 1048576 bytes read, 9437184 more expected":                                                                                                                         saidOffline,
		"ERROR: unable to write data: [Errno 28] No space left on device":                                                                                                                                         saidFull,
		"OSError: [Errno 28] No space left on device":                                                                                                                                                             saidFull,
		"ERROR: unable to write data: [WinError 112] Недостаточно места на диске":                                                                                                                                 saidFull,
		"ERROR: Unable to create directory: [Errno 13] Permission denied: '/music/x'":                                                                                                                             saidNoWrite,
		"PermissionError: [Errno 13] Permission denied: 'C:\\\\Music\\\\Song.webp'":                                                                                                                               saidNoWrite,
		"ERROR: unable to open for writing: [Errno 30] Read-only file system: '/x/Song.webm.part'":                                                                                                                saidNoWrite,
		"ERROR: Unsupported URL: https://example.com/":                                                                                                                                                            saidNoPage,
		"ERROR: [youtube] dQw4w9WgXcQ: Requested format is not available. Use --list-formats for a list of available formats":                                                                                     saidChanged,
		"ERROR: Postprocessing: Conversion failed!":                                                                                                                                                               saidUnknown,
		"ERROR: Could not copy Chrome cookie database. See  https://github.com/yt-dlp/yt-dlp/issues/7271  for more info":                                                                                          saidUnknown,
	} {
		if got := explain(line); got != want {
			t.Errorf("%s\n got %q, want %q", line, got, want)
		}
	}
}

// Another site's refusal isn't YouTube's; a YouTube player on another site's page is.
func TestWhy(t *testing.T) {
	refused := "ERROR: unable to download video data: HTTP Error 403: Forbidden"
	for link, want := range map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ":   saidRefused,
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ": saidRefused,
		"https://youtu.be/dQw4w9WgXcQ":                  saidRefused,
		"https://vimeo.com/76979871":                    saidUnknown,
		"https://notyoutube.com/watch?v=dQw4w9WgXcQ":    saidUnknown,
	} {
		if got := (&Job{URL: link}).why(refused); got != want {
			t.Errorf("%s: %q, want %q", link, got, want)
		}
	}
	page := &Job{URL: "https://example.com/post"}
	if got := page.why("ERROR: [youtube] dQw4w9WgXcQ: Please sign in"); !asksSignIn(got) {
		t.Errorf("a YouTube video on another page: %q", got)
	}
	if got := page.why("ERROR: [vimeo] 1: This video is private"); got != saidPrivate {
		t.Errorf("a text that doesn't name YouTube fits any site: %q", got)
	}
	if got := page.why("ERROR: [generic] Unable to download webpage: Failed to resolve 'example.com' ([Errno -2] Name or service not known)"); got != saidNoSite {
		t.Errorf("another site doesn't answer: %q", got)
	}
}

// How long a whole playlist has left: measured on the videos downloaded in this run, once there
// are three, and worked out anew only when one is finished.
func TestPlaylistLeft(t *testing.T) {
	j := &Job{List: true}
	one := func(n, of int, took time.Duration, downloaded bool) int {
		onLine(j, fmt.Sprintf("[download] Downloading item %d of %d", n, of))
		if downloaded {
			onLine(j, "PROG|400|1000|NA|1|1|NA|NA")
		} else {
			onLine(j, "[download] /music/Song.mp3 has already been downloaded")
		}
		j.itemAt = j.itemAt.Add(-took)
		onLine(j, "FILE|/music/Song.mp3")
		return j.Left
	}
	for i, c := range []struct {
		took       time.Duration
		downloaded bool
		left       int
	}{
		{20 * time.Second, true, 0},
		{time.Hour, false, 0}, // it was in the folder: says nothing about the others
		{30 * time.Second, true, 0},
		{40 * time.Second, true, 6 * 30}, // three of them, 30 s on average; six are left
		{70 * time.Second, true, 5 * 40},
		{40 * time.Second, true, 4 * 40},
		{40 * time.Second, true, 3 * 40},
		{40 * time.Second, true, 2 * 40},
		{40 * time.Second, true, 0}, // one left: it has its own numbers
		{40 * time.Second, true, 0},
	} {
		if got := one(i+1, 10, c.took, c.downloaded); got != c.left {
			t.Errorf("after video %d: %d s left, want %d", i+1, got, c.left)
		}
	}

	// Of ten videos, five are in the archive: they're skipped, and take no time.
	j = &Job{List: true, archived: map[string][]string{"a": {"/m/a"}, "b": {"/m/b"}, "c": {"/m/c"}, "d": {"/m/d"}, "e": {"/m/e"}}}
	onLine(j, "[download] a: Song has already been recorded in the archive")
	for i := range 3 {
		one(i+2, 10, 10*time.Second, true)
	}
	if want := (10 - 4 - 4) * 10; j.Left != want {
		t.Errorf("with four more to skip: %d s left, want %d", j.Left, want)
	}
}

// Retry of a playlist glued into one file replaces that file, also when YouTube refused first and
// ТЯГА asked again by itself.
func TestRedoKept(t *testing.T) {
	mu.Lock()
	defer mu.Unlock()
	saved := goNow
	defer func() { goNow = saved }()
	j := &Job{List: true, URL: "https://www.youtube.com/playlist?list=PLx", Options: Options{Merge: true}, Status: "done", Error: "1 track was skipped.",
		paths: []string{"/music/All.mp3"}, glued: &gluedFile{Path: "/music/All.mp3"}}
	requeue(j)
	j.Status = "running"
	if !j.tryAgain() || j.glued == nil || j.glued.Path != "/music/All.mp3" {
		t.Errorf("after a refusal: %v", j.glued)
	}
	j.notUntil = time.Now().Add(time.Hour)
	j.Status, j.paths = "cancelled", []string{"/music/All/001 - Song.mp3"} // stopped with one piece there
	requeue(j)
	if j.glued == nil || j.glued.Path != "/music/All.mp3" {
		t.Errorf("after it was stopped halfway: %v", j.glued)
	}
}

// The picture of a playlist that waits: its first video that will be downloaded.
func TestFirstPicture(t *testing.T) {
	es := []Entry{{ID: "aaaaaaaaaaa", Gone: true}, {ID: "bbbbbbbbbbb"}, {ID: "ccccccccccc"}}
	pic := func(id string) string { return "https://i.ytimg.com/vi/" + id + "/mqdefault.jpg" }
	if got := firstPicture(es, nil); got != pic("bbbbbbbbbbb") {
		t.Errorf("all: %q", got)
	}
	if got := firstPicture(es, []string{"ccccccccccc"}); got != pic("ccccccccccc") {
		t.Errorf("only the third picked: %q", got)
	}
	if got := firstPicture([]Entry{{ID: "76979871"}}, nil); got != "" {
		t.Errorf("another site's: %q", got)
	}

	link := "https://www.youtube.com/playlist?list=PLwithpicture"
	factsMu.Lock()
	factsCache[link] = Facts{Kind: "list", ListTitle: "All of it", Entries: es}
	factsMu.Unlock()
	defer func() { factsMu.Lock(); delete(factsCache, link); factsMu.Unlock() }()
	theseJobs(t)
	addJobs([]string{link}, Options{Mode: "audio", Format: "mp3"})
	mu.Lock()
	defer mu.Unlock()
	if len(jobs) != 1 || jobs[0].Thumb != pic("bbbbbbbbbbb") || jobs[0].Title != "All of it" {
		t.Errorf("in the list: %+v", jobs[0])
	}
}

// Of several errors the row says the one a person can do something about, and counts a skipped
// video once: a refused fragment is two lines, the second of which says nothing.
func TestErrorLines(t *testing.T) {
	j := &Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true}
	for _, l := range []string{
		"[download] Downloading item 1 of 3",
		"ERROR: \r[download] Got error: HTTP Error 403: Forbidden. Giving up after 10 retries",
		"ERROR: fragment 3 not found, unable to continue",
		"[download] Downloading item 2 of 3",
		"ERROR: Postprocessing: Conversion failed!",
	} {
		onLine(j, l)
	}
	if j.Error != saidRefused || !strings.Contains(j.ErrorRaw, "403") || !slices.Equal(j.whys, []string{saidRefused, saidUnknown}) {
		t.Errorf("%q (%q), skipped: %q; want the refusal, then not known why", j.Error, j.ErrorRaw, j.whys)
	}
}

func TestSkippedText(t *testing.T) {
	for _, c := range []struct {
		mode string
		whys []string
		want string
	}{
		{"audio", []string{saidPrivate}, "1 track was skipped: private."},
		{"video", []string{saidPrivate, saidPrivate, saidPrivate}, "3 videos were skipped: private."},
		{"audio", []string{saidGone, saidGone}, "2 tracks were skipped: removed or not available."},
		{"video", []string{saidMembers}, "1 video was skipped: only for the channel's members."},
		{"video", []string{saidCountry}, "1 video was skipped: not available in your country."},
		{"video", []string{saidUpcoming}, "1 video was skipped: not out yet."},
		{"video", []string{saidRefused}, "1 video was skipped. " + saidRefused},
		{"audio", []string{saidUnknown, saidUnknown}, "2 tracks were skipped. Copy the error to see the details."},
		{"audio", []string{saidPrivate, saidGone, saidPrivate}, "3 tracks were skipped."},
	} {
		if got := skippedText(c.mode, c.whys); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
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
	want := []string{"Asking YouTube about the video", "Passing YouTube's check"}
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

// "Clear finished": only what has its file. The rest can still be tried again.
func TestClearDone(t *testing.T) {
	mu.Lock()
	saved := jobs
	jobs = []*Job{{ID: 1, Status: "done"}, {ID: 2, Status: "running"}, {ID: 3, Status: "error"}, {ID: 4, Status: "cancelled", Stopped: true}, {ID: 5, Status: "queued"}}
	mu.Unlock()
	defer func() { mu.Lock(); jobs, cleared = saved, nil; mu.Unlock() }()
	if n := clearDone(); n != 1 {
		t.Errorf("cleared %d, want 1", n)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(jobs) != 4 || jobs[0].ID != 2 {
		t.Errorf("left: %d rows", len(jobs))
	}
}

// Left by an older ТЯГА, a download goes on in the downloads folder itself: what it finds there isn't
// this row's.
func TestAlreadyThere(t *testing.T) {
	j := &Job{Options: Options{Mode: "audio"}, Status: "running", inPlace: true}
	song := filepath.Join(t.TempDir(), "Song.m4a")
	onLine(j, `[download] `+song+` has already been downloaded`)
	if !j.there[song] || len(j.paths) != 0 {
		t.Errorf("there %v, paths %v", j.there, j.paths)
	}
	if last := j.Log[len(j.Log)-1]; last != "Already in the folder" {
		t.Errorf("log line %q: no paths on the page", last)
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
	for id, want := range map[string]Facts{"SPONvideo01": {Ads: 2, AdsSec: 80}, "Ab3dEf5Gh7J": {}} {
		var f Facts
		if f.mark(sponsorSegments(id)); f.Ads != want.Ads || f.AdsSec != want.AdsSec {
			t.Errorf("%s: %d ads, %v s; want %d, %v", id, f.Ads, f.AdsSec, want.Ads, want.AdsSec)
		}
	}
}

// What the card promises is what yt-dlp cuts, and SponsorBlock's silence isn't "nothing to cut": the page
// then left the cutting off.
func TestSponsorBlockAnswers(t *testing.T) {
	t.Setenv("TYAGA_SPONSORBLOCK", "")
	was := sponsorBlock
	defer func() { sponsorBlock = was }()
	for _, c := range []struct {
		what          string
		status        int
		body          string
		n             int
		sec, offtopic float64
	}{
		{"an ad and an intro", 200, `[{"segment":[30,50],"category":"sponsor","videoDuration":250},{"segment":[0,12.5],"category":"music_offtopic"}]`, 1, 20, 12.5},
		{"an ad inside the outro", 200, `[{"segment":[220,250],"category":"music_offtopic"},{"segment":[230,245],"category":"selfpromo"}]`, 1, 15, 15},
		{"marked on a shorter cut of it", 200, `[{"segment":[0,12],"category":"music_offtopic","videoDuration":248.6}]`, 0, 0, 0},
		{"a long part, a little off", 200, `[{"segment":[0,60],"category":"music_offtopic","videoDuration":248.6}]`, 0, 0, 60},
		{"nothing is marked", 404, "Not Found", 0, 0, 0},
		{"it's down", 503, "", -1, 0, 0},
		{"not its answer", 200, "<html>", -1, 0, 0},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(c.status)
			io.WriteString(w, c.body)
		}))
		sponsorBlock = srv.URL
		f := Facts{Duration: 250}
		if f.mark(sponsorSegments("dQw4w9WgXcQ")); f.Ads != c.n || f.AdsSec != c.sec || f.Offtopic != c.offtopic {
			t.Errorf("%s: %d ads, %v s, %v s of talking; want %d, %v, %v", c.what, f.Ads, f.AdsSec, f.Offtopic, c.n, c.sec, c.offtopic)
		}
		srv.Close()
	}
}

// A link SponsorBlock was silent about is asked about again when it's pasted again, without another look.
func TestSponsorBlockAskedAgain(t *testing.T) {
	const link = "https://www.youtube.com/watch?v=SILENTthen1"
	t.Setenv("TYAGA_SPONSORBLOCK", "")
	was := sponsorBlock
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"segment":[0,15],"category":"music_offtopic"}]`)
	}))
	defer srv.Close()
	factsMu.Lock()
	factsCache[link] = Facts{ID: "SILENTthen1", Kind: "video", Duration: 200, Ads: -1}
	factsMu.Unlock()
	defer func() {
		sponsorBlock = was
		factsMu.Lock()
		delete(factsCache, link)
		factsMu.Unlock()
	}()
	sponsorBlock = "http://127.0.0.1:1"
	if f := inspect(link); f.Ads != -1 || f.Duration != 200 {
		t.Errorf("still silent: %+v", f)
	}
	sponsorBlock = srv.URL
	inspect(link)
	sponsorBlock = "http://127.0.0.1:1"
	if f := inspect(link); f.Ads != 0 || f.Offtopic != 15 {
		t.Errorf("it answered: %d ads, %v s of talking; want 0, 15", f.Ads, f.Offtopic)
	}
}

// Talking in a music video counts as something to cut however short it is; in the video it stays.
func TestCutsShortTalking(t *testing.T) {
	const link = "https://youtu.be/TALKING0012"
	factsMu.Lock()
	factsCache[link] = Facts{ID: "TALKING0012", Kind: "video", Offtopic: 12}
	factsMu.Unlock()
	defer func() { factsMu.Lock(); delete(factsCache, link); factsMu.Unlock() }()
	for mode, want := range map[string]bool{"audio": true, "video": false} {
		if j := (&Job{URL: link, Options: Options{Mode: mode, Sponsors: true}}); j.cutsAds() != want {
			t.Errorf("%s: something is cut: %t, want %t", mode, !want, want)
		} else if got := slices.Contains(buildArgs(j), "--sponsorblock-remove"); got != want {
			t.Errorf("%s: yt-dlp is asked to cut: %t, want %t", mode, got, want)
		}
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
	b.Status, b.Progress, b.Pos, b.Of, b.Title = "running", 37.5, 2, 4, "[2/4] Song" // 2nd video of 4, half of it: 37.5 % of the list
	b.List, b.ListTitle = true, "My list"
	mu.Unlock()

	s := trayStatus()
	if s.Title != "My list" || s.Item != "Song" || s.Busy != 2 || s.Running != 1 || s.N != 2 || s.Of != 3 || s.Pos != 2 || s.Count != 4 {
		t.Errorf("what's going on: %+v", s)
	}
	if math.Abs(s.All-(100+37.5+0)/3) > 0.01 || s.Progress != 37.5 {
		t.Errorf("overall %.1f (want 45.8: the cancelled one is over), the playlist %.1f (want 37.5)", s.All, s.Progress)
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
// like one of ТЯГА's own. Only lines with the run's mark count.
func TestForgedLines(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "precious.mp3")
	j := &Job{mark: "~m~", dir: dir}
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
}

// A download waits while another one is making the same files, running or still ending: of the same
// playlist or video in the same format, however it's linked. The others go ahead.
func TestFilesBusy(t *testing.T) {
	mu.Lock()
	defer mu.Unlock()
	m4a, mp3, video := Options{Mode: "audio", Format: "m4a"}, Options{Mode: "audio", Format: "mp3"}, Options{Mode: "video"}
	one, piece := m4a, video
	one.Merge = true
	piece.From, piece.To = "0:10", "0:20"
	for _, c := range []struct {
		what         string
		first, again *Job
		wait         bool
	}{
		{"a video twice", &Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: video}, &Job{URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=5", Options: video}, true},
		{"its sound as well", &Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: video}, &Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: m4a}, false},
		{"a piece of it as well", &Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: video}, &Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: piece}, false},
		{"another video", &Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: video}, &Job{URL: "https://youtu.be/dQw4w9WgXcR", Options: video}, false},
		{"another site's link twice", &Job{URL: "https://vimeo.com/76979871", Options: video}, &Job{URL: "https://vimeo.com/76979871", Options: video}, true},
		{"a playlist as one file and as songs", &Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: one}, &Job{URL: "https://music.youtube.com/watch?v=dQw4w9WgXcQ&list=PLx", List: true, Options: m4a}, true},
		{"a playlist in two formats", &Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: one}, &Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: mp3}, false},
		{"two playlists", &Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: m4a}, &Job{URL: "https://www.youtube.com/playlist?list=PLy", List: true, Options: m4a}, false},
		{"one channel twice", &Job{URL: "https://www.youtube.com/@name/videos", List: true, Options: m4a}, &Job{URL: "https://www.youtube.com/@name/videos", List: true, Options: m4a}, true},
		{"a playlist and a video of it", &Job{URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PLx", List: true, Options: m4a}, &Job{URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PLx", Options: m4a}, false},
	} {
		for _, status := range []string{"running", "cancelled"} {
			c.first.Status = status
			procs[c.first] = &exec.Cmd{}
			if got := filesBusy(c.again); got != c.wait {
				t.Errorf("%s, the first %s: waits: %v", c.what, status, got)
			}
			delete(procs, c.first)
		}
	}
}
