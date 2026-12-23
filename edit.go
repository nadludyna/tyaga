package main

// The pencil on a finished row: the title and the author as the owner wants them, when
// YouTube's are wrong and the automatic clean-up (audioTags, album.go) didn't get them right.
// They go into the file's tags (nothing is re-encoded) and into its name, by the same rule the
// download named it. Only a download that is one file: a playlist of separate files is one row
// for many files, and the owner sees no use in editing those one by one.

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// fileTag: the author and the title in a finished file's tags, what the pencil edits.
type fileTag struct {
	Artist string `json:"artist"`
	Title  string `json:"title"`
}

// fileTags reads them from the file; a file without a title tag has the row's title. Nil when
// the file can't be read as sound or video: then there is nothing to edit.
func fileTags(path, title string) *fileTag {
	ffprobe := ffprobePath()
	if ffprobe == "" || !isMedia(path) {
		return nil
	}
	cmd := exec.Command(ffprobe, "-v", "error", "-of", "json", "-show_entries", "format_tags=artist,title", path)
	hideWindow(cmd)
	out, err := cmd.Output()
	var r struct {
		Format struct {
			Tags map[string]string `json:"tags"`
		} `json:"format"`
	}
	if err != nil || json.Unmarshal(out, &r) != nil {
		return nil
	}
	t := &fileTag{Title: trackRe.ReplaceAllString(title, "")}
	for k, v := range r.Format.Tags { // "artist" in MP3 and MP4, "ARTIST" in others
		switch strings.ToLower(k) {
		case "artist":
			t.Artist = v
		case "title":
			if v != "" {
				t.Title = v
			}
		}
	}
	return t
}

// oneLine: what was typed, as one line without spaces around it, no longer than a tag is read.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 200 {
		s = strings.TrimSpace(string(r[:200]))
	}
	return s
}

// editJob gives a finished download's file a new title and author. Returns what went wrong, in
// words for the page, or "".
func editJob(id int, title, artist string) string {
	const failed = "Couldn't change the file. If it's open in a player, close it and try again."
	title, artist = oneLine(title), oneLine(artist)
	if title == "" {
		return "Enter a title."
	}
	mu.Lock()
	var j *Job
	for _, x := range jobs {
		if x.ID == id {
			j = x
		}
	}
	if j == nil || j.Status != "done" || len(j.paths) != 1 || j.Tags == nil || j.editing {
		mu.Unlock()
		return failed
	}
	path, was := j.paths[0], *j.Tags
	if title == was.Title && artist == was.Artist {
		mu.Unlock()
		return ""
	}
	_, suffix, _ := j.cut()
	cut := j.cuts() && j.chapter == nil // (one that's a chapter has its name, not its times)
	video, merged := j.Mode == "video", j.merges()
	j.editing = true
	work, leaving := j.work, maps.Clone(dropped)
	mu.Unlock()

	// It's rewritten in a working folder (temp). A finished row has none any more, so it gets one for this:
	// if ТЯГА is closed in the middle, the next start deletes it.
	var err error
	there, _ := workThere(work)
	if !there {
		work, err = newWork(filepath.Dir(path), leaving)
		mu.Lock()
		j.work = work
		mu.Unlock()
	}

	msg, to := "", path
	switch {
	case !fileExists(path):
		msg = saidFileGone
	case err != nil || !retagFile(work, path, map[string]string{"artist": artist, "title": title}, video):
		msg = failed
	default:
		to = renamed(path, title, artist, suffix, cut, video && !merged)
	}

	glued := gluedAt(to)
	defer deleteDropped() // (once mu is let go)
	mu.Lock()
	defer mu.Unlock()
	j.editing = false
	if !there {
		j.dropWork()
	}
	if msg != "" {
		return msg
	}
	if len(j.paths) != 1 || j.paths[0] != path { // changed meanwhile (retryJob leaves an editing row alone)
		return failed
	}
	if s, ok := j.songs[path]; ok {
		delete(j.songs, path)
		s.Filepath, s.Title, s.Artist = to, title, artist
		j.songs[to] = s
	}
	j.paths[0], j.Files[0] = to, filepath.Base(to)
	if j.glued != nil && j.glued.Path == path { // Retry replaces it still
		j.glued = glued
	}
	if id, ok := j.mine[path]; ok {
		delete(j.mine, path)
		j.mine[to] = id
	}
	j.Tags, j.Bytes = &fileTag{Artist: artist, Title: title}, sizeOf(j.paths)
	j.Title, j.Channel = title, artist // the row says whose it is
	if j.List {
		j.ListTitle = title // the row goes by this one
	}
	logf("Edited: %s", filepath.Base(to))
	return ""
}

// renamed gives an edited file the name a download would have given it: "Artist - Song" (a
// video: its title alone), a playlist's file keeps its number, a cut piece its times. Returns where
// the file is now; if it can't be renamed, where it was.
func renamed(path, title, artist, suffix string, cut, titleOnly bool) string {
	dir, base, ext := filepath.Dir(path), filepath.Base(path), filepath.Ext(path)
	name := fileSafe(title)
	if name == "" {
		return path // a title of dots and spaces alone names no file
	}
	if m := listNameRe.FindStringSubmatch(base); m != nil {
		name = m[1] + " - " + name
	} else if artist != "" && !titleOnly {
		name = fileSafe(artist + " - " + title)
	}
	if cut {
		name += suffix
	}
	if name == "" || name+ext == base {
		return path
	}
	// What was typed never takes the file out of its folder (fileSafe has no slashes left in it).
	if filepath.Dir(filepath.Join(dir, name+ext)) != filepath.Clean(dir) {
		return path
	}
	to, _, err := give(path, filepath.Join(dir, name), ext, func(to string) { archiveMoved(path, to) }, nil)
	if err != nil {
		return path
	}
	// The timed lyrics next to it (putLyrics) go with it: players find them by the song's name.
	lrc, lrcTo := strings.TrimSuffix(path, ext)+".lrc", strings.TrimSuffix(to, ext)+".lrc"
	if fileExists(lrc) && !fileExists(lrcTo) {
		os.Rename(lrc, lrcTo)
	}
	return to
}

// sameFile: is the file at path the file a is?
func sameFile(a os.FileInfo, path string) bool {
	b, err := os.Stat(path)
	return err == nil && os.SameFile(a, b)
}
