# P0-3 session end: Regression (devflow step 10)

| | |
|---|---|
| **Who** | Release gate, running the project's own regression and smoke scripts. |
| **What** | After the session-end change, re-run every older test suite that has a runner, plus the core smoke test, against freshly started brokers. |
| **Why** | If an older suite breaks, the change damaged something that used to work: agents could no longer join or renew, or revocation stopped working. |
| **How to run** | From the repo root: build `bin/broker`, `bin/awrit`, `bin/edsign`; start a fresh broker (empty database, new key, new random secret); run `./scripts/gates.sh regression` with `BROKER_URL` and `AA_ADMIN_SECRET` pointing at it, then `scripts/smoke/core-contract.sh`. Repeat the runner and smoke test against a fresh container. |
| **Expected** | Every runner passes and smoke passes, on the bare binary and in a container. |

**Commit:** `202417e` (16 Dec 2026).

| Check | Result |
|---|---|
| `gates.sh regression`: `f00` runner (kept on the test machine, not in this repo; starts its own brokers, bare binary then container; includes SEC-L2b) | PASS |
| `gates.sh regression`: `remove-admin-launch-tokens` runner, bare binary | PASS, 32 passed, 0 failed |
| `gates.sh regression` summary | 2 runners passed, 0 failed |
| `remove-admin-launch-tokens` runner, container | PASS, 32 passed, 0 failed |
| `core-contract.sh`, bare binary | PASS, 10 of 10 |
| `core-contract.sh`, container | PASS, 10 of 10 |

Also on `202417e`, a fresh container with `AA_MAX_SESSION_TTL=120`: a first token asked for 600 s got 120 s, renewing it answered 403 "session limit reached; register again" while the token stayed valid, and a 60 s token renewed with the same session id.

**Verdict: PASS**
