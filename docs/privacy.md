# What ТЯГА connects to

Only the services it needs. No accounts, no analytics.

| | |
|---|---|
| YouTube | the downloads and the search, through yt-dlp (the search without your sign-in); a card's title from its public oEmbed; the pictures from `i.ytimg.com` |
| the site a link leads to | when it isn't YouTube, with its pictures |
| GitHub (`github.com`, `api.github.com`, files from `githubusercontent.com`) | yt-dlp, ffmpeg and Deno when they are missing; a newer yt-dlp at start, once a day and when YouTube refuses a download or has changed something; ТЯГА's own new versions, every 6 hours. All are checked against the published checksums |
| `www.youtube.com` | asked while GitHub doesn't answer and the tools are missing, to tell whether it's only GitHub |
| Apple's iTunes Search API (`itunes.apple.com`) | album covers, and the real artist and album; the pictures from its `mzstatic.com` |
| MusicBrainz (`musicbrainz.org`), Cover Art Archive (`coverartarchive.org`) | the real album, artist and cover of what a fan uploaded; the pictures are served from archive.org |
| LRCLIB (`lrclib.net`) | lyrics |
| SponsorBlock (`sponsor.ajay.app`) | ads and talking to cut out |
| `accounts.google.com` | Google's sign-in page, when you press Sign in |

## On your computer

- The clipboard is read only when you press Paste.
- The window is a page inside the program. On Windows no network port is opened. On Linux there is one, on
  `127.0.0.1` only and protected by a random token; the browser's window reaches it as `tyaga.localhost`,
  which Chromium keeps on this computer.
- On Linux that browser runs with a profile of its own, and with its background networking, component
  downloads, sync, translation, spelling dictionaries and look-ups at Google turned off.
- yt-dlp runs with its user config and plugins disabled.
- Double-click opens only audio and video files.
- The YouTube sign-in is read from the browser you use at each download. Where that can't be done (Chrome
  and Edge on Windows, a Chromium whose cookies are locked with the keyring on Linux), Google's sign-in
  opens in a window of ТЯГА's own.
