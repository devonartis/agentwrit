#!/usr/bin/env bash
# Every permission in an audit entry can be read. Builds the binaries and starts and
# stops its own broker on 18115. Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
AUDITPERMS_EVIDENCE_DIR="$out" uv run --no-project tests/audit-permission-list/live.py binary | tail -1
