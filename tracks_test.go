package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var split3 = Options{Mode: "audio", Format: "mp3", Split: true}

// albums is a stand-in for albums of three chapters: the long file, the tracks numbered in a folder of
// their own, as buildArgs has them, and what yt-dlp says about them. The last chapter's track is left
// out when $0.short is there.
func albums(t *testing.T) (music string) {
	music, _, _ = shelf(t, `
skips $id && exit
long="$home/Band - Album.mp3"
take $id-long "$long"
for i in 1 2 3; do
	[ $i = 3 ] && [ -e "$0.short" ] || take $id-$i "$home/$id.tracks/00$i.mp3"
done
made $id "$long"
say "SONG|$(sed "s|HOME|$home|g" "$0.song")"
say "DONE|$(sed "s|HOME|$home/$id.tracks|g; s|LONG|$long|" "$0.album")"
`)
	type part struct {
		Title    string `json:"title"`
		Filepath string `json:"filepath"`
	}
	b, _ := json.Marshal(map[string]any{"filepath": "LONG", "artist": "Band", "title": "Album", "album": nil, "chapters": []part{
		{"01. Money", "HOME/001.mp3"}, {`2) Time / "Quote" 100% %(id)s`, "HOME/002.mp3"}, {"...And <Us>", "HOME/003.mp3"},
	}})
	os.WriteFile(tools.ytdlp+".album", b, 0o644)
	os.WriteFile(tools.ytdlp+".song", []byte(`{"filepath":"HOME/Band - Album.mp3","artist":"Band","title":"Album","uploader":"Band - Topic","duration":3}`), 0o644)
	return music
}

func album3(t *testing.T, id string, hz int) {
	for i, name := range []string{"long", "1", "2", "3"} {
		sound(t, id+"-"+name, hz+i*50)
	}
}

var threeTracks = []string{"01 - Money.mp3", "02 - Time ⧸ ＂Quote＂ 100% %(id)s.mp3", "03 - ...And ＜Us＞.mp3"}

// tagLine: the tags of a file that say whose and which song it is.
func tagLine(t *testing.T, path string) string {
	t.Helper()
	out, err := exec.Command(ffprobePath(), "-v", "error", "-of", "json", "-show_entries", "format_tags", path).Output()
	var r struct {
		Format struct{ Tags map[string]string }
	}
	if err != nil || json.Unmarshal(out, &r) != nil {
		t.Fatalf("the tags of %s: %v", path, err)
	}
	var tags []string
	for _, k := range []string{"title", "artist", "album", "track"} {
		tags = append(tags, r.Format.Tags[k])
	}
	return strings.Join(tags, " | ")
}

// An album split into tracks is its tracks: they're the row's files, named and tagged, in one folder,
// and the long file is gone. The archive has the folder: asked for again it's there.
func TestAlbum(t *testing.T) {
	music := albums(t)
	album3(t, "abbey", 300)
	const link = "https://www.youtube.com/watch?v=abbey"
	j := run(t, split3, link)[0]
	wantRow(t, "split", j, "done "+strings.Join(threeTracks, " | "))
	wantFiles(t, music, "Band - Album", "Band - Album/"+threeTracks[0], "Band - Album/"+threeTracks[1], "Band - Album/"+threeTracks[2])
	if len(j.paths) != 3 {
		t.FailNow()
	}
	for i, want := range []string{"Money |  | Album | 1/3", `Time / "Quote" 100% %(id)s |  | Album | 2/3`, "...And <Us> |  | Album | 3/3"} {
		if got := tagLine(t, j.paths[i]); got != want {
			t.Errorf("track %d has the tags %q, want %q", i+1, got, want)
		}
	}
	if j.Bytes != sizeOf(j.paths) || j.Bytes == 0 || j.Title != "" {
		t.Errorf("%d bytes, the title %q", j.Bytes, j.Title)
	}
	if got := archivedAs("abbey"); !slices.Equal(got, []string{filepath.Join(music, "Band - Album")}) {
		t.Errorf("in the archive: %q, want the folder", got)
	}
	again := run(t, split3, link)[0]
	wantRow(t, "asked for again", again, "done "+strings.Join(threeTracks, " | ")+" (already)")

	// A track was deleted: a row can get it back, the one that split the album and the one that found it
	// there. The others aren't touched, they may have been retagged since.
	sound(t, "retagged", 300+50) // (the first track's)
	media(t, j.paths[0], "-i", tools.ytdlp+".retagged", "-c", "copy", "-metadata", "title=Mine")
	for i, j := range []*Job{j, again} {
		os.Remove(j.paths[i+1])
		left := slices.Delete(slices.Clone(threeTracks), i+1, i+2)
		wantRow(t, "with a track missing", run(t, split3, link)[0], "done "+strings.Join(left, " | ")+" (already)")
		if _, ok := rowFiles(j.ID, -1); ok {
			t.Error("the track isn't missed")
		}
		retryJob(j.ID)
		over(t)
		wantRow(t, "Retry", j, "done "+strings.Join(threeTracks, " | "))
		wantFiles(t, music, "Band - Album", "Band - Album/"+threeTracks[0], "Band - Album/"+threeTracks[1], "Band - Album/"+threeTracks[2])
		if got := tagLine(t, j.paths[0]); !strings.HasPrefix(got, "Mine |") {
			t.Errorf("the first track was written over: %q", got)
		}
	}
}

// The same album split once more on a computer without downloads.json: its folder is there with these
// very tracks. Another album called the same gets a folder of its own.
func TestAlbumTwice(t *testing.T) {
	music := albums(t)
	album3(t, "abbey", 300)
	album3(t, "other", 700)
	for _, c := range []struct{ id, want string }{
		{"abbey", "Band - Album"}, {"abbey", "Band - Album"}, {"other", "Band - Album (2)"}, {"other", "Band - Album (2)"},
	} {
		archMu.Lock()
		arch = nil
		archMu.Unlock()
		os.Remove(archiveFile())
		j := run(t, split3, "https://www.youtube.com/watch?v="+c.id)[0]
		if len(j.paths) != 3 || filepath.Dir(j.paths[0]) != filepath.Join(music, c.want) || j.Status != "done" {
			t.Errorf("%s: %s in %q, want it in %s", c.id, row(j), j.paths, c.want)
		}
	}
	if got := files(music); len(got) != 8 {
		t.Errorf("in the folder: %q", got)
	}
}

// One an older ТЯГА began, which had no working folders: everything is made in the person's folder
// itself, and ends up the same there.
func TestAlbumInPlace(t *testing.T) {
	music := albums(t)
	album3(t, "abbey", 300)
	t.Setenv("IN_PLACE", "1")
	j := comeBack(t, savedJob{URL: "https://www.youtube.com/watch?v=abbey", Options: split3})
	wantRow(t, "in place", j, "done "+strings.Join(threeTracks, " | "))
	wantFiles(t, music, "Band - Album", "Band - Album/"+threeTracks[0], "Band - Album/"+threeTracks[1], "Band - Album/"+threeTracks[2])
}

// A chapter whose track didn't come out: the long file stays, next to the ones that did, so that
// nothing of the album is lost.
func TestAlbumTrackLost(t *testing.T) {
	music := albums(t)
	album3(t, "abbey", 300)
	os.WriteFile(tools.ytdlp+".short", nil, 0o644)
	j := run(t, split3, "https://www.youtube.com/watch?v=abbey")[0]
	wantRow(t, "two of three", j, "done "+strings.Join(threeTracks[:2], " | ")+" | Band - Album.mp3")
	wantFiles(t, music, "Band - Album", "Band - Album/"+threeTracks[0], "Band - Album/"+threeTracks[1], "Band - Album/Band - Album.mp3")
}

// A video without chapters can't be split: it's one song, like any other.
func TestNoChapters(t *testing.T) {
	music, _, _ := shelf(t, `
take song "$home/Band - Song.mp3"; made $id "$home/Band - Song.mp3"
say 'DONE|{"filepath":"'"$home"'/Band - Song.mp3","artist":"Band","title":"Song","album":null,"chapters":null}'
`)
	sound(t, "song", 440)
	wantRow(t, "no chapters", run(t, split3, "https://www.youtube.com/watch?v=x")[0], "done Band - Song.mp3")
	wantFiles(t, music, "Band - Song.mp3")
}

// A fragment that is exactly one chapter is that song, or that part of the video, not
// "Album [2m00s-3m00s]". The times needn't fit to the second; the chapter's title is only a name,
// whatever is in it.
func TestChapterFragment(t *testing.T) {
	music, videos, runs := shelf(t, `
name=Album; [ -e "$0.name" ] && name=$(cat "$0.name")
case "$*" in *" -x "*) file="$home/Band - Album [$name].mp3"; take song "$file" ;; *) file="$home/Album [$name].mp4"; take song "$file" ;; esac
say "ITEM|NA|NA|Album"
made $id "$file"
case "$*" in *" -x "*) say 'SONG|{"filepath":"'"$file"'","artist":"Band","title":"Album","album":null,"uploader":"Band - Topic","duration":600}' ;; esac
`)
	sound(t, "song", 440)
	const link = "https://www.youtube.com/watch?v=abbey"
	facts := Facts{Kind: "video", Title: "Album", Duration: 600, Music: true, Parts: []Part{
		{Title: "01. Money", Start: 0, End: 120}, {Title: `2) Time / 100% %(id)s`, Start: 120, End: 180.6}, {Title: "Us and Them", Start: 180.6, End: 600},
	}}
	look := func(f Facts) {
		factsMu.Lock()
		factsCache[link] = f
		factsMu.Unlock()
	}
	t.Cleanup(func() { factsMu.Lock(); delete(factsCache, link); factsMu.Unlock() })
	piece := func(o Options, from, to string) Options { o.From, o.To = from, to; return o }

	look(facts)
	j := run(t, piece(mp3, "2:00", "3:00"), link)[0]
	wantRow(t, "a song", j, "done Band - Time ⧸ 100% %(id)s.mp3")
	if want := "Time / 100% %(id)s | Band | Album | "; len(j.paths) != 1 || tagLine(t, j.paths[0]) != want || j.Title != "Time / 100% %(id)s" {
		t.Errorf("the title %q, the tags %q; want %q", j.Title, tagLine(t, j.paths[0]), want)
	}
	wantRow(t, "the last one, to the end", run(t, piece(mp3, "3:01", ""), link)[0], "done Band - Us and Them.mp3")
	wantRow(t, "the picture", run(t, piece(Options{Mode: "video"}, "0:01", "2:00"), link)[0], "done Album - 01. Money.mp4")

	os.WriteFile(tools.ytdlp+".name", []byte("2m00s-2m50s"), 0o644)
	j = run(t, piece(mp3, "2:00", "2:50"), link)[0]
	wantRow(t, "a piece of a chapter", j, "done Band - Album [2m00s-2m50s].mp3")
	if j.Title != "Album" {
		t.Errorf("its title: %q", j.Title)
	}
	os.Remove(tools.ytdlp + ".name")

	facts.Music = false // a lecture
	look(facts)
	wantRow(t, "speech", run(t, piece(mp3, "0", "2:00"), link)[0], "done Album - 01. Money.mp3")

	// Stopped, and ТЯГА closed: after the start nobody has looked the video up.
	look(facts)
	mu.Lock()
	quitting = true
	mu.Unlock()
	addJobs([]string{link}, piece(Options{Mode: "video"}, "3:01", "10:00"))
	mu.Lock()
	saved, last := unfinished(), ""
	jobs, quitting = []*Job{}, false
	mu.Unlock()
	writeQueue(saved, &last)
	factsMu.Lock()
	delete(factsCache, link)
	factsMu.Unlock()
	loadQueue()
	mu.Lock()
	j = jobs[0]
	mu.Unlock()
	if j.Title != "Album - Us and Them" {
		t.Errorf("after a restart its title is %q", j.Title)
	}
	retryJob(j.ID)
	over(t)
	wantRow(t, "after a restart", j, "done Album - Us and Them.mp4")

	wantFiles(t, music, "Album - 01. Money.mp3", "Band - Album [2m00s-2m50s].mp3", "Band - Time ⧸ 100% %(id)s.mp3", "Band - Us and Them.mp3")
	wantFiles(t, videos, "Album - 01. Money.mp4", "Album - Us and Them.mp4")
	if n := len(runs()); n != 6 {
		t.Errorf("%d runs", n)
	}
}
