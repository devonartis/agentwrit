# A refused sign-up leaves nothing: live test, container mode

**Who:** an operator, applications with many agents, and an outside data service.  
**What:** while an application's agents are signing up, the operator removes the application or takes a permission away from it. Some agents get in just before, the others are refused. We compare what each agent was told with what the log and the counters say.  
**Why:** the log is where the operator looks to learn who came in. Before this change it could say that an agent of a removed application came in although the agent had been turned away.  
**How to run:** `uv run --no-project tests/refused-sign-up-leaves-nothing/live.py container`  
**Expected:** the numbers agree exactly: one success for each agent that got in, one refusal for each agent turned away. Every row with an expected value PASS.  
In the tables, 200 is the broker's code for yes, 401 for refused and 403 for not allowed.  
Run 2026-12-23 20:24 at commit df65592.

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
| both name the agent and say success | [['spiffe://agentwrit.local/agent/ops/steady-2334d0/8b9ff913b355f148', 'success'], ['spiffe://agentwrit.local/agent/ops/steady-2334d0/8b9ff913b355f148', 'success']] | [['spiffe://agentwrit.local/agent/ops/steady-2334d0/8b9ff913b355f148', 'success'], ['spiffe://agentwrit.local/agent/ops/steady-2334d0/8b9ff913b355f148', 'success']] | PASS |
| their text | ['Agent registered with scope [write:data:x] app_id=app-steady-2334d0-b4aaa5', 'Token issued, jti=<id>, ttl=300, sid=<id> app_id=app-steady-2334d0-b4aaa5'] | ['Agent registered with scope [write:data:x] app_id=app-steady-2334d0-b4aaa5', 'Token issued, jti=<id>, ttl=300, sid=<id> app_id=app-steady-2334d0-b4aaa5'] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [1, 0, 1] | [1, 0, 1] | PASS |

## S3 [ACCEPTANCE]: an app is removed while its agents are signing up

**Who:** Operator, apps and their agents  
**Why it matters:** In an emergency the operator reads the log to see who came in. An agent that was refused but is logged as a success sends them after somebody who does not exist.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| apps used, with 60 agents each | (any) | 20 | |
| agents that got in just before | (any) | 674 | |
| of those, with an entry logged after the operator's change | (any) | 74 | |
| agents refused | (any) | 526 | |
| of those, refused after their invitation was used up | (any) | 1 | |
| at least 50 agents on each side | True | True | PASS |
| agents that got any other answer | 0 | 0 | PASS |
| the answer to a refused agent | [(401, 'launch token: the app that created it was removed')] | [(401, 'launch token: the app that created it was removed')] | PASS |
| log: agent_registered entries, one for each agent that got in | 674 | 674 | PASS |
| log: token_issued entries, one for each agent that got in | 674 | 674 | PASS |
| log: success entries for agents nobody has | 0 | 0 | PASS |
| log: refusals that name the app, one for each refused agent | 526 | 526 | PASS |
| log: the text of a refusal | ['launch token of a removed app app_id=<app>'] | ['launch token of a removed app app_id=<app>'] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [674, 526, 674] | [674, 526, 674] | PASS |

From one of these apps: the operator's change, the last agent that got in and refusals after it, as the operator reads them:

```
app_deregistered [success] by (nobody): app_id=app-leaving-0-2334d0-7608ba name=leaving-0-2334d0 deregistered_by=admin
registration_policy_violation [denied] by app:app-leaving-0-2334d0-7608ba: launch token of a removed app app_id=app-leaving-0-2334d0-7608ba
token_issued [success] by spiffe://agentwrit.local/agent/ops/leaving-0-2334d0/c171cd7c45ac0e27: Token issued, jti=daf86b4068f62c5f7f5487980ff6c7cb, ttl=300, sid=ffc0a9aa1dbf735d6bd85fc8f685b232 app_id=app-leaving-0-2334d0-7608ba
registration_policy_violation [denied] by app:app-leaving-0-2334d0-7608ba: launch token of a removed app app_id=app-leaving-0-2334d0-7608ba
registration_policy_violation [denied] by app:app-leaving-0-2334d0-7608ba: launch token of a removed app app_id=app-leaving-0-2334d0-7608ba
```

## S4 [ACCEPTANCE]: agents that got in just before are stopped

**Who:** Agents of the removed apps, an outside service  
**Why it matters:** An app is removed because it is no longer trusted. No agent of it may keep working because it was quick.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agents that got in, refused by the outside service | 674 | 674 | PASS |

## S5 [ACCEPTANCE]: a permission is taken away while agents are signing up with it

**Who:** Operator, apps and their agents, an outside service  
**Why it matters:** The operator takes writing away from an app. The log has to show exactly which agents can still write.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| apps used, with 60 agents each | (any) | 20 | |
| agents that got in just before | (any) | 629 | |
| of those, with an entry logged after the operator's change | (any) | 77 | |
| agents refused | (any) | 571 | |
| of those, refused after their invitation was used up | (any) | 0 | |
| at least 50 agents on each side | True | True | PASS |
| agents that got any other answer | 0 | 0 | PASS |
| the answer to a refused agent | [(403, 'requested scope exceeds allowed scope')] | [(403, 'requested scope exceeds allowed scope')] | PASS |
| log: agent_registered entries, one for each agent that got in | 629 | 629 | PASS |
| log: token_issued entries, one for each agent that got in | 629 | 629 | PASS |
| log: success entries for agents nobody has | 0 | 0 | PASS |
| log: refusals that name the app, one for each refused agent | 571 | 571 | PASS |
| log: the text of a refusal | ["scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=<app>"] | ["scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=<app>"] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [629, 571, 629] | [629, 571, 629] | PASS |
| agents that got in just before keep working, like all running agents | 629 | 629 | PASS |
| an agent signs up within the new limit | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |

From one of these apps: the operator's change, the last agent that got in and refusals after it, as the operator reads them:

```
app_updated [success] by (nobody): app_id=app-limited-0-2334d0-a5bb8d scopes=[read:data:*] updated_by=admin
registration_policy_violation [denied] by app:app-limited-0-2334d0-a5bb8d: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-0-2334d0-a5bb8d
token_issued [success] by spiffe://agentwrit.local/agent/ops/limited-0-2334d0/4ea57ead3ebc80c6: Token issued, jti=4d2851fbfd5b502d60e15ac0ddd2bee1, ttl=300, sid=c0dbaffe4d1af3365b9a468b097f352a app_id=app-limited-0-2334d0-a5bb8d
registration_policy_violation [denied] by app:app-limited-0-2334d0-a5bb8d: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-0-2334d0-a5bb8d
registration_policy_violation [denied] by app:app-limited-0-2334d0-a5bb8d: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-0-2334d0-a5bb8d
```

## S6 [ACCEPTANCE]: after a restart, and nothing secret

**Who:** Operator restarts; auditor reads the database  
**Why it matters:** A record that is lost or altered proves nothing, and one that holds a key is a leak.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| every entry still there, same text | True | True | PASS |
| agents of the removed apps, still refused | 674 | 674 | PASS |
| the first agent, still served | served | served | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| secrets handled in this run, more than 100 | True | True | PASS |
| of those, found in the saved log | 0 | 0 | PASS |

**Result: 36 of 36 passed.**
