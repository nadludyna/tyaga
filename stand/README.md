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
| `node stand/scenarios.js <address>[,<address>…] [name,…]` | end-to-end user scenarios with expected results; with several stands (each started with its own `STAND_DIR`) they are shared out and run side by side |
| `node stand/snapshot.js <address> <dir> [--compare <before>]` | 320 screenshots of every state (reduced motion), compared pixel by pixel with an earlier run: for changes that must not change the look |
| `node stand/readme-shot.js <address>` | regenerates the README screenshot (`docs/screenshot.png`): a link's card, a finished song and a video downloading, the fish on a wave crest; needs a fresh stand with Deno (or a stub) in PATH |

Three stands at once, for the scenarios:

```sh
node stand/scenarios.js "$(for i in 1 2 3; do STAND_DIR=/tmp/tyaga-stand$i stand/run.sh; done | paste -sd,)"
```

**The Linux look**: add `&os=linux` to the address (`&os=linux&wm=hypr` for Hyprland: × and the pin
shown; `&gtk=1` for ТЯГА's own GTK window); `ci.js`, `scenarios.js` and `snapshot.js` take it as part of the address.

**The real window** (Windows): `stand/run-window.sh` opens ТЯГА's window over a magenta background;
`powershell -ExecutionPolicy Bypass -File stand/record-window.ps1 -links "https://youtu.be/TINYclip001" -secs 15 -name run`
pastes the link, starts the download and records the screen (run.mp4 in the temp folder). Close both
afterwards: `taskkill /IM ffplay.exe` and `taskkill /IM tyaga-stand.exe`. Use it for what a browser
can't show: flicker and window resizing.

## Link keywords

A YouTube video's id has 11 characters, and the page treats a shorter one as a link that was cut
short: fill the rest up (`https://youtu.be/TINYclip001`).

| Keyword in the link | What the fake yt-dlp does |
|---|---|
| `TINY` | a short clip, finishes in 1–2 s |
| `LONG` | a long video in 400 fragments: at least a minute, audio or video, so it is still downloading when a scenario looks |
| `NEW` | a unique title ("Song" + the rest of the id), so several downloads don't all report "already downloaded" |
| `list=` with `SKIP` | a playlist with a private video in the middle (the rest downloads) |
| `list=` with `MANY` | a playlist of 31 songs, the 7th private; with `SHIFT` too, two new videos appear at its top after the first look |
| `list=RD…`, or `HUGE` in a channel's name (`youtube.com/@HUGE1`) | a mix, which never ends, or a channel that doesn't say how many videos it has: as many as are asked for |
| any other channel (`youtube.com/@name`) | the playlist's three videos, under the channel's name |
| `list=` with `OST` | a soundtrack uploaded track by track |
| `CHAP` | an album with 10 chapters (YouTube Music) |
| `SPON` | sponsor segments known to SponsorBlock (faked with `TYAGA_SPONSORBLOCK=fake`) |
| `NOSB` | SponsorBlock doesn't answer: the video comes whole |
| `HD720` | up to 720p only |
| `VERT` | an upright video, 1080×1920 |
| `TWIN` | two links with it finish in the same moment |
| `ODD` | a title with everything a file name can't have |
| `list=` with `MIXED` | the second video is of another size: "one file" has to convert them first |
| the id `Kl9mNo1Pq3R` or `St5uVw7Xy9Z` | a single song from the playlist: Digital Love (Daft Punk) or Nice Little Penguin (Lazy Lizard), each with its own thumbnail; any other id gives Rotten Apple Juice |

How a download goes wrong:

| Keyword in the link | |
|---|---|
| `FAIL` | YouTube refuses it (403) every time: ТЯГА tries three times, then the row fails |
| `REF1`, `REF2` | refused once or twice, then it's fine |
| `LOST` | the connection breaks off at 40 %; Retry goes on from there |
| `FULL` | the disk is full at 40 %, every time |
| `EMPTY` | there's nothing at the link |
| `LIVE`, `PRIV`, `GONE`, `MEMB`, `PREM`, `PAID`, `DRM`, `LAND`, `COPY`, `SOON`, `NOPAGE` | on air, private, removed, for the channel's members, for YouTube Music Premium, sold, protected, not in this country, the same because of its music, not started yet, a page with no video: said on the link's card already |
| an id shorter than 11 characters | the link is cut short: said on its card too |
| `list=` with `NOLIST` | a playlist that isn't there or is private |
| `SIGN`, `CAPT`, `ADULT` | asks to sign in (a robot check, an age limit); let in once there is a `youtube-cookies.txt` |
| `ALTER` | YouTube has changed something |
| `BUSY` | too many requests for now |

A search by name finds ten videos, whatever the words, except: `NOTHING` finds none, `FAIL` fails as
without internet, `BUSY` as after too many searches.

A plain `list=` link is a playlist of three. The same link twice gives "has already been
downloaded". Formats match what YouTube returns (H.264 up to 1080p, VP9 above, AV1 at 4K, AAC and
Opus, sizes computed from bitrates), so the preview's size estimate can be tested.

Requires Go, Python 3 and ffmpeg in PATH.
