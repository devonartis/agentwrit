# P07-PC5 — The operator registers the app [PRECONDITION]

**Who:** The operator, with the `awrit` command-line tool.

**What:** The operator lists apps and registers `p07-app`, which may only hand out "read data" (`read:data:*`). Its credentials are saved privately for the app; the secret is never shown.

**Why:** Every story below starts from this app (the scenarios' background). If the operator cannot register it, nothing after this can be trusted.

**How to run:** `awrit app list`, then `awrit --json app register --name p07-app --scopes "read:data:*"` into the work folder, then show the answer without its secret.

**Expected:** The list prints with no error; the app is registered with limit `read:data:*`.

## Test Output

### Container: operator lists apps and registers p07-app
```
$ ./bin/awrit app list; ./bin/awrit --json app register --name p07-app --scopes "read:data:*" > "$P7_WORK/apps/p07.json"; echo "register exit: $?"; jq "del(.client_secret)" "$P7_WORK/apps/p07.json"
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
register exit: 0
{
  "app_id": "app-p07-app-565751",
  "name": "",
  "client_id": "pa-86e0a8b20e9f",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

## Verdict (container)

PASS — the list printed (empty, fresh state) and p07-app was registered with limit read:data:*; the secret was not shown.

### Bare binary: operator lists apps and registers p07-app
```
$ ./bin/awrit app list; ./bin/awrit --json app register --name p07-app --scopes "read:data:*" > "$P7_WORK/apps/p07.json"; echo "register exit: $?"; jq "del(.client_secret)" "$P7_WORK/apps/p07.json"
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
register exit: 0
{
  "app_id": "app-p07-app-d3b90b",
  "name": "",
  "client_id": "pa-2ee075d2d559",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

## Verdict (bare binary)

PASS — empty list on the fresh broker, then p07-app registered with limit read:data:*; no secret shown.
