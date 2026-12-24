# A refused sign-up leaves nothing: live test, container mode

**Who:** an operator, applications with many agents, and an outside data service.  
**What:** while an application's agents are signing up, the operator removes the application or takes a permission away from it. Some agents get in just before, the others are refused. We compare what each agent was told with what the log and the counters say.  
**Why:** the log is where the operator looks to learn who came in. Before this change it could say that an agent of a removed application came in although the agent had been turned away.  
**How to run:** `uv run --no-project tests/refused-sign-up-leaves-nothing/live.py container`  
**Expected:** the numbers agree exactly: one success for each agent that got in, one refusal for each agent turned away. Every row with an expected value PASS.  
In the tables, 200 is the broker's code for yes, 401 for refused and 403 for not allowed.  
Run 2026-12-23 21:26 at commit 14723df.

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
| both name the agent and say success | [['spiffe://agentwrit.local/agent/ops/steady-3a5b0b/230e08668f4a1cc1', 'success'], ['spiffe://agentwrit.local/agent/ops/steady-3a5b0b/230e08668f4a1cc1', 'success']] | [['spiffe://agentwrit.local/agent/ops/steady-3a5b0b/230e08668f4a1cc1', 'success'], ['spiffe://agentwrit.local/agent/ops/steady-3a5b0b/230e08668f4a1cc1', 'success']] | PASS |
| their text | ['Agent registered with scope [write:data:x] app_id=app-steady-3a5b0b-6e929b', 'Token issued, jti=<id>, ttl=1800, sid=<id> app_id=app-steady-3a5b0b-6e929b'] | ['Agent registered with scope [write:data:x] app_id=app-steady-3a5b0b-6e929b', 'Token issued, jti=<id>, ttl=1800, sid=<id> app_id=app-steady-3a5b0b-6e929b'] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [1, 0, 1] | [1, 0, 1] | PASS |

## S3 [ACCEPTANCE]: an app is removed while its agents are signing up

**Who:** Operator, apps and their agents  
**Why it matters:** In an emergency the operator reads the log to see who came in. An agent that was refused but is logged as a success sends them after somebody who does not exist.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| apps used, with 60 agents each | (any) | 20 | |
| agents that got in just before | (any) | 461 | |
| of those, with an entry logged after the operator's change | (any) | 55 | |
| agents refused | (any) | 739 | |
| of those, refused after their invitation was used up | (any) | 0 | |
| at least 50 agents on each side | enough | enough | PASS |
| agents that got any other answer | 0 | 0 | PASS |
| the answer to a refused agent | [(401, 'launch token: the app that created it was removed')] | [(401, 'launch token: the app that created it was removed')] | PASS |
| log: agent_registered entries, one for each agent that got in | 461 | 461 | PASS |
| log: token_issued entries, one for each agent that got in | 461 | 461 | PASS |
| log: success entries for agents nobody has | 0 | 0 | PASS |
| log: refusals that name the app, one for each refused agent | 739 | 739 | PASS |
| log: the text of a refusal | ['launch token of a removed app app_id=<app>'] | ['launch token of a removed app app_id=<app>'] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [461, 739, 461] | [461, 739, 461] | PASS |

From one of these apps: the operator's change, the last agent that got in and refusals after it, as the operator reads them:

```
app_deregistered [success] by (nobody): app_id=app-leaving-3-3a5b0b-eae7d5 name=leaving-3-3a5b0b deregistered_by=admin
registration_policy_violation [denied] by app:app-leaving-3-3a5b0b-eae7d5: launch token of a removed app app_id=app-leaving-3-3a5b0b-eae7d5
token_issued [success] by spiffe://agentwrit.local/agent/ops/leaving-3-3a5b0b/ced2bd5e5982f0cd: Token issued, jti=7924aaa39cd4ae662d0531c7994b0cd5, ttl=1800, sid=c47579a613c69ec5370809138f614886 app_id=app-leaving-3-3a5b0b-eae7d5
registration_policy_violation [denied] by app:app-leaving-3-3a5b0b-eae7d5: launch token of a removed app app_id=app-leaving-3-3a5b0b-eae7d5
registration_policy_violation [denied] by app:app-leaving-3-3a5b0b-eae7d5: launch token of a removed app app_id=app-leaving-3-3a5b0b-eae7d5
```

## S4 [ACCEPTANCE]: agents that got in just before are stopped

**Who:** Agents of the removed apps, an outside service  
**Why it matters:** An app is removed because it is no longer trusted. No agent of it may keep working because it was quick.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agents that got in, refused by the outside service | 461 | 461 | PASS |

## S5 [ACCEPTANCE]: a permission is taken away while agents are signing up with it

**Who:** Operator, apps and their agents, an outside service  
**Why it matters:** The operator takes writing away from an app. The log has to show exactly which agents can still write.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| apps used, with 60 agents each | (any) | 20 | |
| agents that got in just before | (any) | 480 | |
| of those, with an entry logged after the operator's change | (any) | 74 | |
| agents refused | (any) | 720 | |
| of those, refused after their invitation was used up | (any) | 0 | |
| at least 50 agents on each side | enough | enough | PASS |
| agents that got any other answer | 0 | 0 | PASS |
| the answer to a refused agent | [(403, 'requested scope exceeds allowed scope')] | [(403, 'requested scope exceeds allowed scope')] | PASS |
| log: agent_registered entries, one for each agent that got in | 480 | 480 | PASS |
| log: token_issued entries, one for each agent that got in | 480 | 480 | PASS |
| log: success entries for agents nobody has | 0 | 0 | PASS |
| log: refusals that name the app, one for each refused agent | 720 | 720 | PASS |
| log: the text of a refusal | ["scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=<app>"] | ["scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=<app>"] | PASS |
| counters: sign-ups that worked, that failed, tokens made | [480, 720, 480] | [480, 720, 480] | PASS |
| agents that got in just before keep working, like all running agents | 480 | 480 | PASS |
| an agent signs up within the new limit | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |

From one of these apps: the operator's change, the last agent that got in and refusals after it, as the operator reads them:

```
app_updated [success] by (nobody): app_id=app-limited-3-3a5b0b-6ce7db scopes=[read:data:*] updated_by=admin
token_issued [success] by spiffe://agentwrit.local/agent/ops/limited-3-3a5b0b/ad7937333d6cad2a: Token issued, jti=2b6226c9b3cef417fa4227bf83e07c8c, ttl=1800, sid=856b308b102c069cdf2345770f5eae1d app_id=app-limited-3-3a5b0b-6ce7db
token_issued [success] by spiffe://agentwrit.local/agent/ops/limited-3-3a5b0b/97e7d83976deaf27: Token issued, jti=573cdb1a5d84a8b1918f6749846d58c6, ttl=1800, sid=3c8a20f80308e0049634ef4e8fe28ed1 app_id=app-limited-3-3a5b0b-6ce7db
registration_policy_violation [denied] by app:app-limited-3-3a5b0b-6ce7db: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-3-3a5b0b-6ce7db
registration_policy_violation [denied] by app:app-limited-3-3a5b0b-6ce7db: scope violation: requested [write:data:x] exceeds the app's current limit [read:data:*] app_id=app-limited-3-3a5b0b-6ce7db
```

## S6 [ACCEPTANCE]: after a restart, and nothing secret

**Who:** Operator restarts; auditor reads the database  
**Why it matters:** A record that is lost or altered proves nothing, and one that holds a key is a leak.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| every entry still there, same text | True | True | PASS |
| agents of the removed apps, still refused | 461 | 461 | PASS |
| the first agent, still served | served | served | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| secrets handled in this run, more than 100 | True | True | PASS |
| of those, found in the saved log | 0 | 0 | PASS |

**Result: 36 of 36 passed.**
