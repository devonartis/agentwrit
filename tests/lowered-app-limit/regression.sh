#!/usr/bin/env bash
# A lowered app limit reaches agents that are already running, when they renew and
# when they hand access on. Builds the binaries and starts and stops its own broker
# on 18290, with an outside service on 18291. Writes no files in the repo besides
# bin/. With the argument "container" it runs the image instead; live.py says how to
# delete what that leaves.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
LOWERED_EVIDENCE_DIR="$out" uv run --no-project tests/lowered-app-limit/live.py "${1:-binary}" | tail -1
