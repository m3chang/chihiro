#!/usr/bin/env bash
# Build chihiro for Linux amd64.
set -euo pipefail
cd "$(dirname "$0")"

CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
	go build -trimpath -ldflags "-s -w" -o chihiro .

echo "built: $(pwd)/chihiro"
