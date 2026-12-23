package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// How big a download will be, before it starts: the preview says "≈ 48 MB". yt-dlp's -J lists
// every format YouTube has (its size, or only its bitrate); here the one a download would take
// is picked the way yt-dlp picks it with ТЯГА's -S (videoSort), and its size added to the
// sound's. A guess, said as one: yt-dlp's own sizes are often estimates too.

// videoSort is what yt-dlp is told to prefer (-S) for a video of this quality (0: the best there
// is): the quality, then H.264 and AAC, which open anywhere, in video editors too. YouTube has them
// up to 1080p. "vcodec:h264" means "H.264 or older, else the nearest above it": where there's no
// H.264, VP9 comes before AV1, which fewer programs open.
func videoSort(quality int) string {
	res := "res"
	if quality > 0 {
		res += ":" + strconv.Itoa(quality)
	}
	return res + ",vcodec:h264,acodec:aac"
}

// videoFormat is which formats it may take for that (-f): the best picture and the best sound, or
// both in one. "res" counts the smaller side only, and a wide film's 1440p is 2560×1072: with
// "1080p" it came instead of the real one, 1920×804, and not in H.264. So the longer side has a
// limit too, that of a 16:9 picture. When everything there is goes over it, the smallest comes.
func videoFormat(quality int) string {
	whatever := "bv*+ba/b"
	if quality <= 0 {
		return whatever
	}
	fits := fmt.Sprintf("[width<=?%d][height<=?%[1]d]", longSide(quality))
	return "bv*" + fits + "+ba/b" + fits + "/" + whatever
}

// longSide of a 16:9 picture of this quality: 1920 for 1080p.
func longSide(quality int) int { return (quality*16 + 8) / 9 }

// format is one of the formats yt-dlp's -J lists.
type format struct {
	ID             string  `json:"format_id"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	Fps            float64 `json:"fps"`
	Vcodec         string  `json:"vcodec"`
	Acodec         string  `json:"acodec"`
	DynamicRange   string  `json:"dynamic_range"`
	Channels       float64 `json:"audio_channels"`
	Protocol       string  `json:"protocol"`
	Filesize       float64 `json:"filesize"`
	FilesizeApprox float64 `json:"filesize_approx"`
	Tbr            float64 `json:"tbr"` // kbit/s
	// How yt-dlp rates it: broken ones are far below 0, then YouTube's own grade ("hd1080"), where
	// it comes from, and the language (the original above the dubbed ones).
	Preference float64 `json:"preference"`
	Quality    float64 `json:"quality"`
	Source     float64 `json:"source_preference"`
	Lang       float64 `json:"language_preference"`
}

// class: the quality YouTube calls this picture. It fits every video into a 16:9 frame, lying or
// standing: a wide film of 1920×804 and a vertical video of 1080×1920 are both 1080p.
func (f format) class() int {
	q := max(f.side(), (max(f.Width, f.Height)*9+8)/16)
	for _, usual := range usualQualities {
		if d := q - usual; d >= -2 && d <= 2 { // (854×358 is 480p, not 481p)
			return usual
		}
	}
	return q
}

var usualQualities = []int{4320, 2160, 1440, 1080, 720, 480, 360, 240, 144}

// side: the smaller side, yt-dlp's "res".
func (f format) side() int {
	if f.Width > 0 && (f.Height == 0 || f.Width < f.Height) {
		return f.Width
	}
	return f.Height
}

// video: it has a picture (a storyboard has a height but no codec: "none"); sound: it has a sound.
// Nothing said of the codec counts as there, as in yt-dlp.
func (f format) video() bool     { return f.Vcodec != "none" }
func (f format) sound() bool     { return f.Acodec != "none" }
func (f format) audioOnly() bool { return f.Vcodec == "none" && f.sound() }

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

// ranking is an order of yt-dlp's (its FormatSorter), the best first: how the names begin.
type ranking []*regexp.Regexp

func ranked(names ...string) (r ranking) {
	for _, n := range names {
		r = append(r, regexp.MustCompile("^(?:"+n+")"))
	}
	return r
}

// of: the place of a name, the higher the better; 0 for one yt-dlp doesn't know, below it "none".
func (r ranking) of(name string) int {
	name = strings.ToLower(name)
	if name == "none" {
		return -1
	}
	if i := slices.IndexFunc(r, func(re *regexp.Regexp) bool { return re.MatchString(name) }); i >= 0 {
		return len(r) - i
	}
	return 0
}

var (
	videoCodecs = ranked(`av0?1`, `vp0?9\.0?2`, `vp0?9`, `[hx]265|he?vc?`, `[hx]264|avc`, `vp0?8`, `mp4v|h263`, `theora`)
	soundCodecs = ranked(`[af]lac`, `wav|aiff`, `opus`, `vorbis|ogg`, `aac`, `mp?4a?`, `mp3`, `ac-?4`, `e-?a?c-?3`, `ac-?3`, `dts`)
	hdrKinds    = ranked(`dv`, `(?:hdr)?12`, `(?:hdr)?10\+`, `(?:hdr)?10`, `hlg`)
	protocols   = ranked(`(?:ht|f)tps`, `(?:ht|f)tp$`, `m3u8`, `.*dash`)
)

// upTo is how yt-dlp ranks a value against a limit ("res:1080", "vcodec:h264"): the best one
// not over it first, then, above it, the nearest.
func upTo(v, limit int) float64 {
	if limit > 0 && v > limit {
		return float64(-v)
	}
	return float64(v)
}

// rank is yt-dlp's own for a format with videoSort, field by field: what videoSort says, then
// YouTube's order (_format_sort_fields in yt-dlp), then the size.
func (f format) rank(quality int, dur float64) []float64 {
	return []float64{
		f.Preference,
		upTo(f.side(), quality),
		upTo(videoCodecs.of(f.Vcodec), videoCodecs.of("h264")),
		upTo(soundCodecs.of(f.Acodec), soundCodecs.of("aac")),
		f.Quality,
		f.Fps,
		upTo(hdrKinds.of(f.DynamicRange), hdrKinds.of("hdr12")),
		f.Source,
		f.Channels,
		f.Lang,
		float64(protocols.of(f.Protocol)),
		float64(f.bytes(dur)),
	}
}

// best: which of them yt-dlp puts first; false when none fits.
func best(fs []format, quality int, dur float64, fits func(format) bool) (top format, ok bool) {
	var most []float64
	for _, f := range fs {
		if !fits(f) {
			continue
		}
		if r := f.rank(quality, dur); slices.Compare(r, most) > 0 { // (the first one is over nothing)
			top, most = f, r
		}
	}
	return top, most != nil
}

// pick: what yt-dlp downloads for a video of this quality (videoFormat): the best picture and the
// best sound, or one format when the best picture comes with a sound of its own.
func pick(fs []format, quality int, dur float64) []format {
	if quality > 0 {
		small := slices.DeleteFunc(slices.Clone(fs), func(f format) bool { return f.video() && max(f.Width, f.Height) > longSide(quality) })
		if got := pickOf(small, quality, dur); got != nil {
			return got
		}
	}
	return pickOf(fs, quality, dur)
}

func pickOf(fs []format, quality int, dur float64) []format {
	v, ok := best(fs, quality, dur, format.video)
	if !ok {
		return nil
	}
	if !v.sound() {
		if a, ok := best(fs, 0, dur, format.audioOnly); ok {
			return []format{v, a}
		}
		if both, ok := best(fs, quality, dur, func(f format) bool { return f.video() && f.sound() }); ok {
			return []format{both}
		}
	}
	return []format{v}
}

// heights: the qualities these formats come in ("1080" for 1080p), the biggest first.
func heights(fs []format) (hs []int) {
	for _, f := range fs {
		if h := f.class(); h > 0 && f.video() && !slices.Contains(hs, h) {
			hs = append(hs, h)
		}
	}
	slices.Sort(hs)
	slices.Reverse(hs)
	return hs
}

// mp3Rate: what ТЯГА's MP3 (LAME's best VBR, --audio-quality 0) comes to, on average, in bytes/s.
const mp3Rate = 245_000 / 8

// sizes: how big each download of this video would be, by what's picked on the page: "v1080"
// a video at 1080p ("v0": the best), "m4a" and "mp3" its sound. Missing: not known.
func sizes(fs []format, dur float64) map[string]int64 {
	out := map[string]int64{}
	if dur <= 0 {
		return out
	}
	if a, ok := best(fs, 0, dur, format.audioOnly); ok && a.bytes(dur) > 0 {
		out["m4a"], out["mp3"] = a.bytes(dur), mp3Rate*int64(dur)
	}
	// Its own qualities, and the usual ones: one picked for another video may be none of its own.
	for _, q := range append(append(heights(fs), 0), usualQualities...) {
		var sum int64
		for i, f := range pick(fs, q, dur) {
			b := f.bytes(dur)
			if i == 0 && b <= 0 {
				break
			}
			sum += b
		}
		if sum > 0 {
			out["v"+strconv.Itoa(q)] = sum
		}
	}
	return out
}
