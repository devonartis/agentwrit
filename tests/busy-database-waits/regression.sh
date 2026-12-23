#!/usr/bin/env bash
# Removing and canceling while the broker is busy. Builds the binaries and starts
# and stops its own broker on 18180. Writes no files in the repo besides bin/.
# BUSY_MODE=container runs it against the container instead.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
out="$(mktemp -d)"
BUSY_EVIDENCE_DIR="$out" uv run --no-project tests/busy-database-waits/live.py "${BUSY_MODE:-binary}" | tail -1
