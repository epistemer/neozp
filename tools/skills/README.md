# tools/skills

Each neozp package keeps its Claude Code skill in its own repository at
`.claude/skills/<package>/SKILL.md`, with an identical copy for Gemini (agy)
at `.agents/skills/<package>/SKILL.md`. The design rules that bind every
package and app are the `neozp` skill in this repository.

An app built on neozp vendors the skills it uses, so that every Claude Code
session (on a laptop or in the cloud) and every agy session that opens the
app's repository loads them:

```sh
# from GitHub, at main (or -ref vX.Y.Z)
tools/skills/sync ../myapp neozp auth cfgx errors handlers i18n models ui

# from checkouts side by side
tools/skills/sync -from .. ../myapp neozp auth cfgx

# in CI: fail when the vendored copies have drifted from main
tools/skills/sync -check ../myapp neozp auth cfgx
```

`sync` writes both copies and `.claude/skills/VENDORED`, which records the
source of each, with the full commit, so an app's CI can run neozp's
`tools/agents/check` at the very commit it vendored from. Syncing `neozp` also copies `.agents/rules/neozp.md`,
epistemer's standing decisions, which the app's `AGENTS.md` imports.
`../agents/check` checks all of it in CI. Don't edit a vendored copy: fix the package's skill and sync
again.
