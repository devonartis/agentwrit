# RT-S10: the audit log holds no secrets [ACCEPTANCE]

**Who:** Security reviewer

**What:** Export the whole audit log and search it for every pass and secret used.

**Why:** An audit log with live passes in it is a second way in.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s10` with a broker running (see `user-stories.md`).

**Expected:** Zero matches.

## container mode (2026-12-23T06:28Z, commit 1870b8e)

```
events exported: 155 of 155
secrets searched for: 21
matching lines: 0
$ rt_client scan $RT_WORK/audit.json
== Scan for secrets  [security reviewer]
   answer:  full tokens found: 0, proofs found: 0, private keys found: 0
   note:    known values: 16 tokens, 5 proofs, 6 private keys (from 1 ledger(s))
   note:    files scanned: 1
   note:    app client secret found: 0
   check:   full tokens found: expected 0, got 0: MATCH
   check:   proofs found: expected 0, got 0: MATCH
   check:   private keys found: expected 0, got 0: MATCH
   check:   app client secret found: expected 0, got 0: MATCH
   check:   files scanned more than 0: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[exit 0]
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
events exported: 147 of 147
secrets searched for: 19
matching lines: 0
$ rt_client scan $RT_WORK/audit.json
== Scan for secrets  [security reviewer]
   answer:  full tokens found: 0, proofs found: 0, private keys found: 0
   note:    known values: 16 tokens, 5 proofs, 6 private keys (from 1 ledger(s))
   note:    files scanned: 1
   note:    app client secret found: 0
   check:   full tokens found: expected 0, got 0: MATCH
   check:   proofs found: expected 0, got 0: MATCH
   check:   private keys found: expected 0, got 0: MATCH
   check:   app client secret found: expected 0, got 0: MATCH
   check:   files scanned more than 0: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[exit 0]
```

## Verdict

PASS in both modes: the whole audit log exported, zero matches for any pass or secret used.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
events exported: 162 of 162
secrets searched for: 30
matching lines: 0
$ rt_client scan $RT_WORK/audit.json
== Scan for secrets  [security reviewer]
   answer:  full tokens found: 0, proofs found: 0, private keys found: 0
   note:    known values: 14 tokens, 5 proofs, 5 private keys (from 1 ledger(s))
   note:    files scanned: 1
   note:    app client secret found: 0
   check:   full tokens found: expected 0, got 0: MATCH
   check:   proofs found: expected 0, got 0: MATCH
   check:   private keys found: expected 0, got 0: MATCH
   check:   app client secret found: expected 0, got 0: MATCH
   check:   files scanned more than 0: expected yes, got yes: MATCH

RESULT: all 5 checks matched
[exit 0]
```

## Verdict, container run at a2be1d3

PASS: the whole audit log exported (162 events), zero matches for any pass or secret used.
