# Load tests (k6)

[k6](https://grafana.com/docs/k6/latest/) scripts for the API. k6 is a mise tool, so run it
through `./bin/dev load` or `mise exec -- k6`.

Every script logs in once as `dev` in `setup()` and shares that session across virtual users,
since logging in per request would only measure the login limiter (and trip it). Traffic is a
weighted mix of the GET endpoints the app's pages call (`lib/api.js`) plus a share of
`PATCH /auth/me` that writes the profile colour back unchanged.

| script | shape | passes when |
|---|---|---|
| `smoke.js` | each endpoint once | every request is 200 |
| `load.js` | ramp to `RATE` req/s (default 50), hold for `HOLD` (default 1m) | under 1% failed, p95 < 300 ms, p99 < 1 s, no dropped iterations |
| `breakpoint.js` | ramp from 10 to `MAX_RATE` req/s (default 3000) over `DURATION` (default 3m) | stops as soon as failures pass 1% or p95 passes 500 ms; the rate it reached is the answer |
| `drain.js` | constant `RATE` req/s (default 200) for `DURATION` (default 75s), 30% writes | no failures, p99.9 < 250 ms, no dropped iterations |

Settings are k6 env vars (`-e RATE=100`); `WRITE_SHARE`, `MAX_VUS`, `USERNAME`/`PASSWORD` and
`BASE_URL` apply to all of them.

## Against the dev stack

```
./bin/dev start
./bin/dev load                       # smoke.js
./bin/dev load load -e RATE=200
./bin/dev load breakpoint
```

`dev load` points `BASE_URL` at this checkout's backend. The dev backend runs under air with dev
settings, so its numbers say little about production.

## Against the cluster lab

`dev/cluster` runs Caddy in front of two backends built as production images. The scripts default
to its URL, `https://localhost:8443/api`, and count which backend served each request (Caddy's
`X-Upstream` header):

```
cd dev/cluster && docker compose up -d --build --wait
mise exec -- k6 run -e RATE=300 ../../loadtest/load.js
```

`dev/cluster/rolling-restart.sh [drain-seconds] [stop|kill]` holds `drain.js` load while it
restarts backend-1 and then backend-2, as a rolling deploy would, and prints a per-second table
of which node served requests, failures and the slowest request next to each restart. It
recreates the backends when the drain setting changes.

```
./rolling-restart.sh 5        # graceful stop, 5 s drain (the cluster's default)
./rolling-restart.sh 0        # graceful stop, no drain
./rolling-restart.sh 5 kill   # SIGKILL: a crash, nothing to drain
```

k6, Caddy, both backends and Postgres share one machine here, so the numbers compare
configurations against each other rather than predict what the VPS can serve.
