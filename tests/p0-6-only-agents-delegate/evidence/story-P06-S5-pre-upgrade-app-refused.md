# P06-S5 — An app registered before the upgrade with a reserved limit cannot use it [ACCEPTANCE]

**Who:** The operator (on the old broker version), then the app (automated software, emulated with the same HTTP requests it sends).

**What:** Before this fix, nothing stopped the operator from giving an app the limit `admin:revoke:*` (the power to cancel tokens). Upgrades do not clean old data, so some installs will still have such apps. The broker runs the previous version; the operator registers `p06-old` with exactly that limit. The broker is then upgraded in place (same database). We check the app is still stored as it was — nothing is rewritten behind the operator's back — and the app asks for an agent invitation carrying `admin:revoke:*`.

**Why:** If an old app can still use an operator permission from its limit after the upgrade, every install that ever made that mistake stays open, and the fix only protects new installs.

**How to run:** Source the environment file. Start the previous version. The operator registers `p06-old` with limit `admin:revoke:*` (secret not shown). Start this branch's version on the same database. The operator looks at the app. The app signs in and asks for a launch token with `admin:revoke:*`.

**Expected:** On the previous version the registration succeeds with limit `admin:revoke:*`. After the upgrade the app is still stored with that limit (nothing rewritten). The app signs in (`HTTP 200`). The launch token request is refused with `HTTP 403` and no launch token comes back.

## Test Output

### Container mode: previous version registers p06-old; upgrade in place; the app uses its limit
```
$ p6_broker prev; ./bin/awrit --json app register --name p06-old --scopes "admin:revoke:*" > "$P6_WORK/apps/p06old.json"; echo "register exit: $?"; jq -c "del(.client_secret)" "$P6_WORK/apps/p06old.json"; p6_broker new; echo "--- after the upgrade:"; ./bin/awrit app get "$(jq -r .app_id "$P6_WORK/apps/p06old.json")"; p6_app_token p06old old1; p6_launch old1 old1lt "[\"admin:revoke:*\"]"; echo "launch token saved: $(test -s "$P6_WORK/lt/old1lt.lt" && echo YES || echo no)"
broker version: prev (mode: container)
broker healthy (HTTP 200)
register exit: 0
{"app_id":"app-p06-old-331e59","name":"","client_id":"po-d1ab1edea181","scopes":["admin:revoke:*"],"token_ttl":1800,"status":""}
broker version: new (mode: container)
broker healthy (HTTP 200)
--- after the upgrade:
FIELD      VALUE
APP_ID     app-p06-old-331e59
NAME       p06-old
CLIENT_ID  po-d1ab1edea181
STATUS     active
SCOPES     admin:revoke:*
TOKEN_TTL  1800s
CREATED    2026-12-16T05:40:35Z
UPDATED    2026-12-16T05:40:35Z
POST /v1/app/auth -> HTTP 200 (app token saved as old1, expires_in=1800)
POST /v1/app/launch-tokens -> HTTP 403
{
  "type": "urn:agentwrit:error:forbidden",
  "title": "Forbidden",
  "status": 403,
  "detail": "admin and app permissions cannot be given to agents",
  "instance": "/v1/app/launch-tokens",
  "error_code": "forbidden",
  "request_id": "e9cda7f865db523c"
}

launch token saved: no
[command exit status: 0]
```

## Verdict (container mode)

PASS — on the previous version (image agentwrit-broker:prev) the operator registered p06-old with limit admin:revoke:*. After the in-place upgrade to this branch (same data volume) the app is still stored with that limit, untouched (UPDATED = CREATED; D3: nothing rewritten). The app signed in (HTTP 200) but its request for a launch token with admin:revoke:* was refused with HTTP 403 forbidden, 'admin and app permissions cannot be given to agents', and no launch token was saved.

### Bare-binary mode: previous version registers p06-old; upgrade in place; the app uses its limit
```
$ p6_broker prev; ./bin/awrit --json app register --name p06-old --scopes "admin:revoke:*" > "$P6_WORK/apps/p06old.json"; echo "register exit: $?"; jq -c "del(.client_secret)" "$P6_WORK/apps/p06old.json"; p6_broker new; echo "--- after the upgrade:"; ./bin/awrit app get "$(jq -r .app_id "$P6_WORK/apps/p06old.json")" | grep -E "NAME|SCOPES|CREATED|UPDATED"; p6_app_token p06old old1; rm -f "$P6_WORK/lt/old1lt.lt"; p6_launch old1 old1lt "[\"admin:revoke:*\"]" | grep -E "HTTP|detail"; echo "launch token saved: $(test -s "$P6_WORK/lt/old1lt.lt" && echo YES || echo no)"
broker version: prev (mode: vps)
broker healthy (HTTP 200)
register exit: 0
{"app_id":"app-p06-old-1c7464","name":"","client_id":"po-13d6c15670cc","scopes":["admin:revoke:*"],"token_ttl":1800,"status":""}
broker version: new (mode: vps)
broker healthy (HTTP 200)
--- after the upgrade:
NAME       p06-old
SCOPES     admin:revoke:*
CREATED    2026-12-16T05:43:02Z
UPDATED    2026-12-16T05:43:02Z
POST /v1/app/auth -> HTTP 200 (app token saved as old1, expires_in=1800)
POST /v1/app/launch-tokens -> HTTP 403
  "detail": "admin and app permissions cannot be given to agents",
launch token saved: no
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — on ./bin/broker-prev the operator registered p06-old with admin:revoke:*; after starting this branch's ./bin/broker on the same database the app is still stored with that limit, untouched (UPDATED = CREATED); it signed in (HTTP 200) but its launch token request with admin:revoke:* was refused with HTTP 403 'admin and app permissions cannot be given to agents', and no launch token was saved.
