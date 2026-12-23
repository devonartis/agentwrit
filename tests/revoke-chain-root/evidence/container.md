# Cancelling a chain stops the agent at its root: live test, container mode

**Who:** an operator, an application's agents, and an outside service that trusts the broker.  
**What:** access is handed between agents. The operator cancels the chain of B (in the middle), then of A (at the top).  
**Why:** if the agent at the top is compromised and its own token keeps working, the emergency cancel missed the attacker.  
**How to run:** `uv run --no-project tests/revoke-chain-root/live.py container`  
**Expected:** A loses its own access and everything handed down from it, other agents keep theirs, also after a restart. Every row PASS.  
Run 2026-12-23 06:02 at commit 62b83c3.

## S1 [PRECONDITION]: one app, five agents, access handed on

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
| B passes that access on to C | 200 | 200 | PASS |
| B hands its own access to D | 200 | 200 | PASS |
| E hands read access to A | 200 | 200 | PASS |

## S2 [PRECONDITION]: before any cancel

**Who:** Outside service  
**Why it matters:** Shows the later refusals are caused by the cancel.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service accepts A's own token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token A handed to B | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token B passed on to C from that | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts B's own token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token B handed to D from its own | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token E handed to A | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts C's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts D's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts unrelated agent E's token | ['read:data:x'] | ['read:data:x'] | PASS |

## S3 [ACCEPTANCE]: the operator cancels the chain of B, an agent in the middle

**Who:** Operator, then an outside service  
**Why it matters:** The operator must know exactly what this stops: B and what B handed on as its own, not what came through A.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| cancel the chain of agent B | True | True | PASS |
| outside service accepts A's own token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token A handed to B | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts the token B passed on to C from that | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service rejects B's own token | not valid | not valid | PASS |
| outside service rejects the token B handed to D from its own | not valid | not valid | PASS |
| outside service accepts the token E handed to A | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts C's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts D's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts unrelated agent E's token | ['read:data:x'] | ['read:data:x'] | PASS |
| B tries to hand on its own access | 401 False | 401 False | PASS |

## S4 and S5 [ACCEPTANCE]: the operator cancels the chain of A, the agent at the top

**Who:** Operator, then an outside service and the agents  
**Why it matters:** If A is compromised and A itself keeps working, the emergency cancel missed the attacker.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| cancel the chain of agent A | True | True | PASS |
| outside service rejects A's own token | not valid | not valid | PASS |
| outside service rejects the token A handed to B | not valid | not valid | PASS |
| outside service rejects the token B passed on to C from that | not valid | not valid | PASS |
| outside service rejects B's own token | not valid | not valid | PASS |
| outside service rejects the token B handed to D from its own | not valid | not valid | PASS |
| outside service accepts the token E handed to A | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts C's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts D's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts unrelated agent E's token | ['read:data:x'] | ['read:data:x'] | PASS |
| A tries to renew its own token | 401 False | 401 False | PASS |
| A tries to hand access to E | 401 False | 401 False | PASS |
| C renews its own registration token | 200 | 200 | PASS |

## S6 [ACCEPTANCE]: after a broker restart

**Who:** Operator restarts, then an outside service  
**Why it matters:** A cancel that disappears on restart is not a cancel.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| broker is back | 200 | 200 | PASS |
| outside service rejects A's own token | not valid | not valid | PASS |
| outside service rejects the token A handed to B | not valid | not valid | PASS |
| outside service rejects the token B passed on to C from that | not valid | not valid | PASS |
| outside service rejects B's own token | not valid | not valid | PASS |
| outside service rejects the token B handed to D from its own | not valid | not valid | PASS |
| outside service accepts the token E handed to A | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts C's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts D's own registration token | ['read:data:x'] | ['read:data:x'] | PASS |
| outside service accepts unrelated agent E's token | ['read:data:x'] | ['read:data:x'] | PASS |

**Result: 53 of 53 passed.**
