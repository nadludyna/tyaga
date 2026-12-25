# ТЯГА: notes for AI agents (and people) working on this repo

ТЯГА (pronounced *TYA-ga*; file name `tyaga`) downloads video and music from YouTube with yt-dlp.
It is a **Windows and Linux app**: one Go program (no CGO) with its own window and tray icon. On
Windows: Wails v3 and WebView2; the tray menu is a separate small window (`ui/menu.html`). On
Linux (the owner has CachyOS with KDE Plasma on Wayland; Hyprland is handled too): the program
serves the page on `127.0.0.1` and shows it as an app window of a Chromium-family browser
(`window_linux.go`); the tray icon, its menu, notifications and the folder dialog go over D-Bus
(`tray_linux.go`). The window shows one embedded page (`ui/`: `index.html`, `page.css`,
`page.js`, merged into one document when served). With `-no-browser` (the test stand, CI) it's
only the server. There are no macOS releases.

`README.md` covers what ТЯГА does and how to run it from source, `app/README.md` where things are in
the code: the Go files named here are in `app/`.
`docs/ui-principles.md` defines how the window must behave; `docs/decisions.md` records why things
are the way they are, and what was tried and rejected. Read both before changing the page.

## Ground rules

- Everything in the repo (code, comments, docs, commits, PRs) is in **English**.
- Write the name as **ТЯГА** wherever people read it (the page, logs, messages, docs). Use Latin
  `tyaga` only for file and module names; the User-Agent header and environment variables stay
  ASCII.
- **Portable.** ТЯГА writes only to its hidden `tyaga-data` folder (`.tyaga-data` on Linux; next
  to the exe, or in the project folder under `go run .`) and to the downloads folder; the one
  exception is the Linux launcher's icon, `tyaga.png` next to the program (`tyaga -desktop`). No AppData,
  no registry, no `%USERPROFILE%\.cache`, no `~/.config` or `~/.local`. Anything new it stores goes into `tyaga-data`, with a line explaining
  why in the comment at the top of `data.go`. WebView2, the Linux window's browser and the external
  tools default to AppData and the user profile: always pass them a folder explicitly (see
  `toolEnv`, `cacheArgs` in `tools.go`, `browserArgs` in `window_linux.go`).
- **Minimal network access.** Every host ТЯГА contacts is listed in `docs/privacy.md`. A new network
  call needs a new line there, with a reason.
- **Never commit cookies** (`youtube-cookies.txt`, `*cookies*.txt`, `tyaga-data/`): they give
  access to someone's YouTube account. `.gitignore` excludes them; don't work around it.
- The page renders titles and errors as **text only** (never `innerHTML` with data from yt-dlp or
  YouTube). Options from the page and from `queue.json` are validated against known values
  (`cleanOptions`). Double-click opens only audio and video files (`isMedia`).

## Workflow

1. **Read before changing.** Read the code and docs around the change. Rejected features are
   listed in `docs/decisions.md`: don't bring one back without a new reason.
2. **Review your own work before showing it.** Nobody should have to point out a problem you
   could have found yourself. The checks are listed below. CI runs only what a PR touches: `Go`
   (`ci.yml`) for Go code and the page, `Page` (`page.yml`, the stand) for everything except docs. On a
   docs-only PR both workflows skip themselves (decided by each workflow's `changes` job) and
   count as passed; `check` and `page` are required to merge. Any new file type the program or
   the stand uses must not match the docs filter in `page.yml`.
3. **One PR per piece of work.** The description says what changed, why, how it was checked and
   what wasn't checked. A decision that changes how ТЯГА behaves gets a couple of lines in
   `docs/decisions.md` under its topic (what was chosen, why, what was rejected, what it
   replaced). Update the README when something users see or do changes, in
   a sentence: it is short on purpose.
4. **Releases** are made on GitHub: Actions → Release, with a version like `v1.2.0`. Never delete
   and recreate a release: a fix gets the next patch version (`v1.2.1`), a new feature the next
   minor (`v1.3.0`).

## Checks

From the repo root (on Windows: Git Bash; the stand also runs on Linux):

```sh
gofmt -l .                                   # must print nothing (CI fails on it, import order too)
go vet ./... && GOOS=windows go vet ./...    # run both: part of the code is Windows-only, part Linux-only
go test ./...                                # the merge and cover tests need ffmpeg in PATH
TYAGA_LIVE=1 go test ./app -run Live -v      # also calls the real YouTube, GitHub and Apple
node stand/syntax.js                         # checks that the page's script compiles
```

**The test stand** (`stand/README.md`) runs the real program against a fake yt-dlp that prints
the same output as the real one (a playlist, YouTube's rate-limit pauses, two-file videos, a 403,
long Windows paths), so every state can be tested without YouTube. `stand/run.sh` (Linux) or
`stand/run-windows.sh` prints the page's address. Then, with Playwright (`npm i playwright`, or
`CHROME=<path to a Chromium browser>`):

- `node stand/ci.js <address>`: layout checks (`stand/check.js`) in every state, both themes,
  both languages, wide and narrow. Must pass with no findings.
- `node stand/scenarios.js <address>`: end-to-end user scenarios (a pasted chat message, the
  same video linked three ways, ten links, cancel, a failure, a playlist, Clear during a
  download, the fishing line frame by frame). If you find a case by hand that it misses, add it.
- `node stand/snapshot.js <address> <dir>` before a change and
  `node stand/snapshot.js <address> <dir2> --compare <dir>` after: 320 screenshots compared
  pixel by pixel. Use it for any clean-up or refactor that must not change the look. Every
  differing pixel is either intended (say which) or a bug.

**Look at the result, don't only run checks.** Go through the whole page, not only the part you
changed, in every state: empty; the first start (fetching, unpacking, failed); one link's card, its
fragment and its playlist open; several links; a video that can't be downloaded; search (looking,
found, nothing found); queued; waiting (YouTube's pause); downloading; converting; done (audio,
video, a playlist as one file); a file that's gone; a finished row's title and author being edited
(the pencil); failed with Retry; stopped with Resume; drop-downs, the folder menu and a row's menu
open; the list folded. Wide (653 px) and narrow (~440 px), dark and light, English and Russian. Also check
sizes at Windows 125 % scaling (1536×824 work area), a common laptop setup. Look for: empty gaps,
misaligned elements, developer text on screen (paths, ids, `[youtube]` tags), status text that
doesn't match what is actually happening.

**Check transitions too.** List every state change your work affects (something appears,
disappears, expands, collapses, a view switches, the list clears, hover, press, the mouse leaving
and returning) and watch each one frame by frame on the stand (screenshots ~100 ms apart).
Anything that pops, disappears, jumps or snaps is a bug (rule 1a in `docs/ui-principles.md`).

**Test in the real window** for what a browser can't show (the window is transparent): flicker,
window resizing. Run `go run .` on Windows, or `stand/run-window.sh` with
`stand/record-window.ps1` to record it over a magenta background. On Linux, `go run .` on the
desktop; the page's Linux look is `&os=linux` (`&wm=hypr` for Hyprland) on the stand's address,
and `ci.js`, `scenarios.js` and `snapshot.js` take it too.

## Design rules

- **Page behaviour** (no layout jumps, the window height changes only on listed events, the UI
  never freezes, Nielsen's ten heuristics): see `docs/ui-principles.md`. Check every change
  against it.
- **Material 3 Expressive** is the design reference. Dark theme first; light must work too.
- **A downloader, not a show.** The window answers four questions and nothing else: where to
  paste, what I'll get, is it downloading and how long is left, where is the file. One compact
  row per download, no step-by-step log, no decorations that compete with that.
- **No empty gaps.** When an element is added or removed, rebalance its neighbours so the layout
  still fits together.
- **No layout shift on click.** A toggle must not change the size or position of any control.
  Each button reserves space for its label in both languages (the other one hidden), so
  switching the language doesn't shift anything.
- **An app, not a document.** Buttons and labels can't be selected with Ctrl+A or a stray click;
  only content worth copying can (the box, titles, errors).
- **Orange marks the next step**: solid for one button at a time (Paste in the empty window, Download
  once there is something to download, Sign in where nothing works without it) and for progress;
  selected toggles are tonal (a light tint with orange text). No orange borders or glows elsewhere,
  and the scene is water blue, not orange.
- **A value is written on its button** ("1080p", "MP3", the folder's name). A hint explains; it is
  never the only place that says what will happen.
- **Plain words in the UI.** This rule is about what users see in the window, not about how
  developer text is written. No paths, ids, tags or stack traces on the page. Errors say what
  happened and what to do; technical details only behind "Copy the error". Every UI string has a
  Russian translation in the `RU` table (or `RU_RE` for messages with numbers), and the layout
  check reports any string left in English.
- **No idle animation.** The window is transparent: any movement makes Windows redraw what's
  behind it, and idle animations cost 5–17 % CPU. Animate only during a download or in response
  to a click. Respect "reduce motion".
- **Light on weak laptops.** No `backdrop-filter` over animated elements; test with the CPU
  throttled 6× (Chromium devtools). Update the list in place, never rebuild it (a rebuild
  restarts animations and makes images flicker).
- **The fishing line** (a download's progress bar) follows progress with a soft spring: progress
  arrives in big steps every 0.7 s, and a stiff spring made it jerk. It never moves backwards.
  During a download the row shows the video's thumbnail; when done, the cover actually embedded
  in the file.

## Known pitfalls

- yt-dlp's `--print` enables quiet mode: without `--no-quiet` there's no progress output to read.
- YouTube makes yt-dlp sleep a few seconds per video ("Sleeping 5.00 seconds"): show it as
  waiting, not as a stuck download.
- Progress: for a playlist, the progress line is the current track; a video is two files (video
  ~90 %, audio ~10 %). Long videos come in fragments (HLS/DASH) and yt-dlp only *estimates* their
  size, far too low at first: when fragments exist, compute progress from them
  (`fragment_index / fragment_count`).
- Covers come from Apple's iTunes Search API (no key needed), only when artist and title clearly
  match; otherwise the thumbnail, cropped to a square if it's artwork between bars. One song
  appears on many releases and Apple often lists a compilation first: when YouTube Music names
  the album, only that album counts; otherwise use the album where the song first appeared.
  YouTube Music has no public API: don't build on its internal one.
- A fan's upload of an album or soundtrack is matched to the real album in MusicBrainz, then
  Apple (`album.go`). MusicBrainz allows one request a second and answers 503 when asked faster
  (`mb()` waits and retries); its covers come from the release group, not the release.
- The YouTube sign-in is re-read from the user's browser on every download. ТЯГА's own sign-in
  window exists only for Chrome and Edge, whose cookies can't be read on Windows, and on Linux for
  a Chromium whose cookies are locked with the keyring (yt-dlp's standalone Linux build has no
  keyring support).
- `exeName("yt-dlp")` returns plain `yt-dlp` on Linux, the same as the unpacked yt-dlp's folder
  name: on Linux an old one-file `bin/yt-dlp` gives way to the folder (`swapYtdlp`), and
  tests that run on CI (Linux) must not assume `.exe`.
- ffmpeg's Linux builds are `.tar.xz` packed with a 256 MB dictionary: the xz reader needs
  `DictCap` raised (`untarFiles`).
- The Linux test stand sets `FAKE_YTDLP`: then ТЯГА downloads none of its tools (`ownTools`).
- Hyprland's socket changed language: from 0.57 "dispatch X" runs Lua `hl.dispatch(X)` and the
  old "dispatch setfloating address:…" is an error. Every dispatch has both forms (`hyprAct` in
  `window_linux.go`); `TestHyprWindow` runs both against a stand-in socket.
- Mock data hides real problems: a demo page is not a test, use the stand. The fake yt-dlp's
  output is copied from the real one; when the real output changes, update the fake.

@AGENTS.md
