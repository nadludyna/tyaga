package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestEditJob: the pencil on a finished row. A song and a video get the title and the author
// typed in, in their tags and their file names, and keep the rest (the cover, the picture, the
// year); a playlist of several files, a file that's gone and an empty title are refused.
func TestEditJob(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe is not installed")
	}
	tools.ffmpeg = ffmpeg
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command(ffmpeg, append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	pic := filepath.Join(dir, "pic.jpg")
	run("-f", "lavfi", "-i", "color=c=red:s=64x64", "-frames:v", "1", pic)
	song := func(name string) string {
		p := filepath.Join(dir, name)
		run("-f", "lavfi", "-i", "sine=d=1", "-i", pic, "-map", "0:a", "-map", "1:v", "-c:v", "copy", "-disposition:v:0", "attached_pic",
			"-id3v2_version", "3", "-metadata", "artist=VideoGameGut5", "-metadata", "title=amethyst", "-metadata", "date=2024", p)
		return p
	}
	video := func(name string) string {
		p := filepath.Join(dir, name)
		run("-f", "lavfi", "-i", "testsrc=d=1:s=64x64:r=5", "-f", "lavfi", "-i", "sine=d=1", "-i", pic,
			"-map", "0:v", "-map", "1:a", "-map", "2:v", "-c:v:0", "mpeg4", "-c:v:1", "copy", "-disposition:v:1", "attached_pic",
			"-metadata", "artist=Some Channel", "-metadata", "title=how to tie a knot", "-metadata", "date=2024", p)
		return p
	}
	show := func(p string) string {
		out, _ := exec.Command(ffprobe, "-v", "error", "-show_entries", "format_tags=artist,title,date:stream=codec_type:stream_disposition=attached_pic",
			"-of", "default=nw=1", p).Output()
		return strings.ToLower(string(out))
	}
	has := func(p string, want ...string) {
		t.Helper()
		got := show(p)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in\n%s", filepath.Base(p), w, got)
			}
		}
	}
	mu.Lock()
	saved := jobs
	jobs = nil
	mu.Unlock()
	defer func() { mu.Lock(); jobs = saved; mu.Unlock() }()
	add := func(j *Job, paths ...string) *Job {
		j.Status, j.paths = "done", paths
		for _, p := range paths {
			j.Files = append(j.Files, filepath.Base(p))
		}
		mu.Lock()
		j.ID = len(jobs) + 1
		jobs = append(jobs, j)
		if len(paths) == 1 {
			j.Tags = fileTags(paths[0], j.Title)
		}
		mu.Unlock()
		return j
	}

	// A song: what the file says is what the pencil starts from.
	a := add(&Job{Options: Options{Mode: "audio", Format: "mp3"}, Title: "amethyst", Channel: "VideoGameGut5"}, song("VideoGameGut5 - amethyst.mp3"))
	if a.Tags == nil || a.Tags.Artist != "VideoGameGut5" || a.Tags.Title != "amethyst" {
		t.Fatalf("the song's tags read as %+v", a.Tags)
	}
	if msg := editJob(a.ID, "  Amethyst ", "Floating\nDoor"); msg != "" {
		t.Fatalf("the song: %s", msg)
	}
	if a.Files[0] != "Floating Door - Amethyst.mp3" || a.Title != "Amethyst" || a.Channel != "Floating Door" || *a.Tags != (fileTag{"Floating Door", "Amethyst"}) {
		t.Errorf("the song's row: %q %q %q %+v", a.Files[0], a.Title, a.Channel, a.Tags)
	}
	has(a.paths[0], "tag:artist=floating door", "tag:title=amethyst", "tag:date=2024", "attached_pic=1")
	if fileExists(filepath.Join(dir, "VideoGameGut5 - amethyst.mp3")) {
		t.Error("the song's old file is still there")
	}
	// No author: the file is named by the title alone, and the row has none either.
	if msg := editJob(a.ID, "Amethyst", ""); msg != "" || a.Files[0] != "Amethyst.mp3" || a.Channel != "" {
		t.Errorf("without an author: %q %q, on the row %q", msg, a.Files[0], a.Channel)
	}
	// Nothing changed: the file is left alone.
	before, _ := os.Stat(a.paths[0])
	if msg := editJob(a.ID, "Amethyst", ""); msg != "" {
		t.Errorf("unchanged: %s", msg)
	}
	if after, _ := os.Stat(a.paths[0]); !after.ModTime().Equal(before.ModTime()) {
		t.Error("an unchanged file was rewritten")
	}

	// A video: named by its title; the picture, the sound and the cover stay, in that order.
	v := add(&Job{Options: Options{Mode: "video"}, Title: "how to tie a knot", Channel: "Some Channel"}, video("how to tie a knot.mp4"))
	if msg := editJob(v.ID, "Bowline: step by step", "Knots"); msg != "" {
		t.Fatalf("the video: %s", msg)
	}
	if v.Files[0] != "Bowline_ step by step.mp4" {
		t.Errorf("the video's file: %q", v.Files[0])
	}
	has(v.paths[0], "tag:artist=knots", "tag:title=bowline: step by step", "tag:date=2024",
		"codec_type=video\ndisposition:attached_pic=0\ncodec_type=audio\ndisposition:attached_pic=0\ncodec_type=video\ndisposition:attached_pic=1")

	// A cut piece keeps its times in the name; a playlist's file keeps its number.
	c := add(&Job{Options: Options{Mode: "audio", Format: "mp3", From: "0:10", To: "0:20"}, Title: "amethyst"}, song("VideoGameGut5 - amethyst [10s-20s].mp3"))
	if msg := editJob(c.ID, "Amethyst", "Floating Door"); msg != "" || c.Files[0] != "Floating Door - Amethyst [10s-20s].mp3" {
		t.Errorf("a cut piece: %q %q", msg, c.Files[0])
	}
	l := add(&Job{Options: Options{Mode: "audio", Format: "mp3"}, List: true, Title: "[1/1] amethyst"}, song("001 - amethyst.mp3"))
	if msg := editJob(l.ID, "Amethyst", "Floating Door"); msg != "" || l.Files[0] != "001 - Amethyst.mp3" {
		t.Errorf("a playlist's file: %q %q", msg, l.Files[0])
	}
	// A name that's taken: the other file is not overwritten.
	taken := song("Floating Door - Opal.mp3")
	o := add(&Job{Options: Options{Mode: "audio", Format: "mp3"}, Title: "amethyst"}, song("amethyst.mp3"))
	if msg := editJob(o.ID, "Opal", "Floating Door"); msg != "" || o.Files[0] != "Floating Door - Opal (2).mp3" {
		t.Errorf("a taken name: %q %q", msg, o.Files[0])
	}
	has(taken, "tag:title=amethyst")

	// A title with a path in it stays a name: the file doesn't leave its folder.
	sub := filepath.Join(dir, "sub")
	os.Mkdir(sub, 0o755)
	in := add(&Job{Options: Options{Mode: "video"}, Title: "how to tie a knot"}, video(filepath.Join("sub", "knot.mp4")))
	for _, title := range []string{"../../out", `..\..\out`, "/etc/out", ".."} {
		if msg := editJob(in.ID, title, "../Knots"); msg != "" || filepath.Dir(in.paths[0]) != sub || !fileExists(in.paths[0]) {
			t.Errorf("the title %q: %q, the file is at %q", title, msg, in.paths[0])
		}
	}

	// Refused, and the file untouched.
	if msg := editJob(o.ID, " ", "Floating Door"); msg == "" {
		t.Error("an empty title was taken")
	}
	two := add(&Job{Options: Options{Mode: "audio", Format: "mp3"}, List: true}, song("002 - a.mp3"), song("003 - b.mp3"))
	if two.Tags != nil || editJob(two.ID, "A", "B") == "" {
		t.Error("a playlist of two files was edited")
	}
	gone := add(&Job{Options: Options{Mode: "audio", Format: "mp3"}, Title: "amethyst"}, song("gone.mp3"))
	os.Remove(gone.paths[0])
	if msg := editJob(gone.ID, "A", "B"); !strings.Contains(msg, "isn't there") {
		t.Errorf("a file that's gone: %q", msg)
	}
	if msg := editJob(999, "A", "B"); msg == "" {
		t.Error("a download that isn't in the list was edited")
	}
}

// TestEditKeepsLyrics: the pencil on a song with lyrics. The plain lyrics stay in the MP3's
// lyrics frame (USLT), not in a user-defined field no player shows (ffmpeg's copy turned them
// into one), and the timed ones in the .lrc follow the song to its new name.
func TestEditKeepsLyrics(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe is not installed")
	}
	tools.ffmpeg = ffmpeg
	dir := t.TempDir()
	p := filepath.Join(dir, "VideoGameGut5 - amethyst.mp3")
	if out, err := exec.Command(ffmpeg, "-v", "error", "-y", "-f", "lavfi", "-i", "sine=d=1", "-id3v2_version", "3",
		"-metadata", "artist=VideoGameGut5", "-metadata", "title=amethyst", p).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if !putLyrics("", p, &lyrics{Plain: "la la la", Synced: "[00:00.50] la la la", Sec: 1}, 1) {
		t.Fatal("no lyrics went in")
	}
	mu.Lock()
	saved := jobs
	j := &Job{ID: 1, Options: Options{Mode: "audio", Format: "mp3"}, Status: "done", paths: []string{p}, Files: []string{filepath.Base(p)}}
	j.Tags = fileTags(p, "amethyst")
	jobs = []*Job{j}
	mu.Unlock()
	defer func() { mu.Lock(); jobs = saved; mu.Unlock() }()

	if msg := editJob(1, "Amethyst", "Floating Door"); msg != "" {
		t.Fatal(msg)
	}
	b, _ := os.ReadFile(j.paths[0])
	_, frames, _, ok := readID3(b)
	if !ok {
		t.Fatal("the edited song's tag can't be read")
	}
	uslt, txxx := 0, 0
	for _, f := range frames {
		switch f.id {
		case "USLT":
			uslt++
			if !strings.Contains(string(f.body), "l\x00a\x00 \x00l\x00a\x00") {
				t.Errorf("the lyrics frame holds %q", f.body)
			}
		case "TXXX":
			if strings.Contains(strings.ToLower(txxxName(f.body)), "lyrics") {
				txxx++
			}
		}
	}
	if uslt != 1 || txxx != 0 {
		t.Errorf("after the pencil: %d lyrics frames, %d lyrics fields (want 1 and 0)", uslt, txxx)
	}
	has := fileTags(j.paths[0], "")
	if has == nil || has.Title != "Amethyst" || has.Artist != "Floating Door" {
		t.Errorf("the tags read %+v", has)
	}
	if !fileExists(filepath.Join(dir, "Floating Door - Amethyst.lrc")) || fileExists(filepath.Join(dir, "VideoGameGut5 - amethyst.lrc")) {
		t.Error("the .lrc didn't follow the song to its new name")
	}
}

// TestRetryDuringEdit: Retry on a row whose pencil is saving (a playlist of one file with a
// skipped video has both) waits for the save; it used to empty the row's files under the save,
// which then crashed.
func TestRetryDuringEdit(t *testing.T) {
	mu.Lock()
	saved, savedTool := jobs, tools.ytdlp
	j := &Job{ID: 1, Options: Options{Mode: "audio", Format: "mp3"}, List: true, Status: "done", Error: "1 video was skipped.",
		paths: []string{"x.mp3"}, Files: []string{"x.mp3"}, Tags: &fileTag{Title: "x"}, editing: true}
	jobs = []*Job{j}
	tools.ytdlp = "" // nothing starts
	mu.Unlock()
	defer func() { mu.Lock(); jobs, tools.ytdlp = saved, savedTool; mu.Unlock() }()
	retryJob(1)
	mu.Lock()
	defer mu.Unlock()
	if j.Status != "done" || len(j.paths) != 1 {
		t.Errorf("Retry during the pencil's save: %s with %d files", j.Status, len(j.paths))
	}
}
