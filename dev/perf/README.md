# Performance baselines

Everything needed to measure the app before and after a change. Results go in the j-task ticket the
work belongs to, not in this repo.

## The perf stack

`./bin/dev perf:up` builds this checkout's production images and runs them behind Caddy (compression, HTTPS,
`/api` split as in `deploy/Caddyfile`), on a Postgres of its own with `pg_stat_statements` and the
[large seed](#the-large-seed). It shares nothing with the dev stack or the shared dev Postgres, picks
random free ports, and takes about a minute the first time.

```
uptime                              # wait for a quiet machine; the scripts print the load too
./bin/dev perf:up
./bin/dev perf:api --runs 5         # per-route p50/p95, query count, response size
./bin/dev perf:pages --runs 5       # throttled cold page loads
./bin/dev perf:top-queries reset && ./bin/dev perf:pages && ./bin/dev perf:top-queries
./bin/dev perf:bundle               # chunk sizes and what fills them (needs no stack)
./bin/dev perf:down                 # removes containers, volumes and images
```

`perf:api` and `perf:pages` print a markdown table with the median over the runs and the range in
brackets. Treat a difference smaller than the range as noise. `--only <text>` limits the routes and
`--json <file>` keeps every run. They need `npm ci` in `frontend/` for Playwright.

After a code change, run `perf:up` again: it rebuilds the images and keeps the data. After a day has
passed, or to change the seed, run `perf:down` first, so the history still ends today.

### No-build mode (sandboxed agents)

Where Docker can't build images (the j-box sandbox), `./bin/dev perf:up --no-build` builds the Go
binaries and Vite `dist` on the host into the gitignored `dev/perf/build/` and runs them in the stock
images the sandbox allows (`postgres:16-alpine` for backend/migrate, `caddy:2-alpine` for the
frontend). It needs `npm ci` in `frontend/`; `perf:down` removes the build directory too. The normal
`perf:up` path is unchanged.

Page timings are not comparable with image-build baselines: static files are served by Caddy with a
config mirroring `frontend/nginx.conf` instead of nginx, and the binaries and frontend are built with
the host Go and Node instead of the Dockerfile toolchains. `perf:api` and `perf:top-queries` are
the same in kind. Exact nginx fidelity would need approval to pull `nginxinc/nginx-unprivileged`.

## What each one measures

**`perf:api`** sends one request at a time straight to the backend and reads latency, query count and size
from the server's access log. "Most repeated" is how often one statement ran within a single request
(an N+1 shows up here). It's about cost per request; for behaviour under load use k6.

**`perf:pages`** loads each page in a new browser context (empty cache, signed in) at 390x844 with slow 4G
(150 ms, 1.6 Mbps down) and 4x CPU throttling, the conditions of the first gym baseline (2026-11-23).

- FCP is the first paint of the page itself: nothing renders until the router has resolved.
- "JS KB by LCP" is what arrived before the page was up. "JS KB total" adds the chunks preloaded for
  other pages, which start once the page has its code and data. "Settled" includes them.
- "/auth/me done" and "First data request" show how long data waits for the session check and for code.
- `--save-data` reports a Save-Data connection, on which the app skips those preloads, so comparing with
  and without it gives their cost.
- `--calls` lists every API request with its timing.

**`perf:bundle`** builds the frontend and reports chunk sizes. The pipeline runs it with `--check`, which fails
when the JS every page loads is over the budget set in `bundle.mjs`.

**`perf:top-queries`** ranks statements by total time since the last `reset`. Run a page mix in between, or
the ranking only reflects whatever you happened to call. `./bin/dev db:top-queries` does the same for the
dev database, once the shared container has been recreated with the setting in `dev/postgres`.

Absolute times come from a fast desktop with a warm cache. The VPS is far slower, most of all on routes with
many queries: in December 2026 `/workout/logs/previous` took 27 ms here and 339 ms there (p50). So compare
query counts, sizes and ratios between runs from the same machine, and get real latencies from production's own
request log with `j-mon routes -ssh st-vps -since -7d backend`.

## The large seed

`devseed -large` (`backend/cmd/devseed/large.go`) adds two years of generated gym, diet, tracking and media
history to the dev user; finance is left out. Densities follow the production row counts of December 2026
(eight exercises per session, three to four items per meal), but every day is logged: about twice
production's sets, five times its meal items and ten times its media. `./bin/dev db:seed-large` adds it to a dev database instead.
It refuses `APP_ENV=production` and any database that isn't on this machine.
