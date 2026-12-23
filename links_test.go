package main

import "testing"

// The forms of a YouTube address that yt-dlp's extractors take (their _VALID_URL and _TESTS,
// 2026.12.12), and what's made of each: as it is, rewritten, or a page with nothing to download.
func TestReadLink(t *testing.T) {
	for _, link := range []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"http://youtube.com/watch?v=dQw4w9WgXcQ&t=1s&end=9",
		"https://m.youtube.com/watch?feature=share&v=dQw4w9WgXcQ",
		"https://www.youtube.com/watch_popup?v=dQw4w9WgXcQ",
		"https://www.youtube.com/movie?v=dQw4w9WgXcQ",
		"https://www.youtube.com/?v=dQw4w9WgXcQ",
		"https://www.youtube.com/v/dQw4w9WgXcQ?version=3",
		"https://www.youtube.com/e/dQw4w9WgXcQ",
		"https://www.youtube.com/embed/dQw4w9WgXcQ?start=5",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ?feature=share",
		"https://www.youtube.com/live/dQw4w9WgXcQ?si=abc",
		"https://www.youtube.com/clip/UgytZKpehg-hEMBSn3F4AaABCQ",
		"https://youtu.be/dQw4w9WgXcQ?t=30",
		"https://youtu.be/dQw4w9WgXcQ?si=abc&list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU&index=2",
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ&list=RDAMVMdQw4w9WgXcQ",
		"https://www.youtube.com/playlist?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU",
		"https://www.youtube.com/playlist?list=WL",
		"https://music.youtube.com/playlist?list=OLAK5uy_l1m0thk3g31NmIIz_vMIbWtyv7eZixlH0",
		"https://www.youtube.com/@name",
		"https://www.youtube.com/@name/live",
		"https://www.youtube.com/@name/playlists?view=1&flow=grid",
		"https://www.youtube.com/channel/UCiu-3thuViMebBjw_5nWYrA/streams",
		"https://www.youtube.com/c/name/shorts",
		"https://www.youtube.com/user/name/podcasts",
		"https://music.youtube.com/channel/UCmlqkdCBesrv2Lak1mF_MxA/videos",
		"https://music.youtube.com/channel/MPREb_gTAcphH99wE",
		// Other sites are yt-dlp's to know, whatever their address looks like.
		"https://vimeo.com/76979871",
		"https://soundcloud.com/feed",
		"https://www.youtubekids.com/watch?v=dQw4w9WgXcQ",
		"https://notyoutube.com/results?search_query=x",
	} {
		if l := readLink(link); l.url != link || l.stop != "" {
			t.Errorf("%s should stay as it is: %+v", link, l)
		}
	}

	const video, list = "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/playlist?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU"
	for link, want := range map[string]string{
		// A video. yt-dlp doesn't know these addresses, or would take the whole playlist for them.
		"https://WWW.YouTube.com:443//watch/?v=dQw4w9WgXcQ":                                                    video,
		"https://www.youtube.com/watch/dQw4w9WgXcQ":                                                            video,
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ).":                                                        video,
		"https://www.youtube.com/watch?v=&amp;v=dQw4w9WgXcQ&v=xxxxxxxxxxx":                                     video,
		"https://www.youtube.com/#/watch?v=dQw4w9WgXcQ":                                                        video,
		"https://www.youtube.com/watch#!v=dQw4w9WgXcQ":                                                         video,
		"https://gaming.youtube.com/watch?v=dQw4w9WgXcQ":                                                       video,
		"https://www.youtube.com/v/dQw4w9WgXcQ&hl=en":                                                          video,
		"https://www.youtube.com/shorts/dQw4w9WgXcQ?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":                   "https://www.youtube.com/watch?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU&v=dQw4w9WgXcQ",
		"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":           "https://www.youtube.com/watch?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU&v=dQw4w9WgXcQ",
		"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ":                                                   "https://www.youtube.com/embed/dQw4w9WgXcQ",
		"https://music.youtube.com/podcast/dQw4w9WgXcQ":                                                        "https://music.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://www.youtu.be/dQw4w9WgXcQ/":                                                                    "https://youtu.be/dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ/more":                                                                    video,
		"https://youtu.be/dQw4w9WgXcQ&feature=share":                                                           video,
		"https://youtu.be/watch?v=dQw4w9WgXcQ":                                                                 video,
		"https://youtu.be/shorts/dQw4w9WgXcQ":                                                                  "https://www.youtube.com/shorts/dQw4w9WgXcQ",
		"https://www.youtube.com/attribution_link?a=x&u=%2Fwatch%3Fv%3DdQw4w9WgXcQ":                            video,
		"https://consent.youtube.com/m?continue=https%3A%2F%2Fwww.youtube.com%2Fwatch%3Fv%3DdQw4w9WgXcQ&gl=NL": video,
		// A playlist: classify knows only /playlist for one.
		"https://www.youtube.com/watch?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":                      list,
		"https://www.youtube.com/embed/videoseries?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":          list,
		"https://www.youtube.com/embed?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":                      list,
		"https://www.youtube-nocookie.com/embed/videoseries?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU": list,
		"https://youtu.be/playlist?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":                          list,
		"https://music.youtube.com/browse/VLPLRBp0Fe2GpgmgoscNFLxNyBVSFVdYmFkq":                      "https://music.youtube.com/playlist?list=PLRBp0Fe2GpgmgoscNFLxNyBVSFVdYmFkq",
		// A channel, an artist or an album.
		"https://www.youtube.com/@name/featured":                           "https://www.youtube.com/@name",
		"https://www.youtube.com/@Имя/home":                                "https://www.youtube.com/@%D0%98%D0%BC%D1%8F",
		"https://youtu.be/@name":                                           "https://www.youtube.com/@name",
		"https://www.youtube.com/name":                                     "https://www.youtube.com/c/name",
		"http://www.youtube.com/NASAgovVideo/videos":                       "http://www.youtube.com/c/NASAgovVideo/videos",
		"https://www.youtube.com/TheYoungTurks/live":                       "https://www.youtube.com/c/TheYoungTurks/live",
		"https://www.youtube.com/embed/live_stream?channel=UC2_KI6RB__jGd": "https://www.youtube.com/channel/UC2_KI6RB__jGd/live",
		"https://www.youtube.com/browse/UC1a8OFewdjuLq6KlF8M_8Ng":          "https://www.youtube.com/channel/UC1a8OFewdjuLq6KlF8M_8Ng",
		"https://music.youtube.com/browse/UC1a8OFewdjuLq6KlF8M_8Ng":        "https://music.youtube.com/playlist?list=UU1a8OFewdjuLq6KlF8M_8Ng",
		"https://music.youtube.com/channel/UC1a8OFewdjuLq6KlF8M_8Ng?si=x":  "https://music.youtube.com/playlist?list=UU1a8OFewdjuLq6KlF8M_8Ng",
		"https://music.youtube.com/browse/MPREb_gTAcphH99wE":               "https://music.youtube.com/channel/MPREb_gTAcphH99wE",
	} {
		l := readLink(link)
		if l.url != want || l.stop != "" {
			t.Errorf("%s: %+v, want %s", link, l, want)
		}
		if again := readLink(l.url); again.url != l.url { // the page can send a row's link back
			t.Errorf("%s read twice: %s, then %s", link, l.url, again.url)
		}
	}

	for _, link := range []string{"https://youtu.be/dQw4w9?si=abc", "https://www.youtube.com/watch?v=dQw4w9&t=5", "https://www.youtube.com/shorts/dQw4w9WgXc", "https://www.youtube.com/watch?v=dQw4w9&list=PLx"} {
		if l := readLink(link); l != (ytLink{stop: cutLink}) {
			t.Errorf("%s: %+v", link, l)
		}
	}

	for _, link := range []string{
		"https://www.youtube.com", "https://www.youtube.com/?gl=DE", "https://m.youtube.com/", "https://music.youtube.com/", "https://youtu.be/",
		"https://www.youtube.com/results?search_query=python", "https://music.youtube.com/search?q=music",
		"https://www.youtube.com/hashtag/cats", "https://www.youtube.com/feed/subscriptions", "https://www.youtube.com/feed/history",
		"https://www.youtube.com/watch", "https://www.youtube.com/watch?v=", "https://www.youtube.com/playlist", "https://www.youtube.com/playlist?list=",
		"https://www.youtube.com/shorts", "https://www.youtube.com/live", "https://www.youtube.com/clip/", "https://www.youtube.com/embed/live_stream",
		"https://www.youtube.com/gaming", "https://www.youtube.com/premium", "https://www.youtube.com/post/Ugkx1234", "https://www.youtube.com/source/dQw4w9WgXcQ/shorts",
		"https://www.youtube.com/@", "https://www.youtube.com/channel/", "https://www.youtube.com/@name/about", "https://www.youtube.com/@name/posts",
		"https://www.youtube.com/c/name/search?query=x", "https://www.youtube.com/channel/UCiu-3thuViMebBjw_5nWYrA/channels",
		"https://music.youtube.com/explore", "https://music.youtube.com/library/playlists", "https://music.youtube.com/browse/FEmusic_charts",
		"https://studio.youtube.com/video/dQw4w9WgXcQ/edit", "https://support.youtube.com/",
		"https://consent.youtube.com/m", "https://consent.youtube.com/m?continue=https%3A%2F%2Fwww.youtube.com%2F",
		"https://www.youtube.com/redirect?q=https%3A%2F%2Fvimeo.com%2F1", "https://www.youtube.com/attribution_link?u=javascript:alert(1)",
	} {
		if l := readLink(link); l != (ytLink{stop: notVideo}) {
			t.Errorf("%s is a page: %+v", link, l)
		}
	}
}

// What the rest of ТЯГА makes of a link that was read: classify's word on whether it's a list.
func TestReadLinkLists(t *testing.T) {
	for link, list := range map[string]bool{
		"https://www.youtube.com/shorts/dQw4w9WgXcQ?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU": false,
		"https://www.youtube.com/embed/videoseries?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":  true,
		"https://www.youtube.com/watch?list=PLt5yu3-wZAlSLRHmI1qNm0wjyVNWw1pCU":              true,
		"https://music.youtube.com/browse/MPREb_gTAcphH99wE":                                 true,
		"https://music.youtube.com/browse/UC1a8OFewdjuLq6KlF8M_8Ng":                          true,
		"https://music.youtube.com/channel/UC1a8OFewdjuLq6KlF8M_8Ng":                         true,
		"https://www.youtube.com/@name/featured":                                             true,
		"https://www.youtube.com/name":                                                       true,
		"https://www.youtube.com/@name/live":                                                 false,
	} {
		if _, got, _ := classify(readLink(link).url, false); got != list {
			t.Errorf("%s: a list %v, want %v", link, got, list)
		}
	}
}

// youtube.com/name is /c/name for one channel and /user/name for another: the look asks YouTube
// about the address as it is, and from then on it's the channel's own.
func TestOldChannelName(t *testing.T) {
	runs := standInYtdlp(t, `echo '{"id":"UC_aP7p621ATY_yAa8jMqUVA","title":"NASA Video - Videos","playlist_count":2,"entries":[{"id":"a"},{"id":"b"}]}'`)
	link := "https://www.youtube.com/NASAgovVideo"
	f := inspect(link)
	if f.Kind != "list" || f.ListTitle != "NASA Video" || f.ListCount != 2 {
		t.Errorf("the look: %+v", f)
	}
	if got := runs()[0]; got[len(got)-1] != "https://www.youtube.com/NASAgovVideo/videos" {
		t.Errorf("asked: %q", got)
	}
	for _, link := range []string{link, "https://www.youtube.com/nasagovvideo/"} {
		if got := readLink(link).url; got != "https://www.youtube.com/channel/UC_aP7p621ATY_yAa8jMqUVA" {
			t.Errorf("%s is known now, but reads %s", link, got)
		}
		inspect(link)
	}
	if n := len(runs()); n != 1 {
		t.Errorf("looked up again: %d runs of yt-dlp, want 1", n)
	}
}
