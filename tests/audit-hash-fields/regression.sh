#!/usr/bin/env bash
# Every audit entry has one meaning, and entries of earlier versions are sealed.
# Builds the binaries and two earlier brokers from git (needs the full history),
# and starts and stops its own broker on 18278. Writes no files in the repo
# besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
HASHFIELDS_EVIDENCE_DIR="$out" uv run --no-project tests/audit-hash-fields/live.py binary | tail -1
