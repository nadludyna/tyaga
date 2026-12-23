package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// theseJobs puts these jobs on the list for a test. No download starts: the tools aren't there.
func theseJobs(t *testing.T, js ...*Job) {
	t.Helper()
	savedOK := tools.ok
	tools.ok = false
	mu.Lock()
	savedJobs, savedID, savedAudio, savedLang := jobs, nextID, lastAudio, lastLang
	jobs = js
	mu.Unlock()
	t.Cleanup(func() {
		tools.ok = savedOK
		mu.Lock()
		jobs, nextID, lastAudio, lastLang = savedJobs, savedID, savedAudio, savedLang
		mu.Unlock()
	})
}

// Every link is checked before any is added, and each is added in the form that was looked up.
func TestAddLinks(t *testing.T) {
	theseJobs(t)
	added := func() (urls []string) {
		mu.Lock()
		defer mu.Unlock()
		for _, j := range jobs {
			urls = append(urls, j.URL)
		}
		return urls
	}
	for text, want := range map[string]string{
		"https://youtu.be/dQw4w9WgXcQ https://www.youtube.com/":                                "This is a YouTube page, not a video: open a video and copy its link.",
		"https://youtu.be/dQw4w9WgXcQ\nhttps://www.youtube.com/results?search_query=daft+punk": "This is a YouTube page, not a video: open a video and copy its link.",
		"https://youtu.be/dQw4w9WgXcQ https://youtu.be/dQw4w9":                                 "This link is cut short: copy it again.",
		"https://youtu.be/dQw4w9WgXcQ word":                                                    "This doesn't look like a link: word",
	} {
		body, _ := json.Marshal(map[string]string{"text": text})
		if got := askPage(t, "/api/add", string(body)); got["error"] != want {
			t.Errorf("%s: %v, want %q", text, got, want)
		}
		if got := added(); got != nil {
			t.Errorf("%s: refused, but %q were added", text, got)
		}
	}
	factsMu.Lock()
	savedFacts := factsCache
	factsCache = map[string]Facts{"https://www.youtube.com/watch?list=PLx&v=dQw4w9WgXcQ": {Title: "Looked up"}}
	factsMu.Unlock()
	t.Cleanup(func() { factsMu.Lock(); factsCache = savedFacts; factsMu.Unlock() })
	if got := askPage(t, "/api/add", `{"text":"https://youtu.be/dQw4w9WgXcQ https://www.youtube.com/shorts/dQw4w9WgXcQ?list=PLx https://www.youtube.com/@name/featured"}`); got["ok"] != true {
		t.Fatalf("%v", got)
	}
	want := []string{"https://youtu.be/dQw4w9WgXcQ", "https://www.youtube.com/watch?list=PLx&v=dQw4w9WgXcQ", "https://www.youtube.com/@name/videos"}
	if got := added(); !slices.Equal(got, want) {
		t.Fatalf("added %q, want %q", got, want)
	}
	if title := jobs[1].Title; title != "Looked up" {
		t.Errorf("the row's title should come from the look: %q", title)
	}
}

// A row's link opens in the browser, its file in the player or shown in its folder; what isn't
// there any more is said, and nothing but sound and video is ever started.
func TestOpenRow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the programs that open links and files are stood in for by shell scripts")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	os.WriteFile(filepath.Join(dir, "xdg-open"), []byte("#!/bin/sh\necho \"open $1\" >> '"+log+"'\n"), 0o755)
	os.WriteFile(filepath.Join(dir, "dbus-send"), []byte("#!/bin/sh\nfor a; do case \"$a\" in array:string:*) echo \"show ${a#array:string:file://}\" >> '"+log+"';; esac; done\n"), 0o755)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	song, page := filepath.Join(dir, "song.m4a"), filepath.Join(dir, "page.html")
	os.WriteFile(song, nil, 0o644)
	os.WriteFile(page, nil, 0o644)
	theseJobs(t,
		&Job{ID: 1, URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=5", Status: "done", paths: []string{song, filepath.Join(dir, "gone.m4a"), page}},
		&Job{ID: 2, URL: "file:///etc/passwd", Status: "error"}) // queue.json was changed by hand

	const gone, cant = "The file isn't there any more: it was moved or deleted.", "Couldn't open it."
	for _, c := range []struct {
		path, body string
		ok         bool
		problem    any
	}{
		{"/api/link", `{"id":1}`, true, nil},
		{"/api/link", `{"id":2}`, false, cant},
		{"/api/link", `{"id":3}`, false, cant},
		{"/api/play", `{"id":1}`, true, nil},
		{"/api/play", `{"id":1,"n":1}`, false, gone},
		{"/api/play", `{"id":1,"n":2}`, true, nil},
		{"/api/play", `{"id":1,"n":3}`, false, gone},
		{"/api/reveal", `{"id":1}`, true, nil},
		{"/api/reveal", `{"id":1,"n":1}`, false, gone},
		{"/api/reveal", `{"id":3}`, false, gone},
	} {
		if got := askPage(t, c.path, c.body); got["ok"] != c.ok || got["error"] != c.problem {
			t.Errorf("%s %s: %v, want %v, %v", c.path, c.body, got, c.ok, c.problem)
		}
	}
	want := []string{"open " + song, "open https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=5", "show " + page, "show " + song}
	var got []string
	for range 200 { // they start by themselves, in any order
		b, _ := os.ReadFile(log)
		if got = strings.Split(strings.TrimSpace(string(b)), "\n"); len(got) >= len(want) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("started %q\nwant    %q", got, want)
	}

	// No program for it on this computer: said, not silently nothing.
	os.WriteFile(filepath.Join(dir, "xdg-open"), []byte("#!/bin/sh\nexit 3\n"), 0o755)
	os.WriteFile(filepath.Join(dir, "dbus-send"), []byte("#!/bin/sh\nexit 1\n"), 0o755)
	mu.Lock()
	savedOut, savedPicked := outDir, outPicked
	outDir, outPicked = dir, true
	mu.Unlock()
	defer func() { mu.Lock(); outDir, outPicked = savedOut, savedPicked; mu.Unlock() }()
	for _, path := range []string{"/api/link", "/api/play", "/api/reveal", "/api/open"} {
		if got := askPage(t, path, `{"id":1}`); got["ok"] != false || got["error"] != cant {
			t.Errorf("%s, nothing to open it: %v", path, got)
		}
	}
}
