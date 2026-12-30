#!/usr/bin/env bash
# `npm run lint`: ESLint, checking only files that changed since they last passed.
# The Tailwind rules also depend on src/style.css and the installed plugins, which ESLint doesn't
# track, so the cache is only used while those are the same. day/no-day-as-moment reads types from other
# files, so a cached pass can be stale too. The pipeline lints without a cache.
set -euo pipefail
cd "$(dirname "$0")"
key="$(cat src/style.css package-lock.json | sha256sum | cut -c1-16)"
exec npx eslint . --cache --cache-strategy content --cache-location "node_modules/.cache/eslint/$key" "$@"
