# RT-S3: every level of cancelling names the owner [ACCEPTANCE]

**Who:** Operator and App

**What:** Cancel by pass, by agent, by task and by hand-over chain, then use each cancelled pass.

**Why:** If the log does not say whose pass was used, nobody can follow up.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> s3` with a broker running (see `user-stories.md`).

**Expected:** Each use adds exactly one token_revoked_access naming agent, task and orchestrator, and no token_auth_failed.

## container mode (2026-12-23T06:26Z, commit 1870b8e)

```
--- by token
agent s3tok registered
$ ./bin/awrit revoke --level token --target 336afee4ed27c9ef6317da18de999601
REVOKED  LEVEL  TARGET                            COUNT
true     token  336afee4ed27c9ef6317da18de999601  1
[exit 0]
totals: token_revoked_access=2 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"274c93ebd2fc997f"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-tok/11213fa780626b3f task=rt-s3-tok orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=3 token_auth_failed=1
--- by agent
agent s3ag registered
$ ./bin/awrit revoke --level agent --target spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/b974e06624aa4845
REVOKED  LEVEL  TARGET                                                            COUNT
true     agent  spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/b974e06624aa4845  1
[exit 0]
totals: token_revoked_access=3 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"3ddbbac8876318d8"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/b974e06624aa4845 task=rt-s3-ag orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=4 token_auth_failed=1
--- by task, two agents
agent s3t1 registered
agent s3t2 registered
$ ./bin/awrit revoke --level task --target rt-s3-task
REVOKED  LEVEL  TARGET      COUNT
true     task   rt-s3-task  1
[exit 0]
totals: token_revoked_access=4 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"95d9aa784b462d50"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-task/d93dfaa3e693891f task=rt-s3-task orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=5 token_auth_failed=1
totals: token_revoked_access=5 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"05653cb929007cd4"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-task/4c7968fd6c230fc5 task=rt-s3-task orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=6 token_auth_failed=1
--- by chain: A hands work to B
$ rt_client agent a-container
== Agent a-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=a-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint 9-BnucCAT6PJky-MTjEHanR0ttThdJUOua_EShnHiLg, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(693 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/a-container/ac8c3f69f3d69d39
   note:    expires_in 300; key fingerprint 9-BnucCAT6PJky-MTjEHanR0ttThdJUOua_EShnHiLg
   note:    token cnf.jkt: 9-BnucCAT6PJky-MTjEHanR0ttThdJUOua_EShnHiLg
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client agent b-container
== Agent b-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=b-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint nhMrY8HGshyOs82ILf51d1winDhV6L3etQVodBTa_XQ, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(693 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/b-container/7940d2567856d144
   note:    expires_in 300; key fingerprint nhMrY8HGshyOs82ILf51d1winDhV6L3etQVodBTa_XQ
   note:    token cnf.jkt: nhMrY8HGshyOs82ILf51d1winDhV6L3etQVodBTa_XQ
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client delegate a-container --to b-container --scope read:data:* --as handed-container
== a-container hands ['read:data:*'] to b-container  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(693 chars); proof signed by a-container's own key (eyJ0eXAiOi…(468 chars)); to b-container, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1134 chars)
   note:    delegated token kept as 'handed-container' (goes with b-container's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names b-container's key: expected nhMrY8HGshyOs82ILf51d1winDhV6L3etQVodBTa_XQ, got nhMrY8HGshyOs82ILf51d1winDhV6L3etQVodBTa_XQ: MATCH

RESULT: all 2 checks matched
[exit 0]
A=spiffe://agentwrit.local/agent/p02-test/a-container/ac8c3f69f3d69d39
B=spiffe://agentwrit.local/agent/p02-test/b-container/7940d2567856d144
$ ./bin/awrit revoke --level chain --target spiffe://agentwrit.local/agent/p02-test/a-container/ac8c3f69f3d69d39
REVOKED  LEVEL  TARGET                                                                COUNT
true     chain  spiffe://agentwrit.local/agent/p02-test/a-container/ac8c3f69f3d69d39  1
[exit 0]
totals: token_revoked_access=6 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"d18956d5536d4aa0"}
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/b-container/7940d2567856d144 task=a-container orch=p02-test outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=7 token_auth_failed=1
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
--- by token
agent s3tok registered
$ ./bin/awrit revoke --level token --target 982a0e60acd2957cafa4c6c97d7fb6f9
REVOKED  LEVEL  TARGET                            COUNT
true     token  982a0e60acd2957cafa4c6c97d7fb6f9  1
[exit 0]
totals: token_revoked_access=2 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"fe1b970afa1983b7"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-tok/cef67ca4b4101649 task=rt-s3-tok orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=3 token_auth_failed=1
--- by agent
agent s3ag registered
$ ./bin/awrit revoke --level agent --target spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/e9b0d83926f85fc8
REVOKED  LEVEL  TARGET                                                            COUNT
true     agent  spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/e9b0d83926f85fc8  1
[exit 0]
totals: token_revoked_access=3 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"4e432a50b88bc61b"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/e9b0d83926f85fc8 task=rt-s3-ag orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=4 token_auth_failed=1
--- by task, two agents
agent s3t1 registered
agent s3t2 registered
$ ./bin/awrit revoke --level task --target rt-s3-task
REVOKED  LEVEL  TARGET      COUNT
true     task   rt-s3-task  1
[exit 0]
totals: token_revoked_access=4 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"dec273c6038e56ad"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-task/4deec9dcd0d59380 task=rt-s3-task orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=5 token_auth_failed=1
totals: token_revoked_access=5 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"cb52bab1b973e120"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-task/f4894e27a8745a74 task=rt-s3-task orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=6 token_auth_failed=1
--- by chain: A hands work to B
$ rt_client agent a-bare
== Agent a-bare joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=a-bare scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint eopdUZF78RLksXbWQl6619EAmd5JTD_pJiN90N8DyMU, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(680 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/a-bare/8a173a4375cd7af3
   note:    expires_in 300; key fingerprint eopdUZF78RLksXbWQl6619EAmd5JTD_pJiN90N8DyMU
   note:    token cnf.jkt: eopdUZF78RLksXbWQl6619EAmd5JTD_pJiN90N8DyMU
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client agent b-bare
== Agent b-bare joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=b-bare scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint pcE2WuTCjZ5CK3IpDpvoOTv4s-wqDk8e1YRtZsGaySg, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(680 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/b-bare/08d52974f8590256
   note:    expires_in 300; key fingerprint pcE2WuTCjZ5CK3IpDpvoOTv4s-wqDk8e1YRtZsGaySg
   note:    token cnf.jkt: pcE2WuTCjZ5CK3IpDpvoOTv4s-wqDk8e1YRtZsGaySg
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client delegate a-bare --to b-bare --scope read:data:* --as handed-bare
== a-bare hands ['read:data:*'] to b-bare  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(680 chars); proof signed by a-bare's own key (eyJ0eXAiOi…(468 chars)); to b-bare, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1110 chars)
   note:    delegated token kept as 'handed-bare' (goes with b-bare's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names b-bare's key: expected pcE2WuTCjZ5CK3IpDpvoOTv4s-wqDk8e1YRtZsGaySg, got pcE2WuTCjZ5CK3IpDpvoOTv4s-wqDk8e1YRtZsGaySg: MATCH

RESULT: all 2 checks matched
[exit 0]
A=spiffe://agentwrit.local/agent/p02-test/a-bare/8a173a4375cd7af3
B=spiffe://agentwrit.local/agent/p02-test/b-bare/08d52974f8590256
$ ./bin/awrit revoke --level chain --target spiffe://agentwrit.local/agent/p02-test/a-bare/8a173a4375cd7af3
REVOKED  LEVEL  TARGET                                                           COUNT
true     chain  spiffe://agentwrit.local/agent/p02-test/a-bare/8a173a4375cd7af3  1
[exit 0]
totals: token_revoked_access=6 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"2e9f429d9ab4b7f4"}
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/b-bare/08d52974f8590256 task=a-bare orch=p02-test outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=7 token_auth_failed=1
```

## Verdict

PASS in both modes: each level added one token_revoked_access naming agent, task and orchestrator; token_auth_failed did not move. For the chain the agent is B and the task is A's (both test agents share orchestrator p02-test).

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
--- by token
agent s3tok registered
$ ./bin/awrit revoke --level token --target 100f0883154df29d008f1b3f8418d172
REVOKED  LEVEL  TARGET                            COUNT
true     token  100f0883154df29d008f1b3f8418d172  1
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
[exit 0]
totals: token_revoked_access=2 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"e9a672118d87053b"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-tok/1129182293b05cd9 task=rt-s3-tok orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=3 token_auth_failed=1
--- by agent
agent s3ag registered
$ ./bin/awrit revoke --level agent --target spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/3fad77ba08e33de5
REVOKED  LEVEL  TARGET                                                            COUNT
true     agent  spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/3fad77ba08e33de5  1
[exit 0]
totals: token_revoked_access=3 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"61fbb0dc3ca33376"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-ag/3fad77ba08e33de5 task=rt-s3-ag orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=4 token_auth_failed=1
--- by task, two agents
agent s3t1 registered
agent s3t2 registered
$ ./bin/awrit revoke --level task --target rt-s3-task --app app-rt-app-container-d27947
REVOKED  LEVEL  TARGET      APP                          COUNT
true     task   rt-s3-task  app-rt-app-container-d27947  1
[exit 0]
totals: token_revoked_access=4 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"7f204f61c881be36"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-task/a485d8a36438b371 task=rt-s3-task orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=5 token_auth_failed=1
totals: token_revoked_access=5 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"0388d2c816688b43"}
token_revoked_access agent=spiffe://agentwrit.local/agent/rt-orch/rt-s3-task/cfa95cad54fc70d5 task=rt-s3-task orch=rt-orch outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=6 token_auth_failed=1
--- by chain: A hands work to B
$ rt_client agent a-container
== Agent a-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=a-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint gOV3nKkU8DHCOujDWIM3AfBkPJKs8KJvQ2PBIxQGM_o, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(745 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/a-container/52ac6a906d1b8a82
   note:    expires_in 300; key fingerprint gOV3nKkU8DHCOujDWIM3AfBkPJKs8KJvQ2PBIxQGM_o
   note:    token cnf.jkt: gOV3nKkU8DHCOujDWIM3AfBkPJKs8KJvQ2PBIxQGM_o
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client agent b-container
== Agent b-container joins  [app, then agent]
   sent:    POST /v1/app/launch-tokens  agent_name=b-container scope=['read:data:*'] max_ttl=300
   sent:    POST /v1/register  public key fingerprint xyMkh5L81tbcdJASLhmJwwyk16mRhCFMK6FiLBpngKM, signed challenge
   answer:  HTTP 200, new token eyJhbGciOi…(745 chars)
   note:    agent id spiffe://agentwrit.local/agent/p02-test/b-container/542b2ea1256fc3a3
   note:    expires_in 300; key fingerprint xyMkh5L81tbcdJASLhmJwwyk16mRhCFMK6FiLBpngKM
   note:    token cnf.jkt: xyMkh5L81tbcdJASLhmJwwyk16mRhCFMK6FiLBpngKM
   note:    cnf.jkt matches this agent's key: yes
   check:   HTTP status: expected 200, got 200: MATCH
   check:   cnf.jkt matches this agent's key: expected yes, got yes: MATCH

RESULT: all 2 checks matched
[exit 0]
$ rt_client delegate a-container --to b-container --scope read:data:* --as handed-container
== a-container hands ['read:data:*'] to b-container  [agent]
   sent:    POST /v1/delegate  token eyJhbGciOi…(745 chars); proof signed by a-container's own key (eyJ0eXAiOi…(469 chars)); to b-container, scope ['read:data:*']
   answer:  HTTP 200, new token eyJhbGciOi…(1186 chars)
   note:    delegated token kept as 'handed-container' (goes with b-container's key); expires_in 300; chain of 1
   check:   HTTP status: expected 200, got 200: MATCH
   check:   delegated token names b-container's key: expected xyMkh5L81tbcdJASLhmJwwyk16mRhCFMK6FiLBpngKM, got xyMkh5L81tbcdJASLhmJwwyk16mRhCFMK6FiLBpngKM: MATCH

RESULT: all 2 checks matched
[exit 0]
A=spiffe://agentwrit.local/agent/p02-test/a-container/52ac6a906d1b8a82
B=spiffe://agentwrit.local/agent/p02-test/b-container/542b2ea1256fc3a3
$ ./bin/awrit revoke --level chain --target spiffe://agentwrit.local/agent/p02-test/a-container/52ac6a906d1b8a82
REVOKED  LEVEL  TARGET                                                                COUNT
true     chain  spiffe://agentwrit.local/agent/p02-test/a-container/52ac6a906d1b8a82  1
[exit 0]
totals: token_revoked_access=6 token_auth_failed=1
$ POST /v1/token/renew <token>
POST /v1/token/renew -> HTTP 401
{"type":"urn:agentwrit:error:unauthorized","title":"Unauthorized","status":401,"detail":"token verification failed","instance":"/v1/token/renew","error_code":"unauthorized","request_id":"158777fddfad9291"}
token_revoked_access agent=spiffe://agentwrit.local/agent/p02-test/b-container/542b2ea1256fc3a3 task=a-container orch=p02-test outcome=denied resource=/v1/token/renew detail=revoked token used | path=/v1/token/renew
totals: token_revoked_access=7 token_auth_failed=1
```

## Verdict, container run at a2be1d3

PASS: each level added one token_revoked_access naming agent, task and orchestrator; token_auth_failed did not move.
