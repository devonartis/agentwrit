#!/usr/bin/env bash
# A sign-up refused while its app is removed or narrowed leaves one refusal and
# no success. Builds the binaries and starts and stops its own broker on 18279.
# Writes no files in the repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
REFUSED_EVIDENCE_DIR="$out" uv run --no-project tests/refused-sign-up-leaves-nothing/live.py binary | tail -1
