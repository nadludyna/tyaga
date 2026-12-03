//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The desktop's Music and Videos, as xdg-user-dirs names them: translated, moved, or turned off.
func TestMediaDirLinux(t *testing.T) {
	home := t.TempDir()
	conf := filepath.Join(home, ".config")
	os.MkdirAll(conf, 0o755)
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	// No user-dirs.dirs: the defaults.
	if got := mediaDir(true); got != filepath.Join(home, "Music") {
		t.Errorf("default music: %s", got)
	}
	if got := mediaDir(false); got != filepath.Join(home, "Videos") {
		t.Errorf("default videos: %s", got)
	}

	os.WriteFile(filepath.Join(conf, "user-dirs.dirs"), []byte(`# This file is written by xdg-user-dirs-update
XDG_DESKTOP_DIR="$HOME/Робочий стіл"
XDG_MUSIC_DIR="$HOME/Музыка"
XDG_VIDEOS_DIR="/mnt/media/Видео"
`), 0o644)
	if got := mediaDir(true); got != filepath.Join(home, "Музыка") {
		t.Errorf("translated music: %s", got)
	}
	if got := mediaDir(false); got != "/mnt/media/Видео" {
		t.Errorf("moved videos: %s", got)
	}

	// Turned off: the folder is the home folder itself. ТЯГА's own downloads folder then.
	os.WriteFile(filepath.Join(conf, "user-dirs.dirs"), []byte("XDG_MUSIC_DIR=\"$HOME/\"\n"), 0o644)
	if got := mediaDir(true); got != "" {
		t.Errorf("turned off: %s", got)
	}
	// XDG_CONFIG_HOME elsewhere.
	other := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", other)
	os.WriteFile(filepath.Join(other, "user-dirs.dirs"), []byte("XDG_MUSIC_DIR=\"$HOME/Songs\"\n"), 0o644)
	if got := mediaDir(true); got != filepath.Join(home, "Songs") {
		t.Errorf("XDG_CONFIG_HOME: %s", got)
	}
}
