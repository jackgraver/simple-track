---
name: ui
description: simple-track's design system and UI workflow. Use before building or changing any page, component, layout or styling in frontend/ (Vue templates, Tailwind classes, colours, spacing, dialogs, forms, lists, charts), and when reviewing UI changes or checking them visually.
---

# simple-track UI work

## 1. Load the design system (once per session)
1. `docs/design/PRINCIPLES.md`: what the app is, the feel, mobile vs desktop, states, a11y.
2. `docs/design/RULES.md`: which rules are judgement and which are lint or tests.
3. As needed: `docs/design/TOKENS.md` (which token for which role) and
   `docs/design/PRIMITIVES.md` (which component to use).

## 2. Before writing markup
- Look in `frontend/src/shared/ui/` and its stories (`npm run storybook` in `frontend/`) for a
  component that does the job. Use it; don't copy its markup.
- Decide which states the view needs (loading, empty, error, pending) and the mobile (< lg) and
  desktop (≥ lg) behaviour.

## 3. While writing
- Run `mise exec -- npm run lint` in `frontend/` often. Every error is yours.
- A new shared component gets a story for each state; the story is also its test.

## 4. Verify
1. `cd frontend && mise exec -- npm run type-check && mise exec -- npm run lint && mise exec -- npx vitest run`
2. Look at only what you changed: the story, or the page via `./bin/dev start` + `./bin/dev env`
   (never bare `./bin/dev`, never hardcode ports, login `dev`/`dev`) at 390×844 and 1280×800, dark
   and light, with the console open.
3. Stop the stack if you started it. Report what you checked.

## 5. When the rules don't cover something
Pick the plainest option consistent with PRINCIPLES.md. If others should follow it, make it a lint
rule or a test where you can, and add it to RULES.md or PRIMITIVES.md otherwise.
