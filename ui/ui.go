// Package ui is the page, built into the program: ТЯГА is one file.
package ui

import "embed"

// Page is the page: its markup, look and script are three files to read and change apart, and one
// document when served (inlinePage in app/server.go).
//
//go:embed index.html page.css page.js
var Page embed.FS

// Menu is the tray icon's menu on Windows, a little page of its own (app/window_windows.go).
//
//go:embed menu.html
var Menu []byte

// Fonts is the page's font, Onest (SIL Open Font License, fonts/OFL.txt): inside the program, so the
// window looks the same on every computer and needs no internet.
//
//go:embed fonts/*.woff2
var Fonts embed.FS
