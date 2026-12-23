package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// yt-dlp's own lines (2026.12.12), with the reasons YouTube gives, and what a person reads instead.
func TestErrorSentences(t *testing.T) {
	const (
		howTo   = " Use --cookies-from-browser or --cookies for the authentication. See  https://github.com/yt-dlp/yt-dlp/wiki/FAQ#how-do-i-pass-cookies-to-yt-dlp  for how to manually pass cookies."
		alsoSee = " Also see  https://github.com/yt-dlp/yt-dlp/wiki/Extractors#exporting-youtube-cookies  for tips on effectively exporting YouTube cookies"
	)
	for _, c := range []struct{ name, line, said string }{
		{"not signed in: bot check", "ERROR: [youtube] dQw4w9WgXcQ: Sign in to confirm you’re not a bot." + howTo + alsoSee,
			"YouTube asks you to sign in to make sure you're not a robot."},
		{"age limit", "ERROR: [youtube] dQw4w9WgXcQ: Sign in to confirm your age. This video may be inappropriate for some users." + howTo + alsoSee,
			"YouTube asks you to sign in: this video is for adults only."},
		{"private", "ERROR: [youtube] dQw4w9WgXcQ: Private video. Sign in if you've been granted access to this video." + howTo,
			"This video is private."},
		{"members only", "ERROR: [youtube] dQw4w9WgXcQ: Join this channel to get access to members-only content like this video, and other exclusive perks.",
			"Only for this channel's members."},
		{"Music Premium", "ERROR: [youtube] dQw4w9WgXcQ: This video is only available to Music Premium members",
			"Only for YouTube Music Premium."},
		{"paid", "ERROR: [youtube] dQw4w9WgXcQ: This video requires payment to watch",
			"This video has to be bought or rented on YouTube."},
		{"deleted", "ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video has been removed by the uploader",
			"This video was removed or isn't available."},
		{"country", "ERROR: [youtube] dQw4w9WgXcQ: The uploader has not made this video available in your country",
			"This video isn't available in your country."},
		{"country, copyright", "ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This video contains content from SME, who has blocked it in your country on copyright grounds",
			"This video isn't available in your country."},
		{"rate limit (an hour)", "ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. This content isn't available, try again later. The current session has been rate-limited by YouTube for up to an hour. It is recommended to use `-t sleep` to add a delay between video requests to avoid exceeding the rate limit. For more information, refer to  https://github.com/yt-dlp/yt-dlp/wiki/Extractors#this-content-isnt-available-try-again-later",
			"YouTube is limiting requests: try again later."},
		{"premiere", "ERROR: [youtube] dQw4w9WgXcQ: Premieres in 3 hours",
			"It hasn't started yet: try again after the premiere."},
		{"upcoming stream", "ERROR: [youtube] dQw4w9WgXcQ: This live event will begin in 2 days.",
			"It hasn't started yet: try again after the premiere."},
		{"no player response", "ERROR: [youtube] dQw4w9WgXcQ: Failed to extract any player response; please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= , filling out the appropriate issue template. Confirm you are on the latest version using  yt-dlp -U",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"no such format", "ERROR: [youtube] dQw4w9WgXcQ: Requested format is not available. Use --list-formats for a list of available formats",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"DRM", "ERROR: [youtube] dQw4w9WgXcQ: This video is DRM protected",
			"This video is protected: it can't be downloaded."},
		{"captcha", "ERROR: [youtube] dQw4w9WgXcQ: Video unavailable. YouTube is requiring a captcha challenge before playback",
			"YouTube asks you to sign in to make sure you're not a robot."},
		{"cut link", "ERROR: [youtube:truncated_id] dQw4w9: Incomplete YouTube ID dQw4w9. URL https://www.youtube.com/watch?v=dQw4w9 looks truncated.",
			"This link is cut short: copy it again."},
		{"no such playlist", "ERROR: [youtube:tab] PLabc: YouTube said: The playlist does not exist.",
			"This playlist is private or was removed."},
		{"other site", "ERROR: Unsupported URL: https://example.com/",
			"ТЯГА can't download from this page."},
		{"disk full", "ERROR: unable to write data: [Errno 28] No space left on device",
			"There's no space left on the disk. Free some up."},
		{"no ffmpeg", "ERROR: Postprocessing: ffprobe and ffmpeg not found. Please install or provide the path using --ffmpeg-location",
			"Couldn't download it. Copy the error to see the details."},
		{"convert failed", "ERROR: Postprocessing: Conversion failed!",
			"Couldn't download it. Copy the error to see the details."},
		{"403", "ERROR: [youtube] dQw4w9WgXcQ: unable to download video data: HTTP Error 403: Forbidden",
			"YouTube refused: Retry usually helps."},
		{"429", "ERROR: [youtube] dQw4w9WgXcQ: Unable to download API page: HTTP Error 429: Too Many Requests (caused by <HTTPError 429: Too Many Requests>)",
			"YouTube is limiting requests: try again later."},
		{"browser open (Chrome)", "ERROR: Could not copy Chrome cookie database. See  https://github.com/yt-dlp/yt-dlp/issues/7271  for more info",
			"Couldn't download it. Copy the error to see the details."},
		{"browser removed", "ERROR: could not find firefox cookies database in '/home/me/.mozilla/firefox'",
			"Couldn't download it. Copy the error to see the details."},

		{"private playlist", "ERROR: [youtube:tab] PLabc: YouTube said: This playlist is private",
			"This playlist is private or was removed."},
		{"no such channel", "ERROR: [youtube:tab] @nobody: Unable to download API page: HTTP Error 404: Not Found (caused by <HTTPError 404: Not Found>)",
			"This channel was removed or isn't available."},
		{"closed channel", "ERROR: [youtube:tab] @name: YouTube said: This account has been terminated for a violation of YouTube's Terms of Service.",
			"This channel was removed or isn't available."},
		{"own lists", "ERROR: [youtube:watchlater] LL: Login details are needed to download this content." + howTo + alsoSee,
			"YouTube asks you to sign in."},
		{"the app is too old", "ERROR: [youtube] dQw4w9WgXcQ: The following content is not available on this app.. Watch on the latest version of YouTube.",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"nsig", "ERROR: [youtube] dQw4w9WgXcQ: nsig extraction failed: Some formats may be missing",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"signature", "ERROR: [youtube] dQw4w9WgXcQ: Signature extraction failed: Some formats may be missing",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"another answer wanted", "ERROR: [youtube] dQw4w9WgXcQ: The page needs to be reloaded.",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"another question wanted", "ERROR: [youtube] dQw4w9WgXcQ: Unable to download API page: HTTP Error 400: Bad Request (caused by <HTTPError 400: Bad Request>)",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"another page than yt-dlp knows", "ERROR: [youtube] dQw4w9WgXcQ: An extractor error has occurred. (caused by KeyError('videoDetails')); please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= , filling out the appropriate issue template. Confirm you are on the latest version using  yt-dlp -U",
			"YouTube changed something and ТЯГА can't download this yet. Try again later."},
		{"the whole address is blocked", "ERROR: [youtube] dQw4w9WgXcQ: All player responses are invalid. Your IP is likely being blocked by Youtube",
			"YouTube is limiting requests: try again later."},
		{"something new on another site", "ERROR: [vimeo] 1: Unable to extract info section; please report this issue on  https://github.com/yt-dlp/yt-dlp/issues?q= , filling out the appropriate issue template.",
			"Couldn't download it. Copy the error to see the details."},
	} {
		link := "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
		switch {
		case strings.Contains(c.line, "] PL"):
			link = "https://www.youtube.com/playlist?list=PLabc"
		case strings.Contains(c.line, "] @"):
			link = "https://www.youtube.com/@nobody/videos"
		case strings.Contains(c.line, "[vimeo]"):
			link = "https://vimeo.com/1"
		}
		got := (&Job{URL: link}).why(c.line)
		if strings.HasPrefix(c.said, "YouTube asks you to sign in") && !canLogin { // (on Linux: no window of ТЯГА's)
			if got != "YouTube asks you to sign in. ТЯГА takes the sign-in from a browser: install Firefox, sign in to YouTube in it and try again." {
				t.Errorf("%s, and ТЯГА can't sign in: %q", c.name, got)
			}
			got = meaning(c.line)
		}
		if got != c.said {
			t.Errorf("%s: %q, want %q\n%s", c.name, got, c.said, c.line)
		}
	}
}

// Whatever YouTube wanted the sign-in for, once there is one it goes again; what failed for
// another reason stays as it is.
func TestSignInRetries(t *testing.T) {
	var js []*Job
	for _, said := range []string{saidSignIn, saidRobot, saidAdults, saidBrowser,
		"YouTube asks you to sign in: put a fresh youtube-cookies.txt next to ТЯГА.", // from an older version's queue
		saidPrivate, saidMembers} {
		js = append(js, &Job{Status: "error", Error: said})
	}
	theseJobs(t, js...)
	retrySignIn()
	for i, want := range []string{"queued", "queued", "queued", "queued", "queued", "error", "error"} {
		if js[i].Status != want {
			t.Errorf("row %d: %s, want %s", i, js[i].Status, want)
		}
	}
}

// What a playlist says about the videos it goes without is true of each of them.
func TestPlaylistReasons(t *testing.T) {
	const (
		private = "ERROR: [youtube] aaaaaaaaaaa: Private video. Sign in if you've been granted access to this video."
		country = "ERROR: [youtube] bbbbbbbbbbb: The uploader has not made this video available in your country"
		full    = "ERROR: unable to write data: [Errno 28] No space left on device"
		odd     = "ERROR: Postprocessing: Conversion failed!"
		adults  = "ERROR: [youtube] ccccccccccc: Sign in to confirm your age. This video may be inappropriate for some users."
	)
	for _, c := range []struct {
		name   string
		errors []string
		some   string // some videos came
		none   string // none did
	}{
		{"one", []string{private}, "1 video was skipped: private.", "1 video was skipped: private."},
		{"alike", []string{private, private}, "2 videos were skipped: private.", "2 videos were skipped: private."},
		{"each for its own reason", []string{private, country, country}, "3 videos were skipped.", "3 videos were skipped."},
		{"one not known", []string{odd, private}, "2 videos were skipped.", "2 videos were skipped."},
		{"the disk is full, then a private one", []string{full, private}, "2 videos were skipped. There's no space left on the disk. Free some up.", "There's no space left on the disk. Free some up."},
		{"a private one, then the disk is full", []string{private, full}, "2 videos were skipped. There's no space left on the disk. Free some up.", "There's no space left on the disk. Free some up."},
		{"for adults", []string{adults}, "1 video was skipped. " + explain(adults), explain(adults)}, // begins so that the page offers to sign in
	} {
		for _, paths := range [][]string{{"/x/Song.mp4"}, nil} {
			j := &Job{URL: "https://www.youtube.com/playlist?list=PLabc", List: true, Options: Options{Mode: "video"}, paths: paths}
			for i, line := range c.errors {
				onLine(j, fmt.Sprintf("[download] Downloading item %d of 9", i+1))
				onLine(j, line)
			}
			got, want := j.verdict(os.ErrInvalid, false), c.none
			if paths != nil {
				got, want = got+j.Error, c.some // (done, with a note)
			}
			if got != want {
				t.Errorf("%s, %d videos came: %q, want %q", c.name, len(paths), got, want)
			}
		}
	}
	// The playlist itself: no video of it was tried.
	j := &Job{URL: "https://www.youtube.com/playlist?list=PLabc", List: true}
	onLine(j, "ERROR: [youtube:tab] PLabc: YouTube said: The playlist does not exist.")
	if got := j.verdict(os.ErrInvalid, false); got != "This playlist is private or was removed." {
		t.Errorf("no such playlist: %q", got)
	}
}

// The browser the sign-in comes from was uninstalled: every download failed until the person signed
// out. Now the sign-in is forgotten, and the download and the look go on without.
func TestBrowserGone(t *testing.T) {
	const gone = `case " $* " in *" --cookies-from-browser "*) echo "ERROR: could not find firefox cookies database in '/home/me/.mozilla/firefox'" >&2; exit 1 ;; esac
`
	_, runs := standIn(t, gone+`sleep 0.2; touch "$home/$n.mp4"; say "FILE|$home/$n.mp4"`)
	os.WriteFile(signinFile(), []byte("firefox\n"), 0o644)
	js := add("https://www.youtube.com/watch?v=aaaaaaaaaaa", "https://www.youtube.com/watch?v=bbbbbbbbbbb")
	until(t, "both done", func() bool { return is(js[0], "done")() && is(js[1], "done")() })
	if got := runs(); len(got) != 4 {
		t.Errorf("each once more, without the sign-in: %q", got)
	}
	if signedIn() || !strings.Contains(fmt.Sprint(loginState()["msg"]), "sign-in from your browser") {
		t.Errorf("the page isn't told that the sign-in is gone: %v", loginState())
	}

	asked := standInYtdlp(t, gone+`echo '{"id":"dQw4w9WgXcQ","title":"T"}'`)
	os.WriteFile(signinFile(), []byte("firefox\n"), 0o644)
	if f := inspect("https://www.youtube.com/watch?v=dQw4w9WgXcQ"); f.Title != "T" || f.Error != "" {
		t.Errorf("the look: %+v", f)
	}
	if got := asked(); len(got) != 2 || slices.Contains(got[1], "--cookies-from-browser") {
		t.Errorf("the look asked %q", got)
	}
}

// The line about it is read just after ✕: the row stays stopped, it doesn't go again without the sign-in.
func TestBrowserGoneStopped(t *testing.T) {
	_, runs := standIn(t, `touch "$0.up"; while [ ! -e "$0.go" ]; do sleep 0.01; done; exit 1`)
	os.WriteFile(signinFile(), []byte("firefox\n"), 0o644)
	j := add("https://www.youtube.com/watch?v=aaaaaaaaaaa")[0]
	until(t, "it runs", func() bool { return fileExists(tools.ytdlp + ".up") })
	mu.Lock()
	j.Status, j.Stopped, j.byHand = "cancelled", true, true // (what cancelJob does, but the line is on its way)
	onLine(j, "ERROR: could not find firefox cookies database in '/home/me/.mozilla/firefox'")
	mu.Unlock()
	os.WriteFile(tools.ytdlp+".go", nil, 0o644)
	over(t)
	if n := len(runs()); j.Status != "cancelled" || n != 1 {
		t.Errorf("stopped by hand, and it's %s after %d runs", row(j), n)
	}
}

// Its words for a browser's cookies it can't read; a video about them isn't one.
func TestBrowserLost(t *testing.T) {
	for line, want := range map[string]bool{
		"ERROR: could not find firefox cookies database in 'mozilla/firefox', '/home/me/.mozilla/firefox'":               true,
		`ERROR: could not find brave cookies database in "BraveSoftware/Brave-Browser"`:                                  true,
		"ERROR: Could not copy Chrome cookie database. See  https://github.com/yt-dlp/yt-dlp/issues/7271  for more info": true,
		"ERROR: Failed to decrypt with DPAPI. See  https://github.com/yt-dlp/yt-dlp/issues/10927  for more info":         true,
		"ERROR: file is not a database": true,
		"ERROR: [Errno 13] Permission denied: '/home/me/.mozilla/firefox/abc.default/cookies.sqlite'":                         true,
		"ERROR: [Errno 13] Permission denied: 'C:\\Users\\me\\AppData\\Local\\Vivaldi\\User Data\\Default\\Network\\Cookies'": true,
		"ERROR: unable to open for writing: [Errno 13] Permission denied: '/music/Cookies.webm.part'":                         false,
		"ERROR: [youtube] a: Sign in to confirm your age. Use --cookies-from-browser or --cookies for the authentication":     false,
	} {
		if got := browserLostRe.MatchString(line); got != want {
			t.Errorf("%v: %s", got, line)
		}
	}
}
