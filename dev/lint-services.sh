#!/usr/bin/env bash
# `dev start` waits for readiness probes and for one-shot steps (header "# One-shot") to exit 0.
set -uo pipefail
cd "$(dirname "$0")/services"
fail=0
for f in *.yaml; do
  probe=$(grep -c '^\s*readiness_probe:' "$f")
  if head -n1 "$f" | grep -q '^# One-shot'; then
    [[ $probe -eq 0 ]] || { echo "dev/services/$f: a one-shot step must not have a readiness_probe"; fail=1; }
    ! grep -q '^\s*restart:' "$f" || { echo "dev/services/$f: a one-shot step must not restart"; fail=1; }
  else
    [[ $probe -gt 0 ]] || { echo "dev/services/$f: a long-running service needs a readiness_probe (or start the file with '# One-shot')"; fail=1; }
  fi
  if grep -nE '^[^#]*(port:\s*[0-9]|--port[ =][0-9]|--listen=[0-9]|(localhost|127\.0\.0\.1):[0-9])' "$f"; then
    echo "dev/services/$f: literal port; use the \${DEV_*_PORT} variables from dev/env.sh"
    fail=1
  fi
done
exit $fail
