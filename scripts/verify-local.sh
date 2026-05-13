#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

export GOCACHE="$ROOT/.cache/go-build"
export GOMODCACHE="$ROOT/.cache/gomod"
export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

mkdir -p "$GOCACHE" "$GOMODCACHE"
mkdir -p "$ROOT/.cache/verify"

BIN="$ROOT/.cache/vibe-running-helper"
OUT="$ROOT/.cache/verify"

go test ./...
go build -o "$BIN" ./cmd/vibe-running-helper

"$BIN" list >"$OUT/list.txt"
"$BIN" list --json >"$OUT/list.json"

first_index="$(awk 'NR > 2 && $1 ~ /^[0-9]+$/ { print $1; exit }' "$OUT/list.txt")"
if [[ -n "${first_index}" ]]; then
  "$BIN" detail "$first_index" >"$OUT/detail.txt"
  "$BIN" plan-stop "$first_index" >"$OUT/plan-stop.txt"
  printf 'd %s\n\nx %s\np\n\n/ node\nc\nq\n' "$first_index" "$first_index" \
    | "$BIN" tui >"$OUT/tui-line-mode.txt"
  grep -q "vibe-running-helper TUI" "$OUT/tui-line-mode.txt"
fi

echo "verify-local ok"
