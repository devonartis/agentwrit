# AN1-S8 — The operator can see every refused invitation, and the limit each one hit [ACCEPTANCE]

Who: The operator, reviewing the day's activity.

What: The operator reads the audit trail for refused invitations, then for accepted ones.

Why: An app that keeps asking for longer agent tokens than allowed is a sign of a bug or a compromise. If refusals leave no trace the operator cannot spot it; if accepted invitations do not show the cut lifetime, the operator cannot tell what an agent really got.

How to run: Run after stories S1 to S7 in the same mode. Source the environment file and run the commands below.

Expected: Exactly 6 refusals (S1: 2, limit 60; S4: 2, limit 1800; S5: 1, limit 120; S6a: 1, limit 60), each naming the app and giving the same reason as the refusal message, with no token or secret text. Accepted invitations include the story S3 ones with 60 and 300 seconds, and none for refused requests.

## Container mode

```
$ ./bin/awrit audit events --event-type launch_token_denied --outcome denied
ID          TIMESTAMP                       EVENT TYPE           AGENT ID                  OUTCOME  DETAIL
evt-000009  2026-12-16T16:40:59.108805543Z  launch_token_denied  app:app-an1-short-1be368  denied   launch token denied for agent=an1-day by=app:app-an1-shor...
evt-000010  2026-12-16T16:40:59.135417627Z  launch_token_denied  app:app-an1-short-1be368  denied   launch token denied for agent=an1-edge by=app:app-an1-sho...
evt-000027  2026-12-16T16:41:07.972541631Z  launch_token_denied  app:app-an1-std-4c6620    denied   launch token denied for agent=an1-zero by=app:app-an1-std...
evt-000028  2026-12-16T16:41:07.993343756Z  launch_token_denied  app:app-an1-std-4c6620    denied   launch token denied for agent=an1-neg by=app:app-an1-std-...
evt-000034  2026-12-16T16:41:11.036202716Z  launch_token_denied  app:app-an1-std-4c6620    denied   launch token denied for agent=an1-after by=app:app-an1-st...
evt-000038  2026-12-16T16:42:28.98901371Z   launch_token_denied  app:app-an1-short-1be368  denied   launch token denied for agent=an1-orch/an1-sdk-s6a by=app...
Showing 6 of 6 events (offset=0, limit=100)
```

```
$ ./bin/awrit --json audit events --event-type launch_token_denied --outcome denied > "$AN1_WORK/denied.json"; echo "exit $?"
exit 0
```

```
$ jq -r '.events[] | .detail' "$AN1_WORK/denied.json"
launch token denied for agent=an1-day by=app:app-an1-short-1be368 reason=max_ttl must be between 1 and 60 seconds (the app's token_ttl)
launch token denied for agent=an1-edge by=app:app-an1-short-1be368 reason=max_ttl must be between 1 and 60 seconds (the app's token_ttl)
launch token denied for agent=an1-zero by=app:app-an1-std-4c6620 reason=max_ttl must be between 1 and 1800 seconds (the app's token_ttl)
launch token denied for agent=an1-neg by=app:app-an1-std-4c6620 reason=max_ttl must be between 1 and 1800 seconds (the app's token_ttl)
launch token denied for agent=an1-after by=app:app-an1-std-4c6620 reason=max_ttl must be between 1 and 120 seconds (the app's token_ttl)
launch token denied for agent=an1-orch/an1-sdk-s6a by=app:app-an1-short-1be368 reason=max_ttl must be between 1 and 60 seconds (the app's token_ttl)
```

```
$ jq -r '"entries: \(.events|length)"' "$AN1_WORK/denied.json"
entries: 6
```

```
$ jq -r '.events[] | "\(.event_type) | \(.outcome) | \(.agent_id)"' "$AN1_WORK/denied.json"
launch_token_denied | denied | app:app-an1-short-1be368
launch_token_denied | denied | app:app-an1-short-1be368
launch_token_denied | denied | app:app-an1-std-4c6620
launch_token_denied | denied | app:app-an1-std-4c6620
launch_token_denied | denied | app:app-an1-std-4c6620
launch_token_denied | denied | app:app-an1-short-1be368
```

```
$ echo "entries containing token or secret text (JWT, or 32+ hex characters): $(grep -cE "eyJ[A-Za-z0-9_-]{10,}|[0-9a-f]{32,}\b" <(jq -r ".events[] | .detail" "$AN1_WORK/denied.json"))"
entries containing token or secret text (JWT, or 32+ hex characters): 0
```

```
$ ./bin/awrit audit events --event-type launch_token_issued
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000012  2026-12-16T16:41:01.988005378Z  launch_token_issued            success  launch token issued for agent=an1-at scope=[read:data:*] ...
evt-000015  2026-12-16T16:41:02.230028212Z  launch_token_issued            success  launch token issued for agent=an1-below scope=[read:data:...
evt-000019  2026-12-16T16:41:05.00699938Z   launch_token_issued            success  launch token issued for agent=an1-default-short scope=[re...
evt-000023  2026-12-16T16:41:05.343595421Z  launch_token_issued            success  launch token issued for agent=an1-default-std scope=[read...
evt-000030  2026-12-16T16:41:10.610198757Z  launch_token_issued            success  launch token issued for agent=an1-before scope=[read:data...
evt-000035  2026-12-16T16:41:11.054448841Z  launch_token_issued            success  launch token issued for agent=an1-after-ok scope=[read:da...
evt-000040  2026-12-16T16:42:29.413580335Z  launch_token_issued            success  launch token issued for agent=an1-orch/an1-sdk-s6b scope=...
evt-000044  2026-12-16T16:42:29.877645627Z  launch_token_issued            success  launch token issued for agent=an1-orch/an1-sdk-s6c scope=...
evt-000048  2026-12-16T16:42:32.677522378Z  launch_token_issued            success  launch token issued for agent=an1-long scope=[read:data:*...
Showing 9 of 9 events (offset=0, limit=100)
```

```
$ ./bin/awrit --json audit events --event-type launch_token_issued > "$AN1_WORK/issued.json"; echo "exit $?"
exit 0
```

```
$ jq -r '.events[] | .detail' "$AN1_WORK/issued.json"
launch token issued for agent=an1-at scope=[read:data:*] max_ttl=60 created_by=app:app-an1-short-1be368 app_id=app-an1-short-1be368
launch token issued for agent=an1-below scope=[read:data:*] max_ttl=30 created_by=app:app-an1-short-1be368 app_id=app-an1-short-1be368
launch token issued for agent=an1-default-short scope=[read:data:*] max_ttl=60 created_by=app:app-an1-short-1be368 app_id=app-an1-short-1be368
launch token issued for agent=an1-default-std scope=[read:data:*] max_ttl=300 created_by=app:app-an1-std-4c6620 app_id=app-an1-std-4c6620
launch token issued for agent=an1-before scope=[read:data:*] max_ttl=900 created_by=app:app-an1-std-4c6620 app_id=app-an1-std-4c6620
launch token issued for agent=an1-after-ok scope=[read:data:*] max_ttl=120 created_by=app:app-an1-std-4c6620 app_id=app-an1-std-4c6620
launch token issued for agent=an1-orch/an1-sdk-s6b scope=[read:data:*] max_ttl=60 created_by=app:app-an1-short-1be368 app_id=app-an1-short-1be368
launch token issued for agent=an1-orch/an1-sdk-s6c scope=[read:data:*] max_ttl=300 created_by=app:app-an1-long-580dc8 app_id=app-an1-long-580dc8
launch token issued for agent=an1-long scope=[read:data:*] max_ttl=7200 created_by=app:app-an1-long-580dc8 app_id=app-an1-long-580dc8
```

### Verdict

PASS - Exactly 6 refusals (S1 two at limit 60, S4 two at 1800, S5 one at 120, S6a one at 60), each naming the app and giving the same reason as the refusal message, with no token or secret text. 9 accepted invitations, including the cut 60 and the default 300 from S3, and none for a refused request.

## Bare binary (VPS) mode

```
$ ./bin/awrit audit events --event-type launch_token_denied --outcome denied
ID          TIMESTAMP                    EVENT TYPE           AGENT ID                  OUTCOME  DETAIL
evt-000009  2026-12-16T16:42:46.866727Z  launch_token_denied  app:app-an1-short-73e477  denied   launch token denied for agent=an1-day by=app:app-an1-shor...
evt-000010  2026-12-16T16:42:46.880719Z  launch_token_denied  app:app-an1-short-73e477  denied   launch token denied for agent=an1-edge by=app:app-an1-sho...
evt-000027  2026-12-16T16:42:55.018691Z  launch_token_denied  app:app-an1-std-6f6c4d    denied   launch token denied for agent=an1-zero by=app:app-an1-std...
evt-000028  2026-12-16T16:42:55.033018Z  launch_token_denied  app:app-an1-std-6f6c4d    denied   launch token denied for agent=an1-neg by=app:app-an1-std-...
evt-000034  2026-12-16T16:43:59.092908Z  launch_token_denied  app:app-an1-std-6f6c4d    denied   launch token denied for agent=an1-after by=app:app-an1-st...
evt-000038  2026-12-16T16:44:02.67185Z   launch_token_denied  app:app-an1-short-73e477  denied   launch token denied for agent=an1-orch/an1-sdk-s6a by=app...
Showing 6 of 6 events (offset=0, limit=100)
```

```
$ ./bin/awrit --json audit events --event-type launch_token_denied --outcome denied > "$AN1_WORK/denied.json"; echo "exit $?"
exit 0
```

```
$ jq -r '.events[] | .detail' "$AN1_WORK/denied.json"
launch token denied for agent=an1-day by=app:app-an1-short-73e477 reason=max_ttl must be between 1 and 60 seconds (the app's token_ttl)
launch token denied for agent=an1-edge by=app:app-an1-short-73e477 reason=max_ttl must be between 1 and 60 seconds (the app's token_ttl)
launch token denied for agent=an1-zero by=app:app-an1-std-6f6c4d reason=max_ttl must be between 1 and 1800 seconds (the app's token_ttl)
launch token denied for agent=an1-neg by=app:app-an1-std-6f6c4d reason=max_ttl must be between 1 and 1800 seconds (the app's token_ttl)
launch token denied for agent=an1-after by=app:app-an1-std-6f6c4d reason=max_ttl must be between 1 and 120 seconds (the app's token_ttl)
launch token denied for agent=an1-orch/an1-sdk-s6a by=app:app-an1-short-73e477 reason=max_ttl must be between 1 and 60 seconds (the app's token_ttl)
```

```
$ jq -r '"entries: \(.events|length)"' "$AN1_WORK/denied.json"
entries: 6
```

```
$ jq -r '.events[] | "\(.event_type) | \(.outcome) | \(.agent_id)"' "$AN1_WORK/denied.json"
launch_token_denied | denied | app:app-an1-short-73e477
launch_token_denied | denied | app:app-an1-short-73e477
launch_token_denied | denied | app:app-an1-std-6f6c4d
launch_token_denied | denied | app:app-an1-std-6f6c4d
launch_token_denied | denied | app:app-an1-std-6f6c4d
launch_token_denied | denied | app:app-an1-short-73e477
```

```
$ echo "entries containing token or secret text (JWT, or 32+ hex characters): $(grep -cE "eyJ[A-Za-z0-9_-]{10,}|[0-9a-f]{32,}\b" <(jq -r ".events[] | .detail" "$AN1_WORK/denied.json"))"
entries containing token or secret text (JWT, or 32+ hex characters): 0
```

```
$ ./bin/awrit audit events --event-type launch_token_issued
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000012  2026-12-16T16:42:49.385513Z  launch_token_issued            success  launch token issued for agent=an1-at scope=[read:data:*] ...
evt-000015  2026-12-16T16:42:49.444892Z  launch_token_issued            success  launch token issued for agent=an1-below scope=[read:data:...
evt-000019  2026-12-16T16:42:52.053617Z  launch_token_issued            success  launch token issued for agent=an1-default-short scope=[re...
evt-000023  2026-12-16T16:42:52.302005Z  launch_token_issued            success  launch token issued for agent=an1-default-std scope=[read...
evt-000030  2026-12-16T16:43:58.702326Z  launch_token_issued            success  launch token issued for agent=an1-before scope=[read:data...
evt-000035  2026-12-16T16:43:59.112422Z  launch_token_issued            success  launch token issued for agent=an1-after-ok scope=[read:da...
evt-000040  2026-12-16T16:44:03.062819Z  launch_token_issued            success  launch token issued for agent=an1-orch/an1-sdk-s6b scope=...
evt-000044  2026-12-16T16:44:03.439569Z  launch_token_issued            success  launch token issued for agent=an1-orch/an1-sdk-s6c scope=...
evt-000048  2026-12-16T16:44:06.265356Z  launch_token_issued            success  launch token issued for agent=an1-long scope=[read:data:*...
Showing 9 of 9 events (offset=0, limit=100)
```

```
$ ./bin/awrit --json audit events --event-type launch_token_issued > "$AN1_WORK/issued.json"; echo "exit $?"
exit 0
```

```
$ jq -r '.events[] | .detail' "$AN1_WORK/issued.json"
launch token issued for agent=an1-at scope=[read:data:*] max_ttl=60 created_by=app:app-an1-short-73e477 app_id=app-an1-short-73e477
launch token issued for agent=an1-below scope=[read:data:*] max_ttl=30 created_by=app:app-an1-short-73e477 app_id=app-an1-short-73e477
launch token issued for agent=an1-default-short scope=[read:data:*] max_ttl=60 created_by=app:app-an1-short-73e477 app_id=app-an1-short-73e477
launch token issued for agent=an1-default-std scope=[read:data:*] max_ttl=300 created_by=app:app-an1-std-6f6c4d app_id=app-an1-std-6f6c4d
launch token issued for agent=an1-before scope=[read:data:*] max_ttl=900 created_by=app:app-an1-std-6f6c4d app_id=app-an1-std-6f6c4d
launch token issued for agent=an1-after-ok scope=[read:data:*] max_ttl=120 created_by=app:app-an1-std-6f6c4d app_id=app-an1-std-6f6c4d
launch token issued for agent=an1-orch/an1-sdk-s6b scope=[read:data:*] max_ttl=60 created_by=app:app-an1-short-73e477 app_id=app-an1-short-73e477
launch token issued for agent=an1-orch/an1-sdk-s6c scope=[read:data:*] max_ttl=300 created_by=app:app-an1-long-ba4c09 app_id=app-an1-long-ba4c09
launch token issued for agent=an1-long scope=[read:data:*] max_ttl=7200 created_by=app:app-an1-long-ba4c09 app_id=app-an1-long-ba4c09
```

### Verdict

PASS - Bare broker: exactly 6 refusals with app and reason as expected, no token or secret text; 9 accepted invitations including 60 and 300 from S3, none for refused requests.
