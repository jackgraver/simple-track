# frontend

Vue 3 + Vite + Tailwind v4. Node tooling via `mise exec -- npm run <script>` (`type-check`,
`lint`, `test:run`, `build`, `storybook`).

UI changes follow `docs/design/` (or the `ui` skill). Most rules are lint and tests, so
`npm run lint` and `npx vitest run` tell you when you break one; `docs/design/RULES.md` lists them
and the few that are judgement: every data view has loading, empty and error states, every action
shows pending and failure, and layout switches at `lg` only.

A new shared component goes in `src/shared/ui/` with a `*.stories.ts`: the stories are the
component catalogue and also run as browser tests with axe.
