# UI rules

For any change to `frontend/src/**/*.vue` or UI-facing `.ts`. Background:
[PRINCIPLES.md](PRINCIPLES.md), [TOKENS.md](TOKENS.md), [PRIMITIVES.md](PRIMITIVES.md).

## Judgement (no tool checks these)
1. **States.** Every query-backed view renders loading (Skeleton), empty (EmptyState), error
   (ErrorState + Retry) and success. Every mutation trigger shows pending and reports failure with
   a toast.
2. **Mobile and desktop.** Layout switches at `lg` only. Mobile: primary action in thumb reach,
   controls at least 44px, inputs at least 16px. Desktop: uses the column; Tab, Enter and Esc work.
3. **Colour is never the only signal.** Add an icon or a word.
4. **A missing primitive** gets built in `shared/ui/` with a story, not copied into a page.

## Enforced
| Rule | Checked by |
|---|---|
| Tokens only: no palette classes, colour literals, arbitrary colour/type/radius/shadow/z values | ESLint (`better-tailwindcss/no-restricted-classes`, `no-restricted-syntax`), and palette classes don't compile |
| No `dark:`; durations 100/150/250 only | ESLint |
| No `<style>` blocks, no `!` classes | ESLint |
| Primitives only: no raw `<button>`/`<input>`/`<select>`/`<textarea>`, no Reka or motion-v outside `shared/ui/` | ESLint |
| Unknown, conflicting or duplicate classes | ESLint |
| A lint exception is an inline `eslint-disable-next-line <rule> -- <why>`; `eslint-suppressions.json` stays `{}` | `src/conventions.test.ts` |
| No raw `<Transition>` in pages: use `Reveal` or another primitive (`<TransitionGroup>` is fine) | `src/conventions.test.ts` |
| Both themes work: every token flips, text contrast reaches WCAG | `src/shared/ui/tokens.test.ts` |
| Every shared component has a story that renders and passes axe (labels, roles, contrast) | `src/conventions.test.ts`, Storybook project in `vitest run` |
| Every page renders, and has nothing cut off at 360px in the light theme | `e2e/tests/smoke/routes.spec.ts` |

All of them run in `./bin/dev check` or `vitest run`, and in the j-cicd pipeline.

## Verify
1. `cd frontend && mise exec -- npm run type-check && mise exec -- npm run lint && mise exec -- npx vitest run`
   (the Storybook project needs Chromium: `npx playwright install chromium` once).
2. Look at what you changed: a component in Storybook (`npm run storybook`), a page via
   `./bin/dev start` and the URL from `./bin/dev env` (login `dev`/`dev`). Check 390 and 1280 wide,
   dark and light, and the states you touched.
