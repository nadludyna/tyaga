# Decisions

Why ТЯГА works the way it does: what was chosen, why, and what was tried and rejected. Grouped by
topic and kept current; when a decision replaced an older one, it says what it replaced. Don't
bring back anything rejected here without a new reason. Add a new decision under its topic, in a
couple of lines. The dated history is in git (this file was a dated log until 2026-11-29).

## Scope

- **Windows and Linux.** Built for the owner's own use, on the system the owner uses: Windows
  until 2026-12, then Linux ([Omarchy](https://omarchy.org): Arch, Hyprland). Linux releases came
  back for that reason; they had been rejected (nobody used them, and a Wails window needs CGO and
  WebKitGTK). Both are pure Go, no CGO. Rejected: macOS (nobody uses it).
- **A downloader, not a show.** The window answers four questions: where to paste, what I'll get,
  is it downloading and how long is left, where is the file. One compact two-line row per
  download, like Seal and 4K Video Downloader. Tried and rejected: falling notes, the link flying
  into its row, a game (bricks and a ball) during downloads, a step-by-step log, confetti. Each was
  fine alone; together they were noise, and the window grew to full screen height.
- **Portable: all data in a hidden `tyaga-data` folder** next to the exe (including WebView2 data
  and the yt-dlp and Deno caches); deleting it removes every trace. On Linux it's `.tyaga-data`
  (a leading dot is what hides a folder there); a visible `tyaga-data` from before is renamed.
  Rejected: AppData (it had silently grown to 519 MB), any fallback to the user profile. The
  Linux launcher is printed (`tyaga -desktop`) for the person to save, not installed.
  Its icon, `tyaga.png`, is written next to the program, not into `.tyaga-data`: KDE's KRunner
  shows no icon from a hidden folder. Rejected: the icon theme in `~/.local/share/icons` (the
  usual place, but a file of ТЯГА outside its folder).
- **English by default**, Russian via the globe button.

## Window

- **Wails v3**: pure Go on Windows (no CGO), tray icon support, the same page; the exe is ~13 MB.
  Rejected: bare WebView2 (window, tray and menus by hand), Wails v2 (no tray), Electron
  (100+ MB), Tauri (Rust).
- **Frameless and transparent: the cards are the window**, and its height fits the content
  (rule 1b in `ui-principles.md`). The window resizes before an animation starts, never during
  one: resizing a transparent window on Windows is slow, and that caused the stutter the stand
  didn't show.
- **× hides to the tray** (a notification says so the first time only; showing it every time was
  annoying); downloads continue. Quit is in the tray menu. Rejected: a Quit button on the page.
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
  folder button (35 px instead of 8), and a window dragged wider slid the sky over the header
  against the card (the owner, on KDE). Chromium can't make its window unresizable: the page
  puts the width back a moment after it changes; Hyprland is asked for 625 too. The layout check
  reports an uneven gap in the options row.
- **An app window of a Chromium-family browser** (`--app`), with its own profile in
  `.tyaga-data/window`, served by ТЯГА's local server. The same engine as WebView2, so the page
  behaves as on Windows and the stand stays true; no CGO. Rejected: Wails on Linux (CGO and
  WebKitGTK, another engine to test; its transparent self-sizing window fights a tiling desktop),
  a plain browser tab (no window of its own, closes with the browser). Without a Chromium-family
  browser the page opens in a tab, as the stand's browser mode did.
- **Not transparent**: Chromium can't make a Wayland window transparent, so the cards fill the
  window (no margin, corners or shadow: `html[data-os]` in `page.css`) and the desktop frames it.
- **Hyprland works the window through its control socket** (dispatches, not window rules): it
  floats, centred, as wide as the options row (625 px; ТЯГА's own window 653) and as tall as
  the page asks; × closes it, the pin keeps it on every workspace; no minimise (Hyprland has
  none). The window is found by its browser's process, not its name.
  Dispatches go in the language the socket speaks, asked once (`eval`): hyprlang up to 0.54,
  Lua from 0.55 (only Lua from 0.57: the old form failed there, the window stayed a tile and ×
  did nothing; seen on the owner's Omarchy, Hyprland 0.57.2). It floats once the page has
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
- **The tray is a StatusNotifierItem** (waybar, KDE), its menu drawn by the desktop: what's
  downloading, Open, the folder, Choose a folder, Cancel, Quit. The progress is in its tooltip.
  Without a tray host, closing the window quits once downloads are done. Rejected: ТЯГА's own
  menu window (Wayland doesn't let a program place its window by the mouse).

## Tray menu

- **A custom small window** in the app's style, not the standard grey Windows menu. One colour
  per action (the owner: colours make them easier to tell apart). Everything lines up on the
  left, as in a Windows menu: centred actions under a left-aligned status, with water below,
  looked strange and too big (the owner, 2026-11-30; replaced centred actions). Picked from
  three variants on the stand: all left (chosen), all centred, plain without any scene.
- **Live updates while open** (polled every 0.7 s, stopped when closed): the current download
  ("17 MB of 45 MB · 0:05 left", waiting, converting) with its progress line; with several
  downloads or a playlist, also "40 % of all · download 2 of 5" and a second line. "All" means the
  current batch: everything added since the queue was last empty. Finished items count as 100 %,
  so total progress never goes backwards. No speed: it didn't fit. A ✕ cancels the current
  download. With two running, the menu shows the first of them (as the window lists them), and
  its ✕ cancels that one. Rejected (the owner): the video's thumbnail, a "download the copied link" action.
- **The fish and the ✕ share one line** through the middle of that block; the menu is 296 px wide
  so the longest lines fit; a corner of sky (the sun) top right, no water.
- **The status icon is ТЯГА's hook on a line from above the card**: empty while nothing
  downloads, with the icon's fish on it while something does; each opening lowers it a little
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
  the page's address, its settings belong to it). Rejected (the owner): updating silently only at
  the next start (ТЯГА lives in the tray for weeks), restarting by itself when idle (a window
  vanishing and coming back unasked).
- **A new version is said, and updated from the window too** (the owner, 2026-12: the tray's
  item didn't work for them on Linux, and an update nobody notices waits for weeks). Once it's
  downloaded, a desktop notification says "ТЯГА vX is out", and a small tonal "↑ vX" button
  comes right after the version ("ТЯГА v2.8.0 ↑ v2.9.0"), the same restart as the tray's ("Update
  to vX" under the mouse); greyed while something downloads, with the reason under the mouse.
  Its margins keep the name's line height, and the sky makes room. Picked by the owner from
  three variants: a "↑ Update to vX" button over the motto (the version twice, two things saying
  one, the motto gone), the new version as plain orange text (doesn't read as clickable), this
  one. This replaced "a line in the window" being rejected above: the owner wants it where they
  look.
- **The version is next to the name in the window**, 13 px and dim ("ТЯГА v2.8.0"; none in a
  build without one), and in the tray: the icon's tooltip while nothing downloads, the Linux
  menu's greyed top line, and `tyaga -version` (`named()`). Asked for by the owner after an
  update on Linux, where nothing showed which copy was running (2026-12); at first it was in the
  tray and the logo's hint only (a version line in the window looked like a decoration), then the
  owner asked for it in the window: which copy runs is a basic thing to see.

## Pasting and preview

- **Any paste works**: links without `https://` are detected, a trailing comma is dropped, every
  form of the same video (youtu.be, watch?v=, shorts, music.) counts as one link, and a link
  already in the list isn't added again ("Already in the list"). Links stuck together (glued in a
  chat message, or one typed right after another) are split at every `http(s)://` and every
  YouTube address after a letter or digit. A link pasted or dragged into the middle of another
  never lands there: the box is rebuilt one link per line. That rebuild sets the box's text,
  which wiped its undo (Ctrl+Z did nothing, or put a link in twice), so a paste keeps its own
  undo step (`boxStep`): Ctrl+Z takes it back, Ctrl+Y puts it again. Rejected: the browser's own
  replace (`execCommand('insertText')`), whose redo came back with a stray line break in the
  window's width. The box placeholder is only
  "Paste links any way you like" (a longer text was cut off in the narrow Russian window).
- **A × in the links box empties it** (the owner: links added by mistake could only be deleted
  by hand). It shows only while the box has text (`:placeholder-shown`), in the corner, with the
  text kept clear of it all the time (making room only then moved the text). The previews go with
  the links; the clearing is an undo step of its own, so Ctrl+Z brings them back. The placeholder
  keeps Chromium's grey in both themes: WebKitGTK's was near white in the dark one.
- **A playlist's videos can be picked** (the owner: download a few of a long playlist, and glue
  only those with "As one file"). "All tracks ▾" comes first in the playlist's preview row and
  opens the list of its videos right under the preview, inside it; "As one file" comes right after
  it (at the row's far end it left a hole between the two and looked like a switch for the whole
  window). Six rows show, the rest scroll; the window grows while it's open (a fifth event in
  `ui-principles.md` 1b). Unticking nothing sends nothing; none ticked adds nothing and says so.
  The look (`-J --flat-playlist`) keeps the entries of a list up to 500 videos (`maxPick`: past
  that it's taken whole); not for a mix, which is endless and capped anyway. The picked ones go
  to yt-dlp as `--playlist-items` ("1-3,5"), so its count ("video 2 of 5") and `playlist_index`
  (file names, the order of "one file") stay right. The numbers are found again from the videos'
  ids right before the download starts (`findPicked`): a video added at the top since the look (a
  channel's newest come first) moved them all and fetched the wrong ones. Rejected: a drop-down
  over the window (it hung over the header, detached from its preview, and with several links
  had nowhere sensible to open); `--match-filter` by id (yt-dlp then counts the skipped ones too,
  "video 3 of 31"); "As one file" inside the list (a second choice of its own: hidden behind a
  click, and its state unseen when the list is closed).
- **The preview fills in each part as soon as it's available**: the thumbnail from the video id
  immediately, the title from YouTube's oEmbed (~0.25 s), the rest from yt-dlp, at most four in
  parallel (yt-dlp takes 5–10 s per link, 2.5 s just to start). Download pressed before that:
  links that went to download leave the queue of looks (ten links pressed at once ran ten yt-dlp
  look-ups next to the downloads); a playlist stays, as only its look has its name. What wasn't
  known yet goes as the defaults: one video, not the whole playlist; not split into tracks.
- **Estimated file size** ("≈ 48 MB"), updated when options change. Calculated from the formats
  `-J` already returns, selected the same way yt-dlp selects them with ТЯГА's `-S` (`size.go`;
  the selection rule is shared with `buildArgs` through `videoCodec`). No estimate for a whole
  playlist: a wrong number is worse than none.
- **Options are one row of same-size icons** (32 px tall, 8 px apart; the window is as wide as
  the row: 653 px), always visible, not hidden behind a gear; a hint where the icon alone isn't
  clear. Each label reserves space for both languages (the other one hidden), so switching the
  language shifts nothing. Selected toggles are tonal; solid orange only for Download and
  progress. Rejected: hints on everything (they repeated the labels and got cut off),
  highlighting a changed icon.
- **Options are shown only where they apply**, disabled in place otherwise ("whole playlist"
  only for a video inside a playlist, "for editing" not in audio mode, fragment not with several
  links), so nothing shifts.
- **The quality list shows only heights the video actually has**; with no link or several links,
  all heights. A picked quality the video doesn't reach shows as Best (that's what it gets: the
  best up to the pick) but stays picked and saved for the next video. It used to be reset to Best
  and saved, so after one 720p video the next one came in 4K.
- **Fragment selection is a slider plus the chapters**, not typed timestamps; a link's `?t=` sets
  the start, shown as a chip that turns it off. Rejected: frame previews (storyboards), too heavy
  and slow.
- **A drop-down expands from its button as one shape**: neutral outline, unrolling over 0.12 s
  (space for its shadow opens at the end), opening upwards when there's no room below; it
  collapses in 0.1 s; switching to another drop-down is instant. Rejected: an orange outline (too
  loud), a floating menu (looked detached).
- **Drop-downs work by keyboard like Windows menus**: Enter or Space opens one with the focus on
  what's picked, the arrows (and Home, End) step through it, Enter picks and gives the focus back
  to its button, Esc closes it, and Tab out of it closes it. Before, the focus stayed on the
  button, the arrows did nothing, and Tab left it open over the preview. The fragment's drop-down
  keeps the arrows for its fields and slider.

## Downloading

- **Audio first**: MP3 or M4A (the original stream). MP3 is the default (the owner, 2026-11-30:
  it plays anywhere); the original was the default before. A format already picked and saved in
  the page stays as it is.
- **"For editing" = H.264 + AAC**, which opens in any editor, up to 1080p (as far as YouTube
  offers H.264). If 1440p or 4K is selected, that quality comes in VP9 (more editors support it
  than AV1), and the hint says so. "Best" stays H.264. Rejected: re-encoding 4K to H.264 (minutes
  of encoding per minute of video, a hot laptop, huge files).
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
- **A playlist with skipped videos counts as done**, named after the playlist, with a note and
  Retry for the missing ones. Rejected: failing the whole playlist over one private video.
- **ТЯГА remembers what it downloaded** (`archive.go`, `tyaga-data\downloads.json`): each
  finished file with its video and the way it was asked for (folder, a single video or which
  playlist, format, quality, SponsorBlock). The same video asked for the same way is skipped
  while its file is still there, under whatever name it has now, and the row shows that file:
  `--no-overwrites` only knows names, so a file renamed after the download (the real album, the
  real artist, the pencil) came again as "Song (2).mp3", and Retry of a playlist with a private
  video fetched the rest again. Retry of a playlist joined into one file replaces that file
  instead of adding "(2)". A file deleted or moved away is downloaded again; the oldest of 5000
  are forgotten. Not for a cut piece, tracks split by chapters or "one file" (their files aren't
  the videos'). Rejected: yt-dlp's own archive file alone (it doesn't know the file, so the row
  would have nothing to open; it remembers a deleted file forever), one archive for every way
  (an MP3 would have stopped the video of the same song).
- **Cancel deletes partial files; finished files stay.** Quit keeps everything so it can resume.
  Rejected (tried 2026-11-29): deleting finished files too; one misclick on ✕ near the end of a
  long playlist would have thrown everything away.
- **Unfinished downloads are restored after a restart** (`queue.json`), paused; Retry resumes
  them. Finished rows are not restored: the list starts empty. Pasting the same link again (same
  mode) resumes its "Not finished" row instead of adding a second row for the same video.
- **ТЯГА uses the unpacked yt-dlp build** in `tyaga-data\bin`, even if another yt-dlp is
  installed: it starts in 0.8 s instead of 2–2.5 s (the single-file exe unpacks itself on every
  run; Linux: `yt-dlp_linux.zip`, 0.4 s). Updated by checking the release's checksum list (0.17 s;
  `-U` took 2–3 s). A distribution's yt-dlp package is not used: it lags behind YouTube.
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
- **A long list scrolls above the water**, not into it: the room under the last row is outside
  the scrolling box, so rows are cut at the water's top edge. Rows used to pass over the water,
  with the waves showing through their text. Rejected: rows fading out before the water (it also
  faded the last row once scrolled to the end, unless JS turned it off there).
- **Numbers say what they count** ("video 2 of 12", "40 % of all", "3 MB of 4 MB"). Rejected:
  "2 / 3", "63 %".
- **A narrow window (under 560 px) keeps the time left**: a downloading or waiting row shows its
  state as the icon alone, the numbers drop the speed and put the time left first ("0:04 left ·
  3 MB of 6 MB"). Cut off at the end, the time left went first, in Russian always. The list's
  header line puts failures right after what's going on now, before "queued" and "done", so a
  cut-off line keeps them.
- **Row and list actions are 32 px outlined icon buttons**, side by side. Rejected: stacked
  buttons (taller than the row's thumbnail), text labels in them (left a gap in English and cut
  off the summary).
- **Copy file to clipboard** (CF_HDROP) next to Show file: most files go to Telegram, where
  Ctrl+V attaches them. Rejected: a "Send to Telegram" button.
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
  with an orange edge only when focused: the words become editable, not a form (the owner: the
  full-width boxes with a glow were too big). The fields, the words and the swapped buttons
  fade in from a third (from nothing the row blinked empty). The song's lyrics frame and its
  `.lrc` stay with it (ffmpeg's copy had turned the lyrics into a field no player shows).
- **Clear finished shows its confirmation inside the window**, in the list header (or under the
  hook when the list is gone), with a tonal Undo. Its words are short ("Cleared 3. The files
  stay."): next to the header's buttons a longer line was cut off in a narrow window. Rejected: an "Undo · 7" countdown line (the
  window grew and shrank around it), a snackbar (too bright in light theme, looked stuck in dark).
- **The fishing line** follows progress with a soft spring and never moves backwards; it speeds
  up no harder than 2400 %/s² (`ACCEL`), so a track that comes in one step after YouTube's wait
  (0 → 98 %) doesn't jerk the fish from standing still (braking stays free: held back, it would
  overshoot, and it never goes back); when 100 %
  arrives in one step, the fish swims the rest of the way (up to 1.3 s). For a playlist the line
  shows the current track: on each new track the fish swims off the right edge and comes back
  from the left; overall playlist progress is shown in text. Converting is shown as the fish
  being reeled in, with an occasional tug. The line and the fish fade out together, then the
  lane collapses. The line runs full width under the row. Fish size is `S = 7` (in `ui/page.js`;
  about 17 px including the tail), reduced from 8.5 at the owner's request. The wave is a swell
  (`AMP = 2.5`, `LEN = 50`, the fish tilts up to about 10°): 3 px every 30 px made the fish hop
  from bump to bump, 2 px every 60 px read as almost flat (the owner). The percentage beside the line and in the list's header shows where the fish is, not the
  latest progress value: the number jumped ahead and the fish caught up a second later. Rejected: one line for
  the whole list (one pixel per track), a jump on each new track (it overlapped the row above),
  somersaults while converting (looked like a spinner), a line under the text only (left a gap).

## Motion and visuals

- **No divider between the options and what's under them** (a design review the owner agreed
  with: the full-width line cut the window into two boxes, and the hook hung off a UI line). The
  zones are parted by air: 14 px under the options, the list's own header row. The empty state's
  hook hangs on a line that comes out from under the options row, fading in at its top. Replaced:
  `.area`'s top border and the list card's top border (also the Linux look's hairline).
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
  already clear for the next link) instead of the list jumping up by their height. The logo's
  "click again to sign out" takes a click only 0.4 s after the first: a double-click signed out.
- **No idle animation.** The window is transparent: every moving pixel makes Windows redraw
  what's behind it, 5–17 % CPU at idle on the owner's PC. Animate only during downloads and in
  response to a click.
- **Nothing that answers a click or opens the window takes longer than 0.35 s** (rule 1a): the
  window's opening rise was 0.6 s after up to 0.16 s of delay, the theme icon 0.5 s, the press
  ripple 0.55 s (the owner: animations should be quick). Celebrations that answer nothing (the
  fish jumping on the hook, a finished row's glow) keep their length.
- **Hover, press and keyboard focus are clearly visible** on every control; hover and press are
  about twice as fast as the first version (the owner: snappy).
- **Sun/moon theme button**: follows the Windows theme until clicked; switches with an expanding
  circle (View Transitions).
- **Background scene: sky over the header, water under the list** (reeds, fish, the float, a
  bottle with a note afloat before the float, the owner's pick over an old boot on the bottom),
  fainter elsewhere (the owner: "no fanaticism"). The sky covers the whole header but never sits
  under its buttons (gulls there looked like extra icons); a short wave with a fish under a
  drop-down, a corner of sky over the tray menu (its water was removed for room). All static,
  drawn once. Hints don't get it: they're on screen for a second. The wave that ran between the cards, right under the buttons,
  was removed: it read as a stray underline of the controls (the owner: "looks strange").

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
  requests. Previously one 2,800-line `index.html`. The Go code stays one flat `package main` in
  the root. Rejected: splitting it into packages (`internal/cover`, ...): the files share the
  tools, the log and the jobs, so it would mean renaming exports just for the folder structure,
  and the `.syso` icon has to sit next to `main` anyway.
- **One piece of work = one branch = one PR.** Releases only for Windows x64 and ARM64.
