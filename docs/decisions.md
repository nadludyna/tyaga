# Decisions

Why ТЯГА is the way it is: what was chosen, why, and what was tried and rejected. By topic, as it
stands now; a decision that replaced an older one says what it was. Don't bring back something
rejected here without a new reason. A new decision goes under its topic, a couple of lines. The
history, with dates, is in git (this file was a dated log until 2026-11-29).

## What it is

- **Windows only.** For the owner's own use. Linux runs only as the test stand's browser mode.
  Rejected: macOS and Linux releases (nobody used them; a desktop window needs CGO and per-OS builds).
- **A downloader, not a show.** The window answers four things: where to paste, what I'll get, is it
  coming and how long, where is it. One compact two-line row per download, as Seal and 4K Video
  Downloader do. Rejected after trying them: falling notes, the link flying into its row, a game
  (bricks and a ball) while downloading, a log of steps, confetti. Each was fine alone; together they
  were noise, and the window grew as tall as the screen.
- **Portable: everything in a hidden `tyaga-data`** next to the exe (WebView2's data, yt-dlp's and
  Deno's caches too); delete it and nothing is left. Rejected: AppData (it piled up 519 MB the owner
  didn't know about), any fallback to the profile.
- **English by default**, Russian from the globe button.

## The window

- **Wails v3**: pure Go on Windows (no CGO), a tray icon, the same page; the exe ~13 MB. Rejected:
  bare WebView2 (window, tray and menus by hand), Wails v2 (no tray), Electron (100+ MB), Tauri (Rust).
- **Frameless and transparent: the cards are the window**, as tall as its content (rules 1b in
  `ui-principles.md`). It grows ahead of what's coming and never resizes during an animation:
  resizing a transparent window on Windows is slow, and that was the stutter the stand didn't show.
- **× hides to the tray** (said once, the first time; every time was annoying); downloads go on.
  Quit is in the tray menu. Rejected: a Quit button on the page.
- **Progress on the taskbar button** (ITaskbarList3) and in the tray icon's tooltip. Rejected: an
  always-on-top mini window (it covers the view).
- **Pin = always on top**, not "survives Win+D": Show desktop hides pinned windows too, as Windows does.
- **The tray icon's place is left to Windows**: forcing it means the registry, which ТЯГА doesn't touch.
- **Show file opens Explorer without a fake Alt key** (that broke Alt+Tab).
- **Awake at once when it comes back** (from the tray, un-minimised): the page asks on
  visibilitychange and focus. It used to wait for its next round, up to 3 s, the list and the
  fishing line standing still, then catching up in a jump.

## The tray menu

- **ТЯГА's own little window** in the app's look, not Windows' grey menu; a colour per action (the
  owner: colours tell them apart); the actions centred (the owner, knowing Windows keeps them left).
- **Live while it's open** (asked every 0.7 s, nothing once it closes): the download now ("17 MB of
  45 MB · 0:05 left", waiting, converting) with its line, and with several downloads or a playlist
  "40 % of all · download 2 of 5" and a second line. "All" is this go, what was added since the queue
  was last empty; what's over counts as all the way, so it never goes back. No speed: it didn't fit.
  A ✕ cancels the download now. Rejected (the owner): the video's picture, "download the copied link".
- **The fish and the ✕ on one line** through the middle of that block; the menu 296 px wide so the
  longest lines fit; a strip of sky over it. The stand answers it too (`trayCommon`).

## Pasting and the preview

- **Any paste works**: links without `https://` are found, a trailing comma dropped, the same video
  however written (youtu.be, watch?v=, shorts, music.) is one link; one already in the list isn't
  added again ("Already in the list"). The box says only "Paste links any way you like" (a longer
  text was cut off in the narrow Russian window).
- **A preview fills in as fast as each part can be had**: the picture from the id at once, the title
  from YouTube's oEmbed (~0.25 s), the rest from yt-dlp, at most four at a time (yt-dlp takes 5–10 s
  a link, 2.5 just to start).
- **It says how big the file will be** ("≈ 48 MB"), following the switches. From the formats `-J`
  already lists, picked the way yt-dlp picks them with ТЯГА's `-S` (`size.go`, the rule shared with
  `buildArgs` through `videoCodec`). A whole playlist gets no number: a wrong one is worse than none.
- **The options are one row of icons of one size** (32 px tall, 8 px apart, the window as wide as the
  row: 653), seen, not under a gear; a hint where the icon doesn't say it all. A word holds its place
  in both languages (the other one invisible), so switching moves nothing. Selected switches are
  tonal; solid orange only for Download and the progress. Rejected: hints on everything (they repeated
  the labels and were cut off), lighting up a changed icon.
- **Options only where they apply**, greyed out in place otherwise ("whole playlist" unless the link
  is a video in a playlist, "for editing" in audio, the fragment with several links): nothing moves.
- **The quality lists only the heights the video has**; no link or several: all of them.
- **Fragment is a slider and the chapters**, not typed times; a link's `?t=` starts it, as a chip
  that switches it off. Rejected: frame previews (storyboards), heavy and slow.
- **A drop-down grows out of its button as one shape**: a neutral outline, unrolling over 0.12 s
  (its shadow's room opens at the end), up when there's no room below; it rolls back up in 0.1 s; going
  to another one swaps at once. Rejected: an orange outline (too loud), a floating menu (looked unattached).

## Downloading

- **Audio first**, M4A (the original) or MP3.
- **For editing: H.264 + AAC**, which opens in any editor, up to 1080p, as far as YouTube has H.264;
  1440p or 4K picked: that quality in VP9 (more editors open it than AV1), its hint says so. "Best"
  stays H.264. Rejected: re-encoding 4K to H.264 (minutes per minute, a hot laptop, huge files).
- **Files go to Windows' Music and Videos** (as Windows names them, OneDrive included); a picked
  folder wins, "Music and Videos" in its menu goes back. Was `Downloads\YouTube`, then
  `Downloads\ТЯГА\Аудио|Видео`.
- **Covers: the album the track is really from.** YouTube Music naming the album: only that album's
  Apple Music cover, else its own thumbnail; a plain video: the album where the song first came out.
  Rejected: the first catalogue match (compilation covers), searching YouTube Music for every video
  (no public API, slow, can find a cover version).
- **The YouTube sign-in is read afresh from the browser the person uses**, before every download;
  ТЯГА's own sign-in window only for Chrome and Edge, whose cookies Windows locks; a
  `youtube-cookies.txt` by hand works too. Rejected: a one-off cookie export (it goes stale).
- **A playlist with skipped videos is done**, named after the playlist, with a note and Retry for
  what's missing. Rejected: failing all of it over one private video.
- **Cancel removes the half-done pieces; finished files stay.** Quit keeps everything, to resume.
  Rejected (tried 2026-11-29): removing the finished ones too; one slip on ✕ near the end of a long
  playlist would throw all of it away.
- **What was unfinished comes back after a restart** (`queue.json`), stopped; Retry resumes it.
  Finished rows don't: the list starts clean.
- **ТЯГА keeps the unpacked yt-dlp** in `tyaga-data\bin`, even with another yt-dlp installed: 0.8 s
  to start instead of 2–2.5 (the one-file exe unpacks itself every run). Updated by the release's
  checksum list (0.17 s; `-U` took 2–3 s).
- **Security**: a double-click opens only sound and video (yt-dlp takes plain links to any file: a
  downloaded .exe would have run); options from the page and `queue.json` keep to known values;
  titles and errors are shown as text only.

## The list

- **In the order added**, done on top, then what's downloading, then what waits; it scrolls to the
  running one. Rejected: newest first (a long queue upside down, the running one out of sight).
- **Numbers say what they count** ("video 2 of 12", "40 % of all", "3 MB of 4 MB"). Rejected: "2 / 3", "63 %".
- **Row and list actions are 32 px framed icon buttons** side by side. Rejected: stacked (taller than
  the row's picture), words in them (a hole in English, the summary cut).
- **Copy the file to the clipboard** (CF_HDROP) beside Show file: most files go to Telegram, Ctrl+V
  attaches it. Rejected: a "Send to Telegram" button.
- **Clear finished speaks inside the window**, in the list's header (or under the hook when the list
  is gone), with a tonal Undo. Rejected: a counting-down "Undo · 7" line (the window grew and shrank
  around it), a snackbar (glared in light, looked stuck on in dark).
- **The fishing line** follows the numbers with a soft spring and never goes back; when 100 % comes in
  one step the fish swims the rest (up to 1.3 s). A playlist's line is the current track, the fish
  swimming out over the right edge and back in from the left at each new one; how far the whole list
  is stays in words. Converting is the fish being drawn in, a tug now and then. The line and the fish
  go away as one, the lane folding after. Its place is under the row, full width. The fish is `S = 7`
  (in `ui/page.js`; about 17 px with its tail), smaller than the 8.5 it was: the owner. Rejected: one line
  for the whole list (a pixel per track), a leap at each track (it went over the row above),
  somersaults while converting (read as a spinner), the line under the text only (a hole).

## Motion and look

- **Every state change moves, briefly** (rule 1a in `ui-principles.md`), and is checked frame by
  frame on the stand. What takes another's place in the same frame comes in from a third of its
  opacity on the decelerating curve (from nothing it blinked: an empty card between the previews and
  the list). The whole list cleared fades out in 0.15 s, then the window shrinks once (in one frame it
  popped; folding it first made the window shrink and grow again).
- **Nothing moves while nothing happens.** The window is transparent: every moving pixel makes Windows
  redraw under it, 5–17 % CPU idle on the owner's PC. Motion only while downloading and in answer to a click.
- **Hover, press and keyboard focus are clearly visible** on every control; hover and press about
  twice as fast as at first (the owner: snappy).
- **A sun/moon theme button**, Windows' theme until clicked; a growing circle (View Transitions).
- **The scene: a sky over the header, water under the list** (reeds, fish, the float); fainter
  across the rest (the owner: "no fanaticism"): the sky over the whole header but never under its
  buttons (gulls there read as more icons), a wave between the cards, a short wave with a fish under a
  drop-down, a sky strip over the tray menu. All still, drawn once. Not the hints: there for a second.

## Speed

- **Measured before changing**: the stand, every common action with the CPU 6× slower, frame by
  frame. Clicks, drop-downs and switches fit in a frame; the cost is drawing while downloading, and
  on Windows what DWM redraws under the transparent window. So no rewrite: it wouldn't be faster.
- **New rows grow in one layout, folded lines aren't drawn**: the worst frame 83 → 24 ms.
- **Fade-ins that end where the element already is fill "backwards"**, not "both": a filling animation
  kept each picture and preview on a layer of its own for good (24 layers → 13 while downloading). Not
  the cards: their "both" leaves a transform the drop-downs inside are placed by. The total CPU change
  was within the stand's noise; if it helps, it's on Windows' compositor.

## How it's checked and shipped

- **The stand and its checks** (`stand/README.md`; the list in `CLAUDE.md`): the layout in every
  state, scenarios used the way people use the page, pixel snapshots for anything that mustn't change
  the look. CI runs what a pull request touches; docs alone run nothing. Before CI checked the page,
  a typo that killed it passed green.
- **Test builds by one PowerShell line** that clones the branch fresh into the owner's builds
  folder (building from his own clone picked up `main` by mistake).
- **The page in `ui/`: three files, one document when served.** `index.html` (the markup),
  `page.css`, `page.js`; at start ТЯГА puts the style and the script back inside the page
  (`inlinePage`), byte for byte what it was, so the window still loads one document with nothing to
  wait for. Was one 2,800-line `index.html`. The Go stays one flat `package main` in the root:
  rejected splitting it into packages (`internal/cover`, ...), since the files share the tools, the
  log and the jobs, it would be a refactor of exported names for the folders' sake, and the `.syso`
  icon has to sit next to `main` anyway.
- **One piece of work = one branch = one PR.** Releases only for Windows x64 and ARM64.
