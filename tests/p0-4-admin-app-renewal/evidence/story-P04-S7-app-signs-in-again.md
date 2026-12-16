# P04-S7 — An app signs in again when its token runs out [ACCEPTANCE]

**Who:** The operator registers the app with `awrit`; then the app itself, which in production is automated software (emulated here with the same HTTP requests the app sends).

**What:** The operator registers an app whose tokens live only 60 seconds. The app signs in, waits until its token has expired, and tries to use it, which fails. It then signs in again with its client id and secret and creates an invitation (launch token) for an agent.

**Why:** This is how apps keep working now that they cannot renew. If signing in again did not work, every app would stop the first time its token expired.

**How to run:** Source the environment file. Register the 60-second app with `awrit` and show the answer without its secret. The app signs in, waits 62 seconds, tries the expired token on its launch-token route, signs in again, and creates a launch token with the new token.

**Expected:** The first sign-in shows `expires_in=60`; the expired token is refused (`HTTP 401`); the new sign-in answers `HTTP 200`; the launch token is created (`HTTP 201`).

## Test Output

### Bare-binary mode: 60-second app, token expires, app signs in again
```
$ ./bin/awrit --json app register --name p04-short --scopes "read:data:*" --token-ttl 60 > "$P4_WORK/apps/p04short.json"; echo "register exit: $?"; jq -c "del(.client_secret)" "$P4_WORK/apps/p04short.json"; p4_app_token p04short s7old; sleep 62; echo "(waited 62 seconds)"; p4_launch s7old; p4_app_token p04short s7new; p4_launch s7new
register exit: 0
{"app_id":"app-p04-short-f1e663","name":"","client_id":"ps-61f058792a03","scopes":["read:data:*"],"token_ttl":60,"status":""}
POST /v1/app/auth -> HTTP 200 (app token saved as s7old, expires_in=60, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
(waited 62 seconds)
POST /v1/app/launch-tokens -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "token verification failed",
  "instance": "/v1/app/launch-tokens",
  "error_code": "unauthorized",
  "request_id": "c895d5e3cdc2c828"
}

POST /v1/app/auth -> HTTP 200 (app token saved as s7new, expires_in=60, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
POST /v1/app/launch-tokens -> HTTP 201
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T04:58:54Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the app registered with 60-second tokens got expires_in=60; after 62 seconds its old token was refused (HTTP 401); it signed in again with its client id and secret (HTTP 200) and created a launch token (HTTP 201).

### Container mode: 60-second app, token expires, app signs in again
```
$ ./bin/awrit --json app register --name p04-short --scopes "read:data:*" --token-ttl 60 > "$P4_WORK/apps/p04short.json"; echo "register exit: $?"; jq -c "del(.client_secret)" "$P4_WORK/apps/p04short.json"; p4_app_token p04short s7old; sleep 62; echo "(waited 62 seconds)"; p4_launch s7old; p4_app_token p04short s7new; p4_launch s7new
register exit: 0
{"app_id":"app-p04-short-d39eba","name":"","client_id":"ps-2525f61b0ebb","scopes":["read:data:*"],"token_ttl":60,"status":""}
POST /v1/app/auth -> HTTP 200 (app token saved as s7old, expires_in=60, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
(waited 62 seconds)
POST /v1/app/launch-tokens -> HTTP 401
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "token verification failed",
  "instance": "/v1/app/launch-tokens",
  "error_code": "unauthorized",
  "request_id": "a8b0d5dd663d28d0"
}

POST /v1/app/auth -> HTTP 200 (app token saved as s7new, expires_in=60, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
POST /v1/app/launch-tokens -> HTTP 201
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T05:07:19Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}
[command exit status: 0]
```

## Verdict (container mode)

PASS — the 60-second app's expired token was refused (HTTP 401); the app signed in again (HTTP 200, expires_in=60) and created a launch token (HTTP 201).
