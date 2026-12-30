# frontend

Vue 3 + Vite + Tailwind v4. Node tooling via `mise exec -- npm run <script>` (`type-check`,
`lint`, `test:run`, `build`, `storybook`).

UI changes follow `docs/design/` (or the `ui` skill). Most rules are lint and tests, so
`npm run lint` and `npx vitest run` tell you when you break one; `docs/design/RULES.md` lists them
and the few that are judgement: every data view has loading, empty and error states, every action
shows pending and failure, and layout switches at `lg` only.

A new shared component goes in `src/shared/ui/` with a `*.stories.ts`: the stories are the
component catalogue and also run as browser tests with axe.

## Data layer (`src/api/`)

Each domain (`account`, `diet`, `media`, `money`, `progress`, `restaurants`, `search`, `sharing`, `time`, `tracking`, `workout`) uses the same file names:
`types.ts` (wire types), `endpoints.ts` (plain fetchers, the only domain file that imports
`~/api/client`), `keys.ts` (query and mutation keys), `queries.ts` (`queryOptions` + read hooks),
`mutations.ts` or `mutations/` (write hooks) and `cache.ts` or `cache/` (pure cache patches, tested).
Optimistic patches to a flat list of rows use the shared `listCache.ts` (add, remove, replace, restore, patch,
reorder); a domain's `cache` is only for its own rules and nested documents.
Pages use the hooks, never `endpoints` or `client`; only `client.ts` and `httpError.ts` import axios
(inspect errors with `httpStatus` / `getApiErrorMessage`). ESLint enforces these imports. No `index.ts` barrels.

`workout/blocks.gen.ts` (gym block types) is generated from the Go models: after changing those, run
`./bin/dev gen-types`. `workout/types.ts` adapts it under the names the app uses; import from there.

## Days

A calendar day is a `Ymd` (`src/utils/day.ts`), never a `string` or a `Date`: use its helpers, and
`src/utils/today.ts` for today. ESLint (`day/no-day-as-moment`) rejects `new Date(day)` and
`toISOString().slice(0, 10)`. Why: "What day it is" in `docs/ARCHITECTURE.md`.
