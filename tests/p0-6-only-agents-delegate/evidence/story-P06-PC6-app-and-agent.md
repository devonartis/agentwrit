# P06-PC6 — The operator registers the app, and the app has an agent [PRECONDITION]

**Who:** The operator (with the `awrit` command-line tool), then the app (automated software, emulated with the same HTTP requests it sends).

**What:** The operator registers an app called `p06-app` that may only hand out "read data" permission (`read:data:*`). The app then creates one agent, `a1`, the production way: it signs in, asks for an invitation (launch token) and the agent proves its identity with a fresh key.

**Why:** This is the starting point of every scenario (the "background"). If it fails, a later refusal could mean the fix works or could mean we never had a working app and agent.

**How to run:** Source the environment file. The operator lists apps, registers `p06-app` and shows the answer without its secret. The app creates agent `a1`. Show who owns `a1`'s token and what it may do, and ask whether it is valid.

**Expected:** The app is registered with limit `read:data:*`; the launch token answers `HTTP 201` and the registration `HTTP 200`; `a1` is owned by an agent id (`spiffe://…/agent/…`) with scope `["read:data:*"]`; `a1: valid=true`.

## Test Output

### Container mode: operator registers p06-app; app creates agent a1
```
$ p6_exit ./bin/awrit app list; ./bin/awrit --json app register --name p06-app --scopes "read:data:*" > "$P6_WORK/apps/p06.json"; echo "register exit: $?"; jq -c "del(.client_secret)" "$P6_WORK/apps/p06.json"; p6_register_agent p06 a1 "[\"read:data:*\"]"; p6_claims a1; p6_valid a1
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
exit code: 0
register exit: 0
{"app_id":"app-p06-app-747bb8","name":"","client_id":"pa-f99f60621fa9","scopes":["read:data:*"],"token_ttl":1800,"status":""}
POST /v1/app/launch-tokens -> HTTP 201
cat: $P6_WORK/lt/a1.lt: No such file or directory
POST /v1/register -> HTTP 400 (agent a1)
a1: valid=null
[command exit status: 0]
```

## Note on the first attempt (container mode)

NOT A VERDICT — test helper bug, not a broker result. The app was registered correctly and the launch token was issued (HTTP 201), but the helper p6_register_agent piped the launch-token step into 'head -1', which stopped it before it saved the launch token; the agent then registered with an empty launch token and the broker rightly answered HTTP 400. The helper now writes to a file first (env.sh). Re-run below.

### Container mode, re-run after the helper fix: app creates agent a1
```
$ p6_register_agent p06 a1 "[\"read:data:*\"]"; p6_claims a1; p6_valid a1
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent a1)
owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-a1/81cc1366d8bb54b4
scope: ["read:data:*"]
lifetime (exp - iat): 900 seconds
a1: valid=true
[command exit status: 0]
```

## Verdict (container mode)

PASS — p06-app registered with limit read:data:* (secret not shown); the app created agent a1 (launch token HTTP 201, registration HTTP 200); a1's token is owned by an agent id with scope [read:data:*], lifetime 900 seconds, and is valid.

### Bare-binary mode: operator registers p06-app; app creates agent a1
```
$ p6_exit ./bin/awrit app list; ./bin/awrit --json app register --name p06-app --scopes "read:data:*" > "$P6_WORK/apps/p06.json"; echo "register exit: $?"; jq -c "del(.client_secret)" "$P6_WORK/apps/p06.json"; p6_register_agent p06 a1 "[\"read:data:*\"]"; p6_claims a1; p6_valid a1
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
exit code: 0
register exit: 0
{"app_id":"app-p06-app-e02f26","name":"","client_id":"pa-9c79a1df4513","scopes":["read:data:*"],"token_ttl":1800,"status":""}
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent a1)
owner (sub): spiffe://agentwrit.local/agent/p06-orch/p06-task-a1/e5bda0af6d48f0a6
scope: ["read:data:*"]
lifetime (exp - iat): 900 seconds
a1: valid=true
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — p06-app registered with limit read:data:*; agent a1 created (launch token HTTP 201, registration HTTP 200), owned by an agent id with scope [read:data:*], valid.
