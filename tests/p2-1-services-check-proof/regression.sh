#!/usr/bin/env bash
# P2-1 regression: a service accepts an agent token only with the agent's proof, and the
# AA_PUBLIC_URL rule. Builds the binaries and starts and stops its own broker on 18085
# (the test service uses 18086). Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
P21_EVIDENCE_DIR="$out" uv run --no-project tests/p2-1-services-check-proof/live.py binary | tail -1
