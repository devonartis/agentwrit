#!/usr/bin/env bash
# Delegation stays inside one app. Builds the binaries and starts and stops its own
# broker on 18089. Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
DELEG_EVIDENCE_DIR="$out" uv run --no-project tests/delegation-same-app/live.py binary | tail -1
