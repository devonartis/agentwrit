# P02-T4 — No secret ends up in the output [ACCEPTANCE] (T-4)

**Mode:** both (Container section first, VPS section second), last story of each mode

**Who:** The operator, who exports the audit trail with `awrit`; and the security reviewer, who scans it.

**What:** After every story above, the operator exports the whole audit trail and the broker's log is saved. The reviewer scans those, and every evidence file, for any full token, proof or private key the test program ever held or made.

**Why:** Evidence, audit trails and logs are read by many people and kept for a long time. A full token or proof in them would hand a thief exactly what this fix is meant to protect.

**How to run:** Source the environment file. `./bin/awrit --json audit events --limit 1000 > "$P02_WORK/all-audit.json"`, `p02_broker_log > "$P02_WORK/all-broker.log"`, `p02 scan "$P02_WORK/all-audit.json" "$P02_WORK/all-broker.log" "$EVIDENCE_DIR"`.

**Expected:** "full tokens found: 0, proofs found: 0, private keys found: 0" over every file scanned, with the number of files scanned. Any non-zero count is a FAIL.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:58:09Z, branch commit dd5c9e0.

```
$ ./bin/awrit --json audit events --limit 1000 > "$P02_WORK/all-audit.json"
[command exit status: 0]
$ p02_broker_log > "$P02_WORK/all-broker.log"
[command exit status: 0]
$ p02 scan "$P02_WORK/all-audit.json" "$P02_WORK/all-broker.log" "$EVIDENCE_DIR"
== Scan for secrets  [security reviewer]
   answer:  full tokens found: 0, proofs found: 0, private keys found: 0
   note:    known values: 101 tokens, 39 proofs, 43 private keys (from 2 ledger(s))
   note:    files scanned: 28
   note:    app client secret found: 0
   check:   full tokens found: expected 0, got 0: MATCH
   check:   proofs found: expected 0, got 0: MATCH
   check:   private keys found: expected 0, got 0: MATCH
   check:   app client secret found: expected 0, got 0: MATCH
   check:   files scanned more than 0: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — Scan of the whole audit export, the broker log and every evidence file (28 files, against 101 known tokens, 39 proofs, 43 private keys from 2 ledgers including the thief's folder): full tokens 0, proofs 0, private keys 0, app client secret 0. Limit: in Container mode the broker log is the log of the current container only; the container was recreated four times (S2, T3 twice, S16), so earlier containers' logs no longer exist to scan. The audit trail is in the database and covers the whole run.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:01:18Z, branch commit dd5c9e0.

```
$ ./bin/awrit --json audit events --limit 1000 > "$P02_WORK/all-audit.json"
[command exit status: 0]
$ p02_broker_log > "$P02_WORK/all-broker.log"
[command exit status: 0]
$ p02 scan "$P02_WORK/all-audit.json" "$P02_WORK/all-broker.log" "$EVIDENCE_DIR"
== Scan for secrets  [security reviewer]
   answer:  full tokens found: 0, proofs found: 0, private keys found: 0
   note:    known values: 101 tokens, 39 proofs, 43 private keys (from 2 ledger(s))
   note:    files scanned: 28
   note:    app client secret found: 0
   check:   full tokens found: expected 0, got 0: MATCH
   check:   proofs found: expected 0, got 0: MATCH
   check:   private keys found: expected 0, got 0: MATCH
   check:   app client secret found: expected 0, got 0: MATCH
   check:   files scanned more than 0: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Scan of the whole audit export, the bare broker's log and every evidence file (28 files, against this mode's 101 tokens, 39 proofs, 43 private keys from 2 ledgers): 0 tokens, 0 proofs, 0 private keys, 0 client secrets. Limits: the bare broker's log is emptied by each restart (p02_broker), so it covers the run since the last restart (S16's upgrade); the audit trail in the database covers the whole mode. The container mode's values were scanned in its own T4 above, before teardown wiped them.
