#!/usr/bin/env bash
# The broker checks its saved audit log at every start and reports changes.
# Builds the binaries and v1.0.0 from git (needs the full history), and starts
# and stops its own broker on 18220. Writes no files in the repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
CHECKSTART_EVIDENCE_DIR="$out" uv run --no-project tests/audit-check-at-start/live.py binary | tail -1
