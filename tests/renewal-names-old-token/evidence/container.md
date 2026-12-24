# A renewal names the token it replaced: live test, container mode

**Who:** an operator, an application with two agents, and an outside data service.  
**What:** an agent swaps its token for a new one every few minutes. Every token has a serial number, which identifies it but does not work as one. The log now says which token each new one replaced, and which token was tried when a renewal is refused.  
**Why:** without this link, an operator who finds a token's serial number after a theft cannot tell which of an agent's many tokens it was, or what was done before and after with the others.  
**How to run:** `uv run --no-project tests/renewal-names-old-token/live.py container`  
**Expected:** using `awrit audit events` only, the operator gets from each agent's sign-up to the token it holds now, places every serial number the outside service noted, and sees which token each refused renewal used. Every row PASS.  
In the tables, 200 is the broker's code for yes, 401 for refused and 403 for not allowed.  
Run 2026-12-23 19:47 at commit 0b158e7.

## T1 [PRECONDITION]: two agents at work on one task

**Who:** Operator, an app and its agents, an outside service  
**Why it matters:** Nothing below means anything unless everyone really works first.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker is healthy | 200 | 200 | PASS |
| the app signs in | 200 | 200 | PASS |
| both agents sign up | [200, 200] | [200, 200] | PASS |
| the outside service serves both | ['served', 'served'] | ['served', 'served'] | PASS |

## T2 [ACCEPTANCE]: the agents work and renew

**Who:** Two agents, an outside service  
**Why it matters:** Agents must not notice the change. Only the operator's log says more.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| ann renews; the answer holds | [200, ['access_token', 'expires_in']] | [200, ['access_token', 'expires_in']] | PASS |
| the outside service serves ann's new token | served | served | PASS |
| bob renews; the answer holds | [200, ['access_token', 'expires_in']] | [200, ['access_token', 'expires_in']] | PASS |
| the outside service serves bob's new token | served | served | PASS |
| ann renews; the answer holds | [200, ['access_token', 'expires_in']] | [200, ['access_token', 'expires_in']] | PASS |
| the outside service serves ann's new token | served | served | PASS |
| bob renews; the answer holds | [200, ['access_token', 'expires_in']] | [200, ['access_token', 'expires_in']] | PASS |
| the outside service serves bob's new token | served | served | PASS |
| ann renews; the answer holds | [200, ['access_token', 'expires_in']] | [200, ['access_token', 'expires_in']] | PASS |
| the outside service serves ann's new token | served | served | PASS |

## T3 [ACCEPTANCE]: from sign-up to the newest token

**Who:** Operator, with awrit only  
**Why it matters:** After an incident someone asks what one agent did. If its tokens cannot be linked, nobody can say.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| ann: sign-ups found | 1 | 1 | PASS |
| ann: tokens reached, from sign-up to now | 4 | 4 | PASS |
| ann: they are the agent's tokens, in order | True | True | PASS |
| ann: renewals that fit nowhere | 0 | 0 | PASS |
| bob: sign-ups found | 1 | 1 | PASS |
| bob: tokens reached, from sign-up to now | 3 | 3 | PASS |
| bob: they are the agent's tokens, in order | True | True | PASS |
| bob: renewals that fit nowhere | 0 | 0 | PASS |

```
token_issued [success] Token issued, jti=b2fcec991cd08e3dac8efa72d399c4a1, ttl=120, sid=eff786ad471c382df5f1fd353c1eff57 app_id=app-reports-f9b1b7-cb75b5
token_renewed [success] token renewed for agent=spiffe://agentwrit.local/agent/ops/report-f9b1b7/52fa8748d39e9643 new_jti=ddeb39520eb23aafcb425d140f6338ea sid=eff786ad471c382df5f1fd353c1eff57 old_jti=b2fcec991cd08e3dac8efa72d399c4a1
token_renewed [success] token renewed for agent=spiffe://agentwrit.local/agent/ops/report-f9b1b7/52fa8748d39e9643 new_jti=7bdc0887a724657183794ce1607c6bc5 sid=eff786ad471c382df5f1fd353c1eff57 old_jti=ddeb39520eb23aafcb425d140f6338ea
token_renewed [success] token renewed for agent=spiffe://agentwrit.local/agent/ops/report-f9b1b7/52fa8748d39e9643 new_jti=5154a89a7e06174d0c798792dbf8704d sid=eff786ad471c382df5f1fd353c1eff57 old_jti=7bdc0887a724657183794ce1607c6bc5
```

## T4 [ACCEPTANCE]: a serial number from someone else's log

**Who:** Outside service, then the operator  
**Why it matters:** The service knows only serial numbers. The operator must be able to say whose they were.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| serial numbers the service noted | 7 | 7 | PASS |
| whose they were, in the order the service saw them | ann, bob, ann, bob, ann, bob, ann | ann, bob, ann, bob, ann, bob, ann | PASS |
| ann's are in the order of the log | ['b2fcec991cd08e3dac8efa72d399c4a1', 'ddeb39520eb23aafcb425d140f6338ea', '7bdc0887a724657183794ce1607c6bc5', '5154a89a7e06174d0c798792dbf8704d'] | ['b2fcec991cd08e3dac8efa72d399c4a1', 'ddeb39520eb23aafcb425d140f6338ea', '7bdc0887a724657183794ce1607c6bc5', '5154a89a7e06174d0c798792dbf8704d'] | PASS |

## T5 [ACCEPTANCE]: refused renewals

**Who:** People who should not renew, then the operator  
**Why it matters:** A refused renewal can be the first sign of a copied token. The operator needs to know which token was copied.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| no signature: refused, and recorded once as | [401, ['key_proof_failed']] | [401, ['key_proof_failed']] | PASS |
| no signature: the log names the token that was tried | True | True | PASS |
| a stranger's signature: refused, and recorded once as | [401, ['key_proof_failed']] | [401, ['key_proof_failed']] | PASS |
| a stranger's signature: the log names the token that was tried | True | True | PASS |
| a token that was already replaced: refused, and recorded once as | [401, ['token_revoked_access']] | [401, ['token_revoked_access']] | PASS |
| a token that was already replaced: the log names the token that was tried | True | True | PASS |
| presented the wrong way: refused, and recorded once as | [401, ['token_auth_failed']] | [401, ['token_auth_failed']] | PASS |
| presented the wrong way: the log names the token that was tried | True | True | PASS |
| a token lent by another agent: refused, and recorded once as | [403, ['token_renewal_failed']] | [403, ['token_renewal_failed']] | PASS |
| a token lent by another agent: the log names the token that was tried | True | True | PASS |
| a session at its end: refused, and recorded once as | [403, ['token_renewal_failed']] | [403, ['token_renewal_failed']] | PASS |
| a session at its end: the log names the token that was tried | True | True | PASS |

```
key_proof_failed [denied] key proof refused | route=/v1/token/renew | reason=missing | jti=5154a89a7e06174d0c798792dbf8704d
key_proof_failed [denied] key proof refused | route=/v1/token/renew | reason=wrong_key | jti=5154a89a7e06174d0c798792dbf8704d
token_revoked_access [denied] revoked token used | path=/v1/token/renew | jti=b2fcec991cd08e3dac8efa72d399c4a1
token_auth_failed [denied] invalid authorization scheme | expected=DPoP | path=/v1/token/renew | jti=5154a89a7e06174d0c798792dbf8704d
token_renewal_failed [denied] token renewal refused for owner=spiffe://agentwrit.local/agent/ops/report-f9b1b7/52fa8748d39e9643: delegated tokens cannot be renewed jti=0fc5030429a467bef937a10a5cf9fc86
token_renewal_failed [denied] token renewal failed for agent=spiffe://agentwrit.local/agent/ops/report-f9b1b7/0ce9900fd637abb4: session limit reached sid=7cf7e251291a1fc74753964c7d160235 jti=7e03d8b6831d00e2d4d2ed9d74adbcab
```

## T6 [ACCEPTANCE]: a made-up serial number

**Who:** Someone who altered a token, then the operator  
**Why it matters:** If the log repeated what a forger wrote, a forger could point the blame at another agent.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the altered token is refused | 401 | 401 | PASS |
| recorded once as | ['token_auth_failed'] | ['token_auth_failed'] | PASS |
| the made-up serial number is in the entry | False | False | PASS |
| bob is blamed for it | False | False | PASS |

## T7 [ACCEPTANCE]: after a broker restart

**Who:** An agent, then the operator  
**Why it matters:** Brokers get restarted. The history must not break in two.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| ann renews | 200 | 200 | PASS |
| the outside service serves the new token | served | served | PASS |
| ann: sign-ups found | 1 | 1 | PASS |
| ann: tokens reached, from sign-up to now | 5 | 5 | PASS |
| ann: they are the agent's tokens, in order | True | True | PASS |
| ann: renewals that fit nowhere | 0 | 0 | PASS |

## T8 [ACCEPTANCE]: no tokens in the log

**Who:** Operator  
**Why it matters:** The log is read by many people. A token in it would work for any of them.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| tokens used in this test | 12 | 12 | PASS |
| tokens found in the log | 0 | 0 | PASS |

**Result: 49 of 49 passed.**
