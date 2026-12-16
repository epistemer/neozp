# neozp: notes for Gemini

This repository is `github.com/epistemer/neozp`, the home of decisions that span neozp's packages.

Before you write or review anything here:

1. Read `CLAUDE.md` in this folder. Its rules bind you as they bind Claude.
2. Read neozp's design rules, `.agents/skills/neozp/SKILL.md`. They are
   identical copies of the files under `.claude/skills/`.

The neozp design rules, in short (the full text is the `neozp` skill):

- Declarations, not strings: every permission, route, label, settings key,
  job, action, kind, scope or state is declared once as a Go value and used
  by identifier, so a typo fails the build, not a review.
- Business and page code use the typed values the framework declares and
  generates (route builders, labels, typed permissions, message kinds); they
  don't re-implement framework logic.
- Permissions are declared in code; groups (roles) are made by admins at
  runtime and never named in code.
- What admins can decide at runtime, they decide at runtime; what can come
  from settings, comes from settings.

When you change the neozp skill, change both copies; CI fails when they differ.
