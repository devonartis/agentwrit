#!/usr/bin/env bash
# Removing an app also stops its agents. Builds the binaries and starts and stops
# its own broker on 18175. Writes no files in the repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
REMOVEDAGENTS_EVIDENCE_DIR="$out" uv run --no-project tests/removed-app-stops-agents/live.py binary | tail -1
