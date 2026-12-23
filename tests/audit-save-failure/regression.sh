#!/usr/bin/env bash
# Audit entries that cannot be saved are kept. Builds the binaries and starts and stops
# its own broker on 18093. Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
AUDITSAVE_EVIDENCE_DIR="$out" uv run --no-project tests/audit-save-failure/live.py binary | tail -1
