package main

import "testing"

// A 200-second video the way YouTube lists it: H.264 up to 1080p, VP9 up to 4K, AV1 at 4K,
// a 60 fps 1080p, AAC and Opus sound, a storyboard (no video, no sound).
var testFormats = []format{
	{ID: "sb0", Height: 90, Vcodec: "none", Acodec: "none"},
	{ID: "140", Vcodec: "none", Acodec: "mp4a.40.2", Filesize: 3_200_000},
	{ID: "251", Vcodec: "none", Acodec: "opus", Filesize: 3_400_000},
	{ID: "18", Height: 360, Vcodec: "avc1.42001E", Acodec: "mp4a.40.2", FilesizeApprox: 9_000_000},
	{ID: "137", Height: 1080, Fps: 30, Vcodec: "avc1.640028", Acodec: "none", Filesize: 60_000_000},
	{ID: "248", Height: 1080, Fps: 30, Vcodec: "vp09.00.40.08", Acodec: "none", Filesize: 40_000_000},
	{ID: "303", Height: 1080, Fps: 60, Vcodec: "vp09.00.41.08", Acodec: "none", Filesize: 55_000_000},
	{ID: "313", Height: 2160, Fps: 30, Vcodec: "vp09.00.51.08", Acodec: "none", Filesize: 300_000_000},
	{ID: "401", Height: 2160, Fps: 30, Vcodec: "av01.0.12M.08", Acodec: "none", Tbr: 10_000}, // no size: from the bitrate
}

func TestPickVideo(t *testing.T) {
	for _, c := range []struct {
		q    int
		edit bool
		want string
	}{
		{0, false, "401"},    // the best there is: 4K, AV1 over VP9
		{1080, false, "303"}, // 60 fps over 30
		{720, false, "18"},   // nothing at 720 or under but 360
		{100, false, "18"},   // nothing that small: the smallest there is
		{0, true, "137"},     // for editing: H.264, the best of it
		{1080, true, "137"},
		{2160, true, "313"}, // above 1080p: the quality wins, VP9 over AV1
	} {
		codec, first := videoCodec(c.q, c.edit, false)
		if got := pickVideo(testFormats, 200, c.q, codec, first); got == nil || got.ID != c.want {
			t.Errorf("quality %d, edit %v: picked %+v, want %s", c.q, c.edit, got, c.want)
		}
	}
}

func TestSizes(t *testing.T) {
	s := sizes(testFormats, 200)
	for k, want := range map[string]int64{
		"v0":    10_000*1000/8*200 + 3_400_000, // AV1 by its bitrate, with Opus
		"v1080": 55_000_000 + 3_400_000,
		"e1080": 60_000_000 + 3_200_000, // H.264 with AAC
		"e2160": 300_000_000 + 3_200_000,
		"m4a":   3_200_000,
		"mp3":   245_000 / 8 * 200,
	} {
		if s[k] != want {
			t.Errorf("%s: %d, want %d", k, s[k], want)
		}
	}
	if len(sizes(nil, 200)) != 0 || len(sizes(testFormats[:1], 0)) != 0 {
		t.Error("nothing known: no sizes")
	}
}
