package main

// What comes of a video's chapters: an album that's one long video, split into its tracks
// (Options.Split), and a fragment that is exactly one of the chapters, which is that song then and
// not "Album [4m20s-10m43s]". Both get their names and tags in the working folder and are moved out
// of it as they are to stay (place.go).
//
// The chapters' titles are whatever the uploader typed in the description, so they never go through
// yt-dlp's name templates: a "%(id)s" in one would be filled in.

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// chapter is the one a fragment was found to be. It's kept in queue.json too: after a restart nobody
// has looked the video up.
type chapter struct {
	Title string `json:"title"` // as the video has it, with its number
	Video string `json:"video"` // the video's own title
	Music bool   `json:"music,omitempty"`
}

// findChapter: is the fragment one of the video's chapters? By what the look found (inspect.go), when
// the row is added or, if it was still looking then, when the row starts. The times are whole
// seconds, the chapters' needn't be, so a second's difference doesn't count. Call with mu held.
func (j *Job) findChapter() {
	if j.chapter != nil || !j.cuts() || j.inPlace {
		return
	}
	factsMu.Lock()
	f := factsCache[j.URL]
	factsMu.Unlock()
	start, end, _ := cutRange(j.From, j.To)
	if end < 0 {
		end = f.Duration
	}
	near := func(a, b float64) bool { return a-b <= 1 && b-a <= 1 }
	for _, p := range f.Parts {
		if near(p.Start, start) && near(p.End, end) && strings.TrimSpace(p.Title) != "" {
			j.chapter = &chapter{Title: strings.TrimSpace(p.Title), Video: f.Title, Music: f.Music && j.Mode == "audio"}
			j.Title = j.chapter.name()
			return
		}
	}
}

// name is the row's title and the file's: the song's, or the video's and the chapter's together.
func (c *chapter) name() string {
	if c.Music {
		return trackTitle(c.Title)
	}
	return c.Video + " - " + c.Title
}

// giveChapter names and tags the fragment that's a chapter and moves it out of the working folder. A
// song is by the video's artist and from the album the video is.
func (j *Job) giveChapter() {
	mu.Lock()
	from, c, video := j.held, j.chapter, j.Mode == "video"
	s := j.songs[from]
	j.held = ""
	mu.Unlock()
	if from == "" {
		return
	}
	s.Filepath = from
	tags := map[string]string{"title": c.name()}
	name := c.name()
	if c.Music {
		if info, err := probe(ffprobePath(), from); err == nil {
			s.Duration = info.duration // (yt-dlp gives the whole video's)
		}
		album := s.Album
		if album == "" {
			album = s.Title
			if byChannel(s) {
				if who := songArtist(name, s.Duration, s.Artist); who != "" { // as for any song (start)
					s.Artist = who
				}
			}
		}
		s.Album = album
		tags["artist"], tags["album"], tags["album_artist"] = s.Artist, album, s.Artist
		if s.Artist != "" {
			name = s.Artist + " - " + name
		}
	}
	s.Title = c.name()
	retagFile(filepath.Dir(from), from, tags, video)
	mu.Lock()
	if _, ok := j.songs[from]; ok {
		j.songs[from] = s
	}
	mu.Unlock()
	j.handOut(from, fileSafe(wide.Replace(name))+filepath.Ext(from))
}

// handOut is place for a file that stayed in the working folder until the end of the run. What goes
// wrong is said on the row as if yt-dlp had said it.
func (j *Job) handOut(from, want string) {
	to, err := j.place(from, want)
	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		onLine(j, "ERROR: "+osError(err))
		return
	}
	j.finished(to)
}

// wide: what a file name can't have in it, written the way yt-dlp does it in the names next to these.
var wide = strings.NewReplacer(`"`, "＂", "*", "＊", ":", "：", "<", "＜", ">", "＞", "?", "？", "|", "｜", "/", "⧸", `\`, "⧹")

var chapterNumRe = regexp.MustCompile(`^\s*\d{1,3}\s*[.)\-–—:]\s*`)

// trackTitle: "01. Song", "1) Song" in a chapter's title: the number is the track's place, not its name.
func trackTitle(s string) string {
	if t := strings.TrimSpace(chapterNumRe.ReplaceAllString(s, "")); t != "" {
		return t
	}
	return strings.TrimSpace(s)
}

// giveTracks: an album split into tracks is what was asked for, not the long file. The tracks get
// their names and tags, their folder moves out of the working folder as one, and they're the row's
// files, in order. The long file goes once every chapter's track is there; if one is missing, it
// stays, next to them.
func (j *Job) giveTracks(info splitInfo) {
	mu.Lock()
	long := j.at(info.Filepath)
	for i := range info.Chapters {
		info.Chapters[i].Filepath = j.at(info.Chapters[i].Filepath)
	}
	id, way, whole := j.ids[long], j.wayOf(long), j.whole[long]
	// The folder is called as the long file would be. (Windows drops dots at the end of a folder's name.)
	base := strings.TrimSuffix(long, filepath.Ext(long))
	if in := j.inside(long); in != "" {
		base = filepath.Join(j.dir, strings.TrimSuffix(in, filepath.Ext(in)))
	}
	base = filepath.Join(filepath.Dir(base), cmp.Or(strings.TrimRight(filepath.Base(base), ". "), "_"))
	theirs := j.there[long]
	mu.Unlock()

	tracks := tagTracks(info)
	if len(tracks) == 0 { // none came out: the long file is all there is
		j.handOut(long, "")
		return
	}
	from, all := filepath.Dir(tracks[0]), len(tracks) == len(info.Chapters)
	if p := filepath.Join(from, filepath.Base(long)); !all && os.Rename(long, p) == nil {
		tracks = append(tracks, p)
	}

	// A folder of this name that has these very tracks is this album, downloaded before: it stays, and
	// gets the tracks it lacks.
	var lacks []string
	took := func(to string) { archiveAdd(way, id, to, nil) }
	to, same, err := give(from, base, "", took, func(there string) (bool, string) {
		lacks = nil
		for _, t := range tracks {
			p := filepath.Join(there, filepath.Base(t))
			if !fileExists(p) {
				lacks = append(lacks, t)
			} else if same, _ := compare(t, p, ""); !same {
				return false, ""
			}
		}
		return len(lacks) < len(tracks), ""
	})
	if same {
		for _, t := range lacks {
			if _, e := takeName(t, filepath.Join(to, filepath.Base(t)), nil); e != nil {
				err = e
			}
		}
		if len(lacks) > 0 {
			took(to)
		}
		os.RemoveAll(from)
	}
	if err == nil && all && !theirs {
		os.Remove(long)
	}

	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		onLine(j, "ERROR: "+osError(err))
		return
	}
	for _, t := range tracks {
		p := filepath.Join(to, filepath.Base(t))
		if same && !slices.Contains(lacks, t) {
			set(&j.kept, p, true)
		} else {
			set(&j.mine, p, id)
		}
		j.isWhole(p, whole)
		j.finished(p)
	}
}

// tagTracks puts the tracks split out of one video into a folder of their own, each under its name
// ("03 - Money.mp3") and with its tags: title = the chapter's, album = the album (or the video's
// title), track = "3/12". Artist, year and cover stay from the long file. The audio is not
// re-encoded. Returns the ones that are there, in order.
func tagTracks(info splitInfo) (tracks []string) {
	album := info.Album
	if album == "" {
		album = info.Title
	}
	total := len(info.Chapters)
	digits := max(2, len(strconv.Itoa(total)))
	art := albumArt(info.Artist, "", album) // one cover for the whole album
	made := ""                              // the folder yt-dlp put them in
	for i, ch := range info.Chapters {
		if !fileExists(ch.Filepath) {
			continue
		}
		dir := filepath.Dir(ch.Filepath) + "-named"
		if made == "" {
			made = filepath.Dir(ch.Filepath)
			os.RemoveAll(dir) // left by a run that was killed here
			os.Mkdir(dir, 0o755)
		}
		title, ext := trackTitle(ch.Title), filepath.Ext(ch.Filepath)
		name := fmt.Sprintf("%0*d", digits, i+1)
		if fileSafe(title) != "" { // (not just dots)
			name = fileSafe(name + " - " + wide.Replace(title))
		}
		to := filepath.Join(dir, name+ext)
		// Only audio and cover (the cover is a "video" stream). After splitting, M4A also keeps
		// a chapter data stream that ffmpeg can't copy, so it's left out.
		args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", ch.Filepath, "-map", "0:a", "-map", "0:v?", "-c", "copy",
			"-metadata", fmt.Sprintf("track=%d/%d", i+1, total), "-metadata", "album=" + album}
		if title != "" {
			args = append(args, "-metadata", "title="+title)
		}
		if strings.EqualFold(ext, ".mp3") {
			args = append(args, "-id3v2_version", "3") // ID3v2.3 is readable everywhere, Windows included
		}
		cmd := exec.Command(tools.ffmpeg, append(args, to)...)
		hideWindow(cmd)
		if cmd.Run() != nil && move(ch.Filepath, to) != nil { // (a track without its tags is better than none)
			continue
		}
		fixCover(dir, to, art)
		tracks = append(tracks, to)
	}
	if made != "" {
		os.RemoveAll(made)
	}
	return tracks
}
