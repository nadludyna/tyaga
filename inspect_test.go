package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestListEntries(t *testing.T) {
	raw := []json.RawMessage{
		json.RawMessage(`{"title":"One","duration":61.5}`),
		json.RawMessage(`{"title":"[Private video]","duration":null}`),
		json.RawMessage(`{"title":"Three","availability":"private"}`),
		json.RawMessage(`{"title":"[Deleted video]"}`),
		json.RawMessage(`{"title":"Five","availability":"public"}`),
	}
	es := listEntries(raw)
	if len(es) != 5 || es[0] != (Entry{Title: "One", Dur: 61.5}) || es[4].Gone {
		t.Fatalf("entries: %+v", es)
	}
	for _, i := range []int{1, 2, 3} {
		if !es[i].Gone {
			t.Errorf("%q must be gone", es[i].Title)
		}
	}
	if listEntries(raw[:1]) != nil {
		t.Error("one video is nothing to pick from")
	}
	long := make([]json.RawMessage, maxPick+1)
	for i := range long {
		long[i] = json.RawMessage(fmt.Sprintf(`{"title":"v%d"}`, i))
	}
	if listEntries(long) != nil || len(listEntries(long[:maxPick])) != maxPick {
		t.Error("a list past maxPick is taken whole")
	}
}

// The picked videos are found by id in the playlist as it is when the download starts: two
// added at the top since the look move them down by two.
func TestPickedItems(t *testing.T) {
	es := []Entry{{ID: "new00000001"}, {ID: "new00000002"}, {ID: "aaaaaaaaaaa"}, {ID: "bbbbbbbbbbb"}, {ID: "ccccccccccc"}, {ID: "ddddddddddd"}}
	if got := pickedItems(es, []string{"aaaaaaaaaaa", "bbbbbbbbbbb", "ddddddddddd"}); got != "3-4,6" {
		t.Errorf("found again: %q, want 3-4,6", got)
	}
	if got := pickedItems(es, []string{"gone0000000"}); got != "" {
		t.Errorf("none there: %q", got)
	}
	for at, want := range map[string]string{"1": "1", "1 2 3": "1-3", "1 3 4 5 9": "1,3-5,9"} {
		var n []int
		for _, f := range strings.Fields(at) {
			i, _ := strconv.Atoi(f)
			n = append(n, i)
		}
		if got := itemRanges(n); got != want {
			t.Errorf("itemRanges(%s) = %q, want %q", at, got, want)
		}
	}
}
