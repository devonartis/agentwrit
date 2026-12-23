# Cancelling an agent stops what it handed on: live test, container mode

**Who:** an operator, an application's agents, and an outside service that trusts the broker.  
**What:** access is handed from agent A to B to C to D. The operator cancels B.  
**Why:** if B is compromised and what it passed on keeps working, the cancel did not contain it.  
**How to run:** `uv run --no-project tests/revoke-middle-agent/live.py container`  
**Expected:** B, C and D lose the handed-on access, everyone else keeps theirs, also after a restart. Every row PASS.  
Run 2026-12-23 05:36 at commit c7bb950.

## S1: one app, five agents, access handed A to B to C to D

**Who:** Operator, then the app and its agents  
**Why it matters:** Nothing below means anything without it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| customer-a is registered and signs in | 200 | 200 | PASS |
| agent A registers | 200 | 200 | PASS |
| agent B registers | 200 | 200 | PASS |
| agent C registers | 200 | 200 | PASS |
| agent D registers | 200 | 200 | PASS |
| agent E registers | 200 | 200 | PASS |
| A hands read access to B | 200 | 200 | PASS |
| B hands read access to C | 200 | 200 | PASS |
| C hands read access to D | 200 | 200 | PASS |

## S2: before any cancel

**Who:** Outside service  
**Why it matters:** Shows the later refusals are caused by the cancel.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service accepts A's own token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts B's own token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token A handed to B | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token B handed to C | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token C handed on to D | ['read:data:x'] | ['read:data:x'] | PASS |

## S3 and S4: the operator cancels agent B

**Who:** Operator, then an outside service  
**Why it matters:** If B is compromised, nothing that came through B may keep working, and nobody else may be cut off.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| cancel agent B | True | True | PASS |
| outside service rejects B's own token | not valid | not valid | PASS |
| outside service rejects the token A handed to B | not valid | not valid | PASS |
| outside service rejects the token B handed to C | not valid | not valid | PASS |
| outside service rejects the token C handed on to D | not valid | not valid | PASS |
| outside service accepts A's own token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts C's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts D's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts unrelated agent E's token | ['read:data:x'] | ['read:data:x'] | PASS |
| A can still hand access to E | 200 | 200 | PASS |
| outside service accepts the token A handed to E | ['read:data:x'] | ['read:data:x'] | PASS |

## S5: the cancelled access cannot be passed on

**Who:** Agent C  
**Why it matters:** A cancelled token must not produce a new one.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| C tries to hand on what B gave it | 401 False | 401 False | PASS |

## S6: after a broker restart

**Who:** Operator restarts, then an outside service  
**Why it matters:** A cancel that disappears on restart is not a cancel.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| broker is back | 200 | 200 | PASS |
| outside service rejects B's own token | not valid | not valid | PASS |
| outside service rejects the token A handed to B | not valid | not valid | PASS |
| outside service rejects the token B handed to C | not valid | not valid | PASS |
| outside service rejects the token C handed on to D | not valid | not valid | PASS |
| outside service accepts A's own token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts C's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts D's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts unrelated agent E's token | ['read:data:x'] | ['read:data:x'] | PASS |

**Result: 35 of 35 passed.**
