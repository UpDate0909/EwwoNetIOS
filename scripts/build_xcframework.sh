#!/usr/bin/env bash
set -euo pipefail

# Must be executed on macOS with Xcode Command Line Tools installed.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="$ROOT/build/EwwoCore.xcframework"
mkdir -p "$ROOT/build"

pushd "$ROOT/go" >/dev/null
go test -count=1 ./...
gomobile bind -target=ios -iosversion=16.0 -o "$OUT" ./ioscore
popd >/dev/null

echo "BUILT: $OUT"
