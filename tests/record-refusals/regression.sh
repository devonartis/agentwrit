#!/usr/bin/env bash
# Every refusal of an app or its agents is recorded with a name. Builds the
# binaries and starts and stops its own broker on 18210. Writes no files in the
# repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
REFUSALS_EVIDENCE_DIR="$out" uv run --no-project tests/record-refusals/live.py binary | tail -1
