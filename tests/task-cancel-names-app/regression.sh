#!/usr/bin/env bash
# Cancelling a task names the app, and stops only that app's agents. Builds the
# binaries and starts and stops its own broker on 18200. Writes no files in the
# repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
TASKAPP_EVIDENCE_DIR="$out" uv run --no-project tests/task-cancel-names-app/live.py binary | tail -1
