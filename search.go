package main

// Search by words: the page's field takes "daft punk digital love" as well as a link. yt-dlp does
// it (its ytsearch), so nothing new is contacted. The YouTube sign-in isn't used: a search needs
// none, and what was searched for stays out of the account's history. YouTube Music's own search
// would suit songs better, but yt-dlp gets nothing from it (an empty list, 2026-12).

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Hit is one video found.
type Hit struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Channel string  `json:"channel"`
	Dur     float64 `json:"dur"`
	Views   int64   `json:"views"`
}

// maxHits: how many videos a search asks for. YouTube answers with about twenty at once, so more
// would take a second request.
const maxHits = 15

// search finds videos by words. The problem is one the page knows (page.js): "not
// ready", "no connection", "too many" (YouTube refuses after several searches in a few minutes) or
// "couldn't search".
func search(words string) (hits []Hit, problem string) {
	words = oneLine(words)
	if words == "" {
		return []Hit{}, ""
	}
	if !tools.ready() {
		return nil, "not ready"
	}
	out, said, err := askYtdlp("ytsearch"+strconv.Itoa(maxHits)+":"+words, false, "--flat-playlist")
	if err != nil {
		logf("Search: %v", err)
		switch explain(said) {
		case saidOffline:
			return nil, "no connection"
		case saidTooMany, saidRefused:
			return nil, "too many"
		}
		return nil, "couldn't search"
	}
	hits, err = readHits(out)
	if err != nil {
		logf("Search: %v", err)
		return nil, "couldn't search"
	}
	return hits, ""
}

// readHits reads yt-dlp's answer to a search. Streams on air or announced are left out: there's
// no finished video to download yet.
func readHits(out []byte) ([]Hit, error) {
	var v struct {
		Entries []*struct {
			ID         string
			Title      string
			Channel    string
			Uploader   string
			Duration   float64
			ViewCount  int64  `json:"view_count"`
			LiveStatus string `json:"live_status"`
		}
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return nil, err
	}
	hits := []Hit{}
	for _, e := range v.Entries {
		if e == nil || !ytID.MatchString(e.ID) || e.Title == "" || e.LiveStatus == "is_live" || e.LiveStatus == "is_upcoming" {
			continue
		}
		by := e.Channel
		if by == "" {
			by = e.Uploader
		}
		hits = append(hits, Hit{ID: e.ID, Title: e.Title, Channel: strings.TrimSuffix(strings.TrimSpace(by), " - Topic"), Dur: e.Duration, Views: e.ViewCount})
	}
	return hits, nil
}
