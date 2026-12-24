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

ТЯГА downloads video and music from YouTube. Paste a link or type a name, see what you'll get and how big it is, pick video or audio, and get clean files with proper tags and real album covers. One small portable program for Windows and Linux: no installation, nothing left behind. The downloading itself is done by [yt-dlp](https://github.com/yt-dlp/yt-dlp).

<p align="center">
  <img src="docs/screenshot.png" width="640" alt="ТЯГА's window: the box for a link or a name, the options, a pasted video's card, and under the waterline a finished song and a video downloading on the fishing line">
</p>

---

### // Get started

1. Download the zip from [Releases](../../releases/latest) (`windows-amd64` for most PCs, `windows-arm64` for ARM laptops) and unpack it into any folder you own (Desktop, Documents, another drive), not Program Files.
2. Run `tyaga.exe`. If Windows says "Windows protected your PC", choose "More info" → "Run anyway": the program isn't code-signed, which is normal for small projects.
3. Copy a video's link, press **Paste**, then **Download**. Or type a name and pick from what YouTube finds. Music goes to your **Music** folder, video to **Videos**.

On first launch ТЯГА downloads yt-dlp, ffmpeg and Deno from their official GitHub releases (about 280 MB to download, 540 MB on the disk, once), verifies each against its published checksum, and stores them next to itself. Links pasted meanwhile start by themselves when it's done.

**On Linux** (made on and for [Omarchy](https://omarchy.org), works on any desktop):

1. Download `linux-amd64` (or `linux-arm64`) from [Releases](../../releases/latest) and unpack it into a folder of your own, e.g. `~/Apps`.
2. Run `tyaga`. Its window is its own, frameless and transparent as on Windows, when GTK4 and WebKitGTK 6.0 are installed (Arch: `sudo pacman -S webkitgtk-6.0`; most desktops have GTK4 already). Without them the window is an app window of a Chromium-family browser (Chromium, Chrome, Brave, Edge, Vivaldi), with a profile of its own; `TYAGA_WINDOW=browser` asks for that one anyway. ffmpeg and Deno from your package manager are used if they're there; otherwise ТЯГА downloads them, as on Windows. yt-dlp is ТЯГА's own copy, kept up to date (distribution packages lag behind YouTube's changes); an installed one that isn't old is used only until that copy has arrived.
3. To have ТЯГА in the app launcher (Walker in Omarchy), let it write its launcher once:

```bash
~/Apps/tyaga/tyaga -desktop > ~/.local/share/applications/tyaga.desktop
```

On Hyprland the window floats by itself, centred, as wide as its buttons and as tall as the list needs: ТЯГА asks Hyprland through its control socket, so nothing has to go into `hyprland.conf`. On other desktops ТЯГА's own window is moved by its header; the browser's window has the desktop's own title bar.

---

### // What it does

- **Paste anything.** Several links at once (two download at the same time), a chat message with links in it, links without `https://`, the same video twice: ТЯГА finds every link and adds each video once. Links can be dragged onto the window, or given to the program: `tyaga <link>…`. Ctrl+Z brings back what was removed.
- **Search by name.** Type a song or a video into the same box and press Enter: YouTube's results open under it. Click one to choose it, "+" to add several.
- **See what you'll get.** Each link becomes a card with its picture, title, channel, length and file size, and with what can be done with it: a fragment, without the ads, split into tracks, as one file. A video that can't be downloaded (private, removed, on air) says so right there.
- **Video:** MP4 at 1080p unless you pick another quality; the list shows only what the video has, with sizes. Up to 1080p it's H.264 + AAC, which plays anywhere and opens in DaVinci Resolve and any editor; YouTube has 1440p and 4K only in VP9.
- **Music:** MP3 (the default) or the original audio (M4A), clean tags, and the cover of the album the track actually comes from (via the Apple Music catalogue), not a compilation that includes the same song. A soundtrack or album uploaded track by track by a fan gets its real artist, track names and cover from MusicBrainz or Apple, not the uploader's channel; so does a single song uploaded by someone else's channel (found by its exact name and length). Lyrics from LRCLIB: plain in the tags (every player shows them), timed in a `.lrc` file next to the song (for players with scrolling lyrics).
- **Playlists, channels and albums.** A playlist or channel is saved to its own folder with numbered files, or as one file with a chapter per video; open its list ("All tracks") to pick only some of the videos; an album uploaded as one long video is split into tracks by its chapters. Deleted or private videos are skipped, and Retry downloads only what's missing.
- **Fragments and sponsors:** download only part of a video (type the times, drag the slider or pick chapters). SponsorBlock cuts out ads and "don't forget to subscribe" segments, or the talking in a music video; a fragment is taken as it is.
- **Progress:** one row per download, with its picture, percent, "17 MB of 45 MB · 3.5 MB/s", the time left, and ТЯГА's fish moving along a fishing line. Progress also shows on the taskbar button (Windows) and in the tray icon's menu and tooltip.
- **Stop and resume:** Resume goes on from where a download was stopped, or from where ТЯГА was closed: unfinished ones wait in the list. When YouTube refuses, ТЯГА tries again by itself before it calls it a failure. Unfinished files are kept in a hidden folder of their own, never next to your music.
- **Edit title and author:** the pencil on a finished download changes its title and author; they are written into the file's tags and its name. Not for a playlist saved as separate files.
- **Copy file to clipboard:** copy a finished file (or all of them) with one click and paste it into Telegram or any chat with Ctrl+V (on Linux through `wl-copy` or `xclip`).

---

### // Good to know

- **Where files go.** Music to the Windows Music folder, video to Videos (wherever Windows keeps them, OneDrive included); on Linux to the Music and Videos folders `xdg-user-dirs` names (`~/Music`, `~/Videos`, or translated). The folder button sets a different folder; "Back to Music and Videos" in its menu switches back.
- **Portable.** Everything ТЯГА stores (its tools and their caches, settings, sign-in, the log, on Linux its window's browser or WebKit data) is in one hidden folder next to the program: `tyaga-data` on Windows, `.tyaga-data` on Linux. Nothing goes to AppData, the registry or `~/.config`. Delete the folder and ТЯГА leaves no trace.
- **No duplicates.** ТЯГА remembers what it downloaded (in `tyaga-data`): the same video in the same format into the same folder isn't downloaded again while its file is there, even renamed. Delete or move the file to get it again. The same video in another quality gets a file of its own.
- **Closing.** × (Super+W on Hyprland) hides ТЯГА to the tray and downloads continue. A click on the tray icon brings the window back; Quit is in the tray menu. On Linux the tray is waybar's (or KDE's; GNOME needs the AppIndicator extension); without a tray, ТЯГА quits once the window is closed and downloads are done.
- **Light and dark, English and Russian.** The theme follows the system until you pick one; the globe button switches the language.
- **Videos that require sign-in:** press Sign in on the video that asks for it; ТЯГА reads the sign-in from the browser you use, or, where it can't (Chrome and Edge on Windows, a Chromium whose cookies are locked with the keyring on Linux), opens Google's sign-in in a window of its own that closes once you're in. Cookies by hand work too: save them as `youtube-cookies.txt` next to the program. They give access to your account: never share or commit them.
- **Privacy and security.** ТЯГА connects only to the services it needs: YouTube (through yt-dlp, which also does the search, without your sign-in; its public oEmbed for a card's title, and `i.ytimg.com` for the pictures), the site a link leads to, if it's another one, with its pictures, GitHub (the tools, with newer ones looked for at start and once a day, and ТЯГА's own new versions: its latest release is asked for every 6 hours; all checked by checksum; if GitHub doesn't answer on the first start, one request to `www.youtube.com` tells whether it's only GitHub), Apple's iTunes Search API (album covers; the pictures come from its `mzstatic.com`), MusicBrainz and its Cover Art Archive (the real album, artist and cover of a playlist uploaded by a fan; the pictures are served from archive.org), LRCLIB (`lrclib.net`, song lyrics), SponsorBlock (ad segments), and Google's sign-in page (`accounts.google.com`) when you press Sign in. No accounts, no analytics. The clipboard is read only when you press Paste. The window is a page served by ТЯГА itself on `127.0.0.1` only (ТЯГА's own window on Linux gets it straight from the program; the browser's window reaches it as `tyaga.localhost`, which Chromium keeps on this computer), protected by a random token; on Linux that browser runs with its background networking, component downloads, sync, translation, spelling dictionaries and look-ups at Google turned off; yt-dlp runs with its user config and plugins disabled, and double-click opens only audio and video files.
- **Updates itself.** A new version is downloaded in the background and checked against the checksum GitHub publishes for it; a desktop notification says it's out, and the new version next to the old one in the window, or "Update to … now" in the tray menu, restarts into it (not while something downloads), otherwise it goes in at the next start. Downloading a release by hand still works.
- **Which version is running:** next to the name in the window, in the tray icon's tooltip, and `tyaga -version`.
- **Something went wrong?** Check `tyaga-data\tyaga.log` (`.tyaga-data/tyaga.log` on Linux).

---

### // Run from source

Needs Windows 10 or 11 or Linux, [Git](https://git-scm.com/) and [Go](https://go.dev/dl/) 1.26+.

```powershell
git clone https://github.com/nadludyna/tyaga.git
cd tyaga
go run .
```

`go run .` opens ТЯГА's window directly from source, with `tyaga-data` (`.tyaga-data` on Linux) in the project folder (ignored by Git). To build it the same way releases are built:

```powershell
$env:CGO_ENABLED = "0"; go build -tags production -trimpath -ldflags "-s -w -H=windowsgui" -o tyaga.exe .
```

```bash
CGO_ENABLED=0 go build -tags production,purego -trimpath -ldflags "-s -w" -o tyaga .
```

On Linux `purego` builds in ТЯГА's own window (GTK4 and WebKitGTK, loaded when it starts, no CGO); `go run -tags purego .` runs it from source, plain `go run .` gives the browser's window.

Releases are made from Actions → **Release** with a version like `v2.1.0`. Rules and checks for changing the code, including the test stand, are in `CLAUDE.md`.

| | |
|---|---|
| `main.go`, `app.go` | local server and API; logging, single-instance lock, shutdown |
| `jobs.go`, `auto.go`, `fragment.go`, `lines.go` | download queue, yt-dlp arguments and output parsing; waiting for the look at a link; a fragment's progress; reading long lines |
| `size.go` | qualities, the choice of formats, the file size estimate |
| `inspect.go`, `links.go` | fetching link info for a card; the forms a link comes in, and why a video can't be downloaded |
| `search.go` | search by name |
| `given.go` | links given to the program (`tyaga <link>`), also to one that is already running |
| `work.go`, `place.go` | a download's working folder: unfinished files, resuming, cleaning up; moving finished files out of it under free names |
| `tools.go`, `toolfiles.go`, `ytdlp_unpacked.go` | downloading and updating yt-dlp, ffmpeg and Deno; unpacking them safely |
| `update.go` | ТЯГА's own updates |
| `cover.go`, `album.go`, `lyrics.go` | album covers; real artists and albums; lyrics |
| `merge.go`, `tracks.go` | joining a playlist into one file; splitting an album into tracks |
| `edit.go` | the pencil: a finished file's title and author, into its tags and its name |
| `queue.go`, `data.go` | queue persistence across restarts; the `tyaga-data` folder |
| `archive.go`, `again.go` | what was downloaded, so a renamed file isn't fetched again; pointing to the row that already has it |
| `words.go`, `notices.go` | the words outside the page in both languages; notifications |
| `login.go` | YouTube sign-in |
| `window_windows.go` | Windows: window, tray icon and tray menu |
| `window_linux.go`, `window_gtk_linux.go`, `tray_linux.go`, `notices_linux.go` | Linux: the browser's app window, ТЯГА's own GTK window, Hyprland, the sign-in window; tray icon, folder dialog, notifications (D-Bus) |
| `proc_*.go`, `media_*.go`, `window_other.go` | platform-specific code: processes, opening files, the clipboard, Music and Videos folders |
| `ui/` | the page: `index.html`, `page.css`, `page.js` (inlined into one page when served); `menu.html` (Windows tray menu); the font |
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

**ТЯГА** (say *TYA-ga*; the file is `tyaga`) is Russian and Ukrainian for *pull*, *traction*, from *тянуть*, "to pull"; pulling a file down off the internet is *стянуть*. The icon is the eye of the fish that got pulled out, with a play button for a pupil.

---

<p align="center">
  <a href="https://github.com/nadludyna"><b>nadludyna</b></a> · <a href="LICENSE">MIT</a>
</p>
