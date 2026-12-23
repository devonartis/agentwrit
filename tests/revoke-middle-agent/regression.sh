#!/usr/bin/env bash
# Cancelling an agent stops what it handed on. Builds the binaries and starts and stops
# its own broker on 18091. Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
REVMID_EVIDENCE_DIR="$out" uv run --no-project tests/revoke-middle-agent/live.py binary | tail -1
