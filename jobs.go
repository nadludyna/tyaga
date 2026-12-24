package main

// The download queue: builds the yt-dlp command, runs the downloads and reads the output. What
// becomes of a finished file is in place.go, tracks.go and merge.go.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Options are the switches on the page, the same for every link added together.
type Options struct {
	Mode     string   `json:"mode"`             // "video" or "audio"
	Format   string   `json:"format"`           // audio: "m4a" or "mp3"
	Quality  int      `json:"quality"`          // video: at most this ("1080" for 1080p, the smaller side), 0 = the best there is
	Playlist bool     `json:"playlist"`         // download the whole playlist if the link points to one
	Split    bool     `json:"split"`            // audio: split into separate tracks by chapters
	Edit     bool     `json:"edit"`             // it was "for video editors"; every video is that now where it can be (videoSort). Still read, never set
	Merge    bool     `json:"merge"`            // playlist: glue everything into one file with chapters
	Items    string   `json:"items,omitempty"`  // playlist: only these of its videos ("1-3,5,9", yt-dlp's --playlist-items); empty = all
	Picked   []string `json:"picked,omitempty"` // the same videos by id: Items is found again from them when it starts (pickedItems)
	Sponsors bool     `json:"sponsors"`         // cut sponsor segments (and non-music parts of music videos)
	From     string   `json:"from"`             // fragment: download only from…to ("1:20", "0:45", "1:02:03"); empty = start/end
	To       string   `json:"to"`
	Lang     string   `json:"lang"` // the page's language: the Video / Audio folder is named in it
	Auto     bool     `json:"auto"` // added before the page knew what the link is: what suits it is set when it starts (findAlbum)
}

// typeDir is where one download goes inside the downloads folder: Видео or Аудио (Video or Audio
// when the page is in English), so it's sorted already (the owner). A playlist or an album gets
// its own folder inside it, as before. Whichever of the two names already exists is used, so
// switching the page's language doesn't start a second pair of folders.
func typeDir(root string, audio bool, lang string) string {
	names := [2]string{"Видео", "Video"}
	if audio {
		names = [2]string{"Аудио", "Audio"}
	}
	if lang == "en" {
		names[0], names[1] = names[1], names[0]
	}
	for _, n := range names {
		if fi, err := os.Stat(filepath.Join(root, n)); err == nil && fi.IsDir() {
			return filepath.Join(root, n)
		}
	}
	return filepath.Join(root, names[0])
}

// dirFor is where a download of this kind goes: Windows' own Music folder (audio) or Videos
// folder (video), the standard places (the owner), unless a folder was picked: then that one,
// sorted into Видео and Аудио (typeDir). Call with mu held.
func dirFor(audio bool, lang string) string { return dirOf(outDir, outPicked, audio, lang) }

// dirNow is dirFor for who doesn't hold mu: it asks the disk about a picked folder, and the drive may be
// asleep.
func dirNow(audio bool, lang string) string {
	mu.Lock()
	root, picked := outDir, outPicked
	mu.Unlock()
	return dirOf(root, picked, audio, lang)
}

func dirOf(root string, picked, audio bool, lang string) string {
	if !picked {
		if d := mediaDir(audio); d != "" {
			return d
		}
	}
	return typeDir(root, audio, lang)
}

// parseTime reads "1:02:03", "1:20", "80", "80.5" or "1:20.5" as seconds.
func parseTime(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	var total float64
	parts := strings.Split(s, ":")
	if len(parts) > 3 {
		return 0, false
	}
	for i, p := range parts {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil || v < 0 || math.IsInf(v, 0) || math.IsNaN(v) || (i > 0 && v >= 60) ||
			(i < len(parts)-1 && v != math.Trunc(v)) { // "1.5:20": only the seconds may have a fraction
			return 0, false
		}
		total = total*60 + v
	}
	return total, true
}

// cutRange checks the fragment times. from = 0 and to = -1 mean "from the start" / "to the end".
// ok is false only for times that make no sense; no fragment at all is fine.
func cutRange(from, to string) (start, end float64, ok bool) {
	start, end = 0, -1
	if strings.TrimSpace(from) != "" {
		if start, ok = parseTime(from); !ok {
			return 0, 0, false
		}
	}
	if strings.TrimSpace(to) != "" {
		if end, ok = parseTime(to); !ok || end <= start {
			return 0, 0, false
		}
	}
	return start, end, true
}

// span: seconds → "1m20s", "1h02m03s", "45s" (for file names, so no ":").
func span(sec float64) string {
	s := int(sec)
	switch {
	case s >= 3600:
		return fmt.Sprintf("%dh%02dm%02ds", s/3600, s/60%60, s%60)
	case s >= 60:
		return fmt.Sprintf("%dm%02ds", s/60, s%60)
	}
	return fmt.Sprintf("%ds", s)
}

// cut returns the fragment of a job: whether there is one, and its yt-dlp section and name tail.
func (o Options) cut() (section, suffix string, ok bool) {
	start, end, valid := cutRange(o.From, o.To)
	if !valid || (start == 0 && end < 0) {
		return "", "", false
	}
	section, suffix = "*"+strconv.FormatFloat(start, 'f', -1, 64)+"-", " ["+span(start)+"-"
	if end < 0 {
		section, suffix = section+"inf", suffix+"end]"
	} else {
		section, suffix = section+strconv.FormatFloat(end, 'f', -1, 64), suffix+span(end)+"]"
	}
	return section, suffix, true
}

// Job is one download = one link (a video, a playlist or a channel).
type Job struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
	Options
	List     bool     `json:"list"`     // downloads a list (playlist, channel), not one video
	Note     string   `json:"note"`     // something worth knowing about this link
	Status   string   `json:"status"`   // queued, running, done, error, cancelled
	Title    string   `json:"title"`    // title of the current video, numbered if it's a playlist
	Channel  string   `json:"channel"`  // who uploaded the current video
	Now      string   `json:"now"`      // what's happening this second, live: "Downloading the picture · piece 10 of 80 · 12 MB"
	Thumb    string   `json:"thumb"`    // preview picture of the current video
	Log      []string `json:"log"`      // the last few things yt-dlp said it's doing
	Progress float64  `json:"progress"` // 0–100 for the whole download (a playlist counts as one)
	Speed    string   `json:"speed"`
	Size     string   `json:"size"`  // how much of the current file: "3 MB of 5 MB", "8 MB so far" (pieces)
	Cover    int      `json:"cover"` // > 0: the finished file has a cover (/api/cover); changes when it does
	Wait     int      `json:"wait"`  // seconds YouTube asked yt-dlp to wait before downloading; 0 = not waiting
	Pos      int      `json:"pos"`   // in a playlist: which video this is (1…Of) and how many there are,
	Of       int      `json:"of"`    // so the progress goes once from 0 to 100% for the whole playlist
	ETA      string   `json:"eta"`
	Error    string   `json:"error"`
	ErrorRaw string   `json:"errorRaw"` // yt-dlp's own error line, for "Copy error"
	Files    []string `json:"files"`    // names of finished files
	Bytes    int64    `json:"bytes"`    // how big they are together
	Already  bool     `json:"already"`  // done without downloading anything: it was all in the folder already
	Stopped  bool     `json:"stopped"`  // left unfinished: with ✕, or when ТЯГА closed (queue.go). Retry resumes it
	Again    int      `json:"again"`    // YouTube refused: the attempt (2 or 3) that is waiting or running now; 0 = the first
	Left     int      `json:"left"`     // a playlist being downloaded: seconds left for all of it (trackDone); 0 = not known
	Tags     *fileTag `json:"tags"`     // done, one file: the author and the title in it, for the pencil (edit.go)

	ListTitle string `json:"listTitle"` // a playlist: its own name, from the look or from yt-dlp's first word about it
	Gone      bool   `json:"gone"`      // done, but the file asked for wasn't there any more (rowFiles)

	dir      string            // the folder it downloads into (typeDir), fixed when it starts
	work     string            // its working folder in there, with what isn't finished (work.go); "" = there's nothing
	inPlace  bool              // left by an older ТЯГА, which had no working folders: it goes on in dir itself
	mix      bool              // a YouTube Mix: only the first mixLimit videos
	asking   bool              // it has its place, and what it needs before yt-dlp runs is being seen to (getReady, start)
	found    bool              // the picked videos were found again: Items is up to date (findPicked)
	whys     []string          // what went wrong with each video yt-dlp gave up on (in a playlist: it skipped them)
	counted  bool              // and the video it's on is one of them: its other errors don't count
	live     bool              // yt-dlp left out a video that's on air
	fell     string            // yt-dlp fell over: the last line of what it said (fellRe)
	part     int               // video: 0 = the picture is downloading, 1 = the sound (a separate file)
	oneFile  bool              // video: the picture comes with its sound, in one file
	cutting  *cutting          // a fragment: how much of it ffmpeg has downloaded (fragment.go)
	lastB    float64           // bytes downloaded at the last progress line, to notice a new file starting
	paths    []string          // full paths of finished files
	songs    map[string]song   // audio: artist / title / album of each finished file, by path
	cover    []byte            // the picture inside the finished file
	splits   []splitInfo       // videos that were split by chapters
	tracks   []track           // playlist items to glue into one file (Merge)
	mine     map[string]string // the files this row made, in this run or an earlier one, and their videos (as in ids)
	resumed  bool              // this run goes on from what an earlier one left
	spoilt   bool              // and that turned out to be no good to go on from (HTTP 416)
	uncut    bool              // SponsorBlock doesn't answer: go on without cutting
	whole    map[string]bool   // files that were to have the sponsors cut out and didn't
	avgV     float64           // the speed, averaged over the last several seconds (bytes/s)
	avgAt    time.Time         // when avgV was last updated
	itemAt   time.Time         // a playlist: when the video it's on began,
	spent    time.Duration     // how long the ones downloaded in this run took,
	timed    int               // and how many they were (trackDone)
	cookies  string            // its own copy of the sign-in while it runs (cookieRun in login.go)
	goNo     int               // which go it was queued in (joinGo): the tray's overall line
	notUntil time.Time         // YouTube refused: the next attempt starts no sooner than this (tryAgain)
	mended   bool              // it has gone again because of the tools (mend): once, until Retry
	ran      string            // which yt-dlp its last run had, and which Deno (toolsNow)
	byHand   bool              // stopped with ✕: it doesn't come back at the next start (comesBack)
	pending  bool              // Retry came while its stopped run was still ending: queued once it has
	off      bool              // off the list for good while its run was still ending: the working folder goes then
	editing  bool              // the pencil's change is being written into the file (editJob)
	mark     string            // this run's mark in front of its service lines (buildArgs, onLine)
	way      string            // how it's downloaded, for the archive (archiveWay); "" = not archived
	archive  string            // this run's --download-archive file (archiveRun)
	ids      map[string]string // file (where yt-dlp made it) → yt-dlp's archive id of its video (GOT lines)
	kept     map[string]bool   // files it only found, finished before or by another row: not touched again
	glued    *gluedFile        // a playlist as one file: the file it made, which Retry replaces (replace)

	moved    map[string]string   // where yt-dlp made a file, in the working folder → where it is now (place)
	archived map[string][]string // the videos the archive skips, by their ids → their files
	there    map[string]bool     // inPlace: files that were in the folder before this run
	chapter  *chapter            // the fragment is exactly this chapter: it gets its name (tracks.go)
	held     string              // and its file, finished, is still in the working folder
}

// merges: its playlist becomes one file (merge.go).
func (j *Job) merges() bool { return j.List && j.Merge }

// cuts: only a fragment of the video is downloaded. (There are none of playlists.)
func (j *Job) cuts() bool { _, _, cut := j.cut(); return cut && !j.List }

// byChapters: it becomes a folder of tracks, one for each chapter (tracks.go).
func (j *Job) byChapters() bool { return j.Mode == "audio" && j.Split && !j.merges() && !j.cuts() }

// trackRe: the "[2/12] " in front of a playlist video's title.
var trackRe = regexp.MustCompile(`^\[\d+/\d+\] `)

// splitInfo is what yt-dlp reports about a video that was split by chapters.
type splitInfo struct {
	Filepath string `json:"filepath"`
	Album    string `json:"album"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Chapters []struct {
		Title    string `json:"title"`
		Filepath string `json:"filepath"` // its track
	} `json:"chapters"`
}

var (
	mu     sync.Mutex // guards everything below
	jobs   = []*Job{}
	nextID = 1
	procs  = map[*Job]*exec.Cmd{} // the downloads running now, and their yt-dlp
)

// maxRunning: two downloads at a time. YouTube makes each video wait a few seconds before it
// sends anything (the length of the ad it would have shown, see "waiting"); one at a time, a
// list of links spent those seconds doing nothing. Two hide one's wait behind the other's
// download. More risks YouTube's "too many requests". (Taken from YTDLnis.)
const maxRunning = 2

// Covers: the author's thumbnail, the picture they chose for the video (not a random frame).
// MP3, M4A and MP4 can't hold WebP, so it's converted to JPEG. For music, album art between
// bars gets cropped to a square afterwards (cover.go).

// audioTags are clean tags for music. The rules run in order, before the download,
// so the cleaned title and artist end up both in the tags and in the file name.
var audioTags = []string{
	// Title: YouTube Music tracks have an exact "track" field, better than the video title.
	"--parse-metadata", "%(track,title)s:%(title)s",
	// Whether YouTube knows the real artist (YouTube Music): then a song named after its artist
	// ("Black Sabbath" by Black Sabbath) is real and keeps both, see tyaga_by below.
	"--parse-metadata", "%(artist,creator|)s:(?P<tyaga_known>.+)",
	// Artist: from YouTube Music data, otherwise the channel name.
	// The trailing "|": if nothing is found, the artist is empty instead of a literal "NA".
	"--parse-metadata", "%(artist,creator,uploader|)s:%(artist)s",
	// "Artist - Song" in the title → artist and song separately.
	"--parse-metadata", `title:(?P<artist>.+?) [-–—] (?P<title>.+)`,
	// Channel name tails: "Someone - Topic", "SomeoneVEVO".
	"--replace-in-metadata", "artist", `(?i)\s*(- topic|vevo)$`, "",
	// A soundtrack uploaded track by track numbers its tracks in the title ("Echo Point Nova OST
	// - Track 1 - Amethyst", "Hollow Knight OST - 01. Enter Hallownest"): the number is the
	// track's place, not its name (the file was "Echo Point Nova OST - Track 1 - Amethyst").
	"--replace-in-metadata", "title", `(?i)^(?:(?:track|трек)\s*\d{1,3}\s*[-–—.:)]|\d{1,3}\s*[.)]|\d{1,3}\s+[-–—])\s*(?=\S)`, "",
	// Junk in brackets: (Official Video), [Lyrics], (Official Audio), (HD)…
	"--replace-in-metadata", "title",
	`(?i)\s*[(\[][^)\]]*\b(official|lyrics?|audio|video|visuali[sz]er|mv|hd|hq|4k)\b[^)\]]*[)\]]`, "",
	// The file name's "Artist - " part (tyaga_by, used by buildArgs). An artist guessed from the
	// channel or the title that only repeats the song's name ("Echo Point Nova OST" on the channel
	// "Echo Point Nova OST") is dropped, from the name and the tags: Telegram and players showed
	// "Echo Point Nova OST – Echo Point Nova OST". yt-dlp can't set a field back to nothing, and
	// an empty artist would still get " - " in the name, hence the separate field.
	"--parse-metadata", "%(artist&{} - |)s:(?P<tyaga_by>.+)",
	"--parse-metadata", `%(tyaga_known|)s|%(artist)s|%(title)s:(?i)^\|(?P<tyaga_same>.+)\|(?P=tyaga_same)$(?P<artist>)(?P<tyaga_by>)`,
	// The two together, the file's name: buildArgs limits it as one.
	"--parse-metadata", "%(tyaga_by|)s%(title)s:(?P<tyaga_name>.+)",
	// Year: the release date if YouTube knows it, otherwise the upload year.
	"--parse-metadata", `%(release_year,upload_date)s:(?P<meta_date>\d{4})`,
	// Drop the video description and the YouTube link from the tags.
	"--parse-metadata", ":(?P<meta_description>)",
	"--parse-metadata", ":(?P<meta_synopsis>)",
	"--parse-metadata", ":(?P<meta_purl>)",
	"--parse-metadata", ":(?P<meta_comment>)",
}

var (
	// A channel without a tab (/@name, /channel/ID, /c/name, /user/name) → its "Videos" tab.
	channelRe = regexp.MustCompile(`^/(@[^/]+|channel/[^/]+|c/[^/]+|user/[^/]+)/?$`)
	// A channel tab is always a list.
	channelTabRe = regexp.MustCompile(`^/(@[^/]+|channel/[^/]+|c/[^/]+|user/[^/]+)/(videos|shorts|streams|playlists|podcasts|releases)/?$`)
)

// mixLimit: a YouTube Mix (list=RD…) is endless, so only its beginning is taken.
const mixLimit = 25

// classify works out what a link is: a single video or a list, and fixes up channel links.
// playlist is the card's "Whole playlist": it decides only for a video link that has a
// playlist attached (watch?v=…&list=…). A playlist or channel link is a list anyway.
func classify(link string, playlist bool) (fixed string, list, mix bool) {
	u, err := url.Parse(link)
	if err != nil {
		return link, false, false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	host = strings.TrimPrefix(host, "m.")
	if host != "youtube.com" && host != "music.youtube.com" && host != "youtu.be" {
		return link, playlist, false // another site: trust the page, yt-dlp knows what to do
	}
	listID := u.Query().Get("list")
	// RD… is a Mix; RDCLAK… is a normal YouTube Music playlist that only looks like one.
	mix = strings.HasPrefix(listID, "RD") && !strings.HasPrefix(listID, "RDCLAK")
	switch {
	case channelRe.MatchString(u.Path):
		u.Path = strings.TrimSuffix(u.Path, "/") + "/videos"
		return u.String(), true, false
	case channelTabRe.MatchString(u.Path):
		return link, true, false
	case u.Path == "/playlist" && listID != "":
		return link, true, mix
	case listID != "" && playlist:
		return link, true, mix
	}
	return link, false, false
}

// folder is the job's download folder: set when it starts; before that (tests) worked out now.
func (j *Job) folder() string {
	if j.dir == "" {
		return dirFor(j.Mode == "audio", j.Lang)
	}
	return j.dir
}

// buildArgs builds the yt-dlp command line for a download.
func buildArgs(j *Job) []string {
	args := []string{
		// Ignore any yt-dlp settings on the computer, use only what's set here.
		"--ignore-config", "--no-plugin-dirs",
		// Don't overwrite finished files, resume unfinished ones.
		"--no-overwrites", "--continue",
		// File names that are valid on Windows and no longer than 180 characters.
		"--windows-filenames", "--trim-filenames", "180",
		// Output that's easy to parse: no colors, every update on a new line.
		"--no-colors", "--newline", "--progress", "--progress-delta", "0.5", "--encoding", "utf-8",
		"--socket-timeout", "25", "--retries", "3",
		// A long video comes in fragments (HLS/DASH): 4 at a time instead of one by one. The
		// progress still counts finished fragments in order (yt-dlp's shared counter).
		"--concurrent-fragments", "4",
		"--embed-metadata", "--embed-chapters",
		// Skip live streams: they never end.
		"--match-filter", "!is_live",
		"--ffmpeg-location", filepath.Dir(tools.ffmpeg),
		// A line break in a title or a name (a web page's title can have one) would start a line
		// of its own in the output, one that onLine could take for a service line.
		"--replace-in-metadata", "title,track,artist,creator,uploader,channel,album,playlist_title,playlist", `[\r\n\v\f\x85\u2028\u2029]+`, " ",
		// Service lines that onLine() parses, each starting with this run's mark (j.mark).
		"--print", "before_dl:" + j.mark + "POS|%(playlist_autonumber|)s|%(n_entries|)s",
		"--print", "before_dl:" + j.mark + "ITEM|%(playlist_autonumber|)s|%(n_entries|)s|%(title)s",
		"--print", "before_dl:" + j.mark + "THUMB|%(extractor_key)s|%(id)s|%(thumbnail|)s",
		"--print", "before_dl:" + j.mark + "CHAN|%(channel,uploader|)s",
		"--print", "after_move:" + j.mark + "GOT|%(extractor_key)s %(id)s|%(filepath)s", // for the archive (archive.go)
		"--progress-template",
		// done | exact size | size estimate | speed | eta | fragment | of fragments
		"download:" + j.mark + "PROG|%(progress.downloaded_bytes)s|%(progress.total_bytes)s|%(progress.total_bytes_estimate)s|%(progress.speed)s|%(progress.eta)s|%(progress.fragment_index)s|%(progress.fragment_count)s",
		// --print turns on quiet mode, which hides what yt-dlp is doing ("[youtube] …",
		// "[download] Destination: …"). The page shows those lines as a log, so back on.
		"--no-quiet",
		"-P", j.ytFolder(),
	}
	if j.work != "" {
		args = append(args, "-P", "temp:"+j.ytFolder())
	}
	// Videos downloaded this way before, whose files are still there (archive.go): skipped.
	if j.archive != "" {
		args = append(args, "--download-archive", j.archive)
	}
	// YouTube requires running its JavaScript; yt-dlp needs Deno for that.
	args = append(args, denoArgs()...)

	// A playlist goes into its own folder with numbered files. A single video goes straight to the downloads folder.
	isList := j.List
	if isList {
		args = append(args, "--yes-playlist")
		if j.mix {
			args = append(args, "--playlist-items", fmt.Sprintf("1:%d", mixLimit))
		} else if j.Items != "" { // the videos picked on the page; progress counts only them
			args = append(args, "--playlist-items", j.Items)
		}
	} else {
		// Never more than one, whatever is found at the link: a channel's odd tab, taken for a video,
		// once started 305 downloads. (A film that a site gives in parts counts as several: yt-dlp would
		// then give the only part the film's name, after ТЯГА has noted where the file is.)
		args = append(args, "--no-playlist", "--playlist-items", "1", "--concat-playlist", "never")
	}
	// Linux takes names of up to 255 bytes, and a Cyrillic letter is two of them: a long Russian title
	// failed with "File name too long" (yt-dlp's limit above counts letters). 200 leave room for
	// what it adds while it downloads, ".f137.mp4.part-Frag1234.part".
	end := ".200B"
	if runtime.GOOS == "windows" || j.inPlace { // (its unfinished file has a name without this)
		end = "s"
	}
	single := "%(title)" + end
	if j.Mode == "audio" {
		single = "%(tyaga_name)" + end // "Artist - Song"; without an artist just "Song" (audioTags)
	}
	// Fragment (single videos only): just that piece, cut exactly at the given times.
	// The times go into the name, so it doesn't clash with the whole video downloaded before.
	section, suffix, cut := j.cut()
	cut = cut && !isList
	if cut {
		single += suffix
		// (The chapters written into it would be the whole video's.)
		args = append(args, fragmentArgs(section, j.mark)...)
		args = append(args, "--no-embed-chapters")
	}
	name := single
	if isList {
		name = "%(playlist_title)" + end + "/%(playlist_index)03d - %(title)" + end
	}
	args = append(args, "-o", name+".%(ext)s")

	// "One file": after the download the pieces get glued together (merge.go), so here
	// yt-dlp only reports each finished piece. Splitting by chapters makes no sense then.
	merge := isList && j.Merge
	if merge {
		args = append(args, "--print", "after_move:"+j.mark+"TRACK|%(.{filepath,title,artist,uploader,playlist_title,playlist_index})j")
	}

	// SponsorBlock: cut the sponsor ads, self-promotion and "subscribe!" bits.
	// For music also the non-music parts of a clip (talking, intro scenes). A fragment comes as it is:
	// their times are counted from the video's start, and yt-dlp would cut them out of the fragment by
	// its own.
	if j.cutsAds() && !j.uncut && !cut {
		cut := "sponsor,selfpromo,interaction"
		if j.Mode == "audio" {
			cut += ",music_offtopic"
		}
		args = append(args, "--sponsorblock-remove", cut)
	}

	if j.Mode == "video" {
		// Best video + best audio in MP4, not higher than the chosen quality (videoSort in size.go).
		args = append(args, "-S", videoSort(j.Quality), "-f", videoFormat(j.Quality), "--merge-output-format", "mp4", "--remux-video", "mp4")
		// The thumbnail as the file's cover: Explorer and players show it instead of some frame.
		// Not for "one file": the pieces are glued by their first video stream.
		if !merge {
			args = append(args, "--embed-thumbnail", "--convert-thumbnails", "jpg")
		}
	} else {
		// For M4A take the AAC track right away, so it doesn't need re-encoding.
		if j.Format == "m4a" {
			args = append(args, "-f", "ba[ext=m4a]/ba/b")
		} else {
			args = append(args, "-f", "ba/b")
		}
		args = append(args, "-x", "--audio-format", j.Format, "--audio-quality", "0")
		args = append(args, "--embed-thumbnail", "--convert-thumbnails", "jpg")
		args = append(args, audioTags...)
		// Artist / song / album after the clean-up: to look up the real album cover (cover.go).
		args = append(args, "--print", "after_move:"+j.mark+"SONG|%(.{filepath,artist,title,album,uploader,playlist_title,duration})j")
		if isList { // track number = position in the playlist
			args = append(args, "--parse-metadata", "%(playlist_index)s:%(track_number)s")
		}
		if j.Split && !merge && !cut {
			// A whole album as one video with chapters → a folder with separate tracks. Only numbered
			// here: they get their names with their tags (tracks.go).
			args = append(args, "--split-chapters",
				"-o", "chapter:%(id).100B.tracks/%(section_number)03d.%(ext)s",
				"--print", "after_move:"+j.mark+"DONE|%(.{filepath,album,title,artist,chapters})j")
		}
	}

	// Signed in (login.go): from the browser, read afresh every time, or from the cookies file.
	if b := browserSource(); b != "" {
		args = append(args, "--cookies-from-browser", b)
	} else if j.cookies != "" {
		args = append(args, "--cookies", j.cookies) // its own copy (cookieRun in login.go)
	} else if fileExists(cookiesFile) {
		args = append(args, "--cookies", cookiesFile)
	}
	// Finished: ТЯГА takes it from here (deliver). The last of the lines about it: what it is has to be known by then.
	args = append(args, "--print", "after_move:"+j.mark+"FILE|%(filepath)s")
	return append(args, "--", j.URL) // "--" so the link can't be taken for an option
}

// clock: seconds → "m:ss", from an hour up "h:mm:ss".
func clock(sec float64) string {
	s := int(sec)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// What the page says about a download that didn't go. Plain sentences: what happened and what to
// do; yt-dlp's own line stays in errorRaw, for "Copy error".
const (
	saidPrivate  = "This video is private."
	saidMembers  = "Only for this channel's members."
	saidPremium  = "Only for YouTube Music Premium."
	saidPaid     = "This video has to be bought or rented on YouTube."
	saidLocked   = "This video is protected: it can't be downloaded."
	saidCountry  = "This video isn't available in your country."
	saidUpcoming = "It hasn't started yet: try again after the premiere."
	saidLive     = "It's live now: it can be downloaded when it ends."
	saidTooMany  = "YouTube is limiting requests: try again later."
	saidSignIn   = "YouTube asks you to sign in."
	saidRobot    = "YouTube asks you to sign in to make sure you're not a robot."
	saidAdults   = "YouTube asks you to sign in: this video is for adults only."
	saidBrowser  = "YouTube asks you to sign in. ТЯГА takes the sign-in from a browser: install Firefox, sign in to YouTube in it and try again." // for these three, where ТЯГА can't sign in (canLogin)
	saidGone     = "This video was removed or isn't available."
	saidNoList   = "This playlist is private or was removed." // (YouTube says of a private one, too, that it doesn't exist)
	saidNoChan   = "This channel was removed or isn't available."
	saidNoTab    = "This channel has nothing there: try the link to its videos, Shorts or playlists."
	saidRefused  = "YouTube refused: Retry usually helps."
	saidGaveUp   = "YouTube refused several times. Try again later." // after the attempts of tryAgain
	saidChanged  = "YouTube changed something and ТЯГА can't download this yet. Try again later."
	saidOffline  = "No connection to YouTube. Check your internet."
	saidNoSite   = "The site doesn't answer. Check your internet." // the same, for a link that isn't YouTube's
	saidFull     = "There's no space left on the disk. Free some up."
	saidNoWrite  = "ТЯГА can't write to this folder: pick another one."
	saidNoFolder = "The downloads folder isn't there: plug the drive in or pick another one."
	saidNoPage   = "ТЯГА can't download from this page."
	saidNothing  = "There's nothing to download here."
	saidUnknown  = "Couldn't download it. Copy the error to see the details."
	saidNotOne   = "The files are downloaded, but they couldn't be joined into one. Copy the error to see the details."
	saidWhole    = "SponsorBlock didn't answer: the ads are still in."       // a note on a finished download
	saidFileGone = "The file isn't there any more: it was moved or deleted." // an answer to a click on one
)

// troubles: what yt-dlp's errors mean, the first that fits (the order matters: "Private video. Sign
// in if you've been granted access" is private; "This content isn't available, try again later.
// The current session has been rate-limited" is about too many requests; YouTube puts "Video
// unavailable" before many of its reasons). The wordings are yt-dlp's own and the reasons YouTube
// gives, which yt-dlp passes on. Of a system error only the number is the same everywhere: Windows
// says the rest in its own language.
var troubles = []struct {
	re   *regexp.Regexp
	said string
}{
	{regexp.MustCompile(`(?i)\b(?:playlist|channel)\b[^.:]* (?:does not exist|is private|(?:is not|isn.t|is no longer) available)\b|\bunviewable\b|\[youtube:tab\].*(?:HTTP Error 4(?:04|10)\b|\bhas been (?:removed|terminated)\b)`), saidNoList},
	{regexp.MustCompile(`(?i)\bprivate video\b|\bvideo is private\b`), saidPrivate},
	{regexp.MustCompile(`(?i)members-only|\bthis channel.s members\b|\bjoin this channel\b`), saidMembers},
	{regexp.MustCompile(`(?i)\bto Music Premium members\b`), saidPremium},
	{regexp.MustCompile(`(?i)\brequires payment\b`), saidPaid},
	{regexp.MustCompile(`(?i)\bis DRM protected\b`), saidLocked},
	{regexp.MustCompile(`(?i)\bin your country\b|\bfrom your location\b|\bgeo.?restrict`), saidCountry},
	{regexp.MustCompile(`(?i)\bpremieres? (?:in|will)\b|\blive event will begin\b`), saidUpcoming},
	{regexp.MustCompile(`(?i)HTTP Error 429|too many requests|\brate-limited\b|\bIP is likely being blocked\b`), saidTooMany},
	{regexp.MustCompile(`(?i)\bnot a bot\b|\bcaptcha\b`), saidRobot},
	{regexp.MustCompile(`(?i)\bconfirm your age\b|\bage-restricted\b`), saidAdults},
	{regexp.MustCompile(`(?i)\bsign in\b|\blog.?in (?:required|details)\b|\bregistered users\b`), saidSignIn},
	{regexp.MustCompile(`(?i)\bnot available on this app\b|\bneeds to be reloaded\b|HTTP Error 400\b`), saidChanged}, // (said to an app that YouTube finds too old)
	{regexp.MustCompile(`(?i)\bvideo (?:is )?unavailable\b|\bhas been (?:removed|terminated)\b|\b(?:video|content|recording|clip)\b[^.:]* (?:is not|isn.t|is no longer) available\b|HTTP Error 4(?:04|10)\b`), saidGone},
	{regexp.MustCompile(`(?i)HTTP Error 403\b|\bserver returned 403\b`), saidRefused}, // (the second is ffmpeg's)
	{regexp.MustCompile(`(?i)\bdoes not have a \S+ tab\b`), saidNoTab},
	{regexp.MustCompile(`(?i)\bnot currently live\b`), saidNothing},
	{regexp.MustCompile(`(?i)\bfailed to (?:resolve|establish a new connection)\b|\bgetaddrinfo\b|\bname resolution\b|\btimed out\b|\bconnection (?:refused|reset|aborted)\b|\bconnection broken\b|\bremote end closed\b|\b(?:network|host) is unreachable\b|\bno route to host\b|\bconnect to proxy\b|\btunnel connection failed\b|\bmore expected\b|\bcontent too short\b|\bdid not get any data\b|\berror during demuxing\b|\[SSL\b|\bcertificate verify\b|WinError 1(?:00(?:13|5[0-4]|6[0-5])|100[1-4])\b`), saidOffline},
	{regexp.MustCompile(`(?i)Errno 28\]|WinError (?:39|112)\]|\bno space left\b|\bdisk quota exceeded\b`), saidFull},
	{regexp.MustCompile(`(?i)\bcookies? (?:database|file)\b`), saidUnknown}, // may not be read: nothing to do with the folder
	{regexp.MustCompile(`(?i)Errno (?:13|30)\]|WinError (?:5|19)\]|\bpermission denied\b|\bread-only file system\b`), saidNoWrite},
	{regexp.MustCompile(`(?i)\bunsupported url\b|\bno suitable extractor\b|\b(?:in|not a )valid url\b`), saidNoPage},
	{regexp.MustCompile(`\bIncomplete YouTube ID\b`), cutLink},
	// What yt-dlp didn't expect to find ("please report this issue"), and a video with nothing but
	// pictures to it: it couldn't work out the addresses of the rest (YouTube's nsig and signature).
	{regexp.MustCompile(`(?i)\bany player response\b|\bnsig\b|\bsignature (?:extraction|solving)\b|\brequested format is not available\b|\bplease report this issue on\b`), saidChanged},
}

// explain says in plain words what an error of yt-dlp's means.
func explain(line string) string {
	said := meaning(line)
	if asksSignIn(said) && !canLogin {
		return saidBrowser
	}
	return said
}

func meaning(line string) string {
	for _, t := range troubles {
		if t.re.MatchString(line) {
			return t.said
		}
	}
	return saidUnknown
}

// asksSignIn: is it a reason to sign in to YouTube? They all begin alike: the page looks for the
// same words, to offer it.
func asksSignIn(said string) bool {
	return strings.HasPrefix(said, strings.TrimSuffix(saidSignIn, "."))
}

// why is explain for this download: what another site says isn't YouTube's doing, so there the
// texts about YouTube give way to ones that don't name it. And what's wrong with a playlist or a
// channel itself (yt-dlp's youtube:tab) isn't said of a video.
func (j *Job) why(line string) string {
	said := explain(line)
	switch {
	case said == saidNoList && !strings.Contains(j.URL, "list="):
		return saidNoChan
	case !strings.Contains(said, "YouTube") || onYouTube(j.URL) || strings.Contains(line, "[youtube"):
		return said
	case said == saidOffline:
		return saidNoSite
	}
	return saidUnknown
}

// onYouTube: is it an address of YouTube's?
func onYouTube(link string) bool {
	u, err := url.Parse(link)
	if err != nil {
		return false
	}
	host := "." + strings.ToLower(u.Hostname())
	return strings.HasSuffix(host, ".youtube.com") || strings.HasSuffix(host, ".youtu.be") || strings.HasSuffix(host, ".youtube-nocookie.com")
}

// num parses a number from yt-dlp output. Unknown values are printed as "NA" → NaN.
func num(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return f
}

var ytID = regexp.MustCompile(`^[\w-]{11}$`)

// thumbURL picks a preview picture from "extractor|id|thumbnail". For YouTube a small
// 320×180 one is built from the id: the "thumbnail" yt-dlp gives is the full-size one.
// Only http(s) links get through, the page puts this straight into <img src>.
func thumbURL(s string) string {
	p := strings.SplitN(s, "|", 3)
	if len(p) < 3 {
		return ""
	}
	if strings.HasPrefix(p[0], "Youtube") && ytID.MatchString(p[1]) {
		return "https://i.ytimg.com/vi/" + p[1] + "/mqdefault.jpg"
	}
	if u, err := url.Parse(p[2]); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
		return p[2]
	}
	return ""
}

// sizeText: "312 MB", "1.4 GB", "820 KB".
func sizeText(b float64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", b/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0f MB", b/(1<<20))
	}
	return fmt.Sprintf("%.0f KB", b/1024)
}

// thousands: 2041 → "2 041", easier to read at a glance.
func thousands(f float64) string {
	s := strconv.Itoa(int(f))
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + " " + s[i:]
	}
	return s
}

// speedText: "4.2 MB/s", or "350 KB/s" when it's slow (not "0.0 MB/s").
func speedText(bytesPerSec float64) string {
	if bytesPerSec < 1048576 {
		return fmt.Sprintf("%.0f KB/s", bytesPerSec/1024)
	}
	return fmt.Sprintf("%.1f MB/s", bytesPerSec/1048576)
}

// overall turns how far the current file is (0…1) into the progress of the whole download:
// in a playlist of 12, the 7th video half done is (6 + 0.5) / 12.
func (j *Job) overall(frac float64) float64 {
	if j.Of > 1 && j.Pos >= 1 && j.Pos <= j.Of {
		return (float64(j.Pos-1) + frac) / float64(j.Of) * 100
	}
	return frac * 100
}

// trackDone: one more video of a playlist is in the folder. How long is left for all of it is
// measured on the ones downloaded in this run, each from its start to its file, with YouTube's
// pause and the converting: the average time of one, for each one left. It's worked out only here,
// so it doesn't jump about while a video downloads; not before three of them, which say too
// little, and not for the last one, which has its own numbers. Call with mu held.
func (j *Job) trackDone() {
	if j.lastB > 0 && !j.itemAt.IsZero() { // downloaded now, not found in the folder
		j.spent += time.Since(j.itemAt)
		j.timed++
	}
	n := j.Of - j.Pos
	for id := range j.archived { // the ones that will be skipped take no time
		if len(j.Picked) == 0 || slices.Contains(j.Picked, id) {
			n--
		}
	}
	j.Left = 0
	if j.timed >= 3 && n > 1 {
		j.Left = int((j.spent / time.Duration(j.timed) * time.Duration(n)).Seconds() + 0.5)
	}
}

// serviceRe: the start of a line onLine reads as one of buildArgs' own (--print).
var serviceRe = regexp.MustCompile(`^(POS|ITEM|THUMB|CHAN|CUT|FILE|GOT|PROG|TRACK|SONG|DONE)\|`)

var (
	// yt-dlp left out a video that's on air (--match-filter), and ended as if all were well.
	liveRe = regexp.MustCompile(`^\[download\] .* does not pass filter \(!is_live\), skipping`)
	// SponsorBlock doesn't answer (yt-dlp tries four times, up to 25 s each).
	sponsorsRe = regexp.MustCompile(`^ERROR: .*\bSponsorBlock API\b`)
	// yt-dlp fell over without an ERROR: the last line of what Python says then, with the reason
	// ("OSError: [Errno 28] No space left on device").
	fellRe = regexp.MustCompile(`^[\w.]+(?:Error|Exception|Interrupt)\b`)
	// A link taken for one video leads to several, and the first is all it may take (buildArgs).
	firstRe = regexp.MustCompile(`^\[[^\]]+\] Playlist .*: Downloading 1 items(?: of \d+)?$`)
	// One of the two files a video comes as: "Song.f137.mp4", "Song.f140-drc.m4a".
	halfRe = regexp.MustCompile(`\.f\d[\w-]*\.\w+$`)
)

// onLine parses one line of yt-dlp output and updates the download. Call with mu held.
func onLine(j *Job, line string) {
	// A service line counts only with this run's mark: one without it was printed by something
	// else, a title that broke the line, and its FILE| or SONG| would point ТЯГА at any file.
	if j.mark != "" {
		if strings.HasPrefix(line, j.mark) {
			line = line[len(j.mark):]
		} else if serviceRe.MatchString(line) {
			return
		}
	}
	if j.cutting != nil && j.onFFmpeg(line) {
		return
	}
	switch {
	case strings.HasPrefix(line, "ITEM|"):
		// A new video started. The title may contain "|", so split into at most 3 parts.
		p := strings.SplitN(line[5:], "|", 3)
		if len(p) < 3 {
			return
		}
		if j.chapter == nil { // (a fragment that is a chapter has its name)
			j.Title = p[2]
		}
		if p[0] != "" && p[0] != "NA" && p[1] != "1" {
			j.Title = "[" + p[0] + "/" + p[1] + "] " + p[2]
		}
		j.part, j.lastB = 0, 0
		j.Progress = math.Max(j.Progress, j.overall(0)) // (resumed, it's further already)
	case strings.HasPrefix(line, "POS|"):
		if pos, of, ok := strings.Cut(line[4:], "|"); ok {
			j.Pos, _ = strconv.Atoi(pos) // (a single video has no place in a playlist: 0)
			j.Of, _ = strconv.Atoi(of)
		}
	case strings.HasPrefix(line, "CHAN|"):
		j.Channel = strings.TrimSuffix(strings.TrimSpace(line[5:]), " - Topic")
	case strings.HasPrefix(line, "THUMB|"):
		j.Thumb = thumbURL(line[6:])
	case strings.HasPrefix(line, "CUT|"):
		j.onCut(line[4:])
	case strings.HasPrefix(line, "[ExtractAudio]"), strings.HasPrefix(line, "[Merger]"), strings.HasPrefix(line, "[VideoRemuxer]"):
		j.Speed, j.ETA, j.Size = "", "", "" // downloading is over for this one, converting now
		j.addLog(line)
	case strings.HasPrefix(line, "PROG|") && j.cutting != nil:
		// A fragment's only one, at its end: ffmpeg has said how it went (fragment.go).
	case strings.HasPrefix(line, "PROG|"):
		j.Wait = 0
		p := strings.Split(line[5:], "|")
		if len(p) < 7 {
			return
		}
		done, total, guess, speed, eta := num(p[0]), num(p[1]), num(p[2]), num(p[3]), num(p[4])
		frag, frags := num(p[5]), num(p[6])
		// A video comes as two files, the picture and then the sound: the bytes drop back
		// to almost nothing when the second one starts. The picture is the big one, so it
		// fills the bar to 90% and the sound does the rest, instead of 0→100% twice.
		if j.Mode == "video" && !j.oneFile && j.part == 0 && j.lastB > 0 && done < j.lastB/4 {
			j.part = 1
			j.avgV = 0 // another file, another speed
		}
		if done > 0 {
			j.lastB = done
		}
		// How far this file is. Downloaded in pieces (HLS, DASH), the size is only a guess that
		// starts far too low (a long video showed 90% at once), so count the pieces instead.
		f := math.NaN()
		switch {
		case frags > 0 && frag >= 0:
			f = frag / frags
		case total > 0:
			f = done / total
		case guess > 0:
			f = done / guess
		}
		// The live line: which file, how many parts, how much (always "of" what, or "so far").
		what := "Downloading the sound"
		if j.Mode == "video" && j.oneFile {
			what = "Downloading the video"
		} else if j.Mode == "video" && j.part == 0 {
			what = "Downloading the picture"
		}
		now := []string{what}
		if frags > 0 && frag >= 0 {
			now = append(now, fmt.Sprintf("part %s of %s", thousands(frag), thousands(frags)))
		}
		j.Size = ""
		switch {
		case done > 0 && total > 0:
			j.Size = sizeText(done) + " of " + sizeText(total)
		case done > 0: // in parts the full size isn't known yet
			j.Size = sizeText(done) + " so far"
		}
		if j.Size != "" {
			now = append(now, j.Size)
		}
		j.Now = strings.Join(now, " · ")
		if !math.IsNaN(f) {
			f = math.Min(1, f)
			if j.Mode == "video" && !j.oneFile {
				f = []float64{f * 0.9, 0.9 + f*0.1}[min(j.part, 1)]
			}
			j.Progress = math.Max(j.Progress, j.overall(f)) // never backwards within one video
		}
		// yt-dlp's speed is this second's: it jumps (3 MB/s, 127 KB/s, 3 MB/s), and the time
		// left with it (0:22, 17:56, 0:29). Both are shown averaged over the last ~8 s.
		if speed > 0 {
			at := time.Now()
			if dt := at.Sub(j.avgAt).Seconds(); j.avgV == 0 || dt > 15 {
				j.avgV = speed
			} else {
				j.avgV += (speed - j.avgV) * dt / (8 + dt)
			}
			j.avgAt = at
		}
		j.Speed, j.ETA = "", ""
		if speed > 0 {
			j.Speed = speedText(j.avgV)
		}
		// Time left: what's left at the average speed, rounded up. With the exact size known, from
		// the bytes left: yt-dlp's own is whole seconds rounded down at this moment's speed, and
		// scaled to the average it said 0:00 with 3 MB to go. In a playlist it's only this
		// video's time left: misleading, so none.
		left := 0.0
		switch {
		case total > 0 && done < total && j.avgV > 0:
			left = (total - done) / j.avgV
		case eta > 0 && speed > 0 && j.avgV > 0:
			left = eta * speed / j.avgV
		case eta > 0:
			left = eta
		}
		if left > 0 && j.Of <= 1 {
			j.ETA = clock(math.Ceil(left))
		}
	case strings.HasPrefix(line, "FILE|"): // (moved out of the working folder already: deliver)
		j.finished(line[5:])
		j.trackDone()
	case strings.HasPrefix(line, "GOT|"):
		if id, path, ok := strings.Cut(line[4:], "|"); ok && archiveID(id) != "" && path != "" {
			path = j.at(path)
			set(&j.ids, path, archiveID(id))
			if j.Sponsors && j.uncut && !j.there[path] { // (one from an older ТЯГА: nobody knows)
				set(&j.whole, path, true)
			}
		}
	case strings.HasPrefix(line, "SONG|"):
		var s song
		if json.Unmarshal([]byte(line[5:]), &s) == nil && s.Filepath != "" {
			s.Filepath = j.at(s.Filepath)
			set(&j.songs, s.Filepath, s)
		}
	case strings.HasPrefix(line, "TRACK|"):
		var t track
		if json.Unmarshal([]byte(line[6:]), &t) == nil && t.Filepath != "" {
			t.Filepath = j.at(t.Filepath)
			t.keep = j.there[t.Filepath]
			j.tracks = append(j.tracks, t)
			j.trackDone()
		}
	case strings.HasPrefix(line, "DONE|"):
		var info splitInfo
		if json.Unmarshal([]byte(line[5:]), &info) == nil {
			j.splits = append(j.splits, info)
			j.trackDone()
		}
	case sponsorsRe.MatchString(line):
		// yt-dlp goes on and downloads the video whole. It would ask again for every video of a
		// playlist, though, up to 100 s each: that run is stopped, and start runs the rest without it.
		if !j.uncut && j.List {
			stopRun(procs[j])
		}
		j.uncut = true
	case strings.HasPrefix(line, "ERROR"):
		if j.cutting != nil && j.cutting.fault != "" && strings.Contains(line, "ffmpeg exited with code") {
			line += ": " + j.cutting.fault
		}
		if run := procs[j]; run != nil && forgetBrowser(run.Args, line) && j.Status == "running" {
			j.pending = true // the same again, without the sign-in (not when it was stopped just now)
		}
		said := j.why(line)
		if !j.counted {
			j.counted = true
			j.whys = append(j.whys, said)
		} else if said != saidUnknown {
			j.whys[len(j.whys)-1] = said
		}
		// ТЯГА was killed when a file was all there but not renamed yet: the server has nothing past
		// its end, and says so every time.
		if strings.Contains(line, "HTTP Error 416") {
			j.spoilt = true
		}
		// One a person can do something about isn't hidden by one that says nothing ("fragment 3
		// not found, unable to continue" comes after the refusal that caused it), nor what stops
		// a playlist (the disk is full) by what's wrong with one of its videos.
		if j.Error == "" || said != saidUnknown && (!aboutOne(said) || aboutOne(j.Error) || j.Error == saidUnknown) {
			j.Error, j.ErrorRaw = said, line
		}
	case liveRe.MatchString(line):
		j.live = true
	case !j.List && firstRe.MatchString(line) && !strings.HasSuffix(line, " of 1"):
		j.Note = onlyFirst
	case fellRe.MatchString(line):
		j.fell = line
	case strings.HasPrefix(line, "[download] Downloading playlist: "):
		if j.List && j.ListTitle == "" { // (else the look knew it: addJobs)
			j.ListTitle = listName(strings.TrimSpace(strings.TrimPrefix(line, "[download] Downloading playlist: ")), j.URL)
		}
		j.addLog(line)
	case strings.HasPrefix(line, "[info] ") && strings.Contains(line, " format(s): "): // "299+140", or only "18"
		j.oneFile = !strings.Contains(line[strings.LastIndex(line, " "):], "+")
	case strings.HasPrefix(line, "[download] Downloading item "):
		// The next video of a playlist starts: the counter moves now, its title comes a bit later.
		var n, of int
		if _, err := fmt.Sscanf(line, "[download] Downloading item %d of %d", &n, &of); err == nil {
			j.Pos, j.Of = n, of
			j.Speed, j.ETA, j.Size, j.Wait = "", "", "", 0
			j.part, j.lastB, j.avgV = 0, 0, 0
			j.itemAt, j.counted = time.Now(), false
			j.Progress = math.Max(j.Progress, j.overall(0))
		}
	case strings.HasPrefix(line, "[download] ") && strings.HasSuffix(line, "has already been recorded in the archive"):
		// Downloaded before this way and still there (archive.go), maybe under another name:
		// the row shows that file, and nothing touches it again.
		id, _, _ := strings.Cut(strings.TrimPrefix(line, "[download] "), ":")
		j.skipped(j.archived[id])
		delete(j.archived, id)
		j.addLog(line)
	case strings.HasPrefix(line, "[download] ") && strings.HasSuffix(line, "has already been downloaded"):
		p := j.at(strings.TrimSuffix(strings.TrimPrefix(line, "[download] "), " has already been downloaded"))
		if j.inPlace { // in the downloads folder: from an earlier download
			set(&j.there, p, true)
			j.addLog(line)
		} else if j.Mode == "video" && halfRe.MatchString(p) {
			// Whole in the working folder since before it was stopped. Of a video's two files that's the
			// picture; the sound comes next.
			j.part = 1
			j.Progress = math.Max(j.Progress, j.overall(0.9))
		}
	case strings.HasPrefix(line, "[") || strings.HasPrefix(line, "WARNING:"):
		if m := sleepRe.FindStringSubmatch(line); m != nil && strings.HasPrefix(line, "[download]") {
			j.Wait, j.Speed, j.ETA, j.Size = int(num(m[1])+0.5), "", "", "" // nothing is downloading during the pause
			j.addLog(line)
			j.Now = fmt.Sprintf("Waiting: YouTube asks for a %d s pause", j.Wait)
			return
		}
		j.addLog(line)
	}
}

// finished: one more of the row's files is where it belongs. If it's a piece that another row couldn't
// glue, it's no longer only that: that row's Retry leaves it there (mergePlaylist). Call with mu held.
func (j *Job) finished(path string) {
	j.paths = append(j.paths, path)
	j.Files = append(j.Files, filepath.Base(path))
	for _, o := range slices.Concat(jobs, cleared) {
		if o != j && o.merges() {
			delete(o.mine, path)
		}
	}
}

// skipped: yt-dlp leaves out a video whose files are there from before. Call with mu held.
func (j *Job) skipped(files []string) {
	for _, p := range files {
		set(&j.kept, p, true)
		if j.merges() { // glued with the rest, in its place; only another row's file stays afterwards
			t := track{Filepath: p, keep: true}
			if _, mine := j.mine[p]; mine {
				t.keep = false
			}
			if n := len(j.tracks); n > 0 {
				t.Index = j.tracks[n-1].Index // (yt-dlp doesn't say which it is, but it goes in order)
			}
			j.tracks = append(j.tracks, t)
		} else if !slices.Contains(j.paths, p) {
			j.finished(p)
		}
	}
	if j.Title == "" && len(files) > 0 { // (it's looked at only to be left out: no title comes)
		name := strings.TrimSuffix(filepath.Base(files[0]), filepath.Ext(files[0]))
		if j.byChapters() && len(files) > 1 {
			name = filepath.Base(filepath.Dir(files[0])) // the album's tracks are in a folder of its name
		}
		j.Title = cmp.Or(j.ListTitle, name)
	}
}

// logSize: how many recent steps a download keeps (the page shows the last one).
const logSize = 4

// pathRe finds a full path in a log line (Windows or Unix, quoted or not) and keeps just the file name.
var pathRe = regexp.MustCompile(`(^|[\s"])(?:[A-Za-z]:[\\/]|/)[^"]*[\\/]([^"\\/]+)`)

// tagRe: "[youtube] dQw4w9WgXcQ: " at the start of a yt-dlp line.
var tagRe = regexp.MustCompile(`^\[([\w:]+)\] `)

// idRe: the video id that "[youtube]" and "[info]" lines start with ("dQw4w9WgXcQ: ").
var idRe = regexp.MustCompile(`^[\w-]{11}: `)

// formatRe: YouTube's format number yt-dlp puts in a file name while it downloads the parts.
var formatRe = regexp.MustCompile(`\.f\d+(\.\w+)\b`)

var sleepRe = regexp.MustCompile(`Sleeping ([\d.]+) seconds`)

// logLine turns a yt-dlp line into something a person reads in a second, or "" for the
// many lines that only matter to a developer (thumbnail files, metadata, deleting temp files).
func logLine(line string) string {
	line = strings.TrimSpace(line)
	tag := ""
	if m := tagRe.FindStringSubmatch(line); m != nil {
		tag, line = m[1], line[len(m[0]):]
		if tag == "youtube" || tag == "info" { // only these start with the id; "Destination" is 11 letters too
			line = idRe.ReplaceAllString(line, "")
		}
	}
	line = pathRe.ReplaceAllString(line, "$1$2")
	line = formatRe.ReplaceAllString(line, "$1") // "Song.f299.mp4" → "Song.mp4"
	has := func(s string) bool { return strings.Contains(line, s) }
	switch {
	case line == "" || tag == "debug":
		return ""
	case tag == "info" && has("thumbnail"), tag == "ThumbnailsConvertor", tag == "Metadata",
		strings.HasPrefix(line, "Deleting original file"), tag == "youtube:tab",
		has("Extracting URL"), strings.HasPrefix(line, "Downloading item "),
		strings.HasPrefix(line, "Finished downloading playlist"), tag == "download" && strings.HasPrefix(line, "100% of"):
		return ""
	case tag == "hlsnative" || tag == "dashsegments", has("m3u8 manifest"), strings.HasPrefix(line, "Total fragments"):
		return "" // how YouTube cuts the file into pieces: nothing a person needs
	case has("JS challenge"), strings.HasPrefix(line, "[jsc"):
		return "Passing YouTube's check" // yt-dlp runs YouTube's script with Deno to be let in
	case has("Downloading webpage"):
		return "Reading the video page"
	case has("client config"), has("Downloading player"), has("API JSON"), has("m3u8 information"), has("MPD manifest"):
		return "Asking YouTube about the video"
	case tag == "download" && strings.HasPrefix(line, "Downloading playlist: "):
		return "Playlist: " + strings.TrimPrefix(line, "Downloading playlist: ")
	case tag == "download" && strings.HasPrefix(line, "Destination: "):
		return fileStep // which file it is (the picture or the sound) only the job knows: addLog
	case tag == "download" && (strings.HasSuffix(line, "has already been downloaded") || strings.HasSuffix(line, "has already been recorded in the archive")):
		return "Already in the folder"
	case tag == "download" && has("Sleeping"):
		return "" // shown as "waiting" with the seconds, not as a log line
	case tag == "ExtractAudio" && strings.HasPrefix(line, "Destination: "):
		return "Converting to " + strings.ToUpper(strings.TrimPrefix(filepath.Ext(line), "."))
	case tag == "VideoRemuxer" && strings.HasPrefix(line, "Not remuxing"), strings.HasPrefix(tag, "Fixup"),
		tag == "MoveFiles", tag == "VideoConvertor" && strings.HasPrefix(line, "Not converting"),
		tag == "ExtractAudio" && strings.HasPrefix(line, "Not converting"):
		return "" // yt-dlp's housekeeping: "already in the right format", fixing up a container
	case tag == "VideoRemuxer" || tag == "VideoConvertor":
		return "Converting to MP4"
	case tag == "SponsorBlock": // asked before the download; it can take its time to answer
		return "Finding where the ads are"
	case tag == "ModifyChapters" && (has("Re-encoding") || has("Removing chapters")): // (else there are none)
		return "Cutting out the ads"
	case tag == "Merger":
		return "Joining the picture and the sound"
	case tag == "EmbedThumbnail":
		return "Adding the cover"
	case tag == "cover":
		return "Found the album cover" // ТЯГА's own steps, in the same plain words
	case tag == "tags":
		return "Tagging the tracks"
	case tag == "merge":
		return "Gluing into one file"
	case strings.HasPrefix(line, "WARNING: "):
		return "" // yt-dlp's warnings are for developers ("[youtube] id: Some web_embedded client…"); real trouble comes as ERROR
	}
	// Anything else is yt-dlp talking to developers ("Got error: HTTP Error 403… Retrying
	// fragment 12", a line a new version adds): it reached the row as raw English, in the Russian
	// window too. The row keeps its last plain step instead; real trouble comes as ERROR, which
	// onLine turns into the error text.
	return ""
}

// fileStep stands for "yt-dlp starts a file" until addLog says which one (no file names on the page).
const fileStep = "\x00file"

// addLog adds a readable line to the short log the page shows.
func (j *Job) addLog(line string) {
	line = logLine(line)
	if line == "" {
		return
	}
	if line == fileStep {
		// A video comes as two files, the picture first: the second since the last join is the sound.
		line = "Downloading the sound"
		switch {
		case j.cutting != nil:
			line = "Downloading the fragment"
		case j.Mode == "video" && j.oneFile:
			line = "Downloading the video"
		case j.Mode == "video":
			line = "Downloading the picture"
			for i := len(j.Log) - 1; i >= 0; i-- {
				if j.Log[i] == "Joining the picture and the sound" {
					break
				}
				if j.Log[i] == "Downloading the picture" {
					line = "Downloading the sound"
					break
				}
			}
		}
	}
	j.Now = "" // a new step: the live line of the last one is over
	if r := []rune(line); len(r) > 140 {
		line = string(r[:139]) + "…"
	}
	// yt-dlp asks YouTube about the video twice (before and after its check): a step that was
	// just there isn't listed again. (Further back it's a new round: the next video of a playlist.)
	for i := max(0, len(j.Log)-2); i < len(j.Log); i++ {
		if j.Log[i] == line {
			return
		}
	}
	j.Log = append(j.Log, line)
	if len(j.Log) > logSize {
		j.Log = j.Log[len(j.Log)-logSize:]
	}
}

// addJobs puts links into the queue.
func addJobs(links []string, o Options) {
	mu.Lock()
	lastAudio, lastLang = o.Mode == "audio", o.Lang // the tray's "open the folder" opens this kind's
	for _, link := range links {
		fixed, list, mix := classify(link, o.Playlist)
		j := &Job{ID: nextID, URL: fixed, Options: o, List: list, mix: mix, Note: linkNote(mix), Status: "queued", Files: []string{}}
		// What the link check found (inspect.go): the row shows the title and picture while it waits.
		factsMu.Lock()
		f, ok := factsCache[link]
		factsMu.Unlock()
		if ok && f.Error == "" {
			if list {
				j.Title, j.ListTitle = f.ListTitle, f.ListTitle
			} else {
				j.Title, j.Channel = f.Title, f.Channel
				j.findChapter()
			}
			j.Thumb = f.Thumb
			if list && f.Kind != "inlist" {
				j.Thumb = cmp.Or(firstPicture(f.Entries, o.Picked), f.Thumb)
			}
		}
		joinGo(j)
		jobs = append(jobs, j)
		nextID++
	}
	mu.Unlock()
	pump()
}

// linkNote is what a row says about its link from the start.
func linkNote(mix bool) string {
	if mix {
		return fmt.Sprintf("A YouTube Mix never ends, so only the first %d videos.", mixLimit)
	}
	return ""
}

// onlyFirst is the same for a link taken as one video that leads to several (firstRe).
const onlyFirst = "This page has several videos, so only the first one."

// firstPicture: a playlist waiting in the list shows the picture of the first of its videos that
// will be downloaded (picked: only these, by id; empty = all of them).
func firstPicture(es []Entry, picked []string) string {
	for _, e := range es {
		if e.Gone || len(picked) > 0 && !slices.Contains(picked, e.ID) {
			continue
		}
		if pic := thumbURL("Youtube|" + e.ID + "|"); pic != "" {
			return pic
		}
	}
	return ""
}

// pump starts the next downloads from the queue, up to maxRunning at a time, once all the
// needed programs are in place. One that YouTube refused lets the others go first until its time comes.
func pump() {
	mu.Lock()
	defer mu.Unlock()
	if !tools.ready() || quitting {
		return
	}
	asking := 0 // how many have a place but no run yet (getReady, start)
	for _, j := range jobs {
		if j.asking && j.Status == "running" {
			asking++
		}
	}
	for _, j := range jobs {
		if len(procs)+asking >= maxRunning {
			return
		}
		if j.Status == "queued" && procs[j] == nil && !time.Now().Before(j.notUntil) && !filesBusy(j) {
			find := j.asks()
			if find == nil {
				j.Auto = false
				start(j)
				asking++
				continue
			}
			j.Status = "running"
			asking++
			if !j.asking { // (stopped and put back meanwhile: the answer is still on its way)
				j.asking = true
				go getReady(j, find)
			}
		}
	}
}

// asks: a download may have something to find out before it starts. Returns what does that, nil
// when there's nothing (any more). Call with mu held.
func (j *Job) asks() func(*Job) {
	switch {
	case len(j.Picked) > 0 && !j.found:
		return findPicked
	case j.Auto && j.Mode == "audio" && !j.List && !j.Split && !j.fragment():
		return findAlbum
	case j.cutsAds() && !j.uncut:
		if f, known := j.looked(); known && f.Ads < 0 {
			return func(j *Job) { findAds(j, f.ID) }
		}
	}
	return nil
}

// getReady finds out what the download has to know, which takes seconds, and lets it start. The row
// has its place among the running ones meanwhile ("Getting ready" on the page): the next one may take
// the other place, but two that were added later and last for hours can't get ahead of it.
func getReady(j *Job, find func(*Job)) {
	find(j)
	mu.Lock()
	j.asking = false
	if j.Status == "running" {
		j.Status = "queued" // its place is free again, and it's the first in line for it
	}
	mu.Unlock()
	pump()
}

// findAds: SponsorBlock was silent when the video was looked at, so it's asked once more. Silent again:
// the video comes whole. yt-dlp would wait for it up to 100 s before every download, ТЯГА waits 6.
func findAds(j *Job, id string) {
	_, answered := sponsorsAgain(id)
	mu.Lock()
	defer mu.Unlock()
	j.uncut = !answered
}

// findPicked: the picked videos of a playlist were numbered by their places when it was looked
// at; a video added at the top since (a channel's newest come first) moves them all down, and
// the numbers would fetch other videos. So the playlist is read again right before it starts,
// and the numbers are found from the videos themselves. Not read (no network, a list past
// maxPick): the numbers from the page stand. None of them there any more: said, nothing fetched.
func findPicked(j *Job) {
	full, _, _ := classify(j.URL, true)
	f := lookupList(full, false)
	mu.Lock()
	defer mu.Unlock()
	if j.Status != "running" { // stopped meanwhile: found again when it goes on
		return
	}
	j.found = true
	if f.Error == "" && len(f.Entries) > 0 {
		if items := pickedItems(f.Entries, j.Picked); items != "" {
			j.Items = items
		} else {
			j.Status, j.Error = "error", "The picked videos are no longer in the playlist."
		}
	}
}

// pickedItems: the places (from 1) of the picked videos in the playlist as it is now, as
// --playlist-items takes them ("1-3,5"); "" when none of them is in it.
func pickedItems(es []Entry, picked []string) string {
	var at []int
	for i, e := range es {
		if slices.Contains(picked, e.ID) {
			at = append(at, i+1)
		}
	}
	return itemRanges(at)
}

// itemRanges: ascending places as ranges, "1-3,5".
func itemRanges(at []int) string {
	var b strings.Builder
	for i := 0; i < len(at); {
		k := i
		for k+1 < len(at) && at[k+1] == at[k]+1 {
			k++
		}
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(at[i]))
		if k > i {
			b.WriteString("-" + strconv.Itoa(at[k]))
		}
		i = k + 1
	}
	return b.String()
}

// filesBusy: another download is making the very files this one would: the same video or playlist in
// the same format. This one waits and then finds them ready (archive.go) instead of downloading them
// as well; the other one's end calls pump again. Call with mu held.
func filesBusy(j *Job) bool {
	same := func(o *Job) bool {
		return o != j && o.List == j.List && o.ext() == j.ext() && o.source() == j.source()
	}
	for o := range procs {
		if same(o) {
			return true
		}
	}
	return slices.ContainsFunc(jobs, func(o *Job) bool { return o.asking && o.Status == "running" && same(o) })
}

// source: what a download is of, however it's linked: the id of the playlist or of the video (and
// which piece of it), or the link when it shows none.
func (j *Job) source() string {
	if j.List {
		if u, err := url.Parse(j.URL); err == nil && onYouTube(j.URL) && u.Query().Get("list") != "" {
			return u.Query().Get("list")
		}
		return j.URL
	}
	_, piece, _ := j.cut()
	if id := videoID(j.URL); id != "" {
		return id + piece
	}
	return j.URL + piece
}

// start gives a queued download its place, readies its folders and runs yt-dlp. The disk is asked about
// every file that was downloaded this way before, which takes seconds when the drive is asleep or on a
// slow network: not with mu held, or the window would stand still meanwhile. Call with mu held.
func start(j *Job) {
	j.Status = "running"
	if j.asking { // (stopped and put back meanwhile: this is still going on)
		return
	}
	j.asking = true
	audio, lang := j.Mode == "audio", j.Lang
	go func() {
		dir := dirNow(audio, lang)
		mu.Lock()
		j.dir = dir
		j.way = j.archiveWay()
		ways, mine := j.archiveWays(), maps.Clone(j.mine)
		mu.Unlock()
		err := j.openWork()
		var said, skip string
		var there map[string][]string
		if err != nil {
			said = noFolder(dir, err)
		} else {
			skip, there = archiveRun(ways, mine)
		}

		mu.Lock()
		j.asking = false
		switch {
		case j.Status != "running" || quitting: // stopped meanwhile, or put back and it has to wait again
			if skip != "" {
				os.Remove(skip)
			}
			if j.off {
				j.dropWork()
			} else if quitting && j.work != "" {
				os.Remove(j.work) // (nothing happens to one that isn't empty)
			}
		case err != nil:
			j.fails(said, osError(err))
		default:
			j.archive, j.archived = skip, there
			j.runYtdlp()
		}
		mu.Unlock()
		pump()
		deleteDropped()
	}()
}

// runYtdlp runs yt-dlp for a download whose folders are ready, and sees to what comes of it. Call with
// mu held.
func (j *Job) runYtdlp() {
	j.findChapter()
	j.mark = "~" + randomToken()[:12] + "~"
	var cookiesBack func()
	j.cookies = ""
	if browserSource() == "" {
		j.cookies, cookiesBack = cookieRun()
	}
	asked := j.cutsAds() && !j.uncut // SponsorBlock is asked in this run
	wait, err := launch(j)
	if err != nil {
		if cookiesBack != nil {
			cookiesBack()
		}
		if j.archive != "" {
			os.Remove(j.archive)
			j.archive = ""
		}
		if left, _ := tidyWork(j.work, j.ext()); !left { // (a new one is empty, and gone with this)
			j.work = ""
		}
		j.fails(saidUnknown, err.Error())
		return
	}

	go func() {
		err := wait()
		mu.Lock()
		// SponsorBlock doesn't answer. A single video is there anyway, whole (see onLine). If it isn't,
		// or it's a playlist, the same again without cutting, going on from what's here.
		if asked && j.uncut && j.Status == "running" && (j.List || !j.made() && j.Error == "") {
			var ids []string
			for _, id := range j.ids {
				ids = append(ids, id)
			}
			if j.archive == "" { // (else yt-dlp has written them there itself)
				j.archive = archiveMore("", ids)
			}
			j.Error, j.ErrorRaw, j.whys, j.counted, j.fell = "", "", nil, false, ""
			asked = false
			mu.Unlock()
			err = j.openWork()
			mu.Lock()
			var again func() error
			if err == nil && j.Status == "running" { // (it can be stopped meanwhile)
				again, err = launch(j)
			}
			if again != nil {
				mu.Unlock()
				err = again()
				mu.Lock()
			}
		}
		silent := asked && j.uncut // its last run ended with SponsorBlock's silence
		if silent && !j.List {     // read from the other pipe: the file's own lines may have come first
			j.cameWhole()
		}
		mu.Unlock()
		if cookiesBack != nil {
			cookiesBack()
		}

		mu.Lock()
		if j.Status == "running" && j.made() {
			j.Progress = 100 // the page shows "processing"
		}
		splits := j.splits
		j.splits = nil
		if len(splits) > 0 {
			j.addLog("[tags] Tagging the tracks split by chapters")
		}
		j.Left = 0
		mu.Unlock()
		j.giveChapter()

		// Covers: the real album cover from Apple Music, or the thumbnail squared if it's
		// art between bars (cover.go). The split tracks get theirs in tagTracks. A playlist as
		// one file that was stopped waits with it until it goes on.
		mu.Lock()
		songs, work := j.songs, j.work
		var covers []string
		merge, cut := j.merges(), j.cuts() && (j.chapter == nil || !j.chapter.Music) // (one song of an album is a song like any other)
		if j.Mode == "audio" && (j.Status == "running" || !merge) {
			todo := archiveTodo(j.paths)
			for _, p := range j.paths {
				if _, ok := todo[p]; ok || !j.kept[p] { // (finished before: its cover and tags are done, unless ТЯГА was closed in between)
					covers = append(covers, p)
				}
			}
			for p, s := range todo {
				if _, ok := songs[p]; !ok {
					set(&songs, p, s)
				}
			}
			for _, t := range j.tracks {
				if !j.kept[t.Filepath] {
					covers = append(covers, t.Filepath)
				}
			}
		}
		mu.Unlock()
		seen := map[string]bool{}
		covers = slices.DeleteFunc(covers, func(p string) bool { dup := seen[p]; seen[p] = true; return dup })
		var found []song
		for _, p := range covers {
			if s, ok := songs[p]; ok && s.Title != "" {
				found = append(found, s)
			}
		}
		// The album they really come from, when it's not the channel's (album.go): its artist,
		// its names for the songs and its cover.
		alb := albumFor(found)
		if alb != nil {
			mu.Lock()
			j.addLog("[album] " + alb.Artist + " - " + alb.Title)
			j.Channel = alb.Artist // the row says whose music it is, not the fan's channel that uploaded it
			mu.Unlock()
		}
		now := map[string]song{} // by the path yt-dlp gave: the song as it is after this
		for _, p := range covers {
			s, ok := songs[p]
			if !ok || s.Title == "" {
				s = song{Filepath: p}
			}
			var art []byte
			switch {
			case s.Title == "":
			case alb != nil:
				title := s.Title
				if t, ok := alb.track(s.Title); ok {
					title = t
				}
				s = retitle(work, s, alb.Artist, title, alb.Title, !cut && !merge) // (a piece to be glued keeps its name: it's found by it when it goes on)
				art = alb.Cover()
			case byChannel(s) && s.Album == "" && songArtist(s.Title, s.Duration, s.Artist) != "":
				s = retitle(work, s, songArtist(s.Title, s.Duration, s.Artist), s.Title, "", !cut && !merge)
			case soundtrackArtist(s) != "":
				s = retitle(work, s, soundtrackArtist(s), s.Title, "", false)
			}
			now[p] = s
			if s.found {
				continue
			}
			if art == nil {
				art = albumArt(s.Artist, s.Title, s.Album)
			}
			if fixCover(work, s.Filepath, art) {
				mu.Lock()
				j.addLog("[cover] The real album cover for " + s.Title)
				mu.Unlock()
			}
		}
		// Lyrics (lyrics.go), a few songs at a time: a playlist's 90 songs one by one took half a
		// minute. Not for "one file" (one file, many songs) or a cut piece (the times are off).
		if !merge && !cut {
			var wg sync.WaitGroup
			var put atomic.Int32
			slots := make(chan struct{}, 4)
			for _, s := range now {
				if s.Title == "" || s.found {
					continue
				}
				wg.Add(1)
				slots <- struct{}{}
				go func(s song) {
					defer func() { <-slots; wg.Done() }()
					l := findLyrics(s.Artist, s.Title, s.Album, s.Duration)
					if l == nil {
						return
					}
					sec := s.Duration
					if info, err := probe(ffprobePath(), s.Filepath); err == nil {
						sec = info.duration
					}
					if putLyrics(work, s.Filepath, l, sec) {
						put.Add(1)
					}
				}(s)
			}
			wg.Wait()
			if n := put.Load(); n > 0 {
				mu.Lock()
				j.addLog(fmt.Sprintf("[lyrics] Lyrics for %d of %d", n, len(now)))
				mu.Unlock()
			}
		}
		// Renamed and retitled: the page's file names, and the pieces "one file" glues (its
		// artist and chapter names come from them).
		mu.Lock()
		var done []string
		for p, s := range now {
			done = append(done, s.Filepath)
			if s.Filepath == p {
				continue
			}
			if s.found { // there under this name already, the same recording: this one is gone
				set(&j.kept, s.Filepath, true)
			} else if id, mine := j.mine[p]; mine {
				set(&j.mine, s.Filepath, id)
			}
			delete(j.mine, p)
			j.isWhole(s.Filepath, j.whole[p])
		}
		for i, p := range j.paths {
			if s, ok := now[p]; ok && s.Filepath != p {
				j.paths[i] = s.Filepath
				if i < len(j.Files) {
					j.Files[i] = filepath.Base(s.Filepath)
				}
			}
		}
		for i, t := range j.tracks {
			if s, ok := now[t.Filepath]; ok && s.Title != "" {
				j.tracks[i].Filepath, j.tracks[i].Title, j.tracks[i].Artist = s.Filepath, s.Title, s.Artist
			}
		}
		mu.Unlock()
		archiveDone(done)

		// Tag the split tracks while the download still counts as active.
		for _, s := range splits {
			j.giveTracks(s)
		}
		mu.Lock()
		if j.List && len(splits) > 0 { // what had no chapters came out first: back into the playlist's order
			slices.Sort(j.paths)
			for i, p := range j.paths {
				j.Files[i] = filepath.Base(p)
			}
		}
		mu.Unlock()

		// "One file": glue the downloaded pieces together. If some videos of the playlist
		// failed (deleted, private), the rest is still glued, and the error stays as a note.
		mu.Lock()
		tracks := j.tracks
		j.tracks = nil
		doMerge := j.Status == "running" && len(tracks) > 0
		if doMerge {
			if j.ListTitle != "" {
				j.Title = j.ListTitle // the last video's until now
			}
			j.Speed, j.ETA, j.Size = "", "", ""
			j.addLog("[merge] Gluing the pieces")
		}
		mu.Unlock()
		if doMerge {
			out, mergeErr := mergePlaylist(j, tracks)
			var apart error
			if mergeErr != nil && mergeErr != errCancelled {
				apart = j.giveApart(tracks)
			}
			mu.Lock()
			switch {
			case mergeErr == errCancelled:
			case mergeErr != nil:
				j.Status = "error"
				j.Error, j.ErrorRaw = explain(mergeErr.Error()), mergeErr.Error()
				if apart != nil { // the files aren't there either
					j.Error, j.ErrorRaw = j.why(osError(apart)), osError(apart)
				} else if j.Error == saidUnknown {
					j.Error = saidNotOne
				}
			default:
				j.finished(out)
				if j.ListTitle == "" {
					j.Title = strings.TrimSuffix(filepath.Base(out), filepath.Ext(out))
				}
				j.isWhole(out, slices.ContainsFunc(tracks, func(t track) bool { return j.whole[t.Filepath] }))
			}
			mu.Unlock()
		}

		mu.Lock()
		problem := ""
		if j.Status == "running" {
			problem = j.verdict(err, silent)
		}
		// The cover that's really inside the finished file, for the page to show.
		var last, title string
		n := len(j.paths)
		if n > 0 && problem == "" && j.Status == "running" {
			last, title = j.paths[n-1], j.Title
		}
		files := slices.Clone(j.paths)
		work, ext := j.work, j.ext()
		mu.Unlock()
		bytes := sizeOf(files)
		pic := coverOf(last)
		var tags *fileTag
		if last != "" && n == 1 { // one file: the pencil can edit its title and author (edit.go)
			tags = fileTags(last, title)
		}
		left := false // is there something unfinished to go on from
		if work != "" {
			left, _ = tidyWork(work, ext) // (what couldn't be tidied up now is again before the next run)
		}

		mu.Lock()
		runFile := j.archive
		j.archive = ""
		if pic != nil {
			j.cover, j.Cover = pic, j.Cover+1
		}
		j.Tags, j.Bytes = tags, bytes
		if !left || j.spoilt {
			j.dropWork()
		}
		if j.Status == "running" { // if the download was stopped, the status is already "cancelled"
			switch {
			case problem == "":
				if j.List && j.ListTitle != "" && len(j.paths) > 1 {
					j.Title = j.ListTitle // a finished playlist is the playlist, not its last video
				}
				if slices.ContainsFunc(j.paths, func(p string) bool { return j.whole[p] }) {
					j.Note = saidWhole
				}
				j.Status, j.Again = "done", 0
				j.Already = !slices.ContainsFunc(j.paths, func(p string) bool { _, made := j.mine[p]; return made })
			case j.spoilt && j.resumed: // once more, from the beginning (in a working folder: an older ТЯГА's row had none)
				j.fresh()
				j.Status, j.inPlace = "queued", false
			case problem == saidRefused && j.tryAgain():
			case j.mend(problem): // the tools' doing: once more with them put right (tools.go)
			case problem == saidRefused:
				j.Status, j.Error, j.Again = "error", saidGaveUp, 0
			default:
				j.Status, j.Error, j.Again = "error", problem, 0
			}
		}
		if j.off || j.Status == "done" && j.Error == "" { // nobody will go on from it
			j.dropWork()
		}
		delete(ended, procs[j])
		delete(procs, j)
		if j.pending { // Retry came in the meantime
			requeue(j)
		}
		mu.Unlock()
		if runFile != "" {
			os.Remove(runFile)
		}
		pump()
		deleteDropped()
	}()
}

// made: does this run have anything to show, given out already or still in the working folder? Call
// with mu held.
func (j *Job) made() bool { return len(j.paths)+len(j.tracks)+len(j.splits) > 0 || j.held != "" }

// fails: the download can't even start. (pump goes on to the next one.) Call with mu held.
func (j *Job) fails(said, raw string) {
	j.Status, j.Error, j.ErrorRaw, j.Again = "error", said, raw, 0
}

// launch starts yt-dlp for a download and reads what it prints, line by line. The function it
// returns waits until yt-dlp has ended. Call with mu held (and wait without it).
func launch(j *Job) (wait func() error, err error) {
	exe, over := useYtdlp()
	j.ran = toolsNow()
	cmd := exec.Command(exe, append(cacheArgs(), buildArgs(j)...)...)
	cmd.Env = toolEnv()
	if j.ytFolder() == "." {
		cmd.Dir = j.work
	}
	hideWindow(cmd)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		over()
		return nil, err
	}
	delete(ended, procs[j])
	procs[j] = cmd

	var wg sync.WaitGroup
	for _, r := range []io.Reader{stdout, stderr} {
		wg.Add(1)
		go func(r io.Reader) {
			defer wg.Done()
			eachLine(r, func(line string) {
				line = j.deliver(line)
				mu.Lock()
				onLine(j, line)
				mu.Unlock()
			})
		}(r)
	}
	return func() error {
		wg.Wait()
		err := cmd.Wait()
		over()
		mu.Lock()
		ended[cmd] = true
		mu.Unlock()
		return err
	}, nil
}

// verdict: how a run ended that nobody stopped. "" = done, else why it isn't. err is how yt-dlp
// exited; silent: SponsorBlock didn't answer, which yt-dlp calls an error although the file is there.
//
// A playlist that got some of its videos is done, with a note in Error and Retry for the rest: the
// files are there. And without a file nothing is done, however well yt-dlp thinks it went: it ends
// with "all well" after a live stream it left out, YouTube's home page or an empty playlist. Call
// with mu held.
func (j *Job) verdict(err error, silent bool) string {
	made := len(j.paths) > 0
	switch {
	case j.Error != "" && made && j.List:
		j.Error = j.leftOut()
	case j.Error != "" && (err != nil || !made):
		if j.List && aboutOne(j.Error) && !asksSignIn(j.Error) {
			return j.leftOut() // each of its videos was tried
		}
		return j.Error
	case err != nil && !(made && silent):
		if j.ErrorRaw = j.fell; j.fell == "" {
			j.ErrorRaw = "yt-dlp: " + err.Error()
		}
		return j.why(j.ErrorRaw)
	case made:
	case j.live:
		return saidLive
	default:
		return saidNothing
	}
	return ""
}

// refusedWaits: YouTube refuses a download now and then (HTTP 403), and lets it through a moment
// later. So ТЯГА asks again by itself, this long after each refusal, and goes on from what it has.
// Not after "too many requests" (429): asking again makes that worse.
var refusedWaits = []time.Duration{3 * time.Second, 10 * time.Second}

// tryAgain puts a download that YouTube refused back into the queue, for a moment later. False if
// that was the last attempt. (A playlist that did get some videos is done: verdict.) Call with mu
// held, at the end of its run.
func (j *Job) tryAgain() bool {
	refused := max(j.Again, 1) // which attempt that was
	if refused > len(refusedWaits) {
		return false
	}
	wait := refusedWaits[refused-1]
	if os.Getenv("FAKE_YTDLP") != "" { // the test stand
		wait /= 10
	}
	j.fresh()
	j.Status, j.Again, j.notUntil = "queued", refused+1, time.Now().Add(wait)
	time.AfterFunc(wait, pump)
	return true
}

// sizeOf: how big the files are together.
func sizeOf(paths []string) (n int64) {
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil {
			n += st.Size()
		}
	}
	return n
}

// aboutOne: is it a reason why one video can't be downloaded, which says nothing about the next one
// of a playlist?
func aboutOne(said string) bool {
	return slices.Contains([]string{saidPrivate, saidGone, saidMembers, saidPremium, saidPaid, saidLocked, saidAdults, saidCountry, saidUpcoming}, said)
}

// leftOut: how many videos a playlist goes without, and why. Of several reasons only what stopped
// the rest is said (the disk is full): what's wrong with each of them isn't true of the others.
func (j *Job) leftOut() string {
	s := skippedText(j.Mode, j.whys)
	if slices.ContainsFunc(j.whys, func(w string) bool { return w != j.whys[0] }) && !aboutOne(j.Error) {
		s += " " + j.Error
	}
	return s
}

// skippedText: what a playlist's row says about the videos it doesn't have: how many, and why if
// it's the same for all of them.
func skippedText(mode string, whys []string) string {
	what := "video"
	if mode == "audio" {
		what = "track"
	}
	text := "1 " + what + " was skipped"
	if n := len(whys); n > 1 {
		text = strconv.Itoa(n) + " " + what + "s were skipped"
	}
	why := whys[0]
	if slices.ContainsFunc(whys, func(w string) bool { return w != why }) {
		return text + "."
	}
	switch why { // these are about "this video"
	case saidPrivate:
		return text + ": private."
	case saidGone:
		return text + ": removed or not available."
	case saidMembers:
		return text + ": only for the channel's members."
	case saidCountry:
		return text + ": not available in your country."
	case saidUpcoming:
		return text + ": not out yet."
	case saidPremium:
		return text + ": only for YouTube Music Premium."
	case saidPaid:
		return text + ": paid."
	case saidLocked:
		return text + ": protected."
	case saidUnknown:
		return text + ". Copy the error to see the details."
	}
	return text + ". " + why
}

// jobCover returns the cover of a finished download, if it has one.
func jobCover(id int) []byte {
	mu.Lock()
	defer mu.Unlock()
	for _, j := range jobs {
		if j.ID == id {
			return j.cover
		}
	}
	return nil
}

// cancelJob stops a running download, or takes a waiting one out of the queue. A stopped one keeps
// what it has (its working folder) for as long as the row is there: Retry goes on from it.
func cancelJob(id int) {
	mu.Lock()
	for _, j := range jobs {
		if j.ID == id && (j.Status == "queued" || j.Status == "running") {
			// One that's only waiting has nothing to go on from, unless it had started before.
			j.Stopped = j.Status == "running" || j.pending || j.work != ""
			j.Status, j.byHand, j.pending, j.Again = "cancelled", true, false, 0
			j.Progress = math.Min(j.Progress, 99) // (stopped at the last step: "100%, not finished" makes no sense)
			stopRun(procs[j])                     // yt-dlp together with the ffmpeg it started
		}
	}
	mu.Unlock()
	pump() // its place is free: without a run (getReady) nothing else calls it
}

// ended: the runs in procs that have been waited for. A download stays in procs while its
// covers, album and lyrics are looked up (tens of seconds), and by then its process id may
// belong to another program (Windows hands them out again quickly): × and Quit must not kill
// by it. Guarded by mu.
var ended = map[*exec.Cmd]bool{}

// stopRun stops a run of procs with what it started, unless it has already ended. Call with mu held.
func stopRun(cmd *exec.Cmd) {
	if cmd != nil && !ended[cmd] {
		killTree(cmd)
	}
}

// retryJob puts a failed or stopped download (or a playlist with skipped videos) back into the
// queue. What's finished is skipped, what isn't goes on from where it was.
func retryJob(id int) {
	var gone []string // of its files, when some are
	mu.Lock()
	for _, j := range jobs {
		if j.ID == id && j.Gone {
			gone = slices.Clone(j.paths)
		}
	}
	mu.Unlock()
	gone = slices.DeleteFunc(gone, fileExists) // (not with mu held: the drive may be asleep)
	mu.Lock()
	for _, j := range jobs {
		// Done with skipped videos counts too: Retry fetches only what's missing. So does a file that
		// was deleted since.
		again := j.Status == "error" || j.Status == "cancelled" || (j.Status == "done" && (j.Error != "" || j.Gone))
		// j.editing: the pencil is rewriting its file; Retry would take the file from under it.
		if j.ID != id || !again || j.editing {
			continue
		}
		if procs[j] != nil { // stopped a moment ago: its run is still ending, the row waits for that
			joinGo(j)
			j.Status, j.pending, j.Stopped, j.byHand = "queued", true, false, false
			continue
		}
		if j.Gone { // of an album split into tracks the archive has the folder, which may be there still
			archiveForget(gone)
		}
		requeue(j)
	}
	mu.Unlock()
	pump()
}

// retrySignIn: once someone has signed in to YouTube, what YouTube wanted that for goes again by
// itself. Once: if signing in didn't help, the row fails again and stays so.
func retrySignIn() {
	mu.Lock()
	for _, j := range jobs {
		if j.Status == "error" && asksSignIn(j.Error) {
			requeue(j)
		}
	}
	mu.Unlock()
	pump()
}

// requeue puts a download back into the queue because someone asked for it: everything is tried
// anew, SponsorBlock and the attempts after a refusal too. Call with mu held.
func requeue(j *Job) {
	joinGo(j)
	j.fresh()
	j.Status, j.Note = "queued", linkNote(j.mix)
	j.Again, j.notUntil, j.uncut = 0, time.Time{}, false
	j.mended = false
	j.pending, j.byHand = false, false
	j.found = false // the playlist may have changed since: its videos are found again
	j.mark = ""     // a newer yt-dlp that its last run still waits for isn't this one's trouble (renew)
}

// fresh clears what the last run left in the row, before the next one. Call with mu held.
func (j *Job) fresh() {
	// Going on from where it was, the row starts there too; else from the beginning (a fragment always does).
	if j.Status == "done" || j.work == "" && !j.List || j.fragment() {
		j.Progress = 0
	}
	j.Error, j.ErrorRaw, j.Now, j.fell, j.Log = "", "", "", "", nil
	j.Speed, j.ETA, j.Size, j.Wait, j.Left = "", "", "", 0, 0
	j.cover = nil // Cover (the counter) stays: the page asks for a new picture by it; so does Thumb: it's the same video
	j.Files, j.paths, j.tracks, j.splits, j.Tags, j.Bytes = []string{}, nil, nil, nil, nil, 0
	j.ids, j.kept, j.archived, j.there, j.songs, j.moved, j.held = nil, nil, nil, nil, nil, nil, ""
	j.Pos, j.Of, j.part, j.lastB, j.avgV = 0, 0, 0, 0, 0
	j.itemAt, j.spent, j.timed = time.Time{}, 0, 0
	j.whys, j.counted, j.live = nil, false, false
	j.spoilt = false
	j.Already, j.Stopped, j.Gone = false, false, false
}

// What the last clear took off the list, for Undo. It's kept until the next clear or for undoFor,
// and with it what those downloads left unfinished; then they're gone for good (forget).
var (
	cleared []*Job
	clearNo int                // counts the clears and the undos: a clear's timer ends only that clear
	undoFor = 15 * time.Second // the page offers it for less: UNDO_MS in page.js
)

// clearFinished takes everything that is no longer downloading or waiting off the list, and says
// how many went.
func clearFinished() int {
	return takeOff(func(j *Job) bool { return j.Status != "queued" && j.Status != "running" })
}

// clearDone takes only the downloads that have their files off the list: a failed or a stopped one
// can still be tried again, and its part of the file goes with its row.
func clearDone() int {
	return takeOff(func(j *Job) bool { return j.Status == "done" })
}

// clearOne takes one row off the list, a waiting one too: it leaves the queue. Not one that's
// downloading. Says how many went: 1, or 0.
func clearOne(id int) int {
	return takeOff(func(j *Job) bool { return j.ID == id && j.Status != "running" })
}

func takeOff(which func(*Job) bool) int {
	mu.Lock()
	var kept, off []*Job
	for _, j := range jobs {
		if which(j) {
			off = append(off, j)
		} else {
			kept = append(kept, j)
		}
	}
	if len(off) == 0 { // a second click with nothing left to clear keeps the first for Undo
		mu.Unlock()
		return 0
	}
	forget(cleared)
	jobs, cleared = kept, off
	clearNo++
	no := clearNo
	mu.Unlock()
	time.AfterFunc(undoFor, func() {
		mu.Lock()
		if no == clearNo {
			forget(cleared)
			cleared = nil
		}
		mu.Unlock()
		deleteDropped()
	})
	go deleteDropped()
	return len(off)
}

// forget: these rows won't come back, and what they left unfinished goes (deleteDropped). One
// whose run is still ending has it deleted at its end (start). Call with mu held.
func forget(rows []*Job) {
	for _, j := range rows {
		j.off = true
		if procs[j] == nil {
			j.dropWork()
		}
	}
}

// unclear puts back what the last clear took off, each in its old place (the list is in the
// order the links were added, which is the order of the ids). What was waiting waits again.
func unclear() {
	mu.Lock()
	for _, j := range cleared {
		if j.Status == "queued" {
			joinGo(j)
		}
		jobs = append(jobs, j)
	}
	cleared = nil
	clearNo++
	sort.SliceStable(jobs, func(a, b int) bool { return jobs[a].ID < jobs[b].ID })
	mu.Unlock()
	pump()
}

// finishedFiles lists every file the finished downloads made that's still there, oldest first.
func finishedFiles() []string {
	mu.Lock()
	var out []string
	for _, j := range jobs {
		if j.Status == "done" {
			out = append(out, j.paths...)
		}
	}
	mu.Unlock() // (the drive may be asleep)
	return slices.DeleteFunc(out, func(p string) bool { return !fileExists(p) })
}

// rowFiles: where a row's n-th file is, or all of them (n = -1): only files this program downloaded
// itself. ok is false when one isn't there any more, moved or deleted by hand; a finished row says so
// then (Gone), until its file is found again or it's downloaded again.
func rowFiles(id, n int) (paths []string, ok bool) {
	mu.Lock()
	var j *Job
	for _, x := range jobs {
		if x.ID == id {
			j = x
		}
	}
	if j != nil && n == -1 {
		paths = slices.Clone(j.paths)
	} else if j != nil && n >= 0 && n < len(j.paths) {
		paths = []string{j.paths[n]}
	}
	mu.Unlock()
	if len(paths) == 0 {
		return nil, false
	}
	ok = allThere(paths)
	mu.Lock()
	if j.Status == "done" {
		j.Gone = !ok
	}
	mu.Unlock()
	return paths, ok
}
