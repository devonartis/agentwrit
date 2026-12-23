#!/usr/bin/env bash
# Caller text stays set apart in audit entries. Builds the binaries and starts and stops
# its own broker on 18094. Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
AUDITTEXT_EVIDENCE_DIR="$out" uv run --no-project tests/audit-line-text/live.py binary | tail -1
