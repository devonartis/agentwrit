# Every permission in the audit log can be read: live test, binary mode

**Who:** an operator, an application and its agents, an outside service, and an auditor who reads the database.  
**What:** permissions whose names hold words such as "secret" or "password" are granted and refused, then read back from the audit log.  
**Why:** if a permission's name can cut a log entry short, an agent can hide what it was given from the people who check it.  
**How to run:** `uv run --no-project tests/audit-permission-list/live.py binary`  
**Expected:** every list shows every permission, real secrets in other places stay hidden, the chain stays unbroken. Every row PASS.  
Run 2026-12-23 07:56 at commit f4221a7.

Saved by the earlier version (kept as it was saved):

```
app_registered app=early-89d4e4 client_id=e8-1875e02446b6 scopes=["read:data:secret=***REDACTED***"] token_ttl=1800
launch_token_issued launch token issued for agent=worker scope=["read:data:secret=***REDACTED***"] max_ttl=300 created_by=app:app-early-89d4e4-6d9772 app_id=app-early-89d4e4-6d9772
```

## S1 [PRECONDITION]: ordinary work reads as before

**Who:** Operator, an app and an agent  
**Why it matters:** People already search the log for these texts.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app signs in | True | True | PASS |
| agent registers | 200 | 200 | PASS |
| launch_token_issued text | launch token issued for agent=worker scope=[read:data:*] max_ttl=300 created_by=app:app-plain-89d4e4-69e002 app_id=app-plain-89d4e4-69e002 | launch token issued for agent=worker scope=[read:data:*] max_ttl=300 created_by=app:app-plain-89d4e4-69e002 app_id=app-plain-89d4e4-69e002 | PASS |
| agent_registered text | Agent registered with scope [read:data:x] app_id=app-plain-89d4e4-69e002 | Agent registered with scope [read:data:x] app_id=app-plain-89d4e4-69e002 | PASS |

## S2 [ACCEPTANCE]: the operator reads everything an agent was given

**Who:** Operator, an app, two agents, an outside service  
**Why it matters:** If a permission can hide the ones after it, nobody can tell from the log what an agent may do.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| two agents register | 200 200 | 200 200 | PASS |
| outside service is told the token carries these | ['read:data:secret=x', 'read:data:password: y', 'read:data:client secret for z: w', 'write:data:everything'] | ['read:data:secret=x', 'read:data:password: y', 'read:data:client secret for z: w', 'write:data:everything'] | PASS |
| agent delegates everything to the other | 200 | 200 | PASS |
| sign-up entry | Agent registered with scope ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] app_id=app-customer-89d4e4-75da09 | Agent registered with scope ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] app_id=app-customer-89d4e4-75da09 | PASS |
| permissions the service sees that the sign-up entry does not show | [] | [] | PASS |
| app_registered entry | True | True | PASS |
| app_updated entry | True | True | PASS |
| launch_token_issued entry | True | True | PASS |
| delegation_created entry | True | True | PASS |

The entries as the operator reads them:

```
agent_registered [success] Agent registered with scope ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] app_id=app-customer-89d4e4-75da09
app_registered [success] app=customer-89d4e4 client_id=c8-0747966e5dbd scopes=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] token_ttl=1800
app_updated [success] app_id=app-customer-89d4e4-75da09 scopes=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything read:data:extra] updated_by=admin
launch_token_issued [success] launch token issued for agent=worker scope=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] max_ttl=300 created_by=app:app-customer-89d4e4-75da09 app_id=app-customer-89d4e4-75da09
delegation_created [success] delegation from spiffe://agentwrit.local/agent/ops/perms-89d4e4/345636aff54e8bf1 to spiffe://agentwrit.local/agent/ops/perms-89d4e4/6d8bbdabbc04f279 scope=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] depth=1
```

## S3 [ACCEPTANCE]: refusals show both lists

**Who:** An app and its agents; operator reading the log  
**Why it matters:** After a refusal the investigator needs to see what was asked for and what was allowed.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app asks beyond its limit | 403 | 403 | PASS |
| agent asks beyond its launch token | 403 | 403 | PASS |
| agent delegates beyond what it holds | 403 | 403 | PASS |
| agent calls an operator route | 403 | 403 | PASS |
| agent registers after the app's limit was narrowed | 403 | 403 | PASS |
| app limit: entry | app=app-customer-89d4e4-75da09 requested=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] ceiling=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything read:data:extra] | app=app-customer-89d4e4-75da09 requested=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] ceiling=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything read:data:extra] | PASS |
| app limit: outcome | denied | denied | PASS |
| launch token: entry | scope violation: requested ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] exceeds allowed ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] | scope violation: requested ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] exceeds allowed ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] | PASS |
| launch token: outcome | denied | denied | PASS |
| delegation: entry | delegation_attenuation_violation \| delegator=spiffe://agentwrit.local/agent/ops/perms-89d4e4/345636aff54e8bf1 \| target=spiffe://agentwrit.local/agent/ops/perms-89d4e4/6d8bbdabbc04f279 \| requested=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] \| allowed=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] | delegation_attenuation_violation \| delegator=spiffe://agentwrit.local/agent/ops/perms-89d4e4/345636aff54e8bf1 \| target=spiffe://agentwrit.local/agent/ops/perms-89d4e4/6d8bbdabbc04f279 \| requested=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] \| allowed=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] | PASS |
| delegation: outcome | denied | denied | PASS |
| operator route: entry | scope_violation \| required=admin:audit:* \| actual="read:data:secret=x","read:data:password: y","read:data:client secret for z: w",write:data:everything \| path=/v1/audit/events | scope_violation \| required=admin:audit:* \| actual="read:data:secret=x","read:data:password: y","read:data:client secret for z: w",write:data:everything \| path=/v1/audit/events | PASS |
| operator route: outcome | denied | denied | PASS |
| narrowed limit: entry | scope violation: requested ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] exceeds the app's current limit ["read:data:secret=x" write:data:everything] app_id=app-customer-89d4e4-75da09 | scope violation: requested ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] exceeds the app's current limit ["read:data:secret=x" write:data:everything] app_id=app-customer-89d4e4-75da09 | PASS |
| narrowed limit: outcome | denied | denied | PASS |

The entries as the operator reads them:

```
scope_ceiling_exceeded [denied] app=app-customer-89d4e4-75da09 requested=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] ceiling=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything read:data:extra]
registration_policy_violation [denied] scope violation: requested ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] exceeds allowed ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything]
delegation_attenuation_violation [denied] delegation_attenuation_violation | delegator=spiffe://agentwrit.local/agent/ops/perms-89d4e4/345636aff54e8bf1 | target=spiffe://agentwrit.local/agent/ops/perms-89d4e4/6d8bbdabbc04f279 | requested=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything write:other:thing] | allowed=["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything]
scope_violation [denied] scope_violation | required=admin:audit:* | actual="read:data:secret=x","read:data:password: y","read:data:client secret for z: w",write:data:everything | path=/v1/audit/events
registration_policy_violation [denied] scope violation: requested ["read:data:secret=x" "read:data:password: y" "read:data:client secret for z: w" write:data:everything] exceeds the app's current limit ["read:data:secret=x" write:data:everything] app_id=app-customer-89d4e4-75da09
```

## S4 [ACCEPTANCE]: what is not a permission list is hidden as before

**Who:** An app and an agent; operator reading the log  
**Why it matters:** Showing permissions must not start storing real secrets sent in other places.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app invites an agent with a password in its name | 201 | 201 | PASS |
| agent asks for something that is not a permission | 403 | 403 | PASS |
| secrets stored | 0 | 0 | PASS |
| name entry | launch token issued for agent="password: ***REDACTED***" scope=[read:data:*] max_ttl=300 created_by=app:app-plain-89d4e4-69e002 app_id=app-plain-89d4e4-69e002 | launch token issued for agent="password: ***REDACTED***" scope=[read:data:*] max_ttl=300 created_by=app:app-plain-89d4e4-69e002 app_id=app-plain-89d4e4-69e002 | PASS |
| refusal entry | scope violation: requested ["secret=***REDACTED***"] exceeds allowed [read:data:*] | scope violation: requested ["secret=***REDACTED***"] exceeds allowed [read:data:*] | PASS |

The entries as the operator reads them:

```
launch_token_issued [success] launch token issued for agent="password: ***REDACTED***" scope=[read:data:*] max_ttl=300 created_by=app:app-plain-89d4e4-69e002 app_id=app-plain-89d4e4-69e002
registration_policy_violation [denied] scope violation: requested ["secret=***REDACTED***"] exceeds allowed [read:data:*]
```

## S5 [ACCEPTANCE]: restart, then the auditor reads everything

**Who:** Operator restarts; auditor reads database and API  
**Why it matters:** Changing what is stored must not break the proof that nothing was altered.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| new entries were added | True | True | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| auditor: fingerprints that do not match what the API returns | 0 | 0 | PASS |
| the 4 entries saved by the earlier version are unchanged | True | True | PASS |

**Result: 37 of 37 passed.**
