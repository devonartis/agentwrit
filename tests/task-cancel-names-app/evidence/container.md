# Cancelling a task names the app: live test, container mode

**Who:** an operator, two applications and their agents, and an outside data service.  
**What:** two applications, billing and shipping, each picked the same name for a task. The operator cancels billing's. Billing's agents on it must stop, with everything they lent out. Shipping's must carry on as if nothing happened.  
**Why:** if a cancel also hit the other application, stopping one team's faulty agent would shut down another team in the middle of its work, and an operator who fears that will hesitate in an emergency.  
**How to run:** `uv run --no-project tests/task-cancel-names-app/live.py container`  
**Expected:** a cancel without an application, or with a mistyped one, is refused and stops nobody. A cancel that names billing stops billing's agents on that task only, also after a restart. Every row PASS.  
In the tables, 200 is the broker's code for yes, 400 for an incomplete request, 401 for refused, 403 for not allowed and 404 for unknown.  
Run 2026-12-23 20:39 at commit 69dedae.

## N1 [PRECONDITION]: two apps that picked the same task name

**Who:** Operator, two apps and their agents, an outside service  
**Why it matters:** Nothing below means anything unless everyone really works first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| billing signs in | 200 | 200 | PASS |
| shipping signs in | 200 | 200 | PASS |
| agents signed up, of five | 5 | 5 | PASS |
| both leads work on a task of the same name | ['task-001-ebdf87', 'task-001-ebdf87'] | ['task-001-ebdf87', 'task-001-ebdf87'] | PASS |
| billing's lead hands access to its helper | 200 | 200 | PASS |
| that helper hands it on to the clerk | 200 | 200 | PASS |
| shipping's lead hands access to its helper | 200 | 200 | PASS |
| outside service serves: billing's lead | served | served | PASS |
| outside service serves: billing's helper, token from the lead | served | served | PASS |
| outside service serves: billing's clerk, token passed on by the helper | served | served | PASS |
| outside service serves: billing's helper, own token | served | served | PASS |
| outside service serves: billing's clerk, own token | served | served | PASS |
| outside service serves: shipping's lead | served | served | PASS |
| outside service serves: shipping's helper, token from the lead | served | served | PASS |

## N2 [ACCEPTANCE]: a cancel that does not name the app

**Who:** Operator, and an old script of the operator's  
**Why it matters:** If this were quietly accepted, someone would believe a task was stopped, or stop another team's work.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| awrit refuses | True | True | PASS |
| awrit says what to add | True | True | PASS |
| the broker refuses the old script | 400 | 400 | PASS |
| the broker says what to add | app_id is required for level task: name the app whose task to revoke | app_id is required for level task: name the app whose task to revoke | PASS |
| outside service serves: billing's lead | served | served | PASS |
| outside service serves: billing's helper, token from the lead | served | served | PASS |
| outside service serves: billing's clerk, token passed on by the helper | served | served | PASS |
| outside service serves: billing's helper, own token | served | served | PASS |
| outside service serves: billing's clerk, own token | served | served | PASS |
| outside service serves: shipping's lead | served | served | PASS |
| outside service serves: shipping's helper, token from the lead | served | served | PASS |

## N3 [ACCEPTANCE]: a mistyped app

**Who:** Operator  
**Why it matters:** In a hurry people mistype. Being told 'done' while the agent works on is the worst answer.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| awrit fails | True | True | PASS |
| the operator reads that the app is not known | True | True | PASS |
| naming an app for another level is refused | True | True | PASS |
| the broker refuses that too | 400 | 400 | PASS |
| outside service serves: billing's lead | served | served | PASS |
| outside service serves: billing's helper, token from the lead | served | served | PASS |
| outside service serves: billing's clerk, token passed on by the helper | served | served | PASS |
| outside service serves: billing's helper, own token | served | served | PASS |
| outside service serves: billing's clerk, own token | served | served | PASS |
| outside service serves: shipping's lead | served | served | PASS |
| outside service serves: shipping's helper, token from the lead | served | served | PASS |

## N4 [ACCEPTANCE]: the operator cancels billing's task

**Who:** Operator, then billing's agents  
**Why it matters:** A task is cancelled when it has gone wrong. Every way in that it had must close at once.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the cancel is accepted | True | True | PASS |
| the answer names the task and the app | ['task-001-ebdf87', 'app-billing-ebdf87-19f1f5'] | ['task-001-ebdf87', 'app-billing-ebdf87-19f1f5'] | PASS |
| outside service refuses: billing's lead | refused | refused | PASS |
| cannot renew: billing's lead | 401 | 401 | PASS |
| cannot hand access on: billing's lead | 401 | 401 | PASS |
| outside service refuses: billing's helper, token from the lead | refused | refused | PASS |
| cannot renew: billing's helper, token from the lead | 401 | 401 | PASS |
| cannot hand access on: billing's helper, token from the lead | 401 | 401 | PASS |
| outside service refuses: billing's clerk, token passed on by the helper | refused | refused | PASS |
| cannot renew: billing's clerk, token passed on by the helper | 401 | 401 | PASS |
| cannot hand access on: billing's clerk, token passed on by the helper | 401 | 401 | PASS |

## N5 [ACCEPTANCE]: shipping does not notice

**Who:** Shipping's agents, on a task of the same name  
**Why it matters:** Stopping one team's task must never stop another team's work. This is what the change is for.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service serves: shipping's lead | served | served | PASS |
| outside service serves: shipping's helper, token from the lead | served | served | PASS |
| shipping's lead renews | 200 | 200 | PASS |
| the outside service serves the renewed token | served | served | PASS |
| shipping's lead hands access on again | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |

## N6 [ACCEPTANCE]: the rest of billing

**Who:** Billing's other agents  
**Why it matters:** Nobody may lend access to the cancelled task, and the app's other work must go on.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| billing's clerk hands access to the cancelled lead: refused | 403 | 403 | PASS |
| the reason is said plainly | the receiving agent, its task or the access being handed on has been revoked | the receiving agent, its task or the access being handed on has been revoked | PASS |
| no token is given out | False | False | PASS |
| outside service serves: billing's helper, own token | served | served | PASS |
| outside service serves: billing's clerk, own token | served | served | PASS |
| billing's clerk renews | 200 | 200 | PASS |

## N7 [ACCEPTANCE]: after a broker restart

**Who:** The same agents, and new ones in both apps  
**Why it matters:** The broker forgets which agents it knew when it restarts. The cancel must still know whose task it was.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| outside service refuses: billing's lead | refused | refused | PASS |
| cannot renew: billing's lead | 401 | 401 | PASS |
| cannot hand access on: billing's lead | 401 | 401 | PASS |
| outside service refuses: billing's helper, token from the lead | refused | refused | PASS |
| cannot renew: billing's helper, token from the lead | 401 | 401 | PASS |
| cannot hand access on: billing's helper, token from the lead | 401 | 401 | PASS |
| outside service refuses: billing's clerk, token passed on by the helper | refused | refused | PASS |
| cannot renew: billing's clerk, token passed on by the helper | 401 | 401 | PASS |
| cannot hand access on: billing's clerk, token passed on by the helper | 401 | 401 | PASS |
| outside service serves: billing's helper, own token | served | served | PASS |
| outside service serves: billing's clerk, own token | served | served | PASS |
| outside service serves: shipping's lead | served | served | PASS |
| outside service serves: shipping's helper, token from the lead | served | served | PASS |
| shipping's lead renews | 200 | 200 | PASS |
| new agents signed up, of three | 3 | 3 | PASS |
| outside service serves: shipping's new agent on that task name | served | served | PASS |
| shipping hands access to it | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |
| billing's new agent on that task name cannot sign up, and is told why | [403, "the launch token's task or the app that created it has been revoked"] | [403, "the launch token's task or the app that created it has been revoked"] | PASS |
| it gets no token | False | False | PASS |

## N8 [ACCEPTANCE]: a task of an app that was removed

**Who:** Operator  
**Why it matters:** During an incident people remove the app first and then cancel what it was doing. Neither may be an error.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| cancelling the removed app's task is accepted | [True, 'app-shipping-ebdf87-df3959'] | [True, 'app-shipping-ebdf87-df3959'] | PASS |
| outside service refuses: shipping's lead | refused | refused | PASS |
| outside service still serves: billing's helper | served | served | PASS |

## N9 [ACCEPTANCE]: the record

**Who:** Operator  
**Why it matters:** After an incident someone will ask whose task was stopped.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| task cancels recorded: one for each accepted, none for the refused | 2 | 2 | PASS |
| the record names billing and the task | 1 | 1 | PASS |
| the record names shipping and the task | 1 | 1 | PASS |

```
token_revoked [success] revoked at level=task target=task-001-ebdf87 app_id=app-billing-ebdf87-19f1f5
token_revoked [success] revoked at level=task target=task-001-ebdf87 app_id=app-shipping-ebdf87-df3959
```

**Result: 86 of 86 passed.**
