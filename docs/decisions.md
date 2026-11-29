# Decisions

A couple of lines per decision: what was chosen, why, what was rejected.
Updated at the end of every work session.

## 2026-11-18

- **Windows only.** ТЯГА is for the owner's own use, on Windows. Rejected: keeping macOS and
  Linux releases (nobody uses them, and a desktop window needs CGO and per-OS builds there).
  Linux stays only as browser mode for the test stand.
- **Wails v3 for the window.** Pure Go on Windows (no CGO), a tray icon out of the box, the
  same `index.html`; the exe grew from 7.5 to about 13 MB. Rejected: bare WebView2 (window, tray and menus by hand),
  Wails v2 (no tray), Electron (100+ MB), Tauri (Rust).
- **A frameless, transparent window: the cards are the window.** It looks like the app, not
  like a browser in a frame. The window height follows the content (no empty space, nothing
  cut off at 125 %).
- **× hides to the tray; Quit lives in the tray menu.** Downloads keep going with the window
  closed. The tray menu is ТЯГА's own little window in the app's style, not Windows' grey
  menu. Rejected: a Quit button on the page.
- **Portable: everything in a hidden `tyaga-data` next to the exe.** Download, run, delete
  the folder and nothing is left. WebView2's data goes there too, with caches trimmed.
  Rejected: AppData (it piled up 519 MB the owner didn't know about).
- **YouTube sign-in from Brave's cookies, read on every download.** Always fresh, nothing to
  copy by hand. Rejected: a one-off cookie export (goes stale), an in-app sign-in window as
  the main way (kept only for Chrome and Edge, whose cookies Windows locks).
- **Covers: the album the track is really from.** When YouTube Music gives the album, only
  that album's Apple Music cover; else its own thumbnail. A plain video gets the album where
  the song first came out (by the album's release date). Rejected: the first catalogue match
  (gave compilation covers), searching YouTube Music for every video (no public API, slow,
  can find a cover version).
- **Release CI builds only Windows x64 and ARM.**
- **Numbers say what they count** ("video 2 of 12", "40 % of all", "3 MB of 4 MB"). Rejected:
  bare "2 / 3" and "63 %".
- **A game (bricks and a ball) while downloading,** never interrupted by a finished
  download; the news shows above it. Rejected: confetti.
- **Every state change moves, briefly** (docs/ui-principles.md, rule 1a), checked frame by
  frame before every build.
- **One work session = one branch = one PR.** Fewer PRs, one place per session.

## 2026-11-19

- **A downloader, not a show.** The window answers four things: where to paste, what I'll
  get, is it coming and how long, where is it. One compact two-line row per download, the way
  Seal and 4K Video Downloader do it. Rejected after trying them this session: falling notes
  (everywhere), the link flying into its row (with notes and a ripple), the game, the step
  log. Each was fine alone; together they were noise and the window got as tall as the screen
  (feature creep). The owner's verdict, and he was right.
- **Nothing moves while nothing happens.** The window is transparent, so every moving pixel
  makes Windows redraw under it (DWM): 5–17 % CPU idle on the owner's PC. Motion only while
  downloading and in answer to a click.
- **Progress on the taskbar button** (ITaskbarList3) and in the tray tooltip: watch it with
  the window out of the way. Rejected: an always-on-top mini window (it covers the view).
- **Copy the file to the clipboard** (CF_HDROP) next to Show file: the owner sends most files
  to Telegram, Ctrl+V attaches it. Not a "Send to Telegram" button: he doesn't always.
- **Audio first**, M4A/MP3 next to it: he downloads music more often.
- **Fragment and "for editing" stay**, shown only where they apply. Options stay visible, not
  under a gear or in a dropdown: seen, not remembered.
- **"Whole playlist" greyed out** unless the link is a video inside a playlist, in its place,
  so nothing moves when you paste.
- **A playlist with skipped videos is done**, with a note and Retry for what's missing, and is
  named after the playlist. Rejected: failing the whole thing over one private video.
- **Hover, press and keyboard focus are clearly visible** on every control (a tint, a ripple
  from the click, an orange ring).
- **Hints only where the label doesn't say it all**, as one solid bubble placed to fit the
  window. Rejected: a hint on everything (they repeated the labels and were cut off).
- **A sun/moon theme button**, Windows' theme until clicked. One snapshot and a growing
  circle (View Transitions), cheap.
- **Selected switches are tonal**, solid orange only for Download and the bar.
- **Show file opens Explorer without a fake Alt key** (it broke Alt+Tab; confirmed fixed).
- **The window grows ahead** when a link is in the box, and never resizes during an animation:
  resizing a transparent window on Windows is slow and was the stutter the stand didn't show.
- **Test builds by one PowerShell line** that clones the branch fresh and builds into the
  owner's builds folder: building from his own clone picked up `main` by mistake.

## 2026-11-22/23

- **The options row is icons of one size.** Every button 32 px tall, icon buttons 56 px wide,
  8 px between all of them, and the window (653) as wide as the row: no hole anywhere.
  Quality (HD in a frame), format, fragment, "for editing" and the folder are icons with a hint.
- **A word holds its place in both languages.** A button carries its label in both languages,
  the other one invisible: switching the language moves and resizes nothing.
- **A drop-down grows out of its button as one shape**, a neutral outline, unrolling in 0.12 s,
  opening upwards when the list is folded. Rejected: an orange outline (too loud), a floating
  menu (looked unattached). Hover and press are about twice as fast as before ("snappy").
- **Fragment is a slider and the chapters, not typed times.** Knowing timestamps was the chore.
  A link's own `?t=` is the start, as a chip that switches it off. Greyed out until there is
  exactly one video link. Rejected after trying: frame previews (storyboards), heavy and slow.
- **Quality lists only the heights the video has**; with no link or several links, all of them.
- **Downloads go to `Downloads\ТЯГА\Видео|Аудио`** (folder names in the page's language; an
  existing one wins). The old default `Downloads\YouTube` moves over; its files stay.
- **A playlist's line is the current track**, 0 → 100 % each: at each new track the fish swims
  on, out over the right edge, and comes back in from the left (seamless); how far the whole
  list is stays in words. A single download: the fish swims out and that's it. Rejected: one
  line for the whole list (the fish crept a pixel per track), a leap at each track (it went
  over the row above and vanished before the line).
- **CI checks the page too**: its script compiles (`stand/syntax.js`), and the stand's layout
  checks run in a browser without a window in every state, both themes, both languages, both
  widths (`stand/ci.js`). Before, a typo that killed the page passed CI green.
- **The line and the fish go away as one**: the picture fades, then its place folds; nothing
  over the fish (a leap, "?", splashes) reaches the row above, and the water scene under the
  list ends where the fish ends. The sky over the header got clouds.
- **The tray icon's place is left to Windows.** Windows keys "show on the taskbar" by the
  exe's path; forcing it means the registry, which ТЯГА doesn't touch (portable).
- **Pin on top is "always on top", not "survives Win+D".** Show desktop hides every window,
  pinned ones too, as in Windows itself; keeping one over it needs hacks.

## 2026-11-24: the list used the way people use it, and toward a release

- **Scenarios, not only looks**: `stand/scenarios.js` pastes a chat message, the same video
  three ways, ten links, cancels, fails, clears while downloading, and records the fishing line
  frame by frame; CI runs it. Every bug below was found by it or by measuring, not by eye.
- **The list is in the order added**, done on top, then what's downloading, then what waits,
  and the list scrolls to the running one. Newest-first put a long queue upside down, with the
  download it was on out of sight.
- **Links without `https://` are found**, a trailing comma is dropped, and the same video
  however written (youtu.be, watch?v=, shorts, music.) is one link; one already waiting or
  downloading isn't added again ("Already in the list").
- **What was unfinished when ТЯГА closed comes back** (`tyaga-data\queue.json`), stopped, and
  Retry resumes it; finished rows don't come back (the list starts clean). A cancel by hand
  removes its half-done files; Quit keeps them, to resume.
- **A preview fills in as fast as each part can be had**: the picture from the video id at once,
  the title from YouTube's oEmbed in ~0.25 s, the rest from yt-dlp, at most four at a time.
  yt-dlp took 5–10 s per link, 2.5 just to start.
- **ТЯГА keeps the unpacked yt-dlp** (`yt-dlp_win.zip`) in `tyaga-data\bin\yt-dlp`, even when
  another yt-dlp is installed: 0.8 s to start instead of 2–2.5 (the one-file exe unpacks itself
  every run). Updated by the release's checksum list (0.17 s, was `-U`, 2–3 s).
- **Downloads go to Windows' Music and Videos** (as Windows names them), a picked folder still
  wins; "Music and Videos" in the folder menu goes back. Was `Downloads\ТЯГА\Аудио|Видео`.
- **The fishing line**: when 100 % comes in one step the fish swims the rest of the way (up to
  1.3 s, eased), not a stiff spring that crossed the line in 0.4 s; converting is the fish
  being drawn in, a tug now and then, not somersaults (it read as a spinner); done, the line
  fades as the fish swims off and the lane folds right after. Its place stays under the row,
  full width: under the text only left a hole under the picture, in the second line there's
  no room for the numbers and the leaps.
- **Clear finished speaks inside the window**: in the list's header in place of its summary, or
  under the hook when the list is gone, with a tonal Undo. Rejected after trying: the line in
  the card with "Undo · 7" counting down (the window grew and shrank around it), a snackbar at
  the bottom (light: it glared; dark: still looked stuck on).
- **Row and list actions are 32 px framed icon buttons** side by side. Stacked was considered:
  two of them are taller than the row's picture. Words in those buttons left a hole in English
  (sized for Russian) and cut the list's summary.
- **English by default**, Russian from the globe button. The links box says any paste works.
- **The water** is taller and clearer: three waves, the fish under the surface, two clumps of
  reeds, the float with its antenna, a stronger orange in the light theme; the same in the
  tray menu. The tray menu keeps a colour per action (the owner: colours tell them apart).
- **Portable for real**: yt-dlp's cache (`--cache-dir`) and Deno's (`DENO_DIR`) are in
  `tyaga-data\cache`, not the user's profile; no AppData fallback either: a folder ТЯГА can't
  write to is said at start.
- **Security**: a double-click opens only sound and video (yt-dlp takes plain links to any
  file: a downloaded .exe would have run); options from the page and `queue.json` keep to known
  values; the page shows titles and errors as text only (checked).
- **Lighter on slow PCs**: several new rows grow in one layout, and folded lines aren't drawn
  every frame: the worst frame 83 → 24 ms, and half the frame time with the CPU 6× slower.

## 2026-11-29: what I'll get, and the tray menu live

- **The preview says how big the file will be** ("≈ 48 MB"), first in its line, and follows the
  switches (quality, for editing, format, fragment, cut ads). Worked out from the formats yt-dlp's
  `-J` already lists (no new request), picked the way yt-dlp picks them with ТЯГА's `-S`
  (`size.go`, its rule shared with `buildArgs` through `videoCodec`). A whole playlist gets no
  number: it's looked at only as a list, and a wrong number is worse than none.
- **For editing above 1080p: the quality wins.** YouTube has H.264 only up to 1080p, so "for
  editing" with 1440p or 4K picked quietly gave 1080p. Now it gives that quality in VP9 (more
  editors open it than AV1) + AAC, and its hint says not every editor opens VP9. "Best" stays
  H.264. Rejected: re-encoding 4K to H.264 (minutes per minute of video, hot laptop, huge files).
- **Cancel still keeps finished files** (only the half-done pieces go). Removing everything the
  download wrote was built and checked this session, then dropped by the owner: one slip on ✕
  near the end of a long playlist would throw away all of it.
- **The links box says only "Paste links any way you like".** The longer text was cut off in
  the narrow Russian window, and the box shows what happens anyway.
- **The tray menu is live** while it's open (asked every 0.7 s, nothing asked once it closes):
  the download now with "17 MB of 45 MB · 0:05 left" (or waiting, converting), and with several
  downloads or a playlist also "40 % of all · download 2 of 5" and a line of its own for the one
  now. "All" is this go: what was added since the queue was last empty, not what finished an hour
  ago; what's over (done, failed, cancelled) counts as all the way, so the line never goes back.
  No speed there: with it the line didn't fit; the window has it. A ✕ cancels the download now.
  Rejected (the owner): the video's picture in the menu, "download the copied link".
- **The menu's fish and ✕ sit on one line through the middle** of the "what's going on" block
  (the owner); the menu is 32 px wider (296) so the longest lines fit beside the ✕.
- **The stand answers the tray menu too** (`trayCommon`: what's going on, cancel), so `/menu`
  can be tried in a browser and `scenarios.js` checks it; the window's own actions stay Windows'.

## 2026-11-29: faster where it shows, and the scene across the window

- **Measured before changing anything** (the stand, every common action with the CPU 6× slower,
  frame by frame): clicks, drop-downs, switches and the language already fit in a frame; what
  costs is drawing while something downloads, and on Windows what DWM redraws under the
  transparent window, which only the owner's PC shows. So no rewrite: it wouldn't be faster.
- **Awake at once when the window comes back** (from the tray, un-minimised): the page asks for
  the state on visibilitychange and focus. It waited for the next round, up to 3 s, with the list
  and the fishing line standing still, then caught up in a jump: the one hitch on restoring that
  could be seen.
- **Fade-ins fill "backwards", not "both"** where they end where the element already is (a row's
  picture, the previews): a filling animation kept each on a layer of its own for good. 24 layers
  → 13 while downloading. Not the cards: their "both" leaves an identity transform that the
  drop-downs and hints inside are placed by. Paired runs (before, after, twice) put the total CPU
  within the stand's noise: the gain, if any, is on Windows' compositor, to be seen there.
- **The scene goes on, fainter, across the window** (the owner: "no fanaticism"): the sky over the
  whole header (faint behind the name, never under the buttons, where gulls read as more icons;
  it fills the gap when the window is too narrow for the gap's own sky), one wave along the first
  card's bottom under the list (fading in after the list has come), a short wave with a fish under
  each drop-down, and a strip of sky over the tray menu (16 px taller). All still, drawn once.
  Not the hints: text that's there for a second, sized to fit at the window's edges.
- **The tray menu's actions are centred** (the owner), each an icon and its words, the hover the
  whole width. Windows' own menus keep them on the left; the owner chose the middle knowing it.

## 2026-11-29: transitions, frame by frame

- **Every state change recorded and measured** (the stand, a screencast frame on every change,
  how much of the change lands in one frame): 37 transitions. Real pops found and fixed:
  - **A drop-down closing vanished in one frame.** It rolls back up into its button in 0.1 s
    (an accelerating curve, as things leave); going straight to another drop-down still swaps at
    once, as menus do, and the card's clip stays open until it's up.
  - **A drop-down opening spent its 0.12 s on the room for its shadow**: unrolling to -60px in one
    go, the menu itself was there in two frames. The menu unrolls over the whole time now, the
    shadow's room opens at the end. Still 0.12 s, the same curve (the owner: snappy).
  - **Previews → list, and hook → previews, blinked**: what takes another's place in the same
    frame faded in from nothing with a plain ease, leaving an empty card for a frame or three.
    It comes in from a third of its opacity, on the decelerating curve.
  - **Clearing the whole list vanished in one frame.** It fades out (0.15 s), then the empty state
    takes its place and the window shrinks once. Was: one frame (folding first made the window
    shrink and grow again; this doesn't).
- Not pops, though they looked like it in numbers: the links box's focus ring (a 0.1 s
  transition, two frames), a row's "just done" glow and a hint fading out together.

