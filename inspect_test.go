package main

import (
	"encoding/json"
	"fmt"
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
