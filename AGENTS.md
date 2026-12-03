# Rules for AI agents working on ТЯГА

These add to `CLAUDE.md`. Where the two conflict, `CLAUDE.md` wins.

- **Settle unclear terms, behaviour or flow before writing code,** starting from the problem,
  not the solution.
- **Use the project's terms.** Name things the way the page and `docs/decisions.md` do (the
  fishing line, the stand, `tyaga-data`, Clear, Retry). If a term and a name in the code don't
  match, raise it instead of working around it.
- **Respect recorded decisions.** Read `docs/decisions.md` before changing anything it covers: a
  constraint there has a reason, even if it looks odd. Describe a new decision in a few lines in
  the PR (rule 3 in `CLAUDE.md`); approving the PR approves the decision. Ask before rewriting or
  removing a recorded one.
- **Prototype, then rewrite.** When the look or feel is unclear, build throwaway variants on the
  stand first. Then rewrite the chosen one to these rules and check it like any change; never
  copy the prototype code as is.
- **Order big changes by dependency.** Shared code first. Reversible steps first: `queue.json`
  and the page's saved settings must keep reading the old format; drop the old format last, and
  release (irreversible) only after everything else.
- **No comments that excuse a workaround.** A comment explains why (like the list at the top of
  `data.go`). Instead of excusing a workaround, fix the code or cover the case with a test.
- **The page calls Go only through `api()`** in `page.js`, and shows every failure.
- **Leave files no worse.** Don't add a new warning or a new violation of these rules or
  `CLAUDE.md` to any file you touch.
- **Reproduce a bug before fixing it.** Write a test, a stand scenario or a snapshot that fails
  because of the bug, then fix it, then show the same check passing.
- **Write plainly.** Commits, PRs, comments and docs: the point first, in normal technical
  English. Commit subject = imperative verb + what (+ where), one topic per commit. Don't
  copy the riddle style of older commits ("Nothing over the fish reaches the row: …"); write
  "Fix fish animation overlapping the download row". The "Plain words" rule in `CLAUDE.md`
  is about what users see in the window, not about avoiding technical terms in developer text.
- **Save context.** Hand searches, logs and self-contained tasks to sub-agents. Write decisions
  into the repo before `/compact`.
- **Shared kit.** The README layout, repo settings, topics, description and social preview
  follow the profile repo, [nadludyna/nadludyna](https://github.com/nadludyna/nadludyna); read its `AGENTS.md` before
  changing any of them.

## Shared with every nadludyna project

Word for word the rules in the profile's [AGENTS.md](https://github.com/nadludyna/nadludyna/blob/main/AGENTS.md) ("Working in this repo"): change them there and here together.

- **Ask about forks, not steps.** A clear task is done and shown, not announced. Ask only where there is a real choice (what to build, a design direction, a name for something new: a project, a feature, a mode) or before anything hard to undo (deleting, publishing, a release): once, with a recommendation. Rewording a label that is already there, so that it fits, is not a fork: do it and say so in the summary.
- **The agent merges its own work.** Work goes through a pull request; once its checks are green and the diff, read again, does what was asked, the agent squash-merges it. Green CI shows nothing broke, not that the right thing was done: that re-read is the agent's job. Talk about the change in plain words, not by PR number.
