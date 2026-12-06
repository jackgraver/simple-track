# Design system

How simple-track's UI should look and behave. Why it ended up this way is in
`docs/projects/ui-overhaul/DECISIONS.md`.

| File | Read it when |
|---|---|
| [PRINCIPLES.md](PRINCIPLES.md) | Always, once: what the app is, the feel, density, colour, motion, mobile vs desktop, states, a11y |
| [RULES.md](RULES.md) | Before any UI change: what is judgement, what lint and tests enforce, how to verify |
| [TOKENS.md](TOKENS.md) | When you pick a colour, size, radius, shadow, z-index or duration |
| [PRIMITIVES.md](PRIMITIVES.md) | When you need a button, input, card, row, dialog, toast or state component |

The values are in `frontend/src/style.css` and the components in `frontend/src/shared/ui/` with
their stories. Agent entry points: `frontend/CLAUDE.md` and the `ui` skill.
