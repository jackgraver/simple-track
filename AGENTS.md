# simple-track

Go API (`backend/`, gin + gorm, Postgres) and Vue 3 + Vite frontend (`frontend/`).

Production topology (Caddy on the VPS, nginx in the frontend image, `/api` routing, `TRUSTED_PROXIES`)
is in `docs/ARCHITECTURE.md`. Read it before touching `frontend/nginx.conf`, the compose files,
proxy/CORS/cookie settings or anything about client IPs, and update it when that changes.

## Dev environment (mise + process-compose)

Tooling is managed by [mise](https://mise.jdx.dev) via `mise.toml` (Node, air, process-compose,
pgweb; Go comes from the system). mise may not be activated in the shell, so call
`./bin/dev` by path. It re-runs itself under `mise exec` when needed. For other tools use
`mise exec -- <cmd>`. If mise refuses the config in a new worktree, run `mise trust`.

Every checkout gets a **slot**: the main checkout is slot 0 (default ports), and each git worktree gets
slot N with its app ports shifted by N*100 and its own process-compose socket. Several worktrees can
run stacks at the same time. Slots are leased: a worktree gets the lowest free N and the number is released when
its stack stops, so they stay small and fall back to 1 once everything is down. **Never hardcode ports; ask `./bin/dev env`.**

All checkouts share one Postgres (container and volume `simple-track-dev-pg`, port 5430,
postgres/postgres; the backend logs in as `simpletrack_app`), each with its own database named from its
path, so a worktree keeps its data whatever slot it gets. The main checkout's is `simpletracker_dev`.

| | slot 0 | slot N |
|---|---|---|
| frontend (vite, proxies `/api` -> backend) | 3000 | 3000+N*100 |
| backend (`/health`) | 8080 | 8080+N*100 |
| pgweb | 8081 | 8081+N*100 |

### Verifying changes as an agent

Starting a stack is cheap and safe: do it whenever a change needs to be seen or exercised (UI work,
API behaviour, anything a type-check can't prove), preferably from your own worktree (own slot, ports
and DB). Skip it for docs, config or pure refactors that tests cover. Only `stop` a stack you started.

Never run bare `./bin/dev` (it opens an interactive TUI). Use the background commands:

```
./bin/dev start            # start in background, block until ready, print URLs (idempotent)
./bin/dev status           # process table
./bin/dev logs backend 50  # recent logs (backend, frontend, postgres, pgweb, devuser)
./bin/dev api /auth/me     # curl the backend as the dev user (extra args go to curl)
./bin/dev stop             # stop when done, if you started it
./bin/dev phone            # serve this checkout to the phone at a fixed LAN URL (see below)
```

- The backend (air) and frontend (vite) hot-reload, so there's no need to restart after edits.
  Check `dev logs backend` for build errors after Go changes.
- Login: `dev` / `dev` (prefilled on the sign-in page in vite dev mode). The `devuser` step
  creates the account on every start. Browser/e2e flows can log in through
  `POST <frontend>/api/auth/login` with that account, as often as needed (`dev/env.sh` raises the
  login rate limits for dev).
- **Unit and integration tests:** `./bin/dev test` runs everything. Arguments go to `go test` in
  `backend/` (`./bin/dev test ./internal/core/diet/ -run Name`), or to vitest after `frontend`
  (`./bin/dev test frontend src/shared`). It sets `TEST_DATABASE_URL` and installs missing
  frontend packages.
- **e2e:** `./bin/dev e2e` (args go to `playwright test`, e.g. `--grep @smoke` or `tests/gym`). It is
  self-contained (own Postgres container, DBs and backends), so it doesn't need `dev start`. For a spec
  or two add `--workers=2`, which skips the queue behind merges and full runs. How to
  run, write and debug specs: `e2e/README.md`.
- **Load tests:** `./bin/dev load [scenario]` runs a k6 script from `loadtest/` against this checkout's
  backend; the same scripts and `dev/cluster/rolling-restart.sh` run against the two-node cluster lab
  (`loadtest/README.md`).
- **Phone (home LAN):** when asked to make a checkout phone accessible / show it on the phone, run
  `./bin/dev phone` from that checkout and give the user the `phone` URL it prints. It starts the
  stack if needed and points a shared proxy at it: `http://<host>.local:2999` (`DEV_PHONE_PORT`)
  is always the same origin, so one home-screen PWA serves whichever checkout ran it last (the
  `x-dev-slot` response header says which). `dev phone status` shows the current target. The
  proxy is shared by every checkout, so only run `dev phone off` when the user asks. All slots share
  one dev `JWT_SECRET` (in the dev state dir), so the login survives switching.
- `dev api` uses the `DEV_AUTH_TOKEN` cookie bypass from `backend/.env` (`ALLOW_BYPASS` is
  forced on by `dev/env.sh`; the backend rejects both in production).
- A fresh worktree starts with an empty DB: the one-shot `migrate` service applies every
  migration before the backend starts, then the one-shot `devseed` step (`cmd/devseed`) adds
  sample gym/diet/tracking/media/money data. It does one check (any exercises?) and skips if
  data exists, so it runs on every start; `dev db:seed` runs it by hand. `dev db:drop-worktree` removes a worktree's DB.

### Measuring performance

`./bin/dev perf:up` starts a throwaway copy of production (its images, Caddy, its own Postgres with a two-year
seed); `perf:api`, `perf:pages`, `perf:bundle` and `perf:top-queries` measure it, `perf:down` removes it.
Read `dev/perf/README.md` first. Don't take timings from the dev stack.

### Looking at prod data

`./bin/dev prod:query "<sql>"` runs a read-only query on the production database (`--csv` or `-x` for
other output; SQL can also come on stdin). It sees every user's rows but can't write, and can't read
`users.password` or `user_setup_tokens`, so name the columns instead of `SELECT * FROM users`. Use
this, not ssh + psql by hand. `./bin/dev prod:schema [table]` shows a table's columns, indexes and
constraints (psql's `\d`), or lists the tables. Any prod write still needs the user to review it first.

### Layout (plug-and-play)

- `bin/dev`: entrypoint (`./bin/dev help`). `dev/env.sh`: slot/port/env computation.
- `dev/services/*.yaml`: one process-compose file per service, merged at startup. A one-shot step
  starts with a `# One-shot` comment. `dev check` (`dev/lint-services.sh`) fails on literal ports
  (use `${DEV_*_PORT}`), a service without a `readiness_probe` or a one-shot with one, because
  `dev start` waits for the probes and for the one-shots to exit 0. Toggle locally with `dev off|on <svc>`.
- `dev/tasks/`: executable scripts become mise tasks (`dev/tasks/db/psql` -> `dev db:psql`),
  described by a `#MISE description="..."` header. Run them via `./bin/dev <task>` so the
  slot env applies.
- `mise.toml` `[tools]`: add CLI tools here rather than installing them globally.

process-compose always runs with `-U` (unix socket). Its default TCP API port is 8080, the
same as the backend.

## Planned work and past decisions

Open work, bugs and follow-ups are j-task tickets; don't track them in markdown files. Decisions
that still hold live in `docs/ARCHITECTURE.md`, `docs/design/` or next to the code; history is in
git and the merged PRs.

## UI / design system

Any frontend UI change follows `docs/design/` (start with `docs/design/README.md`; the `ui` skill and
`frontend/CLAUDE.md` summarise the rules). Most are enforced: ESLint, `vitest run` (token contrast,
conventions, and the Storybook stories as browser tests with axe) and the e2e smoke routes, all in the
j-cicd pipeline.

## Notes

- Backend config: `backend/.env` (created by `dev` from `.env.example` with random secrets).
  Env vars exported by `dev/env.sh` take precedence over it.
- `cmd/devuser` creates or resets the dev login and refuses to run in production.
- `dev db:reset` and `dev db:drop-worktree` are destructive to dev data.
- The shared Postgres (`dev/postgres`) is started by the first `dev start` and keeps running when stacks
  stop; never stop or remove the container, other checkouts use it. Databases of deleted worktrees are
  dropped on the next `dev start` in any checkout. `dev db:gc [--dry-run]` does that by hand and also
  removes what the old per-slot containers (`simple-track-wt<N>`) left behind.

### Database migrations

The schema lives only in `backend/migrations/<UTC timestamp>_name.sql` (`0001`-`0067` are older) (no GORM AutoMigrate). Format and
rules are documented in `backend/internal/migrate/file.go`. The files are embedded into the
server, which refuses to start while any are pending, and into `cmd/migrate`, which applies them.

- `./bin/dev migrate new <name>` creates the file; don't make up a timestamp or number. Fill in `-- migrate:up` and
  `-- migrate:down` (or `-- migrate:down irreversible`).
- `./bin/dev migrate up | down [n] | redo | status | check`. `down` and `redo` act on what ran last in that database.
- Other migrations landing first is fine: anything not applied yet runs, whatever its timestamp. So a late branch's
  migration runs last in prod but earlier in a new database. `backend-test` builds the schema both ways and fails
  if one breaks or they differ; `./bin/dev migrate verify` runs just that (`git fetch` and merge `origin/main` first).
- `./bin/dev migrate restamp [name]` gives this branch's migrations (those not on `origin/main`) a new timestamp and
  updates this checkout's dev database, keeping its data. Use it when `verify` fails because yours depends on
  a migration that landed later, and when picking up an old branch whose migration changes existing rows
  (`verify` compares schemas, not data; then `rehearse` it). If the SQL must change too, `migrate down` first, then
  restamp and `migrate up`. Don't edit `schema_migrations` by hand.
- `./bin/dev migrate rehearse` runs this checkout's pending migrations on a throwaway local copy of
  the prod database (about 10 seconds; prod is only read). Use it for any migration that changes or
  constrains existing rows: `--compare "<sql>"` shows a query's result before and after, `--check "<sql>"`
  fails if it returns rows afterwards. `--drift` compares prod's schema with what the migrations build.
  It's a test only; j-cicd applies the real migration during a deploy.
- Migrations run as the schema owner; the server logs in as `simpletrack_app`, which gets DML on
  new tables and sequences through default privileges (migration 0010), so later migrations have no
  GRANTs (`migrations/migrations_test.go`), except that a new `users` column needs
  `GRANT SELECT (col) ON users TO simpletrack_readonly`. A table the server must not write needs an explicit `REVOKE`.
- Never edit a migration that has been applied anywhere but your dev DB. Write a new one instead.
  In dev, `migrate redo` re-runs the last one after you've edited it.
- Tests for `internal/migrate` need `TEST_DATABASE_URL` (`dev test` sets it). Module tests
  still build their schema with AutoMigrate on SQLite.

## Deployment

Prod deployments go through j-cicd (config in `.cicd.yaml`): read `j-cicd guide` before
previewing, deploying or rolling back; it matches the installed version. Don't build images or
SSH to the VPS by hand. `deploy/docker-compose.vps.yml` is only the compose file j-cicd's VPS agent uses, not
a deploy path.

- Changes reach `main` through a PR merged with `j-cicd merge` (it runs the pipeline's checks on the
  merge result first); don't push straight to `main`. Pipelines build main's latest commit, not the working tree.
- Always ask the user before running a prod deploy unless they already told you to deploy.
- A run ends by checking `https://st.jackgraver.ca/version.json` for the deployed commit (the
  `stamp-version` step bakes it into the frontend image).
- Pre-deploy DB backups are in `~/backups` on the VPS; `rollback` never reverts the database.
