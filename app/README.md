# The program

One Go package. `main.go` in the root only starts it (`Run` in `server.go`). A file's tests are beside it,
as Go wants them, in `…_test.go`.

| | |
|---|---|
| `server.go`, `app.go` | start, local server and API; logging, single-instance lock, shutdown |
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
