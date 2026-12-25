# Decisions

Why ТЯГА works the way it does: what was chosen, why, and what was tried and rejected. Grouped by
topic and kept current; when a decision replaced an older one, it says what it replaced. Don't
bring back anything rejected here without a new reason. Add a new decision under its topic, in a
couple of lines. The dated history is in git (this file was a dated log until 2026-11-29).

## Scope

- **Windows and Linux.** Built for the owner's own use, on the system the owner uses: Windows
  until 2026-12, then Linux ([CachyOS](https://cachyos.org): Arch, KDE Plasma on Wayland). Linux
  releases came back for that reason; they had been rejected (nobody used them, and a Wails window
  needs CGO and WebKitGTK). Both are pure Go, no CGO. Rejected: macOS (nobody uses it).
- **A downloader, not a show.** The window answers four questions: where to paste, what I'll get,
  is it downloading and how long is left, where is the file. One compact row per
  download, like Seal and 4K Video Downloader. Tried and rejected: falling notes, the link flying
  into its row, a game (bricks and a ball) during downloads, a step-by-step log, confetti. Each was
  fine alone; together they were noise, and the window grew to full screen height.
- **Redesigned for someone who opens it for the first time** (2026-12, the owner: look at it the
  way a newcomer would, change anything). The old window was a big empty box, six same-size icons
  whose values were only in hints, and a scene drawn in the colour of the buttons. Most entries
  under "Pasting, searching and cards", "Download list" and "Motion and visuals" date from then;
  each says what it replaced. Three rules came out of it: a value is written on its button, not
  in a hint; one solid orange button at a time, the next step; the result doesn't depend on how
  fast someone clicks.
- **Portable: all data in a hidden `tyaga-data` folder** next to the exe (including WebView2 data
  and the yt-dlp and Deno caches); deleting it removes every trace. On Linux it's `.tyaga-data`
  (a leading dot is what hides a folder there); a visible `tyaga-data` from before is renamed.
  Rejected: AppData (it had silently grown to 519 MB), any fallback to the user profile. The
  Linux launcher is printed (`tyaga -desktop`) for the person to save, not installed.
  Its icon, `tyaga.png`, is written next to the program, not into `.tyaga-data`: KDE's KRunner
  shows no icon from a hidden folder. Rejected: the icon theme in `~/.local/share/icons` (the
  usual place, but a file of ТЯГА outside its folder).
- **English by default**, Russian via the globe button. Its hint is in the language it switches to:
  whoever needs it can't read the other one.

## Window

- **Wails v3**: pure Go on Windows (no CGO), tray icon support, the same page; the exe is ~13 MB.
  Rejected: bare WebView2 (window, tray and menus by hand), Wails v2 (no tray), Electron
  (100+ MB), Tauri (Rust).
- **Frameless and transparent: one rounded surface is the window**, and its height fits the content
  (rule 1b in `ui-principles.md`). It replaced two separate cards with a gap between them. The
  window resizes before an animation starts, never during one: resizing a transparent window on
  Windows is slow, and that caused the stutter the stand didn't show.
- **The first download never resizes the window**: the empty window, one card and one row are the
  same height (408 px). The old window grew for the preview and again for the row.
- **× hides to the tray**, and a notification says so the first time only (showing it every time
  was annoying): where ТЯГА is and that a click on the icon opens it. "Downloads go on." is added
  only when something downloads. Quit is in the tray menu. Rejected: a Quit button on the page.
- **One language for the whole program** (2026-12): the globe button tells ТЯГА (`/api/lang`), it's
  kept in `settings.json`, and the tray, notifications, folder dialog and errors at start use it,
  from the start of the next run too. Their texts are in one table, `words.go`. Before, the language
  was learnt from the last download and forgotten at every start, and Windows' tray and dialogs were
  always in English.
- **An error at start without a terminal is a notification on Linux**, and ТЯГА leaves at once. It
  printed "Press Enter to close." where nobody could see it.
- **Progress on the taskbar button** (ITaskbarList3) and in the tray icon's tooltip. Rejected: an
  always-on-top mini window (it blocks the screen).
- **Pin = always on top**, not "survives Win+D": Show desktop hides pinned windows too, as
  Windows itself does.
- **The tray icon's position is left to Windows**: forcing it requires the registry, which ТЯГА
  doesn't touch.
- **Show file opens Explorer without a simulated Alt key press** (that broke Alt+Tab).
- **Refresh immediately when the window is restored** (from the tray or un-minimised): the page
  polls on `visibilitychange` and `focus`. Before, it waited for its next poll, up to 3 s, with
  the list and the fishing line frozen, then caught up in a jump.

## Window on Linux

- **ТЯГА's own window: GTK4 and WebKitGTK through Wails v3's purego backend**, frameless and
  transparent as on Windows (`window_gtk_linux.go`, `-tags purego` in releases), when the
  libraries are installed; otherwise the browser's app window below, which it replaced as the
  default. The owner asked for the Windows look on KDE: the browser's window can't be transparent
  and wears the desktop's title bar. What changed since Wails was rejected here: v3.1 loads GTK
  with `dlopen` (no CGO, one file still runs without them), and a throwaway prototype showed
  the page, the transparency and the height following on Wayland. The cost is a second engine:
  WebKitGTK reserves no room with `scrollbar-gutter` for a styled scrollbar (`overflow-y:scroll`
  under `html[data-gtk]` does it), keeps its data under `$XDG_DATA_HOME`/`$XDG_CACHE_HOME`
  (pointed into `.tyaga-data/webkit`, and given back to the programs ТЯГА starts), and the stand
  checks the page in Chromium, not in it. Moving the window: the page asks for a drag on a press
  outside the cards, as on Windows; it can't be resized, as on Windows. Rejected: Qt (CGO, a
  second UI toolkit), a custom tray menu (see below).
- **The browser's window is as wide as the options row (625 px) and keeps that width**: its cards
  fill it without Windows' 14 px margins, so at 653 the spare 28 px went into one gap by the
  folder button (35 px instead of 8), and a window dragged wider left empty sides (the owner, on KDE). Chromium can't make its window unresizable: the page
  puts the width back a moment after it changes; Hyprland is asked for 625 too. The layout check
  reports an uneven gap in the options row.
- **An app window of a Chromium-family browser** (`--app`), with its own profile in
  `.tyaga-data/window`, served by ТЯГА's local server. The same engine as WebView2, so the page
  behaves as on Windows and the stand stays true; no CGO. Rejected: Wails on Linux (CGO and
  WebKitGTK, another engine to test; its transparent self-sizing window fights a tiling desktop),
  a plain browser tab (no window of its own, closes with the browser). Without a Chromium-family
  browser the page opens in a tab, as the stand's browser mode did.
- **Not transparent**: Chromium can't make a Wayland window transparent, so the page fills the
  window (no margin, corners or shadow: `html[data-os]` in `page.css`) and the desktop frames it.
- **Hyprland works the window through its control socket** (dispatches, not window rules): it
  floats, centred, as wide as the options row (625 px; ТЯГА's own window 653) and as tall as
  the page asks; × closes it, the pin keeps it on every workspace; no minimise (Hyprland has
  none). The window is found by its browser's process, not its name.
  Dispatches go in the language the socket speaks, asked once (`eval`): hyprlang up to 0.54,
  Lua from 0.55 (only Lua from 0.57: the old form failed there, the window stayed a tile and ×
  did nothing; seen on Omarchy, Hyprland 0.57.2). It floats once the page has
  said its height (as the Windows window shows only then), and is watched for 3 s: put back in
  the tiles by a desktop's rule (Omarchy tiles Chromium's windows), it floats again. The window's
  browser runs with `--disable-extensions` (Omarchy's Chromium flags load three into any profile). Rejected: a rule in `hyprland.conf` (ТЯГА doesn't write outside its folder, and
  the rule syntax changed in Hyprland 0.53, 0.55 and 0.57), tiling it (the page is a compact
  window; a tile left an empty half screen). Other desktops: their own title bar, the page sizes
  its window with `resizeTo`.
- **Off Hyprland the window opens at a height that fits the screen**: the page's last height,
  else about the empty window's (`winFirst`, 400), and the page keeps it 80 px under the screen's
  free height (the desktop's title bar, a panel Wayland doesn't tell the browser about). It
  replaced opening at 800: on KDE Plasma at 1280×800 KWin maximised the taller-than-the-screen
  window (Chromium under XWayland) and `resizeTo` did nothing, an empty band under the water; on
  Wayland its title bar went above the screen. Chromium's own memory of the window's size is
  dropped (`app_window_placement`): it beat `--window-size` and brought the maximised height
  back. The browser's bar height is measured only on a still window: right after `resizeTo`,
  `outerHeight` already has the new height and `innerHeight` the old, and that difference made
  the window too tall. Reproduced on KWin 5.27 (Wayland and XWayland) with a 44 px panel.
  Rejected: reading the free height from the desktop in Go (X11 code or a tool for one number;
  the page's `screen.availHeight` is that number under X11, where the maximising happens).
- **`tyaga.localhost` on a fixed port per folder**: Chromium keeps `*.localhost` on this
  computer, the page's address stays the same between starts (it remembers its switches per
  address), and the window gets its own name (`chrome-tyaga.localhost__-Default`).
- **The tray is a StatusNotifierItem** (waybar, KDE), its menu drawn by the desktop, with the same
  items as on Windows: a status line, Open ТЯГА, Open the folder, Another folder…, Stop / Resume,
  Update to vX now, Quit ТЯГА. The icon has a fixed id and its click is ТЯГА's to handle: waybar
  opened the menu on a left click and never the window, and KDE saw a new icon at every start, so it
  couldn't be set to always show. Its title says what's going on too: waybar shows that as the
  tooltip. ТЯГА waits for the tray to appear: one started before waybar had no icon for the whole run.
  Without a tray host, closing the window quits once downloads are done, after waiting up to a minute
  for a click on the last notification. "Another folder…" pressed again opens a new dialog in the
  place of the old one, which can be on another workspace. Rejected: ТЯГА's own menu window (Wayland doesn't let
  a program place its window by the mouse).

## Tray menu

- **A custom small window** in the app's style, not the standard grey Windows menu. One colour
  per action (the owner: colours make them easier to tell apart). Everything lines up on the
  left, as in a Windows menu: centred actions under a left-aligned status, with water below,
  looked strange and too big (the owner, 2026-11-30; replaced centred actions). Picked from
  three variants on the stand: all left (chosen), all centred, plain without any scene.
- **Live updates while open** (polled every 0.7 s, stopped when closed): the current download
  ("17 MB of 45 MB · 0:05 left", waiting, converting) with its progress line; a playlist by its own
  name with the current video under it; several downloads as "Downloading 2 of 5" with the percent of
  all of them. "All" means the current go: everything added since the queue was last empty. Finished
  items count as 100 %, so total progress never goes backwards. The first start's downloads and a
  queue that hasn't started are shown too: the menu said "Nothing is downloading" while 270 MB of
  yt-dlp and ffmpeg came. A failure is "1 failed", never "Everything is downloaded". When ТЯГА gives no
  answer the menu keeps what it showed. No speed: it didn't fit. Rejected (the owner): the video's
  thumbnail, a "download the copied link" action.
- **Stop is one button for everything that downloads or waits**, and turns into Resume in the same
  place (2026-12). It replaced a ✕ that cancelled only the first of two downloads, with no way back.
  What it stopped is in the list again at the next start, so "Stop all, then Quit" loses nothing; what
  a row's own ✕ stopped still isn't.
- **Quit asks first while something downloads** and says that it waits in the list for Resume. It
  promised that it goes on the next time, and at the next start everything stood still.
- **The menu is 296 × 320 px**: wide enough for the longest lines, tall enough for Stop and Update
  together, so nothing moves while it's open. A corner of sky (the sun) top right, no water.
- **The status icon is ТЯГА's hook on a line from above the card**: empty while nothing
  downloads, with the fishing line's fish on it while something does; each opening lowers it a little
  on its line (a response to the click). The progress under it is a fishing line with a still
  wave. Picked by the owner from three variants on the stand (the hook; a tonal Material 3
  Expressive menu with icons in tinted tiles, 34 px taller; both). Replaced a plain fish icon. The stand serves it too (`trayCommon`).
- **ТЯГА updates itself from the tray** (the owner, 2026-12: downloading every release by hand
  was a chore). 3 seconds after start (a minute until 2026-12: the button seemed late after a
  restart) and every 6 hours it asks GitHub for the latest release;
  a newer one is downloaded in the background into `tyaga-data/update`, checked against the
  SHA-256 GitHub lists for the file, and unpacked. The tray menu then has "Update to vX now",
  greyed while something downloads (the restart would stop it); not clicked, the new version goes
  in at the next start. Restarting, the new program waits for the old one to quit (its port is
  the page's address, its settings belong to it). With several `-after` flags the first one counts:
  versions up to v2.9.2 pass on their own as well, and the second update in a row waited for the
  wrong program and quit. Rejected (the owner): updating silently only at
  the next start (ТЯГА lives in the tray for weeks), restarting by itself when idle (a window
  vanishing and coming back unasked).
- **A new version is said, and updated from the window too** (the owner, 2026-12: the tray's
  item didn't work for them on Linux, and an update nobody notices waits for weeks). Once it's
  downloaded, a desktop notification says "ТЯГА vX is out", and a small tonal "↑ vX" button
  comes right after the version ("ТЯГА v2.8.0 ↑ v2.9.0"), the same restart as the tray's ("Update
  to vX" under the mouse); greyed while something downloads, with the reason under the mouse.
  Picked by the owner from three variants: a "↑ Update to vX" button (the version twice, two
  things saying one), the new version as plain orange text (doesn't read as clickable), this one. This replaced "a line in the window" being rejected above: the owner wants it where they
  look.
- **Update says why it can't be done** (on the page, or in a notification from the tray) instead of doing
  nothing. A new version that doesn't start is taken back out and goes in at the next start.
- **The version is next to the name in the window**, 13 px and dim ("ТЯГА v2.8.0"; none in a
  build without one), and in the tray icon's tooltip while nothing downloads,
  and `tyaga -version` (`named()`). Asked for by the owner after an
  update on Linux, where nothing showed which copy was running (2026-12); at first it was in the
  tray and the logo's hint only (a version line in the window looked like a decoration), then the
  owner asked for it in the window: which copy runs is a basic thing to see.

## Pasting, searching and cards

- **The box is one line: a link to paste or a name to search for** ("YouTube link, or a name to
  search for"). A pasted link becomes a card at once and leaves the box, so the box is always
  ready for the next one. It replaced the tall links box, where links stayed as text next to
  their own previews and an empty window was mostly an empty box.
- **The Paste button reads the clipboard on the click** (through ТЯГА; where that isn't possible,
  through the browser), never by itself. It is solid orange while the window is empty, because
  pasting is then the next step; with a card on screen Download is. This changed the rule "solid
  orange only for Download and progress". Once there are words in the box the button says Find, a
  link typed by hand makes it Add. Rejected: offering the copied link by itself when the window
  opens (reading the clipboard unasked).
- **Any paste works**: links without `https://` are detected, a trailing comma is dropped, every
  form of the same video (youtu.be, watch?v=, shorts, music.) counts as one link. Links stuck
  together (glued in a chat message, or one typed right after another) are split at every
  `http(s)://` and every YouTube address after a letter or digit. What can't work is said at
  once: a link cut short, a YouTube page that isn't a video, text with no link in it. The address
  of a YouTube search page is searched.
- **The same download isn't added twice, a different one of the same video is**: another
  fragment, format or quality, the ads kept or cut, is another download. What is already running is
  pointed at in the list; what is finished and still in its folder is too ("Already downloaded");
  what was stopped goes on. ТЯГА compares them, not the page, which knew less. It replaced "a
  link already in the list isn't added again", which refused the MP3 of a downloaded video.
- **A link taken as one video brings one**, whatever is found there (`--playlist-items 1`): a channel's
  odd tab, taken for a video, once started 305 downloads. A page of another site with several videos
  gives the first, and the row says so.
- **Ctrl+Z and Ctrl+Y work on the cards**: adding, removing, clearing, and Download too (the cards
  come back, the downloads go on). It replaced the box's own undo.
- **Search by name** (`search.go`): Enter or Find lists YouTube's results under the box. A click on
  one chooses it, the "+" adds it and keeps the list open for more; with some added, Download is the
  next step and Enter does it. yt-dlp asks YouTube
  (`ytsearch15:`), without the sign-in; streams on air are left out. Newcomers type a name into
  the box of a YouTube program, and the old window answered "This doesn't look like a link".
  Rejected: suggestions while typing (a request per keystroke), YouTube's API (needs a key).
- **A link is a card with everything about it**: the picture, title, channel, length and size, and
  as buttons with words what can be done with it: Fragment, Without ads, Split into tracks, As one
  file, All tracks ▾, only this video or the whole playlist. A playlist's options come together once
  it has been looked at: when they came one by one, a click got the wrong one. One link is a big card, several are
  compact rows with a total and "Remove all". Each card has its own choices. It replaced the
  scissors, the clapperboard and the switches in the options row, which applied to all links at
  once and were greyed out most of the time.
- **A playlist's videos can be picked** (the owner: download a few of a long playlist, and glue
  only those with "As one file"). "All tracks ▾" on the playlist's card opens the list of its
  videos right under it, inside the card. Six rows show, the rest scroll; the window grows while
  it's open. Unticking nothing sends nothing; none ticked adds nothing and says so.
  The look (`-J --flat-playlist`) keeps the entries of a list up to 500 videos (`maxPick`: past
  that it's taken whole); not for a mix, which is endless and capped anyway. The picked ones go
  to yt-dlp as `--playlist-items` ("1-3,5"), so its count ("video 2 of 5") and `playlist_index`
  (file names, the order of "one file") stay right. The numbers are found again from the videos'
  ids right before the download starts (`findPicked`): a video added at the top since the look (a
  channel's newest come first) moved them all and fetched the wrong ones. Rejected: a drop-down
  over the window (it hung over the header, detached from its card); `--match-filter` by id
  (yt-dlp then counts the skipped ones too, "video 3 of 31"); "As one file" inside the list (a
  second choice of its own: hidden behind a click, and its state unseen when the list is closed).
- **What can't be downloaded is said on its card, before Download**: a private or removed video,
  one for members only, a stream on air, one not started yet. Download skips it and takes the
  rest; with nothing else to take, a click on it says why. A video that asks to sign in has Sign in
  on its card. Only certain reasons count (`stop` in `inspect.go`, `links.go`): a timeout or a
  refusal says the look didn't work and downloading still may.
- **One bad link doesn't stop the others**: with Download pressed before the looks are over, a link
  ТЯГА won't take stays on its card with the reason, and the rest go. The chain used to stop at it, and
  the links after it stayed unsaid.
- **A long list is looked at only as far as its card needs** (`lookupList`): the first 501 videos, or
  the 25 a mix is taken with. YouTube gives a list in pieces, one after another: a real mix took 32 s
  to say "Whole playlist, 1710", of which 25 were then downloaded, and a news channel's list wasn't
  there after 58 s. The card of a mix says "First 25 of the mix"; a channel whose size YouTube doesn't
  say has "500+".
- **Links are rewritten only where yt-dlp would misread them** (`links.go`): for `/shorts/ID?list=…`
  it takes the whole playlist even when asked for one video. A channel's old address without a prefix
  (`youtube.com/name`) is accepted, as yt-dlp does. Other sites aren't checked: only yt-dlp knows
  their pages.
- **Links on the command line become cards** (`tyaga <link> [more links]`, `given.go`). Nothing
  downloads by itself. A second start hands its links to the running ТЯГА and shows its window. At
  most 50 links, 2000 characters each.
- **When ТЯГА itself stops answering, the page says so** after 8 s, and the line goes once it answers
  again. A request that never ended left the last picture on the screen for ever.
- **A card fills in each part as soon as it's available**: the thumbnail from the video id
  immediately, the title from YouTube's oEmbed (~0.25 s), the rest from yt-dlp, at most four in
  parallel (yt-dlp takes 5–10 s per link, 2.5 s just to start). Download pressed before that:
  links that went to download leave the queue of looks (ten links pressed at once ran ten yt-dlp
  look-ups next to the downloads); a playlist stays, as only its look has its name. What wasn't
  known yet is decided by the download itself (`Options.Auto`: it waits up to 15 s for the look),
  so an album is split into tracks however fast Download was pressed, and by "Also as audio" on the
  row of its video too. It replaced sending the
  defaults, where the same link gave one file or ten depending on the click.
- **Titles are asked for one at a time**: each is a request the page waits for, and a browser keeps
  only six connections to ТЯГА. Ten at once held back Download and the window's size until YouTube had
  answered all of them (16 s on a slow line).
- **Estimated file size** ("≈ 48 MB"), updated when options change. Calculated from the formats
  `-J` already returns, selected the same way yt-dlp selects them with ТЯГА's `-S` (`size.go`;
  the selection rule is shared with `buildArgs` through `videoFormat` and `videoSort`, and tested
  against the answers of yt-dlp's own sorter). No estimate for a whole
  playlist: a wrong number is worse than none.
- **The options row says its values in words**: Video or Audio, the quality or format ("1080p",
  "MP3"), the folder by its name, Download with the number of links in it. It replaced same-size
  icons with the values in hints: a newcomer couldn't tell what would be downloaded without
  hovering over each. The row is as wide as before (the window stays 653 px) and each control
  keeps its width in both languages, so nothing shifts. A quiet Download can still be clicked: it
  puts the cursor in the box and says what to do first.
- **1080p is the default quality for a new user**, not the best one: 4K comes in VP9, which many
  players and editors don't open, and is four times the size. A saved choice stays. It replaced
  Best.
- **The quality list shows only heights the video actually has**, each with its size, in two
  columns; with no link or several links, all heights. A picked quality the video doesn't reach
  shows as Best (that's what it gets: the best up to the pick) but stays picked and saved for the
  next video. It used to be reset to Best and saved, so after one 720p video the next one came in
  4K.
- **A quality is YouTube's own name for it, not the picture's height** (`size.go`): a wide film of
  1920×804 and an upright Short of 1080×1920 are both 1080p. The list said 804p and 1920p, and yt-dlp's
  `res:1080`, which goes by the smaller side, took the film's 2560×1072, the 1440p one.
- **A fragment is picked with a slider, by its chapters or by typing the times**, in a panel inside
  the link's card. A piece that is exactly a chapter gets the chapter's name. A link's `?t=` is
  only offered ("The link starts there"): people copy such links without noticing, and the video
  then came without its beginning. It replaced `?t=` setting the start by itself, and "not typed
  timestamps" (on an hour-long video one pixel of the slider is ten seconds). Rejected: frame
  previews (storyboards), too heavy and slow.
- **A drop-down is a menu hanging 6 px under its button**, opened in 0.12 s and closed in 0.1 s, one
  look for all of them; switching to another is instant. It replaced a drop-down that unrolled from
  the button as one outlined shape with water drawn in it.
- **Drop-downs work by keyboard like Windows menus**: Enter or Space opens one with the focus on
  what's picked, the arrows (and Home, End) step through it, Enter picks and gives the focus back
  to its button, Esc closes it, and Tab out of it closes it. Before, the focus stayed on the
  button, the arrows did nothing, and Tab left it open over the preview. The fragment's drop-down
  keeps the arrows for its fields and slider.

## Downloading

- **Audio first**: MP3 or M4A (the original stream). MP3 is the default (the owner, 2026-11-30:
  it plays anywhere); the original was the default before. A format already picked and saved in
  the page stays as it is.
- **One rule for every video: H.264 + AAC up to 1080p, VP9 above** (`-S "res:<Q>,vcodec:h264,acodec:aac"`).
  Up to 1080p it plays anywhere and opens in any editor; YouTube has no H.264 above that, and more
  programs open VP9 than AV1. The quality list says so in a line under it. It replaced the "For
  editing" switch, which meant the same thing but had to be understood and turned on. Old
  `queue.json` files with it still load. Rejected: re-encoding 4K to H.264 (minutes of encoding per
  minute of video, a hot laptop, huge files).
- **Files go to Windows' Music and Videos folders** (wherever Windows keeps them, OneDrive
  included; on Linux the ones `xdg-user-dirs` names, else `~/Music` and `~/Videos`); a custom
  folder overrides that, and "Music and Videos" in the folder menu switches
  back. Previously `Downloads\YouTube`, then `Downloads\ТЯГА\Аудио|Видео`.
- **Cover = the album the track actually comes from.** If YouTube Music names the album: only
  that album's Apple Music cover, otherwise the video's own thumbnail. For a plain video: the
  album where the song first appeared. Rejected: the first catalogue match (often a
  compilation's cover), searching YouTube Music for every video (no public API, slow, can match
  a cover version).
- **No "X - X" names.** When the artist is only guessed (from the channel or the title) and
  repeats the song's or the playlist's name ("Echo Point Nova OST" on the channel "Echo Point
  Nova OST"), it's dropped from the file name and the tags; Telegram showed it twice. A real
  artist from YouTube Music stays even then ("Black Sabbath" by Black Sabbath, a self-titled
  album).
- **A playlist's real album is looked up by its name** (`album.go`): fans upload soundtracks track
  by track with the album where the artist goes ("Echo Point Nova OST - Track 1 - Amethyst" by
  VideoGameGut5), so the artist was the album or the uploader and no cover was found. After the
  download, the playlist's name (or the album name in front of the titles, when it says OST or
  soundtrack) is looked up in MusicBrainz, then Apple's catalogue. The album counts only when
  more than half of the downloaded tracks are on it (at least two; a single track must be): a
  playlist that only shares an album's name has other songs. Then the artist, the album, the
  song names as the album spells them and its cover go into the tags and the file names.
  MusicBrainz because Apple's catalogue lacks most game and independent soundtracks (it has no
  Echo Point Nova); its covers come from the release group (of that album's two releases only
  one has a picture). Nothing found: a song of a playlist named like a soundtrack, whose artist
  is only its uploader, gets the soundtrack's name as the artist (the owner chose that over
  the uploader or nobody). "Track N -" and "NN." at the start of a title are dropped. Rejected:
  judging covers or names with a neural network, trusting the uploader as the artist.
- **A song by someone's channel gets its real artist** (`songArtist` in `album.go`): when the
  artist is only the uploading channel and no album was found, Apple's catalogue is asked for
  exactly that title within 1.5 s of the video's length. The artist with most releases of it
  wins, at least twice as many as any other: covers of a hit come within 2 s too ("Blinding
  Lights" by a string quartet), the original is on the album, the deluxe and the single. If the
  channel itself has the song, it stays. The file is renamed "Artist - Song".
- **Fragments come 4 at a time** (`--concurrent-fragments 4`): a long video YouTube serves in
  fragments (HLS/DASH) downloads several times faster. The progress is unaffected: yt-dlp counts
  finished fragments in one shared counter, so it only grows. Plain one-file formats (most
  videos) are unaffected. Rejected: aria2c (another tool to download and update; YTDLnis
  bundles it), more than 4 (YouTube's limits). Taken from YTDLnis.
- **A fragment shows how far it is** (`fragment.go`): ffmpeg downloads it and yt-dlp says nothing
  meanwhile, so the row stood at 0 % for minutes. ffmpeg is asked for its progress, and to connect
  again when the connection breaks off: it took that for the end of the video, and the file was cut
  short.
- **Lyrics from LRCLIB** (`lyrics.go`, free, no key): the plain ones in the song's tags (in an
  MP3 a real lyrics frame, USLT, written by ТЯГА: ffmpeg's "lyrics" is a user-defined field no
  player shows), the timed ones in a `.lrc` next to it. Only for the same artist and title
  within 3 s of the video's length, and the `.lrc` only when the file is within 2 s of the
  timed recording (SponsorBlock may have cut the intro). Not for "one file" or a cut piece.
  Rejected: timed lyrics in the tag (players without scrolling lyrics show the times), a switch
  for it (no settings; a player without lyrics support just ignores them). Taken from YTDLnis.
- **The YouTube sign-in is re-read from the user's browser** before every download; ТЯГА's own
  sign-in window only for Chrome and Edge, whose cookies Windows locks (on Linux: a Chromium
  whose cookies are locked with the keyring, which yt-dlp's standalone build can't open; the
  sign-in window keeps its cookies with Chromium's basic password instead, and closes once its
  DevTools pipe reports YouTube); a manual `youtube-cookies.txt` works too. Rejected: a
  one-time cookie export (it expires), a DevTools port (any program here could use it).
- **No copy of the sign-in outlives its run**: each yt-dlp run has its own copy of the cookies
  (`tyaga-data/cookies-runs`), deleted when it ends, at Quit and at start. Quit closes ТЯГА's
  sign-in window too: nobody would take the sign-in from it any more.
- **A browser whose cookies can't be read any more is forgotten** (it was uninstalled, or locked them)
  and the download goes on without a sign-in. Before, every download failed until the person signed
  out. With no browser ТЯГА can take a sign-in from, Sign in says to install Firefox; it named
  `youtube-cookies.txt`, a developer's file name (the file still works).
- **The account button is in the header only when it's needed**: after YouTube asked to sign in, or
  while signed in. Most people never need it, and a sign-in in sight makes a downloader look like
  it wants an account. The failed row and the card have Sign in themselves. It replaced the badge
  on the logo with its second click to sign out.
- **A playlist with skipped videos counts as done**, named after the playlist, with a note and
  Retry for the missing ones. Rejected: failing the whole playlist over one private video.
- **Nothing is "done" without a file.** yt-dlp ends with "all well" after a stream it left out,
  YouTube's home page or an empty playlist, and the row said Done with nothing to open. Now it's an
  error with the reason. What is already in the folder still counts as done.
- **YouTube's 403 is tried again by itself**, after 3 s and then 10 s, going on from what's there;
  the third refusal is an error. YouTube refuses now and then and lets the same download through a
  moment later, which is what people pressed Retry for. The rest of the queue goes first meanwhile.
  Not after a 429 (asking again makes it worse), not on other sites.
- **When SponsorBlock doesn't answer, the video comes whole**, with a note on the row, and the archive
  remembers the file as not cut. It used to fail and ask to turn the cutting off. A playlist is
  started again without cutting at the first silence: yt-dlp would ask for every video, up to 100 s
  each.
- **From sound every part without music goes, however short** (the owner, 2026-12). Under 20 s of it in
  a video weren't cut or offered, so a 15-second intro stayed in the song. When SponsorBlock doesn't
  answer at the look at a link, the cutting stays on and the card has the switch without a time (silence
  was taken for "nothing is marked"). ТЯГА asks once more right before the download, for 6 s; silent
  again, the video comes whole, with the note. yt-dlp isn't left to ask: it waits up to 100 s. A row's
  "sponsors: off" means only that somebody turned the cutting off, so the sound made of a downloaded
  video is cut too; that there is nothing to cut is ТЯГА's to know (`cutsAds`), and SponsorBlock isn't
  asked again for it.
- **A fragment is taken as it is, its ads too.** SponsorBlock counts from the video's start and yt-dlp
  cuts by the fragment's own: 5:00–7:00 of a video with an ad at 0:30 lost half a minute that was
  wanted, and an ad inside the fragment stayed.
- **What a row has to find out before it starts takes one of the two places, not the whole queue.** It
  replaced `findPicked` holding back every download behind it.
- **Of a playlist's missing videos the reason is said only when it's the same for all of them**; what
  stops the whole list (a full disk) comes before what's wrong with one video.
- **Every download has a working folder** (`.tyaga-1a2b`, hidden, in the downloads folder; `work.go`).
  yt-dlp keeps everything unfinished there, so nothing half-done lies in Music, and two uploads
  called "Artist - Song" no longer go on from each other's piece (one song came out with the start of
  one and the end of the other). It replaced working out unfinished files from the names in yt-dlp's
  output. Rejected: `tyaga-data` as the place (it can be on another or a small disk, and the finished
  file would be copied instead of renamed).
- **ТЯГА moves a finished file out of the working folder itself, under a name that's free**
  (`place.go`). yt-dlp knows files only by their names: 480p after 1080p was "already there", so was
  another recording of a song called the same, and of two songs with one name that finished together
  one was lost. A taken name: the same recording stays as it is and the new copy goes; another quality
  of the same video is "Song [480p].mp4"; anything else is "Song (2).mp3". The recordings are compared
  by what's in them, not by their tags. Rejected: the video's id in every name (it's for programs, not
  for people).
- **The pieces of "one file" never show in the person's folder**: they wait in the working folder until
  they're glued. If they can't be, they come out as separate files.
- **An album split into tracks is its tracks** (`tracks.go`): the row's files are the tracks, in a folder
  named after the album; the long file goes. It stays only when a track didn't come out.
- **Tags, cover and lyrics are written in the working folder too**, and the finished song is replaced
  at once: a crash left `~Song.mp3` in Music. A song that ТЯГА was closed before finishing is marked in
  `downloads.json` ("song"), and the next run of its row does the rest.
- **Retry of a joined playlist replaces only the file the row made** (its path, size and time are in
  `queue.json`). When something else has that name now, the new file gets a free one.
- **Nothing to go on with (HTTP 416) starts from the beginning, once.** That happens when ТЯГА was
  closed after the last byte came and before the file got its name: Resume failed every time.
- **No downloads folder is an error, not a new folder**: a drive that isn't plugged in used to get a
  folder of the same name on another disk, or an error in Python's words. What was fetched waits. In a
  picked folder only Audio and Video are made; the folder given with `-out` is made at start.
- **✕ stops a running download, and Resume goes on from there**; on any other row ✕ removes it. It
  replaced "Cancel deletes the partial files": a misclick at 90 % cost the whole download. The
  unfinished files are deleted once the row can't come back: with the next clear, 15 s after its own,
  at Quit, or at the next start after a crash. Rows stopped by hand don't come back after a restart,
  the ones left by quitting do. Finished files always stay.
- **After signing in to YouTube, the downloads that failed for want of it go again by themselves**,
  once per sign-in, so one that doesn't help can't loop.
- **Time left is measured for a playlist too**: the average time of a track downloaded in this run,
  times the tracks left. Shown after three tracks and worked out only when one ends, so it doesn't
  jump.
- **The steps are named for a newcomer**: "Asking YouTube about the video", "Cutting out the ads".
  "Picked the best format" is gone. The time left has hours (2:27:34, not 147:34).
- **Errors are plain sentences**: what happened and what to do. What ТЯГА doesn't recognise says
  "Couldn't download it"; yt-dlp's own line is only behind "Copy error" (it used to be on the row, in
  raw English). The wordings recognised are taken from yt-dlp's source. Errors of other sites don't
  name YouTube.
- **ТЯГА remembers what it downloaded** (`archive.go`, `tyaga-data\downloads.json`): each
  finished file with its video and the way it was asked for (folder, a single video or which
  playlist, format, quality, SponsorBlock). The same video asked for the same way is skipped
  while its file is still there, under whatever name it has now, and the row shows that file:
  `--no-overwrites` only knows names, so a file renamed after the download (the real album, the
  real artist, the pencil) came again as "Song (2).mp3", and Retry of a playlist with a private
  video fetched the rest again. Retry of a playlist joined into one file replaces that file
  instead of adding "(2)". A file deleted or moved away is downloaded again; the oldest of 5000
  are forgotten. An album split into tracks is remembered by its folder. Not for a cut piece or "one
  file" (their files aren't the videos'). Rejected: yt-dlp's own archive file alone (it doesn't know
  the file, so the row would have nothing to open; it remembers a deleted file forever), one archive
  for every way (an MP3 would have stopped the video of the same song).
- **Unfinished downloads are restored after a restart** (`queue.json`), paused; Retry resumes
  them. Finished rows are not restored: the list starts empty. Pasting the same link again (same
  mode) resumes its "Not finished" row instead of adding a second row for the same video.
- **ТЯГА uses the unpacked yt-dlp build** in `tyaga-data\bin`, even if another yt-dlp is
  installed: it starts in 0.8 s instead of 2–2.5 s (the single-file exe unpacks itself on every
  run; Linux: `yt-dlp_linux.zip`, 0.4 s). A distribution's yt-dlp package lags behind YouTube: one at
  most 90 days old is used until ТЯГА's own has come, an older one only when GitHub can't be reached.
- **ТЯГА is ready at once when yt-dlp and ffmpeg are there** (`tools.go`). A newer yt-dlp is looked for
  in the background, at start and once a day (ТЯГА stays in the tray for weeks), by the release's
  checksum list. It's unpacked next to the old one and used from there at once, and takes its folder
  when no yt-dlp is running: on Windows a folder in use can't be renamed, and on Linux a running
  yt-dlp loads parts of itself later. It replaced checking at every start with the downloads waiting:
  where GitHub is closed, every start held them for 15 s or more. Also gone: the one-file yt-dlp as a
  fallback and its own updater `-U`. Deno never holds anything up; when it can't be put in place it's
  tried again at most once an hour (each try is 43 MB).
- **Nothing in `bin` gets a tool's name before it's whole** (`toolfiles.go`): `*.part`, then `*.new`,
  then all of it renamed. A list of the tool's files with their sizes is compared at every start.
  Closing ТЯГА while it unpacked ffmpeg left 12 of 173 MB under ffmpeg's name, and every song failed
  for ever. Rejected: checking SHA-256 at every start (300 MB to read).
- **A download that fails because of the tools goes once more by itself**: ffmpeg is missing, or YouTube
  changed something and there is a newer yt-dlp ("YouTube changed something. Updating and trying
  again"). Rows that fail together share one request to GitHub, at most one a minute.
- **A first start that can't get the tools says why in one sentence and goes on trying**; after 15 s
  without a byte it says so instead of being silent for three minutes. To tell a closed GitHub from no
  internet it sends one HEAD request to `www.youtube.com`, only after GitHub has failed. A tool that
  disappears twice isn't fetched a third time by itself: an antivirus is deleting it, and the page
  says that.
- **yt-dlp's service lines carry a mark of each run** (`j.mark`, in front of every `--print`
  line; onLine drops unmarked ones), and line breaks in titles and names become spaces: a web
  page's title with a line break printed a line of its own, and a `FILE|` or `SONG|` in it
  pointed the cover, lyrics, merge and Cancel steps at any file. Cancel removes a named file only
  if this run wrote it. Rejected: `--print-to-file` (the stand's fake would need a second
  channel), checking only that the path is inside the downloads folder (the whole Music folder
  still is).
- **Security**: double-click opens only audio and video files (yt-dlp accepts direct links to
  any file, so a downloaded .exe could have been run); options from the page and `queue.json` are
  validated against known values; titles and errors are rendered as text only.

## Download list

- **Two downloads at a time** (`maxRunning`): YouTube holds each video back for a few seconds
  before sending it (as long as the ad it would have shown), and one at a time, a list of links
  spent those seconds idle; with two, one's wait hides behind the other's download. The list
  header then says "2 downloading", without a number: each row's number is where its own fish
  is, and one number over both would match neither. The tray menu and the taskbar show the
  first of the two. Each yt-dlp run gets its own copy of the sign-in (`cookieRun`): yt-dlp
  writes the cookies back into the file as it ends, and a second run starting then read it
  half-written; the run's copy replaces the file in one rename. Rejected: more than two
  (YouTube's "too many requests"). Replaced: one download at a time. Taken from YTDLnis.
- **Ordered by when added**: finished on top, then the active download, then the queue; the list
  scrolls to the active one. Rejected: newest first (a long queue reads upside down, the active
  download scrolls out of view).
- **The list scrolls inside the water**: its header stays, the rows go under it and are cut at the
  window's bottom edge, in the middle of a row, which shows there is more. It replaced a list
  that ended above a strip of water.
- **The list's header counts** ("2 downloading · 1 queued · 3 done"), failures first; the percent and
  the time left appear in it only when the list is folded, otherwise the rows show them. A
  playlist's row says "2 of 12" where a single download has its percent. Rejected: "2 / 3".
- **Stop all, Resume all and Retry all are words in the header**, one at a time, whichever makes
  sense now. Ten failed downloads used to need ten clicks.
- **A narrow window (under 560 px) keeps the time left**: the numbers drop the speed, the buttons
  drop their words, the pencil and ✕ move into the "⋯" menu. Under 390 px (a page zoomed to
  200 %) the pictures go too, so the names stay readable. The header puts failures first, so a cut-off line keeps them.
- **A row says its next step in words**: Retry on a failed one, Resume on a stopped one, Sign in where
  YouTube asked for it, Download again where the file is gone. A finished row has the pencil, Copy,
  the folder, ✕ and "⋯" with the rest (also as video or audio, the link, open on YouTube, copy the
  error). A click on the picture plays the file. It replaced equal outlined icon buttons,
  where Retry and Copy looked alike; that had been chosen over words because of a gap in English,
  which isn't there now that the buttons are right-aligned.
- **✕ (Remove from the list) is on the row** of everything that's over, under the header's Clear
  (the owner; it was the last item of the "⋯" menu, two clicks away). It stands before "⋯", not at
  the row's end: Stop is there while the row downloads, and a second click would remove the row.
  Under 560 px it stays in the menu: on the row it left "Night Drive" as "Night Dri…".
- **"Resume" when something was kept, "Retry" when it starts from nothing.** The same two words
  everywhere: rows, the header, the tray menu.
- **✕ on a running row stops it and keeps what was fetched, on a queued row removes it**, with
  Undo. A misclick costs one click.
- **A row says when its file is gone** ("The file was moved or deleted"), when the window is opened
  or a button needs the file. Its buttons used to do nothing.
- **A download asked for again while its row is in the list points to that row** (`again.go`): the row
  shows itself, nothing is added. With anything about it changed (quality, format, fragment, folder,
  which videos) it's another download.
- **Copy file to clipboard** (CF_HDROP) on a finished row: most files go to Telegram, where
  Ctrl+V attaches them. The hint after the click says so ("File copied. Paste it into a chat:
  Ctrl+V"): people don't know a file can be pasted. With two finished files or more the list's
  header has Copy all files. Rejected: a "Send to Telegram" button.
- **The pencil on a finished row** edits the title and the author of its file. Both go into the
  file's tags (nothing is re-encoded) and into its name, by the rule the download named it
  ("Artist - Song"; a video: its title; a playlist's file keeps its number, a fragment its times).
  The owner: YouTube's names are often wrong, and the automatic clean-up (the real album, the
  real artist) can't always guess; the pencil is the correction by hand after it. The two fields
  take the place of the row's two lines, so the row and the window keep their height. Enter or
  the tick saves, Esc or the cross leaves it as it was; what went wrong (the file is open in a
  player, it was moved) is said under the row, which stays open. Only a download that is one
  file: a playlist of separate files has no pencil (the owner: editing those one by one isn't
  worth it). Rejected: an editor of every tag (album, year, cover) in a window of its own (a
  tagger, not a downloader); saving when the field loses focus (a stray click would rewrite the
  file). Each field is as wide as its text (`field-sizing: content`), 22 px tall, a light fill
  and an edge when focused: the words become editable, not a form (the owner: the full-width boxes
  with a glow were too big). The fields, the words and the swapped buttons
  fade in from a third (from nothing the row blinked empty). The song's lyrics frame and its
  `.lrc` stay with it (ffmpeg's copy had turned the lyrics into a field no player shows).
- **Clear finished shows its confirmation inside the window**, in the list header (or under the
  text of the empty window when the list is gone), with a tonal Undo. Its words are short ("Cleared 3. The files
  stay."): next to the header's buttons a longer line was cut off in a narrow window. Rejected: an "Undo · 7" countdown line (the
  window grew and shrank around it), a snackbar (too bright in light theme, looked stuck in dark).
  The confirmation goes after 14 s at the latest, even under the mouse: ТЯГА forgets what was cleared
  after 15 s, and an Undo that stayed longer did nothing.
- **Clear takes off what's finished and keeps the rest**: what failed keeps its Retry, what was stopped
  keeps its Resume (and its partial file). With nothing finished left, the same button clears those,
  and its hint says so. It used to clear everything that wasn't running under the hint "Clear finished.
  The files stay", and the partial files went with it.
- **The fishing line** follows progress with a soft spring and never moves backwards; it speeds
  up no harder than 2400 %/s² (`ACCEL`), so a track that comes in one step after YouTube's wait
  (0 → 98 %) doesn't jerk the fish from standing still (braking stays free: held back, it would
  overshoot, and it never goes back); when 100 %
  arrives in one step, the fish swims the rest of the way (up to 1.3 s). For a playlist the line
  shows the current track: on each new track the fish swims off the right edge and comes back
  from the left; overall playlist progress is shown in text ("2 of 12"). Converting is shown as the fish
  being reeled in, with an occasional tug. After a stop or a failure the line is
  gone in under a second, so Resume and Retry come at once. The line runs between the title and the
  numbers, as wide as the text, and a row is 76 px in every state: nothing below it moves when a
  download starts or ends. It replaced a line across the whole row that opened and folded under it. Fish size is `S = 7` (in `ui/page.js`;
  about 17 px including the tail), reduced from 8.5 at the owner's request. The wave is a swell
  (`AMP = 2.5`, `LEN = 50`, the fish tilts up to about 10°): 3 px every 30 px made the fish hop
  from bump to bump, 2 px every 60 px read as almost flat (the owner). The percentage beside the line and in the list's header shows where the fish is, not the
  latest progress value: the number jumped ahead and the fish caught up a second later. Rejected: one line for
  the whole list (one pixel per track), a jump on each new track (it overlapped the row above),
  somersaults while converting (looked like a spinner), an overall percent as a second number beside the fish (two numbers that don't match).
- **One notification per go**, when everything added since the queue was last empty is over and
  nobody looks at the window ("Downloaded: 9, failed: 1"): one per file gave ten for ten links.
  Stopped downloads don't count. A click shows the file (one file) or the window. On Linux Go shows
  it, for both windows: closed to the tray, the window has no page to do it (the page says with
  `/api/seen` whether it's on the screen). On Windows the page does.

## Motion and visuals

- **The waterline parts the window**: the tackle (the box, the options, the cards) above it, the
  catch (the downloads) under it. It is the one drawn thing in the window and it means something:
  cards push it down, Download brings it up. It replaced two cards, a scene in the header and a strip
  of water at the bottom, all in the buttons' orange, which competed with the buttons.
- **Orange is for the next step and for progress**, a light tint of it for what's chosen (Video or
  Audio, the ticks of a playlist and of search results: seven solid orange ticks outshone Download), water blue and grey for the rest, green and red
  for how a download ended. Text colours are separate from drawing colours and are at least 4.5:1
  against what's behind them, in both themes.
- **Every state change is animated, briefly** (rule 1a in `ui-principles.md`) and checked frame
  by frame on the stand. An element that replaces another in the same frame fades in from one
  third opacity on the decelerating curve (fading from zero caused a blink: an empty card between
  the previews and the list). Clearing the whole list fades its header and rows out in 0.15 s
  while the card and its water stay; the empty state takes over in one frame, its area settles
  from the list's height to its own, then the window shrinks once (an instant clear popped;
  collapsing first made the window shrink and then grow again; fading the whole card made the
  water at the bottom blink out and back). A row's note line (an error, skipped videos) opens and closes by its own height
  (0.3 s), not the row's: the row's fishing line may open at the same moment (Retry), and a fixed
  row height cut it off. Shown in one frame, a failure made the rows below jump 17 px.
- **Clicks during animations (rule 1c).** Leaving elements take no clicks (`pointer-events:none`
  on a cleared row, the fading list, a going note): Show file clicked just after Clear opened the
  folder. The rest of a double-click is dropped when its first click's button went away (the
  editor's × became Copy file under the second click and copied the file). A press during the
  theme's circle skips the circle and the click is replayed on what's under the pointer: the
  snapshot took the click (Download did nothing) and the page's root started a window drag;
  `pointer-events:none` on `::view-transition` didn't let it through in Chromium. While the
  pointer moves over the list, fishing lines don't open or fold and the list doesn't scroll by
  itself, up to 5 s (after a cancel the next row's ✕ slid 46 px under the pointer); holding only
  the fold was rejected: the next row's line opens at the same time and the two cancel out. With
  the list on screen, Download folds the previews away in 0.24 s (a copy of them; the box is
  already clear for the next link) instead of the list jumping up by their height. 
- **No idle animation.** The window is transparent: every moving pixel makes Windows redraw
  what's behind it, 5–17 % CPU at idle on the owner's PC. Animate only during downloads and in
  response to a click.
- **Nothing that answers a click or opens the window takes longer than 0.35 s** (rule 1a): the
  window's opening rise was 0.6 s after up to 0.16 s of delay, the theme icon 0.5 s, the press
  ripple 0.55 s (the owner: animations should be quick; the ripple is gone since). Celebrations that answer nothing (the
  logo's eye opening wide, a finished row's glow) keep their length.
- **The logo is a fish's eye with the play button for a pupil**, the eye of the social preview's fish
  (the owner, 2026-12: the window was underwhelming next to that picture, the logo most of all).
  The fish on the line and in the tray menu has the same eye, a seventh smaller than at first (the
  owner). The icon has a simpler drawing for
  32 px and less (`winres/icon-small.svg`; `winres/icon.js` makes `icon.ico` of both). It replaced a
  whole fish on a hook, which was a blur at 16 px. Rejected by the owner: a big fish with that eye in
  the empty window's water (it looked strange there).
- **Hover, press and keyboard focus are clearly visible** on every control; hover and press are
  about twice as fast as the first version (the owner: snappy).
- **The keyboard's focus never falls off the page**: when the button that had it goes away (a card's ×,
  a row's Stop, a closed panel), it goes to the nearest one that's left (`mend` in `page.js`). Enter
  held down clicks once: with the focus moving on to the next ×, it took all the cards away.
- **Sun/moon theme button**: follows the Windows theme until clicked; switches with an expanding
  circle (View Transitions).
- **The empty window has the scene**: reeds, a float, a bottle and a hook on a line from the box over
  the water, with what to do written under it. All static, drawn once. With a card or a download on
  screen only the waterline stays. The owner's earlier picks are kept (the bottle rather than an old
  boot, no water in the tray menu). It replaced the sky over the header and the water with fish
  under every list ("no fanaticism", the owner).

## Performance

- **Measure before optimising**: on the stand, every common action with the CPU throttled 6×,
  frame by frame. Clicks, drop-downs and toggles fit in one frame; the real cost is rendering
  during downloads and, on Windows, DWM redrawing behind the transparent window. So no rewrite:
  it wouldn't be faster.
- **New rows are added in a single layout pass, and collapsed lines aren't drawn**: worst frame
  83 → 24 ms.
- **The fishing line's frame reads every canvas's size before drawing any**: drawing writes the
  row's numbers, and a size read after that laid the page out again, once a row every frame
  (forced layout over 3 s of two downloads: 20 → 11 ms).
- **Fade-ins that end at the element's resting state use `animation-fill-mode: backwards`**, not `both`:
  `both` kept every thumbnail and preview on its own compositor layer permanently (24 layers → 13
  during downloads). The cards are the exception: their `both` leaves a transform that the
  drop-downs inside are positioned by. The CPU difference was within the stand's noise; any gain
  is on Windows' compositor.

## Testing and releases

- **The stand and its checks** (`stand/README.md`; listed in `CLAUDE.md`): layout in every state,
  end-to-end user scenarios, pixel snapshots for anything that must not change the look. CI runs
  only what a PR touches; docs-only PRs run nothing. Before CI checked the page, a typo that broke
  it passed green.
- **Test builds with one PowerShell line** that clones the branch fresh into the owner's builds
  folder (building from his own clone once picked up `main` by mistake).
- **The page in `ui/` is three files, served as one document**: `index.html` (markup),
  `page.css`, `page.js`. At startup ТЯГА inlines the style and script back into the page
  (`inlinePage`), byte for byte, so the window still loads a single document with no extra
  requests. Previously one 2,800-line `index.html`.
- **The Go code is one flat package in `app/`, its tests beside it**, and the root has only `main.go`,
  which starts it, so `go run .` and the release build are what they were. It replaced everything in the
  root: 92 Go files stood before the README (the owner). Rejected: a folder for the tests alone (they use
  what the code doesn't export, and Go looks for them beside it), and splitting the code into packages
  (`internal/cover`, ...): the files share the tools, the log and the jobs, so it would mean renaming
  exports just for the folder structure. The page (`ui/`) and the icon (`winres/`) are packages of a few
  lines, because Go builds in only files under a package's own folder; the exe's `.syso` icon is linked in
  from `winres/` too.
- **The README is short**: what ТЯГА does, how to start it and what people trip over, a sentence or two
  each. It replaced 2,400 words: too much text (the owner). What ТЯГА connects to is in `docs/privacy.md`,
  the files of the program in `app/README.md`, the rest in the window itself.
- **One piece of work = one branch = one PR.** Releases only for Windows x64 and ARM64.
