package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// standInYtdlp puts a shell script in yt-dlp's place ($last: what it's asked about) and forgets
// what was looked up before. runs says how it was started: the arguments of each run.
func standInYtdlp(t *testing.T, script string) (runs func() [][]string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in yt-dlp is a shell script")
	}
	t.Setenv("TYAGA_SPONSORBLOCK", "fake") // not asked over the network
	savedData, savedFile, savedYtdlp, savedOK := dataDir, cookiesFile, tools.ytdlp, tools.ok
	savedFacts, savedNames := factsCache, oldNames
	t.Cleanup(func() {
		dataDir, cookiesFile, tools.ytdlp, tools.ok = savedData, savedFile, savedYtdlp, savedOK
		factsCache, oldNames = savedFacts, savedNames
	})
	dataDir = t.TempDir()
	cookiesFile = filepath.Join(dataDir, "youtube-cookies.txt")
	factsCache, oldNames = map[string]Facts{}, map[string]string{}
	log, exe := filepath.Join(t.TempDir(), "runs"), filepath.Join(t.TempDir(), "yt-dlp")
	os.WriteFile(exe, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" '' >> '"+log+"'\nfor last; do :; done\n"+script+"\n"), 0o755)
	tools.ytdlp, tools.ok = exe, true
	return func() (all [][]string) {
		b, _ := os.ReadFile(log)
		for _, run := range strings.Split(strings.TrimSpace(string(b)), "\n\n") {
			if run != "" {
				all = append(all, strings.Split(run, "\n"))
			}
		}
		return all
	}
}

// fails is a stand-in yt-dlp that ends with this error, as the real one says it (2026.12.12).
func fails(said string) string { return "cat >&2 <<'END'\n" + said + "\nEND\nexit 1" }

// A video that can't be downloaded: the look says why, in the words of a failed download. What may
// be gone in a moment, or isn't known, stays "couldn't look it up".
func TestInspectStops(t *testing.T) {
	signIn := "YouTube asks you to sign in to make sure you're not a robot."
	if !canLogin { // no sign-in window on this computer
		signIn = "YouTube asks you to sign in. ТЯГА takes the sign-in from a browser: install Firefox, sign in to YouTube in it and try again."
	}
	const cookies = " Use --cookies-from-browser or --cookies for the authentication. See  https://github.com/yt-dlp/yt-dlp/wiki/FAQ#how-do-i-pass-cookies-to-yt-dlp  for how to manually pass cookies."
	for _, c := range []struct{ said, stop string }{
		{"ERROR: [youtube] dQw4w9WgXcQ: Private video. Sign in if you've been granted access to this video." + cookies, "This video is private."},
		{"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video has been removed by the uploader", "This video was removed or isn't available."},
		{"ERROR: [youtube:tab] @name: This channel does not have a videos tab", "This channel has nothing there: try the link to its videos, Shorts or playlists."},
		{"ERROR: [youtube] dQw4w9WgXcQ: This video is only available to Music Premium members", "Only for YouTube Music Premium."},
		{"ERROR: [youtube] dQw4w9WgXcQ: This video requires payment to watch", "This video has to be bought or rented on YouTube."},
		{"ERROR: [youtube] dQw4w9WgXcQ: This video is DRM protected", "This video is protected: it can't be downloaded."},
		{"ERROR: [youtube] dQw4w9WgXcQ: Join this channel to get access to members-only content like this video, and other exclusive perks.", "Only for this channel's members."},
		// The country is on the first of these lines, the last one is about a proxy.
		{"ERROR: [youtube] dQw4w9WgXcQ: The uploader has not made this video available in your country\nThis video is available in Germany, Austria.\nYou might want to use a VPN or a proxy server (with --proxy) to workaround.", "This video isn't available in your country."},
		{"ERROR: [youtube] dQw4w9WgXcQ: Premieres in 3 hours", "It hasn't started yet: try again after the premiere."},
		{"ERROR: [youtube] dQw4w9WgXcQ: Sign in to confirm you’re not a bot." + cookies, signIn},
		{"ERROR: Unsupported URL: https://vimeo.com/", "ТЯГА can't download from this page."},
		{"ERROR: [youtube:tab] @name: The channel is not currently live", "There's nothing to download here."},

		{"ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This content isn't available, try again later. The current session has been rate-limited by YouTube for up to an hour.", ""},
		{"ERROR: [youtube] dQw4w9WgXcQ: Unable to download API page: HTTP Error 429: Too Many Requests (caused by <HTTPError 429: Too Many Requests>)", ""},
		{"ERROR: [youtube] dQw4w9WgXcQ: Unable to download API page: HTTP Error 403: Forbidden (caused by <HTTPError 403: Forbidden>)", ""},
		{"ERROR: [youtube] dQw4w9WgXcQ: Unable to download webpage: <urlopen error [Errno -3] Temporary failure in name resolution> (caused by TransportError('<urlopen error [Errno -3] Temporary failure in name resolution>'))", ""},
		{"ERROR: [youtube] dQw4w9WgXcQ: Failed to extract any player response; please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= , filling out the appropriate issue template.", ""},
		{"yt-dlp: error: no such option: --nonsense", ""},
		{"", ""},
	} {
		runs := standInYtdlp(t, fails(c.said))
		want := Facts{Kind: "video", Stop: c.stop}
		if c.stop == "" {
			want.Error = "couldn't look it up"
		}
		for range 2 { // it isn't remembered: a premiere starts, the internet comes back
			if f := inspect("https://www.youtube.com/watch?v=dQw4w9WgXcQ"); !reflect.DeepEqual(f, want) {
				t.Errorf("%s\n%+v, want %+v", c.said, f, want)
			}
		}
		if n := len(runs()); n != 2 {
			t.Errorf("%s\nlooked up twice: %d runs of yt-dlp", c.said, n)
		}
	}
	// Of a playlist or a channel it isn't said that it's a video.
	for link, want := range map[string]string{
		"https://www.youtube.com/playlist?list=PLabc": "This playlist is private or was removed.",
		"https://www.youtube.com/@name/videos":        "This channel was removed or isn't available.",
	} {
		standInYtdlp(t, fails("ERROR: [youtube:tab] x: YouTube said: The playlist does not exist."))
		if f := inspect(link); f.Stop != want || f.Error != "" {
			t.Errorf("%s: %+v, want %q", link, f, want)
		}
	}
	// Another site that wants a sign-in isn't YouTube asking.
	standInYtdlp(t, fails("ERROR: [vimeo] 76979871: This video is only available for registered users. Use --cookies, --cookies-from-browser, --username and --password, --netrc-cmd, or --netrc (vimeo) to provide account credentials"))
	if f := inspect("https://vimeo.com/76979871"); f.Stop != "" || f.Error != "couldn't look it up" {
		t.Errorf("a video for Vimeo's users: %+v", f)
	}
}

// A page of YouTube and a link without its end are told from a video without starting yt-dlp, which
// would list hundreds of videos.
func TestInspectPage(t *testing.T) {
	runs := standInYtdlp(t, `echo '{"id":"recommended","title":"Home"}'`)
	if f := inspect("https://www.youtube.com/"); !reflect.DeepEqual(f, Facts{Stop: "This is a YouTube page, not a video: open a video and copy its link."}) {
		t.Errorf("the home page: %+v", f)
	}
	if f := inspect("https://youtu.be/dQw4w9"); !reflect.DeepEqual(f, Facts{Stop: "This link is cut short: copy it again."}) {
		t.Errorf("a link without its end: %+v", f)
	}
	if got := runs(); got != nil {
		t.Errorf("yt-dlp was started for it: %q", got)
	}
}

// On air or not started yet: yt-dlp answers, but there's nothing to download. A finished stream is
// a video like any other, and only a good answer is remembered.
func TestInspectLive(t *testing.T) {
	for status, want := range map[string]Facts{
		"is_live":     {Live: true, Stop: "It's live now: it can be downloaded when it ends."},
		"is_upcoming": {Stop: "It hasn't started yet: try again after the premiere."},
		"was_live":    {},
		"post_live":   {},
		"not_live":    {},
	} {
		title := "T"
		if want.Live { // yt-dlp adds the time it is now
			title = "T 2026-12-22 18:49"
		}
		runs := standInYtdlp(t, `echo '{"id":"dQw4w9WgXcQ","title":"`+title+`","fulltitle":"T","live_status":"`+status+`"}'`)
		want.Kind, want.ID, want.Title = "video", "dQw4w9WgXcQ", "T"
		for range 2 {
			f := inspect("https://youtu.be/dQw4w9WgXcQ")
			f.Sizes = nil
			if !reflect.DeepEqual(f, want) {
				t.Errorf("%s: %+v, want %+v", status, f, want)
			}
		}
		if n, once := len(runs()), want.Stop == ""; once != (n == 1) {
			t.Errorf("%s, looked up twice: %d runs of yt-dlp", status, n)
		}
	}
}

// A private video in a playlist that is fine: the playlist can still be downloaded.
func TestInspectStoppedInList(t *testing.T) {
	standInYtdlp(t, `case " $* " in *" --flat-playlist "*) echo '{"id":"PLx","title":"Songs","entries":[{"id":"a"},{"id":"b"}]}'; exit;; esac
echo "ERROR: [youtube] dQw4w9WgXcQ: Private video. Sign in if you've been granted access to this video" >&2; exit 1`)
	f := inspect("https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU")
	if f.Kind != "inlist" || f.Stop != "This video is private." || f.ListTitle != "Songs" || f.ListCount != 2 || len(f.Entries) != 2 {
		t.Errorf("%+v", f)
	}
}

// A list is asked for only as far as its card needs. A real mix gave 1710 videos in 32 s, though a
// download takes its first 25, and a news channel's list wasn't there after 40 s.
func TestInspectLongLists(t *testing.T) {
	// Like the real one: a channel's list has no playlist_count, a playlist's has the whole count.
	runs := standInYtdlp(t, `end=2000; known=null; prev=
for a; do [ "$prev" = --playlist-end ] && end=$a; prev=$a; done
case "$last" in *list=PL*) known=1157;; esac
case "$last" in */videos) title="Songs - Videos";; *) title="Songs - Videos of 2020";; esac
printf '{"id":"x","title":"%s","playlist_count":%s,"entries":[{"id":"aaaaaaaaaa0","title":"[Private video]"},{"id":"aaaaaaaaaa1"}' "$title" $known
i=2; while [ $i -lt $end ]; do i=$((i+1)); printf ',{"id":"v%d"}' $i; done; echo ']}'`)
	for _, c := range []struct {
		link string
		want Facts
		end  string
	}{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=RDdQw4w9WgXcQ", Facts{Kind: "inlist", ListCount: 25, Mix: true}, "25"},
		{"https://www.youtube.com/playlist?list=RDdQw4w9WgXcQ", Facts{Kind: "list", ListCount: 25, Mix: true}, "25"},
		{"https://www.youtube.com/channel/UC16niRr50-MSBwiO3YDb3RA/videos", Facts{Kind: "list", ListCount: 500, ListMore: true}, "501"},
		{"https://www.youtube.com/playlist?list=PL15B1E77BB5708555", Facts{Kind: "list", ListCount: 1157}, "501"},
	} {
		f := inspect(c.link)
		if got := (Facts{Kind: f.Kind, ListCount: f.ListCount, ListMore: f.ListMore, Mix: f.Mix}); !reflect.DeepEqual(got, c.want) || f.Entries != nil {
			t.Errorf("%s: %+v (%d entries), want %+v", c.link, got, len(f.Entries), c.want)
		}
		// The card's picture and name: the first video there is, and the channel without yt-dlp's word for its tab.
		name := "Songs - Videos of 2020"
		if f.ListMore {
			name = "Songs"
		}
		if f.ListTitle != name || f.Kind == "list" && f.Thumb != "https://i.ytimg.com/vi/aaaaaaaaaa1/mqdefault.jpg" {
			t.Errorf("%s: called %q, its picture %q", c.link, f.ListTitle, f.Thumb)
		}
		for _, run := range runs() {
			if i := slices.Index(run, "--playlist-end"); slices.Contains(run, "--flat-playlist") && run[len(run)-1] == c.link && (i < 0 || run[i+1] != c.end) {
				t.Errorf("%s: more than its first %s asked for: %q", c.link, c.end, run)
			}
		}
	}
}

func TestListEntries(t *testing.T) {
	raw := []json.RawMessage{
		json.RawMessage(`{"title":"One","duration":61.5}`),
		json.RawMessage(`{"title":"[Private video]","duration":null}`),
		json.RawMessage(`{"title":"Three","availability":"private"}`),
		json.RawMessage(`{"title":"[Deleted video]"}`),
		json.RawMessage(`{"title":"Five","availability":"public"}`),
	}
	es := listEntries(raw)
	if len(es) != 5 || es[0] != (Entry{Title: "One", Dur: 61.5}) || es[4].Gone {
		t.Fatalf("entries: %+v", es)
	}
	for _, i := range []int{1, 2, 3} {
		if !es[i].Gone {
			t.Errorf("%q must be gone", es[i].Title)
		}
	}
	if listEntries(raw[:1]) != nil {
		t.Error("one video is nothing to pick from")
	}
	long := make([]json.RawMessage, maxPick+1)
	for i := range long {
		long[i] = json.RawMessage(fmt.Sprintf(`{"title":"v%d"}`, i))
	}
	if listEntries(long) != nil || len(listEntries(long[:maxPick])) != maxPick {
		t.Error("a list past maxPick is taken whole")
	}
}

// The picked videos are found by id in the playlist as it is when the download starts: two
// added at the top since the look move them down by two.
func TestPickedItems(t *testing.T) {
	es := []Entry{{ID: "new00000001"}, {ID: "new00000002"}, {ID: "aaaaaaaaaaa"}, {ID: "bbbbbbbbbbb"}, {ID: "ccccccccccc"}, {ID: "ddddddddddd"}}
	if got := pickedItems(es, []string{"aaaaaaaaaaa", "bbbbbbbbbbb", "ddddddddddd"}); got != "3-4,6" {
		t.Errorf("found again: %q, want 3-4,6", got)
	}
	if got := pickedItems(es, []string{"gone0000000"}); got != "" {
		t.Errorf("none there: %q", got)
	}
	for at, want := range map[string]string{"1": "1", "1 2 3": "1-3", "1 3 4 5 9": "1,3-5,9"} {
		var n []int
		for _, f := range strings.Fields(at) {
			i, _ := strconv.Atoi(f)
			n = append(n, i)
		}
		if got := itemRanges(n); got != want {
			t.Errorf("itemRanges(%s) = %q, want %q", at, got, want)
		}
	}
}
