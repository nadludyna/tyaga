---
name: tidy-up
description: Put ТЯГА's window and tray menu in order: size, placement, empty space, alignment, text and pictures, judged on rendered screenshots. Use when the maintainer says "наведи порядок", "докрути", "отполируй", "сделай красиво", "убери пустоту/кривизну", or after any change to what the user sees in the window.
---

# Tidy up: ТЯГА

First read the shared checklist and follow it; this file only adds what is ТЯГА's own.

```bash
gh api repos/nadludyna/nadludyna/contents/skills/tidy-up/SKILL.md -H "Accept: application/vnd.github.raw"
```

## Limits

- `docs/ui-principles.md`, rules 1, 1a and 1b: nothing grows, shrinks or moves on its own, changing
  numbers sit in fixed-width slots, every state change is animated briefly, and the window height
  changes only on the four listed events. A picker, hover or option never resizes the window.
- `CLAUDE.md`, "Design rules": a downloader, not a show (no decoration that competes with the
  download rows; the rejected ones are under "Scope" in `docs/decisions.md`); solid orange only for
  Download and the fishing line, selected toggles tonal; no idle animation (the transparent window
  costs CPU); no `backdrop-filter` over animated elements; every label reserves room for both
  languages; plain words in the page's own terms (Clear, Retry, the fishing line), and every new
  string gets its Russian line in `RU`.
- `docs/decisions.md`, "Motion and visuals": the sky and water scene is static, drawn once, and
  never sits under the header's buttons. "Window on Linux": there the cards fill the window with
  no margin, corners or shadow (`html[data-os]` in `ui/page.css`).

## Render

`stand/run.sh` builds ТЯГА, stops the previous stand and prints the page's address: run it again
after every change. Then, with Playwright:

```bash
node stand/snapshot.js <address> <before>                      # before the change
node stand/snapshot.js <address> <after> --compare <before>    # after: every differing pixel is intended or a bug
node stand/ci.js <address>                                     # layout check, must report nothing
node stand/scenarios.js <address>
```

- Your own shots: the address plus `&w=1` (the page as the window shows it, see `readme-shot.js`)
  at 653 px wide and at 440 px; dark and light, English and Russian (set `tyaga-theme` and
  `tyaga-lang` in localStorage from an init script, as `ci.js` does); the Linux look with
  `&os=linux`, and `&wm=hypr` for Hyprland. Sizes at Windows 125 % scaling: a 1536×824 work area.
- States (`CLAUDE.md`, "Checks"): empty; one link pasted; several links; queued; waiting;
  downloading; converting; done (audio, video, a playlist as one file); failed with Retry;
  cancelled; "not finished" after a restart; drop-downs and the folder menu open; the list
  collapsed; the Clear confirmation. Make them with the fake's link keywords in `stand/README.md`
  (`TINY`, `LONG`, `FAIL`, `list=`, `SKIP`, `CHAP`). Transitions frame by frame, ~100 ms apart.
- The tray menu is 296×254 (`snapshot.js` shoots it quiet and busy). The README screenshot:
  `node stand/readme-shot.js <address>` on a fresh stand, with Deno or a stub in PATH.
- The real window only on its system: on Windows `stand/run-window.sh` and
  `stand/record-window.ps1` (flicker, resizing, the transparent edges); on Linux `go run .` on the
  desktop. Say in the PR which of the two wasn't checked.

## Learned here

- The options are one row of same-size 32 px icons, 8 px apart, and the window is as wide as that
  row: 653 px (`docs/decisions.md`, "Pasting and preview").
- Row and list actions are 32 px icon buttons side by side: stacked ones were taller than the
  thumbnail, text labels left a gap or cut off the summary ("Download list").
- A long list scrolls above the water and its rows are cut at the water's top edge; rows passing
  over the waves read badly ("Download list").
- In the tray menu everything lines up on the left; centred actions under a left-aligned status
  looked strange and too big ("Tray menu").
