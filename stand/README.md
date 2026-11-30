# Test stand

The real ТЯГА against a **fake yt-dlp** (`fake-yt-dlp`, a Python script) that prints what the real
one prints, copied from real runs: YouTube's "Sleeping 5 seconds" pauses, thumbnail lines, videos
that come as two files, a jumpy speed, long Windows-style paths, `.part` files while it downloads.
It makes real little files with covers, so the cover and merge steps run for real. No YouTube, no
network, the same run every time: look at every state here **before** showing a change. When the
real yt-dlp changes what it prints, change the fake too.

## Run it

```sh
stand/run.sh            # Linux: builds ТЯГА, starts it against the fake, prints the page's address
stand/run-windows.sh    # Windows (Git Bash): the same, through a little yt-dlp.exe that runs the fake with py (winshim)
```

Then, with Playwright (`npm i playwright`, or `CHROME=<path to a Chromium browser>`):

| | |
|---|---|
| `node stand/ci.js <address>` | the layout check (`check.js`) in every state, both themes, both languages, wide and narrow; must come back clean |
| `node stand/scenarios.js <address> [name,…]` | the page used the way people use it, and what should happen checked |
| `node stand/snapshot.js <address> <dir> [--compare <before>]` | 172 pictures of every state (motion reduced), and every pixel that differs from an earlier run: for a change that mustn't change the look |
| `node stand/readme-shot.js <address>` | the README's screenshot (`docs/screenshot.png`): a song done and a video downloading, the fish on a crest of its line; on a fresh stand with Deno (or a stand-in) in PATH |

**The real window** (Windows): `stand/run-window.sh` opens ТЯГА's own window over a magenta screen;
`powershell -ExecutionPolicy Bypass -File stand/record-window.ps1 -links "https://youtu.be/TINYclip001" -secs 15 -name run`
types the link in, starts it and records the screen (run.mp4 in the temp folder). Close both after:
`taskkill /IM ffplay.exe` and `taskkill /IM tyaga-stand.exe`. A browser can't show what this shows:
blinks and the window's size changing.

## Words in a link

| In the link | What the fake does |
|---|---|
| `TINY` | a short clip, done in a second or two |
| `LONG` | a long video in 400 pieces |
| `NEW` | a title of its own ("Song" and what follows), so several downloads aren't all "already there" |
| `FAIL` | fails with a 403 |
| `list=` with `SKIP` | a playlist with a private video in the middle (the rest downloads) |
| `CHAP` | an album with 10 chapters (YouTube Music) |
| `SPON` | ads that SponsorBlock knows of (faked: `TYAGA_SPONSORBLOCK=fake`) |
| `HD720` | up to 720p only |
| the id `Kl9mNo1Pq3R` or `St5uVw7Xy9Z` | that song of the playlist on its own: Digital Love (Daft Punk), Nice Little Penguin (Lazy Lizard), each with its own picture; any other id is Rotten Apple Juice |

A plain `list=` link is a playlist of three. The same link twice gives "has already been
downloaded". Formats are listed as YouTube lists them (H.264 up to 1080p, VP9 above, AV1 at 4K,
AAC and Opus, sizes from the bitrates), so the preview's size can be checked.

Needs Go, Python 3 and ffmpeg in PATH.
