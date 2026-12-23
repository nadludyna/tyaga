package main

import (
	"math"
	"regexp"
	"strings"
)

// A fragment ("from 1:20 to 2:45"). yt-dlp leaves it to ffmpeg, which takes that piece of the picture
// and the sound at once and cuts it exactly, making it anew on the way: minutes for a long one.
// yt-dlp itself prints one PROG line, at the end, and the row stood at 0 % until then. So ffmpeg is
// asked to say how far it is: twice a second a block of key=value lines comes among yt-dlp's own,
// "progress=continue" the last of each, "progress=end" of them all.

// fragmentArgs: what yt-dlp is told for a fragment. section is cut's.
func fragmentArgs(section, mark string) []string {
	return []string{"--download-sections", section, "--force-keyframes-at-cuts",
		"--print", "before_dl:" + mark + "CUT|%(section_start|0)s|%(section_end|)s", // (yt-dlp keeps the end within the video)
		"--downloader-args", "ffmpeg:-nostats -progress pipe:1",
		// A connection that breaks off is the end of the video to ffmpeg: the file was shorter, or its
		// picture stood still from there on. Now it connects again and goes on; it tries for half a minute.
		"--downloader-args", "ffmpeg_i:-rw_timeout 25000000 -reconnect 1 -reconnect_delay_max 15",
	}
}

// fragment: is it one? (A list has none, whatever its options say: buildArgs.)
func (j *Job) fragment() bool {
	_, _, ok := j.cut()
	return ok && !j.List
}

// cutting is the fragment being downloaded, from ffmpeg's last block.
type cutting struct {
	length float64 // seconds; 0 = not known (up to the end of who knows what)
	at     float64 // how much of it is there, in seconds
	bytes  float64 // and in bytes
	pace   float64 // how many seconds of it a second takes, on average since it began
	fault  string  // what ffmpeg says went wrong: yt-dlp knows only that something did
}

// faultRe: a line of ffmpeg's that may say what went wrong, about all of it ("Error opening input
// files: …") or from a part of it ("[tcp @ 0x55f5d5763780] Failed to resolve hostname …").
var faultRe = regexp.MustCompile(`^(?:\[\S+ @ \w+\] |Error )`)

// onCut reads a CUT line: ffmpeg starts now. It never goes on from what an earlier run left.
func (j *Job) onCut(times string) {
	from, to, _ := strings.Cut(times, "|")
	j.cutting = &cutting{}
	if n := num(to) - num(from); n > 0 {
		j.cutting.length = n
	}
}

// onFFmpeg reads one of ffmpeg's lines while it downloads a fragment, and says whether it was of its
// progress. Call with mu held.
func (j *Job) onFFmpeg(line string) bool {
	c := j.cutting
	key, val, _ := strings.Cut(line, "=")
	n := num(strings.TrimSuffix(strings.TrimSpace(val), "x")) // "speed= 1.9x"; "N/A" at first
	if math.IsNaN(n) {
		n = 0
	}
	switch key {
	case "out_time_us":
		c.at = n / 1e6
	case "total_size":
		c.bytes = n
	case "speed":
		c.pace = n
	case "progress":
		j.showCut(strings.TrimSpace(val) == "end")
	default:
		// Not one with an address in it: YouTube's has the person's own in it, and people paste
		// the copied error into chats.
		if faultRe.MatchString(line) && !strings.Contains(line, "://") &&
			(explain(line) != saidUnknown || c.fault == "" && strings.Contains(line, "Error ")) {
			c.fault = line
		}
		// The connection is gone for good. ffmpeg makes do with what it has, and yt-dlp would call that
		// a finished file.
		if strings.Contains(line, "] Error during demuxing: ") {
			j.Error, j.ErrorRaw = j.why(line), line
			stopRun(procs[j])
		}
		return false
	}
	return true
}

// showCut puts a whole block's numbers on the row.
func (j *Job) showCut(end bool) {
	c := j.cutting
	j.Wait = 0
	j.Speed, j.ETA, j.Size = "", "", ""
	j.Now = "Downloading the fragment"
	if end {
		j.Progress = 100
		return
	}
	if c.length > 0 {
		j.Progress = math.Max(j.Progress, math.Min(1, c.at/c.length)*100)
	}
	if c.bytes >= 1024 { // (until the first pictures are made, only the file's beginning is there)
		j.Size = sizeText(c.bytes) + " so far"
		j.Now += " · " + j.Size
		if c.at > 0 && c.pace > 0 {
			j.Speed = speedText(c.bytes / c.at * c.pace)
		}
	}
	if left := (c.length - c.at) / c.pace; j.Speed != "" && left > 0 {
		j.ETA = clock(math.Ceil(left))
	}
}
