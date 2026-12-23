# Delegation stays inside one app: live test, container mode

**What:** an agent can hand its access only to agents of its own app.  
**Why:** each app is one customer; its access must not reach another customer.  
**How to run:** `uv run --no-project tests/delegation-same-app/live.py container`  
**Expected:** every row PASS.  
Run 2026-12-23 04:59 at commit dab6389.

## S1: two apps, three agents in one and one in the other

**Who:** Operator, then apps  
**Why it matters:** Nothing below means anything without it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| customer-a is registered and signs in | 200 | 200 | PASS |
| customer-b is registered and signs in | 200 | 200 | PASS |
| an agent registers on task victim-used | 200 | 200 | PASS |
| an agent registers on task victim-used | 200 | 200 | PASS |
| an agent registers on task victim-used | 200 | 200 | PASS |
| an agent registers on task bystander | 200 | 200 | PASS |

## S2: access handed on inside one app

**Who:** Agent of customer A, then an outside service  
**Why it matters:** Agents of one app must keep working together.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| hand read access to a colleague | 200 | 200 | PASS |
| outside service accepts it | ['read:data:x'] | ['read:data:x'] | PASS |

## S3: the same hand-off to another customer's agent

**Who:** Agent of customer A  
**Why it matters:** If this works, one customer's access lands with another customer.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| refused | 404 not_found | 404 not_found | PASS |
| gets no token | False | False | PASS |
| same answer as for an agent that does not exist | delegate agent not found | delegate agent not found | PASS |

## S4: the operator looks

**Who:** Operator  
**Why it matters:** The attempt has to be visible.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| refusal is on the record with its reason | 1 | 1 | PASS |

## S5: a handed-on token obeys the same rule

**Who:** Second agent of customer A  
**Why it matters:** A chain of hand-offs must not be the way out.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| hands it on inside the app | 200 | 200 | PASS |
| cannot hand it outside the app | 404 False | 404 False | PASS |

**Result: 14 of 14 passed.**
