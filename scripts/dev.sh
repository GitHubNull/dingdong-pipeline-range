#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOG_DIR="$ROOT/tmp/logs"
BACKEND_LOG="$LOG_DIR/backend-dev.log"
mkdir -p "$LOG_DIR"

cleanup() {
  if [ -n "${BACKEND_PID:-}" ] && kill -0 "$BACKEND_PID" 2>/dev/null; then
    kill "$BACKEND_PID" 2>/dev/null || true
    wait "$BACKEND_PID" 2>/dev/null || true
  fi
}
trap cleanup EXIT INT TERM

echo "Starting backend on http://127.0.0.1:18090 (log: $BACKEND_LOG)..."
(
  cd "$ROOT/src/backend"
  exec go run . serve --host 127.0.0.1 --port 18090 >"$BACKEND_LOG" 2>&1
) &
BACKEND_PID=$!

for _ in $(seq 1 50); do
  if curl -fsS http://127.0.0.1:18090/api/lab/health >/dev/null 2>&1; then
    break
  fi
  sleep 0.2
done

echo "Starting Vite dev server on http://127.0.0.1:15190 (proxying /api and /mcp to 18090)..."
pnpm --dir "$ROOT/src/frontend" dev
