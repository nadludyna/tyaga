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

ТЯГА downloads video and music from YouTube. Paste links in any form, see what you'll get and the estimated file size, pick video or audio, and get clean files with proper tags and real album covers. One small portable program for Windows: no installation, nothing left behind. The downloading itself is done by [yt-dlp](https://github.com/yt-dlp/yt-dlp).

<p align="center">
  <img src="docs/screenshot.png" width="640" alt="ТЯГА's window: the links box, one row of options, a finished song with its cover and a video downloading on the fishing line">
</p>

---

### // Get started

1. Download the zip from [Releases](../../releases/latest) (`windows-amd64` for most PCs, `windows-arm64` for ARM laptops) and unpack it into any folder you own (Desktop, Documents, another drive), not Program Files.
2. Run `tyaga.exe`. If Windows says "Windows protected your PC", choose "More info" → "Run anyway": the program isn't code-signed, which is normal for small projects.
3. Paste links, press **Download**. Music goes to your **Music** folder, video to **Videos**.

On first launch ТЯГА downloads yt-dlp, ffmpeg and Deno from their official GitHub releases (about 250 MB, once), verifies each against its published checksum, and stores them next to itself.

---

### // What it does

- **Paste anything.** Several links at once (two download at the same time), a chat message with links in it, links without `https://`, the same video twice: ТЯГА extracts every link, cleans it up and adds each video once.
- **Preview before downloading.** Each link shows its thumbnail and title right away, then the details: length, chapters, available qualities, sponsor segments that can be cut, and the estimated file size.
- **Video:** MP4 at the best quality or capped at a resolution you pick. "For editing" (the clapperboard) gives H.264 + AAC, which opens in DaVinci Resolve and any editor (YouTube has H.264 only up to 1080p; 1440p and 4K come in VP9).
- **Music:** MP3 (the default) or the original audio (M4A), clean tags, and the cover of the album the track actually comes from (via the Apple Music catalogue), not a compilation that includes the same song. A soundtrack or album uploaded track by track by a fan gets its real artist, track names and cover from MusicBrainz or Apple, not the uploader's channel; so does a single song uploaded by someone else's channel (found by its exact name and length). Lyrics from LRCLIB: plain in the tags (every player shows them), timed in a `.lrc` file next to the song (for players with scrolling lyrics).
- **Playlists, channels and albums.** A playlist or channel is saved to its own folder with numbered files, or as one file with a chapter per video; an album uploaded as one long video is split into tracks by its chapters. Deleted or private videos are skipped, and Retry downloads only what's missing.
- **Trim and skip sponsors:** download only part of a video (drag the slider ends or pick chapters; a link with `?t=` starts at that timestamp). SponsorBlock cuts out ads and "don't forget to subscribe" segments.
- **Progress:** one row per download, with its thumbnail, "17 MB of 45 MB · 3.5 MB/s · 0:05 left", and ТЯГА's fish moving along a fishing line. Progress also shows on the taskbar button and in the tray menu.
- **Resume after restart:** downloads that were unfinished when ТЯГА closed come back to the list and resume. Files that already exist aren't downloaded again.
- **Copy file to clipboard:** copy a finished file with one click and paste it into Telegram or any chat with Ctrl+V.

---

### // Good to know

- **Where files go.** Music to the Windows Music folder, video to Videos (wherever Windows keeps them, OneDrive included). The folder button sets a different folder; "Music and Videos" in its menu switches back.
- **Portable.** Everything ТЯГА stores (its tools and their caches, settings, sign-in, the log) is in one hidden `tyaga-data` folder next to `tyaga.exe`. Nothing goes to AppData or the registry. Delete the folder and ТЯГА leaves no trace.
- **Closing.** × hides ТЯГА to the tray and downloads continue. Quit is in the tray menu.
- **Light and dark, English and Russian.** The theme follows Windows until you pick one; the globe button switches the language.
- **Videos that require sign-in:** click the badge next to the logo; ТЯГА reads the sign-in from the browser you use. Cookies by hand work too: save them as `youtube-cookies.txt` next to the program. They give access to your account: never share or commit them.
- **Privacy and security.** ТЯГА connects only to the services it needs: YouTube (through yt-dlp, and its public oEmbed for a preview's title), GitHub (the tools and their updates, checked by checksum), Apple's iTunes Search API (album covers), MusicBrainz and its Cover Art Archive (the real album, artist and cover of a playlist uploaded by a fan; the pictures are served from archive.org), LRCLIB (`lrclib.net`, song lyrics), SponsorBlock (ad segments). No accounts, no analytics. The window is a page served by ТЯГА itself on `127.0.0.1` only, protected by a random token; yt-dlp runs with its user config and plugins disabled, and double-click opens only audio and video files.
- **Something went wrong?** Check `tyaga-data\tyaga.log`.

---

### // Run from source

Needs Windows 10 or 11, [Git](https://git-scm.com/) and [Go](https://go.dev/dl/) 1.26+.

```powershell
git clone https://github.com/nadludyna/tyaga.git
cd tyaga
go run .
```

`go run .` opens ТЯГА's window directly from source, with `tyaga-data` in the project folder (ignored by Git). To build the exe the same way releases are built:

```powershell
$env:CGO_ENABLED = "0"; go build -tags production -trimpath -ldflags "-s -w -H=windowsgui" -o tyaga.exe .
```

Releases are made from Actions → **Release** with a version like `v2.1.0`. Rules and checks for changing the code, including the test stand, are in `CLAUDE.md`.

| | |
|---|---|
| `main.go`, `app.go` | local server and API; logging, single-instance lock, shutdown |
| `jobs.go`, `size.go` | download queue, yt-dlp arguments and output parsing; file size estimate |
| `inspect.go` | fetching link info for the preview |
| `tools.go`, `ytdlp_unpacked.go` | downloading and updating yt-dlp, ffmpeg and Deno |
| `cover.go`, `merge.go` | album covers; merging a playlist into one file |
| `queue.go`, `data.go` | queue persistence across restarts; the `tyaga-data` folder |
| `login.go` | YouTube sign-in |
| `window_windows.go` | window, tray icon and tray menu |
| `proc_*.go`, `media_*.go`, `window_other.go` | platform-specific code: processes, opening files, Music and Videos folders |
| `ui/` | the page: `index.html`, `page.css`, `page.js` (inlined into one page when served); `menu.html` (tray menu); the font |
| `winres/`, `rsrc_*.syso` | icon and version info embedded in the exe |
| `stand/` | test stand: the real program against a fake yt-dlp |
| `docs/` | window behaviour rules (`ui-principles.md`); design decisions and their reasons (`decisions.md`) |

---

### // How it was made

It began as a batch script around yt-dlp and grew into a Go program with its own window, built with Claude as the coding agent.

- [yt-dlp](https://github.com/yt-dlp/yt-dlp), [ffmpeg](https://ffmpeg.org/) and [Deno](https://deno.com/) do the downloading and converting. They are separate projects with their own licenses; ТЯГА doesn't bundle them, it downloads them from their official releases.
- [SponsorBlock](https://sponsor.ajay.app/) for the ad segments, Apple's iTunes Search API and [MusicBrainz](https://musicbrainz.org/) with the [Cover Art Archive](https://coverartarchive.org/) for the albums and covers, [LRCLIB](https://lrclib.net/) for the lyrics.
- Font: [Onest](https://github.com/googlefonts/onest), SIL OFL 1.1.

---

### // The name

**ТЯГА** (say *TYA-ga*; the file is `tyaga`) is Russian and Ukrainian for *pull*, *traction*, from *тянуть*, "to pull"; pulling a file down off the internet is *стянуть*. The icon says the same: a hook that caught a fat fish with a play button on its side.

---

<p align="center">
  <a href="https://github.com/nadludyna"><b>nadludyna</b></a> · <a href="LICENSE">MIT</a>
</p>
