//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Opening something says whether there was anything to open it: xdg-open isn't there, it found no
// program, or it runs for as long as the player it started does (on a desktop it doesn't know).
func TestOpenWith(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	stub := func(name, script string) {
		os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755)
	}
	song := filepath.Join(bin, "song.m4a")
	check := func(when string, want bool) {
		t.Helper()
		for what, open := range map[string]func(string) bool{"openFile": openFile, "revealFile": revealFile} {
			if got := open(song); got != want {
				t.Errorf("%s: %s says %v", when, what, got)
			}
		}
	}
	check("no xdg-open", false)
	stub("xdg-open", "exit 3")
	check("no program for it", false)
	stub("xdg-open", "exit 0")
	check("opened", true)
	stub("xdg-open", "/bin/sleep 3; exit 3")
	check("the player is open", true)
	stub("xdg-open", "exit 3")
	stub("dbus-send", `case "$*" in *--print-reply*) exit 0 ;; esac; exit 7`) // without it dbus-send doesn't wait for an answer, and all is well
	if !revealFile(song) {
		t.Error("the file manager showed it")
	}
	stub("dbus-send", "exit 1")
	if revealFile(song) {
		t.Error("there's no file manager")
	}
}

// The Paste button on Linux: wl-paste's text; nothing on the clipboard is an empty text, not an
// error; without a way to read it, the page is told to ask its window instead.
func TestClipText(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/bin:/usr/bin")
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	if s, ok := clipText(); ok || s != "" {
		t.Errorf("no Wayland, no X11: %q, %v", s, ok)
	}
	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	paste := filepath.Join(bin, "wl-paste")
	os.WriteFile(paste, []byte("#!/bin/sh\nprintf 'смотри https://youtu.be/dQw4w9WgXcQ \\377 класс'\n"), 0o755)
	if s, ok := clipText(); !ok || s != "смотри https://youtu.be/dQw4w9WgXcQ  класс" {
		t.Errorf("the text on it: %q, %v", s, ok)
	}
	os.WriteFile(paste, []byte("#!/bin/sh\necho 'Nothing is copied' >&2; exit 1\n"), 0o755)
	if s, ok := clipText(); !ok || s != "" {
		t.Errorf("nothing on it: %q, %v", s, ok)
	}
	os.WriteFile(paste, []byte("#!/bin/sh\nexec head -c 2000000 /dev/zero | tr '\\0' x\n"), 0o755)
	if s, ok := clipText(); !ok || len(s) != maxClip {
		t.Errorf("a very long text is cut: %d bytes, %v", len(s), ok)
	}
}
