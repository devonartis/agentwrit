#!/usr/bin/env bash
# A removed app is cut off. Builds the binaries and starts and stops its own
# broker on 18085. Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
REMOVED_EVIDENCE_DIR="$out" uv run --no-project tests/removed-app/live.py binary | tail -1
