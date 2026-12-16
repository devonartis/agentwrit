# P02-S15 — A refused proof names the agent whose token was used [ACCEPTANCE] (AC-15)

**Mode:** both (Container section first, VPS section second) · **Needs:** P02-S4 earlier in the same mode

**Who:** The operator, watching for leaked tokens with the command-line tool `awrit`; then the security reviewer, who scans what the operator pulled.

**What:** The operator reads the audit trail for refused proofs on the agent the thief targeted in P02-S4. The reviewer then checks that neither the audit entries nor the broker's log contain a full token, proof or key.

**Why:** A refused proof is a strong sign that the agent's token has leaked. If it leaves no trace, the operator is blind to the theft. If the trace itself contains the token, the audit trail becomes a second leak.

**How to run:** Source the environment file. `./bin/awrit audit events --event-type key_proof_failed --agent-id "$(p02 id s4)"`; the same with `--json … > "$P02_WORK/s15-audit.json"`; `jq` to print event type, outcome, resource and detail; save the broker log; `p02 scan` both files.

**Expected:** At least one `key_proof_failed` event, outcome `denied`, for s4's agent. Resource `/v1/token/renew`, detail `key proof refused | route=/v1/token/renew | reason=missing`. Scan: "full tokens found: 0, proofs found: 0, private keys found: 0".

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:57:06Z, branch commit dd5c9e0.

```
$ ./bin/awrit audit events --event-type key_proof_failed --agent-id "$(p02 id s4)"
ID          TIMESTAMP                       EVENT TYPE        AGENT ID                                                     OUTCOME  DETAIL
evt-000020  2026-12-16T21:55:35.038305294Z  key_proof_failed  spiffe://agentwrit.local/agent/p02-test/s4/b8c95e39a8b63e9b  denied   key proof refused | route=/v1/token/renew | reason=missing
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type key_proof_failed --agent-id "$(p02 id s4)" --limit 1000 > "$P02_WORK/s15-audit.json"
[command exit status: 0]
$ jq -r '.events[] | [.event_type, .outcome, .resource, .detail] | @tsv' "$P02_WORK/s15-audit.json"
key_proof_failed	denied	/v1/token/renew	key proof refused | route=/v1/token/renew | reason=missing
[command exit status: 0]
$ p02_broker_log > "$P02_WORK/s15-broker.log"
[command exit status: 0]
$ p02 scan "$P02_WORK/s15-audit.json" "$P02_WORK/s15-broker.log"
== Scan for secrets  [security reviewer]
   answer:  full tokens found: 0, proofs found: 0, private keys found: 0
   note:    known values: 42 tokens, 19 proofs, 19 private keys (from 1 ledger(s))
   note:    files scanned: 2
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

PASS (Container, run 2) — The operator's awrit audit query shows one key_proof_failed event (evt-000020), outcome denied, for s4's agent id; resource /v1/token/renew, detail 'key proof refused | route=/v1/token/renew | reason=missing'. The reviewer's scan of that audit export and the whole broker log (2 files, against 42 known tokens, 19 proofs, 19 private keys): full tokens 0, proofs 0, private keys 0, app client secret 0.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T22:00:20Z, branch commit dd5c9e0.

```
$ ./bin/awrit audit events --event-type key_proof_failed --agent-id "$(p02 id s4)"
ID          TIMESTAMP                    EVENT TYPE        AGENT ID                                                     OUTCOME  DETAIL
evt-000020  2026-12-16T21:58:52.775399Z  key_proof_failed  spiffe://agentwrit.local/agent/p02-test/s4/24ad8e89074650db  denied   key proof refused | route=/v1/token/renew | reason=missing
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type key_proof_failed --agent-id "$(p02 id s4)" --limit 1000 > "$P02_WORK/s15-audit.json"
[command exit status: 0]
$ jq -r '.events[] | [.event_type, .outcome, .resource, .detail] | @tsv' "$P02_WORK/s15-audit.json"
key_proof_failed	denied	/v1/token/renew	key proof refused | route=/v1/token/renew | reason=missing
[command exit status: 0]
$ p02_broker_log > "$P02_WORK/s15-broker.log"
[command exit status: 0]
$ p02 scan "$P02_WORK/s15-audit.json" "$P02_WORK/s15-broker.log"
== Scan for secrets  [security reviewer]
   answer:  full tokens found: 0, proofs found: 0, private keys found: 0
   note:    known values: 42 tokens, 19 proofs, 19 private keys (from 1 ledger(s))
   note:    files scanned: 2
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

PASS (VPS, run 2) — awrit shows one key_proof_failed event (evt-000020), outcome denied, for s4's agent; resource /v1/token/renew, detail 'key proof refused | route=/v1/token/renew | reason=missing'. Scan of the audit export and the bare broker's whole log (2 files, 42 known tokens, 19 proofs, 19 keys): 0 tokens, 0 proofs, 0 private keys, 0 client secrets.
