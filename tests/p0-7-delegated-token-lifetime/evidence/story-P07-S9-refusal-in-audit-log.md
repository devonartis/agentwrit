# P07-S9 — A refused self-delegation is in the audit log [ACCEPTANCE]

**Who:** The operator, with the `awrit` command-line tool.

**What:** After S5, the operator reads the refused permission events in the audit trail.

**Why:** An agent trying to copy or stretch its own access is a warning sign. If the attempt is not recorded against the agent, the operator never learns about it. If the record held the token, the audit trail would become a place to steal tokens from.

**How to run:** Source the environment file. Run `awrit audit events --event-type scope_violation --outcome denied`, save and show it, show `a5`'s rows in full, and count lines holding `a5`'s token.

**Expected:** A `scope_violation` row, outcome `denied`, for `a5`'s agent id, saying it cannot delegate to itself or back along its chain; `0` lines hold the token.

## Test Output

### Container: the operator reads refused permission events
```
$ ./bin/awrit audit events --event-type scope_violation --outcome denied > "$P7_WORK/audit9.txt"; cat "$P7_WORK/audit9.txt"; ./bin/awrit --json audit events --event-type scope_violation --outcome denied > "$P7_WORK/audit9.json"; echo "--- entries for a5:"; jq -c --arg a "$(p7_agent_id a5)" ".events[] | select(.agent_id == \$a) | {id, agent_id, outcome, detail}" "$P7_WORK/audit9.json"; echo "--- lines holding a5 token: $(p7_count_text "$P7_WORK/audit9.txt" a5)"
Showing 2 of 2 events (offset=0, limit=100)
ID          TIMESTAMP                       EVENT TYPE       AGENT ID                                                              OUTCOME  DETAIL
evt-000044  2026-12-16T06:32:44.354471291Z  scope_violation  spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/d8329b53be5b65f6  denied   delegation refused | caller="spiffe://agentwrit.local/age...
evt-000052  2026-12-16T06:32:49.085868002Z  scope_violation  spiffe://agentwrit.local/agent/p07-orch/p07-task-b6/746eb880e26eda14  denied   delegation refused | caller="spiffe://agentwrit.local/age...
--- entries for a5:
{"id":"evt-000044","agent_id":"spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/d8329b53be5b65f6","outcome":"denied","detail":"delegation refused | caller=\"spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/d8329b53be5b65f6\" | target=\"spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/d8329b53be5b65f6\" | an agent cannot delegate to itself or back along its chain"}
--- lines holding a5 token: 0
[command exit status: 0]
```

## Verdict (container)

PASS — the operator sees a scope_violation entry, outcome denied, against a5's agent id, saying it cannot delegate to itself or back along its chain (and one for b6 from S6). No line holds a5's token.

### Bare binary: the operator reads refused permission events
```
$ ./bin/awrit audit events --event-type scope_violation --outcome denied > "$P7_WORK/audit9.txt"; cat "$P7_WORK/audit9.txt"; ./bin/awrit --json audit events --event-type scope_violation --outcome denied > "$P7_WORK/audit9.json"; echo "--- entries for a5:"; jq -c --arg a "$(p7_agent_id a5)" ".events[] | select(.agent_id == \$a) | {id, agent_id, outcome, detail}" "$P7_WORK/audit9.json"; echo "--- lines holding a5 token: $(p7_count_text "$P7_WORK/audit9.txt" a5)"
Showing 2 of 2 events (offset=0, limit=100)
ID          TIMESTAMP                    EVENT TYPE       AGENT ID                                                              OUTCOME  DETAIL
evt-000034  2026-12-16T06:36:27.484715Z  scope_violation  spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/331c2e2c120b79d4  denied   delegation refused | caller="spiffe://agentwrit.local/age...
evt-000042  2026-12-16T06:36:32.255689Z  scope_violation  spiffe://agentwrit.local/agent/p07-orch/p07-task-b6/cf729fe8cc6fbe10  denied   delegation refused | caller="spiffe://agentwrit.local/age...
--- entries for a5:
{"id":"evt-000034","agent_id":"spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/331c2e2c120b79d4","outcome":"denied","detail":"delegation refused | caller=\"spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/331c2e2c120b79d4\" | target=\"spiffe://agentwrit.local/agent/p07-orch/p07-task-a5/331c2e2c120b79d4\" | an agent cannot delegate to itself or back along its chain"}
--- lines holding a5 token: 0
[command exit status: 0]
```

## Verdict (bare binary)

PASS — a scope_violation entry, outcome denied, against a5's agent id with the self/chain detail; no line holds a5's token.
