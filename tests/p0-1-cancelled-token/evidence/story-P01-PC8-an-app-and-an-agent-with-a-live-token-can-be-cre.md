# P01-PC8 — An app and an agent with a live token can be created [PRECONDITION]

**Persona:** Operator (registers the app), App (creates the agent, with curl through `ct_register_agent`) · **Tool:** `awrit`, `curl` · **Mode:** both

Who: The operator, then the app, as in production.

What: The operator registers an app limited to "read data". The app signs in, asks for an invitation (launch token) and an agent uses it to get its own short-lived token. The resource-server question "is this token valid?" is asked once.

Why: This is the starting point of every story. If it fails, a later "token not valid" could mean the fix works, or could mean we never had a live token.

How to run: 
  1. Operator: `./bin/awrit --json app register --name p01-app --scopes "read:data:*" > "$CT_WORK/app.json"` (show it only through `jq 'del(.client_secret)' "$CT_WORK/app.json"`).
  2. App: `ct_register_agent pc8 '["read:data:*"]'`.
  3. `ct_valid pc8`.

Expected: App registration prints no error. Registration of the agent ends `HTTP 200` and prints the token lifetime. `ct_valid pc8` prints `pc8: valid=true`.

## Test Output

### Container mode, step 1: operator registers the app (saved to a file)
```
$ -e ./bin/awrit --json app register --name p01-app --scopes "read:data:*" > "$CT_WORK/app.json"

[command exit status: 0]
```

### Container mode, step 1: the registration answer, secret removed
```
$ -e jq "del(.client_secret)" "$CT_WORK/app.json"
{
  "app_id": "app-p01-app-51f757",
  "name": "",
  "client_id": "pa-842c54dab9eb",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

### Container mode, step 2: the app creates an agent
```
$ ct_register_agent pc8 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent pc8, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, step 3: is the agent's token valid?
```
$ ct_valid pc8
pc8: valid=true
[command exit status: 0]
```

## Verdict (container mode)

PASS — the operator registered an app limited to `read:data:*` (no error; the answer is shown with the client secret removed). The app signed in (200), got a launch token (201), and the agent registered (200) with a token lasting 900 seconds. The resource-server question answered `pc8: valid=true`.
### Bare-binary mode, step 1: operator registers the app (saved to a file)
```
$ -e ./bin/awrit --json app register --name p01-app --scopes "read:data:*" > "$CT_WORK/app.json"

[command exit status: 0]
```

### Bare-binary mode, step 1: the registration answer, secret removed
```
$ -e jq "del(.client_secret)" "$CT_WORK/app.json"
{
  "app_id": "app-p01-app-cc5a62",
  "name": "",
  "client_id": "pa-5fc9b048b11a",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

### Bare-binary mode, step 2: the app creates an agent
```
$ ct_register_agent pc8 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent pc8, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, step 3: is the agent's token valid?
```
$ ct_valid pc8
pc8: valid=true
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — app registered (secret removed from what is shown), app sign-in 200, launch token 201, agent registered 200 with a 900-second token, `pc8: valid=true`.
### Container mode, re-check after the review fix, step 1: operator registers the app (saved to a file)
```
$ -e ./bin/awrit --json app register --name p01-app --scopes "read:data:*" > "$CT_WORK/app.json"
Error: HTTP 500: {"type":"urn:agentwrit:error:internal_error","title":"Internal Server Error","status":500,"detail":"failed to register app","instance":"/v1/admin/apps","error_code":"internal_error","request_id":"d26ee090deffc56f"}

Usage:
  awrit app register [flags]

Flags:
  -h, --help            help for register
      --name string     app name (required)
      --scopes string   comma-separated scope ceiling (required)
      --token-ttl int   app JWT TTL in seconds (default: global AA_APP_TOKEN_TTL)

Global Flags:
      --json   output raw JSON

HTTP 500: {"type":"urn:agentwrit:error:internal_error","title":"Internal Server Error","status":500,"detail":"failed to register app","instance":"/v1/admin/apps","error_code":"internal_error","request_id":"d26ee090deffc56f"}
[command exit status: 1]
```

### Container mode, re-check after the review fix, step 1: the registration answer, secret removed
```
$ -e jq "del(.client_secret)" "$CT_WORK/app.json"

[command exit status: 0]
```

### Container mode, re-check after the review fix, step 2: the app creates an agent
```
$ ct_register_agent pc8 ["read:data:*"]
POST /v1/app/auth -> HTTP 400
POST /v1/app/launch-tokens -> HTTP 401
jq: error (at <stdin>:1): null (null) cannot be matched, as it is not a string
POST /v1/register -> HTTP 400 (agent pc8, token lasts null seconds)
[command exit status: 0]
```

### Container mode, re-check after the review fix, step 3: is the agent's token valid?
```
$ ct_valid pc8
pc8: valid=null
[command exit status: 0]
```

## Verdict (container mode, re-check attempt after the review fix)

NOT VALID AS A RUN — setup only, not about the fix. The container's database still held the app `p01-app` from the earlier run, and registering the same name again was answered with HTTP 500 "failed to register app" (a duplicate app name gets a 500 instead of a clear refusal; logged as a separate issue). With no app credentials, the agent could not be created (`valid=null`). The re-check continues below with a new app name.

### Container mode re-check: operator registers a new app name (saved to a file)
```
$ -e ./bin/awrit --json app register --name p01-recheck-c --scopes "read:data:*" > "$CT_WORK/app.json"

[command exit status: 0]
```

### Container mode re-check: the registration answer, secret removed
```
$ -e jq "del(.client_secret)" "$CT_WORK/app.json"
{
  "app_id": "app-p01-recheck-c-312fe0",
  "name": "",
  "client_id": "prc-2ce416ae5f47",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

