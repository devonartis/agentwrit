# No sign-up on a cancelled task: live test, container mode

**Who:** an operator, applications and their agents, and an outside data service.  
**What:** the operator cancels a task of one application. New agents then try to sign up on it, before and after a restart, and also at the very moment of the cancel. Another application has a task of the same name.  
**Why:** before this change the broker said yes to such an agent and gave it a pass that never worked. The application believed a worker had started, and nothing told it why the work was not done.  
**How to run:** `uv run --no-project tests/no-sign-up-on-cancelled-task/live.py container`  
**Expected:** every agent of the cancelled task is turned away and told the reason, the other application notices nothing, and the log shows who was turned away. Every row with an expected value PASS.  
In the tables, 200 is the broker's code for yes, 401 for refused and 403 for not allowed.  
Run 2026-12-23 20:37 at commit 69dedae.

## C1 [PRECONDITION]: two apps that picked the same task name

**Who:** Operator, two apps and their agents, an outside service  
**Why it matters:** Nothing below means anything unless ordinary work succeeds first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| both apps sign in | [200, 200] | [200, 200] | PASS |
| billing's agent signs up | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |
| shipping's agent signs up | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |

## C2 [ACCEPTANCE]: the task is cancelled before an invited agent signs up

**Who:** Operator, then an agent billing had already invited  
**Why it matters:** If the agent is told yes, the app counts on a worker that can do nothing, and nobody can see why.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the operator cancels billing's task | True | True | PASS |
| the agent signs up: refused, and told why | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | PASS |
| it tries again: same answer, so its invitation was not used up | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [0, 2, 0] | [0, 2, 0] | PASS |
| billing's first agent, refused by the outside service | refused | refused | PASS |

## C3 [ACCEPTANCE]: an agent invited after the cancel

**Who:** Billing and a new agent  
**Why it matters:** An app that was not told about the cancel keeps inviting agents. Each of them must learn the reason.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| a new agent signs up: refused, and told why | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | PASS |

## C4 [ACCEPTANCE]: everyone else carries on

**Who:** Shipping, and billing's other work  
**Why it matters:** Stopping one app's task must not stop another team that happens to use the same name.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| shipping, same task name: a new agent signs up | 200 | 200 | PASS |
| shipping, same task name: the outside service serves it | served | served | PASS |
| billing, another task: a new agent signs up | 200 | 200 | PASS |
| billing, another task: the outside service serves it | served | served | PASS |

## C5 [ACCEPTANCE]: after a broker restart

**Who:** New agents of both apps  
**Why it matters:** A cancel that is forgotten at the next restart is not a cancel.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| billing, cancelled task: a new agent is refused and told why | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | PASS |
| shipping, same task name: a new agent signs up | 200 | 200 | PASS |
| shipping, same task name: the outside service serves it | served | served | PASS |
| billing, another task: a new agent signs up | 200 | 200 | PASS |
| billing, another task: the outside service serves it | served | served | PASS |

## C6 [ACCEPTANCE]: tasks are cancelled while their agents are signing up

**Who:** Operator, billing's agents, an outside service  
**Why it matters:** In an emergency both happen at the same moment. Whoever slips in must still be stopped, and the log must say who did.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| tasks cancelled, with 40 agents each | (any) | 20 | |
| agents that got in just before | (any) | 111 | |
| agents refused with the sentence above | (any) | 689 | |
| of those, refused after their invitation was used up | (any) | 3 | |
| at least 50 agents on each side | True | True | PASS |
| agents that got any other answer | 0 | 0 | PASS |
| agents that got in, refused by the outside service | 111 | 111 | PASS |
| log: agent_registered, token_issued and refusals | [111, 111, 689] | [111, 111, 689] | PASS |
| log: the successes name exactly the agents that got in | True | True | PASS |
| counters: sign-ups that worked, that failed, tokens made | [111, 689, 111] | [111, 689, 111] | PASS |

## C7 [ACCEPTANCE]: a whole app is cancelled, or removed

**Who:** Operator, and invited agents of two more apps  
**Why it matters:** The reason has to be true in each case, and what callers already rely on must not change.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app cancelled: its agent is refused and told why | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | [403, 'forbidden', "the launch token's task or the app that created it has been revoked", 'no token'] | PASS |
| app removed: its agent gets the answer it always got | [401, 'unauthorized', 'launch token: the app that created it was removed', 'no token'] | [401, 'unauthorized', 'launch token: the app that created it was removed', 'no token'] | PASS |

## C8 [ACCEPTANCE]: the record

**Who:** Operator reading the log; auditor reading the database  
**Why it matters:** After an incident someone will ask who still tried to work on the cancelled task.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| searching for the cancelled task finds billing's refused sign-ups (C2 twice, C3, C5) | 4 | 4 | PASS |
| each says denied and gives the reason and the app | [['denied', "the launch token's task or the app that created it has been revoked app_id=app-billing-ddb4fa-6c7727"]] | [['denied', "the launch token's task or the app that created it has been revoked app_id=app-billing-ddb4fa-6c7727"]] | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| secrets handled in this run, more than 100 | True | True | PASS |
| of those, found in the saved log | 0 | 0 | PASS |
| agents that slipped in during C6, still refused by the outside service | 111 | 111 | PASS |

The cancel and the first refusal, as the operator reads them:

```
token_revoked [success] by invoices-ddb4fa, task (none): revoked at level=task target=invoices-ddb4fa app_id=app-billing-ddb4fa-6c7727
registration_policy_violation [denied] by app:app-billing-ddb4fa-6c7727, task invoices-ddb4fa: the launch token's task or the app that created it has been revoked app_id=app-billing-ddb4fa-6c7727
```

**Result: 35 of 35 passed.**
