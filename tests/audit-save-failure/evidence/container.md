# Audit entries that cannot be saved: live test, container mode

**Who:** an operator, an application and its agents, and an auditor who reads the database.  
**What:** the test broker's database is locked so entries cannot be written, then unlocked, restarted and killed.  
**Why:** an audit log with a silent hole cannot be told apart from one somebody altered.  
**How to run:** `uv run --no-project tests/audit-save-failure/live.py container`  
**Expected:** work goes on, the operator is told, held entries arrive in order, the saved log never has a break. Entries still held when the broker stops or dies are lost. Every row PASS.  
Run 2026-12-23 06:34 at commit 96e0025.

## S1 [PRECONDITION]: saving works

**Who:** Operator, an app and its agent  
**Why it matters:** The starting point.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| health is ok | ok, 0 unsaved | ok, 0 unsaved | PASS |
| every entry the broker holds is in the saved log | 98 | 98 | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |

## S2 [ACCEPTANCE]: the database cannot be written

**Who:** App and agent working; operator watching  
**Why it matters:** If the record of what happened stops being written and nobody knows, it cannot be trusted afterwards.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| health says so (HTTP 200) | degraded, some unsaved | degraded, some unsaved | PASS |
| unsaved count is exactly what is missing from the saved log | 4 | 4 | PASS |
| metric agentwrit_audit_unsaved_events agrees | 4 | 4 | PASS |
| nothing new reached the database | 98 | 98 | PASS |
| the broker log says saving is failing | True | True | PASS |

## S3 [ACCEPTANCE]: the database can be written again

**Who:** Operator, then an auditor reading the database  
**Why it matters:** Every held entry has to arrive, in order, with the chain unbroken.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| health is ok again, with no new requests | ok, 0 unsaved | ok, 0 unsaved | PASS |
| every entry the broker holds is in the saved log | 102 | 102 | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| held entries are now in the saved log | True | True | PASS |
| the broker log says saving recovered | True | True | PASS |
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| health is ok after more work | ok, 0 unsaved | ok, 0 unsaved | PASS |
| every entry the broker holds is in the saved log | 106 | 106 | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |

## S4 [ACCEPTANCE]: normal restart

**Who:** Operator restarts, app works, auditor reads  
**Why it matters:** New entries must continue the chain.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| new entries were added | True | True | PASS |
| health is ok after restart | ok, 0 unsaved | ok, 0 unsaved | PASS |
| every entry the broker holds is in the saved log | 110 | 110 | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |

## S5 [ACCEPTANCE]: stopped while saving still fails

**Who:** Operator stops the broker, auditor reads  
**Why it matters:** What is lost must be said, and the saved log must not look tampered with.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| health says so (HTTP 200) | degraded, some unsaved | degraded, some unsaved | PASS |
| unsaved count is exactly what is missing from the saved log | 4 | 4 | PASS |
| metric agentwrit_audit_unsaved_events agrees | 4 | 4 | PASS |
| nothing new reached the database | 110 | 110 | PASS |
| the broker log says how many entries are lost | True | True | PASS |
| saved log holds what it held before the failure | 110 | 110 | PASS |
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| health is ok after restart | ok, 0 unsaved | ok, 0 unsaved | PASS |
| every entry the broker holds is in the saved log | 114 | 114 | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |

## S6 [ACCEPTANCE]: killed while saving still fails

**Who:** Broker dies without warning, auditor reads  
**Why it matters:** The worst case: held entries are gone, but the saved log must stay unbroken and keep working.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| health says so (HTTP 200) | degraded, some unsaved | degraded, some unsaved | PASS |
| unsaved count is exactly what is missing from the saved log | 4 | 4 | PASS |
| metric agentwrit_audit_unsaved_events agrees | 4 | 4 | PASS |
| nothing new reached the database | 114 | 114 | PASS |
| saved log holds what it held before the failure | 114 | 114 | PASS |
| the app signs in, invites an agent, the agent registers | 200 True 200 | 200 True 200 | PASS |
| health is ok after restart | ok, 0 unsaved | ok, 0 unsaved | PASS |
| every entry the broker holds is in the saved log | 118 | 118 | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |

## Broker log lines about saving

```
[AA:audit:FAIL] 2026-12-23T11:34:39Z | persist | audit entries are not being saved; held in memory and retried | first_unsaved=evt-000099, error=save audit event evt-000099: database is locked (5) (SQLITE_BUSY)
[AA:audit:FAIL] 2026-12-23T11:34:39Z | persist | audit entries are saved again
[AA:audit:FAIL] 2026-12-23T11:34:41Z | persist | audit entries are not being saved; held in memory and retried | first_unsaved=evt-000111, error=save audit event evt-000111: database is locked (5) (SQLITE_BUSY)
[AA:BROKER:FAIL] 2026-12-23T11:34:41Z | shutdown | audit entries lost: they could not be saved | count=4
[AA:audit:FAIL] 2026-12-23T11:34:43Z | persist | audit entries are not being saved; held in memory and retried | first_unsaved=evt-000115, error=save audit event evt-000115: database is locked (5) (SQLITE_BUSY)
```

**Result: 45 of 45 passed.**
