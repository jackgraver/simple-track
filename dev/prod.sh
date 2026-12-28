# shellcheck shell=bash
# Sourced by scripts that read the production database.

# Single-quotes $1 for any POSIX shell (printf %q emits bash-only $'...').
quote() { printf "'%s'" "${1//\'/\'\\\'\'}"; }

# Runs the sh script $1 inside the prod Postgres container. Stdin is passed through to it.
in_prod_postgres() {
  local on_vps='set -eu
id="$(docker ps -q --filter label=com.docker.compose.project=simple-track --filter label=com.docker.compose.service=postgres)"
[ -n "$id" ] || { echo "the prod postgres container is not running" >&2; exit 1; }
exec docker exec -i "$id" sh -c '"$(quote "$1")"
  ssh -T -o BatchMode=yes -o ConnectTimeout=10 st-vps "sh -c $(quote "$on_vps")"
}
