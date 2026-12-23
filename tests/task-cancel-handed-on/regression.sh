#!/usr/bin/env bash
# Cancelling a task also stops access handed on to its agents. Builds the
# binaries and starts and stops its own broker on 18190. Writes no files in the
# repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
TASKCANCEL_EVIDENCE_DIR="$out" uv run --no-project tests/task-cancel-handed-on/live.py binary | tail -1
