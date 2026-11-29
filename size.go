package main

import (
	"strconv"
	"strings"
)

// How big a download will be, before it starts: the preview says "≈ 48 MB". yt-dlp's -J lists
// every format YouTube has (its size, or only its bitrate); here the one a download would take
// is picked the way yt-dlp picks it with ТЯГА's -S (buildArgs), and its size added to the
// sound's. A guess, said as one: yt-dlp's own sizes are often estimates too.

// format is one of the formats yt-dlp's -J lists.
type format struct {
	ID             string  `json:"format_id"`
	Height         int     `json:"height"`
	Fps            float64 `json:"fps"`
	Vcodec         string  `json:"vcodec"`
	Acodec         string  `json:"acodec"`
	DynamicRange   string  `json:"dynamic_range"`
	Filesize       float64 `json:"filesize"`
	FilesizeApprox float64 `json:"filesize_approx"`
	Tbr            float64 `json:"tbr"` // kbit/s
}

// video: it has a picture (a storyboard has a height but no codec: "none"). As the page's
// list of qualities counts them.
func (f format) video() bool     { return f.Height > 0 && f.Vcodec != "none" }
func (f format) audioOnly() bool { return f.Vcodec == "none" && f.Acodec != "none" && f.Acodec != "" }

// bytes: its size as yt-dlp knows it, else from its bitrate and the video's length, else 0.
func (f format) bytes(dur float64) int64 {
	switch {
	case f.Filesize > 0:
		return int64(f.Filesize)
	case f.FilesizeApprox > 0:
		return int64(f.FilesizeApprox)
	}
	return int64(f.Tbr * 1000 / 8 * dur)
}

// codecRank: yt-dlp's order of video codecs, the higher the better (its FormatSorter).
func codecRank(c string) int {
	c = strings.ToLower(c)
	switch {
	case strings.HasPrefix(c, "av01"), strings.HasPrefix(c, "av1"):
		return 7
	case strings.HasPrefix(c, "vp09.02"), strings.HasPrefix(c, "vp9.2"):
		return 6
	case strings.HasPrefix(c, "vp09"), strings.HasPrefix(c, "vp9"):
		return 5
	case strings.HasPrefix(c, "hev"), strings.HasPrefix(c, "hvc"), strings.HasPrefix(c, "h265"):
		return 4
	case strings.HasPrefix(c, "avc"), strings.HasPrefix(c, "h264"):
		return 3
	case strings.HasPrefix(c, "vp8"), strings.HasPrefix(c, "vp08"):
		return 2
	}
	return 1
}

var codecByName = map[string]int{"vp9": 5, "h264": 3}

// hdrRank: yt-dlp's hdr:12 (HDR over SDR, Dolby Vision last).
func hdrRank(r string) int {
	switch strings.ToUpper(r) {
	case "DV":
		return -6
	case "HDR12":
		return 5
	case "HDR10+":
		return 4
	case "HDR10":
		return 3
	case "HLG":
		return 2
	}
	return 1
}

// upTo is how yt-dlp ranks a value against a limit ("res:1080", "vcodec:h264"): the best one
// not over it first, then, above it, the nearest.
func upTo(v, limit int) int {
	if limit > 0 && v > limit {
		return -v
	}
	return v
}

// pickVideo: the video format yt-dlp takes with ТЯГА's -S for this quality (0: the best) and
// codec (videoCodec; first: the codec outranks the quality). nil when there's no video.
func pickVideo(fs []format, dur float64, quality int, codec string, first bool) *format {
	limit := codecByName[codec]
	var best *format
	var bestKey [5]int64
	for i := range fs {
		f := &fs[i]
		if !f.video() {
			continue
		}
		cr, res := int64(upTo(codecRank(f.Vcodec), limit)), int64(upTo(f.Height, quality))
		fps, hdr, size := int64(f.Fps), int64(hdrRank(f.DynamicRange)), f.bytes(dur)
		key := [5]int64{res, fps, hdr, cr, size}
		if first {
			key = [5]int64{cr, res, fps, hdr, size}
		}
		if best == nil || greater(key, bestKey) {
			best, bestKey = f, key
		}
	}
	return best
}

func greater(a, b [5]int64) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// pickAudio: the sound yt-dlp adds ("+ba"): Opus over AAC; with aac (for editing, M4A) AAC.
func pickAudio(fs []format, dur float64, aac bool) int64 {
	var best int64
	bestRank := -1
	for _, f := range fs {
		if !f.audioOnly() {
			continue
		}
		c := strings.ToLower(f.Acodec)
		rank := 0
		if aac && (strings.HasPrefix(c, "mp4a") || strings.HasPrefix(c, "aac")) || !aac && strings.HasPrefix(c, "opus") {
			rank = 1
		}
		if b := f.bytes(dur); rank > bestRank || rank == bestRank && b > best {
			best, bestRank = b, rank
		}
	}
	return best
}

// mp3Rate: what ТЯГА's MP3 (LAME's best VBR, --audio-quality 0) comes to, on average, in bytes/s.
const mp3Rate = 245_000 / 8

// sizes: how big each download of this video would be, by what's picked on the page: "v1080"
// a video at 1080p ("v0": the best), "e1080" the same for editing, "m4a" and "mp3" its sound.
// Missing: not known.
func sizes(fs []format, dur float64) map[string]int64 {
	out := map[string]int64{}
	if dur <= 0 {
		return out
	}
	opus, aac := pickAudio(fs, dur, false), pickAudio(fs, dur, true)
	if aac > 0 {
		out["m4a"] = aac
	}
	if opus > 0 || aac > 0 {
		out["mp3"] = mp3Rate * int64(dur)
	}
	for _, q := range []int{0, 4320, 2160, 1440, 1080, 720, 480, 360, 240, 144} {
		for _, edit := range []bool{false, true} {
			codec, first := videoCodec(q, edit, false)
			v := pickVideo(fs, dur, q, codec, first)
			if v == nil || v.bytes(dur) <= 0 {
				continue
			}
			a, key := opus, "v"
			if edit {
				a, key = aac, "e"
			}
			out[key+strconv.Itoa(q)] = v.bytes(dur) + a
		}
	}
	return out
}
