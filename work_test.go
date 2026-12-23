package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// What could be a working folder: told by the path alone, so this deletes nothing.
func TestIsWork(t *testing.T) {
	dir, _ := filepath.Abs("music") // with a drive letter on Windows
	for p, want := range map[string]bool{
		filepath.Join(dir, ".tyaga-1a2b"):             true,
		filepath.Join(dir, ".tyaga-1a2b") + "/":       true, // the same folder
		filepath.Join(dir, ".tyaga-1a2b") + "/..":     false,
		filepath.Join(dir, ".tyaga-1a2b", "Song.mp3"): false,
		filepath.Join(dir, ".tyaga-1a2b") + "\n":      false,
		filepath.Join(dir, ".tyaga-1a2bc"):            false,
		filepath.Join(dir, ".tyaga-1a2"):              false,
		filepath.Join(dir, ".tyaga-1A2B"):             false,
		filepath.Join(dir, ".tyaga-notes"):            false,
		filepath.Join(dir, ".tyaga-data"):             false, // ТЯГА's own folder on Linux
		filepath.Join(dir, "tyaga-1a2b"):              false,
		filepath.Join(dir, "x.tyaga-1a2b"):            false,
		dir:                                           false,
		".tyaga-1a2b":                                 false, // in whatever folder ТЯГА was started from
		"":                                            false,
		".":                                           false,
		"..":                                          false,
		"/":                                           false,
	} {
		if got := isWork(p); got != want {
			t.Errorf("isWork(%q) = %v", p, got)
		}
	}
}

// put makes files with these names in a folder.
func put(t *testing.T, dir string, names ...string) {
	t.Helper()
	os.MkdirAll(dir, 0o755)
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// What a run leaves in its working folder, wherever it was stopped (as measured with the real
// yt-dlp), and what of it the next run can go on from.
func TestTidyWork(t *testing.T) {
	for _, c := range []struct {
		when, ext  string
		have, left []string
	}{
		{"downloading", ".mp3", []string{"Song.webm.part", "Song.webp"}, []string{"Song.webm.part"}},
		{"downloading in pieces", ".mp4", []string{"Song.f137.mp4.part", "Song.f137.mp4.part-Frag12", "Song.f137.mp4.part-Frag13.part", "Song.f137.mp4.ytdl"},
			[]string{"Song.f137.mp4.part", "Song.f137.mp4.part-Frag12", "Song.f137.mp4.part-Frag13.part", "Song.f137.mp4.ytdl"}},
		{"converting: half an .mp3 next to what it's made from", ".mp3", []string{"Song.mp3", "Song.webm", "Song.jpg"}, []string{"Song.webm"}},
		{"converted, being tagged", ".mp3", []string{"Song.mp3", "Song.temp.mp3", "Song.jpg", "Song.webp"}, []string{"Song.mp3"}},
		{"joining the picture and the sound", ".mp4", []string{"Song.f137.mp4", "Song.f140.m4a", "Song.temp.mp4"}, []string{"Song.f137.mp4", "Song.f140.m4a"}},
		{"the picture is there, the sound is coming", ".mp4", []string{"Song.f137.mp4", "Song.f140.m4a.part"}, []string{"Song.f137.mp4", "Song.f140.m4a.part"}},
		{"cutting the sponsors out", ".mp3", []string{"Song.uncut.mp3", "Song.mp3", "Song.temp.mp3"}, []string{"Song.mp3"}},
		{"only the picture so far", ".mp3", []string{"Song.webp"}, nil},
		{"nothing so far", ".mp3", nil, nil},
	} {
		dir := filepath.Join(t.TempDir(), ".tyaga-1a2b")
		put(t, dir, c.have...)
		left, err := tidyWork(dir, c.ext)
		if err != nil || left != (c.left != nil) {
			t.Errorf("%s: %v, %v", c.when, left, err)
		}
		if got := files(dir); !slices.Equal(got, c.left) {
			t.Errorf("%s: %q is left, want %q", c.when, got, c.left)
		}
		if there := dirExists(dir); there != left {
			t.Errorf("%s: the folder itself: %v", c.when, there)
		}
	}
}

// Nothing is tidied up or deleted in a folder that isn't a working one, by its name, by what it is
// or by where it leads.
func TestOnlyWorkFolders(t *testing.T) {
	music, other := t.TempDir(), t.TempDir()
	put(t, music, "Song.mp3", "Song.webm.part", "cover.jpg", ".tyaga-0123")
	put(t, filepath.Join(music, ".tyaga-notes"), "notes.jpg")
	put(t, other, "photo.jpg", "Song.mp3")
	link := filepath.Join(music, ".tyaga-4567")
	if err := os.Symlink(other, link); err != nil { // (Windows allows links only to an administrator)
		put(t, music, ".tyaga-4567")
	}
	before, beforeOther := files(music), files(other)
	for _, p := range []string{music, filepath.Join(music, "Song.mp3"), filepath.Join(music, ".tyaga-0123"), filepath.Join(music, ".tyaga-notes"), link, filepath.Join(music, ".tyaga-89ab")} {
		if left, err := tidyWork(p, ".mp3"); left || err != nil {
			t.Errorf("tidyWork(%s) = %v, %v", p, left, err)
		}
		if err := deleteWork(p); err != nil {
			t.Errorf("deleteWork(%s) = %v", p, err)
		}
	}
	if got := files(music); !slices.Equal(got, before) {
		t.Errorf("the folder had %q, now %q", before, got)
	}
	if got := files(other); !slices.Equal(got, beforeOther) {
		t.Errorf("the folder behind the link had %q, now %q", beforeOther, got)
	}

	own := filepath.Join(music, ".tyaga-1a2b")
	put(t, own, "Song.webm.part")
	if err := deleteWork(own); err != nil || dirExists(own) {
		t.Errorf("a working folder isn't deleted: %v", err)
	}
}

// A new working folder never gets the name of one that's about to be deleted.
func TestNewWork(t *testing.T) {
	dir := t.TempDir()
	dropped := map[string]bool{}
	for i := range 1 << 16 { // every name but one
		if i != 0xbeef {
			dropped[filepath.Join(dir, ".tyaga-"+string("0123456789abcdef"[i>>12])+string("0123456789abcdef"[i>>8&15])+string("0123456789abcdef"[i>>4&15])+string("0123456789abcdef"[i&15]))] = true
		}
	}
	for range 20 {
		if p, err := newWork(dir, dropped); err == nil && filepath.Base(p) != ".tyaga-beef" {
			t.Errorf("%s is being deleted", p)
		}
	}
	dropped = map[string]bool{}
	a, _ := newWork(dir, dropped)
	b, _ := newWork(dir, dropped)
	if a == b || !isWork(a) || !isWork(b) || !dirExists(a) || !dirExists(b) {
		t.Errorf("two new ones: %q, %q", a, b)
	}
	if p, err := newWork(filepath.Join(dir, "not there"), nil); err == nil {
		t.Errorf("in a folder that isn't there: %q", p)
	}
}

// On Linux a folder can be called "Music: best", and yt-dlp, told to work in it, would make a
// "Music# best" next to it (--windows-filenames): it's started in there and told "." instead.
func TestOddFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such names")
	}
	dir := t.TempDir()
	for picked, odd := range map[string]bool{
		"Music: best/Video": true,
		"Songs etc./Audio":  true,
		"What? \"Now\" ":    true,
		"Музыка (2) ...":    true,
		"$HOME made":        true, // (it puts variables' values in)
		"Plain, v1.2 & Co":  false,
	} {
		j := &Job{dir: filepath.Join(dir, picked)}
		os.MkdirAll(j.dir, 0o755) // what openWork does
		if err := j.openWork(); err != nil || filepath.Dir(j.work) != j.dir || !dirExists(j.work) {
			t.Errorf("%q: the working folder is %q (%v)", picked, j.work, err)
		}
		want := j.work
		if odd {
			want = "."
		}
		if got := j.ytFolder(); got != want {
			t.Errorf("%q: yt-dlp is told %q, want %q", picked, got, want)
		}
		if got, want := j.at("Song.mp3"), filepath.Join(j.work, "Song.mp3"); got != want {
			t.Errorf("%q: a file it calls Song.mp3 is taken to be %q", picked, got)
		}
	}
}

// A working folder that can't be seen or read isn't a deleted one: what's in it isn't given up.
func TestWorkOutOfSight(t *testing.T) {
	dir := t.TempDir()
	drive := filepath.Join(dir, "stick")
	work := filepath.Join(drive, "music", ".tyaga-1a2b")
	put(t, work, "Song.webm.part")
	check := func(when string, tells bool) {
		t.Helper()
		left, err := tidyWork(work, ".mp3")
		if left == tells || (err == nil) != tells {
			t.Errorf("%s: tidyWork says %v, %v", when, left, err)
		}
		if err := deleteWork(work); (err == nil) != tells {
			t.Errorf("%s: deleteWork says %v", when, err)
		}
	}
	os.Rename(drive, drive+".away")
	check("the drive isn't there", false)
	os.WriteFile(drive, nil, 0o644)
	check("something else is there", false)
	os.Remove(drive)
	os.MkdirAll(filepath.Dir(work), 0o755)
	check("deleted by hand", true)
	os.RemoveAll(drive)
	os.Rename(drive+".away", drive)
	if os.Geteuid() > 0 && runtime.GOOS != "windows" { // (root reads everything)
		os.Chmod(work, 0)
		if left, err := tidyWork(work, ".mp3"); !left || err == nil {
			t.Errorf("can't be read: tidyWork says %v, %v", left, err)
		}
		os.Chmod(work, 0o755)
	}
	if left, err := tidyWork(work, ".mp3"); !left || err != nil || !fileExists(filepath.Join(work, "Song.webm.part")) {
		t.Errorf("back again: %v, %v, %q", left, err, files(drive))
	}
}
