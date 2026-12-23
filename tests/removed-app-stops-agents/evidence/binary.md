# Removing an app also stops its agents: live test, binary mode

**Who:** an operator, three applications and their agents, and an outside data service.  
**What:** the operator removes an application. Its agents, and any agent they passed access to, must be shut out at once.  
**Why:** an application is removed when it is no longer trusted. If its agents carried on, someone we just shut out would still be reading data.  
**How to run:** `uv run --no-project tests/removed-app-stops-agents/live.py binary`  
**Expected:** the removed app's agents are refused everywhere, also after a restart, and nobody else notices. Every row PASS.  
In the tables, 200 is the broker's code for yes and 401 its code for refused.  
Run 2026-12-23 09:06 at commit bb9e1bc.

## A8 [ACCEPTANCE], first half: an agent signs up on the earlier version

**Who:** Operator, an app and its agent  
**Why it matters:** People upgrade a running system. They must know what the new version does not reach.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agent signs up on the earlier version | 200 | 200 | PASS |
| outside service serves it; the token names no app | served, app (not named) | served, app (not named) | PASS |

## A1 [PRECONDITION]: three apps with agents

**Who:** Operator, three apps and their agents  
**Why it matters:** Nothing below means anything unless everyone really works first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the three apps sign in | True | True | PASS |
| agents signed up, of six | 6 | 6 | PASS |

## A2 [ACCEPTANCE]: before removal

**Who:** Agents of the app that will be removed, and an outside service  
**Why it matters:** If these were not working, refusing them later would prove nothing.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| first agent renews | 200 | 200 | PASS |
| first agent hands access to the second | 200 | 200 | PASS |
| second agent hands that access to the third | 200 | 200 | PASS |
| outside service serves it and sees the app: first agent, renewed token | served, app app-leaving-57d5e4-2fed98 | served, app app-leaving-57d5e4-2fed98 | PASS |
| outside service serves it and sees the app: second agent, handed-on token | served, app app-leaving-57d5e4-2fed98 | served, app app-leaving-57d5e4-2fed98 | PASS |
| outside service serves it and sees the app: third agent, token handed on twice | served, app app-leaving-57d5e4-2fed98 | served, app app-leaving-57d5e4-2fed98 | PASS |
| outside service serves the other app's agent | served, app app-staying-57d5e4-e25505 | served, app app-staying-57d5e4-e25505 | PASS |

## A3 [ACCEPTANCE]: the operator removes the app

**Who:** Operator, then the app's agents  
**Why it matters:** An app is removed when it is no longer trusted. Agents that carry on would still be inside.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| awrit reports it inactive and says its agents are stopped | True | True | PASS |
| outside service refuses: first agent, renewed token | refused | refused | PASS |
| cannot renew: first agent, renewed token | 401 | 401 | PASS |
| cannot hand access on: first agent, renewed token | 401 | 401 | PASS |
| outside service refuses: second agent, handed-on token | refused | refused | PASS |
| cannot renew: second agent, handed-on token | 401 | 401 | PASS |
| cannot hand access on: second agent, handed-on token | 401 | 401 | PASS |
| outside service refuses: third agent, token handed on twice | refused | refused | PASS |
| cannot renew: third agent, token handed on twice | 401 | 401 | PASS |
| cannot hand access on: third agent, token handed on twice | 401 | 401 | PASS |
| outside service refuses: second agent, its own token | refused | refused | PASS |

## A4 [ACCEPTANCE]: everyone else carries on

**Who:** The other app and its agents  
**Why it matters:** Removing one customer must not hurt another.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service serves the other app's agent | served, app app-staying-57d5e4-e25505 | served, app app-staying-57d5e4-e25505 | PASS |
| it renews | 200 | 200 | PASS |
| it hands access on | 200 | 200 | PASS |
| outside service serves the agent it handed to | served, app app-staying-57d5e4-e25505 | served, app app-staying-57d5e4-e25505 | PASS |

## A5 [ACCEPTANCE]: after a broker restart

**Who:** The removed app's agents; the other app's agent  
**Why it matters:** The broker forgets which agents it knew when it restarts. That must not let these back in.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service refuses: first agent, renewed token | refused | refused | PASS |
| cannot renew: first agent, renewed token | 401 | 401 | PASS |
| cannot hand access on: first agent, renewed token | 401 | 401 | PASS |
| outside service refuses: second agent, handed-on token | refused | refused | PASS |
| cannot renew: second agent, handed-on token | 401 | 401 | PASS |
| cannot hand access on: second agent, handed-on token | 401 | 401 | PASS |
| outside service refuses: third agent, token handed on twice | refused | refused | PASS |
| cannot renew: third agent, token handed on twice | 401 | 401 | PASS |
| cannot hand access on: third agent, token handed on twice | 401 | 401 | PASS |
| outside service refuses: second agent, its own token | refused | refused | PASS |
| outside service serves the other app's agent | served, app app-staying-57d5e4-e25505 | served, app app-staying-57d5e4-e25505 | PASS |
| it renews | 200 | 200 | PASS |

## A6 [ACCEPTANCE]: removed after the restart

**Who:** Operator; an agent that signed up before the restart  
**Why it matters:** The broker no longer has this agent on its list, and must stop it anyway.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service still serves it after the restart | served, app app-later-57d5e4-958b1d | served, app app-later-57d5e4-958b1d | PASS |
| app removed; outside service refuses it | refused | refused | PASS |
| it cannot renew | 401 | 401 | PASS |

## A7 [ACCEPTANCE]: cancelling one token

**Who:** Operator; two agents of a working app  
**Why it matters:** Someone in a hurry may cancel one token and believe everything is stopped.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| that token is refused | refused | refused | PASS |
| the token handed on from it still works | served, app app-staying-57d5e4-e25505 | served, app app-staying-57d5e4-e25505 | PASS |
| the reminder is printed | True | True | PASS |
| it is kept out of the result that scripts read | True | True | PASS |
| with --json: the output is only JSON, no reminder | True | True | PASS |
| --level agent prints no reminder | True | True | PASS |
| and stops what was handed on | refused | refused | PASS |

What the operator sees after a token cancel:

```
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
```

## A9 [ACCEPTANCE]: the record

**Who:** Operator  
**Why it matters:** After an incident someone will ask who was stopped and who kept trying.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the removal is recorded once, with the cancel it saved | success | success | PASS |
| the first agent's refused tries, all under its own name | 2 renew, 2 delegate | 2 renew, 2 delegate | PASS |
| every one of them is recorded as denied | True | True | PASS |

```
token_revoked [success] level=agent target=app:app-leaving-57d5e4-2fed98 reason=app removed
token_revoked_access [denied] revoked token used | path=/v1/token/renew
```

## A8 [ACCEPTANCE], second half: after the upgrade

**Who:** Operator, then that agent  
**Why it matters:** This is the known limit. The operator needs the other way to stop such an agent.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app removed; its early agent is still served (known limit) | served, app (not named) | served, app (not named) | PASS |
| operator cancels the agent by its ID; it is refused | refused | refused | PASS |

**Result: 53 of 53 passed.**
