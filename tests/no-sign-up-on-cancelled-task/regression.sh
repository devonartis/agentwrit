#!/usr/bin/env bash
# An agent cannot sign up on a cancelled task and is told why. Builds the
# binaries and starts and stops its own broker on 18291. Writes no files in the
# repo besides bin/.
set -euo pipefail
cd "$(dirname "$0")/../.."
go build -o bin/broker ./cmd/broker
go build -o bin/awrit ./cmd/awrit
go build -o bin/edsign ./tests/sec-l2b/edsign
out="$(mktemp -d)"
NOSIGNUP_EVIDENCE_DIR="$out" uv run --no-project tests/no-sign-up-on-cancelled-task/live.py binary | tail -1
