package main

import (
	"slices"
	"strings"
	"testing"
)

// The steps a row goes through while the real yt-dlp (2026.12.12) prints this: each in words that
// someone who has never heard of yt-dlp understands, and none that's over before it can be read.
func TestSteps(t *testing.T) {
	const start = `[youtube] Extracting URL: https://www.youtube.com/watch?v=dQw4w9WgXcQ
[youtube] dQw4w9WgXcQ: Downloading webpage
[youtube] dQw4w9WgXcQ: Downloading tv client config
[youtube] dQw4w9WgXcQ: Downloading tv player API JSON
[youtube] dQw4w9WgXcQ: Downloading player 4fcd6e4a
[youtube] [jsc:deno] Solving JS challenges using deno
[youtube] dQw4w9WgXcQ: Downloading m3u8 information
`
	asked := []string{"Reading the video page", "Asking YouTube about the video", "Passing YouTube's check"}
	for name, c := range map[string]struct {
		mode, lines string
		steps       []string
	}{
		"a video without its ads": {"video", `[SponsorBlock] Fetching SponsorBlock segments
[SponsorBlock] Found 1 segments in the SponsorBlock database
[info] dQw4w9WgXcQ: Downloading 1 format(s): 299+140
[download] Destination: /x/.tyaga-1/Song.f299.mp4
[download] 100% of 30.00MiB in 00:00:08 at 3.61MiB/s
[download] Destination: /x/.tyaga-1/Song.f140.m4a
[Merger] Merging formats into "/x/.tyaga-1/Song.mp4"
Deleting original file /x/.tyaga-1/Song.f299.mp4 (pass -k to keep)
[VideoRemuxer] Not remuxing media file "/x/.tyaga-1/Song.mp4"; already is in target format mp4
[ModifyChapters] Re-encoding "/x/.tyaga-1/Song.mp4" with appropriate keyframes
[ModifyChapters] Removing chapters from /x/.tyaga-1/Song.mp4
[Metadata] Adding metadata to "/x/.tyaga-1/Song.mp4"
[EmbedThumbnail] mutagen: Adding thumbnail to "/x/.tyaga-1/Song.mp4"
[MoveFiles] Moving file "/x/.tyaga-1/Song.mp4" to "/x/Song.mp4"
`, []string{"Finding where the ads are", "Downloading the picture", "Downloading the sound", "Joining the picture and the sound", "Cutting out the ads", "Adding the cover"}},
		"a song that has none": {"audio", `[SponsorBlock] Fetching SponsorBlock segments
[SponsorBlock] No matching segments were found in the SponsorBlock database
[info] dQw4w9WgXcQ: Downloading 1 format(s): 251
[download] Destination: /x/.tyaga-1/Song.webm
[ExtractAudio] Destination: /x/.tyaga-1/Song.mp3
[ModifyChapters] SponsorBlock information is unavailable
[EmbedThumbnail] ffmpeg: Adding thumbnail to "/x/.tyaga-1/Song.mp3"
`, []string{"Finding where the ads are", "Downloading the sound", "Converting to MP3", "Adding the cover"}},
	} {
		j, steps := &Job{Options: Options{Mode: c.mode}}, []string{}
		eachLine(strings.NewReader(start+c.lines), func(l string) {
			onLine(j, l)
			if n := len(j.Log); n > 0 && (len(steps) == 0 || steps[len(steps)-1] != j.Log[n-1]) {
				steps = append(steps, j.Log[n-1])
			}
		})
		if want := append(slices.Clone(asked), c.steps...); !slices.Equal(steps, want) {
			t.Errorf("%s:\n%q\nwant\n%q", name, steps, want)
		}
	}
}
