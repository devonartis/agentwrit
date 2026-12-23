# Removing and canceling while the broker is busy: live test, container mode

**Who:** an operator, six applications and their agents, and an outside data service.  
**What:** the operator removes applications and cancels agents while other agents keep the broker as busy as they can.  
**Why:** an application is removed when it is no longer trusted. If being busy makes the removal fail, it can keep itself inside.  
**How to run:** `uv run --no-project tests/busy-database-waits/live.py container`  
**Expected:** every removal and cancel works on the first try, nobody else waits long, and a cancel that cannot be saved says so quickly. Every row PASS.  
Run 2026-12-23 13:22, at commit 0743b8f.

## B1 [PRECONDITION]: everyone works first

**Who:** Operator, six apps and their agents, an outside service  
**Why it matters:** Nothing below means anything unless everyone really works first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agents signed up | 72 | 72 | PASS |
| outside service serves them all | 72 | 72 | PASS |

## B2 [ACCEPTANCE]: remove a busy app, 5 rounds

**Who:** Operator; the app's agents, working nonstop  
**Why it matters:** An app is removed when it is no longer trusted. If it can hold off its own removal by being busy, we cannot shut it out.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| round 1: tries until the removal worked (errors: none) | 1 | 1 | PASS |
| round 1: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 2: tries until the removal worked (errors: none) | 1 | 1 | PASS |
| round 2: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 3: tries until the removal worked (errors: none) | 1 | 1 | PASS |
| round 3: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 4: tries until the removal worked (errors: none) | 1 | 1 | PASS |
| round 4: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| round 5: tries until the removal worked (errors: none) | 1 | 1 | PASS |
| round 5: outside service refuses all its agents and what they handed on | 16 | 16 | PASS |
| requests by these agents that failed with a server error, of 1796 | 0 | 0 | PASS |
| slowest removal that worked, sign-in included | under 3 s | 0.355 s | PASS |

## B3 [ACCEPTANCE]: cancel at every level, 5 rounds

**Who:** Operator; other agents, working nonstop  
**Why it matters:** In an incident the operator has seconds, and each failed try is time the wrong agent is still inside.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| level token: cancels that worked on the first try (errors: none) | 5 | 5 | PASS |
| level agent: cancels that worked on the first try (errors: none) | 5 | 5 | PASS |
| level task: cancels that worked on the first try (errors: none) | 5 | 5 | PASS |
| level chain: cancels that worked on the first try (errors: none) | 5 | 5 | PASS |
| outside service refuses every canceled agent | 20 | 20 | PASS |
| requests by the other agents that failed with a server error, of 1578 | 0 | 0 | PASS |
| slowest cancel that worked, sign-in included | under 3 s | 0.312 s | PASS |

## B4 [ACCEPTANCE]: nobody else notices

**Who:** Outside service, health monitor and an auditor, asking all the time during B2 and B3  
**Why it matters:** A fix that makes removal work by making everyone wait would only move the problem.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| good agent wrongly refused, of 1076 requests | 0 | 0 | PASS |
| longest wait for the outside service (middle value 2 ms) | under 1 s | 0.010 s | PASS |
| health checks not answered, of 251 | 0 | 0 | PASS |
| longest wait for the health check | under 1 s | 0.022 s | PASS |

All 14 audit searches worked.

Load: 8 agents, 212 to 254 requests a second.

## B7 [ACCEPTANCE]: 20 copies of one renewal at the same moment

**Who:** An agent, or someone who got hold of its key  
**Why it matters:** A renewal swaps an old token for a new one. If copies all got a new token, one permission would quietly become many.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| broker idle: tokens renewed more than once, of 200 | 0 | 0 | PASS |
| broker idle: tokens where no copy worked | 0 | 0 | PASS |
| broker idle: what a canceled token is told | noted | 401 token verification failed | |
| broker idle: copies refused with exactly that answer | 3800 | 3800 | PASS |
| broker idle: audit entries for them, and one for the check above | 3801 | 3801 | PASS |
| broker busy: tokens renewed more than once, of 200 | 0 | 0 | PASS |
| broker busy: tokens where no copy worked | 0 | 0 | PASS |
| broker busy: what a canceled token is told | noted | 401 token verification failed | |
| broker busy: copies refused with exactly that answer | 3800 | 3800 | PASS |
| broker busy: audit entries for them, and one for the check above | 3801 | 3801 | PASS |

## B5 [ACCEPTANCE]: after a broker restart

**Who:** Outside service  
**Why it matters:** A cancel that is forgotten at the next restart is not a cancel.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agents of removed apps, and what they handed on, refused | 80 | 80 | PASS |
| canceled agents refused | 20 | 20 | PASS |
| the agent left alone | served | served | PASS |

## B6 [ACCEPTANCE]: a cancel that really cannot be saved

**Who:** Operator, while another program holds the database  
**Why it matters:** The operator must hear quickly that it did not work, and nobody else may be held up meanwhile.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| awrit fails and says 503, not saved | True | True | PASS |
| time until the operator hears it, sign-in included | under 3 s | 0.249 s | PASS |
| the agent is blocked anyway | refused | refused | PASS |
| good agent wrongly refused meanwhile, of 80 requests | 0 | 0 | PASS |
| longest wait for the outside service meanwhile | under 1 s | 0.013 s | PASS |
| the database is free: the operator repeats it, tries | 1 | 1 | PASS |
| audit entries still waiting to be saved | 0 | 0 | PASS |
| after another restart that agent is still | refused | refused | PASS |

**Result: 44 of 44 passed.**
