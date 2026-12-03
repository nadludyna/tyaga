//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// mediaDir is the desktop's own Music or Videos folder, where xdg-user-dirs says it is
// (~/.config/user-dirs.dirs: renamed, translated or moved, it's still found), else ~/Music and
// ~/Videos, the defaults. "" if the home folder is unknown or the desktop turned the folder off
// (set to the home folder itself).
func mediaDir(audio bool) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	key, def := "XDG_VIDEOS_DIR", "Videos"
	if audio {
		key, def = "XDG_MUSIC_DIR", "Music"
	}
	conf := os.Getenv("XDG_CONFIG_HOME")
	if conf == "" {
		conf = filepath.Join(home, ".config")
	}
	b, _ := os.ReadFile(filepath.Join(conf, "user-dirs.dirs"))
	d, ok := userDir(string(b), key, home)
	if !ok {
		d = filepath.Join(home, def)
	}
	if filepath.Clean(d) == filepath.Clean(home) {
		return ""
	}
	return d
}

// userDir reads one folder out of user-dirs.dirs, a shell file of lines like
// XDG_MUSIC_DIR="$HOME/Музыка" (the only form xdg-user-dirs writes: quoted, absolute or under $HOME).
func userDir(text, key, home string) (string, bool) {
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.TrimSpace(k) != key {
			continue
		}
		v, err := strconv.Unquote(strings.TrimSpace(v))
		if err != nil {
			return "", false
		}
		if rest, ok := strings.CutPrefix(v, "$HOME"); ok {
			v = home + rest
		}
		if !filepath.IsAbs(v) {
			return "", false
		}
		return filepath.Clean(v), true
	}
	return "", false
}
