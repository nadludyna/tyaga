package main

import (
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestEachLine(t *testing.T) {
	long := strings.Repeat("x", 2_000_000)
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"one\ntwo\n\nthree", []string{"one", "two", "three"}},
		{"Windows\r\nends\r\nthem so\r\n", []string{"Windows", "ends", "them so"}},
		{"frame=1\rframe=2\rframe=3\ndone\n", []string{"frame=1", "frame=2", "frame=3", "done"}},
		// yt-dlp's own words, both with a \r to overwrite the progress on a screen.
		{"\r[download] File is smaller than min-filesize\n", []string{"[download] File is smaller than min-filesize"}},
		{"ERROR: \r[download] Got error: HTTP Error 403: Forbidden\n", []string{"ERROR: [download] Got error: HTTP Error 403: Forbidden"}},
		{long + "\nafter\n", []string{long[:maxLine], "after"}},
		{"", nil},
	} {
		for name, r := range map[string]io.Reader{"whole": strings.NewReader(c.in), "in bits": iotest.HalfReader(strings.NewReader(c.in))} {
			var got []string
			eachLine(r, func(line string) { got = append(got, line) })
			if !slices.Equal(got, c.want) {
				t.Errorf("%.40q, %s: %.200q, want %.200q", c.in, name, got, c.want)
			}
		}
	}
}

// 2 MB with no end of a line in them, as the status ffmpeg writes over and over: ТЯГА stopped
// reading after 1 MB, the pipe filled up, and the row was downloading for ever.
func TestEndlessLine(t *testing.T) {
	home, _ := standIn(t, `
head -c 2000000 /dev/zero | tr '\0' x
head -c 2000000 /dev/zero | tr '\0' x >&2
touch "$home/Song.mp4"
echo; say "FILE|$home/Song.mp4"
`)
	j := add("https://www.youtube.com/watch?v=dQw4w9WgXcQ")[0]
	until(t, "done", is(j, "done"))
	if _, err := os.Stat(home + "/Song.mp4"); err != nil || !slices.Equal(j.Files, []string{"Song.mp4"}) {
		t.Errorf("%v, files %q", err, j.Files)
	}
}
