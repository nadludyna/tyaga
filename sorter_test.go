package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Which formats a video is downloaded in: lists as YouTube gives them (yt-dlp's -J), and what
// yt-dlp 2026.12.12 takes from each with ТЯГА's -S and -f. pick has to take the same.

// pic and snd are formats of a five-minute video. grade is YouTube's own, as yt-dlp counts it:
// 0 for 144p, 5 for 240p and so on up to 12 for 4320p; 3 for a good sound.
func pic(id string, w, h int, fps float64, codec string, grade, mb float64) format {
	return format{ID: id, Width: w, Height: h, Fps: fps, Vcodec: codec, Acodec: "none", DynamicRange: "SDR",
		Quality: grade, Filesize: mb * 1e6, Protocol: "https", Source: -1, Lang: -1}
}

func snd(id, codec string, kbps, grade, mb float64) format {
	return format{ID: id, Vcodec: "none", Acodec: codec, Tbr: kbps, Quality: grade, Filesize: mb * 1e6,
		Channels: 2, Protocol: "https", Source: -1, Lang: -1}
}

func inHDR(f format) format { f.DynamicRange = "HDR10"; return f }

// streamed: the same in pieces (HLS), of which only the bitrate is known. whole: with its sound.
func streamed(f format, kbps, source float64) format {
	f.Protocol, f.Filesize, f.Tbr, f.Source = "m3u8_native", 0, kbps, source
	return f
}

func whole(f format) format { f.Acodec, f.Channels = "mp4a.40.2", 2; return f }

func join(lists ...[]format) (all []format) {
	for _, l := range lists {
		all = append(all, l...)
	}
	return all
}

var (
	// What every video has: the storyboard and seven sounds, two of them evened out in volume (drc).
	ytSounds = []format{
		{ID: "sb0", Width: 160, Height: 90, Fps: 0.5, Vcodec: "none", Acodec: "none", Protocol: "mhtml"},
		snd("139", "mp4a.40.5", 49, 2, 1.8), snd("249", "opus", 50, 2, 1.9), snd("250", "opus", 66, 2, 2.5),
		snd("140", "mp4a.40.2", 129.5, 3, 4.9), snd("140-drc", "mp4a.40.2", 129.5, 2.5, 4.9),
		snd("251", "opus", 135, 3, 5.1), snd("251-drc", "opus", 135, 2.5, 5.1),
	}
	// H.264 up to 480p, and the only one that comes with its sound.
	ytSmall = join(ytSounds, []format{
		whole(pic("18", 640, 360, 30, "avc1.42001E", 6, 20)),
		pic("160", 256, 144, 30, "avc1.4d400c", 0, 3), pic("133", 426, 240, 30, "avc1.4d4015", 5, 6),
		pic("134", 640, 360, 30, "avc1.4d401e", 6, 12), pic("135", 854, 480, 30, "avc1.4d401f", 7, 24),
	})
	yt720 = join(ytSmall, []format{
		pic("136", 1280, 720, 30, "avc1.64001f", 8, 45), pic("247", 1280, 720, 30, "vp09.00.31.08", 8, 40),
		pic("244", 854, 480, 30, "vp09.00.30.08", 7, 20), pic("398", 1280, 720, 30, "av01.0.05M.08", 8, 30),
	})
	yt1080 = join(yt720, []format{
		pic("137", 1920, 1080, 30, "avc1.640028", 9, 95),
		streamed(pic("232", 1280, 720, 30, "avc1.4d401f", 8, 0), 2700, -1),
		streamed(pic("270", 1920, 1080, 30, "avc1.640028", 9, 0), 5000, -1),
		streamed(pic("616", 1920, 1080, 30, "vp09.00.40.08", 9, 0), 6000, 99),
		{ID: "234", Vcodec: "none", Protocol: "m3u8_native", Quality: -1, Source: -1, Lang: -1}, // a sound: nothing said of its codec
	})
)

var (
	qualities = []int{0, 4320, 2160, 1440, 1080, 720, 480, 360, 240, 144}
	takes     = []struct {
		name string
		fs   []format
		want string // for each of qualities
	}{
		// H.264 up to 1080p, 60 frames of them over 30; above it VP9 before AV1, and SDR before HDR.
		{"4K at 60 fps with HDR", join(ytSmall, []format{
			pic("136", 1280, 720, 30, "avc1.64001f", 8, 45), pic("137", 1920, 1080, 30, "avc1.640028", 9, 95),
			pic("298", 1280, 720, 60, "avc1.4d4020", 8, 70), pic("299", 1920, 1080, 60, "avc1.64002a", 9, 150),
			pic("278", 256, 144, 30, "vp09.00.11.08", 0, 3), pic("242", 426, 240, 30, "vp09.00.20.08", 5, 6),
			pic("243", 640, 360, 30, "vp09.00.21.08", 6, 11), pic("244", 854, 480, 30, "vp09.00.30.08", 7, 20),
			pic("302", 1280, 720, 60, "vp09.00.40.08", 8, 55), pic("303", 1920, 1080, 60, "vp09.00.41.08", 9, 100),
			pic("308", 2560, 1440, 60, "vp09.00.50.08", 10, 300), pic("315", 3840, 2160, 60, "vp09.00.51.08", 11, 700),
			inHDR(pic("335", 1920, 1080, 60, "vp09.02.41.10.01.09.16.09.00", 9, 150)),
			inHDR(pic("336", 2560, 1440, 60, "vp09.02.50.10.01.09.16.09.00", 10, 380)),
			inHDR(pic("337", 3840, 2160, 60, "vp09.02.51.10.01.09.16.09.00", 11, 800)),
			pic("398", 1280, 720, 60, "av01.0.08M.08", 8, 36), pic("399", 1920, 1080, 60, "av01.0.09M.08", 9, 66),
			pic("400", 2560, 1440, 60, "av01.0.12M.08", 10, 200), pic("401", 3840, 2160, 60, "av01.0.13M.08", 11, 420),
			inHDR(pic("701", 3840, 2160, 60, "av01.0.13M.10.0.110.09.16.09.0", 11, 480)),
		}), "315+140 315+140 315+140 308+140 299+140 298+140 135+140 18 133+140 160+140"},
		{"nothing above 720p", yt720,
			"136+140 136+140 136+140 136+140 136+140 136+140 135+140 18 133+140 160+140"},
		{"no H.264", join(ytSounds, []format{
			pic("243", 640, 360, 30, "vp09.00.21.08", 6, 11), pic("244", 854, 480, 30, "vp09.00.30.08", 7, 20),
			pic("247", 1280, 720, 30, "vp09.00.31.08", 8, 40), pic("248", 1920, 1080, 30, "vp09.00.40.08", 9, 70),
			pic("271", 2560, 1440, 30, "vp09.00.50.08", 10, 190), pic("313", 3840, 2160, 30, "vp09.00.50.08", 11, 500),
			pic("397", 854, 480, 30, "av01.0.04M.08", 7, 14), pic("398", 1280, 720, 30, "av01.0.05M.08", 8, 28),
			pic("399", 1920, 1080, 30, "av01.0.08M.08", 9, 50), pic("400", 2560, 1440, 30, "av01.0.12M.08", 10, 150),
			pic("401", 3840, 2160, 30, "av01.0.12M.08", 11, 350), pic("571", 7680, 4320, 30, "av01.0.16M.08", 12, 900),
		}), "571+140 571+140 313+140 271+140 248+140 247+140 244+140 243+140 243+140 243+140"},
		{"in pieces too", yt1080,
			"137+140 137+140 137+140 137+140 137+140 136+140 135+140 18 133+140 160+140"},
		{"in pieces with the sound", join(yt1080, []format{
			whole(streamed(pic("95", 1280, 720, 30, "avc1.64001f", 8, 0), 2900, -2)),
			whole(streamed(pic("96", 1920, 1080, 30, "avc1.640028", 9, 0), 5200, -2)),
		}), "96 96 96 96 96 95 135+140 18 133+140 160+140"},
		{"vertical", vertical,
			"137+140 137+140 137+140 137+140 137+140 136+140 135+140 18 18 18"},
		// 1440p of a wide film is 1072 lines, which "1080p" would let through.
		{"a wide film", wideFilm,
			"313+140 313+140 313+140 271+140 137+140 136+140 135+140 18 18 18"},
	}
	vertical = join(ytSounds, []format{
		whole(pic("18", 360, 640, 30, "avc1.42001E", 6, 3)),
		pic("134", 360, 640, 30, "avc1.4d401e", 6, 2), pic("135", 480, 854, 30, "avc1.4d401f", 7, 4),
		pic("136", 720, 1280, 30, "avc1.64001f", 8, 8), pic("137", 1080, 1920, 30, "avc1.640028", 9, 18),
		pic("248", 1080, 1920, 30, "vp09.00.40.08", 9, 14), pic("399", 1080, 1920, 30, "av01.0.08M.08", 9, 10),
	})
	wideFilm = join(ytSounds, []format{
		whole(pic("18", 640, 268, 24, "avc1.42001E", 6, 15)),
		pic("134", 640, 268, 24, "avc1.4d401e", 6, 9), pic("135", 854, 358, 24, "avc1.4d401f", 7, 15),
		pic("136", 1280, 536, 24, "avc1.64001f", 8, 30), pic("137", 1920, 804, 24, "avc1.640028", 9, 60),
		pic("271", 2560, 1072, 24, "vp09.00.50.08", 10, 160), pic("313", 3840, 1608, 24, "vp09.00.50.08", 11, 400),
	})
)

func TestPickAsYtdlp(t *testing.T) {
	for _, c := range takes {
		for i, want := range strings.Fields(c.want) {
			var ids []string
			for _, f := range pick(c.fs, qualities[i], 300) {
				ids = append(ids, f.ID)
			}
			if got := strings.Join(ids, "+"); got != want {
				t.Errorf("%s at %dp: %s, want %s", c.name, qualities[i], got, want)
			}
		}
	}
	if got := pick(ytSounds, 1080, 300); got != nil {
		t.Errorf("no picture at all: %v", got)
	}
}

// The same question to the real yt-dlp (offline, on prepared info JSONs). Skipped where it isn't
// installed; CI has it.
func TestYtdlpPicks(t *testing.T) {
	ytdlp, err := exec.LookPath("yt-dlp")
	if err != nil {
		t.Skip("yt-dlp is not installed")
	}
	var infos []map[string]any
	for _, c := range takes {
		var fs []map[string]any
		for _, f := range c.fs {
			b, _ := json.Marshal(f)
			var m map[string]any
			json.Unmarshal(b, &m)
			for k, v := range m { // yt-dlp leaves out what it doesn't know
				if v == 0.0 && k != "quality" || v == "" {
					delete(m, k)
				}
			}
			m["url"], m["ext"] = "https://example.invalid/"+f.ID, "mp4"
			fs = append(fs, m)
		}
		infos = append(infos, map[string]any{"id": "abc123def45", "title": c.name, "duration": 300, "extractor": "youtube",
			"extractor_key": "Youtube", "_type": "video", "webpage_url": "https://www.youtube.com/watch?v=abc123def45", "formats": fs,
			"_format_sort_fields": []string{"quality", "res", "fps", "hdr:12", "source", "vcodec", "channels", "acodec", "lang", "proto"}}) // YouTube's
	}
	file := filepath.Join(t.TempDir(), "infos.json")
	b, _ := json.Marshal(infos)
	os.WriteFile(file, b, 0o644)

	got := make([][]string, len(qualities))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i, q := range qualities {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			args := buildArgs(&Job{URL: "https://youtu.be/abc", Options: Options{Mode: "video", Quality: q}})
			out, err := exec.Command(ytdlp, "--ignore-config", "--no-warnings", "--skip-download", "--load-info-json", file,
				"-S", value(args, "-S"), "-f", value(args, "-f"), "--print", "%(format_id)s").Output()
			if err != nil {
				t.Errorf("yt-dlp at %dp: %v", q, err)
			}
			got[i] = strings.Fields(string(out))
		}()
	}
	wg.Wait()
	for n, c := range takes {
		for i, want := range strings.Fields(c.want) {
			if len(got[i]) != len(takes) {
				t.Fatalf("yt-dlp at %dp: %q", qualities[i], got[i])
			}
			if got[i][n] != want {
				t.Errorf("%s at %dp: yt-dlp takes %s, want %s", c.name, qualities[i], got[i][n], want)
			}
		}
	}
}
