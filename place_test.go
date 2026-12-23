package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// words: what the scripts of these tests have besides standIn's. take puts a file the test made
// (sound, picture) where yt-dlp would make it, made says it's finished, skips: is the video in the
// archive's file? (It's left out then.)
const words = `
id=${link##*=}
take() { mkdir -p "$(dirname "$2")"; cp "$0.$1" "$2"; }
made() { say "GOT|Youtube $1|$2"; say "FILE|$2"; }
skips() { [ -n "$skip" ] && grep -qxF "youtube $1" "$skip" && echo "[download] $1: has already been recorded in the archive"; }
`

// noNet: only what a test serves itself (fakeCatalogues) answers.
type noNet struct{}

func (noNet) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Hostname() == "127.0.0.1" {
		return http.DefaultTransport.RoundTrip(r)
	}
	return nil, errors.New("no network in tests")
}

// shelf is standIn for tests that look at the finished files: the real covers, albums and lyrics
// aren't asked for. It returns the folders the sounds and the videos go to.
func shelf(t *testing.T, script string) (music, videos string, runs func() []string) {
	saved, gap := web, mbGap
	web, mbGap = &http.Client{Transport: noNet{}}, time.Millisecond
	t.Cleanup(func() { web, mbGap = saved, gap }) // (after standIn's: no run is left then)
	videos, runs = standIn(t, words+script)
	return filepath.Join(filepath.Dir(videos), "Аудио"), videos, runs
}

// sound and clip make small real files for the scripts to take: a tone of this pitch, a video
// of this size. They return where it is.
func sound(t *testing.T, name string, hz int) string {
	path := tools.ytdlp + "." + name
	media(t, path, "-f", "lavfi", "-i", fmt.Sprintf("sine=f=%d:d=1", hz), "-f", "mp3")
	return path
}

func clip(t *testing.T, name, size string) string {
	path := tools.ytdlp + "." + name
	media(t, path, "-f", "lavfi", "-i", "testsrc=d=1:r=5:s="+size, "-f", "lavfi", "-i", "sine=d=1", "-c:v", "mpeg4", "-f", "mp4")
	return path
}

var mp3 = Options{Mode: "audio", Format: "mp3"}

// run puts links into the queue and returns their rows once all the runs are over.
func run(t *testing.T, o Options, links ...string) []*Job {
	t.Helper()
	mu.Lock()
	n := len(jobs)
	mu.Unlock()
	addJobs(links, o)
	over(t)
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(jobs[n:])
}

func over(t *testing.T) {
	t.Helper()
	until(t, "all over", func() bool {
		return len(procs) == 0 && len(dropped) == 0 && !slices.ContainsFunc(jobs, func(j *Job) bool { return j.Status == "queued" || j.Status == "running" })
	})
}

// comeBack: ТЯГА starts with a row in its queue.json, and Retry goes on with it.
func comeBack(t *testing.T, x savedJob) *Job {
	t.Helper()
	last := ""
	writeQueue([]savedJob{x}, &last)
	loadQueue()
	mu.Lock()
	j := jobs[len(jobs)-1]
	mu.Unlock()
	retryJob(j.ID)
	over(t)
	return j
}

// row says how a row ended, in one line.
func row(j *Job) string {
	mu.Lock()
	defer mu.Unlock()
	s := j.Status + " " + strings.Join(j.Files, " | ")
	if j.Already {
		s += " (already)"
	}
	if j.Error != "" {
		s += ": " + j.Error + " [" + j.ErrorRaw + "]"
	}
	return s
}

func wantRow(t *testing.T, what string, j *Job, want string) {
	t.Helper()
	if got := row(j); got != want {
		t.Errorf("%s: %q, want %q", what, got, want)
	}
}

func wantFiles(t *testing.T, dir string, want ...string) {
	t.Helper()
	if got := files(dir); !slices.Equal(got, want) {
		t.Errorf("in the folder: %q, want %q", got, want)
	}
}

// archivedAs: the file downloads.json has for a video, in whatever way it was downloaded.
func archivedAs(id string) (paths []string) {
	archMu.Lock()
	defer archMu.Unlock()
	loadArchive()
	for _, a := range arch {
		if strings.HasPrefix(a.Key, "youtube "+id+"|") {
			paths = append(paths, a.Path)
		}
	}
	return paths
}

// One video in two qualities is two files, and the second one's name says which it is. (It was
// "already there": yt-dlp saw a file of that name.) Each is found again by its own quality.
func TestTwoQualities(t *testing.T) {
	_, videos, runs := shelf(t, `
skips $id && exit
size=big; case " $* " in *res:480*) size=small ;; *res:360*) size=none ;; esac
take $id-$size "$home/Song.mp4"; made $id "$home/Song.mp4"
`)
	clip(t, "wide-big", "192x108")
	clip(t, "wide-small", "86x48")
	media(t, tools.ytdlp+".wide-none", "-f", "lavfi", "-i", "sine=d=1", "-f", "mp4")
	for _, c := range []struct {
		what    string
		quality int
		want    string
	}{
		{"1080p", 1080, "done Song.mp4"},
		{"then 480p", 480, "done Song [48p].mp4"},
		{"480p again", 480, "done Song [48p].mp4 (already)"},
		{"1080p again", 1080, "done Song.mp4 (already)"},
		{"sound with no picture", 360, "done Song (2).mp4"},
	} {
		wantRow(t, c.what, run(t, Options{Mode: "video", Quality: c.quality}, "https://www.youtube.com/watch?v=wide")[0], c.want)
	}
	wantFiles(t, videos, "Song (2).mp4", "Song [48p].mp4", "Song.mp4")

	// An upright one goes by its width; another video has nothing to do with either.
	clip(t, "tall-big", "108x192")
	wantRow(t, "another video", run(t, Options{Mode: "video", Quality: 1080}, "https://www.youtube.com/watch?v=tall")[0], "done Song (3).mp4")
	clip(t, "tall-small", "48x86")
	wantRow(t, "that one in 480p", run(t, Options{Mode: "video", Quality: 480}, "https://www.youtube.com/watch?v=tall")[0], "done Song [48p] (2).mp4")
	// A film wider than the rest is called what YouTube calls it, not by its height.
	clip(t, "film-big", "192x80")
	wantRow(t, "a film", run(t, Options{Mode: "video", Quality: 1080}, "https://www.youtube.com/watch?v=film")[0], "done Song (4).mp4")
	clip(t, "film-small", "86x36")
	wantRow(t, "the film in 480p", run(t, Options{Mode: "video", Quality: 480}, "https://www.youtube.com/watch?v=film")[0], "done Song [48p] (3).mp4")
	if n := len(runs()); n != 9 {
		t.Errorf("%d runs", n)
	}
}

// Two songs with one name that finish in the same moment (two download at once) are two files, each
// row has its own, and so does the archive. One used to be lost: both rows showed the other's file.
func TestTwoSongsOneName(t *testing.T) {
	music, _, _ := shelf(t, `
pair=${id#?}; name="$home/Band - Song $pair.mp3"
take ${id%?} "$name"
touch "$0.ready$pair-$id"
until [ -e "$0.ready$pair-a$pair" ] && [ -e "$0.ready$pair-b$pair" ]; do sleep 0.01; done
made $id "$name"
`)
	inside := map[string]string{"a": packets(sound(t, "a", 440)), "b": packets(sound(t, "b", 660))}
	var links []string
	for pair := range 5 {
		links = append(links, fmt.Sprintf("https://www.youtube.com/watch?v=a%d", pair), fmt.Sprintf("https://www.youtube.com/watch?v=b%d", pair))
	}
	js := run(t, mp3, links...)
	var want []string
	for pair := range 5 {
		want = append(want, fmt.Sprintf("Band - Song %d (2).mp3", pair), fmt.Sprintf("Band - Song %d.mp3", pair))
	}
	wantFiles(t, music, want...)
	for i, j := range js {
		id := strings.TrimPrefix(links[i], "https://www.youtube.com/watch?v=")
		if j.Status != "done" || j.Already || len(j.paths) != 1 {
			t.Errorf("%s: %s", id, row(j))
			continue
		}
		if packets(j.paths[0]) != inside[id[:1]] {
			t.Errorf("%s has the other song's file, %s", id, j.paths[0])
		}
		if got := archivedAs(id); !slices.Equal(got, j.paths) {
			t.Errorf("%s in the archive: %q, its file is %q", id, got, j.paths)
		}
	}
}

// A new computer, or a cleaned-up tyaga-data: downloads.json is gone and the music is there. The same
// recording stays as it is, whatever its tags are now, and the row is done with it. The archive
// doesn't get it: this run made nothing. Another recording of the same name is another file.
func TestSameRecordingThere(t *testing.T) {
	music, _, _ := shelf(t, `take $id "$home/Band - Song.mp3"; made $id "$home/Band - Song.mp3"`)
	live := sound(t, "live", 440)
	there := filepath.Join(music, "Band - Song.mp3")
	os.MkdirAll(music, 0o755)
	media(t, there, "-i", live, "-c", "copy", "-metadata", "title=As I like it", "-metadata", "artist=Band")
	before, _ := os.ReadFile(there)

	wantRow(t, "the same recording", run(t, mp3, "https://www.youtube.com/watch?v=live")[0], "done Band - Song.mp3 (already)")
	if after, _ := os.ReadFile(there); string(after) != string(before) {
		t.Error("the file that was there has changed")
	}
	if got := archivedAs("live"); got != nil {
		t.Errorf("the archive took a file this run didn't make: %q", got)
	}
	sound(t, "studio", 660)
	wantRow(t, "another one", run(t, mp3, "https://www.youtube.com/watch?v=studio")[0], "done Band - Song (2).mp3")
	wantFiles(t, music, "Band - Song (2).mp3", "Band - Song.mp3")
}

// A song that a fan uploaded gets its real artist's name once it's found, after it's in its place.
// The row, the archive and the next download of it go by the new name, which may be taken as well.
func TestRealArtist(t *testing.T) {
	music, _, _ := shelf(t, `
skips $id && exit
echo $id >> "$0.fetched"
f="$home/Fan - Song.mp3"; take $id "$f"; made $id "$f"
say "SONG|{\"filepath\": \"$f\", \"artist\": \"Fan\", \"title\": \"Song\", \"uploader\": \"Fan\", \"duration\": 1}"
`)
	key := norm("Song") + "|1|" + norm("Fan") // (as Apple would have answered)
	songArtistCache.Store(key, "Band")
	t.Cleanup(func() { songArtistCache.Delete(key) })
	sound(t, "first", 440)
	sound(t, "other", 660)
	sound(t, "same", 440)
	for _, c := range []struct{ what, id, want string }{
		{"a fan's upload", "first", "done Band - Song.mp3"},
		{"the same again", "first", "done Band - Song.mp3 (already)"},
		{"another recording", "other", "done Band - Song (2).mp3"},
		{"the first one, uploaded by somebody else", "same", "done Band - Song.mp3 (already)"},
		{"that upload again", "same", "done Band - Song.mp3 (already)"},
	} {
		j := run(t, mp3, "https://www.youtube.com/watch?v="+c.id)[0]
		wantRow(t, c.what, j, c.want)
		if _, ok := rowFiles(j.ID, -1); !ok {
			t.Errorf("%s: %q isn't there", c.what, j.paths)
		}
	}
	wantFiles(t, music, "Band - Song (2).mp3", "Band - Song.mp3")
	if got, want := archivedAs("first"), []string{filepath.Join(music, "Band - Song.mp3")}; !slices.Equal(got, want) {
		t.Errorf("the archive has %q, want %q", got, want)
	}
	if got := fetched(); got != "firstothersame" {
		t.Errorf("downloaded: %q, want each upload once", got)
	}
}

// Names stay as yt-dlp made them, whatever is in them. Only a dot in front is seen to on Linux, where
// it hides a file.
func TestNamesStay(t *testing.T) {
	long := strings.Repeat("Ж", 100) // 200 bytes
	names := []struct{ made, want string }{
		{`Рок - "Кино" 100% (%(id)s) $HOME ~ it's.mp4`, ""},
		{long + ".mp4", ""},
		{"...And Justice for All.mp4", "…And Justice for All.mp4"},
		{".hidden.mp4", "_.hidden.mp4"},
		{"What Is Love....mp4", ""},
		{"-rf *.mp4", ""},
		{".My list/001 - ...Song.mp4", "_.My list/001 - ...Song.mp4"},
	}
	_, videos, _ := shelf(t, `
name=$(sed -n "${id}p" "$0.names")
mkdir -p "$(dirname "$home/$name")"; echo $id > "$home/$name"; made $id "$home/$name"
`)
	var list string
	var want []string
	for _, n := range names {
		list += n.made + "\n"
	}
	os.WriteFile(tools.ytdlp+".names", []byte(list), 0o644)
	for i, n := range names {
		if n.want == "" {
			n.want = n.made
		}
		j := run(t, Options{Mode: "video"}, fmt.Sprintf("https://www.youtube.com/watch?v=%d", i+1))[0]
		wantRow(t, n.made, j, "done "+filepath.Base(n.want))
		if b, _ := os.ReadFile(filepath.Join(videos, n.want)); strings.TrimSpace(string(b)) != fmt.Sprint(i+1) {
			t.Errorf("%s isn't there: %q", n.want, b)
		}
		want = append(want, n.want)
	}
	if got := files(videos); len(got) != len(want)+1 { // and the playlist's folder
		t.Errorf("in the folder: %q", got)
	}
}

// Each video of a playlist is in the folder as soon as it's finished, not when all of them are. The
// playlist is stopped after two and goes on: the third is downloaded, the first two aren't again.
func TestStopBetweenTracks(t *testing.T) {
	music, _, _ := shelf(t, `
for i in 1 2 3; do
	echo "[download] Downloading item $i of 3"
	skips track$i && continue
	echo $i >> "$0.fetched"
	part="$home/My list/00$i - Song.webm.part"
	if [ $i$n = 31 ]; then mkdir -p "$home/My list"; echo half > "$part"; say "PROG|400|1000|NA|1|1|NA|NA"; sleep 30; fi
	[ $i != 3 ] || rm "$part" || exit 1
	take $i "$home/My list/00$i - Song.mp3"; made track$i "$home/My list/00$i - Song.mp3"
done
`)
	for i := range 3 {
		sound(t, fmt.Sprint(i+1), 400+100*i)
	}
	addJobs([]string{"https://www.youtube.com/playlist?list=PLx"}, mp3)
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	until(t, "the third is coming", func() bool { return j.Pos == 3 && j.lastB > 0 })
	wantFiles(t, music, "WORK", "WORK/My list", "WORK/My list/003 - Song.webm.part", "My list", "My list/001 - Song.mp3", "My list/002 - Song.mp3")
	cancelJob(j.ID)
	over(t)
	wantRow(t, "stopped", j, "cancelled 001 - Song.mp3 | 002 - Song.mp3")
	retryJob(j.ID)
	over(t)
	wantRow(t, "gone on", j, "done 001 - Song.mp3 | 002 - Song.mp3 | 003 - Song.mp3")
	wantFiles(t, music, "My list", "My list/001 - Song.mp3", "My list/002 - Song.mp3", "My list/003 - Song.mp3")
	if b, _ := os.ReadFile(tools.ytdlp + ".fetched"); string(b) != "1\n2\n3\n3\n" {
		t.Errorf("downloaded: %q; want each once, and the third from its middle", b)
	}
}

// While a finished song gets its real artist, its lyrics and its cover, and when the pencil changes it,
// there's nothing next to it that a crash would leave there, and a file of the person's called ~Song stays.
func TestNothingHalfDoneInMusic(t *testing.T) {
	music, _, _ := shelf(t, `
f="$home/Fan - Song.mp3"; take 1 "$f"
say "SONG|{\"filepath\": \"$f\", \"artist\": \"Fan\", \"title\": \"Song\", \"uploader\": \"Fan\", \"duration\": 1}"
made x "$f"`)
	key := norm("Song") + "|1|" + norm("Fan") // (as Apple would have answered)
	songArtistCache.Store(key, "Band")
	t.Cleanup(func() { songArtistCache.Delete(key) })
	sound(t, "1", 440)
	put(t, music, "~Fan - Song.mp3")
	// What there is after each step of ffmpeg's, before ТЯГА goes on.
	slow, seen := filepath.Join(t.TempDir(), "ffmpeg"), filepath.Join(t.TempDir(), "seen")
	os.WriteFile(slow, []byte(`#!/bin/sh
"`+tools.ffmpeg+`" "$@"; r=$?
ls "`+music+`" >> "`+seen+`"
exit $r
`), 0o755)
	mu.Lock()
	tools.ffmpeg = slow
	mu.Unlock()

	j := run(t, mp3, "https://www.youtube.com/watch?v=x")[0]
	wantRow(t, "downloaded", j, "done Band - Song.mp3")
	if said := editJob(j.ID, "New", "Band"); said != "" {
		t.Errorf("the pencil: %s", said)
	}
	b, _ := os.ReadFile(seen)
	names := strings.Fields(strings.ReplaceAll(string(b), " ", "_"))
	slices.Sort(names)
	want := []string{"Band_-_Song.mp3", "Fan_-_Song.mp3", "~Fan_-_Song.mp3"}
	if names = slices.Compact(names); !slices.Equal(names, want) {
		t.Errorf("in the folder meanwhile: %q", names)
	}
	wantFiles(t, music, "Band - New.mp3", "~Fan - Song.mp3")
}

// ТЯГА was closed, or killed, in the middle of a playlist: the songs that were finished by then get their
// real artist (and cover, and lyrics) all the same, when the row goes on or the playlist is asked for again.
func TestClosedBeforeTheTags(t *testing.T) {
	music, _, _ := shelf(t, `
for i in 1 2; do
	echo "[download] Downloading item $i of 2"
	skips track$i && continue
	if [ $n$i = 12 ]; then touch "$0.second"; sleep 30; fi
	echo $i >> "$0.fetched"
	f="$home/Best/00$i - Song$i.mp3"
	take $i "$f"
	say "SONG|{\"filepath\": \"$f\", \"artist\": \"Fan\", \"title\": \"Song$i\", \"uploader\": \"Fan\", \"duration\": 1}"
	made track$i "$f"
done`)
	for i, s := range []string{"Song1", "Song2"} {
		key := norm(s) + "|1|" + norm("Fan") // (as Apple would have answered)
		songArtistCache.Store(key, "Band")
		t.Cleanup(func() { songArtistCache.Delete(key) })
		sound(t, fmt.Sprint(i+1), 440+100*i)
	}
	const list = "https://www.youtube.com/playlist?list=PLx"
	addJobs([]string{list}, mp3)
	until(t, "the second", func() bool { return fileExists(tools.ytdlp + ".second") })
	left, _ := os.ReadFile(archiveFile())
	mu.Lock()
	saved := unfinished()[0]
	mu.Unlock()
	cancelJob(jobs[0].ID)
	over(t) // (this ТЯГА goes on to the tags, one that's killed doesn't)
	sound := filepath.Join(music, "Best/001 - Song1.mp3")
	artist := func() string {
		tag := fileTags(sound, "")
		return tag.Artist
	}
	for _, again := range []string{"Resume", "asked for again"} {
		mu.Lock()
		jobs = []*Job{}
		mu.Unlock()
		os.Remove(sound)
		os.Link(tools.ytdlp+".1", sound)
		os.WriteFile(archiveFile(), left, 0o644)
		archMu.Lock()
		arch, archLoaded = nil, false
		archMu.Unlock()
		os.Remove(filepath.Join(music, "Best/002 - Song2.mp3"))
		fetched()
		if was := artist(); was != "" {
			t.Fatalf("it has the artist %q already", was)
		}

		var j *Job
		if again == "Resume" {
			j = comeBack(t, saved)
		} else {
			j = run(t, mp3, list)[0]
		}
		wantRow(t, again, j, "done 001 - Song1.mp3 | 002 - Song2.mp3")
		if got := fetched(); got != "2" {
			t.Errorf("%s: downloaded %q, want only the second", again, got)
		}
		if got := artist(); got != "Band" {
			t.Errorf("%s: the first song's artist is %q", again, got)
		}
	}
	b, _ := os.ReadFile(archiveFile())
	if strings.Contains(string(b), "Fan") {
		t.Errorf("there's still something to do: %s", b)
	}
}

// ТЯГА was killed when yt-dlp had finished the file and it wasn't moved out yet. The row comes back
// (queue.go), yt-dlp says the file is there, and it gets to its place.
func TestKilledBeforeTheMove(t *testing.T) {
	music, _, _ := shelf(t, `
[ -e "$home/Band - Song.mp3" ] || { echo "ERROR: started over" >&2; exit 1; }
echo "[download] $home/Band - Song.mp3 has already been downloaded"; made $id "$home/Band - Song.mp3"
`)
	work, done := filepath.Join(music, ".tyaga-1a2b"), 100
	put(t, work, "Band - Song.mp3")
	j := comeBack(t, savedJob{URL: "https://www.youtube.com/watch?v=song", Options: mp3, Title: "Song", Progress: &done, Work: work})
	wantRow(t, "after the crash", j, "done Band - Song.mp3")
	wantFiles(t, music, "Band - Song.mp3")
	if got := archivedAs("song"); !slices.Equal(got, j.paths) {
		t.Errorf("in the archive: %q", got)
	}
}

// Any number of files after one name at once: each gets one of its own, and none is written over. The
// ones that were there first too.
func TestGive(t *testing.T) {
	dir, home := t.TempDir(), t.TempDir()
	put(t, home, "Song.mp3", "Song (3).mp3")
	var wg sync.WaitGroup
	for i := range 20 {
		from := filepath.Join(dir, fmt.Sprint(i))
		os.WriteFile(from, []byte(from), 0o644)
		wg.Add(1)
		go func() {
			defer wg.Done()
			told := ""
			to, same, err := give(from, home, "Song", ".mp3", func(to string) { told = to }, nil)
			if b, _ := os.ReadFile(to); err != nil || same || told != to || string(b) != from {
				t.Errorf("%s → %s: %v, same %v, told %q, has %q in it", from, to, err, same, told, b)
			}
		}()
	}
	wg.Wait()
	for _, first := range []string{"Song.mp3", "Song (3).mp3"} {
		if b, _ := os.ReadFile(filepath.Join(home, first)); string(b) != "x" {
			t.Errorf("%s was there and now has %q in it", first, b)
		}
	}
	if got := files(home); len(got) != 22 || !slices.Contains(got, "Song (22).mp3") {
		t.Errorf("%d files: %q", len(got), got)
	}
}

// A name that would take a file out of the folder it goes to is refused, wherever the name comes
// from, and the file stays where it was.
func TestGiveStaysInside(t *testing.T) {
	home := filepath.Join(t.TempDir(), "a", "Music")
	from := filepath.Join(t.TempDir(), "made")
	put(t, filepath.Dir(from), "made")
	names := []string{"../Song", "../../Song", "x/../../Song", "/Song"}
	if runtime.GOOS == "windows" {
		names = append(names, `..\Song`, `C:\Song`, "C:Song")
	}
	for _, name := range names {
		if to, _, err := give(from, home, name, ".mp3", nil, nil); err == nil || !fileExists(from) {
			t.Fatalf("%q went to %s: %v", name, to, err)
		}
	}
	// A folder inside is fine: a playlist's.
	if to, _, err := give(from, home, "List/Song", ".mp3", nil, nil); err != nil || to != filepath.Join(home, "List", "Song.mp3") {
		t.Errorf("a playlist's file: %s, %v", to, err)
	}
}

// The downloads folder was changed to one on another disk while the row was stopped: what's in its
// working folder can't just be renamed.
func TestOtherDisk(t *testing.T) {
	here, there := t.TempDir(), t.TempDir()
	put(t, filepath.Join(here, "Album"), "01.mp3", "02.mp3")
	put(t, here, "Song.mp3", "probe")
	how := copyOver
	if shm, err := os.MkdirTemp("/dev/shm", "tyaga"); err == nil { // on Linux that's really another disk
		t.Cleanup(func() { os.RemoveAll(shm) })
		if errors.Is(os.Rename(filepath.Join(here, "probe"), filepath.Join(shm, "probe")), syscall.EXDEV) {
			there, how = shm, move
		}
	}
	os.Remove(filepath.Join(here, "probe"))
	for _, name := range []string{"Song.mp3", "Album"} {
		if err := how(filepath.Join(here, name), filepath.Join(there, name)); err != nil {
			t.Error(err)
		}
	}
	wantFiles(t, there, "Album", "Album/01.mp3", "Album/02.mp3", "Song.mp3")
	wantFiles(t, here)
}

// What Windows says about a file in use is in its own language, and explain goes by the number.
func TestOSError(t *testing.T) {
	want := "[Errno 13] "
	if runtime.GOOS == "windows" {
		want = "[WinError 13] "
	}
	if got := osError(&os.LinkError{Op: "rename", Old: "a", New: "b", Err: syscall.Errno(13)}); !strings.HasPrefix(got, want) {
		t.Errorf("%q, want it to begin with %q", got, want)
	}
	if got := explain("ERROR: " + osError(&os.PathError{Op: "open", Path: "a", Err: syscall.ENOSPC})); runtime.GOOS != "windows" && got != saidFull {
		t.Errorf("no space left: %q", got)
	}
}
