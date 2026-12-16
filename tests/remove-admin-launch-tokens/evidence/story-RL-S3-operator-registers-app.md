# RL-S3 — The operator registers an app, the first step of the new first-run path [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The operator, setting up the system for a team for the first time.

**What:** With the operator's own invitation address gone, the operator's job is to register an app and decide its limit (what the app's agents may ever do). The operator registers an app called `rl-pipeline` that may only read data and write logs, then lists the apps and views this one.

**Why:** If this step breaks, nobody can get an agent into a fresh system at all, because an app is now the only way in.

**How to run:** Source the environment file. Register the app with `awrit` and save its credentials to a private file (not shown). Show the saved answer with the secret removed. List the apps, then view the new app by its id.

**Expected:** Registration returns an app id, a client id and a client secret. The app appears in the list as active, with exactly the two scopes. The secret never appears in the evidence.

## Test Output — Container mode

### Container: register, show without the secret, list, get
```
$ ./bin/awrit --json app register --name rl-pipeline --scopes "read:data:*,write:logs:*" > "$RL_WORK/app.json"; echo "register exit $?"; jq 'del(.client_secret)' "$RL_WORK/app.json"; jq -r '"client_secret present: " + ((.client_secret // "") | length > 0 | tostring)' "$RL_WORK/app.json"; ./bin/awrit app list; ./bin/awrit app get "$(jq -r .app_id "$RL_WORK/app.json")"
register exit 0
{
  "app_id": "app-rl-pipeline-2247d0",
  "name": "",
  "client_id": "rp-10e0e6f2eae9",
  "scopes": [
    "read:data:*",
    "write:logs:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
client_secret present: true
NAME         APP_ID                  CLIENT_ID        STATUS  SCOPES                    TOKEN_TTL  CREATED
rl-pipeline  app-rl-pipeline-2247d0  rp-10e0e6f2eae9  active  read:data:*,write:logs:*  1800s      2026-12-16T11:24:51Z
Total: 1
FIELD      VALUE
APP_ID     app-rl-pipeline-2247d0
NAME       rl-pipeline
CLIENT_ID  rp-10e0e6f2eae9
STATUS     active
SCOPES     read:data:*, write:logs:*
TOKEN_TTL  1800s
CREATED    2026-12-16T11:24:51Z
UPDATED    2026-12-16T11:24:51Z
[command exit status: 0]
```

## Verdict (container)

PASS — registration returned app id `app-rl-pipeline-2247d0`, client id `rp-10e0e6f2eae9` and a client secret (present, not shown). The list and the detail view show the app `active` with exactly `read:data:*` and `write:logs:*`. Observation, not part of this change: the register answer itself carries `"name": ""` and `"status": ""` (the list and detail views carry the right values).

## Test Output — VPS mode

### VPS: register, show without the secret, list, get
```
$ ./bin/awrit --json app register --name rl-pipeline --scopes "read:data:*,write:logs:*" > "$RL_WORK/app.json"; echo "register exit $?"; jq 'del(.client_secret)' "$RL_WORK/app.json"; jq -r '"client_secret present: " + ((.client_secret // "") | length > 0 | tostring)' "$RL_WORK/app.json"; ./bin/awrit app list; ./bin/awrit app get "$(jq -r .app_id "$RL_WORK/app.json")"
register exit 0
{
  "app_id": "app-rl-pipeline-690f6b",
  "name": "",
  "client_id": "rp-804e2c1e8ed9",
  "scopes": [
    "read:data:*",
    "write:logs:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
client_secret present: true
NAME         APP_ID                  CLIENT_ID        STATUS  SCOPES                    TOKEN_TTL  CREATED
rl-pipeline  app-rl-pipeline-690f6b  rp-804e2c1e8ed9  active  read:data:*,write:logs:*  1800s      2026-12-16T11:34:59Z
Total: 1
FIELD      VALUE
APP_ID     app-rl-pipeline-690f6b
NAME       rl-pipeline
CLIENT_ID  rp-804e2c1e8ed9
STATUS     active
SCOPES     read:data:*, write:logs:*
TOKEN_TTL  1800s
CREATED    2026-12-16T11:34:59Z
UPDATED    2026-12-16T11:34:59Z
[command exit status: 0]
```

## Verdict (VPS)

PASS — registration returned app id `app-rl-pipeline-690f6b`, client id `rp-804e2c1e8ed9` and a client secret (present, not shown); the list and detail view show it `active` with exactly `read:data:*` and `write:logs:*`. Same observation as in container mode: the register answer carries empty `name` and `status`.
