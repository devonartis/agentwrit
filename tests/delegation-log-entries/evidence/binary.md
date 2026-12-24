# What the audit log says about a hand-off: live test, binary mode

**Who:** an operator, an application and its three agents, and an outside data service.  
**What:** agents lend each other access to get work done. The operator reads in the log who lent what to whom, for which tasks and for how long, then cancels one task and looks for anyone who keeps trying.  
**Why:** after an incident the log is all there is. If it leaves out who lent the access, or hides later tries under another task's name, the operator closes the case while someone is still at the door.  
**How to run:** `uv run --no-project tests/delegation-log-entries/live.py binary`  
**Expected:** one entry for each hand-off, complete and found from either agent. A search for the cancelled task finds every later try at the broker, also after a restart. Every row PASS.  
In the tables, 200 and 204 are the broker's codes for yes and 401 its code for refused. Times (`ttl`) are in seconds; 86400 is one day.  
Run 2026-12-23 20:39 at commit d5ad14c.

## L1 [PRECONDITION]: everyone works

**Who:** Operator, an app and its three agents, an outside service  
**Why it matters:** Nothing below means anything unless everyone really works first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| the app signs in | 200 | 200 | PASS |
| outside service serves: lead | served | served | PASS |
| outside service serves: helper | served | served | PASS |
| outside service serves: clerk | served | served | PASS |

## L2 [ACCEPTANCE]: a day was asked for, minutes were given

**Who:** The lead, then the operator reading the log  
**Why it matters:** If the log hides that a request was cut short, or who made it, nobody can say afterwards what an agent was given.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the lead hands access to the helper | 200 | 200 | PASS |
| the helper gets less than the day asked for | True | True | PASS |
| outside service serves the helper with it | served | served | PASS |
| entries for one hand-off | 1 | 1 | PASS |
| the entry | delegation from spiffe://agentwrit.local/agent/ops/lead-e89399/544f15f14b3a9c44 to spiffe://agentwrit.local/agent/ops/helper-e89399/5c8d60dfe98207d5 scope=[read:data:report] depth=1 requested_ttl=86400 ttl=300 giver_task=lead-e89399 receiver_task=helper-e89399 jti=37da28241ede1bac82425575af59ee66 giver_jti=2d97bfc8f25a0c7cec96e551bced35f5 | delegation from spiffe://agentwrit.local/agent/ops/lead-e89399/544f15f14b3a9c44 to spiffe://agentwrit.local/agent/ops/helper-e89399/5c8d60dfe98207d5 scope=[read:data:report] depth=1 requested_ttl=86400 ttl=300 giver_task=lead-e89399 receiver_task=helper-e89399 jti=37da28241ede1bac82425575af59ee66 giver_jti=2d97bfc8f25a0c7cec96e551bced35f5 | PASS |
| its result | success | success | PASS |

```
evt-000013 delegation_created [success] agent=spiffe://agentwrit.local/agent/ops/helper-e89399/5c8d60dfe98207d5 task=lead-e89399
    delegation from spiffe://agentwrit.local/agent/ops/lead-e89399/544f15f14b3a9c44 to spiffe://agentwrit.local/agent/ops/helper-e89399/5c8d60dfe98207d5 scope=[read:data:report] depth=1 requested_ttl=86400 ttl=300 giver_task=lead-e89399 receiver_task=helper-e89399 jti=37da28241ede1bac82425575af59ee66 giver_jti=2d97bfc8f25a0c7cec96e551bced35f5
```

## L3 [ACCEPTANCE]: found from either side

**Who:** Operator  
**Why it matters:** An investigation starts with one agent. What it gave away matters as much as what it received.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| search by the lead, who gave | ['evt-000013'] | ['evt-000013'] | PASS |
| search by the helper, who received | ['evt-000013'] | ['evt-000013'] | PASS |
| search by the clerk, who had no part in it | [] | [] | PASS |

## L4 [ACCEPTANCE]: handed on once more, without naming a time

**Who:** The helper, then the operator  
**Why it matters:** Access can travel several steps. Each step must be readable, also when nobody said for how long.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the helper hands it on to the clerk | 200 | 200 | PASS |
| outside service serves the clerk with it | served | served | PASS |
| entries for it | 1 | 1 | PASS |
| the entry | delegation from spiffe://agentwrit.local/agent/ops/helper-e89399/5c8d60dfe98207d5 to spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad scope=[read:data:report] depth=2 requested_ttl=0 ttl=60 giver_task=helper-e89399 receiver_task=clerk-e89399 jti=3bddbb5ac0959137e0440367bc9fd5ee giver_jti=37da28241ede1bac82425575af59ee66 | delegation from spiffe://agentwrit.local/agent/ops/helper-e89399/5c8d60dfe98207d5 to spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad scope=[read:data:report] depth=2 requested_ttl=0 ttl=60 giver_task=helper-e89399 receiver_task=clerk-e89399 jti=3bddbb5ac0959137e0440367bc9fd5ee giver_jti=37da28241ede1bac82425575af59ee66 | PASS |
| search by the helper finds what it received and what it gave | ['evt-000013', 'evt-000018'] | ['evt-000013', 'evt-000018'] | PASS |
| the operator cancels just that token, by the ID in the entry | True | True | PASS |
| outside service refuses the clerk with it | refused | refused | PASS |
| outside service still serves the helper | served | served | PASS |

```
evt-000018 delegation_created [success] agent=spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad task=lead-e89399
    delegation from spiffe://agentwrit.local/agent/ops/helper-e89399/5c8d60dfe98207d5 to spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad scope=[read:data:report] depth=2 requested_ttl=0 ttl=60 giver_task=helper-e89399 receiver_task=clerk-e89399 jti=3bddbb5ac0959137e0440367bc9fd5ee giver_jti=37da28241ede1bac82425575af59ee66
```

## L5 [ACCEPTANCE]: who kept trying after the task was cancelled

**Who:** Operator, the clerk, the outside service  
**Why it matters:** The operator cancelled the helper's task and searches for it. If the clerk's tries are missing, the danger looks over while someone is still trying.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the helper hands access on for longer | 200 | 200 | PASS |
| the operator cancels the helper's task | True | True | PASS |
| outside service refuses the helper | refused | refused | PASS |
| outside service refuses the clerk | refused | refused | PASS |
| the clerk tries to renew: refused | 401 | 401 | PASS |
| search by the cancelled task finds the try, once | ['spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad'] | ['spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad'] | PASS |
| the entry names the cancelled task | revoked token used \| path=/v1/token/renew \| jti=10413a1d3f434d6befbf1990974a217f \| canceled_tasks=[helper-e89399] | revoked token used \| path=/v1/token/renew \| jti=10413a1d3f434d6befbf1990974a217f \| canceled_tasks=[helper-e89399] | PASS |
| search by the task that started the chain finds the same entry | ['evt-000026'] | ['evt-000026'] | PASS |
| search by the clerk finds the same entry | ['evt-000026'] | ['evt-000026'] | PASS |
| search by the clerk's task, which was not cancelled | [] | [] | PASS |

```
evt-000026 token_revoked_access [denied] agent=spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad task=lead-e89399
    revoked token used | path=/v1/token/renew | jti=10413a1d3f434d6befbf1990974a217f | canceled_tasks=[helper-e89399]
```

## L6 [ACCEPTANCE]: a task made up by the caller

**Who:** The lead with a token it gave back, then the operator  
**Why it matters:** If a caller could write into this list, it could put its tries under someone else's task.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the lead gives its token back | 204 | 204 | PASS |
| the lead calls an address that spells out a cancelled task: refused | 401 | 401 | PASS |
| the try is recorded once, with the made-up words in quotes | ['revoked token used \| path="/v1/admin/apps/x \| canceled_tasks=[payroll-e89399]" \| jti=2d97bfc8f25a0c7cec96e551bced35f5'] | ['revoked token used \| path="/v1/admin/apps/x \| canceled_tasks=[payroll-e89399]" \| jti=2d97bfc8f25a0c7cec96e551bced35f5'] | PASS |
| search by the made-up task | [] | [] | PASS |

```
evt-000032 token_revoked_access [denied] agent=spiffe://agentwrit.local/agent/ops/lead-e89399/544f15f14b3a9c44 task=lead-e89399
    revoked token used | path="/v1/admin/apps/x | canceled_tasks=[payroll-e89399]" | jti=2d97bfc8f25a0c7cec96e551bced35f5
```

## L7 [ACCEPTANCE]: after a broker restart

**Who:** Operator, the clerk  
**Why it matters:** The log is read days later. What could be found before a restart must be found after it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| search by the lead: what it gave | ['evt-000013'] | ['evt-000013'] | PASS |
| search by the cancelled task | ['evt-000026'] | ['evt-000026'] | PASS |
| search by the made-up task | [] | [] | PASS |
| the clerk tries again: refused | 401 | 401 | PASS |
| search by the cancelled task finds both tries | ['spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad', 'spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad'] | ['spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad', 'spiffe://agentwrit.local/agent/ops/clerk-e89399/c9a57b08d48adcad'] | PASS |
| tokens in the log | 0 | 0 | PASS |

**Result: 42 of 42 passed.**
