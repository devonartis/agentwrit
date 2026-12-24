# One meaning for every audit entry, and a seal over the older ones: live test, container mode

**Who:** an operator who upgrades, an application and its agents, and an auditor with a program of their own.  
**What:** two earlier versions write a log, the operator upgrades, goes back and upgrades again. The auditor recomputes every entry's fingerprint from what the broker returns. At the end an older entry is changed in the database file.  
**Why:** the log is what people rely on after an incident. If an entry could be made to read differently without anyone noticing, the wrong person could be blamed, or nobody.  
**How to run:** `uv run --no-project tests/audit-hash-fields/live.py container`  
**Expected:** the upgrade leaves the older entries as they are and adds one seal. The auditor finds no problem until the file is changed, and then finds it. Every row PASS.  
In the tables, 200 is the broker's code for yes. A fingerprint is the entry's `hash`.  
Run 2026-12-23 20:04 at commit b4197e7. Earlier versions: v1.0.0, last release (739eae6).

## H1 [PRECONDITION]: a new database

**Who:** Operator, an app and its agents, an auditor  
**Why it matters:** Nothing below means anything unless the broker works and the auditor's program is right.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| nothing is written at the first start | 0 | 0 | PASS |
| the app signs in, two agents sign up, one hands access to the other | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| auditor: problems | [] | [] | PASS |
| auditor: every entry fits the new rule, and there is no seal | [True, 0, 0] | [True, 0, 0] | PASS |

## H2 [ACCEPTANCE]: upgrade of a log that two earlier versions wrote

**Who:** Operator, an auditor reading the database file  
**Why it matters:** The older record is evidence. An upgrade that rewrote it, or left it open to later changes, would make it worthless.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| v1.0.0 starts | True | True | PASS |
| the last release starts on that log | True | True | PASS |
| its app and agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| both versions wrote entries | True | True | PASS |
| this version starts on that log | True | True | PASS |
| the 22 older entries in the file are exactly as they were | True | True | PASS |
| entries added by the start | ['audit_log_sealed'] | ['audit_log_sealed'] | PASS |
| the seal counts the older entries, and none missing | old_entries=22 old_gaps=0 | old_entries=22 old_gaps=0 | PASS |
| this version starts again | True | True | PASS |
| entries added by the second start | 0 | 0 | PASS |
| auditor: problems | [] | [] | PASS |
| auditor: older entries, of which one holds a byte that is not text | [22, 1] | [22, 1] | PASS |

The seal as it was saved:

```
evt-000023 audit_log_sealed [success] old_entries=22 old_gaps=0 sha256=0b6b103a26113a72c325e42ba4f54a020adc4b230999c3dcfe3de7918772faa6
```

## H3 [ACCEPTANCE]: work after the upgrade

**Who:** An app and its agents, strangers, an auditor  
**Why it matters:** If one entry can be read in two ways, nobody can say for certain what happened.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| auditor: problems | [] | [] | PASS |
| auditor: new entries, more than 10 | True | True | PASS |
| new entries with the separator in their text | True | True | PASS |
| of those, how many could be read in another way | 0 | 0 | PASS |

## H4 [ACCEPTANCE]: back to the last release and forward again

**Who:** Operator, an auditor  
**Why it matters:** When an upgrade goes wrong people go back. That must not cost them the record, or raise a false alarm.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the last release starts on the log | True | True | PASS |
| its app and agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| this version starts again | True | True | PASS |
| seals in the file | 2 | 2 | PASS |
| this version starts once more | True | True | PASS |
| auditor: problems | [] | [] | PASS |
| auditor: seals | 2 | 2 | PASS |

## H5 [ACCEPTANCE]: an older entry is changed in the database file

**Who:** Somebody with access to the server, then an auditor  
**Why it matters:** Someone who wants to hide what an agent did would change the old entries, where the fingerprint alone does not show it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| the entry now reads differently | False | False | PASS |
| its own old fingerprint still fits | True | True | PASS |
| auditor: problems | ['seal 1 does not fit', 'seal 2 does not fit'] | ['seal 1 does not fit', 'seal 2 does not fit'] | PASS |
| the app and its agents still work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| no new seal covers it up | 2 | 2 | PASS |

**Result: 35 of 35 passed.**
