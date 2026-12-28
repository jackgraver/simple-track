# shellcheck shell=bash
# Sourced by db:top-queries and perf:top-queries.
# top_queries <database> <psql command...> -- [total|mean|calls] [limit] | reset
#
# The extension lives in the `postgres` database (its statistics cover the whole server), so the
# app's own schema stays exactly what the migrations made it.
top_queries() {
  local db="$1" psql=() order limit
  shift
  while [[ "$1" != -- ]]; do psql+=("$1"); shift; done
  shift
  psql+=(-X -q -v ON_ERROR_STOP=1 -d postgres)

  if [[ "$("${psql[@]}" -At -c 'SHOW shared_preload_libraries')" != *pg_stat_statements* ]]; then
    echo "top-queries: this Postgres was started without pg_stat_statements." >&2
    echo "A container created before the setting was added keeps its old flags until it is recreated (dev/postgres)." >&2
    return 1
  fi
  "${psql[@]}" -c 'SET client_min_messages = warning' -c 'CREATE EXTENSION IF NOT EXISTS pg_stat_statements'

  case "${1:-total}" in
    reset)
      "${psql[@]}" -At -v db="$db" <<< "SELECT 'reset' FROM pg_stat_statements_reset(0, (SELECT oid FROM pg_database WHERE datname = :'db'), 0)"
      return ;;
    total) order=total_exec_time ;;
    mean) order=mean_exec_time ;;
    calls) order=calls ;;
    *) echo "usage: top-queries [total|mean|calls] [limit] | reset" >&2; return 2 ;;
  esac
  limit="${2:-15}"
  [[ "$limit" =~ ^[0-9]+$ ]] || { echo "top-queries: limit must be a number" >&2; return 2; }
  "${psql[@]}" -v db="$db" <<SQL
SELECT calls,
       round(total_exec_time::numeric, 1) AS total_ms,
       round((100 * total_exec_time / sum(total_exec_time) OVER ())::numeric, 1) AS pct,
       round(mean_exec_time::numeric, 3) AS mean_ms,
       round(max_exec_time::numeric, 1) AS max_ms,
       rows / calls AS rows_per_call,
       shared_blks_hit / calls AS blocks_per_call,
       left(regexp_replace(query, '\s+', ' ', 'g'), 150) AS query
FROM pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_database WHERE datname = :'db')
ORDER BY $order DESC
LIMIT $limit;
SQL
}
