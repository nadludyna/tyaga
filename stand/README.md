# Test stand

Runs the real ТЯГА against a **fake yt-dlp** (`fake-yt-dlp`, a Python script) that prints the same
output as the real one, copied from real runs: YouTube's "Sleeping 5 seconds" pauses, thumbnail lines, videos
that come as two files, a jumpy speed, long Windows-style paths, `.part` files while it downloads.
It creates small real files with covers, so the cover and merge steps actually run. No YouTube, no
network, the same result every run: check every state here **before** showing a change. When the
real yt-dlp's output changes, update the fake.

## Running

```sh
stand/run.sh            # Linux: builds ТЯГА, starts it against the fake, prints the page's address
stand/run-windows.sh    # Windows (Git Bash): the same, via a small yt-dlp.exe that runs the fake with py (winshim)
```

Then, with Playwright (`npm i playwright`, or `CHROME=<path to a Chromium browser>`):

| | |
|---|---|
| `node stand/ci.js <address>` | the layout check (`check.js`) in every state, both themes, both languages, wide and narrow; must pass with no findings |
| `node stand/scenarios.js <address> [name,…]` | end-to-end user scenarios with expected results |
| `node stand/snapshot.js <address> <dir> [--compare <before>]` | 184 screenshots of every state (reduced motion), compared pixel by pixel with an earlier run: for changes that must not change the look |
| `node stand/readme-shot.js <address>` | regenerates the README screenshot (`docs/screenshot.png`): a finished song and a video downloading, the fish on a wave crest; needs a fresh stand with Deno (or a stub) in PATH |

**The Linux look**: add `&os=linux` to the address (`&os=linux&wm=hypr` for Hyprland: × and the pin
shown); `ci.js`, `scenarios.js` and `snapshot.js` take it as part of the address.

**The real window** (Windows): `stand/run-window.sh` opens ТЯГА's window over a magenta background;
`powershell -ExecutionPolicy Bypass -File stand/record-window.ps1 -links "https://youtu.be/TINYclip001" -secs 15 -name run`
pastes the link, starts the download and records the screen (run.mp4 in the temp folder). Close both
afterwards: `taskkill /IM ffplay.exe` and `taskkill /IM tyaga-stand.exe`. Use it for what a browser
can't show: flicker and window resizing.

## Link keywords

| Keyword in the link | What the fake yt-dlp does |
|---|---|
| `TINY` | a short clip, finishes in 1–2 s |
| `LONG` | a long video in 400 fragments: at least a minute, audio or video, so it is still downloading when a scenario looks |
| `NEW` | a unique title ("Song" + the rest of the id), so several downloads don't all report "already downloaded" |
| `FAIL` | fails with a 403 |
| `list=` with `SKIP` | a playlist with a private video in the middle (the rest downloads) |
| `CHAP` | an album with 10 chapters (YouTube Music) |
| `SPON` | sponsor segments known to SponsorBlock (faked with `TYAGA_SPONSORBLOCK=fake`) |
| `HD720` | up to 720p only |
| the id `Kl9mNo1Pq3R` or `St5uVw7Xy9Z` | a single song from the playlist: Digital Love (Daft Punk) or Nice Little Penguin (Lazy Lizard), each with its own thumbnail; any other id gives Rotten Apple Juice |

A plain `list=` link is a playlist of three. The same link twice gives "has already been
downloaded". Formats match what YouTube returns (H.264 up to 1080p, VP9 above, AV1 at 4K, AAC and
Opus, sizes computed from bitrates), so the preview's size estimate can be tested.

Requires Go, Python 3 and ffmpeg in PATH.
