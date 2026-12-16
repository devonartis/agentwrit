# P06-S8 — A refused delegation by an app is in the audit log [ACCEPTANCE]

**Who:** The operator, with the command-line tool.

**What:** After story S1, where the app's attempt to delegate was refused, the operator reads the audit trail, filtered to refused permission events.

**Why:** An app trying to delegate means its secret has probably been stolen, or it is trying to escape its limit. If the attempt is not recorded against the app, the operator never finds out and never rotates the secret. If the record held the token itself, the audit trail would become a place to steal tokens from.

**How to run:** Source the environment file. Run `awrit audit events --event-type scope_violation --outcome denied`, save and show it, show the app's rows in full, and count how many lines hold the app token's text.

**Expected:** At least one `scope_violation` row, outcome `denied`, naming `app:<p06-app's id>` and saying only agents can delegate; no line holds the token's text (`0`).

## Test Output

### Container mode: the operator reads refused permission events
```
$ ./bin/awrit audit events --event-type scope_violation --outcome denied > "$P6_WORK/audit8.txt"; echo "awrit exit: $?"; cat "$P6_WORK/audit8.txt"; echo "--- app rows in full:"; ./bin/awrit --json audit events --event-type scope_violation --outcome denied | jq -c ".events[] | select(.agent_id | startswith(\"app:\")) | {id, agent_id, outcome, detail}"; echo "lines holding the app token text: $(p6_count_text "$P6_WORK/audit8.txt" app1)"
Showing 7 of 7 events (offset=0, limit=100)
awrit exit: 0
ID          TIMESTAMP                       EVENT TYPE       AGENT ID                                                                OUTCOME  DETAIL
evt-000011  2026-12-16T05:40:02.727173969Z  scope_violation  app:app-p06-app-747bb8                                                  denied   delegation refused | caller=app:app-p06-app-747bb8 | targ...
evt-000013  2026-12-16T05:40:09.34753068Z   scope_violation  admin                                                                   denied   delegation refused | caller=admin | target=spiffe://agent...
evt-000015  2026-12-16T05:40:09.607485264Z  scope_violation  app:app-p06-app-747bb8                                                  denied   delegation refused | caller=app:app-p06-app-747bb8 | targ...
evt-000041  2026-12-16T05:41:09.487027389Z  scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/a26ccbe8897fb85d  denied   scope_violation | required=admin:revoke:* | actual=read:d...
evt-000042  2026-12-16T05:41:09.514633347Z  scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/a26ccbe8897fb85d  denied   scope_violation | required=admin:audit:* | actual=read:da...
evt-000043  2026-12-16T05:41:09.536599972Z  scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/a26ccbe8897fb85d  denied   scope_violation | required=admin:launch-tokens:* | actual...
evt-000044  2026-12-16T05:41:09.555381514Z  scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/a26ccbe8897fb85d  denied   scope_violation | required=app:launch-tokens:* | actual=r...
--- app rows in full:
{"id":"evt-000011","agent_id":"app:app-p06-app-747bb8","outcome":"denied","detail":"delegation refused | caller=app:app-p06-app-747bb8 | target=spiffe://agentwrit.local/agent/p06-orch/p06-task-a1/81cc1366d8bb54b4 | only agents can delegate"}
{"id":"evt-000015","agent_id":"app:app-p06-app-747bb8","outcome":"denied","detail":"delegation refused | caller=app:app-p06-app-747bb8 | target=spiffe://agentwrit.local/agent/p06-orch/p06-task-a1/81cc1366d8bb54b4 | only agents can delegate"}
lines holding the app token text: 0
[command exit status: 0]
```

### Container mode, extra check for review fix F3: the S7 refusals say the caller kind was the reason
```
$ ./bin/awrit --json audit events --event-type scope_violation --outcome denied | jq -r ".events[] | select(.agent_id | contains(\"old7\")) | .detail" | sed -E "s/actual=[^|]*/actual=<the five permissions>/"
scope_violation | required=admin:revoke:* | actual=<the five permissions>| path=/v1/revoke | reason=caller_kind
scope_violation | required=admin:audit:* | actual=<the five permissions>| path=/v1/audit/events | reason=caller_kind
scope_violation | required=admin:launch-tokens:* | actual=<the five permissions>| path=/v1/admin/apps | reason=caller_kind
scope_violation | required=app:launch-tokens:* | actual=<the five permissions>| path=/v1/app/launch-tokens | reason=caller_kind
[command exit status: 0]
```

## Verdict (container mode)

PASS — awrit lists the refused delegations as scope_violation, outcome denied, naming app:app-p06-app-747bb8 (evt-000011 from S1, evt-000015 from S2) with detail 'delegation refused | caller=app:… | target=… | only agents can delegate', and the operator's own refused delegation (evt-000013). No line of the listing holds the app token's text (0). The four S7 refusals of the pre-upgrade agent token are also there, each marked reason=caller_kind (review fix F3), so the operator can see the permission was held and the caller kind was the reason.

### Bare-binary mode: the operator reads refused permission events
```
$ ./bin/awrit audit events --event-type scope_violation --outcome denied > "$P6_WORK/audit8.txt"; echo "awrit exit: $?"; cat "$P6_WORK/audit8.txt"; echo "--- app rows in full:"; ./bin/awrit --json audit events --event-type scope_violation --outcome denied | jq -c ".events[] | select(.agent_id | startswith(\"app:\")) | {id, agent_id, outcome, detail}"; echo "--- old7 rows: $(./bin/awrit --json audit events --event-type scope_violation --outcome denied | jq "[.events[] | select(.agent_id | contains(\"old7\")) | select(.detail | contains(\"reason=caller_kind\"))] | length") of them say reason=caller_kind"; echo "lines holding the app token text: $(p6_count_text "$P6_WORK/audit8.txt" app1)"
Showing 7 of 7 events (offset=0, limit=100)
awrit exit: 0
ID          TIMESTAMP                    EVENT TYPE       AGENT ID                                                                OUTCOME  DETAIL
evt-000009  2026-12-16T05:42:32.789506Z  scope_violation  app:app-p06-app-e02f26                                                  denied   delegation refused | caller=app:app-p06-app-e02f26 | targ...
evt-000011  2026-12-16T05:42:38.704217Z  scope_violation  admin                                                                   denied   delegation refused | caller=admin | target=spiffe://agent...
evt-000013  2026-12-16T05:42:38.913545Z  scope_violation  app:app-p06-app-e02f26                                                  denied   delegation refused | caller=app:app-p06-app-e02f26 | targ...
evt-000037  2026-12-16T05:43:27.1972Z    scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/939b51d717fcf561  denied   scope_violation | required=admin:revoke:* | actual=read:d...
evt-000038  2026-12-16T05:43:27.214839Z  scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/939b51d717fcf561  denied   scope_violation | required=admin:audit:* | actual=read:da...
evt-000039  2026-12-16T05:43:27.22942Z   scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/939b51d717fcf561  denied   scope_violation | required=admin:launch-tokens:* | actual...
evt-000040  2026-12-16T05:43:27.241045Z  scope_violation  spiffe://agentwrit.local/agent/p06-orch/p06-task-old7/939b51d717fcf561  denied   scope_violation | required=app:launch-tokens:* | actual=r...
--- app rows in full:
{"id":"evt-000009","agent_id":"app:app-p06-app-e02f26","outcome":"denied","detail":"delegation refused | caller=app:app-p06-app-e02f26 | target=spiffe://agentwrit.local/agent/p06-orch/p06-task-a1/e5bda0af6d48f0a6 | only agents can delegate"}
{"id":"evt-000013","agent_id":"app:app-p06-app-e02f26","outcome":"denied","detail":"delegation refused | caller=app:app-p06-app-e02f26 | target=spiffe://agentwrit.local/agent/p06-orch/p06-task-a1/e5bda0af6d48f0a6 | only agents can delegate"}
--- old7 rows: 4 of them say reason=caller_kind
lines holding the app token text: 0
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the refused delegations by app:app-p06-app-e02f26 (evt-000009, evt-000013) and by the operator (evt-000011) are listed as scope_violation, outcome denied, 'only agents can delegate'; the four S7 refusals all carry reason=caller_kind; no line holds the app token's text (0).
