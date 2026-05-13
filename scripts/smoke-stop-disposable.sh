#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

export GOCACHE="$ROOT/.cache/go-build"
export GOMODCACHE="$ROOT/.cache/gomod"

mkdir -p "$GOCACHE" "$GOMODCACHE" "$ROOT/.cache/verify"

BIN="$ROOT/.cache/vibe-running-helper"
OUT="$ROOT/.cache/verify"
PORT="${VRH_SMOKE_PORT:-48991}"
SERVER_LOG="$OUT/disposable-server.log"

go build -o "$BIN" ./cmd/vibe-running-helper

server_pid="$(
  python3 -c 'import subprocess, sys; log = open(sys.argv[3], "ab"); p = subprocess.Popen([sys.executable, "-m", "http.server", sys.argv[1], "--bind", "127.0.0.1"], cwd=sys.argv[2], stdout=log, stderr=log, start_new_session=True, close_fds=True); print(p.pid)' "$PORT" "$ROOT" "$SERVER_LOG"
)"

cleanup() {
  if kill -0 "$server_pid" 2>/dev/null; then
    kill "$server_pid" 2>/dev/null || true
  fi
}
trap cleanup EXIT

for _ in {1..30}; do
  if ! kill -0 "$server_pid" 2>/dev/null; then
    echo "disposable server exited before inventory could see it" >&2
    sed -n '1,120p' "$SERVER_LOG" >&2 || true
    exit 1
  fi
  if "$BIN" list --json | grep -q "\"port\": $PORT"; then
    break
  fi
  sleep 0.2
done

"$BIN" list >"$OUT/disposable-list.txt"
"$BIN" plan-stop ":$PORT" >"$OUT/disposable-plan.txt"

if ! grep -q "$PORT" "$OUT/disposable-plan.txt"; then
  echo "disposable service did not appear in stop plan for port $PORT" >&2
  sed -n '1,120p' "$SERVER_LOG" >&2 || true
  exit 1
fi

"$BIN" stop --yes ":$PORT" >"$OUT/disposable-stop.txt"

for _ in {1..20}; do
  if ! "$BIN" list --json | grep -q "\"port\": $PORT"; then
    echo "smoke-stop-disposable ok"
    exit 0
  fi
  sleep 0.2
done

echo "disposable service port $PORT is still present after stop" >&2
sed -n '1,160p' "$OUT/disposable-stop.txt" >&2 || true
exit 1
