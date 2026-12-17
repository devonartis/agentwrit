#!/usr/bin/env bash
# Source once before running the protect-develop-main stories:
#   source ./tests/protect-develop-main/env.sh
#
# The stories never touch GitHub. They commit in a throwaway clone and push to a throwaway
# local bare "remote", so a refused push proves nothing moved and an allowed one cannot
# reach the public repo.

REPO_ROOT="$(git rev-parse --show-toplevel)"
PDM_TEST_DIR="${TMPDIR:-/tmp}/protect-develop-main-test"
PDM_REMOTE="$PDM_TEST_DIR/remote.git"
PDM_CLONE="$PDM_TEST_DIR/clone"

export REPO_ROOT PDM_TEST_DIR PDM_REMOTE PDM_CLONE
