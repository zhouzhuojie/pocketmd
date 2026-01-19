#!/usr/bin/env bash
set -euo pipefail

# Dev watch runner for mise.
# Requires watchexec (mise watch uses it under the hood).
# Watches Go/templates/static assets and restarts the server when sources change.

watch_args=(
  --on-busy-update=queue
  --print-events
  --timings
  --watch .
  --exts go,templ,css,js,ico
  --ignore 'render/*_templ.go'
  --ignore render/static_assets.go
  --ignore 'render/static/*.*.*'
  --ignore 'tmp/**'
)

exec mise watch "${watch_args[@]}" dev:serve
