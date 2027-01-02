# e2e: Playwright suite for simple-track

How the suite works and how to write for it. Bugs, gaps and follow-ups are j-task tickets
(`j-task find e2e`), and history is in git: neither goes here.

## What belongs here

A small set of strong tests that the app works end to end. A browser test earns its place by proving
one of these:

- **A main flow** is wired from the UI to the server and survives a reload.
- **Data is safe:** nothing lost or duplicated offline, on a retry or with conflicting edits.
- **Only a real browser and server can show it:** login, sharing between users, every route rendering,
  real touch and drag gestures.

Everything else goes lower, where it's faster and fails closer to the cause:

| What | Where |
|---|---|
| Component state, calculations, formatting | vitest, on a composable or domain function |
| Shared component behaviour | a Storybook story |
| Validation, permissions, search ranking, other server rules | a Go test |

**A ticket doesn't need its own e2e test.** Cover a fix or feature at the lowest level that would have
caught it. If it changes a main flow, extend that flow's test; add a new one only for a new flow or a
new way to lose data. Before deleting a test, read the lower-level assertion that covers it, or write one.

## Running

From the repo root. It's self-contained: it doesn't need `dev start` and never touches the dev database.

```
./bin/dev e2e                                       # everything
./bin/dev e2e tests/gym/logging.spec.ts --workers=2 # one spec, without queueing
./bin/dev e2e --grep @smoke                         # quick check after a change
./bin/dev e2e tests/aria --update-snapshots         # accept an intended structure change
```

From `e2e/` (prefix with `mise exec --` if `node` isn't on PATH):

```
npm run lint
npm run flake -- tests/gym/logging.spec.ts          # 10 repeats, to prove a spec is stable
npm run report                                      # last HTML report
npm run ci:history                                  # recent CI runs: time, failures, flakes
```

One run at a time per checkout. All checkouts share a machine-wide budget of workers, so a big run may
wait for another; runs of 1 or 2 workers have their own slots. `npm run down` removes the shared
Postgres container, which breaks runs in other checkouts.

Every run ends with a `machine load` line (CPU use and load average). Timings are only comparable
between runs with similar load; `E2E_QUIET=1` holds every e2e worker slot (both lanes) for the run so
other e2e runs can't share the machine, but vitest, Go tests and builds still affect it. Keep a quiet
run short (a spec with `--workers=2`); it releases the slots when done, on failure or at the hold limit.

| Variable | Effect |
|---|---|
| `E2E_WORKERS` | Parallel workers: 6 by default, 12 in CI. |
| `E2E_KEEP=1` | Keep the workers' databases after the run, to look at with psql. |
| `E2E_REBUILD=1` | Ignore the cached frontend, Go binaries and template database. |
| `E2E_FRONTEND=dev` | Use a vite dev server instead of the production build. Slower per test. |
| `E2E_QUIET=1` | Benchmark mode: take every e2e worker slot for the run. `E2E_QUIET_HOLD` caps the wait + hold in seconds (default 300). |

## Adding a test

1. Put it in `tests/<module>/`, tagged `@<module>`. Add `@smoke` only to a module's most important flow.
2. Arrange with `api`, act through the UI, await the write with `waitForApi`, reload, assert again.
3. Run `npm run lint` and `npm run flake -- <spec>`.

A new page route needs no new test: `tests/smoke/routes.spec.ts` fails until the route is in its list.

```ts
import { expect, test, waitForApi } from '../../fixtures';

test('…', { tag: ['@gym'] }, async ({ page, api, e2e, db }) => { … });
```

| Fixture | Use |
|---|---|
| `page` | Signed in as `dev`, clock at `E2E_EPOCH`, fails on console errors. |
| `api` | Arrange through the real API. Add missing helpers to `fixtures/api.ts`. |
| `e2e` | `fault` makes database statements fail, `hold` pauses a request, `setClock` moves the server's time. |
| `upstream` | Fake third-party lookup services. |
| `users` | More accounts: `await users.create('bob')` returns an `id`, `api` and `page`. |
| `db` | Direct Postgres access. Narrow use, see principle 7. |

`test.use` options: `now` (another date, or `null` for real time), `allowedErrors`, `authenticated:
false` (only in `tests/auth/`), `seed: 'large'` (two years of history and awkward values). For worked
examples of offline, slow, failing and dropped requests, see `tests/examples/failure-modes.spec.ts`.

### Desktop, mobile or both

Tests run on desktop and mobile unless `playwright.config.ts` limits the folder or spec to one
(`DESKTOP_ONLY`, `MOBILE_ONLY`). Run on both only when the page has different controls on each. For a
single test, use the tag `@desktop-only` or `@phone-only` with a comment saying why, not
`test.skip(isMobile)`, which sets up the whole test before skipping it.

### Keeping it fast

- Wait for data with `pageSettled(page)` once the app is on screen, not `networkidle`.
- Show a query's error state with `failAllAttempts`, which skips the retry backoff.
- If a toast or a "Saved" button blocks the next click, assert it, then call `feedbackGone(page)`.

## Principles

Lint and the fixtures enforce 1, 4, 8, 10 and 11, the ban on `waitForTimeout`, and the module tag.

1. **Real stack, no mocks.** Vue, API and Postgres. No made-up responses.
2. **Trigger the real cause, never the response.** Send the bad input, arrange the state, or use
   `e2e.fault`, `e2e.hold`, `upstream` or `context.setOffline()`, and let the real handler answer. A
   fault that never fires fails the test.
3. **Every test starts from the seed.** Create what you change or assert on; don't assert on seed
   contents beyond "it exists". Never use dev or production data.
4. **No logins.** A bypass cookie signs tests in. Only `tests/auth/` uses the real form.
5. **Control time.** Browser and server both start at `E2E_EPOCH`, in Toronto time rather than UTC so
   that day-boundary bugs show.
6. **Arrange via API, act and assert via UI.** After a write, always check it survives a **reload**.
7. **`db` is for what the UI and API can't do:** checking invariants ("exactly one row") or creating
   states the API can't.
8. **Select by role or label,** with `data-testid` as the escape hatch. Never CSS classes.
9. **Never wait for a fixed time.** `expect(locator)` retries by itself. To see an in-flight state, use a
   hold. An optimistic row shows before its request is sent, so start `waitForApi` before the action
   and await it before reloading.
10. **Clean console.** Console errors, page errors and unexpected 5xx responses fail the test.
11. **Nothing leaves the machine.** Requests outside the app are blocked.
12. **A flake is a bug.** Find the cause; don't add a retry or a longer timeout. CI fails on flaky tests.
13. **Snapshots check structure, not pixels,** and only in `tests/aria/`.

## Reading a failure

Start with `test-results/failures.md`. For each failed test it has the error, a rerun command, the rows
the test changed, the last API calls and any backend errors. `test-results/<test>/` has the details:

- `trace.zip`: every step with DOM and network (`npx playwright show-trace <file>`)
- `backend.log`: server log for that test
- `db-changes.txt` and `db.sql`: the rows it changed, and the whole database

In CI, the reports of the last 10 failed runs are kept in `~/.local/state/simple-track-e2e/runs/`.

## How it works

- **Setup, once per run:** builds the frontend and the Go server, and prepares a template database with
  the migrations and seed (`backend/internal/e2e/seed`). Each is cached by content hash.
- **Each worker** gets its own copy of that database and its own server, so tests can't collide. The
  front door (`infra/frontdoor.ts`) serves the frontend and sends `/api` to the right server.
- **Each test** resets the database, clock, faults and holds.
- **Postgres** is one long-lived container, `simple-track-e2e`. It runs in memory with disk syncing off,
  which is only safe because its data is disposable.
- **Test-only endpoints** (`/__e2e/*`, in `backend/internal/e2e`) are compiled in only with `-tags e2e`,
  and the server refuses to start with them on in production.
- **CI** runs `ci.sh` as a step in `.cicd.yaml`. A failed or flaky run blocks the merge or deploy.
