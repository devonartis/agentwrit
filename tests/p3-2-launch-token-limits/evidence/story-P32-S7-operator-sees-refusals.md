# P32-S7 — The operator can see every refused invitation [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The operator, reviewing the week's activity with the command-line tool.

**What:** The operator reads the audit trail for refused invitations, after S1 to S6 ran in this mode.

**Why:** An app repeatedly asking for year-long or reusable invitations is a sign of a bug or a compromise. If the refusals leave no trace, the operator cannot spot it.

**How to run:** Source the environment file. Run `awrit audit events --event-type launch_token_denied --outcome denied` (the story's command). The table cuts long details short, so the same query is also shown with `--json` (the tool's own full-output switch) to read each entry's app and reason, and the entries are counted.

**Expected:** One `launch_token_denied` entry with outcome `denied` for each refused request in S1 (2), S2 (4), S3 (1) and S6 step 4 (2): 9 in this mode. Each names the app (`app:<id>`) and the reason (the same text as the refusal). No token or secret text in any entry.

## Test Output — container mode

### container: the story's command
```
$ ./bin/awrit audit events --event-type launch_token_denied --outcome denied
ID          TIMESTAMP                       EVENT TYPE           AGENT ID                OUTCOME  DETAIL
evt-000005  2026-12-16T12:34:51.258089541Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-year by=app:app-p32-app...
evt-000006  2026-12-16T12:34:51.279382791Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-year by=app:app-p32-app...
evt-000008  2026-12-16T12:35:02.990969714Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000009  2026-12-16T12:35:03.011940672Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000010  2026-12-16T12:35:03.031351255Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000011  2026-12-16T12:35:03.049729339Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000013  2026-12-16T12:35:12.39087726Z   launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-reuse by=app:app-p32-ap...
evt-000026  2026-12-16T12:36:02.223187297Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-plain by=app:app-p32-ap...
evt-000027  2026-12-16T12:36:02.226148338Z  launch_token_denied  app:app-p32-app-0c2b8e  denied   launch token denied for agent=p32-plain by=app:app-p32-ap...
Showing 9 of 9 events (offset=0, limit=100)
[command exit status: 0]
```

### container: same query, full JSON (to read each entry's app and reason) and a count
```
$ ./bin/awrit --json audit events --event-type launch_token_denied --outcome denied | jq -c '.events[] | {id, event_type, outcome, agent_id, detail}'
{"id":"evt-000005","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-year by=app:app-p32-app-0c2b8e reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000006","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-year by=app:app-p32-app-0c2b8e reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000008","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-0c2b8e reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000009","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-0c2b8e reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000010","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-0c2b8e reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000011","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-0c2b8e reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000013","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-reuse by=app:app-p32-app-0c2b8e reason=launch tokens are single use; single_use:false is not allowed"}
{"id":"evt-000026","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-plain by=app:app-p32-app-0c2b8e reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000027","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-0c2b8e","detail":"launch token denied for agent=p32-plain by=app:app-p32-app-0c2b8e reason=launch tokens are single use; single_use:false is not allowed"}
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type launch_token_denied --outcome denied | jq '.events | length'
9
[command exit status: 0]
```

### container verdict

PASS (Container) — Exactly 9 launch_token_denied entries, all outcome denied: 2 for p32-year (S1), 4 for p32-edge (S2), 1 for p32-reuse (S3), 2 for p32-plain (S6). Each names the app (app:app-p32-app-0c2b8e) and the reason, word for word the refusal text the app received. No token or secret text in any entry.

## Test Output — vps mode

### vps: the story's command
```
$ ./bin/awrit audit events --event-type launch_token_denied --outcome denied
ID          TIMESTAMP                    EVENT TYPE           AGENT ID                OUTCOME  DETAIL
evt-000005  2026-12-16T12:37:38.896439Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-year by=app:app-p32-app...
evt-000006  2026-12-16T12:37:38.918003Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-year by=app:app-p32-app...
evt-000008  2026-12-16T12:37:42.345683Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000009  2026-12-16T12:37:42.361847Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000010  2026-12-16T12:37:42.378142Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000011  2026-12-16T12:37:42.393272Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-edge by=app:app-p32-app...
evt-000013  2026-12-16T12:37:45.568997Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-reuse by=app:app-p32-ap...
evt-000026  2026-12-16T12:38:04.891755Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-plain by=app:app-p32-ap...
evt-000027  2026-12-16T12:38:04.892769Z  launch_token_denied  app:app-p32-app-24de47  denied   launch token denied for agent=p32-plain by=app:app-p32-ap...
Showing 9 of 9 events (offset=0, limit=100)
[command exit status: 0]
```

### vps: same query, full JSON (to read each entry's app and reason) and a count
```
$ ./bin/awrit --json audit events --event-type launch_token_denied --outcome denied | jq -c '.events[] | {id, event_type, outcome, agent_id, detail}'
{"id":"evt-000005","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-year by=app:app-p32-app-24de47 reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000006","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-year by=app:app-p32-app-24de47 reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000008","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-24de47 reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000009","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-24de47 reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000010","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-24de47 reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000011","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-edge by=app:app-p32-app-24de47 reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000013","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-reuse by=app:app-p32-app-24de47 reason=launch tokens are single use; single_use:false is not allowed"}
{"id":"evt-000026","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-plain by=app:app-p32-app-24de47 reason=ttl must be between 1 and 30 seconds"}
{"id":"evt-000027","event_type":"launch_token_denied","outcome":"denied","agent_id":"app:app-p32-app-24de47","detail":"launch token denied for agent=p32-plain by=app:app-p32-app-24de47 reason=launch tokens are single use; single_use:false is not allowed"}
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type launch_token_denied --outcome denied | jq '.events | length'
9
[command exit status: 0]
```

### vps verdict

PASS (VPS) — Same on the bare binary: exactly 9 launch_token_denied entries, outcome denied (p32-year 2, p32-edge 4, p32-reuse 1, p32-plain 2), each naming app:app-p32-app-24de47 and the refusal text word for word; no token or secret text.
