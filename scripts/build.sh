#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FRONTEND_DIR="$ROOT/src/frontend"
BACKEND_DIR="$ROOT/src/backend"
EMBED_DIST="$BACKEND_DIR/web/dist"
OUT_DIR="$ROOT/tmp/build"

echo "[1/4] Building frontend (vue-tsc + vite)..."
if [ ! -d "$FRONTEND_DIR/node_modules" ]; then
  pnpm --dir "$FRONTEND_DIR" install --frozen-lockfile
fi
pnpm --dir "$FRONTEND_DIR" build

echo "[2/4] Syncing frontend dist -> $EMBED_DIST..."
rm -rf "$EMBED_DIST"
mkdir -p "$EMBED_DIST"
cp -R "$FRONTEND_DIR/dist/." "$EMBED_DIST/"

echo "[3/4] Compiling single binary (linux/amd64 + windows/amd64)..."
mkdir -p "$OUT_DIR"
(
  cd "$BACKEND_DIR"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X dingdong-pipeline-range/backend/internal/buildinfo.Mode=prod" -o "$OUT_DIR/dingdong-pipeline-range" .
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -X dingdong-pipeline-range/backend/internal/buildinfo.Mode=prod" -o "$OUT_DIR/dingdong-pipeline-range.exe" .
)

echo "[4/4] Build artifacts:"
ls -lh "$OUT_DIR/dingdong-pipeline-range" "$OUT_DIR/dingdong-pipeline-range.exe"
echo "BUILD_OK: $OUT_DIR/dingdong-pipeline-range"
