#!/usr/bin/env bash
# The audit log names the token each renewal replaced. Builds the binaries and
# starts and stops its own broker on 18219. Writes no files in the repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
RENEWNAMES_EVIDENCE_DIR="$out" uv run --no-project tests/renewal-names-old-token/live.py binary | tail -1
