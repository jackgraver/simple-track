# shellcheck shell=bash
# Sourced by bin/dev. Gives every checkout (main repo or git worktree) its own
# "slot" so several dev stacks can run side by side without colliding:
#
#   slot 0 = main checkout (default ports), slot N = a worktree (ports + N*100)
#
# Slots are leased, not permanent: a worktree gets the lowest free number, and the number
# comes back once its stack stops (see _dev_slot), so numbers stay small instead of climbing
# with every new worktree. Leases live in $DEV_STATE/leases ("<slot> <epoch> <path>" per line).

export DEV_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export DEV_STATE="${XDG_STATE_HOME:-$HOME/.local/state}/simple-track-dev"
mkdir -p "$DEV_STATE" "${XDG_CONFIG_HOME:-$HOME/.config}/process-compose"  # latter silences a process-compose debug warning

# A slot is "held" while its stack is running (live process-compose socket) or while it was
# resolved less than DEV_SLOT_GRACE seconds ago (covers the gap between `dev env`/`dev start`
# resolving a slot and the stack coming up, and keeps two simultaneous starts apart).
DEV_SLOT_GRACE="${DEV_SLOT_GRACE:-90}"

_dev_slot_running() {
  local sock="${XDG_RUNTIME_DIR:-/tmp}/simple-track-dev-$1.sock"
  [[ -S "$sock" ]] && PC_SOCKET_PATH="$sock" timeout 3 process-compose -U project state >/dev/null 2>&1
}

_dev_slot() {
  local root="$1" git_dir common_dir
  git_dir="$(git -C "$root" rev-parse --absolute-git-dir)"
  common_dir="$(cd "$root" && cd "$(git rev-parse --git-common-dir)" && pwd)"
  if [[ "$git_dir" == "$common_dir" ]]; then
    echo 0
    return
  fi
  (
    flock 9
    local file="$DEV_STATE/leases" tmp slot ts path n now own=""
    now="$(date +%s)"
    [[ -f "$file" ]] || : > "$file"
    # Drop leases whose worktree is gone, or whose stack is stopped and past the grace period.
    tmp="$(mktemp)"
    while read -r slot ts path; do
      [[ -d "$path" ]] || continue
      if [[ "$path" == "$root" ]]; then
        # Our own lease: keep the number while it is fresh or running (stable for this checkout).
        if (( now - ts < DEV_SLOT_GRACE )) || _dev_slot_running "$slot"; then own="$slot"; fi
      elif (( now - ts >= DEV_SLOT_GRACE )) && ! _dev_slot_running "$slot"; then
        continue
      fi
      [[ "$path" == "$root" && -z "$own" ]] && continue
      echo "$slot $ts $path"
    done < "$file" > "$tmp"
    slot="$own"
    if [[ -z "$slot" ]]; then
      # Lowest number not leased and not running (a running stack with no lease is still taken).
      n=1
      while awk -v s="$n" '$1 == s { found = 1 } END { exit !found }' "$tmp" || _dev_slot_running "$n"; do
        n=$((n + 1))
      done
      slot=$n
    fi
    # (Re)write our lease with a fresh timestamp.
    { awk -v r="$root" '{ p = $0; sub(/^[0-9]+ [0-9]+ /, "", p); if (p != r) print }' "$tmp"
      echo "$slot $now $root"; } > "$tmp.new"
    mv "$tmp.new" "$file"
    rm -f "$tmp"
    echo "$slot"
  ) 9> "$DEV_STATE/slots.lock"
}

export DEV_SLOT="$(_dev_slot "$ROOT")"
_off=$((DEV_SLOT * 100))

export DEV_FRONTEND_PORT=$((3000 + _off))
export DEV_BACKEND_PORT=$((8080 + _off))
export DEV_PGWEB_PORT=$((8081 + _off))
export DEV_FRONTEND_URL="http://localhost:$DEV_FRONTEND_PORT"
export DEV_BACKEND_URL="http://127.0.0.1:$DEV_BACKEND_PORT"
# Shared by every slot: `dev phone` serves whichever checkout last ran it on this fixed port.
export DEV_PHONE_PORT="${DEV_PHONE_PORT:-2999}"

# One Postgres serves every checkout (dev/postgres), each with its own database, so neither the
# port nor the data depends on the slot. Not 5432+N*100: checkouts from before this used those.
export DEV_PG_PORT=5430
if [[ "$DEV_SLOT" == 0 ]]; then
  export DEV_DB_NAME="simpletracker_dev"
else
  # Folder name for people, path hash for uniqueness.
  _name="$(basename "$DEV_ROOT" | tr '[:upper:]' '[:lower:]' | tr -cs 'a-z0-9\n' _ | cut -c1-40)"
  export DEV_DB_NAME="dev_${_name}_$(printf %s "$DEV_ROOT" | sha1sum | cut -c1-6)"
  unset _name
fi

# process-compose control API: per-slot unix socket (its TCP default is 8080).
export PC_SOCKET_PATH="${XDG_RUNTIME_DIR:-/tmp}/simple-track-dev-$DEV_SLOT.sock"
export PC_LOG_FILE="$DEV_STATE/process-compose-$DEV_SLOT.log"
# Don't let process-compose inject the root .env into processes.
export PC_DISABLE_DOTENV=1

# Backend (env vars take precedence over backend/.env).
export LISTEN_ADDR="0.0.0.0:$DEV_BACKEND_PORT"
# Two roles, as in production (docs/ARCHITECTURE.md, "Database roles"): the server connects as
# simpletrack_app (DML only, so RLS applies); migrate, devseed, devuser, tests and pgweb use the
# owner. `migrate up` gives simpletrack_app this password. Local-only, like postgres/postgres.
export DATABASE_URL="postgresql://simpletrack_app:simpletrack_app@localhost:$DEV_PG_PORT/$DEV_DB_NAME?sslmode=disable"
export DATABASE_OWNER_URL="postgresql://postgres:postgres@localhost:$DEV_PG_PORT/$DEV_DB_NAME?sslmode=disable"
# Backend tests create throwaway databases from here. The same database for every checkout, because
# pgtest guards its shared templates with advisory locks, which only work within one database.
export TEST_DATABASE_URL="${TEST_DATABASE_URL:-postgresql://postgres:postgres@localhost:$DEV_PG_PORT/postgres?sslmode=disable}"
# Also allow this machine's LAN addresses (phone testing via http://<lan-ip>:<port>).
# Override with DEV_LAN_HOST="ip1 ip2" (space separated); default is every private IPv4.
# The phone proxy's origins (http://<host>.local:$DEV_PHONE_PORT and the LAN IPs) are allowed too.
CORS_ORIGINS="http://localhost:$DEV_FRONTEND_PORT,http://127.0.0.1:$DEV_FRONTEND_PORT,http://$(hostname).local:$DEV_PHONE_PORT"
for _ip in ${DEV_LAN_HOST:-$(hostname -I 2>/dev/null)}; do
  case "$_ip" in
    10.*|192.168.*|172.1[6-9].*|172.2?.*|172.3[01].*)
      CORS_ORIGINS="$CORS_ORIGINS,http://$_ip:$DEV_FRONTEND_PORT,http://$_ip:$DEV_PHONE_PORT" ;;
  esac
done
unset _ip
export CORS_ORIGINS
export ALLOW_BYPASS=true
# One JWT secret for every slot, so a login survives `dev phone` switching checkouts behind the
# same origin (each backend/.env has its own random one, which this overrides).
_jwt="$DEV_STATE/jwt-secret"
[[ -s "$_jwt" ]] || (umask 077 && openssl rand -hex 32 > "$_jwt")
export JWT_SECRET="$(cat "$_jwt")"
unset _jwt
export DEV_AUTH_USER=dev
# Browser scripts sign in as dev once per context, all from 127.0.0.1, so the production limits
# (per username and per IP) would lock them out.
export LOGIN_RATE_LIMIT_MAX_USERNAME=10000
export LOGIN_RATE_LIMIT_MAX_IP=10000

# Frontend: vite proxies /api to this slot's backend.
export VITE_PROXY_TARGET="$DEV_BACKEND_URL"

unset _off
