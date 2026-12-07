package main

// The archive of what ТЯГА downloaded (downloads.json in tyaga-data): each finished file with
// the video it came from (yt-dlp's archive id, "youtube <id>") and the way it was asked for.
// The same video asked for again the same way into the same folder isn't downloaded again,
// even when its file was renamed after the download (the real album, the real artist, the
// pencil): yt-dlp's --no-overwrites only knows names, and gave "Song (2).mp3". Only files that
// are still there count: a file deleted or moved away is downloaded again.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// archived: one file in the archive. Key: "<archive id>|<archiveWay>".
type archived struct {
	Key  string `json:"key"`
	Path string `json:"path"`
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
// which playlist (a playlist's copy is numbered in its own folder), and the format. "" for the
// downloads that aren't archived: a cut piece and tracks split by chapters (other files than
// the video's), a playlist as one file (its pieces are gone once glued).
func (j *Job) archiveWay() string {
	if _, _, cut := j.cut(); cut || j.Split || (j.List && j.Merge) {
		return ""
	}
	scope := "one"
	if j.List {
		scope = "list " + j.URL
	}
	kind := "audio " + j.Format
	if j.Mode == "video" {
		kind = fmt.Sprintf("video %d %t", j.Quality, j.Edit)
	}
	if j.Sponsors {
		kind += " sb"
	}
	return filepath.Clean(j.dir) + "|" + scope + "|" + kind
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

// archiveRun writes the archive file for one run, as yt-dlp's --download-archive reads it:
// the videos already downloaded this way whose files are still there. Returns its path ("" when
// there are none) and their files by the video's id (yt-dlp names the skipped ones by id).
func archiveRun(way string) (string, map[string]string) {
	if way == "" {
		return "", nil
	}
	archMu.Lock()
	loadArchive()
	var ids []string
	files := map[string]string{}
	for _, a := range arch {
		id, w, ok := strings.Cut(a.Key, "|")
		if !ok || w != way || !fileExists(a.Path) {
			continue
		}
		ids = append(ids, id)
		if _, bare, ok := strings.Cut(id, " "); ok {
			files[bare] = a.Path
		}
	}
	archMu.Unlock()
	if len(ids) == 0 {
		return "", nil
	}
	dir := filepath.Join(dataDir, "archive-runs")
	archDirGo.Do(func() { os.RemoveAll(dir) }) // left by a run that was killed with ТЯГА
	if os.MkdirAll(dir, 0o700) != nil {
		return "", nil
	}
	f, err := os.CreateTemp(dir, "run-*.txt")
	if err != nil {
		return "", nil
	}
	f.WriteString(strings.Join(ids, "\n") + "\n")
	if f.Close() != nil {
		os.Remove(f.Name())
		return "", nil
	}
	return f.Name(), files
}

// archiveAdd remembers finished files: archive id → path, downloaded this way.
func archiveAdd(way string, got map[string]string) {
	if way == "" || len(got) == 0 {
		return
	}
	archMu.Lock()
	defer archMu.Unlock()
	loadArchive()
	for p, id := range got {
		if !fileExists(p) {
			continue
		}
		k := id + "|" + way
		arch = slices.DeleteFunc(arch, func(a archived) bool { return a.Key == k || a.Path == p })
		arch = append(arch, archived{Key: k, Path: p})
	}
	if len(arch) > archMax {
		arch = slices.Clone(arch[len(arch)-archMax:])
	}
	saveArchive()
}

// archiveMoved: a file of the archive got a new name (the pencil).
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
