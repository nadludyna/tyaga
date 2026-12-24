// ТЯГА (TYAGA) downloads video and audio from YouTube with yt-dlp. The program is in app/, the page
// it shows in ui/.
package main

import "github.com/nadludyna/tyaga/app"

// version is set when a release is built (see .github/workflows/release.yml).
var version = "dev"

func main() { app.Run(version) }
