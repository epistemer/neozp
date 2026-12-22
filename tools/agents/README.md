# tools/agents

Keeps every neozp repository's agent files and skills in step, so Claude,
Gemini and agy read the same rules and no skill ships stale.

- `check`: run in CI by every neozp package and app (see its header for the
  eight checks). It also reads the skill's text: every `pkg.Name` and
  `Type.Name` that names this repository's packages or types must exist in
  the code, and no stray `SKILL.md` may sit outside `.claude/skills` and
  `.agents/skills` (list a copy that must stay, such as a plugin's, in
  `.claude/skills/COPIES`; list names that aren't this repository's API,
  such as an app's generated package, in `.claude/skills/NAMES-IGNORE`). Locally: `../neozp/tools/agents/check` from a checkout,
  `-base origin/main` to check a branch, `-release vX.Y.Z` before pushing a
  tag.
- `apisurface`: prints a folder's exported Go API, one sorted line per
  declaration; `check` compares two runs. `apisurface -unknown SKILL.md
  [-ignore FILE] DIR` prints the names a skill uses that DIR doesn't
  declare.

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
