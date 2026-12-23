package main

import (
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

// readHits takes yt-dlp's answer to a search as it is: no channel or views for some videos, a
// stream on air, an empty entry (what YouTube Music's search gives), an id that isn't one.
func TestReadHits(t *testing.T) {
	hits, err := readHits([]byte(`{"_type":"playlist","entries":[
		{"id":"xtxjm7ciwmc","title":"Группа крови","channel":"Группа КИНО","duration":285,"view_count":73351120,"live_status":null},
		null,
		{"id":"L1veRadio00","title":"radio","channel":"x","duration":null,"live_status":"is_live"},
		{"id":"Prem1ere000","title":"soon","channel":"x","live_status":"is_upcoming"},
		{"id":"../../../etc","title":"not an id"},
		{"id":"notitle0000","title":""},
		{"id":"K69_m4gtZDk","title":"Альбом","uploader":"Sasha - Topic","duration":2832,"view_count":null,"live_status":"was_live"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Hit{
		{ID: "xtxjm7ciwmc", Title: "Группа крови", Channel: "Группа КИНО", Dur: 285, Views: 73351120},
		{ID: "K69_m4gtZDk", Title: "Альбом", Channel: "Sasha", Dur: 2832},
	}
	if len(hits) != len(want) || hits[0] != want[0] || hits[1] != want[1] {
		t.Errorf("hits: %+v", hits)
	}
	if hits, err := readHits([]byte(`{"entries":[]}`)); err != nil || hits == nil || len(hits) != 0 {
		t.Errorf("nothing found is an empty list, not null: %#v, %v", hits, err)
	}
	if _, err := readHits([]byte(`<html>`)); err == nil {
		t.Error("something that isn't yt-dlp's answer must be an error")
	}
}

// search asks yt-dlp for the words on one line, after "--" (so they can't be taken for an option),
// and without the YouTube sign-in.
func TestSearch(t *testing.T) {
	runs := standInYtdlp(t, `echo '{"entries":[{"id":"xtxjm7ciwmc","title":"T"}]}'`)
	os.WriteFile(cookiesFile, []byte(".youtube.com\tTRUE\t/\tTRUE\t0\tSAPISID\tx\n"), 0o600)
	tools.ok = false
	if _, problem := search("words"); problem != "not ready" {
		t.Errorf("before the tools are in place: %q", problem)
	}
	tools.ok = true
	hits, problem := search("  --exec\n кино   группа\tкрови ")
	if problem != "" || len(hits) != 1 {
		t.Fatalf("%+v, %q", hits, problem)
	}
	args := runs()[0]
	if n := len(args); n < 2 || args[n-2] != "--" || args[n-1] != "ytsearch15:--exec кино группа крови" {
		t.Errorf("asked: %q", args)
	}
	for _, a := range args {
		if strings.HasPrefix(a, "--cookies") {
			t.Errorf("a search needs no sign-in: %q", args)
		}
	}
	search(strings.Repeat("ы", 5000))
	args = runs()[1]
	if utf8.RuneCountInString(args[len(args)-1]) > 220 {
		t.Error("a pasted page of text must be cut to a sensible length")
	}
	if hits, problem := search(" \n "); problem != "" || len(hits) != 0 {
		t.Errorf("nothing typed: %+v, %q", hits, problem)
	}
}

// A search that failed says why, as far as yt-dlp's error shows it.
func TestSearchProblems(t *testing.T) {
	const page = "ERROR: [youtube:search] words: Unable to download API page: "
	for said, want := range map[string]string{
		page + `HTTPSConnection(host='www.youtube.com', port=443): Failed to resolve 'www.youtube.com' ([Errno 11001] getaddrinfo failed) (caused by TransportError("HTTPSConnection(host='www.youtube.com', port=443): Failed to resolve 'www.youtube.com' ([Errno 11001] getaddrinfo failed)"))`: "no connection",
		page + "HTTPSConnection(host='www.youtube.com', port=443): Read timed out. (read timeout=15.0) (caused by TransportError(\"HTTPSConnection(host='www.youtube.com', port=443): Read timed out. (read timeout=15.0)\"))":                                                                     "no connection",
		page + "HTTP Error 429: Too Many Requests (caused by <HTTPError 429: Too Many Requests>)": "too many",
		page + "HTTP Error 403: Forbidden (caused by <HTTPError 403: Forbidden>)":                 "too many",
		page + "HTTP Error 400: Bad Request (caused by <HTTPError 400: Bad Request>)":             "couldn't search",
		"yt-dlp: error: no such option: --nonsense":                                               "couldn't search",
	} {
		standInYtdlp(t, fails(said))
		if hits, problem := search("words"); hits != nil || problem != want {
			t.Errorf("%s\n%+v, %q, want %q", said, hits, problem, want)
		}
	}
	standInYtdlp(t, "echo not JSON")
	if hits, problem := search("words"); hits != nil || problem != "couldn't search" {
		t.Errorf("an answer that can't be read: %+v, %q", hits, problem)
	}
}

// The real YouTube.
func TestLiveSearch(t *testing.T) {
	if os.Getenv("TYAGA_LIVE") == "" {
		t.Skip("TYAGA_LIVE=1 to search the real YouTube")
	}
	savedBin, savedYtdlp, savedOK := binDir, tools.ytdlp, tools.ok
	t.Cleanup(func() { binDir, tools.ytdlp, tools.ok = savedBin, savedYtdlp, savedOK })
	binDir = t.TempDir()
	b, _ := ytdlpUnpacked()
	exe, err := setupUnpackedYtdlp(b)
	if err != nil {
		t.Fatal(err)
	}
	tools.ytdlp, tools.ok = exe, true
	hits, problem := search("кино группа крови")
	if problem != "" || len(hits) < 5 {
		t.Fatalf("%d hits, %q", len(hits), problem)
	}
	for _, h := range hits {
		t.Logf("%s %6.0f s %12d views  %s | %s", h.ID, h.Dur, h.Views, h.Channel, h.Title)
	}
}
