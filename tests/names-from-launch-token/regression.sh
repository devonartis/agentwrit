#!/usr/bin/env bash
# Task names come from the launch token. Builds the binaries and starts and stops its own
# broker on 18085 (the test service uses 18086). Writes no files in the repo.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
NAMES_EVIDENCE_DIR="$out" uv run --no-project tests/names-from-launch-token/live.py binary | tail -1
