# AN1-S5 — When the operator lowers an app's limit, it applies to the next invitation at once [ACCEPTANCE]

Who: The operator, who decides "an1-std" should deal only in two-minute tokens; and the app, which signed in before the change.

What: The app signs in and gets a 15-minute invitation. The operator lowers the app's lifetime to 120 seconds. Using the same sign-in token from before the change, the app asks again for 15 minutes, then for 2 minutes. Finally it signs in again.

Why: If the old limit stays in force until the app's sign-in runs out, the operator's change is delayed up to 30 minutes, exactly when it matters most (a suspected compromise).

How to run: Source the environment file and run the commands below. Do not sign the app in again until the last step.

Expected: First 15-minute invitation accepted. After the change the app shows 120; 15 minutes is now refused (HTTP 400, limit 120) although the sign-in token is older than the change; 2 minutes is accepted; a new sign-in shows 120.

## Container mode

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=1800)
```

```
$ an1_launch an1-std '{"agent_name":"an1-before","allowed_scope":["read:data:*"],"max_ttl":900}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-before","allowed_scope":["read:data:*"],"max_ttl":900} -> HTTP 201 (sent 2026-12-16T16:41:10Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:41:40Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 900
  }
}

```

```
$ ./bin/awrit app update --id "$(an1_app_id an1-std)" --token-ttl 120
APP_ID              SCOPES       TOKEN_TTL  UPDATED_AT
app-an1-std-4c6620  read:data:*  120s       2026-12-16T16:41:10Z
```

```
$ ./bin/awrit app get "$(an1_app_id an1-std)"
FIELD      VALUE
APP_ID     app-an1-std-4c6620
NAME       an1-std
CLIENT_ID  as-1ffb06bb927d
STATUS     active
SCOPES     read:data:*
TOKEN_TTL  120s
CREATED    2026-12-16T16:40:53Z
UPDATED    2026-12-16T16:41:10Z
```

```
$ an1_launch an1-std '{"agent_name":"an1-after","allowed_scope":["read:data:*"],"max_ttl":900}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-after","allowed_scope":["read:data:*"],"max_ttl":900} -> HTTP 400 (sent 2026-12-16T16:41:11Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 120 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "2c56fc9e41abeb41"
}

```

```
$ an1_launch an1-std '{"agent_name":"an1-after-ok","allowed_scope":["read:data:*"],"max_ttl":120}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-after-ok","allowed_scope":["read:data:*"],"max_ttl":120} -> HTTP 201 (sent 2026-12-16T16:41:11Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:41:41Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 120
  }
}

```

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 429 (app token kept, expires_in=?)
```

The last step was refused with HTTP 429: the broker allows each app 3 quick sign-ins, then one every 6 seconds (an existing sign-in rate limit, not part of this fix), and the stories ran back to back at machine speed (4th an1-std sign-in within about 7 seconds). After waiting the 60 seconds the broker asks for, the same step was repeated, nothing else changed:

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=120)
```

### Verdict

PASS - After the operator lowered an1-std to 120 seconds, the app's older sign-in token could no longer get 900 seconds (400, limit 120) while 120 was accepted, and a new sign-in showed 120. Note: the new sign-in first answered HTTP 429 (existing sign-in rate limit, hit because the run was at machine speed) and succeeded after a 61-second wait.

## Bare binary (VPS) mode

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=1800)
```

```
$ an1_launch an1-std '{"agent_name":"an1-before","allowed_scope":["read:data:*"],"max_ttl":900}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-before","allowed_scope":["read:data:*"],"max_ttl":900} -> HTTP 201 (sent 2026-12-16T16:43:58Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:44:28Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 900
  }
}

```

```
$ ./bin/awrit app update --id "$(an1_app_id an1-std)" --token-ttl 120
APP_ID              SCOPES       TOKEN_TTL  UPDATED_AT
app-an1-std-6f6c4d  read:data:*  120s       2026-12-16T16:43:58Z
```

```
$ ./bin/awrit app get "$(an1_app_id an1-std)"
FIELD      VALUE
APP_ID     app-an1-std-6f6c4d
NAME       an1-std
CLIENT_ID  as-ea6fd22957f9
STATUS     active
SCOPES     read:data:*
TOKEN_TTL  120s
CREATED    2026-12-16T16:42:43Z
UPDATED    2026-12-16T16:43:58Z
```

```
$ an1_launch an1-std '{"agent_name":"an1-after","allowed_scope":["read:data:*"],"max_ttl":900}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-after","allowed_scope":["read:data:*"],"max_ttl":900} -> HTTP 400 (sent 2026-12-16T16:43:59Z)
{
  "type": "urn:agentwrit:error:invalid_request",
  "title": "Bad Request",
  "status": 400,
  "detail": "max_ttl must be between 1 and 120 seconds (the app's token_ttl)",
  "instance": "/v1/app/launch-tokens",
  "error_code": "invalid_request",
  "request_id": "58ec8cb72b36f511"
}

```

```
$ an1_launch an1-std '{"agent_name":"an1-after-ok","allowed_scope":["read:data:*"],"max_ttl":120}'
App an1-std: POST /v1/app/launch-tokens {"agent_name":"an1-after-ok","allowed_scope":["read:data:*"],"max_ttl":120} -> HTTP 201 (sent 2026-12-16T16:43:59Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T16:44:29Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 120
  }
}

```

```
$ an1_app_login an1-std
App an1-std: POST /v1/app/auth -> HTTP 200 (app token kept, expires_in=120)
```

### Verdict

PASS - Bare broker, run as written after a 61-second pause before the story (so the existing sign-in rate limit was not hit): old sign-in token refused 900 at limit 120, 120 accepted, new sign-in showed 120.
