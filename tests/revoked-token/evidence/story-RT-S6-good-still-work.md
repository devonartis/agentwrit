# RT-S6: good passes still work [ACCEPTANCE]

**Who:** App (keeps the agent's key)

**What:** Hand over, renew, give the new pass to an outside service, release.

**Why:** A security fix that breaks honest agents is not shippable.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s6` with a broker running (see `user-stories.md`).

**Expected:** Every call succeeds, the service accepts, no refusal events.

## container mode (2026-12-23T06:27Z, commit 1870b8e)

```
totals: token_revoked_access=10 token_auth_failed=6
$ rt_client agent g-container
== Agent g-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=g-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(693 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/g-container/ec46399510ff92d7
   note:    expires_in 300; key fingerprint gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo
   note:    token cnf.jkt: gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client agent h-container
== Agent h-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=h-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint E9xWCrtaDrrmkVeccIXK4G72X3Dnq6nEwR7IG65RkLc, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(693 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/h-container/cb97fb375baa7b11
   note:    expires_in 300; key fingerprint E9xWCrtaDrrmkVeccIXK4G72X3Dnq6nEwR7IG65RkLc
   note:    token cnf.jkt: E9xWCrtaDrrmkVeccIXK4G72X3Dnq6nEwR7IG65RkLc
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client delegate g-container --to h-container --scope read:data:*
== g-container hands ['read:data:*'] to h-container  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(693 chars); proof signed by g-container's own key (eyJ0eXAiOi…(468 chars)); to h-container, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1134 chars)
   note:    delegated token kept as 'g-container-to-h-container' (goes with h-container's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names h-container's key: expected E9xWCrtaDrrmkVeccIXK4G72X3Dnq6nEwR7IG65RkLc, got E9xWCrtaDrrmkVeccIXK4G72X3Dnq6nEwR7IG65RkLc: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client renew g-container
== g-container renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(693 chars); proof signed by g-container's own key (eyJ0eXAiOi…(472 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(693 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/g-container/ec46399510ff92d7, got spiffe://agentwrit.local/agent/p02-test/g-container/ec46399510ff92d7: MATCH
   check:   same sid: expected 0765e3a997bbe6d89a0c89d72e7f20bf, got 0765e3a997bbe6d89a0c89d72e7f20bf: MATCH
   check:   same session_exp: expected 1798010852, got 1798010852: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo, got gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[exit 0]
$ rt_client service g-container --expect accepted
== Outside service receives g-container's current token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(693 chars)
   answer:  accepted
   note:    cnf.jkt the service saw: gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo
   check:   cnf.jkt equals g-container's key fingerprint: expected gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo, got gE1MusVCbJgcMSquMWP8M97rqEHgDz8-gvqw6k-eIWo: MATCH
   check:   service decision: expected accepted, got accepted: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client release g-container
== g-container releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(693 chars); proof signed by g-container's own key (eyJ0eXAiOi…(474 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[exit 0]
totals: token_revoked_access=10 token_auth_failed=6
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
totals: token_revoked_access=10 token_auth_failed=6
$ rt_client agent g-bare
== Agent g-bare joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=g-bare scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(680 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/g-bare/59dafdd561e7c6ff
   note:    expires_in 300; key fingerprint zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE
   note:    token cnf.jkt: zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client agent h-bare
== Agent h-bare joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=h-bare scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint pYJ5L1EAVnyi5L2ikfMzee2C4wi9NKY4zCt5PcprQOk, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(680 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/h-bare/c40c21501020aeb4
   note:    expires_in 300; key fingerprint pYJ5L1EAVnyi5L2ikfMzee2C4wi9NKY4zCt5PcprQOk
   note:    token cnf.jkt: pYJ5L1EAVnyi5L2ikfMzee2C4wi9NKY4zCt5PcprQOk
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client delegate g-bare --to h-bare --scope read:data:*
== g-bare hands ['read:data:*'] to h-bare  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(680 chars); proof signed by g-bare's own key (eyJ0eXAiOi…(468 chars)); to h-bare, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1110 chars)
   note:    delegated token kept as 'g-bare-to-h-bare' (goes with h-bare's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names h-bare's key: expected pYJ5L1EAVnyi5L2ikfMzee2C4wi9NKY4zCt5PcprQOk, got pYJ5L1EAVnyi5L2ikfMzee2C4wi9NKY4zCt5PcprQOk: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client renew g-bare
== g-bare renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(680 chars); proof signed by g-bare's own key (eyJ0eXAiOi…(472 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(680 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/g-bare/59dafdd561e7c6ff, got spiffe://agentwrit.local/agent/p02-test/g-bare/59dafdd561e7c6ff: MATCH
   check:   same sid: expected 4ac195ecf5282faa74b89f1488295766, got 4ac195ecf5282faa74b89f1488295766: MATCH
   check:   same session_exp: expected 1798010934, got 1798010934: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE, got zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[exit 0]
$ rt_client service g-bare --expect accepted
== Outside service receives g-bare's current token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(680 chars)
   answer:  accepted
   note:    cnf.jkt the service saw: zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE
   check:   cnf.jkt equals g-bare's key fingerprint: expected zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE, got zryCz4fZG3D3Sbi2nRfXhdnS_iUyqasX3X4EHdpTNPE: MATCH
   check:   service decision: expected accepted, got accepted: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client release g-bare
== g-bare releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(680 chars); proof signed by g-bare's own key (eyJ0eXAiOi…(474 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[exit 0]
totals: token_revoked_access=10 token_auth_failed=6
```

## Verdict

PASS in both modes: delegate, renew, outside service and release all succeeded; refusal totals did not move.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
totals: token_revoked_access=10 token_auth_failed=6
$ rt_client agent g-container
== Agent g-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=g-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(745 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/g-container/abf38803783f7e3a
   note:    expires_in 300; key fingerprint RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc
   note:    token cnf.jkt: RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client agent h-container
== Agent h-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=h-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 9U-XtGTyANTR7d3IpK7_YBLfI48J55WMSqSra5QIDFw, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(745 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/h-container/02e8a17b3f4f32f0
   note:    expires_in 300; key fingerprint 9U-XtGTyANTR7d3IpK7_YBLfI48J55WMSqSra5QIDFw
   note:    token cnf.jkt: 9U-XtGTyANTR7d3IpK7_YBLfI48J55WMSqSra5QIDFw
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client delegate g-container --to h-container --scope read:data:*
== g-container hands ['read:data:*'] to h-container  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(745 chars); proof signed by g-container's own key (eyJ0eXAiOi…(469 chars)); to h-container, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1186 chars)
   note:    delegated token kept as 'g-container-to-h-container' (goes with h-container's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names h-container's key: expected 9U-XtGTyANTR7d3IpK7_YBLfI48J55WMSqSra5QIDFw, got 9U-XtGTyANTR7d3IpK7_YBLfI48J55WMSqSra5QIDFw: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client renew g-container
== g-container renews, sending own proof  [agent]
   sent:    POST /v1/token/renew  token eyJhbGciOi…(745 chars); proof signed by g-container's own key (eyJ0eXAiOi…(473 chars))
   answer:  HTTP 200, new token eyJhbGciOi…(745 chars)
   check:   HTTP status: expected 200, got 200: MATCH
   check:   new token valid: expected yes, got yes: MATCH
   check:   same agent: expected spiffe://agentwrit.local/agent/p02-test/g-container/abf38803783f7e3a, got spiffe://agentwrit.local/agent/p02-test/g-container/abf38803783f7e3a: MATCH
   check:   same sid: expected a96386539b163472174b28f1ebdb26f3, got a96386539b163472174b28f1ebdb26f3: MATCH
   check:   same session_exp: expected 1798076679, got 1798076679: MATCH
   check:   same scope: expected ['read:data:*'], got ['read:data:*']: MATCH
   check:   same lifetime (s): expected 300, got 300: MATCH
   check:   same cnf.jkt: expected RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc, got RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc: MATCH
   check:   old token no longer valid: expected no, got no: MATCH

RESULT: all 9 checks matched
[exit 0]
$ rt_client service g-container --expect accepted
== Outside service receives g-container's current token  [outside service]
   sent:    POST /v1/token/validate  token eyJhbGciOi…(745 chars)
   answer:  accepted
   note:    cnf.jkt the service saw: RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc
   check:   cnf.jkt equals g-container's key fingerprint: expected RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc, got RklX3_V6GW6YcYX3oaHdzTktEUARMd4Omy72hCvFQpc: MATCH
   check:   service decision: expected accepted, got accepted: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client release g-container
== g-container releases its token, sending own proof  [agent]
   sent:    POST /v1/token/release  token eyJhbGciOi…(745 chars); proof signed by g-container's own key (eyJ0eXAiOi…(476 chars))
   answer:  HTTP 204
   check:   HTTP status: expected 204, got 204: MATCH
   check:   token no longer valid: expected no, got no: MATCH

RESULT: all 2 checks matched
[exit 0]
totals: token_revoked_access=10 token_auth_failed=6
```

## Verdict, container run at a2be1d3

PASS: delegate, renew, outside service and release all succeeded; refusal totals did not move.
