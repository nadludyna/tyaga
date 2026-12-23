package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

// askFor is a click on Download on the page. It returns the row the page is pointed to (0: none) and
// the rows that were added.
func askFor(t *testing.T, links string, change func(*Options)) (there int, added []*Job) {
	t.Helper()
	o := Options{Mode: "video", Quality: 1080, Lang: "en"}
	if change != nil {
		change(&o)
	}
	b, _ := json.Marshal(struct {
		Text string `json:"text"`
		Options
	}{links, o})
	mu.Lock()
	n := len(jobs)
	mu.Unlock()
	answer := askPage(t, "/api/add", string(b))
	over(t)
	mu.Lock()
	defer mu.Unlock()
	id, pointed := answer["there"].(float64)
	if (answer["ok"] == true) == pointed {
		t.Errorf("%s: %v, want either ok or there", links, answer)
	}
	return int(id), slices.Clone(jobs[n:])
}

// The very same download asked for again while its row is in the list: the page is pointed to that row
// and nothing is added. With anything about it changed it's another download, and one that was
// deleted or left something out is wanted again.
func TestAskedAgain(t *testing.T) {
	_, _, runs := shelf(t, `
id=${link#*=}
echo $$ > "$home/$$.mp4"; made $id "$home/$$.mp4"
case $link in *PLskipped*) echo "ERROR: [youtube] x: Private video" >&2; exit 1 ;; esac
`)
	const video, other = "https://youtu.be/aaaaaaaaaaa", "https://www.youtube.com/watch?v=bbbbbbbbbbb"
	_, first := askFor(t, video, nil)
	_, part := askFor(t, video, func(o *Options) { o.From, o.To = "1:00", "2:00" })
	_, list := askFor(t, "https://www.youtube.com/playlist?list=PLgood", func(o *Options) {
		o.Playlist, o.Items, o.Picked = true, "1,3", []string{"ccccccccccc", "ddddddddddd"}
	})
	if len(first) != 1 || len(part) != 1 || len(list) != 1 {
		t.Fatalf("%d, %d and %d rows were added, want one each", len(first), len(part), len(list))
	}
	n := len(runs())
	for _, c := range []struct {
		what, links string
		change      func(*Options)
		want        int
	}{
		{"the same", video, nil, first[0].ID},
		{"by its other address", "https://www.youtube.com/shorts/aaaaaaaaaaa?feature=share", nil, first[0].ID},
		{"twice in one request", video + " " + video, nil, first[0].ID},
		{"with what counts only for sound", video, func(o *Options) { o.Format, o.Split = "mp3", true }, first[0].ID},
		{"the same fragment", video, func(o *Options) { o.From, o.To = "60", "02:00" }, part[0].ID},
		{"the same of the playlist, now in other places", "https://www.youtube.com/playlist?list=PLgood&si=x", func(o *Options) {
			o.Playlist, o.Items, o.Picked = true, "4,2", []string{"ddddddddddd", "ccccccccccc"}
		}, list[0].ID},
	} {
		there, added := askFor(t, c.links, c.change)
		if there != c.want || len(added) != 0 {
			t.Errorf("%s: the page is pointed to %d, %d rows were added; want %d and none", c.what, there, len(added), c.want)
		}
	}
	if len(runs()) != n {
		t.Errorf("yt-dlp was started %d times for what's there", len(runs())-n)
	}

	for _, c := range []struct {
		what, links string
		change      func(*Options)
	}{
		{"another quality", video, func(o *Options) { o.Quality = 480 }},
		{"without the ads", video, func(o *Options) { o.Sponsors = true }},
		{"the sound", video, func(o *Options) { o.Mode = "audio" }},
		{"another fragment", video, func(o *Options) { o.From, o.To = "1:00", "2:01" }},
		{"other videos of the playlist", "https://www.youtube.com/playlist?list=PLgood", func(o *Options) {
			o.Playlist, o.Items, o.Picked = true, "1,4", []string{"ccccccccccc", "eeeeeeeeeee"}
		}},
		{"as one file", "https://www.youtube.com/playlist?list=PLgood", func(o *Options) {
			o.Playlist, o.Merge, o.Items, o.Picked = true, true, "1,3", []string{"ccccccccccc", "ddddddddddd"}
		}},
	} {
		if there, added := askFor(t, c.links, c.change); there != 0 || len(added) != 1 {
			t.Errorf("%s: the page is pointed to %d, %d rows were added; want a new one", c.what, there, len(added))
		}
	}

	// One of several: the rest is added, and only the rest.
	if there, added := askFor(t, video+" "+other, nil); there != 0 || len(added) != 1 || added[0].URL != other {
		t.Errorf("one of two: pointed to %d, %d rows were added", there, len(added))
	}
	if there, added := askFor(t, other+" "+video, nil); there == 0 || there == first[0].ID || len(added) != 0 {
		t.Errorf("both: pointed to %d, %d rows were added; want the first link's row", there, len(added))
	}

	// Something was left out: this time it may work.
	_, some := askFor(t, "https://www.youtube.com/playlist?list=PLskipped", nil)
	if len(some) != 1 || some[0].Status != "done" || some[0].Error == "" {
		t.Fatalf("the playlist with a private video: %s", row(some[0]))
	}
	if there, _ := askFor(t, "https://www.youtube.com/playlist?list=PLskipped", nil); there != 0 {
		t.Error("the page is pointed to a playlist that skipped a video")
	}

	// The file is gone, or wanted in another folder.
	mu.Lock()
	path := first[0].paths[0]
	mu.Unlock()
	os.Remove(path)
	if there, added := askFor(t, video, nil); there != 0 || len(added) != 1 {
		t.Errorf("its file was deleted: pointed to %d, %d rows were added", there, len(added))
	}
	mu.Lock()
	outDir += " 2"
	mu.Unlock()
	if there, added := askFor(t, other, nil); there != 0 || len(added) != 1 {
		t.Errorf("another downloads folder: pointed to %d, %d rows were added", there, len(added))
	}
}

// The same while its row waits, downloads or was stopped: the page is pointed to it and told which.
// With another choice it's another download: the page said "Already in the list" of it, or went on with
// the old one, and the choice was lost.
func TestAskedAgainUnfinished(t *testing.T) {
	_, _, _ = looksIn(t, `echo '{"id":"'"${link#*=}"'","title":"Its title","duration":600,"channel":"Its author"}'`)
	const ads, none, waits = "https://www.youtube.com/watch?v=SPONaaaaaaa", "https://www.youtube.com/watch?v=bbbbbbbbbbb", "https://www.youtube.com/watch?v=ccccccccccc"
	const channel = "https://www.youtube.com/@someone"
	ask := func(link string, change func(*Options)) (id int, status string) {
		t.Helper()
		o := Options{Mode: "audio", Format: "mp3", Sponsors: true, Lang: "en"}
		change(&o)
		b, _ := json.Marshal(struct {
			Text string `json:"text"`
			Options
		}{link, o})
		answer := askPage(t, "/api/add", string(b))
		n, _ := answer["there"].(float64)
		status, _ = answer["status"].(string)
		return int(n), status
	}
	as := func(*Options) {}
	quick := func(o *Options) { o.Auto = true } // Download pressed before the look
	whole := func(o *Options) { o.Sponsors = false }
	inspect(ads)
	inspect(none)
	for i, c := range []struct {
		link   string
		change func(*Options)
	}{{ads, as}, {none, quick}, {waits, quick}, {channel, as}} {
		if id, _ := ask(c.link, c.change); id != 0 {
			t.Fatalf("link %d: it's pointed to row %d, want a new one", i, id)
		}
	}
	until(t, "two are downloading", func() bool { return len(procs) == 2 && !jobs[1].Auto })
	for _, c := range []struct {
		what, link string
		change     func(*Options)
		want       int
		status     string
	}{
		{"the same", ads, as, 1, "running"},
		{"by its other address", "https://youtu.be/SPONaaaaaaa", as, 1, "running"},
		{"before its look", ads, quick, 1, "running"},
		{"no ads in it, so whole", none, whole, 2, "running"},
		{"still waiting", waits, quick, 3, "queued"},
		{"still waiting, and known by now", waits, as, 3, "queued"},
		{"a channel", channel, as, 4, "queued"},
		{"a channel by the tab it's downloaded from", channel + "/videos", as, 4, "queued"},
	} {
		if id, status := ask(c.link, c.change); id != c.want || status != c.status {
			t.Errorf("%s: row %d, %q; want %d, %q", c.what, id, status, c.want, c.status)
		}
	}
	cancelJob(1)
	until(t, "it's stopped", func() bool { return procs[jobs[0]] == nil })
	if id, status := ask(ads, as); id != 1 || status != "cancelled" {
		t.Errorf("stopped: row %d, %q; want 1, cancelled", id, status)
	}
	if id, _ := ask(ads, whole); id != 0 {
		t.Errorf("with the ads left in: row %d, want a new one", id)
	}
	mu.Lock()
	outDir += " 2"
	mu.Unlock()
	if id, _ := ask(none, as); id != 0 {
		t.Errorf("another downloads folder: row %d, want a new one", id)
	}
	if id, status := ask(channel, as); id != 4 {
		t.Errorf("one that hasn't started goes to the new folder too: row %d, %q; want 4", id, status)
	}
}

// A fragment whose end is before its start was quietly downloaded as the whole video.
func TestFragmentTimes(t *testing.T) {
	_, _, runs := shelf(t, `made x "$home/Song.mp4"`)
	for _, times := range [][2]string{{"2:00", "1:00"}, {"1:00", "1:00"}, {"1:99", ""}, {"", "x"}} {
		got := askPage(t, "/api/add", fmt.Sprintf(`{"text":"https://youtu.be/aaaaaaaaaaa","from":%q,"to":%q}`, times[0], times[1]))
		if s, _ := got["error"].(string); s == "" {
			t.Errorf("from %q to %q: %v, want an error", times[0], times[1], got)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(jobs) != 0 || len(runs()) != 0 {
		t.Errorf("%d rows were added", len(jobs))
	}
}
