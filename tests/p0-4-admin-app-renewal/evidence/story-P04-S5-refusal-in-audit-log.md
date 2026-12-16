# P04-S5 — The refused renewal is in the audit log with its owner [ACCEPTANCE]

**Who:** The operator, using the `awrit` command-line tool.

**What:** An app token's renewal is refused. The operator then reads the audit trail, filtered to refused renewals, to see who tried.

**Why:** Nobody legitimate renews an app or operator token any more, so a refused renewal of one means that token has probably leaked. If the attempt is not recorded with the owner's name, the operator never learns about the leak. If the record contained the token itself, the audit trail would become a place to steal tokens from.

**How to run:** Source the environment file. Have the app sign in and ask to renew its token (refused). Run `awrit audit events --event-type token_renewal_failed --outcome denied` and save the output, show it, then count how many lines of it contain the token's text.

**Expected:** At least one `token_renewal_failed` row, outcome `denied`, naming `app:<the app id>` and saying only agent tokens can be renewed. The count of lines holding the token is `0`.

## Test Output

### Bare-binary mode: app renewal refused, operator reads refused renewals
```
$ p4_app_token p04 app5; p4_renew app5 | head -1; ./bin/awrit audit events --event-type token_renewal_failed --outcome denied > "$P4_WORK/audit5.txt"; echo "awrit exit: $?"; cat "$P4_WORK/audit5.txt"; echo "lines holding the app token text: $(p4_count_text "$P4_WORK/audit5.txt" app5)"
POST /v1/app/auth -> HTTP 200 (app token saved as app5, expires_in=1800, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
POST /v1/token/renew -> HTTP 403
Showing 8 of 8 events (offset=0, limit=100)
awrit exit: 0
ID          TIMESTAMP                    EVENT TYPE            AGENT ID                OUTCOME  DETAIL
evt-000005  2026-12-16T04:55:39.185763Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000007  2026-12-16T04:55:39.398118Z  token_renewal_failed  app:app-p04-app-66b763  denied   token renewal refused for owner=app:app-p04-app-66b763: o...
evt-000010  2026-12-16T04:55:52.107228Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000011  2026-12-16T04:55:57.162527Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000012  2026-12-16T04:56:02.238487Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000013  2026-12-16T04:56:07.311925Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000021  2026-12-16T04:56:31.717012Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000023  2026-12-16T04:56:39.522064Z  token_renewal_failed  app:app-p04-app-66b763  denied   token renewal refused for owner=app:app-p04-app-66b763: o...
lines holding the app token text: 0
[command exit status: 0]
```

### Bare-binary mode: the app's refused-renewal entries in full (awrit --json)
```
$ ./bin/awrit --json audit events --event-type token_renewal_failed --outcome denied | jq -c ".events[] | select(.agent_id | startswith(\"app:\")) | {id, event_type, agent_id, outcome, detail}"
{"id":"evt-000007","event_type":"token_renewal_failed","agent_id":"app:app-p04-app-66b763","outcome":"denied","detail":"token renewal refused for owner=app:app-p04-app-66b763: only agent tokens can be renewed"}
{"id":"evt-000023","event_type":"token_renewal_failed","agent_id":"app:app-p04-app-66b763","outcome":"denied","detail":"token renewal refused for owner=app:app-p04-app-66b763: only agent tokens can be renewed"}
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — awrit listed every refused renewal of this run as token_renewal_failed, outcome denied: the app's two (S1 and this story, evt-000007 and evt-000023, owner app:app-p04-app-66b763, detail 'token renewal refused for owner=app:app-p04-app-66b763: only agent tokens can be renewed') and the operator's six (S1, the thief loop in S3, the seed token in S4). No line of the listing holds the app token's text (count 0).

### Container mode: app renewal refused, operator reads refused renewals
```
$ p4_app_token p04 app5; p4_renew app5 | head -1; ./bin/awrit audit events --event-type token_renewal_failed --outcome denied > "$P4_WORK/audit5.txt"; echo "awrit exit: $?"; cat "$P4_WORK/audit5.txt"; echo "lines holding the app token text: $(p4_count_text "$P4_WORK/audit5.txt" app5)"; echo "--- app rows in full:"; ./bin/awrit --json audit events --event-type token_renewal_failed --outcome denied | jq -c ".events[] | select(.agent_id | startswith(\"app:\")) | {id, agent_id, outcome, detail}"
POST /v1/app/auth -> HTTP 200 (app token saved as app5, expires_in=1800, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
POST /v1/token/renew -> HTTP 403
Showing 7 of 7 events (offset=0, limit=100)
awrit exit: 0
ID          TIMESTAMP                       EVENT TYPE            AGENT ID                OUTCOME  DETAIL
evt-000005  2026-12-16T05:04:08.928157882Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000007  2026-12-16T05:04:09.186755715Z  token_renewal_failed  app:app-p04-app-96a9ed  denied   token renewal refused for owner=app:app-p04-app-96a9ed: o...
evt-000010  2026-12-16T05:04:21.794309388Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000011  2026-12-16T05:04:26.862607084Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000012  2026-12-16T05:04:31.936859128Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000022  2026-12-16T05:05:00.153867503Z  token_renewal_failed  admin                   denied   token renewal refused for owner=admin: only agent tokens ...
evt-000024  2026-12-16T05:05:08.559756632Z  token_renewal_failed  app:app-p04-app-96a9ed  denied   token renewal refused for owner=app:app-p04-app-96a9ed: o...
lines holding the app token text: 0
--- app rows in full:
{"id":"evt-000007","agent_id":"app:app-p04-app-96a9ed","outcome":"denied","detail":"token renewal refused for owner=app:app-p04-app-96a9ed: only agent tokens can be renewed"}
{"id":"evt-000024","agent_id":"app:app-p04-app-96a9ed","outcome":"denied","detail":"token renewal refused for owner=app:app-p04-app-96a9ed: only agent tokens can be renewed"}
[command exit status: 0]
```

## Verdict (container mode)

PASS — awrit listed all seven refusals of the container run as token_renewal_failed, outcome denied (operator: S1, three live attempts in S3, S4; app: S1 and this story). The app's entries name app:app-p04-app-96a9ed and read 'only agent tokens can be renewed'. No line holds the token text (0). The entries survived the two container restarts in S3 and S4.
