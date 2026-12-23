package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// desk stands in for the desktop: what opens a file, shows it in its folder and copies it only write
// down what they were told. asked returns that and forgets it.
func desk(t *testing.T) (asked func() string) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	for _, name := range []string{"dbus-send", "xdg-open", "wl-copy"} {
		script := "#!/bin/sh\n" + `echo "${0##*/} $*" >> ` + log + "\n"
		if name == "wl-copy" {
			script = "#!/bin/sh\ncat >> " + log + "\n"
		}
		os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("WAYLAND_DISPLAY", "stand-in")
	return func() string {
		b, _ := os.ReadFile(log)
		os.Remove(log)
		return string(b)
	}
}

func isGone(j *Job) bool {
	mu.Lock()
	defer mu.Unlock()
	return j.Gone
}

// A finished file that was moved or deleted since: whoever asks for it is told, and the row says so
// until it's found again. Retry downloads what's missing, and only that.
func TestGone(t *testing.T) {
	music, _, runs := shelf(t, `
for i in 1 2 3; do
	skips $id$i && continue
	echo $i >> "$0.fetched"
	take $i "$home/My list/00$i - Song.mp3"; made $id$i "$home/My list/00$i - Song.mp3"
done
`)
	asked := desk(t)
	for i := range 3 {
		sound(t, fmt.Sprint(i+1), 400+100*i)
	}
	j := run(t, mp3, "https://www.youtube.com/playlist?list=PLx")[0]
	const all = "done 001 - Song.mp3 | 002 - Song.mp3 | 003 - Song.mp3"
	wantRow(t, "downloaded", j, all)
	mu.Lock()
	paths := slices.Clone(j.paths)
	mu.Unlock()
	link := func(p string) string { return (&url.URL{Scheme: "file", Path: p}).String() + "\r\n" }

	askPage(t, "/api/retry", fmt.Sprintf(`{"id":%d}`, j.ID))
	over(t)
	if n := len(runs()); n != 1 {
		t.Fatalf("Retry of a row with nothing missing: %d runs", n)
	}

	for _, c := range []struct {
		path string
		n    int
		want string
	}{
		{"/api/copyfile", 1, link(paths[1])},
		{"/api/copyfile", -1, link(paths[0]) + link(paths[1]) + link(paths[2])},
		{"/api/reveal", 1, "dbus-send"},
		{"/api/play", 1, "xdg-open"},
	} {
		what := fmt.Sprintf("%s, file %d", c.path, c.n)
		ask := func() map[string]any { return askPage(t, c.path, fmt.Sprintf(`{"id":%d,"n":%d}`, j.ID, c.n)) }
		got := ask()
		if got["ok"] != true || isGone(j) {
			t.Errorf("%s: %v, gone %v", what, got, isGone(j))
		}
		if n := map[int]float64{1: 1, -1: 3}[c.n]; c.path == "/api/copyfile" && got["n"] != n {
			t.Errorf("%s: says %v files, want %v", what, got["n"], n)
		}
		told := ""
		until(t, what+" does it", func() bool { told += asked(); return strings.Contains(told, c.want) })
		if c.path == "/api/copyfile" && told != c.want {
			t.Errorf("%s: copied %q, want %q", what, told, c.want)
		}

		os.Rename(paths[1], paths[1]+".away")
		got = ask()
		if got["ok"] != false || got["error"] != saidFileGone || !isGone(j) {
			t.Errorf("%s, the file is away: %v, gone %v", what, got, isGone(j))
		}
		if told := asked(); told != "" {
			t.Errorf("%s, the file is away: still told the desktop %q", what, told)
		}
		os.Rename(paths[1]+".away", paths[1])
		if ask(); isGone(j) {
			t.Errorf("%s: the file is back, and the row still says it's gone", what)
		}
		until(t, what+" once more", func() bool { return asked() != "" })
	}

	os.Remove(paths[1])
	askPage(t, "/api/copyfile", fmt.Sprintf(`{"id":%d,"n":-1}`, j.ID))
	askPage(t, "/api/retry", fmt.Sprintf(`{"id":%d}`, j.ID))
	mu.Lock()
	if j.Gone || j.Status != "running" {
		t.Errorf("Retry: %s, gone %v", j.Status, j.Gone)
	}
	mu.Unlock()
	over(t)
	wantRow(t, "downloaded again", j, all)
	if b, _ := os.ReadFile(tools.ytdlp + ".fetched"); string(b) != "1\n2\n3\n2\n" {
		t.Errorf("downloaded: %q, want the missing one alone the second time", b)
	}
	wantFiles(t, music, "My list", "My list/001 - Song.mp3", "My list/002 - Song.mp3", "My list/003 - Song.mp3")
}

// A song of a playlist was moved away and came back under another number: the playlist has one more at
// its top now. The next Retry, for a private one, has it.
func TestGoneRenumbered(t *testing.T) {
	music, _, _ := shelf(t, `
for i in 1 2; do
	skips $id$i && continue
	echo $i >> "$0.fetched"
	f="$home/My list/00$((n == 1 ? i : i + 1)) - Song.mp3"; take $i "$f"; made $id$i "$f"
done
echo "ERROR: [youtube] ccccccccccc: Private video" >&2; exit 1
`)
	sound(t, "1", 440)
	sound(t, "2", 550)
	j := run(t, mp3, "https://www.youtube.com/playlist?list=PLx")[0]
	os.Remove(filepath.Join(music, "My list/001 - Song.mp3"))
	for range 3 {
		retryJob(j.ID)
		over(t)
	}
	if got := fetched(); got != "121" {
		t.Errorf("downloaded: %q, want both and then the first once more", got)
	}
	wantFiles(t, music, "My list", "My list/002 - Song (2).mp3", "My list/002 - Song.mp3")
}

// The drive with the downloads folder isn't plugged in, or the folder was renamed. Nothing is downloaded
// to anywhere else, no folder of that name is made, the row says what to do, and so does the folder button.
func TestNoDownloadsFolder(t *testing.T) {
	_, _, runs := shelf(t, `echo $id > "$home/$id.mp4"; made $id "$home/$id.mp4"`)
	asked := desk(t)
	mu.Lock()
	drive := filepath.Join(filepath.Dir(outDir), "drive")
	outDir = filepath.Join(drive, "out")
	mu.Unlock()
	os.MkdirAll(drive, 0o755)
	js := run(t, Options{Mode: "video"}, "https://www.youtube.com/watch?v=one", "https://www.youtube.com/watch?v=two")
	for _, j := range js {
		if j.Status != "error" || j.Error != saidNoFolder || !strings.HasPrefix(j.ErrorRaw, "[") {
			t.Errorf("%s", row(j))
		}
	}
	if got := askPage(t, "/api/open", `{"text":"video"}`); got["error"] != saidNoFolder {
		t.Errorf("the folder button: %v", got)
	}

	saved := desktopNotice
	told := ""
	desktopNotice = func(title, text string) { told = title + ": " + text }
	openLastFolder() // the tray's
	desktopNotice = saved
	if got := files(drive); got != nil || told != trayText("Couldn't open the folder")+": "+trayText(saidNoFolder) {
		t.Errorf("made where the folder was: %q; the tray says %q", got, told)
	}

	// It's there, but nothing can be made in it: there's no drive to plug in.
	put(t, filepath.Join(drive, "out"), "Видео")
	if j := run(t, Options{Mode: "video"}, "https://www.youtube.com/watch?v=one")[0]; j.Error != saidNoWrite {
		t.Errorf("can't be written to: %s", row(j))
	}
	if got := askPage(t, "/api/open", `{"text":"video"}`); got["error"] != saidNoWrite {
		t.Errorf("the folder button, can't be written to: %v", got)
	}
	if n, told := len(runs()), asked(); n != 0 || told != "" {
		t.Errorf("%d runs, the desktop was told %q", n, told)
	}

	os.Remove(filepath.Join(drive, "out", "Видео"))
	if got := askPage(t, "/api/open", `{"text":"video"}`); got["ok"] != true {
		t.Errorf("the folder button, plugged in: %v", got)
	}
	retryJob(js[0].ID)
	over(t)
	wantRow(t, "plugged in", js[0], "done one.mp4")
	wantFiles(t, filepath.Join(drive, "out"), "Видео", "Видео/one.mp4")
}

// A playlist's row has the playlist's name from the start: from the look when there was one, else
// from yt-dlp's first line about it. The title is the video that's downloading.
func TestListTitle(t *testing.T) {
	shelf(t, `
case $link in *list=*)
	echo "[download] Downloading playlist: My songs"
	for i in 1 2; do
		echo "[download] Downloading item $i of 2"; say "ITEM|$i|2|Song $i"
		until [ -e "$0.go$i" ]; do sleep 0.01; done
		mkdir -p "$home/My songs"; touch "$home/My songs/$i.mp4"; made $i "$home/My songs/$i.mp4"
	done ;;
*) # one video of a post that has several: a playlist to yt-dlp, not to the person
	echo "[download] Downloading playlist: The post"
	say "ITEM|NA|NA|Song"; touch "$home/Song.mp4"; made x "$home/Song.mp4" ;;
esac
`)
	const known = "https://www.youtube.com/playlist?list=PLknown"
	factsMu.Lock()
	factsCache[known] = Facts{Kind: "list", ListTitle: "As the look has it"}
	factsMu.Unlock()
	t.Cleanup(func() { factsMu.Lock(); delete(factsCache, known); factsMu.Unlock() })
	mu.Lock()
	quitting = true // nothing starts yet
	mu.Unlock()
	js := add(known, "https://www.youtube.com/playlist?list=PLnew", "https://youtu.be/aaaaaaaaaaa")
	names := func() string { return fmt.Sprintf("%q %q %q", js[0].ListTitle, js[1].ListTitle, js[2].ListTitle) }
	mu.Lock()
	if got, want := names(), `"As the look has it" "" ""`; got != want {
		t.Errorf("in the queue: %s, want %s", got, want)
	}
	quitting = false
	mu.Unlock()
	pump()
	until(t, "the first videos", func() bool { return js[0].Title == "[1/2] Song 1" && js[1].Title == "[1/2] Song 1" })
	mu.Lock()
	if got, want := names(), `"As the look has it" "My songs" ""`; got != want {
		t.Errorf("downloading: %s, want %s", got, want)
	}
	mu.Unlock()
	os.WriteFile(tools.ytdlp+".go1", nil, 0o644)
	os.WriteFile(tools.ytdlp+".go2", nil, 0o644)
	over(t)
	mu.Lock()
	defer mu.Unlock()
	got := []string{names(), js[0].Title, js[1].Title, js[2].Title}
	if want := []string{`"As the look has it" "My songs" ""`, "As the look has it", "My songs", "Song"}; !slices.Equal(got, want) {
		t.Errorf("finished: %q, want %q", got, want)
	}
}
