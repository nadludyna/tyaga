//go:build !windows

package main

// Linux: processes, opening files and folders, the clipboard.

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// hideWindow puts the process into its own group, so yt-dlp can be stopped together with ffmpeg.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killTree stops the whole process group.
func killTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

// openURL and openFolder open a link or a folder in the default program.
func openURL(url string)    { openWith(url) }
func openFolder(dir string) { openWith(dir) }
func openFile(path string)  { openWith(path) }

// revealFile shows the file in the file manager, selected where it supports that (through
// D-Bus), otherwise just its folder.
func revealFile(path string) {
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	cmd := exec.Command("dbus-send", "--session", "--dest=org.freedesktop.FileManager1", "--type=method_call",
		"/org/freedesktop/FileManager1", "org.freedesktop.FileManager1.ShowItems",
		"array:string:"+uri, "string:")
	cmd.Env = userEnviron()
	if err := cmd.Run(); err != nil {
		openWith(filepath.Dir(path))
	}
}

func openWith(target string) {
	cmd := exec.Command("xdg-open", target)
	cmd.Env = userEnviron()
	cmd.Start()
}

// copyFile puts the file itself on the clipboard, to paste into a chat or a file manager: as a
// file link (text/uri-list), with wl-copy (Wayland) or xclip (X11). Without either (the test
// stand) it says it can't, and the page says so.
func copyFile(path string) bool { return copyFiles([]string{path}) }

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

func consoleUTF8() {}

// showError: the error is already printed to the terminal, wait so it can be read.
func showError(msg string) {
	fmt.Println("Press Enter to close.")
	fmt.Scanln()
}
