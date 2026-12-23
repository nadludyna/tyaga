package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// What Quit stops besides the downloads (their own tests: TestQuitAndComeBack, TestStopAllThenQuit).

// Quit stops a look at a link too, with the Deno that yt-dlp runs for it: nobody is there to stop them
// once ТЯГА is gone. And no other one starts.
func TestQuitStopsLooks(t *testing.T) {
	standIn(t, "")
	dir := t.TempDir()
	os.WriteFile(tools.ytdlp, []byte("#!/bin/sh\ncd "+dir+"\ntouch started\n(sleep 0.5; touch deno) &\nsleep 0.5\ntouch yt-dlp\nwait\n"), 0o755)
	looked := make(chan Facts, 1)
	go func() { looked <- lookup(watch("a")) }()
	soon(t, "yt-dlp runs", func() bool { return fileExists(filepath.Join(dir, "started")) })
	stopAll()
	os.Remove(filepath.Join(dir, "started"))
	select {
	case <-looked:
	case <-time.After(300 * time.Millisecond):
		t.Error("after Quit the look goes on")
	}
	if f := lookup(watch("b")); f.Error == "" {
		t.Errorf("a look after Quit: %+v", f)
	}
	time.Sleep(700 * time.Millisecond)
	if got := files(dir); len(got) > 0 {
		t.Errorf("after Quit there still ran %q", got)
	}
}

// The copies of the YouTube sign-in that the runs of yt-dlp get don't outlive ТЯГА: Quit in the middle
// of a download deletes them (what a crash left goes at the next start: TestSweepLeftovers). Else
// someone who signs out then still has a sign-in on the disk.
func TestQuitDeletesSignIns(t *testing.T) {
	standIn(t, halfway)
	os.WriteFile(cookiesFile, []byte(".youtube.com\tTRUE\t/\tTRUE\t0\tSAPISID\tx\n"), 0o600)
	copies := filepath.Join(dataDir, "cookies-runs")
	j := add(watch("a"))[0]
	until(t, "halfway", at36(j))
	if got := files(copies); len(got) != 1 {
		t.Fatalf("the run's copy: %q", got)
	}
	stopAll()
	if got := files(copies); len(got) > 0 {
		t.Errorf("after Quit: %q", got)
	}
	if !signedIn() {
		t.Error("Quit signed out")
	}
}
