# Refusals are recorded, with a name: live test, container mode

**Who:** an operator, three applications and their agents, an outside data service, and a stranger.  
**What:** each of them asks for something the broker must refuse. The operator then reads the audit log to find out who tried, which application it was and why it was refused.  
**Why:** someone who tries to give an application the operator's powers, or an agent that reaches for too much, is an early warning. If the log is silent, or says only that somebody was refused, the warning is lost and nobody knows whom to ask.  
**How to run:** `uv run --no-project tests/record-refusals/live.py container`  
**Expected:** every refusal by someone the broker can name leaves exactly one entry with the name, the application and the reason. A stranger's made-up sign-ups leave none. Every row PASS.  
In the tables, 200 is the broker's code for yes, 400 for an incomplete or wrong request, 401 for refused, 403 for not allowed and 404 for unknown.  
Run 2026-12-23 20:08 at commit 0603998.

## R1 [PRECONDITION]: two apps that work

**Who:** Operator, two apps and their agents, an outside service  
**Why it matters:** Nothing below means anything unless ordinary work succeeds first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| billing signs in | 200 | 200 | PASS |
| shipping signs in | 200 | 200 | PASS |
| billing's agent signs up | 200 | 200 | PASS |
| outside service serves billing's agent | served | served | PASS |
| shipping's agent signs up | 200 | 200 | PASS |
| outside service serves shipping's agent | served | served | PASS |
| refusals on the record | 0 | 0 | PASS |

## R2 [ACCEPTANCE]: the operator's new app is refused

**Who:** Operator  
**Why it matters:** Someone tries to create an app with the operator's own powers. If that leaves no trace, nobody ever asks who it was.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| an operator permission: awrit says why | True | True | PASS |
| a malformed permission: awrit says why | True | True | PASS |
| a bad name: awrit says why | True | True | PASS |
| a bad lifetime: awrit says why | True | True | PASS |
| entries, one for each try | 4 | 4 | PASS |
| an operator permission: the entry | ['app_registration_denied', 'denied', 'admin', "app=greedy-c56cde created_by=admin reason=admin and app permissions cannot be in an app's limit scopes=[read:data:* admin:revoke:*]"] | ['app_registration_denied', 'denied', 'admin', "app=greedy-c56cde created_by=admin reason=admin and app permissions cannot be in an app's limit scopes=[read:data:* admin:revoke:*]"] | PASS |
| a malformed permission: the entry | ['app_registration_denied', 'denied', 'admin', 'app=secret-vault-c56cde created_by=admin reason=invalid scope format scopes=[readdata]'] | ['app_registration_denied', 'denied', 'admin', 'app=secret-vault-c56cde created_by=admin reason=invalid scope format scopes=[readdata]'] | PASS |
| a bad name: the entry | ['app_registration_denied', 'denied', 'admin', 'app="Bad Name outcome=success" created_by=admin reason=invalid app name'] | ['app_registration_denied', 'denied', 'admin', 'app="Bad Name outcome=success" created_by=admin reason=invalid app name'] | PASS |
| a bad lifetime: the entry | ['app_registration_denied', 'denied', 'admin', 'app=brief-c56cde created_by=admin reason=token_ttl 5 is not between 60 and 86400 seconds'] | ['app_registration_denied', 'denied', 'admin', 'app=brief-c56cde created_by=admin reason=token_ttl 5 is not between 60 and 86400 seconds'] | PASS |
| awrit finds them by type | True | True | PASS |

The entries as the operator reads them:

```
app_registration_denied [denied] by admin: app=greedy-c56cde created_by=admin reason=admin and app permissions cannot be in an app's limit scopes=[read:data:* admin:revoke:*]
app_registration_denied [denied] by admin: app=secret-vault-c56cde created_by=admin reason=invalid scope format scopes=[readdata]
app_registration_denied [denied] by admin: app="Bad Name outcome=success" created_by=admin reason=invalid app name
app_registration_denied [denied] by admin: app=brief-c56cde created_by=admin reason=token_ttl 5 is not between 60 and 86400 seconds
```

## R3 [ACCEPTANCE]: the operator's change to an app is refused

**Who:** Operator  
**Why it matters:** Widening an app's limit is how it would gain power it should not have. A refused try must be visible.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| an app permission: awrit fails with 400 | True | True | PASS |
| a malformed permission: awrit fails with 400 | True | True | PASS |
| a bad lifetime: awrit fails with 400 | True | True | PASS |
| an app that does not exist: awrit fails with 404 | True | True | PASS |
| entries, one for each try | 4 | 4 | PASS |
| an app permission: the entry | ['app_update_denied', 'denied', 'admin', "app_id=app-billing-c56cde-b10777 updated_by=admin reason=admin and app permissions cannot be in an app's limit scopes=[app:launch-tokens:*]"] | ['app_update_denied', 'denied', 'admin', "app_id=app-billing-c56cde-b10777 updated_by=admin reason=admin and app permissions cannot be in an app's limit scopes=[app:launch-tokens:*]"] | PASS |
| a malformed permission: the entry | ['app_update_denied', 'denied', 'admin', 'app_id=app-billing-c56cde-b10777 updated_by=admin reason=invalid scope format scopes=[readdata]'] | ['app_update_denied', 'denied', 'admin', 'app_id=app-billing-c56cde-b10777 updated_by=admin reason=invalid scope format scopes=[readdata]'] | PASS |
| a bad lifetime: the entry | ['app_update_denied', 'denied', 'admin', 'app_id=app-billing-c56cde-b10777 updated_by=admin reason=token_ttl 5 is not between 60 and 86400 seconds'] | ['app_update_denied', 'denied', 'admin', 'app_id=app-billing-c56cde-b10777 updated_by=admin reason=token_ttl 5 is not between 60 and 86400 seconds'] | PASS |
| an app that does not exist: the entry | ['app_update_denied', 'denied', 'admin', 'app_id=app-ghost-000000 updated_by=admin reason=app not found'] | ['app_update_denied', 'denied', 'admin', 'app_id=app-ghost-000000 updated_by=admin reason=app not found'] | PASS |
| billing's limit is unchanged | ['read:data:*', 'write:data:*'] | ['read:data:*', 'write:data:*'] | PASS |

The entries as the operator reads them:

```
app_update_denied [denied] by admin: app_id=app-billing-c56cde-b10777 updated_by=admin reason=admin and app permissions cannot be in an app's limit scopes=[app:launch-tokens:*]
app_update_denied [denied] by admin: app_id=app-billing-c56cde-b10777 updated_by=admin reason=invalid scope format scopes=[readdata]
app_update_denied [denied] by admin: app_id=app-billing-c56cde-b10777 updated_by=admin reason=token_ttl 5 is not between 60 and 86400 seconds
app_update_denied [denied] by admin: app_id=app-ghost-000000 updated_by=admin reason=app not found
```

## R4 [ACCEPTANCE]: agents are refused at sign-up

**Who:** Agents of both apps; operator reading the log  
**Why it matters:** When an agent reaches for too much, the first question is whose agent it is.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| too much access: refused | 403 | 403 | PASS |
| an operator permission: refused | 403 | 403 | PASS |
| another task's name: refused | 403 | 403 | PASS |
| a missing field: refused | 400 | 400 | PASS |
| a made-up nonce: refused | 401 | 401 | PASS |
| a key of the wrong size: refused | 401 | 401 | PASS |
| a wrong signature: refused | 401 | 401 | PASS |
| entries, one for each try | 7 | 7 | PASS |
| too much access: the entry | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'scope violation: requested [write:data:x] exceeds allowed [read:data:*] app_id=app-billing-c56cde-b10777'] | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'scope violation: requested [write:data:x] exceeds allowed [read:data:*] app_id=app-billing-c56cde-b10777'] | PASS |
| too much access: the task | task-c56cde | task-c56cde | PASS |
| an operator permission: the entry | ['registration_policy_violation', 'denied', 'app:app-shipping-c56cde-ccf4d3', 'scope violation: requested [admin:revoke:*] exceeds allowed [read:data:*] app_id=app-shipping-c56cde-ccf4d3'] | ['registration_policy_violation', 'denied', 'app:app-shipping-c56cde-ccf4d3', 'scope violation: requested [admin:revoke:*] exceeds allowed [read:data:*] app_id=app-shipping-c56cde-ccf4d3'] | PASS |
| an operator permission: the task | task-c56cde | task-c56cde | PASS |
| another task's name: the entry | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'agent sent an orch_id or task_id that differs from the launch token app_id=app-billing-c56cde-b10777'] | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'agent sent an orch_id or task_id that differs from the launch token app_id=app-billing-c56cde-b10777'] | PASS |
| another task's name: the task | task-c56cde | task-c56cde | PASS |
| a missing field: the entry | ['registration_policy_violation', 'denied', 'app:app-shipping-c56cde-ccf4d3', 'required field missing app_id=app-shipping-c56cde-ccf4d3'] | ['registration_policy_violation', 'denied', 'app:app-shipping-c56cde-ccf4d3', 'required field missing app_id=app-shipping-c56cde-ccf4d3'] | PASS |
| a missing field: the task | task-c56cde | task-c56cde | PASS |
| a made-up nonce: the entry | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'nonce not accepted app_id=app-billing-c56cde-b10777'] | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'nonce not accepted app_id=app-billing-c56cde-b10777'] | PASS |
| a made-up nonce: the task | task-c56cde | task-c56cde | PASS |
| a key of the wrong size: the entry | ['registration_policy_violation', 'denied', 'app:app-shipping-c56cde-ccf4d3', 'public key not accepted app_id=app-shipping-c56cde-ccf4d3'] | ['registration_policy_violation', 'denied', 'app:app-shipping-c56cde-ccf4d3', 'public key not accepted app_id=app-shipping-c56cde-ccf4d3'] | PASS |
| a key of the wrong size: the task | task-c56cde | task-c56cde | PASS |
| a wrong signature: the entry | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'signature not accepted app_id=app-billing-c56cde-b10777'] | ['registration_policy_violation', 'denied', 'app:app-billing-c56cde-b10777', 'signature not accepted app_id=app-billing-c56cde-b10777'] | PASS |
| a wrong signature: the task | task-c56cde | task-c56cde | PASS |
| the operator asks for billing's refusals | [4, {'app:app-billing-c56cde-b10777'}] | [4, {'app:app-billing-c56cde-b10777'}] | PASS |
| the operator asks for shipping's refusals | [3, {'app:app-shipping-c56cde-ccf4d3'}] | [3, {'app:app-shipping-c56cde-ccf4d3'}] | PASS |

The entries as the operator reads them:

```
registration_policy_violation [denied] by app:app-billing-c56cde-b10777: scope violation: requested [write:data:x] exceeds allowed [read:data:*] app_id=app-billing-c56cde-b10777
registration_policy_violation [denied] by app:app-shipping-c56cde-ccf4d3: scope violation: requested [admin:revoke:*] exceeds allowed [read:data:*] app_id=app-shipping-c56cde-ccf4d3
registration_policy_violation [denied] by app:app-billing-c56cde-b10777: agent sent an orch_id or task_id that differs from the launch token app_id=app-billing-c56cde-b10777
registration_policy_violation [denied] by app:app-shipping-c56cde-ccf4d3: required field missing app_id=app-shipping-c56cde-ccf4d3
registration_policy_violation [denied] by app:app-billing-c56cde-b10777: nonce not accepted app_id=app-billing-c56cde-b10777
registration_policy_violation [denied] by app:app-shipping-c56cde-ccf4d3: public key not accepted app_id=app-shipping-c56cde-ccf4d3
registration_policy_violation [denied] by app:app-billing-c56cde-b10777: signature not accepted app_id=app-billing-c56cde-b10777
```

## R5 [ACCEPTANCE]: the invitation still works

**Who:** Billing's agent, an outside service  
**Why it matters:** Recording a refusal must not cost an honest agent its one invitation.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| billing's agent asks again, correctly, with the same invitation | 200 | 200 | PASS |
| the outside service serves it | served | served | PASS |

## R6 [ACCEPTANCE]: an app is refused an invitation

**Who:** Two apps; operator reading the log  
**Why it matters:** An app the broker has no record of, holding a working token, is a sign that something was tampered with.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| lost signs in | 200 | 200 | PASS |
| a broken request: the answer is unchanged | [400, 'malformed JSON body'] | [400, 'malformed JSON body'] | PASS |
| an app without a record: the answer is unchanged | [403, 'app not found'] | [403, 'app not found'] | PASS |
| entries, one for each try | 2 | 2 | PASS |
| a broken request: the entry | ['launch_token_denied', 'denied', 'app:app-billing-c56cde-b10777', 'launch token denied for caller=app:app-billing-c56cde-b10777 reason=malformed JSON body'] | ['launch_token_denied', 'denied', 'app:app-billing-c56cde-b10777', 'launch token denied for caller=app:app-billing-c56cde-b10777 reason=malformed JSON body'] | PASS |
| an app without a record: the entry | ['launch_token_denied', 'denied', 'app:app-lost-c56cde-0f7e11', 'launch token denied for caller=app:app-lost-c56cde-0f7e11 reason=app not found'] | ['launch_token_denied', 'denied', 'app:app-lost-c56cde-0f7e11', 'launch token denied for caller=app:app-lost-c56cde-0f7e11 reason=app not found'] | PASS |

The entries as the operator reads them:

```
launch_token_denied [denied] by app:app-billing-c56cde-b10777: launch token denied for caller=app:app-billing-c56cde-b10777 reason=malformed JSON body
launch_token_denied [denied] by app:app-lost-c56cde-0f7e11: launch token denied for caller=app:app-lost-c56cde-0f7e11 reason=app not found
```

## R7 [ACCEPTANCE]: a stranger's made-up sign-ups leave no entry

**Who:** A stranger without any credential  
**Why it matters:** The log should hold refusals of people and apps the broker can name.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| made-up launch tokens refused, of 20 | 20 | 20 | PASS |
| made-up launch token with a field missing | 400 | 400 | PASS |
| a broken sign-up | 400 | 400 | PASS |
| entries added by all of these | 0 | 0 | PASS |
| a new app without signing in | 401 | 401 | PASS |
| that leaves only the entry the sign-in check always wrote | ['token_auth_failed'] | ['token_auth_failed'] | PASS |

## R8 [ACCEPTANCE]: after a restart, and nothing secret

**Who:** Operator restarts; auditor reads the database  
**Why it matters:** A record that is lost or altered proves nothing, and one that holds a key is a leak.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| refusals still there, same text | True | True | PASS |
| refusals from this run, at least | True | True | PASS |
| auditor: breaks in the saved log | 0 | 0 | PASS |
| secrets handled in this run | True | True | PASS |
| of those, found in the saved log | 0 | 0 | PASS |
| text of the broken request found in the saved log | False | False | PASS |

**Result: 72 of 72 passed.**
