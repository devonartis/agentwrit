# P06-S3 — An app cannot be registered with a limit that includes reserved permissions [ACCEPTANCE]

**Who:** The operator, registering apps with the command-line tool.

**What:** When the operator registers an app, they set its limit: the most it may hand to its agents. Permissions starting `admin:` (the operator's own) or `app:` (an app's own) must never be in that limit, because the app could then hand operator or app power to an agent. The operator tries four limits that contain one: `admin:revoke:*`; `app:launch-tokens:*`; `read:data:*` together with `admin:audit:*`; and `admin:revoke:one-token`. Then lists the apps.

**Why:** If such a limit is accepted, the operator has unknowingly allowed agents to cancel tokens or read the audit trail. The limit — the operator's main control over an app — would protect nothing.

**How to run:** Source the environment file. Run `awrit app register` four times, once with each limit, each time recording the output and the exit code. Then run `awrit app list`.

**Expected:** Each registration shows an error containing "admin and app permissions cannot be in an app's limit" and ends with a non-zero exit code. The list shows only `p06-app`; none of the four apps exists.
(Wording note: the scenario phrases this as "cannot be given to an app's agents"; the spec's contract table gives the exact text above, which says the same thing.)

## Test Output

### Container mode: four registrations with reserved permissions, then the app list
```
$ p6_exit ./bin/awrit app register --name p06-bad1 --scopes "admin:revoke:*" | tail -3; p6_exit ./bin/awrit app register --name p06-bad2 --scopes "app:launch-tokens:*" | tail -3; p6_exit ./bin/awrit app register --name p06-bad3 --scopes "read:data:*,admin:audit:*" | tail -3; p6_exit ./bin/awrit app register --name p06-bad4 --scopes "admin:revoke:one-token" | tail -3; echo "--- app list:"; ./bin/awrit app list
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"3895b9bfd9e60b85"}

exit code: 1
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"0d2483837abed5d8"}

exit code: 1
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"6d56ebcd67c7ff31"}

exit code: 1
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"30657432ebcdfada"}

exit code: 1
--- app list:
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p06-app  app-p06-app-747bb8  pa-f99f60621fa9  active  read:data:*  1800s      2026-12-16T05:39:40Z
Total: 1
[command exit status: 0]
```

## Verdict (container mode)

PASS — all four registrations (admin:revoke:*; app:launch-tokens:*; read:data:* with admin:audit:*; admin:revoke:one-token) were refused with HTTP 400 invalid_request, 'admin and app permissions cannot be in an app's limit', and awrit exited with code 1 each time (only the last three lines of awrit's output are shown). The app list holds only p06-app; none of the four exists.

### Bare-binary mode: four registrations with reserved permissions, then the app list
```
$ for pair in "p06-bad1|admin:revoke:*" "p06-bad2|app:launch-tokens:*" "p06-bad3|read:data:*,admin:audit:*" "p06-bad4|admin:revoke:one-token"; do p6_exit ./bin/awrit app register --name "${pair%%|*}" --scopes "${pair#*|}" | grep -E "^HTTP|exit code"; done; echo "--- app list:"; ./bin/awrit app list
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"eaf6e4327dfab1d4"}
exit code: 1
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"76cb8cdbf435ab49"}
exit code: 1
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"00a1059f76fa9ca4"}
exit code: 1
HTTP 400: {"type":"urn:agentwrit:error:invalid_request","title":"Bad Request","status":400,"detail":"admin and app permissions cannot be in an app's limit","instance":"/v1/admin/apps","error_code":"invalid_request","request_id":"6eafbf9f3e2becb1"}
exit code: 1
--- app list:
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p06-app  app-p06-app-e02f26  pa-9c79a1df4513  active  read:data:*  1800s      2026-12-16T05:42:26Z
Total: 1
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — all four limits (admin:revoke:*; app:launch-tokens:*; read:data:*,admin:audit:*; admin:revoke:one-token) refused with HTTP 400 'admin and app permissions cannot be in an app's limit', exit code 1 each; only p06-app exists.
