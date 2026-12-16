# neozp

See README.md for what this repository holds.

## Skills

- neozp's design rules are `.claude/skills/neozp/SKILL.md`; Claude Code loads it in every session here, on a laptop or in the cloud. Identical copies for agy are in `.agents/skills/`, and `GEMINI.md` points Gemini to them. CI fails when the copies differ.
- Apps and packages vendor skills with `tools/skills/sync`; see its README.
