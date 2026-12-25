#!/usr/bin/env bash
# Starts a freshly unpacked download in an empty folder, the way a new user
# would, and checks that the dashboard and the gate answer.
# Usage: scripts/smoke-test.sh path/to/tkngate[.exe]
set -euo pipefail

binary=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
work=$(mktemp -d)
cp "$binary" "$work/"
cd "$work"
program=./$(basename "$binary")
export HOME=$work USERPROFILE=$work
export TKNGATE_MASTER_KEY=0123456789abcdef0123456789abcdef # throwaway

"$program" version
"$program" serve > serve.log 2>&1 &
pid=$!
trap 'kill $pid 2>/dev/null || true' EXIT

for _ in $(seq 1 60); do
  curl -sf http://127.0.0.1:7478/healthz > /dev/null && break
  kill -0 $pid 2>/dev/null || { cat serve.log; echo "tkngate stopped by itself"; exit 1; }
  sleep 1
done

check() { # name, expected status, curl arguments
  local got
  got=$(curl -s -o /dev/null -w '%{http_code}' "${@:3}") || true
  if [ "$got" != "$2" ]; then
    cat serve.log
    echo "FAIL $1: got $got, expected $2"
    exit 1
  fi
  echo "ok   $1"
}
check "dashboard opens" 200 http://127.0.0.1:7478/
check "dashboard needs the master key" 401 http://127.0.0.1:7478/api/v1/overview
check "dashboard accepts the master key" 200 -H "Authorization: Bearer $TKNGATE_MASTER_KEY" http://127.0.0.1:7478/api/v1/overview
check "requests without a key are blocked" 401 -d '{"model":"gpt-4o","messages":[]}' http://127.0.0.1:7477/v1/chat/completions

test -f tkngate.yaml
echo "ok   settings file created"
"$program" auth generate --name smoke --limit 1 > key.log 2>&1
grep -q 'tkngate-sk-' key.log
echo "ok   agent key created"
