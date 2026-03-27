#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

BINARY_NAME="promp"
OUTPUT_WINDOWS="releases/latest/windows/${BINARY_NAME}.exe"
OUTPUT_LINUX="releases/latest/linux/${BINARY_NAME}"

echo "Building for windows/amd64 -> ${OUTPUT_WINDOWS}"
echo "Building for linux/amd64   -> ${OUTPUT_LINUX}"

# ビルドを並列実行
GOOS=windows GOARCH=amd64 go build -o "${OUTPUT_WINDOWS}" . &
PID_WINDOWS=$!

GOOS=linux GOARCH=amd64 go build -o "${OUTPUT_LINUX}" . &
PID_LINUX=$!

# 両方の終了を待つ
EXIT_CODE=0

wait "$PID_WINDOWS" || { echo "Build failed: windows/amd64" >&2; EXIT_CODE=1; }
wait "$PID_LINUX"   || { echo "Build failed: linux/amd64" >&2;   EXIT_CODE=1; }

if [ "$EXIT_CODE" -ne 0 ]; then
    exit "$EXIT_CODE"
fi

echo "Done."
