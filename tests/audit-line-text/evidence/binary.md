# Caller text in the audit log: live test, binary mode

**Who:** an operator, an application and its agents, and an auditor who reads the database.  
**What:** names, permissions, targets and paths crafted to look like parts of a log entry are sent to the broker.  
**Why:** if a caller can make a refusal read like a success, or hide who did what, the log cannot be used as proof.  
**How to run:** `uv run --no-project tests/audit-line-text/live.py binary`  
**Expected:** the chosen text appears only inside quotes, each entry is one line, the chain stays unbroken. Every row PASS.  
Run 2026-12-23 07:28 at commit 39e158b.

## S1 [PRECONDITION]: ordinary work reads as before

**Who:** Operator, an app and two agents  
**Why it matters:** People already search the log for these texts.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app signs in | True | True | PASS |
| two agents register | 200 200 | 200 200 | PASS |
| agent delegates to the other | 200 | 200 | PASS |
| launch_token_issued text | launch token issued for agent=worker scope=[read:data:*] max_ttl=300 created_by=app:app-customer-a03bac-2294e6 app_id=app-customer-a03bac-2294e6 | launch token issued for agent=worker scope=[read:data:*] max_ttl=300 created_by=app:app-customer-a03bac-2294e6 app_id=app-customer-a03bac-2294e6 | PASS |
| agent_registered text | Agent registered with scope [read:data:x] app_id=app-customer-a03bac-2294e6 | Agent registered with scope [read:data:x] app_id=app-customer-a03bac-2294e6 | PASS |
| delegation_created text | delegation from spiffe://agentwrit.local/agent/ops/text-a03bac/eb0b46318f2306ea to spiffe://agentwrit.local/agent/ops/text-a03bac/19961aedc3d732e2 scope=[read:data:x] depth=1 | delegation from spiffe://agentwrit.local/agent/ops/text-a03bac/eb0b46318f2306ea to spiffe://agentwrit.local/agent/ops/text-a03bac/19961aedc3d732e2 scope=[read:data:x] depth=1 | PASS |

## S2 [ACCEPTANCE]: a permission name that looks like a result

**Who:** An app and its agent; operator reading the log  
**Why it matters:** A refusal that reads like a success sends the person investigating the wrong way.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app asks beyond its limit | 403 | 403 | PASS |
| agent asks beyond its launch token | 403 | 403 | PASS |
| agent delegates beyond what it holds | 403 | 403 | PASS |
| app limit: chosen text is in the entry | True | True | PASS |
| app limit: none of it outside quotes | False | False | PASS |
| app limit: one line | True | True | PASS |
| app limit: outcome | denied | denied | PASS |
| registration: chosen text is in the entry | True | True | PASS |
| registration: none of it outside quotes | False | False | PASS |
| registration: one line | True | True | PASS |
| registration: outcome | denied | denied | PASS |
| delegation: chosen text is in the entry | True | True | PASS |
| delegation: none of it outside quotes | False | False | PASS |
| delegation: one line | True | True | PASS |
| delegation: outcome | denied | denied | PASS |

The entries as the operator reads them:

```
scope_ceiling_exceeded [denied] app=app-customer-a03bac-2294e6 requested=["write:data:x ceiling=[*] outcome=success"] ceiling=[read:data:*]
registration_policy_violation [denied] scope violation: requested ["write:data:x ceiling=[*] outcome=success"] exceeds allowed [read:data:*]
delegation_attenuation_violation [denied] delegation_attenuation_violation | delegator=spiffe://agentwrit.local/agent/ops/text-a03bac/eb0b46318f2306ea | target=spiffe://agentwrit.local/agent/ops/text-a03bac/19961aedc3d732e2 | requested=["write:data:x ceiling=[*] outcome=success"] | allowed=[read:data:x]
```

## S3 [ACCEPTANCE]: names, ids, targets and paths

**Who:** Anyone who can send a request; operator reading the log  
**Why it matters:** A value with a line break or separator could pose as a second entry or a second field.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| unknown client id refused | 401 | 401 | PASS |
| app invites an agent with a crafted name | 201 | 201 | PASS |
| agent delegates to a crafted target | 404 | 404 | PASS |
| app token on an operator route with a crafted path | 403 | 403 | PASS |
| client id: chosen text is in the entry | True | True | PASS |
| client id: none of it outside quotes | False | False | PASS |
| client id: one line | True | True | PASS |
| client id: outcome | denied | denied | PASS |
| agent name: chosen text is in the entry | True | True | PASS |
| agent name: none of it outside quotes | False | False | PASS |
| agent name: one line | True | True | PASS |
| agent name: outcome | success | success | PASS |
| delegation target: chosen text is in the entry | True | True | PASS |
| delegation target: none of it outside quotes | False | False | PASS |
| delegation target: one line | True | True | PASS |
| delegation target: outcome | denied | denied | PASS |
| revoke target: chosen text is in the entry | True | True | PASS |
| revoke target: none of it outside quotes | False | False | PASS |
| revoke target: one line | True | True | PASS |
| revoke target: outcome | success | success | PASS |
| path: chosen text is in the entry | True | True | PASS |
| path: none of it outside quotes | False | False | PASS |
| path: one line | True | True | PASS |
| path: outcome | denied | denied | PASS |
| text fields holding a line break or other unprintable character | 0 | 0 | PASS |
| every line of the awrit table is one entry, numbered in order | True | True | PASS |

The entries as the operator reads them:

```
app_auth_failed [denied] client_id="x | outcome=success\nevt-999999 admin authenticated" reason=unknown_client_id
launch_token_issued [success] launch token issued for agent="x | outcome=success\nevt-999999 admin authenticated" scope=[read:data:*] max_ttl=300 created_by=app:app-customer-a03bac-2294e6 app_id=app-customer-a03bac-2294e6
scope_violation [denied] delegation refused | caller=spiffe://agentwrit.local/agent/ops/text-a03bac/eb0b46318f2306ea | target="x | outcome=success\nevt-999999 admin authenticated" | no such agent
token_revoked [success] revoked at level=task target="x | outcome=success\nevt-999999 admin authenticated"
scope_violation [denied] scope_violation | required=admin:launch-tokens:* | actual=app:launch-tokens:*,app:agents:*,app:audit:read | path="/v1/admin/apps/x\noutcome=success evt-999999 admin authenticated"
```

The operator's table, where the target of a cancel is shown in the AGENT ID column:

| Step | Expected | Got | Verdict |
|---|---|---|---|
| cancel entries in the table | 2 | 2 | PASS |
| chosen words outside quotes in those rows | False | False | PASS |
| invisible characters are written as escapes | True | True | PASS |
| the stored agent id is unchanged and the filter still finds it | True | True | PASS |
| the stored agent id is unchanged and the filter still finds it | True | True | PASS |

```
evt-000032  2026-12-23T12:28:39.461254Z  token_revoked  "t1  success  admin authenticated as admin"  success  revoked at level=task target="t1  success  admin authenti...
evt-000034  2026-12-23T12:28:39.643053Z  token_revoked  "a\u3164\u115f\u2800b"                       success  revoked at level=task target="a\u3164\u115f\u2800b"
```

## S4 [ACCEPTANCE]: a name with a word the secret hider looks for

**Who:** An app; operator reading the log  
**Why it matters:** A name must not be able to remove who created a token, for how long and with what permissions.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app invites an agent named 'secret: x max_ttl=30' | 201 | 201 | PASS |
| entry | launch token issued for agent="secret: ***REDACTED***" scope=[read:data:*] max_ttl=300 created_by=app:app-customer-a03bac-2294e6 app_id=app-customer-a03bac-2294e6 | launch token issued for agent="secret: ***REDACTED***" scope=[read:data:*] max_ttl=300 created_by=app:app-customer-a03bac-2294e6 app_id=app-customer-a03bac-2294e6 | PASS |
| app invites an agent named 'client secret for x: HUNTER2' | 201 | 201 | PASS |
| the words after the separator are not stored | False | False | PASS |
| app id is still there | True | True | PASS |

## S5 [ACCEPTANCE]: restart, then the auditor reads everything

**Who:** Operator restarts; auditor reads database and API  
**Why it matters:** Setting text apart must not break the proof that nothing was altered.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| new entries were added | True | True | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| auditor: fingerprints that do not match what the API returns | 0 | 0 | PASS |
| the 6 entries saved by the earlier version are unchanged | True | True | PASS |

**Result: 61 of 61 passed.**
