# Regression and smoke, NEW-APP-N1

- **Who:** The developer, before the change is merged.
- **What:** Re-run the earlier test suites and the basic end-to-end check against the changed broker, first as a container and then as the bare program, each on a fresh, empty broker.
- **Why:** A limit added for one request must not stop apps signing in, agents joining, tokens being renewed, cancelled or handed to a helper. If it did, every user would be broken by a security fix.
- **How to run:** `./scripts/gates.sh regression` and `./scripts/smoke/core-contract.sh` against a running broker (`BROKER_URL`, `AA_ADMIN_SECRET`); the earlier sign-in story P04-S7 through `tests/p0-4-admin-app-renewal/env.sh`, whose helper this change touched.
- **Expected:** Every check passes.

Run on 16 Dec 2026, commit `974f79c`.

| Check | Container | Bare program |
|---|---|---|
| Earlier suite `remove-admin-launch-tokens` | 32 passed, 0 failed | 32 passed, 0 failed |
| Smoke (`core-contract.sh`, 10 checks) | PASS | PASS |
| P04-S7: expired app sign-in refused (401), new sign-in accepted (201, 60-second limit) | PASS | PASS |

`gates.sh regression` ran two suite runners and both passed. The second (`f00`) is a local runner from unfinished work that is not part of this repository; it starts its own brokers in both modes and passed all 82 of its checks. Other test folders have no regression runner and were not run.

**Verdict: PASS.**
