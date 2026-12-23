# Removing and canceling while the broker is busy: live test, binary mode, BEFORE the fix

**Who:** an operator, six applications and their agents, and an outside data service.  
**What:** the operator removes applications and cancels agents while other agents keep the broker as busy as they can.  
**Why:** an application is removed when it is no longer trusted. If being busy makes the removal fail, it can keep itself inside.  
**How to run:** `BUSY_BEFORE=<folder with the earlier version> uv run --no-project tests/busy-database-waits/live.py binary`  
**Expected:** FAIL rows. This is the version before the fix, under the same load, to show what was wrong.  
Run 2026-12-23 10:12, version before the fix (develop, fb99981).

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
| round 1: tries until the removal worked (errors: 62 x 500) | 1 | 63 | FAIL |
| round 1: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 2: tries until the removal worked (errors: 15 x 500, 1 x 503) | 1 | 17 | FAIL |
| round 2: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 3: tries until the removal worked (errors: none) | 1 | 1 | PASS |
| round 3: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 4: tries until the removal worked (errors: 8 x 500) | 1 | 9 | FAIL |
| round 4: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 5: tries until the removal worked (errors: 22 x 500) | 1 | 23 | FAIL |
| round 5: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| requests by these agents that failed with a server error, of 80522 | 0 | 39893 | FAIL |
| slowest removal that worked, sign-in included | under 3 s | 2.801 s | PASS |

## B3 [ACCEPTANCE]: cancel at every level, 5 rounds

**Who:** Operator; other agents, working nonstop  
**Why it matters:** In an incident the operator has seconds, and each failed try is time the wrong agent is still inside.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| level token: cancels that worked on the first try (errors: 93 x 503) | 5 | 0 | FAIL |
| level agent: cancels that worked on the first try (errors: 99 x 503) | 5 | 0 | FAIL |
| level task: cancels that worked on the first try (errors: 75 x 503) | 5 | 0 | FAIL |
| level chain: cancels that worked on the first try (errors: 84 x 503) | 5 | 0 | FAIL |
| outside service refuses every canceled agent | 20 | 20 | PASS |
| requests by the other agents that failed with a server error, of 210072 | 0 | 103620 | FAIL |
| slowest cancel that worked, sign-in included | under 3 s | 2.715 s | PASS |

## B4 [ACCEPTANCE]: nobody else notices

**Who:** Outside service, health monitor and an auditor, asking all the time during B2 and B3  
**Why it matters:** A fix that makes removal work by making everyone wait would only move the problem.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| good agent wrongly refused, of 16391 requests | 0 | 0 | PASS |
| longest wait for the outside service (middle value 1 ms) | under 1 s | 2.824 s | FAIL |
| health checks not answered, of 3409 | 0 | 0 | PASS |
| longest wait for the health check | under 1 s | 2.981 s | FAIL |

All 211 audit searches worked.

Load: 8 agents, 30 to 1770 requests a second.

**Result: 13 of 25 passed.**
