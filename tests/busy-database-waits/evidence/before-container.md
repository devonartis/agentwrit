# Removing and canceling while the broker is busy: live test, container mode, BEFORE the fix

**Who:** an operator, six applications and their agents, and an outside data service.  
**What:** the operator removes applications and cancels agents while other agents keep the broker as busy as they can.  
**Why:** an application is removed when it is no longer trusted. If being busy makes the removal fail, it can keep itself inside.  
**How to run:** `BUSY_BEFORE=<folder with the earlier version> uv run --no-project tests/busy-database-waits/live.py container`  
**Expected:** FAIL rows. This is the version before the fix, under the same load, to show what was wrong.  
Run 2026-12-23 10:08, version before the fix (develop, fb99981).

## B1 [PRECONDITION]: everyone works first

**Who:** Operator, six apps and their agents, an outside service  
**Why it matters:** Nothing below means anything unless everyone really works first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agents signed up | 70 | 70 | PASS |
| outside service serves them all | 70 | 70 | PASS |

## B2 [ACCEPTANCE]: remove a busy app, 5 rounds

**Who:** Operator; the app's agents, working nonstop  
**Why it matters:** An app is removed when it is no longer trusted. If it can hold off its own removal by being busy, we cannot shut it out.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| round 1: tries until the removal worked (errors: 70 x 500) | 1 | 71 | FAIL |
| round 1: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 2: tries until the removal worked (errors: 64 x 500) | 1 | 65 | FAIL |
| round 2: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 3: tries until the removal worked (errors: 32 x 500) | 1 | 33 | FAIL |
| round 3: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 4: tries until the removal worked (errors: 46 x 500) | 1 | 47 | FAIL |
| round 4: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 5: tries until the removal worked (errors: 21 x 500) | 1 | 22 | FAIL |
| round 5: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| requests by these agents that failed with a server error, of 69544 | 0 | 33781 | FAIL |
| slowest removal that worked, sign-in included | under 3 s | 0.301 s | PASS |

## B3 [ACCEPTANCE]: cancel at every level, 5 rounds

**Who:** Operator; other agents, working nonstop  
**Why it matters:** In an incident the operator has seconds, and each failed try is time the wrong agent is still inside.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| level token: cancels that worked on the first try (errors: 121 x 503) | 5 | 0 | FAIL |
| level agent: cancels that worked on the first try (errors: 24 x 503) | 5 | 0 | FAIL |
| level task: cancels that worked on the first try (errors: 62 x 503) | 5 | 0 | FAIL |
| level chain: cancels that worked on the first try (errors: 57 x 503) | 5 | 1 | FAIL |
| outside service refuses every canceled agent | 20 | 20 | PASS |
| requests by the other agents that failed with a server error, of 62874 | 0 | 30390 | FAIL |
| slowest cancel that worked, sign-in included | under 3 s | 3.367 s | FAIL |

## B4 [ACCEPTANCE]: nobody else notices

**Who:** Outside service, health monitor and an auditor, asking all the time during B2 and B3  
**Why it matters:** A fix that makes removal work by making everyone wait would only move the problem.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| good agent wrongly refused, of 18548 requests | 0 | 0 | PASS |
| longest wait for the outside service (middle value 2 ms) | under 1 s | 1.081 s | FAIL |
| health checks not answered, of 3589 | 0 | 0 | PASS |
| longest wait for the health check | under 1 s | 3.122 s | FAIL |

All 221 audit searches worked.

Load: 8 agents, 442 to 679 requests a second.

**Result: 11 of 25 passed.**
