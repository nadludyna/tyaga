package app

// The very same download asked for once more while its row is still in the list: nothing is added,
// the page points to that row, or goes on with it if it was stopped (server.go, /api/add). Once the row
// is off the list the archive says it's there (archive.go).

import (
	"cmp"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
)

// notYet: the links of a request that have to be downloaded, and the row of the first one that
// needn't be, with its status (0: all of them have to).
func notYet(links []string, o Options) (left []string, there int, status string) {
	for _, link := range links {
		id, is := sameRow(link, o)
		if id == 0 {
			left = append(left, link)
		} else if there == 0 {
			there, status = id, is
		}
	}
	return left, there, status
}

// sameRow finds the row in the list that is this very download, and its status: waiting, running,
// stopped ("cancelled": it can go on), or finished with all its files where they were; 0 if there's
// none. A finished one that skipped something or came with the ads still in it isn't: asked for again,
// it may do better.
func sameRow(link string, o Options) (id int, status string) {
	fixed, list, _ := classify(link, o.Playlist)
	dir := dirNow(o.Mode == "audio", o.Lang)
	mu.Lock()
	want := (&Job{URL: fixed, List: list, Options: o}).wishes(dir)
	var ids []int
	var files [][]string
	for _, j := range jobs {
		live := j.Status == "queued" || j.Status == "running" || j.Stopped
		done := j.Status == "done" && !j.Gone && j.Error == "" && j.Note != saidWhole && len(j.paths) > 0
		switch { // (a row that hasn't started has no folder yet: it goes where this one would)
		case !live && !done || !slices.ContainsFunc(j.wishes(cmp.Or(j.dir, dir)), func(w string) bool { return slices.Contains(want, w) }):
		case live:
			mu.Unlock()
			return j.ID, j.Status
		default:
			ids, files = append(ids, j.ID), append(files, slices.Clone(j.paths))
		}
	}
	mu.Unlock()
	if i := slices.IndexFunc(files, allThere); i >= 0 {
		return ids[i], "done"
	}
	return 0, ""
}

// wishes: what the download will be, as far as it's known. Asked for before anybody knew what the link
// is (Auto), it may still become an album split into tracks (findAlbum). dir: where it goes. (Not
// folder(): that asks the disk, and mu is held.) Call with mu held.
func (j *Job) wishes(dir string) []string {
	if !j.Auto || j.Split {
		return []string{j.wish(dir)}
	}
	split := &Job{URL: j.URL, List: j.List, Options: j.Options}
	split.Split = true
	f, known := j.looked()
	switch {
	case !known:
		return []string{j.wish(dir), split.wish(dir)}
	case f.album():
		return []string{split.wish(dir)}
	}
	return []string{j.wish(dir)}
}

// looked: what a look at this video found, if there has been one, whichever way its link was written.
func (j *Job) looked() (Facts, bool) {
	if j.List {
		return Facts{}, false
	}
	id := readLink(j.URL).id
	factsMu.Lock()
	defer factsMu.Unlock()
	for link, f := range factsCache {
		if link == j.URL || id != "" && f.ID == id && f.Kind != "list" {
			return f, true
		}
	}
	return Facts{}, false
}

// cutsAds: will anything be cut out of it, as far as it's known? Sponsors only says that nobody turned
// the cutting off. When the look found nothing to cut, SponsorBlock isn't asked, and it's the same
// download as a whole one.
func (j *Job) cutsAds() bool {
	f, known := j.looked()
	return j.Sponsors && !j.fragment() && !(known && f.Ads == 0 && (f.Offtopic < 1 || j.Mode != "audio"))
}

// wish says all that a download was asked to be: two rows with the same one are the same download.
// The folder counts too: another one picked since means it's wanted there. Call with mu held.
func (j *Job) wish(dir string) string {
	what := readLink(j.URL).id
	if u, err := url.Parse(j.URL); err == nil && j.List {
		what = u.Query().Get("list")
	}
	if what == "" {
		what = j.URL
	}
	section, _, _ := j.cut()
	if j.List {
		section = ""
	}
	picks := j.Items
	if len(j.Picked) > 0 { // (their places may have changed: findPicked)
		picks = strings.Join(slices.Sorted(slices.Values(j.Picked)), ",")
	}
	kind := strings.TrimSuffix(j.kind(), sponsorsCut)
	return fmt.Sprintf("%s|%t|%s|%s|%t|%t|%s|%s", what, j.List, filepath.Clean(dir), kind, j.cutsAds(), j.merges(), section, picks)
}
