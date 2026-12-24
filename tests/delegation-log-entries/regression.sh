#!/usr/bin/env bash
# The audit log shows a whole hand-off and finds it from either agent. Builds the
# binaries and starts and stops its own broker on 18218, with an outside service on
# 18219. Writes no files in the repo besides bin/. With the argument "container" it
# runs the image instead; live.py says how to delete what that leaves.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
HANDOFF_EVIDENCE_DIR="$out" uv run --no-project tests/delegation-log-entries/live.py "${1:-binary}" | tail -1
