# How an agent works on ТЯГА

On top of `CLAUDE.md`, which wins where the two differ.

- **Ask first.** Before any work, find out what is being done and why; say it back in a sentence
  and wait for a yes. Unclear words, behaviour or flow are settled before code, starting from the
  problem, not the solution.
- **The same words everywhere.** Name things the way the page and `docs/decisions.md` do (the
  fishing line, the stand, `tyaga-data`, Clear, Retry); a clash between a word and a name in the
  code is raised, not worked around.
- **Decisions.** Read `docs/decisions.md` before changing what it covers: a constraint there has a
  reason, even when it looks odd. A new decision is a few lines in the PR (rule 3 in `CLAUDE.md`),
  and the PR's review is its approval; rewriting or removing a recorded one is asked first.
- **Prototypes are references.** When the look or feel is unsure, throwaway variants on the stand
  first; the chosen one is written again to these rules and checked like any change, never copied.
- **Big work in order.** Steps ordered by what they depend on, shared code first. What can be taken
  back comes first: `queue.json` and the page's saved settings keep reading the old format; dropping
  the old format comes last, and a release (it can't be taken back) after all of it.
- **No excuse comments.** A comment says why (like the list at the top of `data.go`), never excuses
  a workaround: fix the code, or name the case in a test.
- **The page talks to Go only through `api()`** in `page.js`, and shows every failure.
- **Merging is the maintainer's.** A PR is merged, or set to merge itself when CI is green
  (auto-merge), only when the maintainer says so for that PR: green CI shows nothing broke, not
  that the right thing was done.
- **No worse than before.** A touched file leaves without a new warning or a new break of these
  rules or `CLAUDE.md`'s.
- **A bug fails first.** A test, a stand scenario or a snapshot that shows it, then the fix, then
  the same check passing.
- **Context.** Searches, logs and self-contained tasks go to sub-agents; decisions go into the repo
  before `/compact`.
