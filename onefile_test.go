package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var glued = Options{Mode: "audio", Format: "mp3", Merge: true}

// songs3 is a stand-in for a playlist of three songs. One is private (left out with an error) while
// $0.private$i is there. Before each it waits while $0.wait is there, before one of them $0.wait$i.
func songs3(t *testing.T) (music string, runs func() []string) {
	music, _, runs = shelf(t, `
echo "[download] Downloading playlist: My list"; mkdir -p "$home/My list"
failed=0
for i in 1 2 3; do
	echo "[download] Downloading item $i of 3"
	touch "$0.at$i"; while [ -e "$0.wait" ] || [ -e "$0.wait$i" ]; do sleep 0.01; done
	skips song$i && continue
	[ -e "$0.private$i" ] && { echo "ERROR: [youtube] song$i: Private video" >&2; failed=1; continue; }
	echo $i >> "$0.fetched"
	say "ITEM|$i|3|Song $i"
	take $i "$home/My list/00$i - Song $i.mp3"; made song$i "$home/My list/00$i - Song $i.mp3"
	case "$*" in *"TRACK|"*) say 'TRACK|{"filepath":"'"$home/My list/00$i - Song $i.mp3"'","title":"Song '$i'","artist":"Band","playlist_title":"My list","playlist_index":'$i'}' ;; esac
done
exit $failed
`)
	for i := range 3 {
		piece(t, i+1, "sine=d=1:f="+fmt.Sprint(400+100*i))
	}
	return music, runs
}

// piece makes a song of that playlist, with its tags: a piece that isn't downloaded this time says
// what it is only in there.
func piece(t *testing.T, i int, sine string, args ...string) {
	args = append([]string{"-f", "lavfi", "-i", sine}, args...)
	media(t, fmt.Sprintf("%s.%d", tools.ytdlp, i), append(args, "-metadata", "artist=Band", "-metadata", fmt.Sprintf("title=Song %d", i), "-f", "mp3")...)
}

// chapterNames: the chapters of a file, by their titles.
func chapterNames(t *testing.T, path string) (names []string) {
	t.Helper()
	out, err := exec.Command(ffprobePath(), "-v", "error", "-of", "json", "-show_chapters", path).Output()
	var r struct {
		Chapters []struct{ Tags struct{ Title string } }
	}
	if err != nil || json.Unmarshal(out, &r) != nil {
		t.Fatalf("the chapters of %s: %v", path, err)
	}
	for _, c := range r.Chapters {
		names = append(names, c.Tags.Title)
	}
	return names
}

func fetched() string {
	b, _ := os.ReadFile(tools.ytdlp + ".fetched")
	os.Remove(tools.ytdlp + ".fetched")
	return strings.Join(strings.Fields(string(b)), "")
}

const list3 = "https://www.youtube.com/playlist?list=PLx"

// The pieces of a playlist that becomes one file are nobody's business: none of them is ever in the
// person's folder, only the glued file. With a private video among them it's glued without it, and
// Retry, once that one can be downloaded, puts the whole in its place.
func TestOneFile(t *testing.T) {
	music, _ := songs3(t)
	os.WriteFile(tools.ytdlp+".private2", nil, 0o644)
	os.WriteFile(tools.ytdlp+".wait", nil, 0o644)
	addJobs([]string{list3}, glued)
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	for i := range 3 {
		at := tools.ytdlp + fmt.Sprint(".at", i+1)
		until(t, at, func() bool { return fileExists(at) })
		for _, f := range files(music) {
			if !strings.HasPrefix(f, "WORK") {
				t.Errorf("before the %d. song there's %s in the folder", i+1, f)
			}
		}
		os.Remove(tools.ytdlp + ".wait")
		if i < 2 {
			next := tools.ytdlp + fmt.Sprint(".at", i+2)
			until(t, next, func() bool { return fileExists(next) })
			os.WriteFile(tools.ytdlp+".wait", nil, 0o644)
		}
	}
	over(t)
	const file = "Band - My list.mp3"
	if j.Status != "done" || j.Already || !slices.Equal(j.Files, []string{file}) || j.Title != "My list" || !strings.HasPrefix(j.Error, "1 track was skipped") {
		t.Errorf("glued: %s, the title %q", row(j), j.Title)
	}
	wantFiles(t, music, file)
	if got := chapterNames(t, filepath.Join(music, file)); !slices.Equal(got, []string{"Song 1", "Song 3"}) {
		t.Errorf("its chapters: %q", got)
	}

	os.Remove(tools.ytdlp + ".private2")
	retryJob(j.ID)
	over(t)
	wantRow(t, "Retry", j, "done "+file)
	wantFiles(t, music, file)
	if got := chapterNames(t, filepath.Join(music, file)); !slices.Equal(got, []string{"Song 1", "Song 2", "Song 3"}) {
		t.Errorf("its chapters after Retry: %q", got)
	}
}

// Retry puts the whole in the place of the file its row made, not of another one that has its name
// since: the first was moved away, and another playlist of the same name came.
func TestOneFileNotOurs(t *testing.T) {
	music, _ := songs3(t)
	os.WriteFile(tools.ytdlp+".private2", nil, 0o644)
	first := run(t, glued, list3)[0]
	const file = "Band - My list.mp3"
	os.Rename(filepath.Join(music, file), filepath.Join(filepath.Dir(music), file))
	os.Remove(tools.ytdlp + ".private2")
	wantRow(t, "another playlist", run(t, glued, "https://www.youtube.com/playlist?list=PLother")[0], "done "+file)
	before, _ := os.ReadFile(filepath.Join(music, file))
	piece(t, 2, "sine=d=2:f=900")
	retryJob(first.ID)
	over(t)
	wantRow(t, "Retry", first, "done Band - My list (2).mp3")
	if after, _ := os.ReadFile(filepath.Join(music, file)); string(after) != string(before) {
		t.Error("the other playlist's file was written over")
	}
}

// The pencil's change to it doesn't make it another file.
func TestOneFileEdited(t *testing.T) {
	music, _ := songs3(t)
	os.WriteFile(tools.ytdlp+".private2", nil, 0o644)
	j := run(t, glued, list3)[0]
	if msg := editJob(j.ID, "Best of", "Me"); msg != "" {
		t.Fatal(msg)
	}
	os.Remove(tools.ytdlp + ".private2")
	retryJob(j.ID)
	over(t)
	wantRow(t, "Retry", j, "done Me - Best of.mp3")
	wantFiles(t, music, "Me - Best of.mp3")
}

// ТЯГА is closed during that Retry: the row comes back knowing which file it replaces.
func TestOneFileRetryAfterQuit(t *testing.T) {
	music, _ := songs3(t)
	os.WriteFile(tools.ytdlp+".private2", nil, 0o644)
	j := run(t, glued, list3)[0]
	os.Remove(tools.ytdlp + ".private2")
	os.Remove(tools.ytdlp + ".at1")
	os.WriteFile(tools.ytdlp+".wait", nil, 0o644)
	retryJob(j.ID)
	until(t, "it runs", func() bool { return fileExists(tools.ytdlp + ".at1") })
	mu.Lock()
	saved := unfinished()[0]
	mu.Unlock()
	cancelJob(j.ID)
	os.Remove(tools.ytdlp + ".wait")
	over(t)
	mu.Lock()
	jobs = []*Job{}
	mu.Unlock()
	wantRow(t, "after the start", comeBack(t, saved), "done Band - My list.mp3")
	wantFiles(t, music, "Band - My list.mp3")
}

// A piece that can't be read (the power went while it was being written) is missing from the one file:
// the row says so, and Retry downloads it again. One that's another row's file stays there.
func TestOneFilePieceBroken(t *testing.T) {
	music, _ := songs3(t)
	good, _ := os.ReadFile(tools.ytdlp + ".2")
	const file, said = "Band - My list.mp3", "done Band - My list.mp3: 1 track was skipped. Copy the error to see the details. [ERROR: 002 - Song 2.mp3 can't be read: exit status 1]"
	again := func(j *Job, what string) {
		t.Helper()
		wantRow(t, what, j, said)
		retryJob(j.ID)
		over(t)
		wantRow(t, what+", Retry", j, "done "+file)
		if got := chapterNames(t, filepath.Join(music, file)); len(got) != 3 {
			t.Errorf("%s: its chapters after Retry: %q", what, got)
		}
	}
	os.WriteFile(tools.ytdlp+".2", []byte("half"), 0o644)
	j := run(t, glued, list3)[0]
	os.WriteFile(tools.ytdlp+".2", good, 0o644)
	again(j, "its own piece")

	apart := glued
	apart.Merge = false
	os.Remove(filepath.Join(music, file))
	songs := run(t, apart, list3)[0]
	os.WriteFile(songs.paths[1], []byte("half"), 0o644)
	again(run(t, glued, list3)[0], "another row's file")
	wantFiles(t, music, file, "My list", "My list/001 - Song 1.mp3", "My list/002 - Song 2.mp3", "My list/003 - Song 3.mp3")
}

// The playlist is there as separate files, and is wanted as one: those needn't be downloaded again,
// and stay as they are. The glued file is new all the same. One more of it, and that is there.
func TestOneFileOfFiles(t *testing.T) {
	music, _ := songs3(t)
	apart := glued
	apart.Merge = false
	first := run(t, apart, list3)[0]
	wantRow(t, "as separate files", first, "done 001 - Song 1.mp3 | 002 - Song 2.mp3 | 003 - Song 3.mp3")
	os.Remove(first.paths[1]) // and one is wanted again
	inside := func() (sums []string) {
		for _, p := range first.paths {
			b, _ := os.ReadFile(p)
			sums = append(sums, string(b))
		}
		return sums
	}
	before := inside()
	fetched()

	j := run(t, glued, list3)[0]
	wantRow(t, "as one file", j, "done Band - My list.mp3")
	if got := fetched(); got != "2" {
		t.Errorf("downloaded: %q, want only the one that's missing", got)
	}
	if !slices.Equal(inside(), before) {
		t.Error("the separate files have changed")
	}
	wantFiles(t, music, "Band - My list.mp3", "My list", "My list/001 - Song 1.mp3", "My list/003 - Song 3.mp3")
	if len(j.paths) == 1 {
		if got := chapterNames(t, j.paths[0]); len(got) != 3 {
			t.Errorf("its chapters: %q", got)
		}
	}

	piece(t, 2, "sine=d=1:f=1000") // the second is another recording now
	wantRow(t, "as one file, another one", run(t, glued, list3)[0], "done Band - My list (2).mp3")
}

// Stopped in the middle, and before it goes on the same playlist is downloaded as separate files: those
// are glued then, and stay. The piece that was waiting isn't needed any more, and doesn't.
func TestOneFileAfterFiles(t *testing.T) {
	music, _ := songs3(t)
	os.WriteFile(tools.ytdlp+".private3", nil, 0o644)
	os.WriteFile(tools.ytdlp+".wait2", nil, 0o644)
	addJobs([]string{list3}, glued)
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	until(t, "the 2nd one's turn", func() bool { return fileExists(tools.ytdlp + ".at2") })
	cancelJob(j.ID)
	over(t)
	wantFiles(t, music, "WORK", "WORK/My list", "WORK/My list/001 - Song 1.mp3")

	os.Remove(tools.ytdlp + ".wait2")
	apart := glued
	apart.Merge = false
	run(t, apart, list3)
	retryJob(j.ID)
	over(t)
	const file = "Band - My list.mp3"
	if j.Status != "done" || j.Already || !slices.Equal(j.Files, []string{file}) || !strings.HasPrefix(j.Error, "1 track was skipped") {
		t.Errorf("gone on with: %s", row(j))
	}
	wantFiles(t, music, file, "My list", "My list/001 - Song 1.mp3", "My list/002 - Song 2.mp3")
}

// An album a fan uploaded song by song: the glued file is by the album's artist, and its chapters are
// called as the album has them. Stopped in the middle, or while it was being glued, it goes on: the
// songs that are there wait under the names yt-dlp gave them, and aren't fetched again.
func TestOneFileOfAlbum(t *testing.T) {
	fakeCatalogues(t)
	music, _, _ := shelf(t, `
list="Echo Point Nova OST"; mkdir -p "$home/$list"
echo "[download] Downloading playlist: $list"
i=0
for song in "ultra violence" Amethyst Apogee; do
	i=$((i + 1)); f="$home/$list/00$i - $song.mp3"
	echo "[download] Downloading item $i of 3"
	[ $n$i = 13 ] && { touch "$0.third"; sleep 30; }
	[ -e "$f" ] || { take $i "$f"; echo $i >> "$0.fetched"; }
	made ost$i "$f"
	what="\"filepath\": \"$f\", \"artist\": \"$list\", \"title\": \"$song\", \"uploader\": \"VideoGameGut5\", \"playlist_title\": \"$list\""
	say "SONG|{$what, \"duration\": 1}"; say "TRACK|{$what, \"playlist_index\": $i}"
done
`)
	for i := range 3 {
		piece(t, i+1, "sine=d=1:f="+fmt.Sprint(400+100*i))
	}
	addJobs([]string{list3}, glued)
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	third := tools.ytdlp + ".third"
	until(t, "the 3rd one's turn", func() bool { return fileExists(third) })
	cancelJob(j.ID)
	over(t)
	waits := []string{"WORK", "WORK/Echo Point Nova OST", "WORK/Echo Point Nova OST/001 - ultra violence.mp3", "WORK/Echo Point Nova OST/002 - Amethyst.mp3"}
	wantFiles(t, music, waits...)
	fetched()

	slow := filepath.Join(t.TempDir(), "ffmpeg") // it doesn't begin to glue while $0.hold is there
	mu.Lock()
	os.WriteFile(slow, []byte(`#!/bin/sh
case "$*" in *-progress*) while [ -e "$0.hold" ]; do sleep 0.01; done ;; esac
exec "`+tools.ffmpeg+`" "$@"
`), 0o755)
	tools.ffmpeg = slow
	mu.Unlock()
	os.WriteFile(slow+".hold", nil, 0o644)
	retryJob(j.ID)
	until(t, "gluing", func() bool { return len(j.Log) > 0 && j.Log[len(j.Log)-1] == "Gluing into one file" })
	cancelJob(j.ID)
	over(t)
	wantFiles(t, music, append(waits, "WORK/Echo Point Nova OST/003 - Apogee.mp3")...)
	if got := fetched(); got != "3" {
		t.Errorf("downloaded then: %q, want only the 3rd", got)
	}

	os.Remove(slow + ".hold")
	retryJob(j.ID)
	over(t)
	const file = "Floating Door - Echo Point Nova OST.mp3"
	wantRow(t, "gone on with", j, "done "+file)
	wantFiles(t, music, file)
	if got := fetched(); got != "" {
		t.Errorf("downloaded in the end: %q", got)
	}
	if got := chapterNames(t, filepath.Join(music, file)); !slices.Equal(got, []string{"Ultra Violence", "Amethyst", "Apogee"}) {
		t.Errorf("its chapters: %q", got)
	}
}

// If they can't be glued, the pieces are the only result there is, and go out as separate files. With
// Retry it's one file after all, and they go.
func TestOneFileFails(t *testing.T) {
	music, _ := songs3(t)
	mu.Lock()
	works := tools.ffmpeg
	tools.ffmpeg = filepath.Join(t.TempDir(), "ffmpeg") // there's none
	mu.Unlock()
	j := run(t, glued, list3)[0]
	if j.Status != "error" || j.Error != saidNotOne || !slices.Equal(j.Files, []string{"001 - Song 1.mp3", "002 - Song 2.mp3", "003 - Song 3.mp3"}) {
		t.Errorf("%s", row(j))
	}
	wantFiles(t, music, "My list", "My list/001 - Song 1.mp3", "My list/002 - Song 2.mp3", "My list/003 - Song 3.mp3")

	fetched()
	mu.Lock()
	tools.ffmpeg = works
	mu.Unlock()
	retryJob(j.ID)
	over(t)
	wantRow(t, "Retry", j, "done Band - My list.mp3")
	wantFiles(t, music, "Band - My list.mp3")
	if got := fetched(); got != "" {
		t.Errorf("Retry downloaded %q again", got)
	}
}

// They're another row's since, one that was asked for them as separate files: they stay then, also once
// that row is off the list.
func TestOneFileFailsAndSongs(t *testing.T) {
	music, _ := songs3(t)
	mu.Lock()
	works := tools.ffmpeg
	tools.ffmpeg = filepath.Join(t.TempDir(), "ffmpeg") // there's none
	mu.Unlock()
	one := run(t, glued, list3)[0]
	mu.Lock()
	tools.ffmpeg = works
	mu.Unlock()
	apart := glued
	apart.Merge = false
	songs := run(t, apart, list3)[0]
	wantRow(t, "the songs", songs, "done 001 - Song 1.mp3 | 002 - Song 2.mp3 | 003 - Song 3.mp3 (already)")
	mu.Lock()
	undoFor = time.Millisecond
	mu.Unlock()
	clearOne(songs.ID)
	until(t, "off the list for good", func() bool { return cleared == nil })
	retryJob(one.ID)
	over(t)
	wantRow(t, "Retry", one, "done Band - My list.mp3")
	wantFiles(t, music, "Band - My list.mp3", "My list", "My list/001 - Song 1.mp3", "My list/002 - Song 2.mp3", "My list/003 - Song 3.mp3")
}

// One an older ТЯГА began, which had no working folders: the pieces are in the person's folder, and go
// from there once they're glued.
func TestOneFileInPlace(t *testing.T) {
	music, _ := songs3(t)
	t.Setenv("IN_PLACE", "1")
	j := comeBack(t, savedJob{URL: list3, List: true, Options: glued})
	wantRow(t, "in place", j, "done Band - My list.mp3")
	wantFiles(t, music, "Band - My list.mp3")
}

// Pieces of different formats are converted first, which takes a while: the row says so and how far
// it is, under the playlist's name, and shows no speed or size of a download that's over.
func TestOneFileConverting(t *testing.T) {
	music, _ := songs3(t)
	piece(t, 3, "sine=d=2:f=600", "-ar", "22050")
	dir := t.TempDir()
	slow := filepath.Join(dir, "ffmpeg")
	os.WriteFile(slow, []byte(`#!/bin/sh
"`+tools.ffmpeg+`" "$@"; r=$?
case "$*" in *-progress*)
	n=$(($(cat "$0.n" 2>/dev/null || echo 0) + 1)); echo $n > "$0.n"
	until [ -e "$0.go$n" ]; do sleep 0.01; done ;;
esac
exit $r
`), 0o755)
	mu.Lock()
	tools.ffmpeg = slow
	mu.Unlock()
	addJobs([]string{list3}, glued)
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	for i, want := range []int{25, 50, 99, -1} { // 1 s of 4, 2 s, all of it (100 % is only once it's glued), gluing
		step := ""
		until(t, fmt.Sprintf("step %d", i+1), func() bool {
			if n := len(j.Log); n > 0 {
				step = j.Log[n-1]
			}
			percent := -1
			_, err := fmt.Sscanf(step, "Making the tracks alike, this takes a while · %d%%", &percent)
			return (err == nil || step == "Gluing into one file") && math.Abs(float64(percent-want)) < 8
		})
		mu.Lock()
		if j.Status != "running" || j.Title != "My list" || j.Progress != 100 || j.Speed+j.ETA+j.Size+j.Now != "" {
			t.Errorf("%s: %s %q %v%% speed %q, left %q, size %q, now %q", step, j.Status, j.Title, j.Progress, j.Speed, j.ETA, j.Size, j.Now)
		}
		if n := slices.Index(j.Log, step); n != len(j.Log)-1 || strings.Contains(strings.Join(j.Log[:n], "\n"), "takes a while") {
			t.Errorf("the steps: %q", j.Log)
		}
		mu.Unlock()
		os.WriteFile(slow+".go"+fmt.Sprint(i+1), nil, 0o644)
	}
	over(t)
	wantRow(t, "in the end", j, "done Band - My list.mp3")
	wantFiles(t, music, "Band - My list.mp3")
}
