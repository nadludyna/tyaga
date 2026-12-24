package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestArchive: a finished file is remembered with its video and the way it was downloaded; the
// next run of the same way gets it in its --download-archive list (while the file is there,
// under whatever name it has now), and yt-dlp's "already recorded" puts that file in the row.
func TestArchive(t *testing.T) {
	oldDir, oldArch, oldLoaded := dataDir, arch, archLoaded
	defer func() { dataDir, arch, archLoaded = oldDir, oldArch, oldLoaded }()
	dataDir, arch, archLoaded = t.TempDir(), nil, false
	music := t.TempDir()

	song := &Job{URL: "https://youtu.be/aaaaaaaaaaa", Options: Options{Mode: "audio", Format: "mp3"}, dir: music}
	way := song.archiveWay()
	for _, other := range []*Job{
		{URL: song.URL, Options: Options{Mode: "audio", Format: "m4a"}, dir: music},
		{URL: song.URL, Options: Options{Mode: "video"}, dir: music},
		{URL: song.URL, Options: Options{Mode: "audio", Format: "mp3", Sponsors: true}, dir: music},
		{URL: song.URL, Options: Options{Mode: "audio", Format: "mp3", Split: true}, dir: music},
		{URL: "https://www.youtube.com/playlist?list=PLx", List: true, Options: Options{Mode: "audio", Format: "mp3"}, dir: music},
		{URL: song.URL, Options: Options{Mode: "audio", Format: "mp3"}, dir: t.TempDir()},
	} {
		if other.archiveWay() == way {
			t.Errorf("%+v is archived the same way as an MP3 of a single video", other.Options)
		}
	}
	if cut := (&Job{Options: Options{Mode: "audio", From: "0:10", To: "0:20"}}); cut.archiveWay() != "" {
		t.Errorf("%+v is archived: its file isn't the video's", cut.Options)
	}

	// It's downloaded, the pencil renames it, a second run skips it.
	first := filepath.Join(music, "Pilotredsky - Song.mp3")
	os.WriteFile(first, []byte("x"), 0o644)
	archiveAdd(way, "youtube aaaaaaaaaaa", first, nil)
	archiveAdd(way, "youtube bbbbbbbbbbb", filepath.Join(music, "Gone.mp3"), nil)
	renamed := filepath.Join(music, "Real Artist - Real Song.mp3")
	os.Rename(first, renamed)
	archiveMoved(first, renamed)

	arch, archLoaded = nil, false // read back from downloads.json
	run, files := archiveRun([]string{way}, nil)
	if run == "" {
		t.Fatal("no archive for the next run")
	}
	defer os.Remove(run)
	b, _ := os.ReadFile(run)
	if string(b) != "youtube aaaaaaaaaaa\n" || len(files) != 1 || !slices.Equal(files["aaaaaaaaaaa"], []string{renamed}) {
		t.Errorf("the next run's archive: %q, files %v (a file that isn't there doesn't count)", b, files)
	}
	if r, _ := archiveRun([]string{"elsewhere|one|audio mp3"}, nil); r != "" {
		t.Error("another way got the archive")
	}

	again := &Job{URL: song.URL, Options: song.Options, dir: music, archived: files}
	onLine(again, "[download] aaaaaaaaaaa: has already been recorded in the archive")
	if len(again.paths) != 1 || again.paths[0] != renamed || !again.kept[renamed] {
		t.Errorf("skipped by the archive: paths %v kept %v", again.paths, again.kept)
	}
	if !strings.Contains(strings.Join(buildArgs(&Job{URL: song.URL, Options: song.Options, archive: run}), "\n"), "--download-archive\n"+run) {
		t.Error("buildArgs doesn't pass the archive")
	}
}
