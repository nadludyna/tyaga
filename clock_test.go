package main

import "testing"

func TestClock(t *testing.T) {
	for sec, want := range map[float64]string{0: "0:00", 7.9: "0:07", 65: "1:05", 3599: "59:59", 3600: "1:00:00", 3661: "1:01:01", 8854: "2:27:34", 360000: "100:00:00"} {
		if got := clock(sec); got != want {
			t.Errorf("%v s: %q, want %q", sec, got, want)
		}
	}
}
