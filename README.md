<p align="center">
  <img src="winres/icon.svg" width="112" alt="">
</p>

<h1 align="center">ТЯГА</h1>

<p align="center">
  <b>Paste a YouTube link, get a file.</b><br><br>
  <a href="../../releases/latest"><b>Download for Windows →</b></a>
</p>

<p align="center">
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/nadludyna/tyaga?style=flat-square&label=release&labelColor=101510&color=ff6b2c" alt="Latest release"></a>
  <a href="../../actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/nadludyna/tyaga/ci.yml?style=flat-square&label=tests&labelColor=101510" alt="Tests"></a>
  <img src="https://img.shields.io/badge/WINDOWS_10_%C2%B7_11-101510?style=flat-square" alt="Windows 10 and 11">
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-101510?style=flat-square" alt="License: MIT"></a>
</p>

ТЯГА downloads video and music from YouTube. Paste links any way you like, see what you'll get and about how big it is, pick video or audio, and get clean files with proper tags and real album covers. One small portable program for Windows: nothing to install, nothing left behind. The downloading itself is done by [yt-dlp](https://github.com/yt-dlp/yt-dlp).

<p align="center">
  <img src="docs/screenshot.png" width="640" alt="ТЯГА's window: the links box, one row of options, a finished song with its cover and a video downloading on the fishing line">
</p>

---

### // Get started

1. Download the zip from [Releases](../../releases/latest) (`windows-amd64` for most PCs, `windows-arm64` for ARM laptops) and unpack it into a folder of your own: Desktop, Documents, another drive, not Program Files.
2. Run `tyaga.exe`. If Windows says "Windows protected your PC", choose "More info" → "Run anyway": the program isn't signed, which is usual for small projects.
3. Paste links, press **Download**. Music goes to your **Music** folder, video to **Videos**.

On the first start ТЯГА fetches yt-dlp, ffmpeg and Deno from their official GitHub pages (about 250 MB, once), checks each against its published checksum, and keeps them next to itself.

---

### // What it does

- **Any paste works.** Several links at once, a chat message with links in it, links without `https://`, the same video twice: ТЯГА finds every link, cleans it and adds each video once.
- **A preview first.** Each link shows its picture and title at once, then what's in it: length, chapters, the qualities there are, ads that can be cut, and about how big the file will be.
- **Video:** MP4 at the best quality or capped at a height you pick. "For editing" (the clapperboard) gives H.264 + AAC, which opens in DaVinci Resolve and any editor (YouTube has H.264 only up to 1080p; 1440p and 4K come in VP9).
- **Music:** the original track (M4A) or MP3, clean tags, and the cover of the album the track is really from (the Apple Music catalogue), not of a compilation that has the same song.
- **Playlists, channels and albums.** A playlist or channel goes into a folder of its own, numbered, or into one file with a chapter per video; an album uploaded as one long video is split into tracks by chapters. A deleted or private video is skipped, and Retry fetches only what's missing.
- **Only what you want:** a piece of a video (drag the ends on a slider or pick chapters; a link with `?t=` starts where the link does), and no sponsors: SponsorBlock cuts the ads and the "don't forget to subscribe" bits.
- **Clear progress:** one row per download, with its picture, "17 MB of 45 MB · 3.5 MB/s · 0:05 left", and ТЯГА's fish swimming along a line. The taskbar button and the tray icon's menu show it too.
- **Nothing lost:** what was still downloading when ТЯГА closed is back in the list next time, and resumes. A file that's already there isn't downloaded again.
- **Into a chat in one go:** copy a finished file with one click and paste it into Telegram or any chat with Ctrl+V.

---

### // Good to know

- **Where files go.** Music to Windows' Music folder, video to Videos (wherever Windows keeps them, OneDrive included). The folder button picks another folder; "Music and Videos" in its menu goes back.
- **Portable.** Everything ТЯГА keeps (its tools, their caches, settings, sign-in, the log) is in one hidden `tyaga-data` folder next to `tyaga.exe`. Nothing goes to AppData or the registry. Delete the folder and ТЯГА is gone.
- **Closing.** × hides ТЯГА to the tray and downloads go on. Quit is in the tray icon's menu.
- **Light and dark, English and Russian.** The theme follows Windows until you pick one; the globe button switches the language.
- **Videos that need a sign-in:** one click on the badge by the logo; the sign-in is read from the browser you use. Cookies by hand work too: save them as `youtube-cookies.txt` next to the program. They are the keys to your account: never share or commit them.
- **Privacy and security.** ТЯГА talks only to what it needs: YouTube (through yt-dlp, and its public oEmbed for a preview's title), GitHub (the tools and their updates, checked by checksum), Apple's iTunes Search API (album covers), SponsorBlock (ad segments). No accounts, no analytics. The window is a page served by ТЯГА itself on `127.0.0.1` only, behind a random token; yt-dlp runs with its own configuration and plugins ignored, and a double-click opens only sound and video files.
- **Something went wrong?** `tyaga-data\tyaga.log` says what happened.

---

### // Run from source

Needs Windows 10 or 11, [Git](https://git-scm.com/) and [Go](https://go.dev/dl/) 1.26+.

```powershell
git clone https://github.com/nadludyna/tyaga.git
cd tyaga
go run .
```

`go run .` opens ТЯГА's window straight from the source, with its `tyaga-data` folder in the project folder (ignored by Git). To build the exe as the releases do:

```powershell
$env:CGO_ENABLED = "0"; go build -tags production -trimpath -ldflags "-s -w -H=windowsgui" -o tyaga.exe .
```

Releases are made from Actions → **Release** with a version like `v2.1.0`. The rules and checks for changing the code, the test stand included, are in `CLAUDE.md`.

| | |
|---|---|
| `main.go`, `app.go` | the local server and its API; the log, one ТЯГА at a time, quitting |
| `jobs.go`, `size.go` | the queue, yt-dlp's command line, reading its output; how big a download will be |
| `inspect.go` | looking a link up before downloading |
| `tools.go`, `ytdlp_unpacked.go` | getting yt-dlp, ffmpeg and Deno, and keeping them up to date |
| `cover.go`, `merge.go` | album covers; a playlist glued into one file |
| `queue.go`, `data.go` | what survives a restart; the `tyaga-data` folder |
| `login.go` | the YouTube sign-in |
| `window_windows.go` | the window, the tray icon and its menu |
| `proc_*.go`, `media_*.go`, `window_other.go` | what differs on Windows: processes, opening files, the Music and Videos folders |
| `ui/` | the page: `index.html`, `page.css`, `page.js` (one page when served); `menu.html`, the tray menu; the font |
| `winres/`, `rsrc_*.syso` | the icon and version info built into the exe |
| `stand/` | the test stand: the real program against a fake yt-dlp |
| `docs/` | how the window must behave (`ui-principles.md`); why things are the way they are (`decisions.md`) |

---

### // How it was made

It began as a batch script around yt-dlp and grew into a Go program with its own window, built with Claude as the coding agent.

- [yt-dlp](https://github.com/yt-dlp/yt-dlp), [ffmpeg](https://ffmpeg.org/) and [Deno](https://deno.com/) do the downloading and converting. They are separate projects with their own licenses; ТЯГА doesn't ship them, it fetches them from their official pages.
- [SponsorBlock](https://sponsor.ajay.app/) for the ad segments, Apple's iTunes Search API for the covers.
- Font: [Onest](https://github.com/googlefonts/onest), SIL OFL 1.1.

---

### // The name

**ТЯГА** (say *TYA-ga*; the file is `tyaga`) is Russian and Ukrainian for *pull*, *traction*, from *тянуть*, "to pull"; pulling a file down off the internet is *стянуть*. The icon says the same: a hook that caught a fat fish with a play button on its side.

---

<p align="center">
  <a href="https://github.com/nadludyna"><b>nadludyna</b></a> · <a href="LICENSE">MIT</a>
</p>
