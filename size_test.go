package main

import (
	"reflect"
	"testing"
)

// A 200-second video the way YouTube lists it: H.264 up to 1080p, VP9 up to 4K, AV1 at 4K,
// a 60 fps 1080p, AAC and Opus sound, a storyboard (no video, no sound).
var testFormats = []format{
	{ID: "sb0", Height: 90, Vcodec: "none", Acodec: "none"},
	{ID: "140", Vcodec: "none", Acodec: "mp4a.40.2", Filesize: 3_200_000},
	{ID: "251", Vcodec: "none", Acodec: "opus", Filesize: 3_400_000},
	{ID: "18", Width: 640, Height: 360, Vcodec: "avc1.42001E", Acodec: "mp4a.40.2", FilesizeApprox: 9_000_000},
	{ID: "137", Width: 1920, Height: 1080, Fps: 30, Vcodec: "avc1.640028", Acodec: "none", Filesize: 60_000_000},
	{ID: "248", Width: 1920, Height: 1080, Fps: 30, Vcodec: "vp09.00.40.08", Acodec: "none", Filesize: 40_000_000},
	{ID: "303", Width: 1920, Height: 1080, Fps: 60, Vcodec: "vp09.00.41.08", Acodec: "none", Filesize: 55_000_000},
	{ID: "313", Width: 3840, Height: 2160, Fps: 30, Vcodec: "vp09.00.51.08", Acodec: "none", Tbr: 17_000}, // no size: from the bitrate
	{ID: "401", Width: 3840, Height: 2160, Fps: 30, Vcodec: "av01.0.12M.08", Acodec: "none", Filesize: 250_000_000},
}

func TestSizes(t *testing.T) {
	const best, full, small = 17_000*1000/8*200 + 3_200_000, 60_000_000 + 3_200_000, 9_000_000
	want := map[string]int64{
		"v0": best, "v4320": best, "v2160": best, // VP9 by its bitrate, with AAC
		"v1440": full, "v1080": full, // H.264
		"v720": small, "v480": small, "v360": small, "v240": small, "v144": small, // it has its sound
		"m4a": 3_200_000,
		"mp3": 245_000 / 8 * 200,
	}
	if got := sizes(testFormats, 200); !reflect.DeepEqual(got, want) {
		t.Errorf("sizes: %v, want %v", got, want)
	}
	if len(sizes(nil, 200)) != 0 || len(sizes(testFormats, 0)) != 0 {
		t.Error("nothing known: no sizes")
	}
}

// A vertical video of 1080×1920 is 1080p, and so is a wide film of 1920×804: they were "1920p" and
// "804p", which nobody would look for in the list.
func TestQualities(t *testing.T) {
	for _, c := range []struct {
		name string
		fs   []format
		want []int
	}{
		{"wide", testFormats, []int{2160, 1080, 360}},
		{"vertical", vertical, []int{1080, 720, 480, 360}},
		{"a wide film", wideFilm, []int{2160, 1440, 1080, 720, 480, 360}},
		{"an old vertical video", []format{{Width: 608, Height: 1080}, {Width: 406, Height: 720}}, []int{608, 406}},
		{"another site that says only the height", []format{{Height: 720}, {Height: 480}}, []int{720, 480}},
		{"only sounds", ytSounds, nil},
	} {
		if got := heights(c.fs); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if s := sizes(vertical, 60); s["v1080"] != 22_900_000 || s["v720"] != 12_900_000 {
		t.Errorf("a vertical video's sizes: %v", s)
	}
	if s := sizes(wideFilm, 300); s["v1080"] != 64_900_000 {
		t.Errorf("a wide film's sizes: %v", s)
	}
	if o := cleanOptions(Options{Quality: 608}); o.Quality != 608 {
		t.Errorf("608p became %d", o.Quality)
	}
}

// The look at a Short: what the page offers, and how big it is.
func TestInspectVertical(t *testing.T) {
	standInYtdlp(t, `echo '{"id":"dQw4w9WgXcQ","title":"T","duration":60,"formats":[
{"format_id":"140","vcodec":"none","acodec":"mp4a.40.2","filesize":1000000},
{"format_id":"136","width":720,"height":1280,"vcodec":"avc1.64001f","acodec":"none","filesize":8000000},
{"format_id":"137","width":1080,"height":1920,"vcodec":"avc1.640028","acodec":"none","filesize":18000000}]}'`)
	f := inspect("https://www.youtube.com/shorts/dQw4w9WgXcQ")
	if !reflect.DeepEqual(f.Heights, []int{1080, 720}) || f.Sizes["v1080"] != 19_000_000 || f.Sizes["v720"] != 9_000_000 {
		t.Errorf("qualities %v, sizes %v", f.Heights, f.Sizes)
	}
}

// yt-dlp passes some of a format's numbers on as the site has them. One that's a word or has a
// fraction is left out, and the look still says all the rest.
func TestInspectOddNumbers(t *testing.T) {
	standInYtdlp(t, `echo '{"id":"x","title":"T","duration":60,"channel":"C","formats":[
{"format_id":"a","quality":"npoplus","width":1280.5,"height":720,"vcodec":"avc1.64001f","acodec":"mp4a.40.2","filesize":8000000},
{"format_id":"b","quality":1,"width":640,"height":360,"vcodec":"avc1.4d401e","acodec":"mp4a.40.2","filesize":2000000}]}'`)
	f := inspect("https://npo.nl/start/video/x")
	if f.Error != "" || f.Title != "T" || f.Channel != "C" || !reflect.DeepEqual(f.Heights, []int{720, 360}) || f.Sizes["v0"] != 8_000_000 || f.Sizes["v360"] != 2_000_000 {
		t.Errorf("%+v", f)
	}
}
