# P0-2 — Only the Holder of the Agent's Key Can Renew, Release or Hand On Its Token: Live Test Evidence

**Published with the fix.** Kept private while the fix was open (security rule, 16 Dec 2026). The runs below used the private copy of this folder; the stories, `env.sh` and the test program are the same files, with paths changed to this folder.

## Run 2 on dd5c9e0 — the run that counts

**Date:** 2026-12-16 (21:54–22:03 UTC) · **Branch:** `fix/p0-2-key-bound-tokens` at `dd5c9e0` (includes `88a781b`, weak-key refusal) · **Previous version for T3/S16:** `b3dee2f` (the `develop` commit the branch was cut from)
**Brokers:** Container mode first (compose project `p02test`, published on 127.0.0.1:18082 only), then bare binary (`./bin/broker` on 127.0.0.1:18082). Each mode: fresh work folder, empty database, new signing key, new admin secret. Programs: `./bin/broker`, `./bin/awrit` built from dd5c9e0; the Python test program `client/p02_client.py` (Python 3.12.13, httpx 0.29.0, cryptography 51.0.1).

| Story | Description | Persona | Tool | Container | VPS |
|---|---|---|---|---|---|
| Setup | Fresh broker, nothing of ours existed, app registered | Operator | awrit | OK | OK |
| P02-PC1 | Test program ready | Developer | test program | PASS | PASS |
| P02-PC2 | Agent's token names its key | Security Reviewer | test program | PASS | PASS |
| P02-S1 | Agent renews with proof (same session, scope, lifetime, key) | Agent | test program | PASS | PASS |
| P02-S2 | Agent renews after a broker restart | Agent; Operator restarts | test program, env.sh | PASS | PASS |
| P02-S3 | Agent releases with proof | Agent | test program | PASS | PASS |
| P02-S4 | Thief with token only cannot renew | Thief | test program | PASS | PASS |
| P02-S5 | Thief cannot renew with own key | Thief | test program | PASS | PASS |
| P02-S6 | Thief cannot cancel the agent's token | Thief | test program | PASS | PASS |
| P02-S7 | Thief cannot hand permissions to own agent | Thief | test program | PASS | PASS |
| P02-S8 | Thief's tries do not lock the agent out | Thief, Agent | test program | PASS | PASS |
| P02-S9 | Same proof cannot be used twice | Security Reviewer | test program | PASS | PASS |
| P02-S10 | Proof for one token does not work with another | Security Reviewer | test program | PASS | PASS |
| P02-S11 | Proof for release cannot renew | Security Reviewer | test program | PASS | PASS |
| P02-S12 | Old proof (35 s) refused | Security Reviewer | test program | PASS | PASS |
| P02-S13 | Six bent proofs refused | Security Reviewer | test program | PASS | PASS |
| P02-S14 | Delegated token belongs to the receiver | Agents | test program | PASS | PASS |
| P02-S15 | Refused proof audited; no secret in audit or log | Operator, Security Reviewer | awrit, jq, scan | PASS | PASS |
| P02-S16 | Pre-upgrade token works but cannot renew | Operator, Agent | env.sh, test program | PASS | PASS |
| P02-S17 | Python service accepts renewed token (real outside consumer) | Agent, outside service | test program | PASS | PASS |
| P02-S18 | Separate program with copied token cannot renew or cancel (real outside consumer) | Thief, Agent | test program | PASS | PASS |
| P02-T1 | Three agents hand work along (real outside consumer) | Agents | test program | PASS | PASS |
| P02-T2 | Today's-SDK-style caller gets a clear refusal | Old-style caller | test program | PASS | PASS |
| P02-T3 | Before (hole: 44 checks) and after (fixed: 90 checks) | Thief; Operator swaps broker | test program, env.sh | PASS | PASS |
| P02-T4 | No secret in audit, log or evidence | Operator, Security Reviewer | awrit, scan | PASS | PASS |
| P02-D1 | Demo page in a browser | Security Reviewer | browser | not run by this tester: the lead runs it | — |
| Teardown | Everything this run created removed; snapshots identical | Operator | env.sh | OK | OK |

**Regression and smoke** (`regression.md`): `./scripts/gates.sh regression` ran **2 runners, 2 passed, 0 failed** (`tests/f00/regression.sh`, local edited copy, both modes, 82 checks; `tests/remove-admin-launch-tokens/regression.sh`, 32 checks); 15 test folders have no runner and were skipped. `scripts/smoke/core-contract.sh` against a fresh bare dd5c9e0 broker: 10 of 10, `L2.5 SMOKE: PASS`.

**Secret scan:** T4 in each mode: 0 full tokens, 0 proofs, 0 private keys, 0 client secrets. Final scan of all 27 evidence files after regression: 0 full signed tokens, 0 admin or client secrets; one local path in `regression.md` scrubbed (noted there).

**Cleanup** (`environment-and-cleanup.md`): container, network, volume, images `p02test-broker` and `agentwrit-broker:p02prev`, the previous-version worktree, `./bin/broker-p02prev`, the bare brokers and the f00 runner's image were all removed; Docker snapshots before and after are identical. Nothing that this run did not create was touched.

## Open Issues (none block the fix)

- **env.sh, VPS teardown:** `p02_teardown` in VPS mode does not remove the `agentwrit-broker:p02prev` image that `p02_build_prev` builds in that mode. Removed by hand this run (recorded).
- **stack_up.sh hint:** with `AA_HOST_PORT=127.0.0.1:18082` the closing hint prints `http://127.0.0.1:127.0.0.1:18082`. Message only; the binding is correct (`docker port`: 127.0.0.1:18082).
- **tests/sec-l2b/integration.sh** prints about 200 characters of a renewed token (no signature) at step R3. Not a full token; the script prints more of a token than it should.
- **tests/f00/regression.sh** leaves its built image behind after every run (8 older `aa-f00-reg-*` images from earlier runs, not ours, left alone).
- **T4 limit:** the broker log scanned is the current container's (Container mode, recreated four times) or since the last restart (VPS mode, the log is emptied by each `p02_broker`). The audit trail covers the whole run.
- **Observation, not a P0-2 requirement:** delegated tokens carry no `sid` / `session_exp` (S14, T1).

## Run 1 on 2ebeeaf — SUPERSEDED

Paused by the lead after P02-S4 in Container mode: security review finding M1 (weak keys) changed the broker code (now `88a781b`). Kept as history only; it does not count. Run 1 sections sit above the run 2 sections in each story file.

| Story | Container | VPS |
|---|---|---|
| Setup | OK | not run |
| P02-PC1, PC2, S1, S3 | PASS | not run |
| P02-S4 | NOT PASSED: test-program defect (`p02_client.py:665` expected `none`, the program prints `(none)`); the broker was correct. Fixed by the lead; S4 passes in run 2. | not run |
| Others | not run (paused) | not run |
