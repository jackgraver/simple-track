# e2e: Playwright suite for simple-track

Stable reference: decisions, architecture, conventions. Update it in the same PR as the code. Open work,
bugs the specs found and uncovered scenarios are j-task tickets (`j-task find e2e`).

## Goal

Pin down what simple-track does today with end-to-end tests, so that:

1. Behaviour is pinned: a regression fails a test instead of being noticed by hand.
2. Agents (and humans) get a fast, trustworthy verification loop after each change.
3. The UI overhaul and optimistic-UI work can change internals with a safety net underneath.

Keep a browser test only if it proves one of these:

- a main flow is wired from the UI to the server and survives a reload;
- data isn't lost or duplicated offline, on a retry or with conflicting edits;
- something only a real browser and server can show (login, sharing between users, every route
  rendering, real touch gestures).

Everything else goes lower: component state in vitest (extract a composable or a domain function if
needed), shared-component behaviour in a Storybook story, server rules in a Go test. Prefer one flow
test that passes through several screens' wiring over one test per rule.

Before deleting a spec, read the lower-level assertion that covers it (a similar test name isn't
enough) or write one, and list it in the PR:

| Test | Keep, move or delete | Covered by (file, test, what it asserts), or why it stays |
|---|---|---|

## Running

```
./bin/dev e2e [playwright args]                # from the repo root: installs deps if needed, runs the suite

cd e2e
npm ci && npx playwright install chromium     # once (no --with-deps: it needs sudo)
npm test                                       # full suite (desktop, and mobile where layout matters)
npm run smoke                                  # @smoke only: the after-every-change check
npx playwright test tests/gym                  # one module ("lane")
npx playwright test --grep @gym                # same, by tag
npm run flake -- tests/gym/logging.spec.ts     # run a spec 10x to prove it is stable
npm run report                                 # open the last HTML report
npx playwright test tests/aria --update-snapshots   # accept an intended structure change
npm run ci:history                             # CI e2e record; is it ready to block?
npm run down                                   # remove the shared e2e Postgres container
```

`npm run down` removes the container for **every** checkout (other worktrees' runs included); a run
recreates it. Overriding the reporter (`--reporter=dot`) also drops the failure summary below.

```
```

Node comes from mise: prefix with `mise exec --` if `node` is not on PATH. One run per checkout at a
time (a lock in `.cache/`). Different worktrees can run at once, up to a machine-wide budget of workers
(half the cores, 12 on the dev machine, so two default runs); a run beyond that prints `waiting for
other e2e runs` and starts when there is room. A run claims its configured workers, however few tests
it has. Run a spec or two with `--workers=2`: runs of 1 or 2 workers have 4 slots of their own on top of the
budget, so they don't wait for a merge to finish. The suite never touches the dev
stack, so it runs whether or not `dev start` is up.

Timings on the dev machine (24 cores, 6 workers): setup is ~60ms when everything is cached, ~3s for a
frontend rebuild, ~1.3s for a cold Postgres container + template. Each test costs ~1s of
worker time (reset ~60ms included). The full suite (589 tests, December 2026) takes ~107s, and
~77s with 12 workers, as in CI; 16 is no faster. The smoke set takes ~14s.

Environment knobs:

| Var | Effect |
|---|---|
| `E2E_WORKERS` | Parallel workers (default 6 locally, so two runs fit in the budget; 12 in CI). Use 12 for a full local run. |
| `E2E_FRONTEND=dev` | Serve the frontend from a vite dev server instead of the cached production build. Skips the ~3s rebuild after frontend edits, but every page load is slower (unbundled modules): measured ~2.5x slower per test. It rarely pays off; the production build is the default. |
| `E2E_KEEP=1` | Leave the per-worker databases in place after the run, for poking with psql. |
| `E2E_REBUILD=1` | Ignore build caches (frontend, Go binaries, template DB). |
| `E2E_BLOCKING=1` | `ci.sh` only: fail the pipeline step when the suite fails. |

## Architecture

```
globalSetup (once per run; each step cached by a content hash)
  ├─ go build -tags e2e  → .cache/bin/{server,migrate,e2eseed}
  ├─ vite build          → .cache/dist
  ├─ Postgres: long-lived container `simple-track-e2e` (tmpfs, fsync off)
  ├─ template DB `e2e_template` = migrations + e2eseed (as `postgres`; `migrate up` also gives the
  │  cluster-wide `simpletrack_app` role its login, see infra/postgres.ts APP_ROLE)
  └─ front door: one small Node server, serves dist/ (or proxies to vite dev) and
     forwards /api to the backend named by the `e2e_backend` cookie

per worker (once per Playwright worker, ~1s)
  ├─ CREATE DATABASE e2e_w<N> TEMPLATE e2e_template
  └─ start .cache/bin/server (it picks its port) against it as `simpletrack_app`, like production
     (logs to a file); its /__e2e reset/seed and the fixtures use `postgres`

per test
  ├─ POST /__e2e/reset: truncate + reseed (~tens of ms), clears clock/faults/holds
  ├─ browser context gets the auth cookie + the `e2e_backend` cookie
  └─ after: unused faults fail the test; on failure attach backend log slice + pg_dump
```

### Why a database per worker (not a user per worker)

The app is single-tenant: no domain table has a `user_id`, and several tables are unique per date
(`days`, `body_weight_logs`, `step_logs`, `account_balances`). Two tests touching "today" would collide
in a shared database. A database per worker gives full parallelism with no shared state. If
per-user data lands later, fixtures gain a `user` option; the database model stays.

### The long-lived Postgres

One container (`simple-track-e2e`, its own port and volume, never the dev DB) stays up between runs
so a run doesn't pay container boot. Its data lives on tmpfs (RAM) with `fsync`, `synchronous_commit`
and `full_page_writes` off: Postgres stops forcing writes to disk, which makes cloning, resets and
every write fast. Safe only because the data is disposable. Never use these settings elsewhere.

Its 300 connections are shared by every run, so two things keep usage bounded:

- **Worker slots** (`infra/slots.ts`): setup takes one advisory lock per worker and queues when the
  budget is used up. This covers CI (`merge` and `check`) and `dev e2e` alike, and Postgres frees the
  slots of a run that is killed.
- **Small pools, no leaked backends** (`infra/backend.ts`): each backend gets at most 10 pooled
  connections and exits when its Playwright worker does, even on SIGKILL (its stdin closes).

### Test-only backend surface (`-tags e2e`)

`backend/internal/e2e` is compiled only with the `e2e` build tag; the prod binary contains a no-op
stub. On top of that the server refuses to start with `E2E` set in production. It provides:

| Endpoint | Purpose |
|---|---|
| `POST /__e2e/reset` | Truncate every table, reseed, clear clock/faults/holds. |
| `POST /__e2e/clock` | Set the server's "now" (`backend/internal/clock`). |
| `POST /__e2e/faults` | Make DB statements fail (table + op), optionally `times: n`. |
| `POST /__e2e/holds` | Hold matching requests until the test releases, fails or drops them. |

## Principles

Lint (`npm run lint`, also in `ci.sh` and `dev check`) and the fixtures enforce 1 (no
`route.fulfill` in `tests/`), 4 (`authenticated: false` only under `tests/auth/`), 8 (no class
selectors) and 9 (no `waitForTimeout`), plus a module tag on every test.

1. **Real stack, no mocks.** Vue, then API, then Postgres. No `route.fulfill` with made-up bodies.
2. **Trigger the real cause, never the response.** Every non-2xx has a cause; the test produces the
   cause and the real handler produces the response:

   | Cause | Example | How |
   |---|---|---|
   | Input | malformed body → 400 | send it |
   | State | duplicate name, missing id | arrange it (API, or `db` when the API can't) |
   | Dependency | DB error, slow or dropped response, AniList down | `e2e.fault`, `e2e.hold`, `upstream` (fake lookup APIs, `infra/upstream.ts`) |
   | Environment | expired session, date rules | fixed clock, real expired cookie |
   | Network | offline, connection refused | `context.setOffline()`, `route.abort()` |
   | Unreachable otherwise | failure between two writes | named failpoint (add only when needed) |

   Faults and holds are validated when armed (unknown route/table fails immediately) and an armed
   fault that never fired fails the test, so a typo can't silently pass.
3. **Isolated, deterministic data.** Each test starts from the seed. Never run against
   `simpletracker_dev`, never sync prod data (personal, non-deterministic, opaque).
4. **No logins.** The fixture sets the `DEV_AUTH_TOKEN` bypass cookie. Only `tests/auth/` drives the
   real login form.
5. **Control time on both sides.** Default "now" is the seed epoch (`E2E_EPOCH` in `fixtures/`), set
   on the server via `/__e2e/clock` and in the browser via `page.clock`. Backend `TZ` and Playwright
   `timezoneId` match (`America/Toronto`), deliberately not UTC so day-boundary bugs show.
6. **Arrange via API, act and assert via UI.** API helpers set up state. The action under test goes
   through the UI. Always verify persistence with a **reload** after a write.
7. **`db` fixture: narrow use only.** Read-only invariant checks the UI/API can't show ("double
   submit created exactly one row", "delete set `deleted_at`"), or writes for states the API can't
   produce. Never for ordinary arrangement.
8. **Role-first selectors.** `getByRole` / `getByLabel` first, `data-testid` as an escape hatch,
   never CSS or class selectors.
9. **Web-first assertions only.** `await expect(locator)...` auto-retries. No `waitForTimeout`. For
   slow/optimistic paths, use a hold instead of a delay: assert the in-flight state, then release.
   Optimistic rows appear before their request is even sent, so before a persistence reload, await
   `waitForApi(page, 'POST /...')` (started before the action). Skip retry backoff with
   `page.clock.runFor()` after the failed response lands, not before.
10. **Clean console.** Console errors, page errors and unexpected 5xx fail the test. Opt out per test
    with `test.use({ allowedErrors: [/pattern/] })`.
11. **Hermetic.** Requests to anything but the front door are blocked (Google Fonts included).
    Service workers blocked, `reducedMotion: 'reduce'`.
12. **Flakiness is a bug.** `retries: 0` locally, `1` in CI with `--fail-on-flaky-tests`. Run every new
    spec through `npm run flake` (10 repeats) before merging.
13. **Snapshots: structure, not pixels.** A few `toMatchAriaSnapshot` checks in `tests/aria/` (main
    nav, gym week strip), per project. Keep the set small while the UI overhaul churns markup.

## CI

`.cicd.yaml` runs `e2e/ci.sh` after the unit tests: the whole suite with `CI=1` (retries 1,
`--fail-on-flaky-tests`, dot + JSON reporters). Each run appends a line to
`~/.local/state/simple-track-e2e/ci-history.jsonl`, and a failed run's `test-results/` and
`playwright-report/` are kept next to it in `runs/` (the pipeline's checkout is thrown away; only the
last 10 failed runs are kept).

The step is **blocking** (`E2E_BLOCKING=1` on it): a failed or flaky suite stops the deploy. It was
promoted after 20 clean runs. `npm run ci:history` prints the record. If the step goes red without
a code reason, drop `E2E_BLOCKING=1` to unblock deploys, then fix the flake.

The container is shared by every checkout, CI's snapshot checkouts included. Database names carry
a hash of the checkout path and each template's comment records that path, so setup drops the
databases of checkouts that no longer exist, never anyone else's.

## Data

| Layer | What | Why |
|---|---|---|
| Seed (`backend/internal/e2e/seed`) | Dev user, exercise library + active program, food catalogue, diet plan. Fixed dates relative to the epoch, fixed IDs (sequences restart). | Stable reference context the app needs to function. |
| Per test (API helpers) | Anything the test mutates or asserts on. | Isolation and readable failures. |

If a test writes it or asserts on its exact value, the test creates it. Never assert on seed contents
beyond "it exists".

**Seed profiles** add data on top of the seed for scale and edge cases: `test.use({ seed: 'large' })`
loads two years of history in every module plus awkward values (unicode and very long names, zero
and huge numbers, an overdrawn account), in ~300ms per test. `tests/scale/` runs every page against
it. The same data can go into any non-production database: `go run ./cmd/e2eseed -profile large`
(it empties the database first).

## The fixtures in one screen

```ts
import { expect, test, waitForApi } from '../../fixtures';

test('…', { tag: ['@gym'] }, async ({ page, api, e2e, db }) => {
  // page: authenticated, clock at E2E_EPOCH, hermetic, console-guarded
  // api:  arrange through the real API (fixtures/api.ts)
  // e2e:  e2e.fault({ table, op, times? , code? }), e2e.hold('POST /path', { phase }), e2e.setClock(date)
  // upstream: fake third-party lookup API, e.g. upstream.setAniList([...]), upstream.failAniList(500)
  // db:   pg Client on this worker's DB (narrow use)
  // users: more accounts, e.g. const bob = await users.create('bob') → { id, username, api, page }
});
test.use({ now: new Date('…') });         // a different "now" (null = real time)
test.use({ allowedErrors: [/…/] });       // tolerate specific browser errors
test.use({ authenticated: false });       // no auth cookie (login UI tests)
```

Worked examples of every failure mode: `tests/examples/failure-modes.spec.ts`. Self-tests that prove
the guards still fail tests: `tests/examples/guards.spec.ts` (`@examples @infra`).

### Several users

The seed has one account, `dev` (an admin), and `page`/`api` act as it. Tests about sharing get more
from the `users` fixture: `users.create('bob')` makes the account the way an admin does (`POST
/admin/users`, then its setup link sets the password), and returns its id, an `api` signed in with
the real session cookie and a `page` in its own browser context. That context gets the same device,
clock, hermetic routing and console guard as `page`. `api.myId()` gives the dev user's id. Example:
`tests/grocery/shared-list.spec.ts`.

## Reading a failure

Start with **`test-results/failures.md`**: one block per failed or flaky test with the error, the
failing line, a rerun command, **the rows this test created, updated or deleted**, the last API calls,
backend errors and the artifact paths. Browser errors carry source-mapped stacks
(`frontend/src/...vue:line`, from the e2e build's source maps), with library frames trimmed. Each failed
test also gets, in `test-results/<test>/` and the HTML report:

- `trace.zip`: DOM snapshots, network (with response bodies), console, one step per action.
  `npx playwright show-trace <file>`.
- `backend.log`: the worker backend's log lines while that test ran.
- `db.sql`: `pg_dump --data-only` of the worker DB at the moment of failure.
- `db-changes.txt`: only the rows this test created, updated or soft-deleted (also inlined in
  `failures.md`). "API said 200 but the row didn't change" shows up here.

Every test starts from the seed with a fixed clock, so re-running the single test reproduces it.

## Adding a test

`tests/` mirrors `frontend/src/pages`, so the folder says which lane to run. Prefer fixtures over page
objects (`pages/` is only for complex screens like gym logging).

1. Put it under `tests/<module>/` and tag it `@<module>` (plus `@smoke` if it belongs there). The
   fixtures fail an untagged test.
2. Arrange with `api` helpers (add one to `fixtures/api.ts` if missing), act through the UI, assert,
   await the write (`waitForApi`), then `page.reload()` and assert again. Match toast text with
   `{ exact: true }`: the toaster briefly mirrors it into a hidden live region, so a substring match
   hits two elements.
3. `npm run lint` and `npm run flake -- <spec>` before committing.

A new page route needs nothing here: `tests/smoke/routes.spec.ts` fails until it's in its list, and
then renders it on desktop and on a phone at 360px.

### Desktop, mobile or both

Tests run on both projects by default. Folders whose tests don't depend on layout (`examples`,
`finances`, `optimistic`, `scale`, `search`) run on desktop only: `DESKTOP_ONLY` in
`playwright.config.ts`. A phone-only check for one of those modules goes in a folder that runs on both,
or take the folder off the list.

Gym and diet specs for pages that work the same on desktop run on mobile only (`MOBILE_ONLY`). For
gym that is every spec except `home`, `logging` and `plans`, so a new gym spec is phone only unless
it's added there. Keep a spec on both when its page has separate desktop controls (`useIsDesktop`, e.g.
the Save button on diet targets): the other project never clicks them.

A single test or `describe` that makes sense on one project gets the tag `@desktop-only` or
`@phone-only`, with a comment saying why. Don't use `test.skip(isMobile)`: it sets up the database and
page before skipping.

### Keeping it fast

- Wait for a page's data with `pageSettled(page)`, not `networkidle` (which adds 500ms of silence).
- Show a query's error state with `failAllAttempts`, which skips the ~3s of retry backoff.
- A click right after a toast or a save can wait seconds in real time for the toast to clear or the
  button to leave "Saved". Assert the feedback, then `feedbackGone(page)`.
- Server logic (search ranking, validation, permissions) belongs in Go tests. Keep one browser test
  that the UI is wired to it.
- The fixtures turn off the app's idle preloading of other pages' code, and traces leave out the
  filmstrip and sources. Together
  that nearly halved the CPU time of a gym + finances + media run.
