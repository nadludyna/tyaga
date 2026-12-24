package main

// The archive of what ТЯГА downloaded (downloads.json in tyaga-data): each finished file with
// the video it came from (yt-dlp's archive id, "youtube <id>") and the way it was asked for.
// The same video asked for again the same way into the same folder isn't downloaded again,
// even when its file was renamed after the download (the real album, the real artist, the
// pencil). Only files that are still there count: a file deleted or moved away is downloaded
// again. A file goes in at the moment it gets its place in the folder (place.go), and only one that
// ТЯГА made: what it merely found there may be anything. A song's cover, lyrics and real artist are seen
// to at the end of its run, and until then its entry says so: after a Quit or a crash in the middle of a
// playlist they're seen to by the run that leaves it out as downloaded.

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// archived: one file in the archive, or the folder of an album split into tracks. Key:
// "<archive id>|<archiveWay>".
type archived struct {
	Key  string `json:"key"`
	Path string `json:"path"`
	Song *song  `json:"song,omitempty"` // its cover, lyrics and real artist are still to be seen to: what yt-dlp said of it
}

var (
	archMu     sync.Mutex
	arch       []archived // oldest first
	archLoaded bool
	archDirGo  sync.Once
)

// archMax: how many files it remembers; the oldest are forgotten first.
const archMax = 5000

func archiveFile() string { return filepath.Join(dataDir, "downloads.json") }

// archiveWay: what makes two downloads of a video the same file: the folder, a single video or
// which playlist (a playlist's copy is numbered in its own folder), and what's made of it. "" for a
// cut piece, which isn't archived. A playlist as one file has the way of the same playlist's
// separate files: that's what its pieces are, and the ones downloaded before needn't be again.
func (j *Job) archiveWay() string {
	if j.cuts() {
		return ""
	}
	scope := "one"
	if j.List {
		scope = "list " + j.URL
	}
	return filepath.Clean(j.dir) + "|" + scope + "|" + j.kind()
}

// kind: what's made of the video. (Edit is what "for video editors" was, false now for every download.)
func (j *Job) kind() string {
	kind := "audio " + j.Format
	if j.Mode == "video" {
		kind = fmt.Sprintf("video %d %t", j.Quality, j.Edit)
	}
	if j.byChapters() {
		kind += " split"
	}
	if j.cutsAds() {
		kind += sponsorsCut
	}
	return kind
}

// sponsorsCut ends the way of a download with the sponsors cut out. When SponsorBlock doesn't
// answer the file comes whole, and is remembered without it (wayOf): asked for again with
// the sponsors cut out, it isn't taken for a cut one.
const sponsorsCut = " sb"

// archiveWays: the ways that count as downloaded already. Where there is nothing to cut out, a file is the
// same with it cut: it was made when that wasn't known, by a row resumed after a restart for one. Call with
// mu held.
func (j *Job) archiveWays() []string {
	way := j.archiveWay()
	if way == "" {
		return nil
	}
	if j.Sponsors && !j.cutsAds() {
		return []string{way + sponsorsCut, way}
	}
	return []string{way}
}

// loadArchive reads downloads.json once. Call with archMu held.
func loadArchive() {
	if archLoaded {
		return
	}
	archLoaded = true
	if b, err := os.ReadFile(archiveFile()); err == nil {
		json.Unmarshal(b, &arch)
	}
}

// saveArchive writes it in one step (a file of its own, then renamed). Call with archMu held.
func saveArchive() {
	b, err := json.MarshalIndent(arch, "", " ")
	if err != nil {
		return
	}
	tmp := archiveFile() + ".new"
	if os.WriteFile(tmp, b, 0o600) != nil || os.Rename(tmp, archiveFile()) != nil {
		os.Remove(tmp)
	}
}

// archiveRun writes the archive file for one run, as yt-dlp's --download-archive reads it: the
// videos already downloaded in one of these ways (archiveWays) whose files are still there, and what the
// row itself finished before (mine: file → video), whatever the archive says: SponsorBlock may have been
// silent then, or it's a cut piece. A video with one of the row's own files gone is downloaded again.
// Returns the file's path ("" when there's nothing to skip) and the videos' files by their ids (yt-dlp
// names the ones it skips by id).
func archiveRun(ways []string, mine map[string]string) (string, map[string][]string) {
	files := map[string][]string{} // by archive id
	if len(ways) > 0 {
		archMu.Lock()
		loadArchive()
		all := slices.Clone(arch)
		archMu.Unlock()
		for _, a := range all {
			if id, w, ok := strings.Cut(a.Key, "|"); ok && slices.Contains(ways, w) {
				if there := filesAt(a.Path); len(there) > 0 {
					files[id] = there
				}
			}
		}
	}
	own := map[string][]string{}
	for _, p := range slices.Sorted(maps.Keys(mine)) {
		own[mine[p]] = append(own[mine[p]], p)
	}
	for id, paths := range own {
		if files[id] = paths; !allThere(paths) {
			delete(files, id)
		}
	}
	delete(files, "") // (a glued file has no video of its own)

	byID := map[string][]string{}
	for id, paths := range files {
		_, bare, _ := strings.Cut(id, " ")
		byID[bare] = paths
	}
	return archiveMore("", slices.Sorted(maps.Keys(files))), byID
}

// filesAt: what's still there of an entry of the archive: its file, or the tracks in its folder.
func filesAt(path string) []string {
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if !st.IsDir() {
		return []string{path}
	}
	var tracks []string
	entries, _ := os.ReadDir(path) // (in the order of their names, so of their numbers)
	for _, e := range entries {
		if !e.IsDir() && isMedia(e.Name()) {
			tracks = append(tracks, filepath.Join(path, e.Name()))
		}
	}
	return tracks
}

// archiveMore adds videos (their archive ids) to a run's file and returns its path; run is "" when
// the run has none yet. If it can't be written, the path stays what it was: the videos are
// downloaded again, which costs time and nothing else (place finds they're the same).
func archiveMore(run string, ids []string) string {
	if len(ids) == 0 {
		return run
	}
	var f *os.File
	var err error
	if run != "" {
		f, err = os.OpenFile(run, os.O_WRONLY|os.O_APPEND, 0o600)
	} else {
		dir := filepath.Join(dataDir, "archive-runs")
		archDirGo.Do(func() { os.RemoveAll(dir) }) // left by a run that was killed with ТЯГА
		if os.MkdirAll(dir, 0o700) != nil {
			return ""
		}
		f, err = os.CreateTemp(dir, "run-*.txt")
	}
	if err != nil {
		return run
	}
	f.WriteString(strings.Join(ids, "\n") + "\n")
	if f.Close() != nil && run == "" {
		os.Remove(f.Name())
		return ""
	}
	return f.Name()
}

// archiveAdd remembers a finished file (or an album's folder) of a video, downloaded this way. todo: a song
// whose cover, lyrics and real artist are still to be seen to (archiveTodo).
func archiveAdd(way, id, path string, todo *song) {
	if way == "" || id == "" {
		return
	}
	archMu.Lock()
	defer archMu.Unlock()
	loadArchive()
	k := id + "|" + way
	arch = slices.DeleteFunc(arch, func(a archived) bool { return a.Key == k || a.Path == path })
	arch = append(arch, archived{Key: k, Path: path, Song: todo})
	if len(arch) > archMax {
		arch = slices.Clone(arch[len(arch)-archMax:])
	}
	saveArchive()
}

// archiveTodo: which of these files are songs whose cover, lyrics and real artist are still to be seen to.
func archiveTodo(paths []string) map[string]song {
	archMu.Lock()
	defer archMu.Unlock()
	loadArchive()
	todo := map[string]song{}
	for _, a := range arch {
		if a.Song != nil && slices.Contains(paths, a.Path) {
			s := *a.Song
			s.Filepath = a.Path
			todo[a.Path] = s
		}
	}
	return todo
}

// archiveDone: they've been seen to.
func archiveDone(paths []string) {
	archMu.Lock()
	defer archMu.Unlock()
	changed := false
	for i := range arch {
		if arch[i].Song != nil && slices.Contains(paths, arch[i].Path) {
			arch[i].Song, changed = nil, true
		}
	}
	if changed {
		saveArchive()
	}
}

// archiveOwner: which video a file is of (its archive id), "" if ТЯГА doesn't know.
func archiveOwner(path string) string {
	archMu.Lock()
	defer archMu.Unlock()
	loadArchive()
	for _, a := range arch {
		if a.Path == path {
			id, _, _ := strings.Cut(a.Key, "|")
			return id
		}
	}
	return ""
}

// archiveForget: these files are gone and wanted again. A track that's gone takes its album's whole
// entry with it: the folder alone would do for the rest of it (filesAt).
func archiveForget(paths []string) {
	archMu.Lock()
	defer archMu.Unlock()
	loadArchive()
	n := len(arch)
	arch = slices.DeleteFunc(arch, func(a archived) bool {
		return slices.ContainsFunc(paths, func(p string) bool { return a.Path == p || a.Path == filepath.Dir(p) })
	})
	if len(arch) != n {
		saveArchive()
	}
}

// archiveMoved: a file of the archive got a new name (the pencil, the song's real artist).
func archiveMoved(from, to string) {
	if from == to {
		return
	}
	archMu.Lock()
	defer archMu.Unlock()
	loadArchive()
	changed := false
	for i := range arch {
		if arch[i].Path == from {
			arch[i].Path, changed = to, true
		}
	}
	if changed {
		saveArchive()
	}
}

// archiveID: yt-dlp's archive id from its extractor and video id ("Youtube", "x" → "youtube x").
func archiveID(s string) string {
	ex, id, ok := strings.Cut(s, " ")
	if !ok || ex == "" || id == "" {
		return ""
	}
	return strings.ToLower(ex) + " " + id
}
