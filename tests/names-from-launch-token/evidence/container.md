# Task names come from the launch token: live test, container mode

**What:** the app, not the agent, names the task an agent works on.  
**Why:** the audit record, outside services and task cancellation all rely on that name.  
**How to run:** `uv run --no-project tests/names-from-launch-token/live.py container`  
**Expected:** every row PASS.  
Run 2026-12-23 03:28 at commit 8beec95.

## PC1: broker running, app registered

**Who:** Operator  
**Why it matters:** Nothing below means anything without it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app signs in | 200 | 200 | PASS |

## S1: the app names the task

**Who:** App and its agent  
**Why it matters:** Work must be filed under the task the app chose.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app creates a launch token naming orchestrator and task | 201 | 201 | PASS |
| agent signs up sending no names | 200 | 200 | PASS |
| agent ID carries the app's names | True | True | PASS |
| audit entries are filed under the app's task | True | True | PASS |

## S2: an agent claims another task

**Who:** Agent that lies about its task  
**Why it matters:** If this is accepted, one agent can put its actions on another team's record.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| claims another task | 403 name_mismatch | 403 name_mismatch | PASS |
| gets no token (another task) |  |  | PASS |
| claims another orchestrator | 403 name_mismatch | 403 name_mismatch | PASS |
| gets no token (another orchestrator) |  |  | PASS |
| both refusals are on the record, under the app's task | 2 | 2 | PASS |
| nothing new filed under the claimed task | 0 | 0 | PASS |
| the same launch token still works afterwards | 200 | 200 | PASS |

## S3: a launch token needs usable names

**Who:** App  
**Why it matters:** A bad name must fail before an agent depends on it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| no orchestrator | 400, no launch token | 400, no launch token | PASS |
| no task | 400, no launch token | 400, no launch token | PASS |
| empty task | 400, no launch token | 400, no launch token | PASS |
| slash in task | 400, no launch token | 400, no launch token | PASS |
| space in orchestrator | 400, no launch token | 400, no launch token | PASS |
| task is .. | 400, no launch token | 400, no launch token | PASS |

## S5: an outside service

**Who:** A separate service that trusts the broker  
**Why it matters:** The service must see the task the app chose.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| service accepts the first agent and sees its task | 200 finance month-end-416024 | 200 finance month-end-416024 | PASS |
| service sees the second agent's task, not the one it claimed | 200 marketing newsletter-416024 | 200 marketing newsletter-416024 | PASS |

## S4: the operator cancels one task

**Who:** Operator  
**Why it matters:** Cancelling a task must hit that task only.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agent on the cancelled task | 401 | 401 | PASS |
| agent on the other task keeps working | 200 | 200 | PASS |

## S6: a client that still sends the names

**Who:** Older agent code  
**Why it matters:** Honest clients must not break.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| signs up sending matching names | 200 | 200 | PASS |

**Result: 23 of 23 passed.**
