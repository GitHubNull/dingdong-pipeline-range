#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOG_DIR="$ROOT/tmp/logs"
mkdir -p "$LOG_DIR"

echo "[1/3] Go vet (test module)..."
(cd "$ROOT/test" && go vet ./...)

echo "[2/3] Go tests with -race..."
GO_TEST_LOG="$LOG_DIR/go-test.log"
(cd "$ROOT/test" && go test -race -count=1 -v ./... >"$GO_TEST_LOG" 2>&1) || {
  tail -n 80 "$GO_TEST_LOG"
  echo "TEST_FAIL: see $GO_TEST_LOG"
  exit 1
}
grep -E '^(=== RUN|--- (PASS|FAIL)|PASS|FAIL|ok)' "$GO_TEST_LOG" || true

echo "[3/3] Frontend unit tests + production build..."
pnpm --dir "$ROOT/src/frontend" test
pnpm --dir "$ROOT/src/frontend" build

echo "TEST_OK: all Go and frontend checks passed"
