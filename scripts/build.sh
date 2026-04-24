#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="$ROOT_DIR/dist"
BIN_NAME="cap-auto"

mkdir -p "$OUT_DIR"
cd "$ROOT_DIR"

go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o "$OUT_DIR/$BIN_NAME-linux-amd64" ./cmd/cap-auto

tar -C "$OUT_DIR" -czf "$OUT_DIR/$BIN_NAME-linux-amd64.tar.gz" "$BIN_NAME-linux-amd64"

printf 'Built artifacts:\n'
ls -lh "$OUT_DIR"
