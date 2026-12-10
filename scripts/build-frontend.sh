#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# The binding generator loads the Go package even on a clean checkout.
mkdir -p dist
if [[ ! -f dist/index.html ]]; then
    printf '%s\n' '<!doctype html><title>RevNotes build bootstrap</title>' > dist/index.html
fi
bun run bindings
bun run typecheck
bun run build:frontend
