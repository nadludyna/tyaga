# ТЯГА window behaviour rules

Every change to the page is checked against these rules. They are based on Jakob Nielsen's ten
usability heuristics (1994), which most UI guidelines still build on, plus our own rules. Visual
rules (colours, motion, Material 3) are in `CLAUDE.md` under "Design rules"; this file covers
behaviour.

## How to check a change

Go through the whole flow start to finish, not one state at a time: paste a link, sign in, quit.
Do it twice: as the owner, who does it every day, and as someone who has just unpacked ТЯГА and
knows nothing about it. Count the steps they have to take. Any step the program could have done itself,
and any moment where they have to guess what's going on or wait without knowing why, is a bug: fix
it before showing the change.

Don't break anything that worked: a build that breaks existing features costs him more than one
that adds nothing. The checks that guard against this, and how to run them, are in `CLAUDE.md`
("Checks"). Each of them started as a bug the owner spotted by eye (a drop-down clipped under the
list, a label one pixel above its icon, a button shifting when the language switched, a page whose
script didn't load). When a new kind of bug is found by eye, add a check for it.

## Our rules

**1. No layout jumps.** The layout is stable and predictable. Elements don't grow, shrink or move
on their own while you look at them, and nothing shifts when you click.
- An element with changing content has a fixed size: a download row is 76 px in every state, and
  the current status replaces the numbers in place.
- Changing numbers (percent, track, speed) sit in fixed-width slots.
- Space for the scrollbar is always reserved, so a long list doesn't shift the page sideways.
- Content that appears because the user asked for it (a card's panel, an error under the box) may
  push things down; content that appears on its own must not.

**1a. Every state change is animated, briefly.** Nothing pops in or disappears instantly: new
elements fade or slide in, removed ones collapse or fade out, switching between two views is a
cross-fade, and neighbouring elements slide to their new position. Keep it snappy (the owner's
call): hover and press 0.06–0.1 s, a drop-down opens under its button in 0.12 s, a view or a row
0.15–0.35 s; the same easing everywhere, no bounce, no show. A missing or abrupt transition is a
bug, the same as a wrong number. Before a build, list every state change your work affects
(appear, disappear, expand, collapse, view switch, clear, hover, press, the mouse leaving and
returning) and watch each one frame by frame on the stand (screenshots every ~100 ms). The owner
should never have to point one out.

**1b. The window height changes only on these events** (the owner's call: compact, but
predictable):
1. A second link is pasted, or one is removed: the cards grow by one row each, then scroll inside.
   The empty window, one card and one download are the same height (408 px), so the first download
   never resizes the window.
2. A panel is opened or closed inside a card (Fragment, All tracks ▾): the window grows by it and
   shrinks back. The card stays where it is while the panel slides open under it.
3. Search results open or close.
4. Download: the cards turn into rows of the list; the list grows by one row per download, up to
   about five rows, then scrolls inside.
5. Finished downloads are cleared, a row is removed, or the list is folded or unfolded.

Opening the quality or format list, the folder menu, a row's menu or a hint, hovering, or
changing an option never resizes the window. The menus open over what's under them and fit the
smallest window. Every grow animation is the
exact reverse of its shrink: same duration, same easing. The transparent part of the window never
receives clicks.

**1c. Animations never get in the way of a click.** People click while things move: right after
Clear, twice where once would do, during the theme's switch, on the next row while the last one
folds. Every such click does what its target promises, or nothing, never something else:
- What is on its way out (a row being cleared, the list fading away, a note going) takes no clicks.
- A double-click counts where its first click was: when that button goes away at the first click
  (the editor's ×, a drop-down item, ✕), the second click doesn't land on what took its place.
- Nothing waits for an animation to end: a click during the theme's switch finishes the switch at
  once and reaches its button.
- Nothing moves under a moving pointer on its own: while the pointer moves over the list, a
  list doesn't scroll by itself (up to 5 s; then, or
  once the pointer rests or leaves, it catches up), the way a browser's tabs keep their width
  until the pointer leaves the tab strip.
- What moves because the user asked for it slides, it doesn't jump (Download with the list on
  screen: the cards fold away and the list slides up after them).
`stand/scenarios.js impatient` clicks the way an impatient person does; add any new case you find.

**2. The UI never freezes and no work is lost.** Every click gets an immediate response (at least
a visible change), work runs in the background, and closing the window or the program doesn't
discard finished work: unfinished files resume, finished ones stay.

**3. Don't make the user do what the program can do.** If ТЯГА can detect that a step is done, it
takes the next step itself. The sign-in window closes automatically once the user is signed in;
a "close this window when you're done" message is a bug. Every manual step needs a reason.

**4. Good defaults, asked once.** The settings most people want are on by default; any change is
remembered. Never ask the same question twice. The result doesn't depend on how fast Download is
pressed: what isn't known yet is found out before the download starts, not guessed.

**4a. A value is written where it's set.** "1080p", "MP3" and the folder's name are on their
buttons. A hint may explain a button; it never is the only place that says what will happen.

**4b. One next step at a time.** At most one solid orange button is on screen: Paste in the empty
window, Download once there is something to download, Sign in where nothing works without it.

**5. Respond immediately, show how long.** A click shows feedback within 0.1 s; anything over a
second shows a busy state; anything over ten seconds shows progress (Nielsen's response-time
limits).

**6. Follow Windows conventions.** Enter runs the main action, Esc closes or cancels, the cursor
starts in the input field, windows open centred on the screen. Nothing disappears silently: when
× hides ТЯГА to the tray, a notification says it's still running and downloads continue.

## Nielsen's ten heuristics, applied to ТЯГА

1. **Visibility of system status.** Queued, waiting (YouTube's pause), downloading, converting,
   done, failed: each state looks different and is named in words. If ТЯГА stops responding, the
   page says so instead of silently doing nothing.
2. **Match the user's language.** "Open folder", not "output dir". No paths, ids or `[youtube]`
   tags.
3. **User control and freedom.** ✕ stops a download and Resume goes on from there; Retry recovers
   from a failure; removing and clearing have Undo; Ctrl+Z brings back cards.
4. **Consistency.** The same kind of button looks and works the same everywhere; Windows
   conventions apply (Enter does what the orange button does, Esc closes, title bar buttons work
   like Windows' own).
5. **Error prevention.** A choice is shown only where it applies ("As one file" only on a playlist's
   card). A video that can't be downloaded says so on its card, before Download.
6. **Recognition over recall.** All options are visible on screen with their values; selected ones
   are remembered.
7. **Shortcuts for frequent users.** Enter, dragging a link anywhere onto the window, Ctrl+V anywhere
   in it, Ctrl+Z on the cards. Everything can be done from the keyboard, and the focus never gets
   lost: when what had it goes away, the nearest thing that's left gets it.
8. **Minimalism.** Every extra element on screen takes attention away from the important one.
9. **Plain-language errors.** What happened and what to do; technical details only behind
   "Copy the error".
10. **Help in context.** Hover hints next to the thing they explain.
