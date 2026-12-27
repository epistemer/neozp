# tools/agents

Keeps every neozp repository's agent files and skills in step, so Claude,
Gemini and agy read the same rules and no skill ships stale.

- `check`: run in CI by every neozp package and app (see its header for the
  eight checks). Locally: `../neozp/tools/agents/check` from a checkout,
  `-base origin/main` to check a branch, `-release vX.Y.Z` before pushing a
  tag.
- `apisurface`: prints a folder's exported Go API, one sorted line per
  declaration; `check` compares two runs.
- `letters`: reports letters outside ASCII written by hand in a repository's
  files and their names; `check` runs it. A test that needs one writes an
  escape, `\u00e9` in Go. An Arabic letter is reported as an escape too.
  Symbols pass, and so do two that Unicode counts as letters: µ of the units
  and ℹ of the emoji. A fork marks the files it takes unchanged from upstream
  with `linguist-vendored` in `.gitattributes`: those are read only for Arabic.
- `names`: looks for the names of private apps (rule 8) in a repository, its
  branch, its new commits (what each says and adds) and its pull request's
  text; `check` runs it. A name that a later commit took out is still found, as
  a push shows both: amend the commit, or rebase. The names are never here: they come from the secret
  `NEOZP_PRIVATE_NAMES` in CI, and from `$NEOZP_PRIVATE_NAMES` or the file
  `neozp/private-names` in your configuration folder (`~/.config` on Linux)
  elsewhere. The private app's repository says how to fill it. A push is public
  at once, so run it before: `check -base origin/main` on the branch, and
  `(cd ../neozp/tools/agents/names && go run . -text) < body.md` on a text you
  are about to post. GitHub gives a fork's pull request no secrets, so there it
  says that nobody looked. In the private app's own checkout run `check` with
  an empty `NEOZP_PRIVATE_NAMES=`.

## The agent files

| File | Holds | Read by |
|---|---|---|
| `AGENTS.md` | the repository's rules, then `@.agents/rules/neozp.md` | agy natively; Claude and Gemini by import |
| `.agents/rules/neozp.md` | epistemer's standing decisions, vendored from neozp | all three, through `AGENTS.md` |
| `CLAUDE.md` | `@AGENTS.md` and notes on Claude Code's own tools | Claude Code |
| `GEMINI.md` | `@AGENTS.md` and notes on Gemini's own tools | Gemini CLI and agy |

## Releasing a package

1. In the pull request that prepares the release, describe any API change in
   the skill and add the new tag to the skill's line "Release tags this
   skill is written for:". CI checks both.
2. Before pushing the tag: `../neozp/tools/agents/check -release vX.Y.Z`
   (or `sub/vX.Y.Z` for a nested module). The tag's own CI run repeats it.
3. Apps then bump go.mod and re-vendor the skill with
   `tools/skills/sync`; their CI fails until the vendored skill is at least
   as new as go.mod.
