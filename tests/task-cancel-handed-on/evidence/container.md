# Cancelling a task also stops access handed on to its agents: live test, container mode

**Who:** an operator, an application and its agents, and an outside data service.  
**What:** agents lend each other access to get work done. The operator cancels one task. Its agents must lose their own access, everything they borrowed and everything they lent out.  
**Why:** a task is cancelled when something has gone wrong with it. If its agents kept borrowed access, the operator would believe the problem is stopped while it is still reading data.  
**How to run:** `uv run --no-project tests/task-cancel-handed-on/live.py container`  
**Expected:** the cancelled task's agents are refused everywhere, also after a restart, nobody can lend them access again, and the other tasks carry on. Every row PASS.  
In the tables, 200 is the broker's code for yes, 401 its code for refused and 403 its code for not allowed.  
Run 2026-12-23 22:38 at commit e8415da.

## T1 [PRECONDITION]: an app and its agents

**Who:** Operator, an app and its agents  
**Why it matters:** Nothing below means anything unless everyone really works first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| the app signs in | 200 | 200 | PASS |
| agents signed up, of seven | 7 | 7 | PASS |

## T2 [ACCEPTANCE]: before any cancel

**Who:** The agents, and an outside service  
**Why it matters:** If these were not working, refusing them later would prove nothing.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| lead hands access to the helper | 200 | 200 | PASS |
| helper hands that access to the reviewer | 200 | 200 | PASS |
| lead hands access to the backup | 200 | 200 | PASS |
| in another pair, giver hands access to receiver | 200 | 200 | PASS |
| outside service serves: helper, own token | served | served | PASS |
| outside service serves: helper, token from the lead | served | served | PASS |
| outside service serves: reviewer, token passed on by the helper | served | served | PASS |
| outside service serves: lead | served | served | PASS |
| outside service serves: backup, token from the lead | served | served | PASS |
| outside service serves: reviewer, own token | served | served | PASS |
| outside service serves: giver | served | served | PASS |
| outside service serves: receiver, token from the giver | served | served | PASS |

## T3 [ACCEPTANCE]: the operator cancels the helper's task

**Who:** Operator, then the agents  
**Why it matters:** A task is cancelled when it has gone wrong. An agent that keeps borrowed access is still inside.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| awrit revoke --level task | True | True | PASS |
| outside service refuses: helper, own token | refused | refused | PASS |
| cannot renew: helper, own token | 401 | 401 | PASS |
| cannot hand access on: helper, own token | 401 | 401 | PASS |
| outside service refuses: helper, token from the lead | refused | refused | PASS |
| cannot renew: helper, token from the lead | 401 | 401 | PASS |
| cannot hand access on: helper, token from the lead | 401 | 401 | PASS |
| outside service refuses: reviewer, token passed on by the helper | refused | refused | PASS |
| cannot renew: reviewer, token passed on by the helper | 401 | 401 | PASS |
| cannot hand access on: reviewer, token passed on by the helper | 401 | 401 | PASS |

## T4 [ACCEPTANCE]: nobody hands access to the cancelled task

**Who:** The lead  
**Why it matters:** Otherwise the first agent would be told yes, and count on a helper whose access never works.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| to the helper again: refused | 403 | 403 | PASS |
| to the helper again: the reason is said plainly | the receiving agent, its task or the access being handed on has been revoked | the receiving agent, its task or the access being handed on has been revoked | PASS |
| to the helper again: no token is given out | False | False | PASS |
| to a second agent on that task: refused | 403 | 403 | PASS |
| to a second agent on that task: the reason is said plainly | the receiving agent, its task or the access being handed on has been revoked | the receiving agent, its task or the access being handed on has been revoked | PASS |
| to a second agent on that task: no token is given out | False | False | PASS |

## T5 [ACCEPTANCE]: everyone else carries on

**Who:** The lead, the backup and the reviewer  
**Why it matters:** Stopping one task must not stop the others.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service serves: lead | served | served | PASS |
| outside service serves: backup, token from the lead | served | served | PASS |
| outside service serves: reviewer, own token | served | served | PASS |
| lead renews | 200 | 200 | PASS |
| lead hands the work to the reviewer directly | 200 | 200 | PASS |
| outside service serves: reviewer, token from the lead | served | served | PASS |

## T6 [ACCEPTANCE]: the giver's task is cancelled

**Who:** Operator, then the other pair  
**Why it matters:** Access must also end when the agent it came from is stopped.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| awrit revoke --level task | True | True | PASS |
| outside service refuses: giver | refused | refused | PASS |
| outside service refuses: receiver, token from the giver | refused | refused | PASS |
| outside service serves: receiver, own token | served | served | PASS |

## T7 [ACCEPTANCE]: after a broker restart

**Who:** The same agents; two new ones; the operator  
**Why it matters:** The broker forgets which agents it knew when it restarts. That must not let these back in.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service refuses: helper, own token | refused | refused | PASS |
| cannot renew: helper, own token | 401 | 401 | PASS |
| cannot hand access on: helper, own token | 401 | 401 | PASS |
| outside service refuses: helper, token from the lead | refused | refused | PASS |
| cannot renew: helper, token from the lead | 401 | 401 | PASS |
| cannot hand access on: helper, token from the lead | 401 | 401 | PASS |
| outside service refuses: reviewer, token passed on by the helper | refused | refused | PASS |
| cannot renew: reviewer, token passed on by the helper | 401 | 401 | PASS |
| cannot hand access on: reviewer, token passed on by the helper | 401 | 401 | PASS |
| outside service serves: lead | served | served | PASS |
| a new agent on the cancelled task cannot sign up, and is told why | [403, "the launch token's task or the app that created it has been revoked"] | [403, "the launch token's task or the app that created it has been revoked"] | PASS |
| it gets no token | False | False | PASS |
| a new lead and a new backup sign up | [200, 200] | [200, 200] | PASS |
| the new lead hands access to the new backup | 200 | 200 | PASS |
| outside service serves: new backup, token from the new lead | served | served | PASS |
| outside service still serves: backup, token from before the restart | served | served | PASS |
| operator now cancels the lead's task | True | True | PASS |
| outside service refuses: backup, token from before the restart | refused | refused | PASS |
| outside service serves: backup, own token | served | served | PASS |

## T8 [ACCEPTANCE]: the record

**Who:** Operator  
**Why it matters:** After an incident someone will ask what was stopped and who kept trying.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the cancel is recorded once | success | success | PASS |
| the lead's two refused hand-ons are recorded under its name, with the reason | denied, denied | denied, denied | PASS |
| they name the two agents that were refused | True | True | PASS |
| the helper's refused tries, before and after the restart | 4 renew, 4 delegate | 4 renew, 4 delegate | PASS |

```
token_revoked [success] revoked at level=task target=helper-c5ea07 app_id=app-crew-c5ea07-72c0c5
scope_violation [denied] delegation refused | caller=spiffe://agentwrit.local/agent/ops/lead-c5ea07/165dc0a96ad44ee9 | target=spiffe://agentwrit.local/agent/ops/helper-c5ea07/dcb2d9277dbf02c5 | the receiving agent, its task or the access being handed on has been revoked
token_revoked_access [denied] revoked token used | path=/v1/token/renew | jti=c4a2bed9c1a357545c979e3a0aef0cb9 | canceled_tasks=[helper-c5ea07]
```

**Result: 64 of 64 passed.**
