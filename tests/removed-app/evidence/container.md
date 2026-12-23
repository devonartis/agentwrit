# A removed app is cut off: live test, container mode

**What:** removing an app cancels its token and its unused invitations.  
**Why:** an app is usually removed because its secret leaked.  
**How to run:** `uv run --no-project tests/removed-app/live.py container`  
**Expected:** every row PASS.  
Run 2026-12-23 03:59 at commit 0307e47.

## R1: two apps

**Who:** Operator  
**Why it matters:** Nothing below means anything without it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| victim is registered and signs in | 200 | 200 | PASS |
| bystander is registered and signs in | 200 | 200 | PASS |

## R2: before removal

**Who:** Victim app and its agent  
**Why it matters:** The token must really work, or refusing it proves nothing.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| victim creates a launch token | 201 | 201 | PASS |
| its agent registers | 200 | 200 | PASS |
| victim creates a second launch token and leaves it unused | 201 | 201 | PASS |
| broker calls victim's token valid | True | True | PASS |

## R3-R5: the operator removes the app

**Who:** Operator, then whoever holds the leaked token  
**Why it matters:** An app is usually removed because its secret leaked. The door must be shut.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| awrit reports the app removed | inactive | inactive | PASS |
| old app token creates a launch token | 401 | 401 | PASS |
| unused launch token registers an agent | 401 | 401 | PASS |
| an outside service is told the old token is valid | False | False | PASS |

## R6: after a broker restart

**Who:** Whoever holds the leaked token  
**Why it matters:** A restart must not reopen the door.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| old app token creates a launch token | 401 | 401 | PASS |
| another app's token still works (control) | 201 | 201 | PASS |

## R7: everyone else

**Who:** Bystander app; victim's running agent  
**Why it matters:** Removing one app must not break others.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| bystander registers an agent | 201 200 | 201 200 | PASS |
| victim's already registered agent renews (unchanged by design) | 200 | 200 | PASS |

## R8: the record

**Who:** Operator  
**Why it matters:** The operator must be able to see the leaked invitation being tried.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| refused invitation is on the record, naming the app | 1 | 1 | PASS |

**Result: 15 of 15 passed.**
