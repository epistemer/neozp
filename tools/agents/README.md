# tools/agents

Keeps every neozp repository's agent files and skills in step, so Claude,
Gemini and agy read the same rules and no skill ships stale.

- `check`: run in CI by every neozp package and app (see its header for the
  seven checks). Locally: `../neozp/tools/agents/check` from a checkout,
  `-base origin/main` to check a branch, `-release vX.Y.Z` before pushing a
  tag.
- `apisurface`: prints a folder's exported Go API, one sorted line per
  declaration; `check` compares two runs.
- `arabic`: reports Arabic written by hand in a repository's files, by
  character and by escape; `check` runs it.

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
