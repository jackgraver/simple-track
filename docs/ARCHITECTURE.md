# Architecture

simple-track is a Go API plus a Vue 3 SPA, deployed to a single VPS with Docker Compose.
For dev tooling see `CLAUDE.md` and `README.md`; for deploys see `j-cicd guide`.

## Production request flow

```
                         browser (https://st.jackgraver.ca)
                                      │
                                      ▼
                       Caddy  (host process on the VPS, TLS + compression)
                          │                               │
              /api/*  (prefix stripped)            everything else
                          ▼                               ▼
              backend  127.0.0.1:8080          frontend  127.0.0.1:3000
              Go, gin + gorm                   nginx serving the built SPA
                          │                    (static files only, no proxying)
                          ▼
                 postgres  (compose network only, not published)
```

Caddy is the only thing that routes. nginx does **not** sit in front of the backend and the
backend does not talk to nginx: Caddy sends `/api/*` to the backend and everything else to nginx.
The frontend container never touches Postgres; only the backend does.

All three services run in `deploy/docker-compose.vps.yml` on the `app-network` bridge. The backend and
frontend publish their ports on `127.0.0.1` only (for Caddy on the host); Postgres publishes
nothing and is reachable only as `postgres:5432` from the backend container.

## Caddy

Caddy runs on the VPS host as a systemd service (not in compose) and is the public entry point.
Its config is `deploy/Caddyfile`, shipped by its own j-cicd project (`simple-track-caddy`,
config `.cicd-caddy.yaml`), separate from the app deploy because j-cicd projects install
files *or* run compose services, not both. A run validates and `caddy fmt`-checks the file, the VPS
agent installs it atomically at `/opt/simple-track/Caddyfile`, restarts `caddy.service` (a restart,
not a reload: connections drop for a second or two), and checks `https://st.jackgraver.ca/version.json`
still answers. On failure it restores the previous file and restarts again.

VPS wiring (one-time setup):

- `/opt/simple-track/` owned by the deploy user (the agent must be able to rename files into it);
  `/etc/caddy/Caddyfile` is a symlink to `/opt/simple-track/Caddyfile`.
- sudoers: exactly `jack ALL=(root) NOPASSWD: /usr/bin/systemctl restart caddy.service`.
- Agent config (`~/.config/j-cicd-agent.yaml` on the VPS) has a `simple-track-caddy` project with
  `files: [{name: Caddyfile, path: /opt/simple-track/Caddyfile, mode: "0644"}]`,
  `systemd: {unit: caddy.service}` and a `check` that curls the site.

Config: `deploy/Caddyfile` (not copied here, so it can't drift). In outline: `encode zstd gzip`,
a site-wide `header` block, `handle_path /api/*` with a `request_body` limit -> backend, and
`handle` -> frontend.

- **TLS:** automatic certificates for `st.jackgraver.ca`. The backend relies on HTTPS
  (`AUTH_COOKIE_SECURE=true`, and production CORS origins must be HTTPS).
- **Compression:** Caddy compresses the whole site (`encode zstd gzip`). nginx deliberately
  doesn't gzip (see below).
- **`/api` prefix is stripped** by `handle_path`. The backend's routes have no `/api` prefix
  (`/health`, `/auth/me`, ...), so the browser calls `/api/auth/me` and the backend sees `/auth/me`.
  The Vite dev proxy does the same rewrite, so dev and prod behave alike.
- **`/version.json`** goes to nginx and is served unauthenticated; j-cicd's post-deploy check reads it.
- **Deploy gaps:** compose stops each old container before its replacement listens, so for a few
  seconds connections are refused. `lb_try_duration` makes Caddy hold and retry those requests
  (8 s for the API, below the SPA's 10 s request timeout; 15 s for the frontend) instead of answering
  502. A request that never connected is retried whatever its method; one that breaks after connecting
  is retried only if it's a GET, so a write is never sent twice. Writes can therefore still get a 502
  in the moments when Docker's port proxy accepts connections but the container doesn't (it resets
  them). The cost: when a container is really down, the 502 arrives only after that wait.
- No CDN sits in front of Caddy.
- **Security headers** (whole site, set only here; nginx adds just HSTS and cache headers):
  - `Content-Security-Policy`: scripts and everything else from `'self'` only. The one inline
    script in `frontend/index.html` (theme before first paint) is allowed by its `sha256` hash, so
    editing it means updating the hash in the Caddyfile and deploying Caddy first;
    `frontend/src/csp.test.ts` fails when they differ. `style-src 'unsafe-inline'` because Vue,
    reka-ui and motion set style attributes. `img-src https:` for media cover images,
    `data:` for Vite-inlined fonts. `frame-ancestors 'none'`.
  - `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Permissions-Policy` denying
    camera, microphone, geolocation, payment and USB, and `-Server` (no version banner).
  - `Referrer-Policy: same-origin`: no referrer to other sites, the full one within the site.
    Except under `/setup/*` (the one-time setup links): `no-referrer`, so the page's own asset
    requests don't carry the token to nginx. Two exclusive matchers (`@setupLink` /
    `@notSetupLink`), so exactly one value goes out. If this is ever tightened to `no-referrer`, note
    that browsers then send `Origin: null` on native form POSTs (not on `fetch`/XHR), which the
    backend's CORS middleware rejects with 403. The SPA submits every form through axios today.
- **Request body limit:** `request_body max_size 6MB` on `/api` is the outer guard. The backend
  enforces the real per-route limits (below) and Caddy's must stay at or above the largest.

### Client IPs and `TRUSTED_PROXIES`

Caddy adds `X-Forwarded-For`, and the backend only trusts it from addresses listed in
`TRUSTED_PROXIES` (`backend/cmd/server/main.go`). Caddy runs on the host and the backend in a
container, so the backend sees every request coming from the compose network's gateway. With
`TRUSTED_PROXIES` empty, per-IP login rate limiting and the spray block treated all clients as one IP.

Fixed 2026-11-26: `TRUSTED_PROXIES=172.18.0.1` (the `simple-track_app-network` gateway) is set in
`~/simple-track/.env.vps` on the VPS, which the j-cicd agent uses for the compose env. Verify with
`docker inspect simple-track-backend-1 | grep TRUSTED`; the backend logs a warning at startup if it
is empty in production.

The subnet is pinned under `networks.app-network.ipam` in `deploy/docker-compose.vps.yml` (172.18.0.0/16, gateway
172.18.0.1, matching `TRUSTED_PROXIES`), so change the two together. To check the live network:
`docker network inspect simple-track_app-network --format '{{range .IPAM.Config}}{{.Gateway}}{{end}}'`.

## nginx

nginx is **not** just a build tool: it is the runtime web server inside the frontend image.

- `frontend/Dockerfile` is multi-stage: a Node stage runs `npm run build` (with
  `VITE_API_BASE=/api`), then the `dist/` output is copied into `nginxinc/nginx-unprivileged`,
  which listens on **port 3000**.
- Config is `frontend/nginx.conf`. It has no proxying, only static serving and cache headers:
  - SPA fallback: unknown paths return `index.html`.
  - `/index.html`: `Cache-Control: no-cache`, so browsers pick up a new build's hashed assets.
  - `/assets/*`: cached for a year, `immutable`; a missing chunk is a real 404, not the HTML shell.
  - `/version.json`: `no-store`. Written by the j-cicd `stamp-version` step with the commit hash.
  - `Strict-Transport-Security` on every response. nginx only inherits `add_header` into a
    location that sets none of its own, so the locations repeat it.
- No gzip in nginx; Caddy compresses.
- `/setup/<token>` (one-time account setup links) has `access_log off`: the token is a credential
  until used. The access log format (`noreferer`) leaves out `$http_referer`, since that page's
  asset requests would carry the token as Referer (Caddy also sends `Referrer-Policy:
  no-referrer` under `/setup/*`). Caddy keeps no access log, and the backend logs route patterns
  only (`cmd/server/requestlog.go`), so the token isn't logged anywhere. The API takes it in
  request bodies, never in URLs.

Local dev uses neither: Vite serves the frontend on :3000 and proxies `/api` to the backend.

## Backend

Go (gin + gorm) in `backend/`, image `ghcr.io/jackgraver/st-backend`. Listens on `:8080`
(`/health` for health checks). Config comes from env vars (see `deploy/docker-compose.vps.yml`);
production refuses insecure settings (non-HTTPS CORS origins, dev auth bypass).
The schema lives in `backend/migrations/` and the server refuses to start while any are pending.
Migrations are named by creation time, not numbered, so parallel branches don't collide, and one that
merges late is applied after newer ones. `backend-test` checks that this gives the same schema as
running them in file order (`TestLandedThenNew`).
The image also ships `/app/migrate`, which j-cicd's VPS agent runs as the `pre_swap` step
(`docker compose run --rm --no-deps migrate /app/migrate up`, in backend's new image, before the
container is replaced). `migrate` is a compose service of its own (profile `tools`, so `up` never
starts it) and the only one with `DATABASE_OWNER_URL`; `deploy/agent.yaml` (the agent spec j-cicd
ships with every release, `deploy.agent_spec`) names it with `pre_swap.service: migrate` and
`image_from: backend`, and maps each image to its compose service. Change those there, in the same
PR as the code; the copies in the VPS agent config only apply to releases from before the spec.

**Old code on the new schema.** Between `pre_swap` and the container swap (about 2 s) the old
backend runs against the migrated database. When a migration adds, drops or retypes a column, each
prepared `SELECT *` on that table that a pooled connection has cached fails once with
`cached plan must not change result type` (SQLSTATE `0A000`) and the request returns 500; pgx then
drops the statement and the next run works. This is accepted (simple-track-198): the SPA retries
most failed reads (`shouldRetryQuery`), a failed write rolls back whole, and the new container
starts with fresh connections. A retry on the server can't be per statement, because the error
aborts the request's transaction, and a pgx mode that doesn't cache statements (`DescribeExec`)
costs a round trip and a parse on every query. In dev the same 500s show up once after
`migrate up` under a running backend. Queries that name a dropped column, or can't read its new
type, fail for the whole window, not once.

- **HTTP server** (`cmd/server/serve.go`): read-header 5 s, read 30 s, write 45 s, idle 120 s.
  On SIGTERM it stops accepting connections, lets in-flight requests finish for up to 25 s,
  then closes the DB pool. `stop_grace_period: 30s` on the backend service gives it that time
  (Docker's default is 10 s).
- **Hardening middleware** (`cmd/server/hardening.go`, first in the chain): every response gets
  `Cache-Control: no-store`; request bodies are capped at 1 MiB, with larger limits per route
  in `bodyLimits` (5 MiB for the Renpho weight import, which also caps rows). Over the limit:
  413 when `Content-Length` says so, otherwise the read fails and binding returns 400.
- **CORS** (`corsMiddleware`, same file) allows only the origins in `CORS_ORIGINS` (required in
  production: `APP_ORIGIN`). There's no default: unset means same-origin only, and requests with
  any other `Origin` get 403. The SPA always calls the API on its own origin (Caddy in prod, the
  Vite proxy in dev and for `dev phone`).
- **Connection pool** (`internal/database/pool.go`, `Open` in `database.go`): a pgxpool, handed to
  gorm as a `*sql.DB` that keeps no idle connections of its own. The server keeps 10 connections
  open and warm (opened at startup), grows on demand to 20, and closes connections above 10 one
  by one after 5 min idle; every connection is recycled after 24 h plus up to 4 h jitter.
  The warm floor exists because a page load sends ~15 parallel requests, and opening that many
  Postgres connections at once (fork + SCRAM auth each) queued on the VPS CPU for 200-350 ms
  (simple-track-154). The long lifetime exists because Postgres loads table metadata and plans
  statements per connection: recycled every 30 min, they were nearly always cold, and a one-row query took
  30 ms instead of 1 (simple-track-78). The dev/ops tools on the owner DSN keep none warm. Override with
  `DB_MIN_CONNS`, `DB_MAX_OPEN_CONNS`, `DB_CONN_MAX_LIFETIME`, `DB_CONN_MAX_IDLE_TIME`.
  `db.pool` logs the pool every minute: at info when a burst outgrew the warm connections (a
  request found no idle one, or extras closed as idle).

## Logging

The server logs structured records through `slog` (`backend/internal/logx`): JSON in production,
text in dev, to stderr (Docker captures it and handles rotation). `LOG_FORMAT` (`json`/`text`) and `LOG_LEVEL`
(`debug`/`info`/`warn`/`error`) override the defaults; the stdlib `log` package is routed through
the same logger.

- **One access-log line per request** (`event=http.request`, `cmd/server/requestlog.go`): `request_id`,
  `user_id`, `username`, `is_admin` (absent when not authenticated), `method`, `route`, `status`,
  `latency_ms`, `bytes`, `client_ip`, plus whatever the request attached along the way (`steps`, and
  `db_queries`, `db_ms`, `db_slowest_ms`, `db_conn_wait_ms`, `db_tx_ms`). Level follows the status (5xx
  error, 4xx warn, else info). Healthy `/health` probes are not logged.
- **Request ID**: the backend generates it (`logx.NewEvent`) and returns it as `X-Request-Id`; an inbound
  `X-Request-Id` is ignored, so Caddy needs no config. Use `logx.From(ctx)` for any log line inside a
  request and it carries the ID and user.
- **Wide events**: handlers add context with `logx.EventFrom(c).Step("name")` / `.Add(...)` instead of
  logging each sub-step; it all lands on the request's single line.
- **Never log** tokens, cookies, passwords, request bodies, query strings, the raw URL path (log the route
  pattern) or user data (workout, diet, money values). SQL is logged with placeholders, never values.
- **Per-statement detail on the line**: `db_repeated` (a statement shape run 3+ times in one request, with
  `count` and total `ms`: the N+1 signal; always attached when present) and `db_calls` (the 8 slowest
  statements as `{n, sql, ms, rows}`, `n` being their position in the request). `db_calls` appears when the
  request ran 5+ statements or 50ms+ of query time; `LOG_DB_CALLS=always|never` overrides (read at startup). Shapes ignore
  `IN` list length.
- Slow statements (`DB_SLOW_QUERY`, default 200ms) log `event=db.slow_query`; `LOG_DB_QUERIES=true`
  logs every statement at debug level.

## Postgres

`postgres:16-alpine` with the `postgres_data` volume. Pre-deploy backups are in `~/backups` on the
VPS; rollbacks never revert the database.

### Database roles

Three roles; the first two have their own connection strings:

| Role | Env var | Used by | Can |
|---|---|---|---|
| owner (`POSTGRES_USER`, `simpletracker`; a superuser in the postgres image) | `DATABASE_OWNER_URL` | `/app/migrate` (pre_swap, `migrate` service); in dev also devseed, devuser, e2eseed, pgweb, `dev test` | everything; owns every table |
| `simpletrack_app` | `DATABASE_URL_PRODUCTION` (`DATABASE_URL` in dev/e2e) | the server | `SELECT/INSERT/UPDATE/DELETE` on tables, `USAGE/SELECT` on sequences, read-only `schema_migrations`; no DDL, no `TRUNCATE`, no ownership, no `BYPASSRLS` |
| `simpletrack_readonly` | none (local socket in the Postgres container) | `./bin/dev prod:query`, `prod:schema` | `SELECT` on tables, across all users (`BYPASSRLS`), except `users.password` and `user_setup_tokens` |

- The app role exists so row-level security (multi-user project) applies to the server: RLS
  doesn't apply to table owners or superusers. In production the server **refuses to start**
  if its role is a superuser, has `BYPASSRLS` or owns a table (`database.CheckAppRole`); in
  development it logs a warning.
- Migration `0010_app_role.sql` creates the role `NOLOGIN` with no password, grants, and
  `ALTER DEFAULT PRIVILEGES` so tables later migrations create are granted automatically. It also
  sets `statement_timeout = 15s` and `idle_in_transaction_session_timeout = 30s` on the role
  (cluster-wide; the owner has neither, so migrations aren't limited).
- **Password:** `APP_DB_PASSWORD` in `~/simple-track/.env.vps`, interpolated into
  `DATABASE_URL_PRODUCTION`. `migrate up` checks whether that DSN can log in and, if not, sets
  `LOGIN` and the password on the role (sent as a SCRAM verifier, never in a migration). So
  rotating it is: change `APP_DB_PASSWORD`, run a backend deploy (or `migrate up` by hand), and
  restart the backend. Use hex (`openssl rand -hex 24`): it goes into a URL unescaped.
- The owner's credentials are only in the `migrate` service's environment, which exists just
  for the length of the pre_swap, so the backend container never holds them (simple-track-79).
- Dev (`dev/env.sh`) and the e2e suite (`e2e/infra/postgres.ts`) use the same split, with fixed
  local passwords. The e2e build's `/__e2e/reset` uses its own owner connection, since
  `TRUNCATE ... RESTART IDENTITY` needs ownership.
- `simpletrack_readonly` (migration `0056_readonly_role.sql`) has `LOGIN` but no password, so it only
  works where `pg_hba.conf` trusts the connection: inside the Postgres container. `prod:query` and `prod:schema` get
  there with ssh + `docker exec`. Its missing write privileges are the safeguard; read-only
  transactions and the 15s `statement_timeout` are role defaults a query could change. New tables are
  readable automatically, but a new `users` column needs `GRANT SELECT (col) ON users TO
  simpletrack_readonly` (`TestReadonlyRole` fails without it), and a new table holding secrets
  needs a `REVOKE`.

## Multi-user data model

Family accounts, no open sign-up: the admin creates accounts. Every personal row belongs to one user
and nobody else can read or change it, unless the owner shared that module with them ("Sharing" below).

### Identity

- JWT claims gain the user ID (`uid`). Tokens without it are rejected (users sign in again once).
- `AuthMiddleware` puts the user (ID, admin flag) on the request context. Code reads it with
  `auth.UserID(ctx)` / `auth.MustUser(ctx)`. A missing user is a 401, never a default user.
- The dev-token bypass resolves to the `dev` user's real ID.

### Per-request database handle

Every request that touches user data runs its queries through one handle that already knows the
user:

```
middleware: tx := db.Begin(); tx.Exec("SELECT set_config('app.user_id', ?, true)", uid)
            ctx = database.WithTx(ctx, tx)          // commit on success, rollback on error/panic
repos:      database.From(ctx).Where(...)...        // never the global
```

- `set_config(..., true)` is transaction-local, so the user can't leak to the next request that
  reuses the pooled connection. This is the reason for the per-request transaction.
- Begin lazily on first `From(ctx)` so requests that never hit the DB don't hold a connection.
- Never make external HTTP calls (media/food lookup) while holding the request transaction.
  Those endpoints fetch first, then write.
- A URL a user types is only fetched through `upstream.WebClient`: it checks the address each
  connection resolves to (redirects included) against private networks and caps time and size.
  `diet/restaurants/site` caps pixels and re-encodes images on top, so nothing from a site is
  stored or served as it came. Restaurant covers
  live in Postgres (`restaurant_covers`, about 100 KB each) so they're in the backups; move to
  object storage if photos ever number in the thousands.
- Nested `db.Transaction(...)` inside a request becomes a savepoint; existing code keeps working.

### Ownership

Three kinds of table:

| Kind | Tables | Rule |
|---|---|---|
| **Owned** | days, plans, meals, planned_meals, saved_meals, body_weight_logs, step_logs, water_logs, drink_size_presets, grocery_items, investment_accounts, workout_logs, workout_programs, workout_plans, user_profiles (1:1), water_settings (1:1), plus new per-user tables (user_media, exercise settings, personal account-type room) | `user_id bigint NOT NULL REFERENCES users`, visible/writable only by that user |
| **Owned children** | day_logs, meal_items, saved_meal_items, logged_exercises, logged_sets, cardios, account_balances, investment_deposits, workout_plan_days, workout_plan_exercises | Also carry `user_id`, enforced equal to the parent's with a composite FK `(parent_id, user_id) -> parent(id, user_id)` (parent gets a `UNIQUE (id, user_id)`). Each query filters its own table without joining to the parent. |
| **Shared catalog** | foods, composite_foods, composite_food_items, exercises, investment_account_types (rules part), investment_contribution_rules, media_items (catalog part) | Everyone reads. Anyone signed in can add (`created_by` = them). Creator or admin can edit. **Only admin deletes.** |

- Per-date and per-name uniques on owned tables become `(user_id, ...)`. `client_id` uniques
  become `(user_id, client_id)` and idempotency lookups filter by user.
- Lookups by ID return **404**, not 403, for rows the user can't see.
- App code still filters explicitly (`database.Owned(ctx)` scope, inserts set `UserID` from ctx).
  RLS is the backstop, not a replacement: module tests run on SQLite where RLS doesn't exist,
  and explicit filters keep queries readable.

### Row-level security (RLS)

Postgres enforces the ownership rule on every query, so a query that forgets its filter still
sees only the caller's rows.

```sql
ALTER TABLE water_logs ENABLE ROW LEVEL SECURITY;
CREATE POLICY owner ON water_logs
  USING      (user_id = current_setting('app.user_id', true)::bigint)
  WITH CHECK (user_id = current_setting('app.user_id', true)::bigint);
```

- No `app.user_id` set -> the setting is NULL -> no rows match. Mistakes hide data, they don't leak it.
- Catalog tables: SELECT for all, INSERT with `created_by` = caller, UPDATE for creator or admin,
  DELETE for admin (`app.is_admin`, set by the middleware alongside `app.user_id`).
- **RLS doesn't apply to the table owner or superusers.** The server connects as a separate
  login role (`simpletrack_app`: no ownership, no `BYPASSRLS`, only DML grants). Migrations,
  devseed, e2eseed and devuser keep the owner role; seeds set `user_id` explicitly.
- A test fails if any table in `public` (except `schema_migrations` and `users`) lacks RLS.
- Cross-user tests must run on Postgres (`TEST_DATABASE_URL`, as `dev test` sets it), since
  SQLite has no RLS.

### Accounts

- `users.is_admin`. The owner's account is the admin (set by migration from the existing user).
- `users.token_version` (in the JWT, checked by the middleware) so a password reset or a disabled
  account (`users.disabled_at`) signs that user out everywhere. Today a JWT can't be revoked.
- `auth_events` audit log: logins (ok/failed), setup-link created/used, user created/disabled,
  password changed. Admin can view it.
- Admin creates a user with a username only (no password). The server returns a **one-time setup
  link** (`/setup/<token>`, valid 48 h). The admin texts it; no email anywhere.
- Opening the link lets the user set a password and signs them in. The same mechanism does
  password resets (admin generates a new link).
- `user_setup_tokens(user_id, token_hash, purpose, expires_at, used_at)`. Store only a hash;
  single use; creating a new link revokes older unused ones.
- A user with no password can't log in. Login protection (`login_protection.go`) also covers
  the setup endpoint.
- Passkeys (WebAuthn) are a later add-on; the setup link becomes how a first passkey is registered.

### Feature toggles

Per-user switches for whole modules (diet, grocery, finances, media). Gym, weight, steps, profile
and the account pages are core: always on. Admins have every feature.

- **Registry** (`internal/features`): each feature's default. `users.feature_overrides` (jsonb)
  holds only a user's differences, so changing a default reaches everyone without an override.
- **Enforced at mount**: `module.Mount` gives each module's `Register` a group behind
  `auth.Gate(db, feature)`. The gate reuses the `users` row loaded on every request, so a change
  applies on the next request; off gives 403 `code: "feature_disabled"`. Inside a route:
  `auth.HasFeature(ctx, key)`.
- **Route snapshot** (`cmd/server/testdata/routes.golden`): every route with who may call it,
  found by sending requests; a missing or wrong gate shows as a diff (`-update-routes` to accept).
- **SPA** (cosmetic only): `/auth/me` returns the list; `featureRoutes(key, [...])` in
  `router/routes.ts` sets `meta.feature`, the guard redirects to `/gym` and the nav hides it.
  Every response carries `X-Features`; a mismatch or a `feature_disabled` 403 re-reads `/auth/me`.
- **Admin**: Settings → Users → Features (Default / On / Off), audited as `feature_changed`.
- **Adding one**: a `Key` in `features.All`, its modules' rows in `CreateFeatures`, regenerate the SPA keys
  (`go test ./internal/features -run TestFrontendFeatureKeys -update`), its paths in
  `router/routes.test.ts` and a `featureRoutes` group.
- Not handled: outbox writes queued before a feature was switched off get the 403 on replay.

### Sharing

Being built (simple-track-173). Opened so far: diet (water included), gym, media, tracking (weight,
steps) and finances. Other modules are still owner-only.

- **Grants** (`access_grants`): each module is a tree of parts, named by ltree paths (`diet`,
  `diet.plans`, `gym`, `gym.plans`, `tracking`, `finances`, `media`). That tree is the registry in
  `internal/sharing`, mirrored by the `sharing_nodes` table. A grant gives one person `read` or `write`
  (the `share_access` enum) on one node and everything under it. A module is shared only while
  its root has a grant. A grant on a part can only narrow that: the access to a node is the
  lowest grant on its path (`sharing.Resolve`). Parts can't be hidden yet (no `none`), so reading
  is module-wide. A new child part changes no grants, because it inherits its parent's. Only the
  owner writes grants, and the grantee can read them. There are no groups: grants go person to person.
  The old levels map to: view = read on the module; log = write on the module plus read on
  `<module>.plans`; manage and edit = write on the module.
- **Policies** compare `user_id = ANY (app_owners('<node>', '<access>'))`: the caller plus every
  owner whose grants give them that much there. The array is computed once per statement, so the
  user_id index still applies. `TestResolveMatchesSQL` checks that it agrees with `sharing.Resolve`.
- **Actor and owner**: the SPA names whose data a request is about in `X-Owner` (absent means
  your own). `database.Identity.UserID` stays the signed-in user, and RLS (`app.user_id`) always
  checks against them. `OwnerID` is set only after a check, and `Identity.Owner()` (`OwnerID`,
  else the user) is what `Owned`, the `Owner` stamp and `LockKey` use. Catalog `created_by` and
  "creator or admin" checks use `UserID`.
- **Owner in the SPA**: each person has their own QueryClient (`clientFor` in `api/queryClient.ts`),
  so keys don't carry an owner and one person's cache can't reach another's. It runs its query and
  mutation functions as that owner, and the api client sends `X-Owner` from that. A function that sends
  a second request after an `await` goes through `keepOwner()`. Outbox entries and drafts
  (`userKey(name, owner)`) carry the owner too. `meta.share` on a route names its module, `OwnerScope`
  gives the page the person picked for it (`ModuleOwnerSwitcher`, in memory only), and dialogs keep
  their opener's. Hide what changes data with `useShareAccess().can(node)`; a page that only changes
  data sets `meta.shareNeeds`, and `AccessGate` stands in for it. Something saved to the signed-in
  account (birth year, targets) shows only when `isOwn`. When a grant goes, the module returns to your own
  data with a toast.
- **Routes opt in** with `auth.Need(sharing.<Node>, sharing.Read|Write)`. Gate refuses `X-Owner` on a
  route without `Need` (403 `code: "not_shared"`), so routes are owner-only by default. `Need`
  refuses (same code, plus `node` and `access`) without enough access, or when either person has
  the feature off. `auth.CurrentOwner(ctx)` has the owner when it isn't the actor, with
  `Owner.Access(node)`. The routes snapshot's last column is `owner` or `<node>:<access>` for each route. Don't send `X-Owner` to
  `/auth` or `/admin`.
- **API** (`internal/core/share`, mounted at `/sharing`, core): `GET /people` (other live
  accounts with their features), `GET|PUT /grants` (`{grantee_id, node, access}`, where access is
  `read`, `write` or `inherit`, which removes the grant. Removing a module's grant removes its parts'
  grants. A part's grant must narrow its parent's: wider is refused, and equal is stored as inherit.
  Incoming grants say whether they're `active`), and `/grocery` (list
  and invites, `POST /invites`, `POST /invites/:list_id/accept`, `DELETE /invites/:list_id` to
  decline, `DELETE /members/:user_id` to cancel an invite, `POST /leave`). Grocery needs Diet on
  for both people. Every change is an `auth_events` row (`grant_changed`, `grocery_*`).
- **Opening a module**: its routes get `Need`, and each owned table's `owner` policy becomes
  `share_read` plus `share_write` on the node the table belongs to. Log tables get
  `logged_by` (who logged it for the owner, NULL when the owner did), set by the
  `stamp_logged_by()` trigger and never by the app. A handler that needs more than its route in
  some cases calls `auth.NeedMore` (diet's "log and save to library" needs write on `diet.plans`).
- **Diet**: `diet` has `meals`, `meal_items`, `day_logs`, `water_logs` and checking off planned
  meals. `diet.plans` has plans, planned meals, saved meals, recipes, drink presets and changes to `days`. Reading
  a day creates its `days` row, and an owner with no plan gets an undated default one, so a
  viewer may insert those two. A quick-entry food stays private to its creator unless a meal the
  caller can see uses it. Catalog food routes need write on `diet` and act as the signed-in user.
- **Gym**: `gym` has workout logs and what's in them (log plans, log blocks, exercises, sets,
  cardio) and exercise settings. `gym.plans` has programs and routines, with their days, blocks and
  exercises. Opening a day creates its log, log plans and the blocks copied from its
  routines, so a viewer may insert those. A viewer's read skips re-copying an untouched log's
  blocks after the routine changed (`auth.Can`); the next person who can write syncs it.
  Catalog exercise routes need write on `gym`.
- **Media**: `media` has the library: saves (`user_media`), comparisons and ranking moves.
  Catalog search needs read (it marks the owner's saves), and saving needs write, which adds any
  new catalog entry as the signed-in user. External lookups and catalog edits stay owner-only.
- **Tracking**: `tracking` has `body_weight_logs` and `step_logs` (both with `logged_by`). Write
  covers logging a day, deleting a weigh-in and the Renpho import. The profile (`/tracking/profile`) stays owner-only.
- **Finances**: everything is on `finances` (accounts, balances, transactions, room figures), with
  no parts. Contribution types and limits stay a catalog (editing them needs write on `finances`
  and acts as the signed-in user); room figures and the birth year behind them are the owner's.
  A day's balance is replaced in place, so `account_balances.logged_by` is restamped on every
  write (`restamp_logged_by()`), not kept from the first. Finances is off by default, so both
  people need it turned on.
- **Features**: a grant only works while both people have the module's feature on. This is
  checked in the app, not in RLS (feature defaults live in code). A grant whose owner has the
  feature off is dormant, never deleted.
- **Grocery** is shared by joining a list (`grocery_lists`, `grocery_list_members`), not by
  grants. Any accepted member invites, the invitee accepts, and everyone in the list sees every
  member's items (`app_grocery_members()`). A user is in at most one list. The list dissolves
  when nobody would be left sharing it.
  Items keep their adder's `user_id` (sent as `added_by`). Any member reads, ticks, moves and
  deletes any item. Inserts are only ever the caller's own, and a trigger stops `user_id` changing.
  The grocery service scopes with `onList` instead of `Owned`, so the list, dedupe on add,
  parse matching and suggestions all cover every member's items. The routes stay owner-only:
  the list is always the signed-in user's, with no `X-Owner`. A member who leaves takes their
  items and their history with them.
- **Policy helpers** that don't depend on the row (`app_owners`, `app_grocery_members`,
  `app_grocery_list_id(s)`) are called as scalar subqueries, `(SELECT public.app_owners(...))`, so they
  run once per statement rather than once per row. `TestPoliciesCallHelpersOnce` checks every policy.
- **Settings > Sharing** (`frontend/src/pages/settings/sharing`) edits grants per person and
  manages the grocery list. It reads the parts from `frontend/src/api/sharing/parts.gen.ts`,
  generated from `sharing.All` (`TestFrontendParts` fails when they differ; rerun it with
  `-update`). devseed adds `alice` and `sam` (password = username) with grants both ways and a
  grocery list, so the page and the shared views have data in dev.

### Backend modules

`backend/internal/core/` is grouped by domain, not by layer:

- One package per domain with its routes, handlers, services and models: `diet` (+ `water`,
  `grocery`), `workout` (+ `weight`, `steps`, `profile`, `missed`), `money`, `media`, `auth`.
  Other sub-packages only along real boundaries (`media/lookup`, `auth/accounts`) or to break
  cycles (`auth/models`, `workout/models`, `media/mediatype`); `workout/repository` stays because
  services that validate or combine calls sit on top of it.
- `auth` is what every request needs (the gate, the signed-in user, tokens, audit writes);
  `auth/accounts` is sign-in, own profile and password, setup links and the admin routes.
  `accounts` imports `auth`, never the other way round.
- Each package exports `Register(group)`; `cmd/server`'s `CreateFeatures` lists every module
  with its prefix and feature (not auth: its sign-in routes are public). Handlers are plain
  unexported funcs; services take `ctx` and use `database.From(ctx)`. A real dependency (media
  lookup, auth limiters) is built once in `Register`.
- A service function must do something: validate, combine calls, convert input or shape a result.
  For a plain read or write the handler calls the repository function directly.
- Shared request helpers: `internal/api/` (`apierr`, `query`, `days`, `benchmark`, `ratelimit`).
- Third-party JSON APIs go through `internal/upstream`: one `Client` per provider (timeout, rate
  limit, retries, circuit breaker, errors without the API key) and a `Cache` of parsed results in
  front, which also answers with expired entries while the provider is down. All of it is in
  memory, per process. Search results nobody picked are never stored in the database (provider
  terms, partial coverage). `Client` is for fixed hosts; URLs a user typed go through
  `upstream.WebClient`. Routes that use either get `ratelimit.PerUser`.
- Media lookup lists its providers per type in `lookup.NewService`, preferred first; the next one
  is asked when one fails. `LOOKUP_DISABLED=itunes,...` switches providers off.
- Moving a package doesn't move its URLs; the route snapshot catches any change.

### What day it is

One rule for gym, diet, tracking and progress, on both sides: the day in the signed-in user's time
zone, starting at 4 a.m., so a workout or snack past midnight counts for the day before.

- The zone is `progress_settings.timezone`, or the server's (`TZ`) until the user saves one.
  `/auth/me` sends it to the SPA, which also applies it on saving the settings.
- Request code gets today from `internal/userday`, never from `clock.Now()`'s date. The SPA uses
  `frontend/src/utils/today.ts`, whose today changes on a tick (each minute, on focus) so the whole
  screen and what it sends agree.
- Gym, diet and tracking requests name the day they mean: `date=YYYY-MM-DD` (read with
  `days.FromQuery` or `days.Require`), or `month=YYYY-MM`. A missing or malformed one is a 400, never
  today. Page URLs keep `?offset=` (days before today), which the SPA turns into a day.
- When acting on someone else's data (sharing), the day is still the signed-in user's.
- `clock.Day` is a calendar day, sent as `"YYYY-MM-DD"` and stored in a `date` column, whatever the
  server's `TZ`. A policy that reads a column blocks changing its type, so such a migration drops and
  recreates the policy (`0061_diet_date_columns.sql`).
- In the SPA a day is a `Ymd` (`utils/day.ts`), not a `string`: `toYmd` checks one where it enters
  (URL, input), and `addDays`, `daysBetween`, `formatYmd` and `parseYmd` work on it. Never
  `new Date(day)`, which reads it as UTC.
- Money and media dates are plain calendar dates the user picks, stored as timestamps at the server's
  midnight; they don't follow the 4 a.m. rule, except that money's dates are optional and an empty one
  is this today.

### Time tracking

`internal/core/timetrack`, page `/time`, feature `time` (off by default). A `time_blocks` row is a
planned or a logged (`actual`) block in one of the user's categories.

- The plan and the log are separate: logging never edits the plan. A logged block may link to the planned
  one it fulfilled, and loses the link when that is deleted.
- Blocks of one kind never overlap, so totals add up to real hours. Two exclusion constraints enforce it;
  the service checks first only for a better message.
- Times are wall-clock (`timestamp` without a zone, `"2026-12-28T09:00"` on the wire), so a plan for 9:00
  stays at 9:00 wherever it's read. A block may cross the 4 a.m. day start (sleep) and then shows in both
  days, cut at the edge.

### Rules for new code

Enforced by tests (`internal/database/{guard,rules,ownerkit_pg}_test.go`,
`internal/api/apierr/rules_test.go`, `internal/userday/guard_test.go`, `cmd/devseed/main_pg_test.go`,
`migrations/migrations_test.go`):
`database.From(ctx)` instead of `GetDB()` in request code; RLS and a NOT NULL `user_id` FK on every
table; request DTOs instead of gorm models; `Omit(clause.Associations)` on writes; advisory locks
through `database.XactLock`; no raw errors in 500s; owned preloads scoped; `Select("*")` writes omit
`user_id`; Postgres tests through `pgtest`; devseed fills every table; no GRANTs in migrations; days
from `userday`, not from the clock or `time.Local`.

Enforced by ESLint (`frontend/eslint/noDayAsMoment.js`): no `new Date(day)`, `Date.parse(day)` or
`toISOString().slice(0, 10)`. It needs types, so it only sees days typed `Ymd`.

Not enforced:
- Per-user uniques on every owned table.
- Two-user test per endpoint: Alice's data, Bob's token. Bob gets 404 or an empty list, never Alice's rows.
  Bob can't create a child under Alice's parent.
- Update `internal/e2e/seed` and `cmd/devuser` when a table they use changes.
- Security-sensitive code (auth, tokens, RLS policies, roles) gets a `/code-review` pass before
  the PR is marked ready.

### Future: sharing

Not scheduled. Keep it cheap by keeping visibility in one place (`database.Owned(ctx)` and the RLS
policy). Sharing later is: `groups`, `group_members(role)`, `group_invites(code, expires)`,
a nullable `group_id` on tables that should be shareable, and the rule becomes
`user_id = me OR group_id IN (my groups)`. Don't add `group_id` columns now.

### Gotchas


- **The server is `simpletrack_app`, not the owner**. It can't `TRUNCATE`, restart
  sequences, run DDL or write `schema_migrations`. Anything needing that belongs in a migration or
  a tool on `DATABASE_OWNER_URL` (`database.ConnectOwner`). The e2e build's `/__e2e/reset` already
  has its own owner pool. psql/pgweb as the owner bypass RLS, so to see what the app sees use
  `SET ROLE simpletrack_app` plus `set_config('app.user_id', ...)`.
- **Roles are cluster-wide, migrations per database**. Tests and e2e migrate many databases on
  one server at once, so a migration that touches roles must be idempotent and survive a
  concurrent run in another database (see `0010_app_role.sql`). In tests, act as the app with
  `SET ROLE simpletrack_app` on a single `*sql.Conn`. Role settings like `statement_timeout`
  only apply at login, not after `SET ROLE`.
- **The app role has `statement_timeout = 15s` and `idle_in_transaction_session_timeout = 30s`**
 . The per-request transaction must not stay open across slow work (external lookups,
  e2e holds): after 30 s idle in a transaction Postgres kills the session.
- **One failed statement aborts the request's transaction**. On Postgres, every query after
  a failed one fails too. Code that recovers from a SQL error must run the failing statement in
  a savepoint (`database.CreateInSavepoint`, or its own `db.Transaction`). SQLite module tests and
  e2e fault injection don't show this; Postgres tests do.
- **Locks live until the request ends**. A repository's `Transaction` inside a request is a
  savepoint, so its row and advisory locks are released at the request's commit, not when the
  block returns.
- **`dev test` points `TEST_DATABASE_URL` at the owner role** (`dev/env.sh`), since the app role can't
  create databases. It is the `postgres` database, the same one for every checkout: `pgtest` guards
  its shared templates with advisory locks, and those only work within one database.
- **FK checks bypass RLS**. A plain `REFERENCES parent (id)` accepts another user's parent
  ID. Children and anything pointing at an owned row use a composite FK on `(id, user_id)`.
- **gorm soft delete is an UPDATE**, so catalog "only admin deletes" needs the
  `catalog_guard` trigger, not just a DELETE policy.
- **Scopes don't reach preloads**: `Preload("X", database.Owned(ctx))`. RLS hides the rest. The
  rules test flags a bare `Preload` of anything but a catalog relation.
- **Postgres tests skip without `TEST_DATABASE_URL`** but fail with `TEST_DATABASE_REQUIRED=1`
  (CI). New Postgres tests use `internal/database/pgtest` or `twousers`, never their own skip.
- **RLS + `RETURNING`**. An INSERT whose new row fails the table's SELECT policy errors if
  it has `RETURNING`, and gorm's `Create` always adds `RETURNING id`. For write-only tables
  (`auth_events`: anyone inserts, only the admin reads) insert with a raw `INSERT` instead.
- **Acting as the app role in tests**. A gorm pool whose DSN has
  `options=-c role=simpletrack_app` runs every connection as the app role (the test superuser may
  assume it even though it's NOLOGIN), so whole HTTP flows run under RLS. See
  `auth/accounts/accounts_pg_test.go`.
- **Writes that must survive a 4xx/5xx** go through `database.Always`. Success audit rows
  don't: they belong in the request transaction so they roll back with the change.
- **Child tables with no ID of their own need the same care**. `workout_plan_days` and
  `workout_plan_exercises` have composite primary keys and no `id`, so they pointed at `workout_plans`
  with no FK at all; 0017 adds composite FKs and deletes orphans. Updates by hand-built rows
  (`Save`) rewrite `user_id` and can turn into an insert when a concurrent soft delete leaves 0
  rows: use explicit `Select(...).Updates` plus `database.Affected`.
- **`Save` with `Select("*")` writes `user_id` too**. Updating a row you built by hand (the
  Renpho import's replace-all-columns) would set a zero `user_id`; add `Omit("user_id")`.
  `CreateInSavepoint` omits associations now.
- **Parent plus children, no nested writes**. `Create(&meal)` with `Items` filled writes the
  items through the association, which the rules test forbids (a nested food would be written
  too). Create the parent with `Omit(clause.Associations)`, then the items as their own batch with
  the parent's ID (`createMealTx`). Check any ID in the body that points at another table (a
  food, a recipe) is one the caller may use: FK checks bypass RLS.

## Frontend data layer

TanStack Query, with optimistic writes through `frontend/src/api/optimistic.ts`. Kept over a sync
engine: cache plus optimistic mutations give most of the speed for a fraction of the cost.

- **Client ids.** Rows a user creates optimistically get a `client_id uuid` from `newClientId()`
  (`api/ids.ts`), with a `(user_id, client_id)` unique on the table. A create can be replayed
  and a pending row has a stable key. Primary keys stay bigint.
- **Retries.** Mutations default to `retry: 0`; only idempotent writes opt in (client_id
  creates, date upserts, PATCH/PUT). Deletes treat 404 as success. Queries never retry 4xx.
- **Day-scoped keys use absolute dates** (`YYYY-MM-DD`), and a mutation carries its target in
  its variables, so a write that settles after the user swiped to another day still patches the
  right one.
- **Failures.** Gym sets and water stay visible marked "Didn't save" with an inline retry
  (`mark` mode). Every other optimistic write rolls back with a Retry toast. Pending state comes
  from `useMutationState`, never from cache data, and optimistic rows dim instead of spinning.
- **Ordering.** Writes to one entity run one after another through the helper's `scope(vars)`,
  a promise chain per scope id. TanStack's own `scope` is fixed per `useMutation` instance, so it
  can't do this. The cache patch still applies at once.
- `queryClient.clear()` runs on logout and on the 401 redirect, so the next user never sees
  stale data.

### Live sync

An open app is told when something it shows was changed by someone else (or on another device) over
server-sent events: one `GET /events` stream per visible tab. Only the grocery list uses it so far.

- **A signal only names a topic** (`grocery`). The app refetches that topic's queries through the
  normal API (`frontend/src/api/liveSync.ts`), so row-level security still decides what it sees.
- **Signals may be lost.** The app refetches whenever the stream opens, so nothing is stored or resent.
- **Hidden tabs** disconnect after 30 seconds. A quick return finds the stream still open and refetches
  nothing; a later one reconnects. So the grocery query's own refetch on focus is off.
- **Publishing** (`backend/internal/events`): a write route has `events.Publishes(events.Grocery)`, or
  code calls `events.Changed(ctx, topic)`. The topic finds its audience in the request transaction and
  the signal goes out after the commit (`database.AfterCommit`); earlier, clients would refetch the
  old data. It never waits on a client or fails the request.
- **The event hub is in memory**, which works because there is one backend container.
- **The stream** replaces the server's read and write timeouts with its own, holds no database
  connection, and is closed first on shutdown so a deploy doesn't wait for it. It ends after 10
  minutes, so the reconnect goes through `auth.Gate` again. `Cache-Control: no-transform` stops Caddy
  compressing it.
- **Own writes come first:** a refetch for a signal waits while optimistic writes to the same query
  are pending (`refetchWhenSettled`).

To add a topic: a `Topic` in `events/topics.go` with the SQL function that returns its audience,
`Publishes` on its write routes, and its query keys in `TOPIC_KEYS`.

## Build and deploy

`j-cicd` (`.cicd.yaml`) builds clean from `main`, runs vet/tests/lint/e2e, pushes both images to
GHCR, and has the VPS agent pull and restart the compose stack. `deploy.compose_file` sends the
release's `deploy/docker-compose.vps.yml` with each deploy, so compose changes ship through `main` like code,
and a rollback restores the compose file that went with its images (the copy at the path in the agent's
config only fixes the compose project directory). It then checks
`https://st.jackgraver.ca/version.json` for the new commit.

Steps that need more than the checkout: `backend-test` runs `dev/ci/backend-test.sh`, which starts
a throwaway `postgres:16-alpine` container (random localhost port, tmpfs) and runs the Go tests
with `TEST_DATABASE_REQUIRED=1`, so the Postgres-only tests (RLS, two-user, migrations) fail
instead of skipping; `e2e` has its own container (`e2e/infra`). Both need Docker on the build host.
`frontend-test` installs Playwright's Chromium for the Storybook stories, which run as browser tests.
`backend-vulncheck` (`govulncheck`) and `frontend-audit` (`npm audit`) need the network.
