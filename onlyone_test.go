package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A link taken for one video brings one, whatever is there; a playlist keeps what was picked.
func TestOnlyOneAsked(t *testing.T) {
	items := func(j *Job) string { return value(buildArgs(j), "--playlist-items") }
	for name, c := range map[string]struct {
		j    *Job
		want string
	}{
		"a video":                   {&Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: Options{Mode: "video"}}, "1"},
		"a fragment":                {&Job{URL: "https://youtu.be/dQw4w9WgXcQ", Options: Options{Mode: "audio", Format: "mp3", From: "0:10"}}, "1"},
		"a playlist":                {&Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: Options{Mode: "video"}}, ""},
		"some videos of a playlist": {&Job{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: Options{Mode: "video", Items: "2,5"}}, "2,5"},
	} {
		if got := items(c.j); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// pages serves web pages for the real yt-dlp, each a list of videos to it: /3 has three, /1 one. It
// gives ТЯГА that yt-dlp and an empty list; skipped where it isn't installed (CI has it).
func pages(t *testing.T) (address, home string) {
	ytdlp, err := exec.LookPath("yt-dlp")
	ffmpeg, err2 := exec.LookPath("ffmpeg")
	if err != nil || err2 != nil {
		t.Skip("yt-dlp or ffmpeg is not installed")
	}
	clip := filepath.Join(t.TempDir(), "clip.mp4")
	if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc2=s=160x120:d=1", "-f", "lavfi", "-i", "sine=d=1", clip).CombinedOutput(); err != nil {
		t.Skipf("this ffmpeg can't make the video: %v: %s", err, out)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".mp4") {
			http.ServeFile(w, r, clip)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<!doctype html><title>Page</title>"))
		n, _ := strconv.Atoi(r.URL.Path[1:])
		for i := range n {
			fmt.Fprintf(w, `<video src="/%d.mp4"></video>`, i)
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("NO_PROXY", "127.0.0.1")
	home, _ = standIn(t, "")
	mu.Lock()
	tools.ytdlp, tools.ffmpeg = ytdlp, ffmpeg
	mu.Unlock()
	return srv.URL, home
}

// A page with three videos: the first one comes, and the row says so.
func TestOnlyOneForReal(t *testing.T) {
	address, home := pages(t)
	for page, note := range map[string]string{"/3": "This page has several videos, so only the first one.", "/1": ""} {
		os.RemoveAll(home)
		j := add(address + page)[0]
		until(t, "over", func() bool { return j.Status == "done" || j.Status == "error" })
		mu.Lock()
		if got := files(home); j.Status != "done" || !slices.Equal(got, []string{"Page (1).mp4"}) || j.Note != note || j.Title != "Page (1)" {
			t.Errorf("%s: %s (%s), files %q, title %q, note %q", page, j.Status, j.ErrorRaw, got, j.Title, j.Note)
		}
		mu.Unlock()
	}
}

// A film that a site gives in parts: the first one comes, and stays where the row says it is. yt-dlp
// joins such parts by itself, or gives the only one the film's name, after it has said that name.
func TestOnlyOnePart(t *testing.T) {
	address, home := pages(t)
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o755), os.WriteFile(p, []byte(text), 0o755)); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("plugins/film/yt_dlp_plugins/extractor/film.py", `
from yt_dlp.extractor.common import InfoExtractor


class FilmIE(InfoExtractor):
    _VALID_URL = r'https?://.+/(?P<id>film)$'

    def _real_extract(self, url):
        parts = [{'id': f'{i}', 'title': f'Film, part {i}', 'url': f'{url}{i}.mp4', 'ext': 'mp4'} for i in (1, 2, 3)]
        return self.playlist_result(parts, 'film', 'Film', multi_video=True)
`)
	mu.Lock()
	tools.ytdlp = write("yt-dlp", `#!/bin/sh
for a; do
	shift
	case $a in --no-plugin-dirs) set -- "$@" --plugin-dirs "`+dir+`/plugins" ;; *) set -- "$@" "$a" ;; esac
done
exec "`+tools.ytdlp+`" "$@"
`)
	mu.Unlock()
	j := add(address + "/film")[0]
	until(t, "over", func() bool { return j.Status == "done" || j.Status == "error" })
	mu.Lock()
	defer mu.Unlock()
	if got := files(home); j.Status != "done" || !slices.Equal(got, []string{"Film, part 1.mp4"}) || !slices.Equal(j.Files, got) || j.Note != onlyFirst {
		t.Errorf("%s (%s), files %q, on the disk %q, note %q", j.Status, j.ErrorRaw, j.Files, got, j.Note)
	}
}

// Videos picked from a list are counted among themselves: the third of three is "[2/2]", not "[3/2]".
func TestPickedAreCounted(t *testing.T) {
	address, _ := pages(t)
	addJobs([]string{address + "/3"}, Options{Mode: "video", Playlist: true, Items: "1,3"})
	mu.Lock()
	j := jobs[0]
	mu.Unlock()
	for _, title := range []string{"[1/2] Page (1)", "[2/2] Page (3)"} {
		until(t, title, func() bool { return j.Title == title })
	}
}
