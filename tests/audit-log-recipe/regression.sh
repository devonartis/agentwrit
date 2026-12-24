#!/usr/bin/env bash
# Somebody outside checks the audit log with an exported file and the script.
# Builds the binaries and two earlier versions from git (needs the full
# history), and starts and stops its own broker on 18221. Writes no files in
# the repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
RECIPE_EVIDENCE_DIR="$out" uv run --no-project tests/audit-log-recipe/live.py binary | tail -1
