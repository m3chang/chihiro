#!/usr/bin/env bash
# Cross-compile chihiro for Windows amd64 from Linux.
# Requires mingw-w64 (x86_64-w64-mingw32-gcc) because Fyne needs cgo.
set -euo pipefail
cd "$(dirname "$0")"

CC=${CC:-x86_64-w64-mingw32-gcc}
if ! command -v "$CC" >/dev/null; then
	echo "error: $CC not found; install mingw-w64-gcc" >&2
	exit 1
fi

# -H windowsgui: no console window on launch.
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC="$CC" \
	go build -trimpath -ldflags "-s -w -H windowsgui" -o chihiro.exe .

echo "built: $(pwd)/chihiro.exe"
