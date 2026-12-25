package app

import (
	"bytes"
	"fmt"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeCatalogues stands in for MusicBrainz, its Cover Art Archive and Apple's catalogue.
// MusicBrainz has Echo Point Nova OST twice (89 and 92 tracks; only the release group has the
// picture, as in the real one), an album of the same name by Various Artists, and "My
// favourites" by someone, with songs nobody downloaded. MusicBrainz is busy (503) once.
func fakeCatalogues(t *testing.T) (pic []byte, asked func() []string) {
	t.Helper()
	var b bytes.Buffer
	jpeg.Encode(&b, picture(40, 40, 0, color.RGBA{200, 0, 0, 255}), nil)
	pic = b.Bytes()
	var mu sync.Mutex
	var log []string
	busy := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		log = append(log, r.URL.String())
		mu.Unlock()
		q := r.URL.Query().Get("query")
		switch {
		case r.URL.Path == "/ws/2/release/" && busy:
			busy = false
			http.Error(w, "busy", 503)
		case r.URL.Path == "/ws/2/release/" && strings.Contains(q, "echo point nova"):
			fmt.Fprint(w, `{"releases":[
				{"id":"va","title":"Echo Point Nova OST","artist-credit":[{"name":"Various Artists"}],"release-group":{"id":"g0"}},
				{"id":"r89","title":"Echo Point Nova OST","artist-credit":[{"name":"Floating Door"}],"release-group":{"id":"g1"}},
				{"id":"r92","title":"Echo Point Nova OST","artist-credit":[{"name":"Floating Door"}],"release-group":{"id":"g1"}}]}`)
		case r.URL.Path == "/ws/2/release/" && strings.Contains(q, "my favourites"):
			fmt.Fprint(w, `{"releases":[{"id":"fav","title":"My Favourites","artist-credit":[{"name":"Someone"}],"release-group":{"id":"g2"}}]}`)
		case r.URL.Path == "/ws/2/release/r89":
			fmt.Fprint(w, `{"artist-credit":[{"name":"Floating Door"}],"media":[{"tracks":[{"title":"Amethyst"},{"title":"Apogee"}]}]}`)
		case r.URL.Path == "/ws/2/release/r92":
			fmt.Fprint(w, `{"artist-credit":[{"name":"Floating Door"}],"media":[{"tracks":[{"title":"Amethyst"},{"title":"Apogee"},{"title":"Ultra Violence"},{"title":"01"}]}]}`)
		case r.URL.Path == "/ws/2/release/fav":
			fmt.Fprint(w, `{"artist-credit":[{"name":"Someone"}],"media":[{"tracks":[{"title":"Other Song"},{"title":"Another"}]}]}`)
		case r.URL.Path == "/caa/release-group/g1/front-1200":
			w.Write(pic)
		case r.URL.Path == "/search", r.URL.Path == "/lookup":
			fmt.Fprint(w, `{"results":[]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	saved := []string{musicBrainzURL, coverArtURL, itunesURL}
	savedGap := mbGap
	musicBrainzURL, coverArtURL, itunesURL, mbGap = srv.URL+"/ws/2", srv.URL+"/caa", srv.URL+"/search", time.Millisecond
	albumCache = sync.Map{}
	t.Cleanup(func() {
		musicBrainzURL, coverArtURL, itunesURL, mbGap = saved[0], saved[1], saved[2], savedGap
		albumCache = sync.Map{}
	})
	return pic, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), log...) }
}

// TestMatchAlbum: a fan's upload of a soundtrack finds the real album, its artist, its names
// for the tracks and its cover; a playlist that only shares an album's name finds nothing.
func TestMatchAlbum(t *testing.T) {
	pic, asked := fakeCatalogues(t)
	titles := []string{"Amethyst", "Apogee", "ultra violence", "1"}
	a := matchAlbum("Echo Point Nova OST", titles)
	if a == nil {
		t.Fatalf("no album found; asked %v", asked())
	}
	if a.Artist != "Floating Door" || a.Title != "Echo Point Nova OST" || len(a.Tracks) != 4 {
		t.Errorf("found %q - %q with %d tracks, want Floating Door - Echo Point Nova OST with 4 (the release with all of them)", a.Artist, a.Title, len(a.Tracks))
	}
	for in, want := range map[string]string{"ultra violence": "Ultra Violence", "1": "01", "Amethyst": "Amethyst"} {
		if got, ok := a.track(in); !ok || got != want {
			t.Errorf("track(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if _, ok := a.track("Not On It"); ok {
		t.Errorf("a track that isn't on the album was found on it")
	}
	if !bytes.Equal(a.Cover(), pic) {
		t.Errorf("no cover from the release group")
	}
	for _, u := range asked() {
		if strings.Contains(u, "/release/va") {
			t.Errorf("looked into an album by Various Artists: %s", u)
		}
	}
	// "Echo Point Nova (Original Soundtrack)" is the same album; a playlist named like an album
	// whose songs weren't downloaded is not.
	if a := matchAlbum("Echo Point Nova (Original Soundtrack)", titles[:2]); a == nil || a.Artist != "Floating Door" {
		t.Errorf("the same album under another kind of name was not found")
	}
	if a := matchAlbum("My favourites", []string{"Song A", "Song B", "Other Song"}); a != nil {
		t.Errorf("a playlist got the artist of an album that only shares its name: %q", a.Artist)
	}
	if a := matchAlbum("Echo Point Nova OST", []string{"Amethyst", "X", "Y", "Z"}); a != nil {
		t.Errorf("one track in four is not enough to say it's that album")
	}
}

// TestAlbumFor: which name the album is looked up by.
func TestAlbumFor(t *testing.T) {
	fakeCatalogues(t)
	// A playlist: its name.
	list := []song{{Title: "Amethyst", Artist: "Echo Point Nova OST", List: "Echo Point Nova OST"}, {Title: "Apogee", Artist: "Echo Point Nova OST", List: "Echo Point Nova OST"}}
	if a := albumFor(list); a == nil || a.Artist != "Floating Door" {
		t.Errorf("a playlist named after the album: not found")
	}
	// Someone's own playlist of the soundtrack: the album's name in front of the titles.
	mine := []song{{Title: "Amethyst", Artist: "Echo Point Nova OST", List: "for the road"}, {Title: "Apogee", Artist: "Echo Point Nova OST", List: "for the road"}}
	if a := albumFor(mine); a == nil || a.Artist != "Floating Door" {
		t.Errorf("a playlist of the soundtrack under another name: not found")
	}
	// One song: only when the name in front says it's a soundtrack.
	if a := albumFor([]song{{Title: "Amethyst", Artist: "Echo Point Nova OST"}}); a == nil {
		t.Errorf("a single track of a soundtrack: not found")
	}
	if a := albumFor([]song{{Title: "Amethyst", Artist: "Echo Point Nova"}}); a != nil {
		t.Errorf("a single song looked up as an album without saying it's one")
	}
	// YouTube Music named the album: that's the one, nothing to look up.
	ytm := []song{{Title: "Amethyst", Artist: "Floating Door", Album: "Echo Point Nova OST", List: "Echo Point Nova OST"}, {Title: "Apogee", Artist: "Floating Door", Album: "Echo Point Nova OST", List: "Echo Point Nova OST"}}
	if a := albumFor(ytm); a != nil {
		t.Errorf("an album YouTube Music named was looked up again")
	}
}

// TestSoundtrackArtist: with no album found, a soundtrack playlist's song guessed to be by the
// channel that uploaded it is by the soundtrack; an artist from the title stays.
func TestSoundtrackArtist(t *testing.T) {
	cases := []struct {
		s    song
		want string
	}{
		{song{Title: "Amethyst", Artist: "VideoGameGut5", Uploader: "VideoGameGut5", List: "Echo Point Nova OST"}, "Echo Point Nova OST"},
		{song{Title: "Amethyst", Artist: "", Uploader: "VideoGameGut5", List: "Echo Point Nova OST"}, "Echo Point Nova OST"},
		{song{Title: "Amethyst", Artist: "Floating Door", Uploader: "VideoGameGut5", List: "Echo Point Nova OST"}, ""},
		{song{Title: "Hello", Artist: "Adele", Uploader: "Adele", List: "Best of 2015"}, ""},
	}
	for _, c := range cases {
		if got := soundtrackArtist(c.s); got != c.want {
			t.Errorf("soundtrackArtist(%+v) = %q, want %q", c.s, got, c.want)
		}
	}
}

// TestRetitle: a real MP3 gets the album's names in its tags and its file name, keeping the
// rest (the track number, the cover).
func TestRetitle(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe is not installed")
	}
	tools.ffmpeg = ffmpeg
	dir := t.TempDir()
	mk := func(name string) string {
		p := filepath.Join(dir, name)
		if out, err := exec.Command(ffmpeg, "-v", "error", "-y", "-f", "lavfi", "-i", "sine=d=1", "-metadata", "artist=Echo Point Nova OST",
			"-metadata", "title=ultra violence", "-metadata", "track=7", p).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return p
	}
	tags := func(p string) string {
		out, _ := exec.Command(ffprobe, "-v", "error", "-show_entries", "format_tags=artist,album_artist,album,title,track", "-of", "default=nw=1", p).Output()
		return strings.ToLower(string(out))
	}
	s := retitle("", song{Filepath: mk("007 - ultra violence.mp3"), Title: "ultra violence"}, "Floating Door", "Ultra Violence", "Echo Point Nova OST", true)
	if filepath.Base(s.Filepath) != "007 - Ultra Violence.mp3" {
		t.Errorf("playlist file renamed to %q", filepath.Base(s.Filepath))
	}
	got := tags(s.Filepath)
	for _, want := range []string{"tag:artist=floating door", "tag:album_artist=floating door", "tag:album=echo point nova ost", "tag:title=ultra violence", "tag:track=7"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
	s = retitle("", song{Filepath: mk("Echo Point Nova OST - ultra violence.mp3")}, "Floating Door", "Ultra Violence", "Echo Point Nova OST", true)
	if filepath.Base(s.Filepath) != "Floating Door - Ultra Violence.mp3" {
		t.Errorf("single file renamed to %q", filepath.Base(s.Filepath))
	}
	// A cut piece keeps its name (the times are in it).
	p := mk("Echo Point Nova OST - ultra violence (0_10-0_20).mp3")
	if s := retitle("", song{Filepath: p}, "Floating Door", "Ultra Violence", "", false); s.Filepath != p {
		t.Errorf("a file that mustn't be renamed was: %q", s.Filepath)
	}
	if _, err := os.Stat(p); err != nil {
		t.Errorf("the file is gone: %v", err)
	}
}

// TestLiveAlbum asks the real MusicBrainz about a fan's upload of a soundtrack (the playlist
// PLSaqatgfAMp3AKCD344q2waVX4vOKjkt2, "Echo Point Nova OST" by VideoGameGut5).
// Off by default (needs the internet): TYAGA_LIVE=1 go test ./app -run Live -v
func TestLiveAlbum(t *testing.T) {
	if os.Getenv("TYAGA_LIVE") == "" {
		t.Skip("set TYAGA_LIVE=1 to ask the real catalogue")
	}
	a := matchAlbum("Echo Point Nova OST", []string{"Amethyst", "Ancestors of Nova", "Anselmo", "ultra violence", "1", "xylem"})
	if a == nil {
		t.Fatal("Echo Point Nova OST not found")
	}
	t.Logf("%s - %s, %d tracks", a.Artist, a.Title, len(a.Tracks))
	if a.Artist != "Floating Door" {
		t.Errorf("artist %q, want Floating Door", a.Artist)
	}
	if a.art == nil {
		t.Errorf("no way to its cover")
	}
}

// TestSongArtist: a song uploaded by someone's channel, known by its name and length. The
// catalogue has the original by The Weeknd on three releases and two covers close in length.
func TestSongArtist(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("term") {
		case "Blinding Lights":
			fmt.Fprint(w, `{"results":[
				{"artistName":"The Weeknd","trackName":"Blinding Lights","trackTimeMillis":200046},
				{"artistName":"Lullapop","trackName":"Blinding Lights","trackTimeMillis":198944},
				{"artistName":"The Weeknd","trackName":"Blinding Lights","trackTimeMillis":200046},
				{"artistName":"Vitamin String Quartet","trackName":"Blinding Lights","trackTimeMillis":201787},
				{"artistName":"The Weeknd","trackName":"Blinding Lights (Remix)","trackTimeMillis":200000},
				{"artistName":"The Weeknd","trackName":"Blinding Lights","trackTimeMillis":200046}]}`)
		case "Same Name":
			fmt.Fprint(w, `{"results":[{"artistName":"One","trackName":"Same Name","trackTimeMillis":180000},{"artistName":"Two","trackName":"Same Name","trackTimeMillis":180500}]}`)
		default:
			fmt.Fprint(w, `{"results":[]}`)
		}
	}))
	defer srv.Close()
	saved := itunesURL
	itunesURL = srv.URL + "/search"
	songArtistCache = sync.Map{}
	defer func() { itunesURL = saved; songArtistCache = sync.Map{} }()
	cases := []struct {
		title, guess string
		sec          float64
		want         string
	}{
		{"Blinding Lights", "MusicFan", 200, "The Weeknd"},
		{"Blinding Lights", "", 201, "The Weeknd"},
		{"Blinding Lights", "MusicFan", 262, ""},   // the music video, with its intro: another length
		{"Blinding Lights", "the weeknd", 200, ""}, // the channel is the artist
		{"Same Name", "MusicFan", 180, ""},         // two artists, one release each: unclear
		{"Nothing Like It", "MusicFan", 180, ""},
	}
	for _, c := range cases {
		if got := songArtist(c.title, c.sec, c.guess); got != c.want {
			t.Errorf("songArtist(%q, %v, %q) = %q, want %q", c.title, c.sec, c.guess, got, c.want)
		}
	}
	if !byChannel(song{Artist: "MusicFan", Uploader: "MusicFan - Topic"}) || byChannel(song{Artist: "Adele", Uploader: "MusicFan"}) {
		t.Errorf("byChannel: the channel's name is a guess, a name from the title is not")
	}
}

// TestLiveSongArtist asks Apple's real catalogue who sings songs uploaded by someone else.
// Off by default (needs the internet): TYAGA_LIVE=1 go test ./app -run Live -v
func TestLiveSongArtist(t *testing.T) {
	if os.Getenv("TYAGA_LIVE") == "" {
		t.Skip("set TYAGA_LIVE=1 to ask the real catalogue")
	}
	for _, c := range []struct {
		title string
		sec   float64
		want  string
	}{{"Blinding Lights", 200, "The Weeknd"}, {"Hallelujah", 414, "Jeff Buckley"}, {"Digital Love", 301, "Daft Punk"}} {
		got := songArtist(c.title, c.sec, "Some Fan Channel")
		t.Logf("%s (%v s) → %q", c.title, c.sec, got)
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.title, got, c.want)
		}
	}
}
