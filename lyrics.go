package main

// Song lyrics from LRCLIB (lrclib.net: free, no key, made for this). A finished song gets the
// plain lyrics in its tags, which every player shows, and the timed ones in a .lrc file next to
// it, which players with scrolling lyrics read (foobar2000, AIMP, MusicBee, Poweramp,
// Musicolet). Timed lines in the tag would show as "[00:24.09] Last night…" everywhere else.
// Only a clear match counts: the same artist and title, and a length within a few seconds of
// the video's (another version of the song has other lines, or the same at other times).

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
)

var (
	lrclibURL   = "https://lrclib.net/api" // a variable so tests can point it elsewhere
	lyricsCache sync.Map                   // artist|title|seconds → *lyrics (nil: none)
)

// lyrics: a song's words, plain and timed ("" when LRCLIB has only one kind).
type lyrics struct {
	Plain  string
	Synced string
	Sec    float64 // the length of the recording they belong to
}

type lrclibHit struct {
	ArtistName   string  `json:"artistName"`
	TrackName    string  `json:"trackName"`
	AlbumName    string  `json:"albumName"`
	Duration     float64 `json:"duration"`
	Instrumental bool    `json:"instrumental"`
	PlainLyrics  string  `json:"plainLyrics"`
	SyncedLyrics string  `json:"syncedLyrics"`
}

// findLyrics: the lyrics of a song sec seconds long, or nil (not found, an instrumental, no
// internet). The album helps LRCLIB pick; without a length nothing is asked (too easy to get
// another version's words).
func findLyrics(artist, title, album string, sec float64) *lyrics {
	if norm(artist) == "" || norm(title) == "" || sec <= 0 {
		return nil
	}
	key := norm(artist) + "|" + norm(title) + "|" + strconv.Itoa(int(math.Round(sec)))
	if v, ok := lyricsCache.Load(key); ok {
		return v.(*lyrics)
	}
	var found *lyrics
	defer func() { lyricsCache.Store(key, found) }()

	ok := func(h lrclibHit) bool {
		return !h.Instrumental && strings.TrimSpace(h.PlainLyrics+h.SyncedLyrics) != "" &&
			same(h.ArtistName, artist) && same(h.TrackName, title) && math.Abs(h.Duration-sec) <= 3
	}
	// Exactly that recording first (LRCLIB matches the length within 2 s itself).
	q := url.Values{"artist_name": {artist}, "track_name": {title}, "album_name": {album}, "duration": {strconv.Itoa(int(math.Round(sec)))}}
	var h lrclibHit
	if body := get(lrclibURL + "/get?" + q.Encode()); body != nil && json.Unmarshal(body, &h) == nil && ok(h) {
		found = &lyrics{h.PlainLyrics, h.SyncedLyrics, h.Duration}
		return found
	}
	// Then any album with it, the closest length; timed lyrics over plain ones.
	q = url.Values{"artist_name": {artist}, "track_name": {title}}
	var hs []lrclibHit
	if body := get(lrclibURL + "/search?" + q.Encode()); body == nil || json.Unmarshal(body, &hs) != nil {
		return nil
	}
	better := func(a, b lrclibHit) bool { // a over b
		if (a.SyncedLyrics != "") != (b.SyncedLyrics != "") {
			return a.SyncedLyrics != ""
		}
		return math.Abs(a.Duration-sec) < math.Abs(b.Duration-sec)
	}
	best := -1
	for i, h := range hs {
		if ok(h) && (best < 0 || better(h, hs[best])) {
			best = i
		}
	}
	if best >= 0 {
		h := hs[best]
		found = &lyrics{h.PlainLyrics, h.SyncedLyrics, h.Duration}
	}
	return found
}

// putLyrics puts the lyrics into a finished song: the plain ones into its tags, the timed ones
// into a .lrc next to it when the file is as long as the recording they're timed for (SponsorBlock
// may have cut the song's intro: then the times would be off). Returns whether anything went in.
func putLyrics(path string, l *lyrics, fileSec float64) bool {
	if l == nil {
		return false
	}
	plain := strings.TrimSpace(l.Plain)
	if plain == "" {
		plain = strings.TrimSpace(lrcTimeRe.ReplaceAllString(l.Synced, "")) // the timed ones, without the times
	}
	put := false
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		put = addUSLT(path, plain)
	case ".m4a":
		put = retag(path, map[string]string{"lyrics": plain})
	}
	if l.Synced != "" && math.Abs(fileSec-l.Sec) <= 2 {
		lrc := strings.TrimSuffix(path, filepath.Ext(path)) + ".lrc"
		if os.WriteFile(lrc, []byte(strings.TrimSpace(l.Synced)+"\n"), 0o644) == nil {
			put = true
		}
	}
	return put
}

// addUSLT writes the lyrics into an MP3's ID3 tag as the lyrics frame (USLT) players read.
// ffmpeg can't: its "lyrics" ends up as a user-defined text field (TXXX) that no player shows.
// The tag is rebuilt with its other frames as they were; any lyrics frame before is replaced.
func addUSLT(path, text string) bool {
	b, err := os.ReadFile(path)
	if err != nil || text == "" {
		return false
	}
	ver := byte(3)
	var frames []byte
	rest := b
	if len(b) >= 10 && string(b[:3]) == "ID3" {
		ver = b[3]
		// v2.3 and v2.4 only, and none of the rare layouts (unsynchronised, an extended
		// header, a footer): those the file keeps as it is.
		if (ver != 3 && ver != 4) || b[5]&0xD0 != 0 {
			return false
		}
		end := 10 + syncsafe(b[6:10])
		if end > len(b) {
			return false
		}
		for p := 10; p+10 <= end && b[p] != 0; {
			size := int(binary.BigEndian.Uint32(b[p+4 : p+8]))
			if ver == 4 {
				size = syncsafe(b[p+4 : p+8])
			}
			next := p + 10 + size
			if size < 0 || next > end {
				return false
			}
			if string(b[p:p+4]) != "USLT" {
				frames = append(frames, b[p:next]...)
			}
			p = next
		}
		rest = b[end:]
	}
	// The frame: UTF-16 with a byte order mark (readable by every version), language unknown
	// ("XXX"), an empty description, the text.
	var body bytes.Buffer
	body.WriteByte(1)
	body.WriteString("XXX")
	body.Write([]byte{0xFF, 0xFE, 0, 0})
	body.Write([]byte{0xFF, 0xFE})
	for _, u := range utf16.Encode([]rune(text)) {
		body.Write([]byte{byte(u), byte(u >> 8)})
	}
	frame := []byte("USLT")
	frame = append(frame, sizeBytes(body.Len(), ver == 4)...)
	frame = append(frame, 0, 0)
	frames = append(append(frames, frame...), body.Bytes()...)

	out := append([]byte{'I', 'D', '3', ver, 0, 0}, sizeBytes(len(frames), true)...)
	out = append(append(out, frames...), rest...)
	tmp := filepath.Join(filepath.Dir(path), "~"+filepath.Base(path))
	if os.WriteFile(tmp, out, 0o644) != nil {
		os.Remove(tmp)
		return false
	}
	return os.Rename(tmp, path) == nil
}

// lrcTimeRe: a time in a .lrc line, "[00:24.09] ".
var lrcTimeRe = regexp.MustCompile(`\[\d+:\d+(?:[.:]\d+)?\]\s?`)

// syncsafe reads an ID3 size written 7 bits a byte.
func syncsafe(b []byte) int {
	return int(b[0]&0x7F)<<21 | int(b[1]&0x7F)<<14 | int(b[2]&0x7F)<<7 | int(b[3]&0x7F)
}

// sizeBytes writes an ID3 size: 7 bits a byte (the tag's, and a v2.4 frame's), or plain.
func sizeBytes(n int, safe bool) []byte {
	if safe {
		return []byte{byte(n >> 21 & 0x7F), byte(n >> 14 & 0x7F), byte(n >> 7 & 0x7F), byte(n & 0x7F)}
	}
	return binary.BigEndian.AppendUint32(nil, uint32(n))
}
