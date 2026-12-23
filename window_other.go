//go:build !windows && !linux

package main

import "os"

// Neither Windows nor Linux (no release; development only): no window, the page opens in the browser.
func runWindow(token string) bool { return false }

var exitApp = func() { os.Exit(0) }

func windowControl(action string, n int) {}

// Signing in from ТЯГА needs its own window, so only on Windows and Linux (login.go).
const canLogin = false

func runLogin()              {}
func hasLoginWindow() bool   { return false }
func defaultBrowser() string { return "" }
func loginDir() string       { return "" }
func loginProfile() string   { return "" }
func loginCookies() string   { return "" }

func hideDataDir(string) {}

func desktopEntry() string { return "" }

var desktopNotice = func(title, text string) {}

func desktopError(msg string) {}
