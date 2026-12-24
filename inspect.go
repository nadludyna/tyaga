package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// What a link is, looked up before downloading it: the page shows it on the link's card
// (a picture, the title, what's in it) and offers only the options that make sense for it,
// already set the sensible way: "split into tracks" for an album uploaded as one video,
// "cut the ads" when SponsorBlock knows of ads in it, the qualities the video really has.
type Facts struct {
	Kind      string           `json:"kind"` // "video"; "list": a playlist or a channel; "inlist": a video inside a playlist
	ID        string           `json:"id"`
	Title     string           `json:"title"`
	Channel   string           `json:"channel"`
	Duration  float64          `json:"duration"`
	Thumb     string           `json:"thumb"`
	Chapters  int              `json:"chapters"`
	Parts     []Part           `json:"parts,omitempty"` // the chapters themselves: picked in the card's Fragment
	Music     bool             `json:"music"`           // YouTube Music, an artist's "- Topic" channel, or the Music category
	Heights   []int            `json:"heights"`         // the qualities there are ("1080" for 1080p), biggest first
	ListTitle string           `json:"listTitle"`
	ListCount int              `json:"listCount"`
	ListMore  bool             `json:"listMore,omitempty"` // there are more than ListCount, nobody knows how many (a big channel)
	Mix       bool             `json:"mix,omitempty"`      // the list is a YouTube Mix, which never ends: ListCount is how many of it are taken
	Entries   []Entry          `json:"entries,omitempty"`  // a playlist's videos, for picking some (up to maxPick)
	Ads       int              `json:"ads"`                // SponsorBlock: sponsor, self-promotion and "subscribe!" bits; -1: it didn't answer
	AdsSec    float64          `json:"adsSec"`             // how long they are together
	Offtopic  float64          `json:"offtopic"`           // how long the parts without music are together
	Sizes     map[string]int64 `json:"sizes,omitempty"`    // how big each download of it would be (size.go)
	Live      bool             `json:"live"`               // it's on air right now
	Stop      string           `json:"stop"`               // why it can't be downloaded at all, a sentence for the card; "" = it can
	Error     string           `json:"error,omitempty"`    // "not ready", "couldn't look it up": nothing is known, it may still download
}

// Entry is one video of a playlist, in the playlist's order (its number is its place, from 1):
// the page lets the user untick some (Options.Items).
type Entry struct {
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Dur   float64 `json:"dur,omitempty"`
	Gone  bool    `json:"gone,omitempty"` // private or deleted: there's nothing to download
}

// maxPick: a longer playlist (a channel with thousands of videos) is taken whole; picking by
// hand from it isn't something anyone does, and its list would be a big answer for every look.
const maxPick = 500

// Part is one chapter of a video: where it starts and ends, in seconds, and its name.
type Part struct {
	Title string  `json:"title"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

var (
	factsMu    sync.Mutex
	factsCache = map[string]Facts{}        // by link (readLink's form): pasting the same one again answers at once
	looks      = map[string]func() Facts{} // the looks under way, by link too: who asks meanwhile waits for the same answer
)

// inspect says what the link is: what's known about it already, or what a look at it finds. One
// look at a time for a link: a download can need it while the page's own is still going (findAlbum).
func inspect(link string) Facts {
	l := readLink(link)
	if l.stop != "" {
		return Facts{Stop: l.stop}
	}
	factsMu.Lock()
	f, ok := factsCache[l.url]
	look := looks[l.url]
	if !ok && look == nil {
		look = sync.OnceValue(func() Facts {
			defer func() { factsMu.Lock(); delete(looks, l.url); factsMu.Unlock() }()
			return lookAt(link)
		})
		looks[l.url] = look
	}
	factsMu.Unlock()
	if !ok {
		return look()
	}
	if f.Ads < 0 { // SponsorBlock was silent then: only it is asked again
		if parts, answered := sponsorsAgain(f.ID); answered {
			f.mark(parts, true)
		}
	}
	return f
}

// sponsorsAgain asks SponsorBlock about a video it was silent about, and puts its answer into every look at
// that video: its link may have been written in several ways.
func sponsorsAgain(id string) (parts []marked, answered bool) {
	if parts, answered = sponsorSegments(id); !answered {
		return nil, false
	}
	factsMu.Lock()
	defer factsMu.Unlock()
	for link, f := range factsCache {
		if f.ID == id && f.Ads < 0 {
			f.mark(parts, true)
			factsCache[link] = f
		}
	}
	return parts, true
}

// lookAt looks the link up with yt-dlp (no download) and asks SponsorBlock about ads.
// A playlist is looked up flat (only its list, which is quick). A video inside a playlist
// is looked up twice at once: the video, and how many there are in its playlist.
func lookAt(link string) (f Facts) {
	l := readLink(link)
	fixed, list, mix := classify(l.url, false)
	if l.ask != "" {
		fixed = l.ask
	}
	inList := !list && strings.Contains(l.url, "list=")
	if list {
		f = lookupList(fixed, mix)
		f.Kind = "list"
		if l.name != "" && strings.HasPrefix(f.ID, "UC") { // YouTube has said whose name it is
			factsMu.Lock()
			oldNames[strings.ToLower(l.name)] = f.ID
			factsMu.Unlock()
			l = readLink(link)
		}
	} else {
		var lf Facts
		var wg sync.WaitGroup
		// SponsorBlock is asked at the same time as yt-dlp, with the id from the link itself: one
		// after the other added its answer time to every preview.
		var parts []marked
		var answered bool
		if l.id != "" {
			wg.Add(1)
			go func() { defer wg.Done(); parts, answered = sponsorSegments(l.id) }()
		}
		if inList {
			wg.Add(1)
			go func() {
				defer wg.Done()
				full, _, mix := classify(l.url, true)
				lf = lookupList(full, mix)
			}()
		}
		f = lookup(fixed, "--no-playlist")
		wg.Wait()
		f.Kind = "video"
		if inList && lf.Error == "" && lf.ListCount > 1 {
			f.Kind, f.ListTitle, f.ListCount, f.ListMore, f.Mix, f.Entries = "inlist", lf.ListTitle, lf.ListCount, lf.ListMore, lf.Mix, lf.Entries
		}
		if f.Error == "" && f.Stop == "" && f.ID != "" {
			if f.ID != l.id { // the link didn't show its id plainly
				parts, answered = sponsorSegments(f.ID)
			}
			f.mark(parts, answered)
		}
	}
	if u, err := url.Parse(l.url); err == nil && u.Host == "music.youtube.com" {
		f.Music = true
	}
	// A failed look is tried again next time, and so is a stopped one: a premiere starts, a stream
	// ends, the person signs in.
	if f.Error == "" && f.Stop == "" {
		factsMu.Lock()
		factsCache[l.url] = f
		factsMu.Unlock()
	}
	return f
}

// videoID: a YouTube video's id as the link shows it (watch?v=, youtu.be/, shorts/, live/), or "".
func videoID(link string) string { return readLink(link).id }

// peek: a video's title and channel from YouTube's oEmbed (a small public answer, well under
// a second), so its preview has them while yt-dlp, which takes seconds just to start, finds
// the rest. Nothing for other sites or when there's no answer.
func peek(link string) Facts {
	id := videoID(link)
	if id == "" || os.Getenv("TYAGA_SPONSORBLOCK") == "fake" { // (the stand has no network)
		return Facts{}
	}
	c := http.Client{Timeout: 4 * time.Second}
	resp, err := c.Get("https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape("https://www.youtube.com/watch?v="+id))
	if err != nil {
		return Facts{}
	}
	defer resp.Body.Close()
	var o struct {
		Title      string `json:"title"`
		AuthorName string `json:"author_name"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&o) != nil {
		return Facts{}
	}
	return Facts{ID: id, Title: o.Title, Channel: strings.TrimSuffix(o.AuthorName, " - Topic")}
}

// askYtdlp runs yt-dlp -J on a link: everything about it as JSON, nothing downloaded. signedIn:
// with the YouTube sign-in, if there is one. said is yt-dlp's own error, if it ended with one.
func askYtdlp(link string, signedIn bool, extra ...string) (out []byte, said string, err error) {
	args := append(cacheArgs(), "--ignore-config", "--no-plugin-dirs", "--no-warnings", "--skip-download",
		"-J", "--socket-timeout", "15", "--encoding", "utf-8")
	args = append(append(args, extra...), denoArgs()...)
	if b := browserSource(); signedIn && b != "" {
		args = append(args, "--cookies-from-browser", b)
	} else if signedIn {
		if c, done := cookieRun(); c != "" {
			args = append(args, "--cookies", c)
			defer done()
		}
	}
	cmd, over := askingYtdlp(append(args, "--", link)...) // "--" so the link can't be taken for an option
	defer over()
	out, err = cmd.Output()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		said = lastError(string(failed.Stderr))
		if forgetBrowser(args, said) {
			return askYtdlp(link, signedIn, extra...)
		}
		err = fmt.Errorf("%w: %s", err, said) // for the log
	}
	return out, said, err
}

// lastError: the last error in what yt-dlp wrote, as one line. It can go on after the line with
// ERROR: a country block says next where the video is shown, and advises a VPN.
func lastError(stderr string) string {
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	from := len(lines) - 1
	for i := from; i >= 0; i-- {
		if strings.HasPrefix(lines[i], "ERROR") {
			from = i
			break
		}
	}
	return strings.Join(strings.Fields(strings.Join(lines[from:], " ")), " ")
}

// stops: what a failed download says (explain) when there's nothing to download, as things are now.
// The rest (no connection, YouTube's limits, an error not seen before) may be gone in a moment, so
// the card says only that it couldn't look, and Download still tries.
var stops = []string{saidPrivate, saidGone, saidNoList, saidNoChan, saidNoTab, saidMembers, saidPremium, saidPaid, saidLocked, saidCountry, saidUpcoming,
	saidSignIn, saidRobot, saidAdults, saidBrowser, saidNoPage, saidNothing, cutLink}

// stopFor: why nothing can be downloaded at the link, from yt-dlp's error; "" when that isn't certain.
func stopFor(link, said string) string {
	if why := (&Job{URL: link}).why(said); slices.Contains(stops, why) {
		return why
	}
	return ""
}

// lookupList looks a playlist or a channel up: its name, how many videos it has and which. YouTube
// gives a long list in pieces, one after another, so only as many videos are asked for as the card
// needs: the ones a mix is taken with, or one more than can be picked by hand, to see that there
// are more. The whole of a real mix took 32 s, and a news channel's list more than 58 s.
func lookupList(link string, mix bool) Facts {
	first := maxPick + 1
	if mix {
		first = mixLimit
	}
	f := lookup(link, "--flat-playlist", "--yes-playlist", "--playlist-end", strconv.Itoa(first))
	switch {
	case mix: // another one at every look, so there's nothing to pick from
		f.Mix, f.ListCount, f.Entries = true, min(f.ListCount, mixLimit), nil
	case f.ListCount == first: // a channel's list doesn't say how long it is
		f.ListMore, f.ListCount = true, maxPick
	}
	return f
}

// lookup finds out everything yt-dlp can say about the link; as: as a single video or a list.
func lookup(link string, as ...string) Facts {
	if !tools.ready() {
		return Facts{Error: "not ready"}
	}
	out, said, err := askYtdlp(link, true, as...)
	if err != nil {
		logf("Look-up: %v", err)
		if why := stopFor(link, said); why != "" {
			return Facts{Stop: why}
		}
		return Facts{Error: "couldn't look it up"}
	}
	var v struct {
		ID         string
		Title      string
		FullTitle  string `json:"fulltitle"`
		Channel    string
		Uploader   string
		Duration   float64
		Thumbnail  string
		Categories []string
		Chapters   []struct {
			Title     string
			StartTime float64 `json:"start_time"`
			EndTime   float64 `json:"end_time"`
		}
		Formats       []format
		Entries       []json.RawMessage
		PlaylistCount int    `json:"playlist_count"`
		LiveStatus    string `json:"live_status"`
	}
	var odd *json.UnmarshalTypeError // a site's number that isn't one ("quality": "npoplus"): only that one stays unread
	if err := json.Unmarshal(out, &v); err != nil && !errors.As(err, &odd) {
		logf("Look-up: yt-dlp's answer: %v", err)
		return Facts{Error: "couldn't look it up"}
	}
	f := Facts{ID: v.ID, Title: v.Title, Channel: v.Channel, Duration: v.Duration, Thumb: v.Thumbnail, Chapters: len(v.Chapters)}
	for i, c := range v.Chapters {
		end := c.EndTime
		if end <= c.StartTime { // not given: up to the next chapter, or the end of the video
			end = v.Duration
			if i+1 < len(v.Chapters) {
				end = v.Chapters[i+1].StartTime
			}
		}
		f.Parts = append(f.Parts, Part{Title: c.Title, Start: c.StartTime, End: end})
	}
	if f.Channel == "" {
		f.Channel = v.Uploader
	}
	f.Music = slices.Contains(v.Categories, "Music") || strings.HasSuffix(f.Channel, " - Topic")
	if slices.Contains(as, "--flat-playlist") {
		f.ListTitle, f.ListCount = listName(v.Title, link), max(v.PlaylistCount, len(v.Entries))
		f.Entries = listEntries(v.Entries)
		if f.Thumb == "" { // its first video's, which a list too long to be picked from (no Entries) shows too
			f.Thumb = firstPicture(listEntries(v.Entries[:min(len(v.Entries), maxPick)]), nil)
		}
	} else {
		f.Heights, f.Sizes = heights(v.Formats), sizes(v.Formats, v.Duration)
	}
	switch v.LiveStatus {
	case "is_live": // there's no end to download it to yet, and buildArgs leaves such out of a list
		f.Live, f.Stop = true, saidLive
		if v.FullTitle != "" { // yt-dlp adds the time it is now to a stream's title, not to this one
			f.Title = v.FullTitle
		}
	case "is_upcoming":
		f.Stop = saidUpcoming
	}
	return f
}

// listName: yt-dlp calls a channel's list "BBC News - Videos", in English whatever the window's
// language; here it's called what the channel is.
func listName(title, link string) string {
	if u, err := url.Parse(link); err == nil && strings.HasSuffix(strings.TrimSuffix(u.Path, "/"), "/videos") {
		return strings.TrimSuffix(title, " - Videos")
	}
	return title
}

// listEntries: a flat playlist's videos as the page shows them for picking; none past maxPick.
func listEntries(raw []json.RawMessage) []Entry {
	if len(raw) < 2 || len(raw) > maxPick {
		return nil
	}
	var es []Entry
	for _, r := range raw {
		var e struct {
			ID           string
			Title        string
			Duration     float64
			Availability string
		}
		json.Unmarshal(r, &e)
		gone := e.Availability == "private" || e.Title == "[Private video]" || e.Title == "[Deleted video]"
		es = append(es, Entry{ID: e.ID, Title: e.Title, Dur: e.Duration, Gone: gone})
	}
	return es
}

var sponsorBlock = "https://sponsor.ajay.app"

// marked is a part of a video that people marked in SponsorBlock: from and to, in seconds, and
// how long the video was then.
type marked struct {
	Segment       [2]float64
	Category      string
	VideoDuration float64
}

// sponsorSegments asks SponsorBlock (the same service yt-dlp uses to cut them) for the ads and the
// parts without music marked in the video. answered is false when it was silent: there may be some, and
// it's asked again before the download (findAds).
func sponsorSegments(id string) (parts []marked, answered bool) {
	if os.Getenv("TYAGA_SPONSORBLOCK") == "fake" { // the test stand: ids with SPON in them have ads
		if strings.Contains(id, "SPON") {
			parts = []marked{{Segment: [2]float64{0, 50}, Category: "sponsor"}, {Segment: [2]float64{60, 90}, Category: "interaction"}}
		}
		return parts, true
	}
	q := url.Values{"videoID": {id}, "categories": {`["sponsor","selfpromo","interaction","music_offtopic"]`}}
	c := http.Client{Timeout: 6 * time.Second}
	resp, err := c.Get(sponsorBlock + "/api/skipSegments?" + q.Encode())
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound { // its way to say that nothing is marked
		return nil, true
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&parts) != nil {
		return nil, false
	}
	return parts, true
}

// mark sets what there is to cut out of the video, as yt-dlp will: a part marked when the video had
// another length doesn't count, and where two overlap the time counts once.
func (f *Facts) mark(parts []marked, answered bool) {
	f.Ads, f.AdsSec, f.Offtopic = 0, 0, 0
	if !answered {
		f.Ads = -1
		return
	}
	var all, ads [][2]float64
	for _, p := range parts {
		off := math.Abs(f.Duration - p.VideoDuration)
		if p.VideoDuration > 0 && off >= 1 && (off >= 5 || off/(p.Segment[1]-p.Segment[0]) >= 0.05) { // yt-dlp's rule (duration_filter)
			continue
		}
		all = append(all, p.Segment)
		if p.Category != "music_offtopic" {
			ads = append(ads, p.Segment)
		}
	}
	f.Ads, f.AdsSec = len(ads), together(ads)
	f.Offtopic = together(all) - f.AdsSec
}

// together: how long the parts are, with what they share counted once.
func together(parts [][2]float64) (sec float64) {
	slices.SortFunc(parts, func(a, b [2]float64) int { return cmp.Compare(a[0], b[0]) })
	end := 0.0
	for _, p := range parts {
		sec += max(0, p[1]-max(p[0], end))
		end = max(end, p[1])
	}
	return sec
}
