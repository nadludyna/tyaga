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
func putLyrics(work, path string, l *lyrics, fileSec float64) bool {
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
		put = addUSLT(work, path, plain)
	case ".m4a":
		put = retag(work, path, map[string]string{"lyrics": plain})
	}
	if l.Synced != "" && math.Abs(fileSec-l.Sec) <= 2 {
		// (One that's there already is the person's own, or this song's from before: it stays.)
		lrc := strings.TrimSuffix(path, filepath.Ext(path)) + ".lrc"
		if f, err := os.OpenFile(lrc, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644); err == nil {
			_, err = f.WriteString(strings.TrimSpace(l.Synced) + "\n")
			put = f.Close() == nil && err == nil || put
		}
	}
	return put
}

// addUSLT writes the lyrics into an MP3's ID3 tag as the lyrics frame (USLT) players read.
// ffmpeg can't: its "lyrics" ends up as a user-defined text field (TXXX) that no player shows.
// The tag is rebuilt with its other frames as they were; any lyrics frame before is replaced.
func addUSLT(work, path, text string) bool {
	if text == "" {
		return false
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
	return putFrames(work, path, []id3Frame{{id: "USLT", body: body.Bytes()}}, func(f id3Frame) bool { return f.id != "USLT" })
}

// keepUSLT: the lyrics frames of an MP3, to put back after ffmpeg has copied it (retagFile):
// ffmpeg reads them as a "lyrics" field and writes that back as a TXXX no player shows.
func keepUSLT(path string) []id3Frame {
	if !strings.EqualFold(filepath.Ext(path), ".mp3") {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	_, frames, _, ok := readID3(b)
	if !ok {
		return nil
	}
	var keep []id3Frame
	for _, f := range frames {
		if f.id == "USLT" && f.flags == [2]byte{} { // (flags mean different things in v2.3 and v2.4)
			keep = append(keep, f)
		}
	}
	return keep
}

// putUSLT puts lyrics frames kept by keepUSLT back, in place of ffmpeg's TXXX copy of them.
func putUSLT(path string, frames []id3Frame) bool {
	if len(frames) == 0 {
		return true
	}
	return putFrames(filepath.Dir(path), path, frames, func(f id3Frame) bool {
		return f.id != "USLT" && !(f.id == "TXXX" && strings.HasPrefix(strings.ToLower(txxxName(f.body)), "lyrics"))
	})
}

// id3Frame: one frame of an ID3v2 tag: its id, its flags and its body.
type id3Frame struct {
	id    string
	flags [2]byte
	body  []byte
}

// readID3 reads an MP3's ID3v2.3 or v2.4 tag: its version, its frames and where it ends. A file
// without a tag reads as an empty v2.3 one. ok is false for the rare layouts (unsynchronised,
// an extended header, a footer) and a broken tag: those the file keeps as they are.
func readID3(b []byte) (ver byte, frames []id3Frame, end int, ok bool) {
	if len(b) < 10 || string(b[:3]) != "ID3" {
		return 3, nil, 0, true
	}
	ver = b[3]
	if (ver != 3 && ver != 4) || b[5]&0xD0 != 0 {
		return 0, nil, 0, false
	}
	end = 10 + syncsafe(b[6:10])
	if end > len(b) {
		return 0, nil, 0, false
	}
	for p := 10; p+10 <= end && b[p] != 0; {
		size := int(binary.BigEndian.Uint32(b[p+4 : p+8]))
		if ver == 4 {
			size = syncsafe(b[p+4 : p+8])
		}
		next := p + 10 + size
		if size < 0 || next > end {
			return 0, nil, 0, false
		}
		frames = append(frames, id3Frame{id: string(b[p : p+4]), flags: [2]byte{b[p+8], b[p+9]}, body: b[p+10 : next]})
		p = next
	}
	return ver, frames, end, true
}

// putFrames rewrites an MP3's tag: the frames keep says yes to, then add. The audio is untouched.
func putFrames(work, path string, add []id3Frame, keep func(id3Frame) bool) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	ver, frames, end, ok := readID3(b)
	if !ok {
		return false
	}
	var tag []byte
	for _, f := range frames {
		if keep(f) {
			tag = appendFrame(tag, f, ver)
		}
	}
	for _, f := range add {
		tag = appendFrame(tag, f, ver)
	}
	out := append([]byte{'I', 'D', '3', ver, 0, 0}, sizeBytes(len(tag), true)...)
	out = append(append(out, tag...), b[end:]...)
	tmp := temp(work, path, filepath.Ext(path))
	if os.WriteFile(tmp, out, 0o644) != nil {
		os.Remove(tmp)
		return false
	}
	if os.Rename(tmp, path) != nil {
		os.Remove(tmp)
		return false
	}
	return true
}

// appendFrame writes a frame with its header in the tag's version.
func appendFrame(tag []byte, f id3Frame, ver byte) []byte {
	tag = append(tag, f.id...)
	tag = append(tag, sizeBytes(len(f.body), ver == 4)...)
	tag = append(tag, f.flags[:]...)
	return append(tag, f.body...)
}

// txxxName: the description of a user-defined text frame (TXXX), the field's name.
func txxxName(body []byte) string {
	if len(body) < 1 {
		return ""
	}
	enc, b := body[0], body[1:]
	if enc == 0 || enc == 3 { // Latin-1 or UTF-8, ended by a zero byte
		if i := bytes.IndexByte(b, 0); i >= 0 {
			b = b[:i]
		}
		return string(b)
	}
	// UTF-16, ended by two zero bytes, with or without a byte order mark
	le := true
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		le, b = false, b[2:]
	} else if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		b = b[2:]
	} else if enc == 2 {
		le = false
	}
	var u []uint16
	for i := 0; i+1 < len(b); i += 2 {
		c := uint16(b[i])<<8 | uint16(b[i+1])
		if le {
			c = uint16(b[i+1])<<8 | uint16(b[i])
		}
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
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
