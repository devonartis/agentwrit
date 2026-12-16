# P04-PC5 — The operator tool reaches the broker and registers the app [PRECONDITION]

**Who:** The operator, using the `awrit` command-line tool.

**What:** The operator lists apps (the tool signs in with the admin secret behind the scenes), then registers an app called `p04-app` that is only allowed to read data. Its credentials are saved to the private work folder for the app to use later; the secret is never shown.

**Why:** Every story below starts from this app (the "background" of the approved scenarios). If the operator cannot sign in or register it, nothing after this can be trusted.

**How to run:** Run `awrit app list`, then `awrit --json app register --name p04-app --scopes "read:data:*"` into the work folder, then show the saved answer with the secret removed.

**Expected:** The list prints with no error; registration shows an app id and client id, with no secret on screen.

## Test Output

### Bare-binary mode: operator lists apps and registers p04-app
```
$ p4_exit ./bin/awrit app list; ./bin/awrit --json app register --name p04-app --scopes "read:data:*" > "$P4_WORK/apps/p04.json"; echo "register exit: $?"; jq "del(.client_secret)" "$P4_WORK/apps/p04.json"
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
exit code: 0
register exit: 0
{
  "app_id": "app-p04-app-66b763",
  "name": "",
  "client_id": "pa-2160308b751e",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — awrit signed in and listed apps (empty, exit 0); p04-app registered with limit read:data:* (app id and client id shown, secret not shown).

### Container mode: operator lists apps and registers p04-app
```
$ p4_exit ./bin/awrit app list; ./bin/awrit --json app register --name p04-app --scopes "read:data:*" > "$P4_WORK/apps/p04.json"; echo "register exit: $?"; jq "del(.client_secret)" "$P4_WORK/apps/p04.json"
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
exit code: 0
register exit: 0
{
  "app_id": "app-p04-app-96a9ed",
  "name": "",
  "client_id": "pa-9c6037fe49b5",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
```

## Verdict (container mode)

PASS — awrit signed in to the container broker and listed apps (empty, exit 0); p04-app registered with limit read:data:* (secret not shown).
