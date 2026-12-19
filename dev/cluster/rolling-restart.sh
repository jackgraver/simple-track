#!/usr/bin/env bash
# usage: rolling-restart.sh [drain-seconds] [stop|kill]
# Holds a steady k6 load on the cluster while restarting backend-1, then backend-2, the way a
# rolling deploy would, then prints per second which node served requests, failures and the
# slowest request. Exits non-zero when drain.js's thresholds fail.
# stop sends SIGTERM (graceful shutdown with SHUTDOWN_DRAIN_SEC); kill sends SIGKILL (a crash).
# Load settings pass through to loadtest/drain.js: RATE, WRITE_SHARE, DURATION.
set -euo pipefail
cd "$(dirname "$0")"

export SHUTDOWN_DRAIN_SEC=${1:-5}
mode=${2:-stop}
case $mode in stop | kill) ;; *) echo "mode must be stop or kill" >&2; exit 2 ;; esac
out=$(mktemp -d "${TMPDIR:-/tmp}/rolling-restart.XXXXXX")

# Recreates the backends only when SHUTDOWN_DRAIN_SEC changed since they were created.
docker compose up -d --wait backend-1 backend-2 >"$out/compose.log" 2>&1
caddy_health_interval=2
sleep $((caddy_health_interval + 1))

mark() { echo "$(date +%s) $*" >>"$out/events"; }

mise exec -- k6 run --quiet --out "csv=$out/requests.csv" -e DURATION="${DURATION:-75s}" \
	../../loadtest/drain.js >"$out/k6.log" 2>&1 &
k6_pid=$!
sleep 10

for node in backend-1 backend-2; do
	mark "$mode $node"
	if [[ $mode == kill ]]; then docker compose kill "$node" >/dev/null 2>&1; else docker compose stop "$node" >/dev/null 2>&1; fi
	mark "$node down"
	docker compose up -d --wait "$node" >/dev/null 2>&1
	mark "$node healthy (docker)"
	sleep $((caddy_health_interval + 1))
done
mark "restarts done"

k6_status=0
wait $k6_pid || k6_status=$?

sed -n '/THRESHOLDS/,/TOTAL RESULTS/p' "$out/k6.log" | grep -v -e 'TOTAL RESULTS' -e '^\s*$'

awk -v events="$out/events" -F, '
	NR == 1 { for (i = 1; i <= NF; i++) col[$i] = i; next }
	$col["group"] == "::setup" { next }
	{ t = $col["timestamp"]; if (!t0 || t < t0) t0 = t; if (t > tmax) tmax = t }
	$1 == "upstream_requests" { sub(/^upstream=/, "", $col["extra_tags"]); served[t, $col["extra_tags"]]++; nodes[$col["extra_tags"]] = 1 }
	$1 == "http_req_duration" && $3 > slowest[t] { slowest[t] = $3 }
	$1 == "http_reqs" {
		total++
		s = $col["status"]
		if (s == 0 || s >= 400) {
			failed++
			kind = s " " $col["method"] ($col["error_code"] != "" ? " (k6 error " $col["error_code"] ")" : "")
			by_kind[kind]++
			failed_at[t]++
		}
	}
	END {
		printf "\nrequests: %d, failed: %d\n", total, failed
		for (k in by_kind) printf "  %5d  %s\n", by_kind[k], k
		while ((getline line < events) > 0) {
			split(line, f, " "); sub(/^[0-9]+ /, "", line)
			at[f[1]] = (f[1] in at ? at[f[1]] "; " : "") line
			if (!first || f[1] < first) first = f[1]
			if (f[1] > last) last = f[1]
		}
		n = asorti(nodes, names)
		printf "\n%5s", "sec"; for (i = 1; i <= n; i++) printf " %10s", names[i]; printf " %7s %8s\n", "failed", "max ms"
		for (t = first - 2; t <= last + 2 && t <= tmax; t++) {
			printf "%5d", t - t0
			for (i = 1; i <= n; i++) printf " %10d", served[t, names[i]]
			printf " %7d %8d  %s\n", failed_at[t], slowest[t], at[t]
		}
	}
' "$out/requests.csv"

echo
echo "drain ${SHUTDOWN_DRAIN_SEC}s, $mode; raw output in $out"
exit "$k6_status"
