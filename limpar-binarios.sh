#!/usr/bin/env bash
# Remove binarios ELF gerados por `go build` antes de commitar.
set -euo pipefail
cd "$(dirname "$0")"
find . -type f -exec sh -c 'head -c4 "$1" | grep -q ELF && rm -v "$1"' _ {} \;
