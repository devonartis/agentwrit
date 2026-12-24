# A lowered app limit reaches running agents: live test, container mode

**Who:** an operator, two applications with agents that are already running, and an outside data service.  
**What:** the operator takes a permission away from one application, then shortens how long its agents' tokens last. The agents carry on: they renew, and they hand access to each other.  
**Why:** if running agents keep a permission the operator took away, the operator believes something is closed while it is still open.  
**How to run:** `uv run --no-project tests/lowered-app-limit/live.py container`  
**Expected:** nothing above the new limit is renewed or handed on, everything inside it keeps working, and the log says who was refused. Every row PASS.  
Run 2026-12-23 20:31 at commit 04ee162.

## A1 [PRECONDITION]: everything works before the change

**Who:** Operator, two apps and their agents, an outside service  
**Why it matters:** A refusal later proves nothing unless the same thing worked first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| reports signs in | 200 | 200 | PASS |
| other signs in | 200 | 200 | PASS |
| editor signs up | 200 | 200 | PASS |
| outside service, editor | read yes, write yes | read yes, write yes | PASS |
| reader signs up | 200 | 200 | PASS |
| outside service, reader | read yes, write no | read yes, write no | PASS |
| helper signs up | 200 | 200 | PASS |
| outside service, helper | read yes, write no | read yes, write no | PASS |
| other app's agent signs up | 200 | 200 | PASS |
| outside service, other app's agent | read yes, write yes | read yes, write yes | PASS |
| editor renews: answer, seconds | (200, 300) | (200, 300) | PASS |
| editor hands writing to helper | 200 | 200 | PASS |
| outside service, helper with it | read no, write yes | read no, write yes | PASS |

## A2 [ACCEPTANCE]: the operator lowers the limit; a running agent cannot renew above it

**Who:** Operator, editor, outside service  
**Why it matters:** An operator who takes a permission away expects agents to lose it, not to keep it by renewing.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| operator lowers reports to reading | ['read:data:*'] | ['read:data:*'] | PASS |
| editor renews | (403, 'scope_violation', "the token's scope exceeds the app's current limit; register again") | (403, 'scope_violation', "the token's scope exceeds the app's current limit; register again") | PASS |
| the answer holds a new token | False | False | PASS |
| the answer names the limit | False | False | PASS |
| outside service, editor's current token until it ends | read yes, write yes | read yes, write yes | PASS |

## A3 [ACCEPTANCE]: it cannot hand on more than the limit

**Who:** Editor, two receivers, outside service  
**Why it matters:** Otherwise the permission that was taken away moves on to another agent.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| a new agent signs up after the change | 200 | 200 | PASS |
| editor hands writing to helper | (403, 'scope_violation', "delegated scope exceeds the app's current limit") | (403, 'scope_violation', "delegated scope exceeds the app's current limit") | PASS |
| editor hands writing to the new agent | (403, 'scope_violation', "delegated scope exceeds the app's current limit") | (403, 'scope_violation', "delegated scope exceeds the app's current limit") | PASS |
| editor hands reading to helper | 200 | 200 | PASS |
| outside service, helper with it | read yes, write no | read yes, write no | PASS |

## A4 [ACCEPTANCE]: agents inside the limit, and other apps, keep working

**Who:** Reader, the other app's agent, outside service  
**Why it matters:** A change to one app must not stop honest work.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| reader renews: answer, seconds | (200, 300) | (200, 300) | PASS |
| outside service, reader | read yes, write no | read yes, write no | PASS |
| other app's agent renews: answer, seconds | (200, 300) | (200, 300) | PASS |
| outside service, other app's agent | read yes, write yes | read yes, write yes | PASS |

## A5 [ACCEPTANCE]: a shorter lifetime reaches running agents

**Who:** Operator, reader, helper, outside service  
**Why it matters:** A shorter lifetime limits how long a stolen token is useful. It must count for agents that already run.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| operator sets 60 seconds | 60 | 60 | PASS |
| reader hands on, asking for 300: answer, seconds | (200, 60) | (200, 60) | PASS |
| outside service, helper with it | read yes, write no | read yes, write no | PASS |
| reader renews: answer, seconds | (200, 60) | (200, 60) | PASS |
| outside service, reader | read yes, write no | read yes, write no | PASS |

## A6 [ACCEPTANCE]: the operator sees who was refused and why

**Who:** Operator  
**Why it matters:** After lowering a limit the operator needs to know which agents ran into it.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| refusals found by the agent | 3 | 3 | PASS |
| the same entries found by the app | ['evt-000023', 'evt-000027', 'evt-000028'] | ['evt-000023', 'evt-000027', 'evt-000028'] | PASS |
| refusals of the other app | 0 | 0 | PASS |
| types, in order | ['token_renewal_failed', 'delegation_attenuation_violation', 'delegation_attenuation_violation'] | ['token_renewal_failed', 'delegation_attenuation_violation', 'delegation_attenuation_violation'] | PASS |
| each entry says who, what, why and which app | ["token renewal refused for agent=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c \| scope exceeds the app's current limit \| requested=[read:data:* write:data:*] \| app_limit=[read:data:*] \| app_id=app-reports-e46e2a-0cafd4 \| jti=", "delegation refused \| caller=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c \| target=spiffe://agentwrit.local/agent/ops/task-e46e2a/df3d54befaf1ad0f \| scope exceeds the app's current limit \| requested=[write:data:*] \| app_limit=[read:data:*] \| app_id=app-reports-e46e2a-0cafd4 \| jti=", "delegation refused \| caller=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c \| target=spiffe://agentwrit.local/agent/ops/task-e46e2a/14e3ca29e24637ae \| scope exceeds the app's current limit \| requested=[write:data:*] \| app_limit=[read:data:*] \| app_id=app-reports-e46e2a-0cafd4 \| jti="] | ["token renewal refused for agent=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c \| scope exceeds the app's current limit \| requested=[read:data:* write:data:*] \| app_limit=[read:data:*] \| app_id=app-reports-e46e2a-0cafd4 \| jti=", "delegation refused \| caller=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c \| target=spiffe://agentwrit.local/agent/ops/task-e46e2a/df3d54befaf1ad0f \| scope exceeds the app's current limit \| requested=[write:data:*] \| app_limit=[read:data:*] \| app_id=app-reports-e46e2a-0cafd4 \| jti=", "delegation refused \| caller=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c \| target=spiffe://agentwrit.local/agent/ops/task-e46e2a/14e3ca29e24637ae \| scope exceeds the app's current limit \| requested=[write:data:*] \| app_limit=[read:data:*] \| app_id=app-reports-e46e2a-0cafd4 \| jti="] | PASS |
| all name one token: the one editor got when it renewed | True | True | PASS |

The entries as the operator reads them:

```
token_renewal_failed [denied] by spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c: token renewal refused for agent=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c | scope exceeds the app's current limit | requested=[read:data:* write:data:*] | app_limit=[read:data:*] | app_id=app-reports-e46e2a-0cafd4 | jti=9df6315783aee42c261ed938284e42db
delegation_attenuation_violation [denied] by spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c: delegation refused | caller=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c | target=spiffe://agentwrit.local/agent/ops/task-e46e2a/df3d54befaf1ad0f | scope exceeds the app's current limit | requested=[write:data:*] | app_limit=[read:data:*] | app_id=app-reports-e46e2a-0cafd4 | jti=9df6315783aee42c261ed938284e42db
delegation_attenuation_violation [denied] by spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c: delegation refused | caller=spiffe://agentwrit.local/agent/ops/task-e46e2a/717cd26b54d5276c | target=spiffe://agentwrit.local/agent/ops/task-e46e2a/14e3ca29e24637ae | scope exceeds the app's current limit | requested=[write:data:*] | app_limit=[read:data:*] | app_id=app-reports-e46e2a-0cafd4 | jti=9df6315783aee42c261ed938284e42db
```

## A7 [ACCEPTANCE]: a restart does not bring the old limit back

**Who:** Operator, editor  
**Why it matters:** A limit that is forgotten after a restart is no limit.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| editor renews after the restart | (403, "the token's scope exceeds the app's current limit; register again") | (403, "the token's scope exceeds the app's current limit; register again") | PASS |

## A8 [ACCEPTANCE]: the agent goes on within the new limit

**Who:** Editor, outside service  
**Why it matters:** The refused agent needs a way to continue with what it is still allowed.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| editor registers again with a new invitation | 200 | 200 | PASS |
| outside service, editor | read yes, write no | read yes, write no | PASS |

## A9 [ACCEPTANCE]: the operator allows writing again

**Who:** Operator, editor, outside service  
**Why it matters:** A limit lowered by mistake can be put back without losing the agents that still hold a token.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| operator allows writing again | ['read:data:*', 'write:data:*'] | ['read:data:*', 'write:data:*'] | PASS |
| editor's old token renews: answer, seconds | (200, 60) | (200, 60) | PASS |
| outside service, editor | read yes, write yes | read yes, write yes | PASS |
| the whole log was read | 47 | 47 | PASS |
| tokens, keys or secrets of this run in the log | 0 | 0 | PASS |

**Result: 47 of 47 passed.**
