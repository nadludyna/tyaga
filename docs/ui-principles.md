# ТЯГА window behaviour rules

Every change to the page is checked against these rules. They are based on Jakob Nielsen's ten
usability heuristics (1994), which most UI guidelines still build on, plus our own rules. Visual
rules (colours, motion, Material 3) are in `CLAUDE.md` under "Design rules"; this file covers
behaviour.

## How to check a change

Go through the whole flow as the owner would, start to finish, not one state at a time: paste a
link, sign in, quit. Count the steps he has to take. Any step the program could have done itself,
and any moment where he has to guess what's going on or wait without knowing why, is a bug: fix
it before showing the change.

Don't break anything that worked: a build that breaks existing features costs him more than one
that adds nothing. The checks that guard against this, and how to run them, are in `CLAUDE.md`
("Checks"). Each of them started as a bug the owner spotted by eye (a drop-down clipped under the
list, a label one pixel above its icon, a button shifting when the language switched, a page whose
script didn't load). When a new kind of bug is found by eye, add a check for it.

## Our rules

**1. No layout jumps.** The layout is stable and predictable. Elements don't grow, shrink or move
on their own while you look at them, and nothing shifts when you click.
- An element with changing content has a fixed size: a download row is two lines in every state,
  and the current status replaces the numbers in place.
- Changing numbers (percent, track, speed) sit in fixed-width slots.
- Space for the scrollbar is always reserved, so a long list doesn't shift the page sideways.
- Content that appears because the user asked for it (fragment times, an error under the links
  box) may push things down; content that appears on its own must not.

**1a. Every state change is animated, briefly.** Nothing pops in or disappears instantly: new
elements fade or slide in, removed ones collapse or fade out, switching between two views is a
cross-fade, and neighbouring elements slide to their new position. Keep it snappy (the owner's
call): hover and press 0.06–0.1 s, a drop-down unrolls from its button in 0.12 s, a view or a row
0.15–0.35 s; the same easing everywhere, no bounce, no show. A missing or abrupt transition is a
bug, the same as a wrong number. Before a build, list every state change your work affects
(appear, disappear, expand, collapse, view switch, clear, hover, press, the mouse leaving and
returning) and watch each one frame by frame on the stand (screenshots every ~100 ms). The owner
should never have to point one out.

**1b. The window height changes only on these events** (the owner's call: compact, but
predictable):
1. Nothing pasted, no downloads: only the header and the links box, the smallest window.
2. A link is pasted and inspected: the window grows once to fit the preview card. When the link
   is removed, it shrinks back.
3. A download is added: the preview turns into a list row; the list grows by one row per
   download, up to about five rows, then scrolls inside.
4. Finished downloads are cleared, or the list is collapsed or expanded: the window shrinks or
   grows.
5. A playlist's list of videos is opened or closed under its preview ("All tracks ▾"): the
   window grows by it (six rows, the rest scroll) and shrinks back. The preview stays where it
   is while the list slides open under it.

Opening the quality, format or fragment drop-down, the folder menu or a tooltip, hovering, or
changing an option never resizes the window. The pickers are flyouts over the preview card (they
exist only while the card does, and the card is taller than them). Every grow animation is the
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
  fishing line doesn't open or fold and the list doesn't scroll by itself (up to 5 s; then, or
  once the pointer rests or leaves, it catches up), the way a browser's tabs keep their width
  until the pointer leaves the tab strip.
- A confirming click ("click again to sign out") counts only a moment after the first one, never
  as the second half of a double-click.
- What moves because the user asked for it slides, it doesn't jump (Download with the list on
  screen: the previews fold away and the list slides up after them).
`stand/scenarios.js impatient` clicks the way an impatient person does; add any new case you find.

**2. The UI never freezes and no work is lost.** Every click gets an immediate response (at least
a visible change), work runs in the background, and closing the window or the program doesn't
discard finished work: unfinished files resume, finished ones stay.

**3. Don't make the user do what the program can do.** If ТЯГА can detect that a step is done, it
takes the next step itself. The sign-in window closes automatically once the user is signed in;
a "close this window when you're done" message is a bug. Every manual step needs a reason.

**4. Good defaults, asked once.** The settings most people want are on by default; any change is
remembered. Never ask the same question twice.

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
3. **User control and freedom.** Cancel stops a download; Retry recovers from a failure or a
   cancel; nothing irreversible happens without asking.
4. **Consistency.** The same kind of button looks and works the same everywhere; Windows
   conventions apply (Enter downloads, Ctrl+A selects the links, title bar buttons work like
   Windows' own).
5. **Error prevention.** Options that make no sense together are hidden or disabled ("as one
   file" only for a playlist). An invalid link is rejected when it's added, not later.
6. **Recognition over recall.** All options are visible on screen; selected ones are remembered.
7. **Shortcuts for frequent users.** Enter, dragging a link anywhere onto the window, Ctrl+V anywhere in it, Ctrl+A.
8. **Minimalism.** Every extra element on screen takes attention away from the important one.
9. **Plain-language errors.** What happened and what to do; technical details only behind
   "Copy error".
10. **Help in context.** Hover hints next to the thing they explain.
