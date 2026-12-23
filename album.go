package main

// The real album behind a playlist. Soundtracks and albums are often uploaded track by track by
// someone who isn't the artist (a fan's channel, "VideoGameGut5"), with the album's name where
// the artist should be ("Echo Point Nova OST - Track 1 - Amethyst"). The tags then said the
// uploader or the album was the artist, and the album cover couldn't be found (cover.go looks
// it up by artist). Here the album is looked up by its name instead, in MusicBrainz first
// (it knows soundtracks and independent releases; Apple's catalogue often doesn't) and in
// Apple's catalogue next. It counts only when most of the downloaded tracks are on it: an
// album that only shares the playlist's name ("My favourites") has other songs.

import (
	"bytes"
	"encoding/json"
	"image"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	musicBrainzURL = "https://musicbrainz.org/ws/2" // variables so tests can point them elsewhere
	coverArtURL    = "https://coverartarchive.org"  // MusicBrainz's covers
	albumCache     sync.Map                         // album name → *album (nil: none found)
	mbMu           sync.Mutex                       // MusicBrainz allows one request a second
	mbLast         time.Time
	mbGap          = 1100 * time.Millisecond
)

// album: a release found by its name.
type album struct {
	Artist string
	Title  string
	Tracks []string // their names, in order
	art    func() []byte
	once   sync.Once
	cover  []byte
}

// Cover: the album's front cover, fetched the first time it's asked for (nil: none).
func (a *album) Cover() []byte {
	a.once.Do(func() {
		if a.art != nil {
			a.cover = a.art()
		}
	})
	return a.cover
}

// track finds a downloaded track on the album by its name: the album's spelling of it.
func (a *album) track(title string) (string, bool) {
	k := trackKey(title)
	if k == "" {
		return "", false
	}
	for _, t := range a.Tracks {
		if trackKey(t) == k {
			return t, true
		}
	}
	return "", false
}

// trackKey makes track names comparable: "Ultra Violence" and "ultra violence", "01" and "1".
func trackKey(s string) string {
	s = norm(s)
	if n, err := strconv.Atoi(s); err == nil {
		return strconv.Itoa(n)
	}
	return s
}

// soundtrackRe: words that say a name is an album of music for something, not an artist.
var soundtrackRe = regexp.MustCompile(`(?i)\b(ost|o\.s\.t\.?|soundtrack|original score|score|саундтрек)\b`)

// albumCore is an album's name without what kind of album it is: "Echo Point Nova OST",
// "Echo Point Nova (Original Soundtrack)" and "Echo Point Nova Soundtrack" are one album.
func albumCore(s string) string {
	words := strings.Fields(norm(s))
	var keep []string
	for _, w := range words {
		switch w {
		case "ost", "o", "s", "t", "original", "soundtrack", "score", "official", "game", "complete", "full", "саундтрек", "album":
			continue
		}
		keep = append(keep, w)
	}
	return strings.Join(keep, " ")
}

// matchAlbum looks up the album called name and returns it if most of the titles (the
// downloaded tracks) are on it, at least two of them; with a single title, that one must be.
// nil when there's no such album, or no internet.
func matchAlbum(name string, titles []string) *album {
	core := albumCore(name)
	if core == "" || len(titles) == 0 {
		return nil
	}
	var cands []*album
	if v, ok := albumCache.Load(core); ok {
		cands = v.([]*album)
	} else {
		cands = append(mbAlbums(name, core), itunesAlbums(core)...)
		if len(cands) > 0 { // none may be no internet: asked again next time
			albumCache.Store(core, cands)
		}
	}
	need := 1
	if len(titles) > 1 {
		need = max(2, len(titles)/2+1)
	}
	var best *album
	bestN := 0
	for _, a := range cands {
		n := 0
		for _, t := range titles {
			if _, ok := a.track(t); ok {
				n++
			}
		}
		// More of the tracks on it wins; the first found (MusicBrainz, the best match) on a tie.
		if n >= need && n > bestN {
			best, bestN = a, n
		}
	}
	return best
}

// mb asks MusicBrainz, no faster than it allows; it says "busy" (503) when asked too often.
func mb(path string) []byte {
	for try := 0; try < 3; try++ {
		mbMu.Lock()
		if wait := mbGap - time.Since(mbLast); wait > 0 {
			time.Sleep(wait)
		}
		mbLast = time.Now()
		mbMu.Unlock()
		body, code := getCode(musicBrainzURL + path)
		if code != 503 {
			return body
		}
		time.Sleep(time.Duration(try+1) * mbGap)
	}
	return nil
}

type mbCredit []struct {
	Name       string `json:"name"`
	JoinPhrase string `json:"joinphrase"`
}

func (c mbCredit) String() string {
	var b strings.Builder
	for _, a := range c {
		b.WriteString(a.Name + a.JoinPhrase)
	}
	return strings.TrimSpace(b.String())
}

// mbAlbums: the releases in MusicBrainz with that name (up to three, each with its tracks).
func mbAlbums(name, core string) []*album {
	q := url.Values{"query": {`release:(` + luceneEscape(core) + `)`}, "fmt": {"json"}, "limit": {"15"}}
	var res struct {
		Releases []struct {
			ID           string   `json:"id"`
			Title        string   `json:"title"`
			ArtistCredit mbCredit `json:"artist-credit"`
			Group        struct {
				ID string `json:"id"`
			} `json:"release-group"`
		} `json:"releases"`
	}
	if body := mb("/release/?" + q.Encode()); body == nil || json.Unmarshal(body, &res) != nil {
		return nil
	}
	var out []*album
	seen := map[string]bool{}
	for _, r := range res.Releases {
		if albumCore(r.Title) != core || strings.EqualFold(r.ArtistCredit.String(), "Various Artists") {
			continue
		}
		var rel struct {
			ArtistCredit mbCredit `json:"artist-credit"`
			Media        []struct {
				Tracks []struct {
					Title string `json:"title"`
				} `json:"tracks"`
			} `json:"media"`
		}
		if body := mb("/release/" + url.PathEscape(r.ID) + "?inc=recordings+artist-credits&fmt=json"); body == nil || json.Unmarshal(body, &rel) != nil {
			continue
		}
		a := &album{Artist: rel.ArtistCredit.String(), Title: r.Title}
		for _, m := range rel.Media {
			for _, t := range m.Tracks {
				a.Tracks = append(a.Tracks, t.Title)
			}
		}
		// The same tracks again (a reissue, the same album in another country): no need to ask.
		key := strings.Join(a.Tracks, "\n")
		if a.Artist == "" || len(a.Tracks) == 0 || seen[key] {
			continue
		}
		seen[key] = true
		// The release group's cover: the one MusicBrainz picked for the album, whichever of
		// its releases has it (of Echo Point Nova OST's two, only one has a picture).
		group := r.Group.ID
		a.art = func() []byte {
			for _, size := range []string{"front-1200", "front-500", "front"} {
				if pic := get(coverArtURL + "/release-group/" + url.PathEscape(group) + "/" + size); pic != nil {
					if _, _, err := image.DecodeConfig(bytes.NewReader(pic)); err == nil {
						return pic
					}
				}
			}
			return nil
		}
		if out = append(out, a); len(out) == 3 {
			break
		}
	}
	return out
}

// luceneEscape: the name as plain words in a MusicBrainz search, not search syntax.
func luceneEscape(s string) string { return luceneRe.ReplaceAllString(s, " ") }

var luceneRe = regexp.MustCompile(`[+\-&|!(){}\[\]^"~*?:\\/]`)

// itunesAlbums: the albums in Apple's catalogue with that name (up to two, each with its tracks).
func itunesAlbums(core string) []*album {
	q := url.Values{"term": {core}, "media": {"music"}, "entity": {"album"}, "limit": {"10"}}
	var res struct {
		Results []struct {
			CollectionID   int64  `json:"collectionId"`
			CollectionName string `json:"collectionName"`
			ArtistName     string `json:"artistName"`
			ArtworkURL100  string `json:"artworkUrl100"`
		} `json:"results"`
	}
	if body := get(itunesURL + "?" + q.Encode()); body == nil || json.Unmarshal(body, &res) != nil {
		return nil
	}
	var out []*album
	for _, r := range res.Results {
		if albumCore(r.CollectionName) != core || strings.EqualFold(r.ArtistName, "Various Artists") {
			continue
		}
		var songs struct {
			Results []struct {
				WrapperType string `json:"wrapperType"`
				TrackName   string `json:"trackName"`
			} `json:"results"`
		}
		lookup := strings.Replace(itunesURL, "/search", "/lookup", 1) + "?entity=song&id=" + strconv.FormatInt(r.CollectionID, 10)
		if body := get(lookup); body == nil || json.Unmarshal(body, &songs) != nil {
			continue
		}
		a := &album{Artist: r.ArtistName, Title: releaseKind.ReplaceAllString(r.CollectionName, "")}
		for _, s := range songs.Results {
			if s.WrapperType == "track" {
				a.Tracks = append(a.Tracks, s.TrackName)
			}
		}
		if len(a.Tracks) == 0 {
			continue
		}
		art := r.ArtworkURL100
		a.art = func() []byte {
			for _, u := range []string{strings.Replace(art, "100x100bb", "1200x1200bb", 1), art} {
				if pic := get(u); pic != nil {
					if _, _, err := image.DecodeConfig(bytes.NewReader(pic)); err == nil {
						return pic
					}
				}
			}
			return nil
		}
		if out = append(out, a); len(out) == 2 {
			break
		}
	}
	return out
}

// albumFor: the album the finished songs of one download come from, or nil. A playlist is
// looked up by its name; then (a fan's upload, "Echo Point Nova OST - Amethyst") by the name
// in front of the songs' titles, when it says it's an album of music. A single song only by
// that name: every other song gets its cover the usual way (cover.go).
func albumFor(ss []song) *album {
	if len(ss) == 0 || ss[0].Album != "" {
		return nil // none, or YouTube Music named the album: that one is right
	}
	var titles []string
	front := ss[0].Artist
	for _, s := range ss {
		titles = append(titles, s.Title)
		if !strings.EqualFold(s.Artist, front) {
			front = ""
		}
	}
	var names []string
	if l := ss[0].List; l != "" && l != "NA" {
		names = append(names, l)
	}
	if front != "" && soundtrackRe.MatchString(front) && (len(names) == 0 || albumCore(front) != albumCore(names[0])) {
		names = append(names, front)
	}
	for _, n := range names {
		if a := matchAlbum(n, titles); a != nil {
			return a
		}
	}
	return nil
}

// byChannel: the song's artist is only a guess from the channel that uploaded it (or nobody):
// not from "Artist - Song" in the title, not from YouTube Music.
func byChannel(s song) bool {
	up := strings.TrimSpace(topicRe.ReplaceAllString(s.Uploader, ""))
	return s.Artist == "" || strings.EqualFold(s.Artist, up)
}

var songArtistCache sync.Map // title|seconds → artist ("" none)

// songArtist: who a song known only by its name and length is by, when the channel that
// uploaded it (guess) is just someone's: the artist Apple's catalogue has exactly that song by,
// within 1.5 s of its length. Covers of a hit come close in length too ("Blinding Lights" by
// a string quartet, 2 s longer), so the artist with most releases of it wins, at least twice
// as many as any other (the original is on the album, the deluxe one, the single). "" when
// unclear, or when the channel itself has the song (it is the artist).
func songArtist(title string, sec float64, guess string) string {
	if norm(title) == "" || sec <= 0 {
		return ""
	}
	key := norm(title) + "|" + strconv.Itoa(int(math.Round(sec))) + "|" + norm(guess)
	if v, ok := songArtistCache.Load(key); ok {
		return v.(string)
	}
	who, sure := "", false
	defer func() {
		if sure { // only what Apple answered: no answer is asked again next time
			songArtistCache.Store(key, who)
		}
	}()
	q := url.Values{"term": {title}, "media": {"music"}, "entity": {"song"}, "limit": {"50"}}
	var res struct {
		Results []struct {
			ArtistName      string  `json:"artistName"`
			TrackName       string  `json:"trackName"`
			TrackTimeMillis float64 `json:"trackTimeMillis"`
		} `json:"results"`
	}
	if body := get(itunesURL + "?" + q.Encode()); body == nil || json.Unmarshal(body, &res) != nil {
		return ""
	}
	sure = true
	count := map[string]int{}
	names := map[string]string{}
	for _, r := range res.Results {
		if norm(r.TrackName) != norm(title) {
			continue
		}
		if guess != "" && same(r.ArtistName, guess) {
			return "" // the channel has it: it's the artist's own
		}
		if math.Abs(r.TrackTimeMillis/1000-sec) <= 1.5 {
			k := norm(r.ArtistName)
			count[k]++
			if names[k] == "" {
				names[k] = r.ArtistName
			}
		}
	}
	best, second := "", 0
	for k, n := range count {
		if best == "" || n > count[best] {
			if best != "" {
				second = max(second, count[best])
			}
			best = k
		} else {
			second = max(second, n)
		}
	}
	if best != "" && count[best] >= 2*second {
		who = names[best]
	}
	return who
}

// soundtrackArtist: with no album found, who to name as the artist of a song from a playlist
// named like a soundtrack ("Echo Point Nova OST") when its artist is only the channel that
// uploaded it, a fan's: the soundtrack (the owner), not the uploader and not nobody.
func soundtrackArtist(s song) string {
	if s.List == "" || s.List == "NA" || !soundtrackRe.MatchString(s.List) {
		return ""
	}
	if !byChannel(s) {
		return "" // the artist came from the title, or from YouTube Music: not a guess from the channel
	}
	return s.List
}

// listNameRe: a playlist's file name, "007 - Song.mp3" (buildArgs).
var listNameRe = regexp.MustCompile(`^(\d{3,}) - `)

// retitle writes the album's names into a finished song's tags (the audio is not re-encoded)
// and, when rename, into its file name: "007 - Song" in a playlist, "Artist - Song" alone, or the
// next name that's free. Returns the song as it now is; on any failure it stays as it was. work: see temp.
func retitle(work string, s song, artist, title, albumName string, rename bool) song {
	if artist == s.Artist && title == s.Title && (albumName == "" || albumName == s.Album) {
		return s
	}
	meta := map[string]string{"artist": artist, "title": title}
	if albumName != "" {
		meta["album"], meta["album_artist"] = albumName, artist
	}
	if !retag(work, s.Filepath, meta) {
		return s
	}
	s.Artist, s.Title = artist, title
	if albumName != "" {
		s.Album = albumName
	}
	if !rename {
		return s
	}
	dir, base, ext := filepath.Dir(s.Filepath), filepath.Base(s.Filepath), filepath.Ext(s.Filepath)
	var name string
	if m := listNameRe.FindStringSubmatch(base); m != nil {
		name = m[1] + " - " + fileSafe(title)
	} else {
		name = fileSafe(artist + " - " + title)
	}
	if name == "" || name+ext == base {
		return s
	}
	from := s.Filepath
	to, found, err := give(from, filepath.Join(dir, name), ext, func(to string) { archiveMoved(from, to) },
		func(there string) (bool, string) { return compare(from, there, "") })
	if err != nil || found && os.Remove(from) != nil {
		return s
	}
	if found { // asked for again, this upload is that file (else it would be downloaded each time)
		archiveMoved(from, to)
	}
	s.Filepath, s.found = to, found
	return s
}

// retag sets tags of an audio file, keeping the rest. The audio is not re-encoded.
func retag(work, path string, meta map[string]string) bool {
	return retagFile(work, path, meta, false)
}

// retagFile sets tags of a finished file, keeping the rest. Nothing is re-encoded.
func retagFile(work, path string, meta map[string]string, video bool) bool {
	tmp := temp(work, path, filepath.Ext(path)) // same extension: ffmpeg picks the format by it
	// Audio and cover only: an M4A can carry a chapter data stream ffmpeg can't copy (tagTracks).
	args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", path, "-map", "0:a", "-map", "0:v?", "-c", "copy"}
	if video {
		// A video: every stream in its place (the picture first, the cover last) but that data stream.
		args = []string{"-y", "-hide_banner", "-loglevel", "error", "-i", path, "-map", "0", "-map", "-0:d", "-c", "copy"}
	}
	for _, k := range []string{"artist", "album_artist", "album", "title", "lyrics"} {
		if v, ok := meta[k]; ok {
			args = append(args, "-metadata", k+"="+v)
		}
	}
	if strings.EqualFold(filepath.Ext(path), ".mp3") {
		args = append(args, "-id3v2_version", "3")
	}
	lyr := keepUSLT(path)
	cmd := exec.Command(tools.ffmpeg, append(args, tmp)...)
	hideWindow(cmd)
	if cmd.Run() != nil || !putUSLT(tmp, lyr) || os.Rename(tmp, path) != nil {
		os.Remove(tmp)
		return false
	}
	return true
}
