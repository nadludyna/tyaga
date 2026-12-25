package app

// What an address on YouTube is. A video, a playlist and a channel can be downloaded. YouTube's own
// pages (the home page, a search, a hashtag, a feed) can't, but someone new to it copies them just
// the same, and yt-dlp takes such a page for a list of hundreds of videos. So a link is read here
// before yt-dlp is started for it: when it's looked at (inspect.go) and when it's added (server.go).
// The forms are those of yt-dlp's YouTube extractors, TestReadLink has them all. Other sites aren't
// checked: yt-dlp knows them, ТЯГА doesn't.

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// What the page says about an address on YouTube with nothing to download, and about a video's
// link that lost its end.
const (
	notVideo = "This is a YouTube page, not a video: open a video and copy its link."
	cutLink  = "This link is cut short: copy it again."
)

// ytLink is what readLink made of a link.
type ytLink struct {
	url  string // the link in the form the rest of ТЯГА takes (classify, yt-dlp)
	id   string // the video's id, when the link shows one
	name string // a channel's old address without a prefix (youtube.com/name): the name
	ask  string // what the look asks yt-dlp about, when it's not url
	stop string // why there's nothing to download at it
}

var (
	// The pages a video is watched on, its id after v=. The old ones still open it.
	watchPageRe = regexp.MustCompile(`^(watch|movie)(_popup)?(\.php)?$`)
	idStartRe   = regexp.MustCompile(`^[\w-]{1,11}`)
	oldNameRe   = regexp.MustCompile(`^[\p{L}\p{N}]+$`)
	// "&amp;" comes from a link copied out of a page's code; ";" once stood between the parts too.
	ampersands = strings.NewReplacer("&amp;", "&", ";", "&")
)

// ownPages: YouTube's own pages, by the first word of the path: never a channel's old address
// (youtube.com/name). yt-dlp's list, then today's pages that it takes for channels.
var ownPages = []string{
	"about", "account", "browse", "c", "channel", "clip", "e", "embed", "explore", "feed", "feeds", "hashtag",
	"index", "live", "logout", "movie", "movies", "oembed", "oops", "playlist", "results", "s", "search", "shared",
	"shorts", "signin", "source", "storefront", "t", "trending", "upload", "user", "v", "w", "watch",
	"ads", "creators", "fashion", "gaming", "howyoutubeworks", "kids", "learning", "music", "new", "playables",
	"podcasts", "post", "premium", "redirect", "reporthistory", "sports", "tv", "yt",
}

// oldNames: which channel (its id) youtube.com/name is, once YouTube has said (inspect), by the
// name in small letters. Guarded by factsMu.
var oldNames = map[string]string{}

// readLink says what a link is. One in a form that yt-dlp or classify would misread is rewritten:
// for /shorts/ID?list=…, say, yt-dlp takes the whole playlist even when asked for one video.
func readLink(link string) ytLink {
	u, err := url.Parse(link)
	if err != nil {
		return ytLink{url: link} // (isWebLink lets no such link through)
	}
	parts := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	p := append(slices.Clone(parts), "", "") // p[0] and p[1] are there, if only empty
	was, names := strings.ToLower(u.Hostname()), false
	host := was
	switch was {
	case "youtube.com", "www.youtube.com", "m.youtube.com":
		names = true
	case "music.youtube.com":
	case "youtu.be", "www.youtu.be":
		host = "youtu.be"
		if p[0] == "" || p[0][0] == '@' || slices.Contains(ownPages, p[0]) { // youtu.be/watch?v=ID: put together by hand
			host = "www.youtube.com"
		}
	case "youtube-nocookie.com", "www.youtube-nocookie.com":
		host = "www.youtube.com" // the player for other sites
	default:
		if !strings.HasSuffix(was, ".youtube.com") {
			return ytLink{url: u.String()}
		}
		host = "www.youtube.com" // gaming., ru.: the same pages under an old name
	}
	// yt-dlp knows YouTube's addresses only like this: small letters, no port, single slashes.
	u.Host, u.Path, u.RawPath = host, "/"+strings.Join(parts, "/"), ""
	u.RawQuery = ampersands.Replace(u.RawQuery)
	q := u.Query()

	// The link can be inside another one. (Each is shorter than the one around it.)
	inner, hash := "", strings.TrimPrefix(u.Fragment, "!")
	switch {
	case was == "consent.youtube.com": // YouTube's question about cookies, asked first in Europe
		inner = q.Get("continue")
	case p[0] == "attribution_link": // what the old app shared
		inner = q.Get("u")
	case q.Has("v"): // has its video already: what's after # is a place on the page (#comments)
	case strings.HasPrefix(hash, "/"): // m.youtube.com/#/watch?v=ID: the old mobile site
		inner = hash
	case strings.HasPrefix(hash, "v="): // watch#!v=ID, as old
		inner = "?" + hash
	}
	if in, err := u.Parse(inner); inner != "" && err == nil && isWebLink(in.String()) {
		return readLink(in.String())
	}

	// A video: what stands where its id does, and whether yt-dlp looks for it there.
	list, watch := q.Get("list"), p[0] == "" || watchPageRe.MatchString(p[0])
	at, known := "", true
	switch {
	case host == "youtu.be":
		at, known = p[0], len(parts) == 1
	case watch && q.Has("v"):
		at = strings.Join(q["v"], "") // (v=&v=ID: the first is empty)
	case watch: // watch/ID
		at, known = p[1], false
	case p[0] == "podcast": // an episode on YouTube Music
		at, known = p[1], false
	case p[0] == "embed" && (p[1] == "videoseries" || p[1] == "live_stream"): // the players of a playlist and of a channel
	case slices.Contains([]string{"shorts", "live", "embed", "v", "e"}, p[0]):
		at = p[1]
	}
	if id := idStartRe.FindString(at); id != "" {
		if !known || at != id || list != "" && host != "youtu.be" && u.Path != "/watch" {
			if host == "youtu.be" {
				u.Host = "www.youtube.com"
			}
			q.Set("v", id)
			u.Path, u.RawQuery = "/watch", q.Encode()
		}
		if len(id) < 11 {
			return ytLink{stop: cutLink}
		}
		return ytLink{url: u.String(), id: id}
	}

	switch {
	case p[0] == "clip" && p[1] != "":
		return ytLink{url: u.String()}
	case list != "" && (watch || p[0] == "playlist" || p[0] == "embed"):
		u.Path = "/playlist"
		return ytLink{url: u.String()}
	case p[0] == "embed" && p[1] == "live_stream": // what the channel has on air
		parts, u.RawQuery = []string{"channel", q.Get("channel"), "live"}, ""
	// YouTube Music's own names for its pages: a playlist, an artist and an album. An artist is the
	// playlist of everything their channel uploaded (UC… and UU… are one channel): these channels are
	// often made by YouTube ("… - Topic") and have no Videos tab, which is what classify asks for. An
	// album yt-dlp takes for a channel as well.
	case p[0] == "browse" && strings.HasPrefix(p[1], "VL"):
		u.Path, u.RawQuery = "/playlist", url.Values{"list": {p[1][2:]}}.Encode()
		return ytLink{url: u.String()}
	case host == "music.youtube.com" && (p[0] == "browse" || p[0] == "channel") && len(parts) == 2 && strings.HasPrefix(p[1], "UC"):
		u.Path, u.RawQuery = "/playlist", url.Values{"list": {"UU" + p[1][2:]}}.Encode()
		return ytLink{url: u.String()}
	case p[0] == "browse" && (strings.HasPrefix(p[1], "UC") || host == "music.youtube.com" && strings.HasPrefix(p[1], "MPREb_")):
		parts[0] = "channel"
	}
	return channelLink(u, parts, names)
}

// channelLink: a channel's page as classify knows it. Its home tab is the channel itself; a tab
// without videos ("About", "Posts") is a page like any other. names: youtube.com/name is a channel.
func channelLink(u *url.URL, parts []string, names bool) ytLink {
	p := append(slices.Clone(parts), "", "")
	who, rest, name := "", parts, ""
	switch {
	case strings.HasPrefix(p[0], "@") && p[0] != "@":
		who, rest = "/"+p[0], parts[1:]
	case (p[0] == "channel" || p[0] == "c" || p[0] == "user") && p[1] != "":
		who, rest = "/"+p[0]+"/"+p[1], parts[2:]
	case names && oldNameRe.MatchString(p[0]) && !slices.Contains(ownPages, strings.ToLower(p[0])):
		// The name is one the channel chose (/c/name) or, older still, its user name (/user/name),
		// and only YouTube knows which: the look asks about the address as it is and remembers whose
		// it was. Until then it's taken for the first kind.
		who, rest, name = "/c/"+p[0], parts[1:], p[0]
		factsMu.Lock()
		if id := oldNames[strings.ToLower(name)]; id != "" {
			who, name = "/channel/"+id, ""
		}
		factsMu.Unlock()
	}
	tab := "/" + strings.Join(rest, "/")
	switch {
	case who == "":
		return ytLink{stop: notVideo}
	case tab == "/", tab == "/featured", tab == "/home":
		tab = ""
	case tab != "/live" && !channelTabRe.MatchString(who+tab):
		return ytLink{stop: notVideo}
	}
	u.Path = who + tab
	l := ytLink{url: u.String(), name: name}
	if name != "" {
		if tab == "" {
			tab = "/videos" // as classify makes it
		}
		u.Path = "/" + name + tab
		l.ask = u.String()
	}
	return l
}
