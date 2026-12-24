# A refused sign-up leaves nothing: live test, container mode

**Who:** an operator, applications with many agents, and an outside data service.  
**What:** while an application's agents are signing up, the operator removes the application or takes a permission away from it. Some agents get in just before, the others are refused. We compare what each agent was told with what the log and the counters say.  
**Why:** the log is where the operator looks to learn who came in. Before this change it could say that an agent of a removed application came in although the agent had been turned away.  
**How to run:** `uv run --no-project tests/refused-sign-up-leaves-nothing/live.py container`  
**Expected:** the numbers agree exactly: one success for each agent that got in, one refusal for each agent turned away. Every row with an expected value PASS.  
In the tables, 200 is the broker's code for yes, 401 for refused and 403 for not allowed.  
Run 2026-12-23 21:28 at commit 1e0322e.

## S1 [PRECONDITION]: an app and an agent that work

**Who:** Operator, an app and its agent, an outside service  
**Why it matters:** Nothing below means anything unless ordinary work succeeds first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| the agent signs up | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |
| its invitation works once only | True | True | PASS |

## S2 [ACCEPTANCE]: a sign-up that succeeds leaves what it always left

**Who:** Agent; operator reading the log  
**Why it matters:** The fix must not cost the operator the record of the agents that really came in.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the entries, in order | ['agent_registered', 'token_issued'] | ['agent_registered', 'token_issued'] | PASS |
| both name the agent and say success | [['spiffe://agentwrit.local/agent/ops/steady-c204ae/3d79a74aa78038e4', 'success'], ['spiffe://agentwrit.local/agent/ops/steady-c204ae/3d79a74aa78038e4', 'success']] | [['spiffe://agentwrit.local/agent/ops/steady-c204ae/3d79a74aa78038e4', 'success'], ['spiffe://agentwrit.local/agent/ops/steady-c204ae/3d79a74aa78038e4', 'success']] | PASS |
| their text | ['Agent registered with scope [write:data:x] app_id=app-steady-c204ae-714400', 'Token issued, jti=<id>, ttl=1800, sid=<id> app_id=app-steady-c204ae-714400'] | ['Agent registered with scope [write:data:x] app_id=app-steady-c204ae-714400', 'Token issued, jti=<id>, ttl=1800, sid=<id> app_id=app-steady-c204ae-714400'] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [1, 0, 1] | [1, 0, 1] | PASS |

## S3 [ACCEPTANCE]: an app is removed while its agents are signing up

**Who:** Operator, apps and their agents  
**Why it matters:** In an emergency the operator reads the log to see who came in. An agent that was refused but is logged as a success sends them after somebody who does not exist.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| apps used, with 60 agents each | (any) | 20 | |
| agents that got in just before | (any) | 454 | |
| of those, with an entry logged after the operator's change | (any) | 55 | |
| agents refused | (any) | 746 | |
| of those, refused after their invitation was used up | (any) | 0 | |
| at least 50 agents on each side | enough | enough | PASS |
| agents that got any other answer | 0 | 0 | PASS |
| the answer to a refused agent | [(401, 'launch token: the app that created it was removed')] | [(401, 'launch token: the app that created it was removed')] | PASS |
| log: agent_registered entries, one for each agent that got in | 454 | 454 | PASS |
| log: token_issued entries, one for each agent that got in | 454 | 454 | PASS |
| log: success entries for agents nobody has | 0 | 0 | PASS |
| log: refusals that name the app, one for each refused agent | 746 | 746 | PASS |
| log: the text of a refusal | ['launch token of a removed app app_id=<app>'] | ['launch token of a removed app app_id=<app>'] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [454, 746, 454] | [454, 746, 454] | PASS |

From one of these apps: the operator's change, the last agent that got in and refusals after it, as the operator reads them:

```
app_deregistered [success] by (nobody): app_id=app-leaving-4-c204ae-a1820a name=leaving-4-c204ae deregistered_by=admin
registration_policy_violation [denied] by app:app-leaving-4-c204ae-a1820a: launch token of a removed app app_id=app-leaving-4-c204ae-a1820a
token_issued [success] by spiffe://agentwrit.local/agent/ops/leaving-4-c204ae/abc7b12df262d35a: Token issued, jti=a943c5b0d1c98226db2c1390c579bda6, ttl=1800, sid=de3cf68ed4484ce640a499985153c59c app_id=app-leaving-4-c204ae-a1820a
registration_policy_violation [denied] by app:app-leaving-4-c204ae-a1820a: launch token of a removed app app_id=app-leaving-4-c204ae-a1820a
registration_policy_violation [denied] by app:app-leaving-4-c204ae-a1820a: launch token of a removed app app_id=app-leaving-4-c204ae-a1820a
```

## S4 [ACCEPTANCE]: agents that got in just before are stopped

**Who:** Agents of the removed apps, an outside service  
**Why it matters:** An app is removed because it is no longer trusted. No agent of it may keep working because it was quick.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agents that got in, refused by the outside service | 454 | 454 | PASS |

## S5 [ACCEPTANCE]: a permission is taken away while agents are signing up with it

**Who:** Operator, apps and their agents, an outside service  
**Why it matters:** The operator takes writing away from an app. The log has to show exactly which agents can still write.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| apps used, with 60 agents each | (any) | 20 | |
| agents that got in just before | (any) | 445 | |
| of those, with an entry logged after the operator's change | (any) | 63 | |
| agents refused | (any) | 755 | |
| of those, refused after their invitation was used up | (any) | 0 | |
| at least 50 agents on each side | enough | enough | PASS |
| agents that got any other answer | 0 | 0 | PASS |
| the answer to a refused agent | [(403, 'requested scope exceeds allowed scope')] | [(403, 'requested scope exceeds allowed scope')] | PASS |
| log: agent_registered entries, one for each agent that got in | 445 | 445 | PASS |
| log: token_issued entries, one for each agent that got in | 445 | 445 | PASS |
| log: success entries for agents nobody has | 0 | 0 | PASS |
| log: refusals that name the app, one for each refused agent | 755 | 755 | PASS |
| log: the text of a refusal | ["scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=<app>"] | ["scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=<app>"] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [445, 755, 445] | [445, 755, 445] | PASS |
| agents that got in just before keep working, like all running agents | 445 | 445 | PASS |
| an agent signs up within the new limit | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |

From one of these apps: the operator's change, the last agent that got in and refusals after it, as the operator reads them:

```
app_updated [success] by (nobody): app_id=app-limited-4-c204ae-73bd18 scopes=[read:data:*] updated_by=admin
registration_policy_violation [denied] by app:app-limited-4-c204ae-73bd18: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-4-c204ae-73bd18
token_issued [success] by spiffe://agentwrit.local/agent/ops/limited-4-c204ae/8b4ee45435182aca: Token issued, jti=ebc51b24addf15e3f3e802f64f24f2d5, ttl=1800, sid=5deaae2bedd0e24caf77e2c18ef23cbf app_id=app-limited-4-c204ae-73bd18
registration_policy_violation [denied] by app:app-limited-4-c204ae-73bd18: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-4-c204ae-73bd18
registration_policy_violation [denied] by app:app-limited-4-c204ae-73bd18: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-4-c204ae-73bd18
```

## S6 [ACCEPTANCE]: after a restart, and nothing secret

**Who:** Operator restarts; auditor reads the database  
**Why it matters:** A record that is lost or altered proves nothing, and one that holds a key is a leak.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| every entry still there, same text | True | True | PASS |
| agents of the removed apps, still refused | 454 | 454 | PASS |
| the first agent, still served | served | served | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| secrets handled in this run, more than 100 | True | True | PASS |
| of those, found in the saved log | 0 | 0 | PASS |

**Result: 36 of 36 passed.**
