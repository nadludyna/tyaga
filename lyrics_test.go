package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeLRCLIB: Digital Love by Daft Punk, 301 s, timed; "get" knows only the album version.
func fakeLRCLIB(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.URL.Path == "/api/get" && q.Get("track_name") == "Digital Love" && q.Get("album_name") == "Discovery":
			fmt.Fprint(w, `{"artistName":"Daft Punk","trackName":"Digital Love","duration":301,"plainLyrics":"Last night, I had a dream about you","syncedLyrics":"[00:24.09] Last night, I had a dream about you"}`)
		case r.URL.Path == "/api/search" && q.Get("track_name") == "Digital Love":
			fmt.Fprint(w, `[
				{"artistName":"Someone Else","trackName":"Digital Love","duration":300,"plainLyrics":"wrong artist"},
				{"artistName":"Daft Punk","trackName":"Digital Love (Live)","duration":420,"plainLyrics":"live, too long"},
				{"artistName":"Daft Punk","trackName":"Digital Love","duration":300,"plainLyrics":"plain only"},
				{"artistName":"Daft Punk","trackName":"Digital Love","duration":302,"plainLyrics":"Last night","syncedLyrics":"[00:24.09] Last night"}]`)
		case r.URL.Path == "/api/search" && q.Get("track_name") == "Aerodynamic":
			fmt.Fprint(w, `[{"artistName":"Daft Punk","trackName":"Aerodynamic","duration":212,"instrumental":true}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	saved := lrclibURL
	lrclibURL = srv.URL + "/api"
	lyricsCache = sync.Map{}
	t.Cleanup(func() { lrclibURL = saved; lyricsCache = sync.Map{} })
}

// TestFindLyrics: the recording itself, else the timed lyrics of the same song closest in
// length; another artist, a live version, an instrumental and a song of another length: none.
func TestFindLyrics(t *testing.T) {
	fakeLRCLIB(t)
	if l := findLyrics("Daft Punk", "Digital Love", "Discovery", 301); l == nil || !strings.Contains(l.Synced, "[00:24.09]") {
		t.Errorf("the album's recording: %+v", l)
	}
	if l := findLyrics("Daft Punk", "Digital Love", "", 300); l == nil || l.Synced == "" || l.Sec != 302 {
		t.Errorf("by search: want the timed ones, 302 s; got %+v", l)
	}
	for _, c := range []struct {
		artist, title string
		sec           float64
	}{{"Daft Punk", "Digital Love", 360}, {"Daft Punk", "Aerodynamic", 212}, {"Daft Punk", "Digital Love", 0}, {"", "Digital Love", 301}} {
		if l := findLyrics(c.artist, c.title, "", c.sec); l != nil {
			t.Errorf("%v: lyrics where there should be none: %+v", c, l)
		}
	}
}

// TestPutLyrics: real files. An MP3 (ffmpeg's ID3v2.4, and v2.3 as ТЯГА's cover step writes
// it) gets a real lyrics frame, its other tags kept, a second time replacing the first; an M4A
// gets them in its tags; the .lrc only when the file is as long as the timed recording.
func TestPutLyrics(t *testing.T) {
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
	l := &lyrics{Plain: "Last night\nПривет", Synced: "[00:01.00] Last night\n[00:02.00] Привет", Sec: 5}
	tags := func(p string) string {
		out, err := exec.Command(ffprobe, "-v", "error", "-show_entries", "format=duration:format_tags", "-of", "default=nw=1", p).Output()
		if err != nil {
			t.Fatalf("%s doesn't read any more: %v", p, err)
		}
		return string(out)
	}
	for _, c := range []struct{ name, extra string }{{"v24.mp3", ""}, {"v23.mp3", "-id3v2_version 3"}, {"song.m4a", ""}} {
		p := filepath.Join(dir, c.name)
		args := []string{"-v", "error", "-y", "-f", "lavfi", "-i", "sine=d=5", "-metadata", "title=Song", "-metadata", "artist=Band"}
		args = append(append(args, strings.Fields(c.extra)...), p)
		if out, err := exec.Command(ffmpeg, args...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		if !putLyrics("", p, l, 5) || !putLyrics("", p, l, 5) {
			t.Fatalf("%s: no lyrics put in", c.name)
		}
		got := tags(p)
		key := "TAG:lyrics-XXX=Last night\nПривет"
		if strings.HasSuffix(c.name, ".m4a") {
			key = "TAG:lyrics=Last night\nПривет"
		}
		if strings.Count(got, key) != 1 || !strings.Contains(got, "TAG:title=Song") || !strings.Contains(got, "TAG:artist=Band") || !strings.Contains(got, "duration=5.") {
			t.Errorf("%s: want the lyrics once, the title, the artist and the sound:\n%s", c.name, got)
		}
		if b, err := os.ReadFile(strings.TrimSuffix(p, filepath.Ext(p)) + ".lrc"); err != nil || !strings.HasPrefix(string(b), "[00:01.00] Last night") {
			t.Errorf("%s: no .lrc next to it (%v)", c.name, err)
		}
	}
	// Shorter than the recording (SponsorBlock cut its intro): the times would be off.
	p := filepath.Join(dir, "cut.mp3")
	exec.Command(ffmpeg, "-v", "error", "-y", "-f", "lavfi", "-i", "sine=d=2", p).Run()
	putLyrics("", p, l, 2)
	if _, err := os.Stat(filepath.Join(dir, "cut.lrc")); err == nil {
		t.Errorf("a .lrc for a song shorter than the recording it's timed for")
	}
}
