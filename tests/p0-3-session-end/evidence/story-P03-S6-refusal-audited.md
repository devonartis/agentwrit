# P03-S6 — A refused renewal is recorded against the agent [ACCEPTANCE] (AC-10)

**Mode:** both (Container section first, VPS section second) · **Needs:** P03-S1 to P03-S3 in this mode

**Who:** The operator, reviewing what happened, with the `awrit` command-line tool.

**What:** The operator reads the audit trail for refused renewals of agent a2 (from P03-S2/S3), shows the full detail of those entries, then lists a2's successful renewals.

**Why:** An agent that keeps hitting the session end is either a long task that needs a new invitation or a stolen token being kept alive. If the refusals leave no trace, the operator cannot tell the two apart, or even see that it is happening.

**How to run:** Source the environment file. `awrit audit events` filtered to `token_renewal_failed`, outcome `denied`, agent a2; the same in JSON form saved to a work file, with `jq` showing each entry's type, outcome and full detail; then `awrit audit events` filtered to `token_renewed` for a2.

**Expected:** At least one `token_renewal_failed` entry, outcome `denied`, for a2 (the 403 of P03-S3; the 401 after the end may also appear). The 403 entry's full detail contains "session limit reached". a2's two successful renewals are listed, each detail with `sid=` and a2's session id. No token or secret text in any entry.

## Test Output — Container mode

### container: operator reads a2's refused and successful renewals
```
$ ./bin/awrit audit events --event-type token_renewal_failed --outcome denied --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                       EVENT TYPE            AGENT ID                                                              OUTCOME  DETAIL
evt-000021  2026-12-16T13:51:44.321376885Z  token_renewal_failed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c  denied   token renewal failed for agent=spiffe://agentwrit.local/a...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a2)" > "$P03_WORK/s6.json"
[command exit status: 0]
$ jq -r ".events[] | [.event_type, .outcome, .detail] | @tsv" "$P03_WORK/s6.json"
token_renewal_failed	denied	token renewal failed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c: session limit reached
[command exit status: 0]
$ ./bin/awrit audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                       EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000019  2026-12-16T13:50:49.034351929Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
evt-000020  2026-12-16T13:51:38.127253715Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 2 of 2 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)" | jq -r ".events[] | [.event_type, .outcome, .detail] | @tsv"
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c new_jti=355a2845aa29244eb75a5171f3cc447f sid=2363bac2272500693b3c239adb799af7
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/dd58ab0950432f4c new_jti=2b04d049b282f6ec730cd6ae52e3a0e1 sid=2363bac2272500693b3c239adb799af7
[command exit status: 0]
```

### container verdict

PASS (Container) — The operator sees one `token_renewal_failed` entry, outcome `denied`, against agent a2 (evt-000021, 13:51:44, the moment of P03-S3's HTTP 403); its full detail ends "session limit reached". The 401 after the end (P03-S3 step 5) is not listed against a2, which the story allows (that token could no longer be verified, so it names no agent). a2's two successful renewals are listed (evt-000019, evt-000020), each detail carrying `sid=2363bac2…`, the session id a2 had in P03-S2. The entries hold an agent id, a token id (`new_jti`, an identifier, not a usable token) and the session id; no token or secret text. Tester note: the last command is an extra view of the `token_renewed` details, because the `awrit` table cuts the detail column short.


## Test Output — VPS mode

### vps: operator reads a2's refused and successful renewals
```
$ ./bin/awrit audit events --event-type token_renewal_failed --outcome denied --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                    EVENT TYPE            AGENT ID                                                              OUTCOME  DETAIL
evt-000021  2026-12-16T14:05:01.423777Z  token_renewal_failed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8  denied   token renewal failed for agent=spiffe://agentwrit.local/a...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a2)" > "$P03_WORK/s6.json"
[command exit status: 0]
$ jq -r ".events[] | [.event_type, .outcome, .detail] | @tsv" "$P03_WORK/s6.json"
token_renewal_failed	denied	token renewal failed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8: session limit reached
[command exit status: 0]
$ ./bin/awrit audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                    EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000019  2026-12-16T14:04:05.375458Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
evt-000020  2026-12-16T14:04:55.449488Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 2 of 2 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)" | jq -r ".events[] | [.event_type, .outcome, .detail] | @tsv"
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8 new_jti=0507e4d73c5fe7fa8feba589d92b1046 sid=0d41fcac8b31c31cfb10e3670d3646a5
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/cc5968fb8deb8fe8 new_jti=ff77b6ecf9252533123518d51bf0bd82 sid=0d41fcac8b31c31cfb10e3670d3646a5
[command exit status: 0]
```

### vps verdict

PASS (VPS) — One `token_renewal_failed` entry, outcome `denied`, for a2 (evt-000021, 14:05:01, P03-S3's 403), full detail ending "session limit reached". As in Container mode, the 401 after the end is not listed against a2 (allowed by the story). Two `token_renewed` entries for a2, each with `sid=0d41fcac…`, a2's session id from P03-S2. No token or secret text.


## Re-run on 87d2735 — vps mode

### vps (87d2735): operator reads a2's refused and successful renewals (last command: a2's session id, tester extra)
```
$ ./bin/awrit audit events --event-type token_renewal_failed --outcome denied --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                    EVENT TYPE            AGENT ID                                                              OUTCOME  DETAIL
evt-000021  2026-12-16T14:24:50.522968Z  token_renewal_failed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577  denied   token renewal failed for agent=spiffe://agentwrit.local/a...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a2)" > "$P03_WORK/s6.json"
[command exit status: 0]
$ jq -r '.events[] | [.event_type, .outcome, .detail] | @tsv' "$P03_WORK/s6.json"
token_renewal_failed	denied	token renewal failed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577: session limit reached sid=74e85838f1d9b59d97f5b1970ed21c06
[command exit status: 0]
$ ./bin/awrit audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                    EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000019  2026-12-16T14:23:55.951154Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
evt-000020  2026-12-16T14:24:46.041198Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 2 of 2 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)" | jq -r '.events[] | [.event_type, .outcome, .detail] | @tsv'
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577 new_jti=712dad6acf7d4d039703bc131ad208df sid=74e85838f1d9b59d97f5b1970ed21c06
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/43c74838cf8ae577 new_jti=63ee659222e31ec88839d6e670c41c0f sid=74e85838f1d9b59d97f5b1970ed21c06
[command exit status: 0]
$ p03_claims a2
  sid=74e85838f1d9b59d97f5b1970ed21c06 | iat=reg+101s | exp=reg+120s | session_exp=reg+120s | lifetime=19s | exp<=session_exp: true
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — One `token_renewal_failed` entry, outcome `denied`, for a2 (evt-000021, P03-S3's 403). Its full detail reads "session limit reached sid=74e85838…", and that sid is a2's own session id (last command; tester extra for this run). The 401 after the end is not listed against a2, which the story allows. a2's two successful renewals are listed, each with the same `sid`. No token or secret text.

## Re-run on 87d2735 — container mode

### container (87d2735): operator reads a2's refused and successful renewals (last command: a2's session id, tester extra)
```
$ ./bin/awrit audit events --event-type token_renewal_failed --outcome denied --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                       EVENT TYPE            AGENT ID                                                              OUTCOME  DETAIL
evt-000021  2026-12-16T14:34:50.675875721Z  token_renewal_failed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1  denied   token renewal failed for agent=spiffe://agentwrit.local/a...
Showing 1 of 1 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a2)" > "$P03_WORK/s6.json"
[command exit status: 0]
$ jq -r '.events[] | [.event_type, .outcome, .detail] | @tsv' "$P03_WORK/s6.json"
token_renewal_failed	denied	token renewal failed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1: session limit reached sid=3c8240b903395e652af3a9fb5e05bc01
[command exit status: 0]
$ ./bin/awrit audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)"
ID          TIMESTAMP                       EVENT TYPE     AGENT ID                                                              OUTCOME  DETAIL
evt-000019  2026-12-16T14:33:56.855738752Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
evt-000020  2026-12-16T14:34:46.950176261Z  token_renewed  spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1  success  token renewed for agent=spiffe://agentwrit.local/agent/p0...
Showing 2 of 2 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)" | jq -r '.events[] | [.event_type, .outcome, .detail] | @tsv'
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1 new_jti=05ded6e36c5c219a5ff98e7453c5cd0e sid=3c8240b903395e652af3a9fb5e05bc01
token_renewed	success	token renewed for agent=spiffe://agentwrit.local/agent/p03-orch/p03-task-a2/b373665b98cbe4b1 new_jti=263cb5027a5b667463d179b111ed171b sid=3c8240b903395e652af3a9fb5e05bc01
[command exit status: 0]
$ p03_claims a2
  sid=3c8240b903395e652af3a9fb5e05bc01 | iat=reg+100s | exp=reg+120s | session_exp=reg+120s | lifetime=20s | exp<=session_exp: true
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — One `token_renewal_failed` entry, outcome `denied`, for a2 (evt-000021, P03-S3's 403). Its full detail reads "session limit reached sid=3c8240b9…", and that sid is a2's own session id (last command; tester extra). The 401 after the end is not listed against a2, which the story allows. a2's two successful renewals are listed, each with the same `sid`. No token or secret text.
