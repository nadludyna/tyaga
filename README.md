<p align="center">
  <img src="winres/icon.svg" width="112" alt="">
</p>

<h1 align="center">ТЯГА</h1>

<p align="center">
  <b>Yanks video and music out of YouTube by the lip.</b><br><br>
  <a href="../../releases/latest"><b>Download for Windows and Linux →</b></a>
</p>

<p align="center">
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/nadludyna/tyaga?style=flat-square&label=release&labelColor=101510&color=ff6b2c" alt="Latest release"></a>
  <a href="../../actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/nadludyna/tyaga/ci.yml?style=flat-square&label=tests&labelColor=101510" alt="Tests"></a>
  <img src="https://img.shields.io/badge/WINDOWS_10_%C2%B7_11-101510?style=flat-square" alt="Windows 10 and 11">
  <img src="https://img.shields.io/badge/LINUX-101510?style=flat-square" alt="Linux">
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-101510?style=flat-square" alt="License: MIT"></a>
</p>

Paste a link or type a name, pick video or audio, and get a clean file with proper tags and the real album cover. One small portable program for Windows and Linux, nothing to install. The downloading itself is done by [yt-dlp](https://github.com/yt-dlp/yt-dlp).

<p align="center">
  <img src="docs/screenshot.png" width="640" alt="ТЯГА's window: the box for a link or a name, the options, a pasted video's card, and under the waterline a finished song and a video downloading on the fishing line">
</p>

---

### // Get started

1. Download ТЯГА from [Releases](../../releases/latest) (`amd64` for most computers) and unpack it into a folder of your own (on Windows, not Program Files).
2. Run it. If Windows says "Windows protected your PC", choose "More info" → "Run anyway": the program isn't code-signed.
3. Copy a link, press **Paste**, then **Download**. Music goes to your **Music** folder, video to **Videos**.

The first start downloads yt-dlp, ffmpeg and Deno, about 280 MB, once.

**On Linux** ТЯГА's own window needs GTK4 and WebKitGTK 6.0 (Arch: `sudo pacman -S webkitgtk-6.0`). Without them it opens in a window of Chromium, Chrome, Brave, Edge or Vivaldi, or in a tab of your browser. The copy button needs `wl-clipboard` (`xclip` on X11). To add ТЯГА to the app menu, with your own folder in place of `~/Apps/tyaga`:

```bash
mkdir -p ~/.local/share/applications
~/Apps/tyaga/tyaga -desktop > ~/.local/share/applications/tyaga.desktop
```

---

### // What it does

- **Takes anything.** A link, ten links, a chat message with links in it, or a name to search YouTube for.
- **Shows what you'll get.** Each link is a card with its length, file size and options.
- **Video and music.** MP4 in the quality you pick, MP3 or the original M4A, with tags, lyrics and the cover of the real album.
- **Playlists, channels, albums.** As numbered files or as one file with chapters. An album in one long video is split into tracks.
- **Only the part you want.** Cut a fragment by time or by chapter. Ads, and the talking in music, are cut out with SponsorBlock.
- **Stop and resume.** A download continues from where it was, even after a restart.
- **Edit and share.** The pencil changes a file's title and author; one click copies a finished file, ready to paste into any chat.

---

### // Good to know

- **Portable.** Everything ТЯГА keeps is in one hidden folder next to it: `tyaga-data` on Windows, `.tyaga-data` on Linux. Delete it and nothing is left. The log is there too, `tyaga.log`.
- **Closing the window** hides ТЯГА to the tray, and downloads continue. Quit is in the tray's menu. With no tray (GNOME), ТЯГА quits once the downloads are done.
- **Sign-in.** For a video that needs it, press Sign in on its card. Or save your cookies as `youtube-cookies.txt` next to the program; they give access to your account, so never share them.
- **Private.** No accounts, no analytics. What ТЯГА connects to, and why, is in [`docs/privacy.md`](docs/privacy.md).
- **Updates itself** and yt-dlp; each new version is checked against its published checksum.

---

### // Run from source

Needs [Go](https://go.dev/dl/) 1.26+.

```sh
git clone https://github.com/nadludyna/tyaga.git
cd tyaga
go run .
```

On Linux `go run -tags purego .` gives ТЯГА's own window instead of the browser's. The release build is in [`release.yml`](.github/workflows/release.yml), the rules and checks for changing the code in [`CLAUDE.md`](CLAUDE.md).

| | |
|---|---|
| `app/` | the program; [which file is for what](app/README.md) |
| `ui/` | the page it shows |
| `stand/` | the test stand: the real program against a fake yt-dlp |
| `winres/` | the icon |
| `docs/` | how the window must behave, and why things are the way they are |

---

### // How it was made

It began as a batch script around yt-dlp and grew into a Go program with its own window, built with Claude as the coding agent.

- [yt-dlp](https://github.com/yt-dlp/yt-dlp), [ffmpeg](https://ffmpeg.org/) and [Deno](https://deno.com/) are separate projects with their own licenses; ТЯГА downloads them from GitHub (ffmpeg in yt-dlp's build).
- Data: [SponsorBlock](https://sponsor.ajay.app/), Apple's iTunes Search API, [MusicBrainz](https://musicbrainz.org/), [Cover Art Archive](https://coverartarchive.org/), [LRCLIB](https://lrclib.net/).
- Font: [Onest](https://github.com/googlefonts/onest), SIL OFL 1.1.

---

### // The name

**ТЯГА** (say *TYA-ga*) is Russian and Ukrainian for *pull*; pulling a file off the internet is *стянуть*. The icon is the eye of the fish that got pulled out.

---

<p align="center">
  <a href="https://github.com/nadludyna"><b>nadludyna</b></a> · <a href="LICENSE">MIT</a>
</p>
