#!/usr/bin/env bash
set -euo pipefail

rm -rf ./tmp
POCKETMD_DEV_LOG="/tmp/pocketmd-e2e.log" \
POCKETMD_DEV_WAIT=1 \
  bash scripts/dev_serve.sh

SERVER_PID="$(cat ./tmp/dev.pid)"
cleanup() {
  if [[ -n "${SERVER_PID:-}" ]]; then
    kill "$SERVER_PID" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

cd test

if [ -f package-lock.json ]; then
  npm ci --no-audit --no-fund
else
  npm install --no-audit --no-fund
fi

if [ "${CI:-}" = "true" ]; then
  npx playwright install --with-deps chromium
else
  npx playwright install chromium
fi

node browser_test.js
