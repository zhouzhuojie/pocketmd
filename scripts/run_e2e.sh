#!/usr/bin/env bash
set -euo pipefail

lsof -t -i:8090 -sTCP:LISTEN | xargs -r kill || true
rm -rf ./tmp
mise exec -- go build -o ./tmp/main ./examples/seeding/main.go
./tmp/main serve >/tmp/pocketmd-e2e.log 2>&1 &
SERVER_PID=$!

cleanup() {
  kill "$SERVER_PID" >/dev/null 2>&1 || true
}
trap cleanup EXIT

ready=0
for _ in $(seq 1 30); do
  if curl -fsS http://localhost:8090/pocketmd/posts >/dev/null; then
    ready=1
    break
  fi
  sleep 1
done

if [ "$ready" -ne 1 ]; then
  echo "Dev server failed to start"
  tail -n 200 /tmp/pocketmd-e2e.log || true
  exit 1
fi

if [ "${CI:-}" = "true" ]; then
  npx -y -p playwright@1.57.0 playwright install --with-deps chromium
else
  npx -y -p playwright@1.57.0 playwright install chromium
fi
NODE_PATH=$(npx -y -p playwright@1.57.0 node -e "const path=require('path'); const bin=(process.env.PATH||'').split(':').find(p=>p.includes('_npx')); console.log(path.resolve(bin,'..'));")
export NODE_PATH
npx -y -p playwright@1.57.0 node test/browser_test.js
