#!/usr/bin/env bash
# Cancelling a chain stops the agent at its root. Builds the binaries and starts and stops
# its own broker on 18092. Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
REVROOT_EVIDENCE_DIR="$out" uv run --no-project tests/revoke-chain-root/live.py binary | tail -1
