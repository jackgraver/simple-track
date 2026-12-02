# Design system

The permanent home of how simple-track's UI should look and behave. Why it ended up this way (the
ui-overhaul project's decisions) is in `docs/projects/ui-overhaul/DECISIONS.md`.

| File | Read it when |
|---|---|
| [PRINCIPLES.md](PRINCIPLES.md) | Always, once: what the app is, the feel, density, colour, motion, mobile vs desktop, states, a11y |
| [RULES.md](RULES.md) | Before any UI change: the hard rules, the lint and how to verify visually |
| [TOKENS.md](TOKENS.md) | When you pick a colour, size, radius, shadow, z-index or duration |
| [PRIMITIVES.md](PRIMITIVES.md) | When you need a button, input, card, row, dialog, toast or state component |

Status (2026-11-19): principles and rules are in force, and the lint enforces them for new code.
Tokens and the `shared/ui/` primitives (Reka UI, headless, styled with our tokens) are built,
and every page uses them. There is no global element CSS; the lint enforces the rules with no
suppressions.

Agent entry points: `frontend/CLAUDE.md` (loaded automatically when working under `frontend/`)
and the `ui` skill (`.claude/skills/ui/`).
