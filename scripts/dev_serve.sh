#!/usr/bin/env bash
set -euo pipefail

project_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$project_root"

mkdir -p ./tmp
pid_file="./tmp/dev.pid"
port="${POCKETMD_DEV_PORT:-8090}"
log_file="${POCKETMD_DEV_LOG:-}"
wait_ready="${POCKETMD_DEV_WAIT:-0}"

# Stop the previous dev server if we started it.
if [[ -f "$pid_file" ]]; then
  old_pid="$(cat "$pid_file" || true)"
  if [[ -n "${old_pid:-}" ]] && kill -0 "$old_pid" 2>/dev/null; then
    kill "$old_pid" 2>/dev/null || true
    for _ in $(seq 1 20); do
      if kill -0 "$old_pid" 2>/dev/null; then
        sleep 0.1
      else
        break
      fi
    done
  fi
  rm -f "$pid_file"
fi

# Stop any process still bound to the port (best-effort).
if command -v lsof >/dev/null 2>&1; then
  if lsof -t -i:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
    lsof -t -i:"$port" -sTCP:LISTEN | xargs -r kill || true
  fi
fi

# Build and start the dev server in the background so the watcher can continue.
go build -o ./tmp/main ./examples/seeding/main.go
if [[ -n "$log_file" ]]; then
  ./tmp/main serve >"$log_file" 2>&1 &
else
  ./tmp/main serve &
fi
echo $! > "$pid_file"

if [[ "$wait_ready" == "1" ]]; then
  ready=0
  for _ in $(seq 1 30); do
    if command -v curl >/dev/null 2>&1; then
      if curl -fsS "http://localhost:${port}/pocketmd/posts" >/dev/null 2>&1; then
        ready=1
        break
      fi
    fi
    sleep 1
  done
  if [[ "$ready" -ne 1 ]]; then
    echo "Dev server failed to start"
    if [[ -n "$log_file" ]]; then
      tail -n 200 "$log_file" || true
    fi
    exit 1
  fi
fi
