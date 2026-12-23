//go:build !windows

package main

// Linux: processes, opening files and folders, the clipboard.

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// folderTaken: another ТЯГА from this folder runs, or is just starting: it holds a lock on tyaga-data
// for as long as it lives. If none does, this one has the lock from now on. (Where a folder can't be
// locked, on some network drives, nobody has it.)
func folderTaken() bool {
	if folderLock == nil {
		folderLock, _ = os.Open(dataDir) // (never closed: the lock would go with it)
	}
	return folderLock != nil && unix.Flock(int(folderLock.Fd()), unix.LOCK_EX|unix.LOCK_NB) == unix.EWOULDBLOCK
}

var folderLock *os.File

// ownGroup puts the process into a group of its own, so killTree stops it with what it started.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// hideWindow: there's no window to hide, but yt-dlp has to be stopped together with ffmpeg.
func hideWindow(cmd *exec.Cmd) { ownGroup(cmd) }

// killTree stops the whole process group.
func killTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

// openURL, openFolder and openFile open something in the default program; false: it couldn't be.
func openURL(url string) bool    { return openWith(url) }
func openFolder(dir string) bool { return openWith(dir) }
func openFile(path string) bool  { return openWith(path) }

// revealFile shows the file in the file manager, selected where it supports that (through
// D-Bus), otherwise just its folder; false: neither worked.
func revealFile(path string) bool {
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	uri = strings.ReplaceAll(uri, ",", "%2C") // (to dbus-send a comma is where the next address begins)
	// With --print-reply dbus-send waits for the file manager's answer and says if there's nobody to
	// answer. (Up to 10 s: it may have to start first.)
	cmd := exec.Command("dbus-send", "--session", "--print-reply", "--reply-timeout=10000",
		"--dest=org.freedesktop.FileManager1", "--type=method_call",
		"/org/freedesktop/FileManager1", "org.freedesktop.FileManager1.ShowItems",
		"array:string:"+uri, "string:")
	cmd.Env = userEnviron()
	return cmd.Run() == nil || openWith(filepath.Dir(path))
}

// openWith opens it with xdg-open, which soon says when it found no program for that. On a desktop
// it doesn't know (Hyprland) it runs for as long as the program it started: a second is enough.
func openWith(target string) bool {
	cmd := exec.Command("xdg-open", target)
	cmd.Env = userEnviron()
	if cmd.Start() != nil {
		return false
	}
	over := make(chan error, 1)
	go func() { over <- cmd.Wait() }()
	select {
	case err := <-over:
		return err == nil
	case <-time.After(time.Second):
		return true
	}
}

// copyFiles puts the files themselves on the clipboard, to paste into a chat or a file manager: as
// file links (text/uri-list), with wl-copy (Wayland) or xclip (X11). Without either (the test
// stand) it says it can't, and the page says so.
func copyFiles(paths []string) bool {
	var list strings.Builder
	for _, p := range paths {
		list.WriteString((&url.URL{Scheme: "file", Path: p}).String() + "\r\n")
	}
	var cmd *exec.Cmd
	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "":
		cmd = exec.Command("wl-copy", "--type", "text/uri-list")
	case os.Getenv("DISPLAY") != "":
		cmd = exec.Command("xclip", "-selection", "clipboard", "-t", "text/uri-list")
	default:
		return false
	}
	cmd.Env = userEnviron()
	cmd.Stdin = strings.NewReader(list.String())
	return cmd.Run() == nil
}

// clipText is the text on the clipboard ("" when there's a picture or files on it), read with
// wl-paste (Wayland) or xclip (X11); false: it couldn't be read, and the page asks the window for it.
func clipText() (string, bool) {
	// The program that owns the clipboard hands the text over itself: a frozen one never would.
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	var cmd *exec.Cmd
	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "":
		cmd = exec.CommandContext(ctx, "wl-paste", "--no-newline", "--type", "text")
	case os.Getenv("DISPLAY") != "":
		cmd = exec.CommandContext(ctx, "xclip", "-o", "-selection", "clipboard")
	default:
		return "", false
	}
	cmd.Env = userEnviron()
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) || ctx.Err() != nil {
		return "", false
	}
	if err != nil { // nothing copied, or nothing that is text
		return "", true
	}
	return strings.ToValidUTF8(string(out[:min(len(out), maxClip)]), ""), true
}

func consoleUTF8() {}

// showError: the error is already printed. In a terminal ТЯГА waits, so that it can be read;
// started from a launcher there's nobody to read it there, so a notification says it.
func showError(msg string) {
	if !inTerminal() {
		desktopError(msg)
		return
	}
	fmt.Println("Press Enter to close.")
	fmt.Scanln()
}

// inTerminal: ТЯГА runs in a terminal and what's typed there goes to it.
func inTerminal() bool {
	front, err := unix.IoctlGetInt(int(os.Stdin.Fd()), unix.TIOCGPGRP)
	return err == nil && front == unix.Getpgrp()
}
