package main

// The working folder. Everything yt-dlp writes for a download is in a hidden folder of its own
// inside the downloads folder (.tyaga-1a2b; yt-dlp's -P), the only one it's told about, and a
// finished file is moved out of it under a name that's free (place.go). So a download that was
// stopped, failed or was left when ТЯГА closed goes on from what's in there, and nothing half-done
// lies in the person's Music. It's in there and not in tyaga-data so that the finished file only
// changes its name: tyaga-data may be on another disk, or on a small one. Why a folder for each row:
//   - Two uploads of one song are both "Artist - Song". In one folder yt-dlp took the unfinished
//     file of the first for the second's and went on from there: a file that began with one
//     recording and ended with the other, and "done".
//   - Cleaning up deletes a folder ТЯГА made for itself and named itself. It never has to work
//     out which files in the person's folder are unfinished ones.
//
// It goes as soon as the file is finished, and with its row otherwise: taken off the list for good
// (forget in jobs.go), or at Quit when the row doesn't come back at the next start (stopAll). What
// ТЯГА didn't get to (a crash, the power went) is written down in queue.json (doomed), for the
// next start.

import (
	"cmp"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// workRe: a working folder's name. Short: Windows takes no more than 260 characters for a path,
// and yt-dlp's names in there are up to 210 long.
var workRe = regexp.MustCompile(`^\.tyaga-[0-9a-f]{4}$`)

// isWork: could this be a working folder? By its name only, without asking the disk, which may be
// a network drive that takes half a minute to say it's gone.
func isWork(p string) bool { return filepath.IsAbs(p) && workRe.MatchString(filepath.Base(p)) }

// workThere: is it one, and a real folder? Nothing is deleted anywhere else, whatever queue.json
// says: not under another name, not a file, not through a link to some other folder.
//
// An error means that there's no telling now. A USB stick that was pulled out or a network share
// that dropped takes the folder it was in along and brings both back later; a working folder is
// gone only when the folder around it is there without it.
func workThere(p string) (bool, error) {
	if !isWork(p) {
		return false, nil
	}
	st, err := os.Lstat(p)
	switch {
	case err == nil:
		return st.IsDir(), nil
	case os.IsNotExist(err) && dirExists(filepath.Dir(p)):
		return false, nil
	}
	return false, err
}

// oddRe: what yt-dlp turns into something else in the name of a folder it's given: a character
// Windows doesn't allow (--windows-filenames makes a "#" of it), and "$HOME".
var oddRe = regexp.MustCompile(`[<>:"|\\?*$]|[\s\pZ.](/|$)`)

// ytFolder is the folder yt-dlp works in, as its command line says it. On Linux a folder can be
// called "Music: best", and yt-dlp would make "Music# best" next to it: there it's started in its
// working folder (launch) and told ".". Call with mu held.
func (j *Job) ytFolder() string {
	switch {
	case j.work == "":
		return j.folder() // (inPlace)
	case runtime.GOOS != "windows" && oddRe.MatchString(j.work):
		return "."
	}
	return j.work
}

// makeDir makes a folder that downloads go to (dirFor) if it isn't there yet: Music on a new computer, Audio
// in the folder that was picked. That one itself isn't made: when it isn't there, its drive isn't plugged in
// or it was renamed, and a new one of its name would be somewhere else. Not with mu held.
func makeDir(dir string) error {
	mu.Lock()
	inPicked := outPicked && filepath.Dir(dir) == filepath.Clean(outDir)
	mu.Unlock()
	if !inPicked {
		return os.MkdirAll(dir, 0o755)
	}
	if err := os.Mkdir(dir, 0o755); err != nil && !dirExists(dir) {
		return err
	}
	return nil
}

// noFolder: why nothing can be put into the downloads folder, in words for the page. A drive that isn't
// plugged in is told by the folder around it: of its place Linux says "permission denied".
func noFolder(dir string, err error) string {
	said := explain(osError(err))
	switch {
	case !dirExists(filepath.Dir(dir)):
		return saidNoFolder
	case said == saidUnknown:
		return saidNoWrite
	}
	return said
}

// newWork makes a working folder in dir and returns its path. leaving: the ones that are being deleted
// (dropped).
func newWork(dir string, leaving map[string]bool) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for range 100 {
		p := filepath.Join(dir, ".tyaga-"+randomToken()[:4])
		if leaving[p] { // on its way out: the new one would go with it
			err = os.ErrExist
			continue
		}
		if err = os.Mkdir(p, 0o755); err == nil {
			hideDataDir(p)
			return p, nil
		}
		if !os.IsExist(err) {
			break
		}
	}
	return "", err
}

var (
	// What yt-dlp goes on from: the file being downloaded, or its pieces, and their notes.
	resumeRe = regexp.MustCompile(`\.(?:part|ytdl|part-Frag\d+)$`)
	// ffmpeg's files on the way (Song.temp.mp4), and the pictures: made and fetched again.
	remakeRe = regexp.MustCompile(`(?i)\.(?:temp|uncut|orig)\.\w+$|\.(?:jpe?g|png|webp|gif|avif)$`)
)

// tidyWork leaves in a working folder only what yt-dlp can go on from, and says whether there is
// anything; if not, the folder is gone. ext is the format being made (".mp3").
//
// Stopped in the middle of converting, half a "Song.mp3" is in there, and yt-dlp takes it for the
// finished song ("has already been downloaded"): a 10-minute song came out 1:24 long. The file it's
// converted from is deleted only afterwards, so an .mp3 with another file of the same name next to
// it isn't whole. An error means such a file is still there, or that the folder can't be looked
// into now (workThere): it can't be used, but there may be something left in it.
func tidyWork(dir, ext string) (left bool, err error) {
	if there, err := workThere(dir); !there {
		return err != nil, err
	}
	var whole []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		switch {
		case e != nil:
			return e
		case d.IsDir():
		case resumeRe.MatchString(p):
			left = true
		case remakeRe.MatchString(p):
			os.Remove(p)
		default:
			whole = append(whole, p)
		}
		return nil
	})
	if err != nil {
		return true, err
	}
	names := map[string]int{}
	for _, p := range whole {
		names[strings.TrimSuffix(p, filepath.Ext(p))]++
	}
	for _, p := range whole {
		if name := strings.TrimSuffix(p, filepath.Ext(p)); names[name] > 1 && strings.EqualFold(filepath.Ext(p), ext) {
			if err := os.Remove(p); err != nil {
				return true, err
			}
			continue
		}
		left = true
	}
	if !left {
		os.RemoveAll(dir)
	}
	return left, nil
}

var (
	dropped  = map[string]bool{} // working folders nobody needs any more that aren't deleted yet; guarded by mu
	deleting sync.Mutex          // one deleteDropped at a time: a folder that's gone isn't on another one's list
)

// deleteDropped deletes them. Not with mu held: gigabytes on a slow disk take a while.
func deleteDropped() {
	deleting.Lock()
	defer deleting.Unlock()
	mu.Lock()
	list := slices.Collect(maps.Keys(dropped))
	mu.Unlock()
	for _, p := range list {
		if err := deleteWork(p); err != nil {
			logf("The unfinished files in %s couldn't be deleted, the next start tries again: %v", p, err)
			continue
		}
		mu.Lock()
		delete(dropped, p)
		mu.Unlock()
	}
}

// deleteWork deletes one working folder with what's in it.
func deleteWork(p string) error {
	var err error
	for range 10 {
		if there, err := workThere(p); !there {
			return err
		}
		if err = os.RemoveAll(p); err == nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond) // Windows: the program that was just stopped may still hold a file
	}
	return err
}

// deleteAtQuit deletes working folders, for no longer than anyone would wait for a program to
// close, and returns the ones that may still be there.
func deleteAtQuit(folders []string) []string {
	left := make(chan []string, 1)
	go func() {
		var still []string
		for _, p := range folders {
			if deleteWork(p) != nil {
				still = append(still, p)
			}
		}
		left <- still
	}()
	select {
	case still := <-left:
		return still
	case <-time.After(3 * time.Second):
		return folders
	}
}

// temp: where a finished file, or a picture for it, is written anew before it takes the old one's place: in
// the row's working folder, so that a crash in the middle of it leaves nothing in Music, and under a
// name tidyWork deletes. An older ТЯГА's row has no working folder (inPlace): then next to the file.
func temp(work, path, ext string) string {
	return filepath.Join(cmp.Or(work, filepath.Dir(path)), "~"+randomToken()[:8]+".temp"+ext)
}

// openWork readies the row's working folder for a run: the one it goes on from, or a new one. When
// neither can be had (the drive isn't there) it says why, and what the row has stays the row's: once
// the drive is back, Retry goes on from it. Not with mu held: it asks the disk (start).
func (j *Job) openWork() error {
	mu.Lock()
	dir, was, ext, inPlace := j.dir, j.work, j.ext(), j.inPlace
	leaving := maps.Clone(dropped)
	j.resumed = inPlace // (from what's in dir, if anything is)
	mu.Unlock()
	if err := makeDir(dir); err != nil {
		return err
	}
	if was != "" {
		if left, err := tidyWork(was, ext); left && err == nil {
			mu.Lock()
			j.resumed = true
			mu.Unlock()
			return nil
		}
	}
	if inPlace {
		return nil
	}
	work, err := newWork(dir, leaving)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	if j.work != "" {
		j.dropWork()
		go deleteDropped()
		if !j.List { // (a playlist still has the videos it finished)
			j.Progress = 0
		}
	}
	j.work = work
	return nil
}

// dropWork gives the row's working folder up; deleteDropped deletes it. Call with mu held.
func (j *Job) dropWork() {
	if j.work != "" {
		dropped[j.work] = true
		j.work = ""
	}
}

// ext is the format of the file this download makes.
func (j *Job) ext() string {
	if j.Mode == "audio" {
		return "." + j.Format
	}
	return ".mp4"
}
