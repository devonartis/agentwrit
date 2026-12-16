# P06-S4 — An app's limit cannot be changed to include reserved permissions [ACCEPTANCE]

**Who:** The operator, with the command-line tool.

**What:** Blocking operator permissions at registration is not enough if an update can add them later. The operator tries to widen `p06-app`'s limit to `read:data:*` plus `admin:revoke:*`, then looks at the app.

**Why:** A later update is exactly how such a permission would slip in: a tired operator, a copy-pasted command, or someone with access to the operator tool trying to give an app more than it should have.

**How to run:** Source the environment file. Run `awrit app update` with the wider limit and record the output and exit code. Then run `awrit app get` for the app.

**Expected:** The update shows an error and ends with a non-zero exit code; the app's limit is still `read:data:*`.

## Test Output

### Container mode: widen p06-app to read:data:*,admin:revoke:*, then look at it
```
$ p6_exit ./bin/awrit app update --id "$(jq -r .app_id "$P6_WORK/apps/p06.json")" --scopes "read:data:*,admin:revoke:*" | tail -3; echo "--- app get:"; ./bin/awrit app get "$(jq -r .app_id "$P6_WORK/apps/p06.json")"
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps/app-p06-app-747bb8","error_code":"invalid_request","request_id":"ca6ec1fb77c2463f"}

exit code: 1
--- app get:
FIELD      VALUE
APP_ID     app-p06-app-747bb8
NAME       p06-app
CLIENT_ID  pa-f99f60621fa9
STATUS     active
SCOPES     read:data:*
TOKEN_TTL  1800s
CREATED    2026-12-16T05:39:40Z
UPDATED    2026-12-16T05:39:40Z
[command exit status: 0]
```

## Verdict (container mode)

PASS — the update was refused with HTTP 400, 'admin and app permissions cannot be in an app's limit', exit code 1; awrit app get shows the limit is still read:data:* and the UPDATED time equals CREATED (nothing was changed).

### Bare-binary mode: widen p06-app, then look at it
```
$ p6_exit ./bin/awrit app update --id "$(jq -r .app_id "$P6_WORK/apps/p06.json")" --scopes "read:data:*,admin:revoke:*" | grep -E "^HTTP|exit code"; echo "--- app get:"; ./bin/awrit app get "$(jq -r .app_id "$P6_WORK/apps/p06.json")"
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps/app-p06-app-e02f26","error_code":"invalid_request","request_id":"9e870e68f2950510"}
exit code: 1
--- app get:
FIELD      VALUE
APP_ID     app-p06-app-e02f26
NAME       p06-app
CLIENT_ID  pa-9c79a1df4513
STATUS     active
SCOPES     read:data:*
TOKEN_TTL  1800s
CREATED    2026-12-16T05:42:26Z
UPDATED    2026-12-16T05:42:26Z
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the update was refused with HTTP 400 'admin and app permissions cannot be in an app's limit', exit code 1; the limit is still read:data:* and UPDATED equals CREATED.
