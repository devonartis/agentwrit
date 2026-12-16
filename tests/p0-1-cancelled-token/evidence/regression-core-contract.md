# P0-1 regression — the core contract still holds

Who: The developer, checking that the fix broke nothing that already worked.

What: The same core-contract smoke test CI runs on every pull request (`scripts/smoke/core-contract.sh`), against the Docker broker built from this branch. It covers the everyday path: sign in, issue a token, check it, cancel it, refuse what must be refused. The project's regression gate (`./scripts/gates.sh regression`) found no runner of its own for earlier features on this branch; the only `regression.sh` it found belongs to the paused operator-route removal branch (an untracked draft that follows the working folder) and tests that other change, so it is not a regression check for P0-1.

Why: A fix to cancelling that quietly broke issuing, checking or normal cancelling would hurt every user, not only the ones hitting a locked database.

How to run: Start the Docker broker from the branch (`./scripts/stack_up.sh`), then run `./scripts/smoke/core-contract.sh` with the admin secret in the environment.

Expected: Every check in the script passes and the script ends with success.

## Test Output

=== L2.5 Core Contract Smoke ===
Broker: http://127.0.0.1:8080
  [1] PASS: health 200
  [2] PASS: admin authenticated
  [3] PASS: launch token issued
  [4] PASS: challenge nonce fetched
  [5] PASS: agent registered (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/06f7c491ed48aa43)
  [6] PASS: JWT structure valid (alg=EdDSA, kid, exp>iat, jti)
  [7] PASS: token validate accepted
  [8] PASS: agent revoked (spiffe://agentwrit.local/agent/smoke-orch/smoke-task/06f7c491ed48aa43)
  [9] PASS: revoked token rejected (valid=false)
  [10] PASS: out-of-scope registration denied (403)

L2.5 SMOKE: PASS
[script exit status: 0]

## Verdict

PASS — all 10 core-contract checks passed against the Docker broker built from this branch: sign-in, launch token, registration, token structure, validation, cancel (agent level), the cancelled token refused, and an out-of-scope registration refused. Together with the full unit suite (`go test ./...`, all packages green on this branch), nothing that worked before was broken.
