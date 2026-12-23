package main

// Where a finished file goes. yt-dlp never sees the person's folder: everything it makes for a row
// is made in the row's working folder (work.go), and ТЯГА moves each file out of there as soon as
// yt-dlp says it's finished, under a name that's free. yt-dlp's own way (writing straight into the
// folder with --no-overwrites) knows files only by their names: a video at 480p after 1080p was
// "already there", so was another recording of a song called the same, and of two songs with one
// name that finished together one was lost.
//
// A name that's taken:
//   - by the same recording (compare): the file that's there stays and the new copy goes. That's for
//     people whose downloads.json is gone; with it (archive.go) nothing is downloaded a second time;
//   - by the same video in another quality: "Song [480p].mp4";
//   - by anything else: "Song (2).mp3".

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// nameMu: finding a name that's free and taking it is one step that no other download gets in
// between, nor the pencil (renamed) or the real artist's name (retitle): on Windows, and on Linux
// too, a rename silently replaces the file that has the name. Not to be taken with mu held, nor
// mu with it: moving can take a while, and the page asks for the list twice a second.
var nameMu sync.Mutex

// give moves a finished file or folder into dir as name+ext, or under the next name that's free, and
// says where it is now. took is told the name while it can't be anyone else's yet (for the archive). is looks
// at what already has a name: it's the same as what's being moved (then nothing is moved, and to is
// the one that's there), or a tail tells the two apart and goes into the name (" [480p]"). Without
// is only the name counts.
func give(from, dir, name, ext string, took func(to string), is func(there string) (same bool, tail string)) (to string, same bool, err error) {
	for n := 1; ; n++ {
		file := name + ext
		if n > 1 {
			file = fmt.Sprintf("%s (%d)%s", name, n, ext)
		}
		if !filepath.IsLocal(file) { // whoever chose the name: nothing leaves dir
			return "", false, fmt.Errorf("the name points outside its folder: %s", file)
		}
		to = filepath.Join(dir, file)
		if free, err := takeName(from, to, took); free || err != nil {
			return to, false, err
		}
		if is == nil {
			continue
		}
		same, tail := is(to)
		if same {
			return to, true, nil
		}
		if tail != "" && !strings.HasSuffix(name, tail) {
			name, n = name+tail, 0
		}
	}
}

// takeName moves a file or a folder to a name if nothing else has it. (A disk that doesn't tell
// "SONG.mp3" from "Song.mp3" says a file has the name already when only its letters' case changes.)
func takeName(from, to string, took func(to string)) (free bool, err error) {
	nameMu.Lock()
	defer nameMu.Unlock()
	if has, err := os.Lstat(to); err == nil && !sameFile(has, from) {
		return false, nil
	}
	if err := move(from, to); err != nil {
		return false, err
	}
	if took != nil {
		took(to)
	}
	return true, nil
}

// move renames a file or a folder. Windows doesn't let it while another program has it open, as an
// antivirus has every new file for a moment: it's asked again for a second. Another disk it's copied
// to: a row that was stopped goes on from its working folder after the downloads folder was changed.
func move(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	for i := 0; ; i++ {
		err := os.Rename(from, to)
		var no syscall.Errno
		switch {
		case err == nil:
			return nil
		case errors.As(err, &no) && (no == syscall.EXDEV || runtime.GOOS == "windows" && no == 17): // ERROR_NOT_SAME_DEVICE
			return copyOver(from, to)
		case runtime.GOOS != "windows" || i == 10:
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// copyOver is move to another disk, in a hidden folder there until it's whole. There's one copy at a
// time (nameMu is held), so what's in that folder already was left by a crash.
func copyOver(from, to string) error {
	dir := filepath.Join(filepath.Dir(to), ".tyaga-copy")
	os.RemoveAll(dir)
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	hideDataDir(dir)
	tmp := filepath.Join(dir, filepath.Base(to))
	st, err := os.Stat(from)
	if err != nil {
		return err
	}
	if st.IsDir() {
		err = os.CopyFS(tmp, os.DirFS(from))
	} else {
		err = copyInto(from, tmp)
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, to); err != nil {
		return err
	}
	os.RemoveAll(from)
	return nil
}

// copyInto copies one file.
func copyInto(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

// compare says what the file that has a name is to the one that should get it: the same recording,
// or this very video (id) in another quality, which goes into the name then: that of the picture
// really downloaded, called as YouTube and the page call it. What's inside is compared packet for
// packet, the sound and the picture without the cover and the tags, which ТЯГА changes after the
// download. ffmpeg reads both files whole for that, so only when they're alike and as long as each other.
func compare(from, there, id string) (same bool, tail string) {
	ffprobe := ffprobePath()
	if ffprobe == "" {
		return false, ""
	}
	a, err := probe(ffprobe, from)
	if err != nil {
		return false, ""
	}
	b, err := probe(ffprobe, there)
	if err != nil {
		return false, ""
	}
	if a.audio == b.audio && a.video == b.video && math.Abs(a.duration-b.duration) < 0.5 {
		if sum := packets(from); sum != "" && sum == packets(there) {
			return true, ""
		}
	}
	quality := func(p probeInfo) int { return format{Width: p.width, Height: p.height}.class() }
	if q := quality(a); q > 0 && q != quality(b) && id != "" && archiveOwner(there) == id {
		return false, fmt.Sprintf(" [%dp]", q)
	}
	return false, ""
}

// packets sums up what's inside a file: every packet of its picture and its sound. "" if it can't
// be read.
func packets(path string) string {
	cmd := exec.Command(tools.ffmpeg, "-v", "error", "-i", path, "-map", "0:V?", "-map", "0:a?", "-c", "copy", "-f", "streamhash", "-hash", "md5", "-")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// visible: a name that starts with a dot is hidden on Linux, and "...And Justice for All" was
// downloaded and nowhere to be seen. rel is a path inside the downloads folder.
func visible(rel string) string {
	if runtime.GOOS == "windows" {
		return rel
	}
	names := strings.Split(rel, "/")
	for i, n := range names {
		if rest, ok := strings.CutPrefix(n, "..."); ok {
			names[i] = "…" + rest
		} else if strings.HasPrefix(n, ".") {
			names[i] = "_" + n
		}
	}
	return strings.Join(names, "/")
}

// osError is a system error the way yt-dlp says one, with its number: Windows words it in its own
// language, and explain goes by the number.
func osError(err error) string {
	var no syscall.Errno
	if !errors.As(err, &no) {
		return err.Error()
	}
	kind := "Errno"
	if runtime.GOOS == "windows" {
		kind = "WinError"
	}
	return fmt.Sprintf("[%s %d] %v", kind, int(no), err)
}

// deliver: yt-dlp says a file is finished (FILE|), and it's moved out of the working folder; the
// line comes back with the file's new path, for onLine. What isn't what was asked for yet stays in
// there and its line is dropped: a playlist's pieces until they're glued, an album until it's split
// (it says DONE| then), a fragment that gets its chapter's name. start gives those out at the end
// of the run. Not with mu held: comparing two files and moving one take their time.
func (j *Job) deliver(line string) string {
	mu.Lock()
	said, marked := strings.CutPrefix(line, j.mark)
	kind, from, _ := strings.Cut(said, "|")
	waits := j.merges() || j.byChapters() || j.chapter != nil
	if marked && kind == "FILE" && j.chapter != nil {
		j.held = j.at(from)
	}
	mu.Unlock()
	switch {
	case !marked:
		return line
	case kind == "FILE" && waits:
		return ""
	case kind == "FILE":
	case kind == "DONE":
		var info splitInfo
		if json.Unmarshal([]byte(from), &info) != nil || len(info.Chapters) > 0 {
			return line
		}
		from = info.Filepath // there was nothing to split it by: the file as it is
	default:
		return line
	}
	to, err := j.place(from, "")
	if err != nil {
		return "ERROR: " + osError(err)
	}
	return j.mark + "FILE|" + to
}

// place moves a finished file out of the working folder and says where it is now: want, a name in
// the downloads folder, or, without it, the name yt-dlp gave it, in the same folder (a playlist's)
// there. What an older ТЯГА began without a working folder is in its place already.
func (j *Job) place(from, want string) (string, error) {
	mu.Lock()
	from = j.at(from)
	id, way, found := j.ids[from], j.wayOf(from), j.there[from]
	dir := j.dir
	if want == "" {
		want = j.inside(from)
	}
	todo := j.todo(from)
	var before []string
	for p, of := range j.mine {
		if of == id && !j.byChapters() {
			before = append(before, p)
		}
	}
	mu.Unlock()

	to, took := from, func(to string) { archiveAdd(way, id, to, todo) }
	if want != "" {
		var err error
		ext := filepath.Ext(want)
		to, found, err = give(from, dir, strings.TrimSuffix(want, ext), ext, took,
			func(there string) (bool, string) { return compare(from, there, id) })
		if err != nil {
			return "", err
		}
		if found {
			os.Remove(from) // (still open in another program: it goes with the working folder)
		}
	} else if !found {
		took(from)
	}

	// The row made this video before, and that file is gone: it comes from here on, else each Retry
	// would download it again (archiveRun). Of an album split into tracks each one is wanted.
	var gone []string
	for _, p := range before {
		if p != to && !fileExists(p) {
			gone = append(gone, p)
		}
	}

	mu.Lock()
	defer mu.Unlock()
	for _, p := range gone {
		delete(j.mine, p)
	}
	set(&j.moved, from, to)
	if s, ok := j.songs[from]; ok {
		s.Filepath = to
		set(&j.songs, to, s)
	}
	j.isWhole(to, j.whole[from])
	switch {
	case !found:
		set(&j.mine, to, id)
	case to != from:
		set(&j.kept, to, true)
	}
	return to, nil
}

// wayOf: how the archive has this file (archiveWay). One that was to have the sponsors cut out and came
// whole is remembered without that. Call with mu held.
func (j *Job) wayOf(path string) string {
	if j.whole[path] {
		return strings.TrimSuffix(j.way, sponsorsCut)
	}
	return j.way
}

// todo: the song this file is, for the archive: its cover, lyrics and real artist come at the end of the
// run (start). nil for a video. Call with mu held.
func (j *Job) todo(path string) *song {
	s, ok := j.songs[path]
	if !ok {
		return nil
	}
	return &s
}

// isWhole notes whether the file that's at this path now was to have the sponsors cut out and wasn't.
// The one that was there before may have been another. Call with mu held.
func (j *Job) isWhole(path string, whole bool) {
	if whole {
		set(&j.whole, path, true)
	} else {
		delete(j.whole, path)
	}
}

// cameWhole: SponsorBlock didn't answer, and the video came with the ads in it. yt-dlp says so through
// its other pipe, so on a busy computer its file may have been read about first, and is remembered as
// a cut one: that's put right here. Call with mu held.
func (j *Job) cameWhole() {
	for p, id := range j.ids {
		if j.there[p] { // (from an older ТЯГА: nobody knows)
			continue
		}
		to := j.at(p)
		set(&j.whole, p, true)
		set(&j.whole, to, true)
		if _, out := j.mine[to]; out {
			archiveAdd(j.wayOf(p), id, to, j.todo(to))
		}
	}
}

// inside: a file of the working folder by its path in there, as it will be in the downloads folder.
// "" for one that isn't in it. Call with mu held.
func (j *Job) inside(path string) string {
	if j.work == "" {
		return ""
	}
	rel, err := filepath.Rel(j.work, path)
	if err != nil || !filepath.IsLocal(rel) {
		return ""
	}
	return visible(rel)
}

// at: where a file is now that yt-dlp names by where it made it. Call with mu held.
func (j *Job) at(path string) string {
	if j.work != "" && !filepath.IsAbs(path) { // it was started in there (ytFolder)
		path = filepath.Join(j.work, path)
	}
	path = filepath.Clean(path)
	if to, ok := j.moved[path]; ok {
		return to
	}
	return path
}

// allThere: none of these files was moved or deleted since. Not with mu held: the drive may be asleep.
func allThere(paths []string) bool {
	return !slices.ContainsFunc(paths, func(p string) bool { return !fileExists(p) })
}

// set puts a value into a map that may not be there yet.
func set[V any](m *map[string]V, k string, v V) {
	if *m == nil {
		*m = map[string]V{}
	}
	(*m)[k] = v
}
