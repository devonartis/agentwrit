# A narrowed app limit reaches existing launch tokens: live test, container mode

**What:** when an operator cuts an app's limit, invitations it already made obey the new limit.  
**Why:** the limit is cut because the app had too much; old invitations must not hand it out.  
**How to run:** `uv run --no-project tests/narrowed-limit/live.py container`  
**Expected:** every row PASS.  
Run 2026-12-23 04:30 at commit 84c6c71.

## N1: two apps, both allowed to read and write

**Who:** Operator  
**Why it matters:** Nothing below means anything without it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| narrowed is registered and signs in | 200 | 200 | PASS |
| other is registered and signs in | 200 | 200 | PASS |

## N2: invitations made, then the limit is cut

**Who:** App, then operator  
**Why it matters:** An operator cuts a limit because the app had too much.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app makes a launch token allowing read and write | 201 | 201 | PASS |

## N3: the old invitation asks for the old permission

**Who:** Agent holding an earlier launch token  
**Why it matters:** If this works, cutting the limit did not cut anything.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| asks for write | 403 scope_violation | 403 scope_violation | PASS |
| gets no token | False | False | PASS |
| refusal is on the record | 1 | 1 | PASS |

## N4: the same invitation inside the new limit

**Who:** The same agent, then an outside service  
**Why it matters:** Honest agents must keep working.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| asks only for read | 200 | 200 | PASS |
| outside service sees these permissions | ['read:data:x'] | ['read:data:x'] | PASS |

## N5: the operator shortens the app's token lifetime

**Who:** Operator, then an agent  
**Why it matters:** A shorter lifetime is a limit too.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app makes a launch token allowing 300 seconds | 201 | 201 | PASS |
| the agent token lasts no longer than 60 seconds | 200 True | 200 True | PASS |

## N6: the other app

**Who:** Other app  
**Why it matters:** Cutting one app's limit must not touch another.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| registers an agent that writes, for 300 seconds | 200 300 | 200 300 | PASS |

**Result: 11 of 11 passed.**
