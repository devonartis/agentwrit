# A8-S6 — The operator sees every reuse, which app it was, and no secret [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** The operator, reviewing the week's security events with the command-line tool.

**What:** The operator lists all "reused invitation" entries, reads which app each names and when the invitation was first used, finds the agent that legitimately used the S1 and S2 invitations, and checks that no invitation value was written anywhere in the log.

**Why:** An entry is only useful if it says whose invitation leaked, so the operator can contact that app's owner and look at the agent that used it first. And the log must not itself leak the invitations it reports on: anyone who can read the log would then hold them.

**How to run:** Source the environment file. With `awrit`, list the `launch_token_reused` entries, count them, show each entry's fields, list the `agent_registered` entries, then save the whole audit log as JSON and search it for every invitation value this run created (the list of values is kept in a private file outside the repo and never shown).

**Expected:** 11 `launch_token_reused` entries, all outcome `denied` (S1: 1, S2: 1, S4: 9). Every entry has empty agent, task and orchestrator ids and a detail "launch token reuse refused app_id=<the app from PC2> first_used_at=<time>"; the nine S4 entries share one `first_used_at`. For the S1 and S2 entries, an `agent_registered` entry exists (tasks `a8-task-s1a`, `a8-task-s2a`) in the same second as that entry's `first_used_at`. The search prints `0` with exit status 1: no invitation value anywhere in the log.

## Test Output — Container mode

### container: operator review
```
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied --limit 1000
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T12:55:59.987348629Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000016  2026-12-16T12:56:20.39613593Z   launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000026  2026-12-16T12:57:12.777323718Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000027  2026-12-16T12:57:12.779190301Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000028  2026-12-16T12:57:12.780281051Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000029  2026-12-16T12:57:12.781721718Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000030  2026-12-16T12:57:12.783636843Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000031  2026-12-16T12:57:12.784750801Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000032  2026-12-16T12:57:12.785784051Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000033  2026-12-16T12:57:12.786669676Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
evt-000034  2026-12-16T12:57:12.78858751Z   launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-314056 first...
Showing 11 of 11 events (offset=0, limit=1000)
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 11
[command exit status: 0]
$ jq -c ".events[] | {id, timestamp, outcome, agent_id, task_id, orch_id, detail}" "$A8_WORK/reused.json"
{"id":"evt-000009","timestamp":"2026-12-16T12:55:59.987348629Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:55:59Z"}
{"id":"evt-000016","timestamp":"2026-12-16T12:56:20.39613593Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:56:13Z"}
{"id":"evt-000026","timestamp":"2026-12-16T12:57:12.777323718Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000027","timestamp":"2026-12-16T12:57:12.779190301Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000028","timestamp":"2026-12-16T12:57:12.780281051Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000029","timestamp":"2026-12-16T12:57:12.781721718Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000030","timestamp":"2026-12-16T12:57:12.783636843Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000031","timestamp":"2026-12-16T12:57:12.784750801Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000032","timestamp":"2026-12-16T12:57:12.785784051Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000033","timestamp":"2026-12-16T12:57:12.786669676Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"id":"evt-000034","timestamp":"2026-12-16T12:57:12.78858751Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
[command exit status: 0]
$ ./bin/awrit audit events --event-type agent_registered
ID          TIMESTAMP                       EVENT TYPE        AGENT ID                                                                OUTCOME  DETAIL
evt-000007  2026-12-16T12:55:59.945501754Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/5c51e33254825f34     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000014  2026-12-16T12:56:13.319580927Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/09d075a6fe6e573d     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000024  2026-12-16T12:57:12.774749176Z  agent_registered  spiffe://agentwrit.local/agent/a8-race-orch/a8-race-2/77f106cab3e20945  success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000038  2026-12-16T12:57:25.758425002Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-sdk-task/855c8a465899f508     success  Agent registered with scope [read:data:customer-7291] app...
Showing 4 of 4 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, task_id, agent_id}" < <(./bin/awrit --json audit events --event-type agent_registered)
{"timestamp":"2026-12-16T12:55:59.945501754Z","task_id":"a8-task-s1a","agent_id":"spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/5c51e33254825f34"}
{"timestamp":"2026-12-16T12:56:13.319580927Z","task_id":"a8-task-s2a","agent_id":"spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/09d075a6fe6e573d"}
{"timestamp":"2026-12-16T12:57:12.774749176Z","task_id":"a8-race-2","agent_id":"spiffe://agentwrit.local/agent/a8-race-orch/a8-race-2/77f106cab3e20945"}
{"timestamp":"2026-12-16T12:57:25.758425002Z","task_id":"a8-sdk-task","agent_id":"spiffe://agentwrit.local/agent/a8-orch/a8-sdk-task/855c8a465899f508"}
[command exit status: 0]
$ ./bin/awrit --json audit events --limit 1000 > "$A8_WORK/all-events.json"
[command exit status: 0]
$ jq ".events | length" "$A8_WORK/all-events.json"
45
[command exit status: 0]
$ wc -l < "$A8_WORK/used-launch-tokens.txt"
       4
[command exit status: 0]
$ grep -c -F -f "$A8_WORK/used-launch-tokens.txt" "$A8_WORK/all-events.json"
0
[command exit status: 1]
```

### container verdict

PASS (Container) — The operator's tool lists 11 launch_token_reused entries, all denied (S1: evt-000009, S2: evt-000016, S4: evt-000026 to evt-000034). Every entry has empty agent, task and orchestrator ids and names app-a8-app-314056 with a first_used_at time; the nine S4 entries share first_used_at=2026-12-16T12:57:12Z, the same second the race winner a8-race-2 registered. The S1 entry's first_used_at 12:55:59 matches the agent_registered entry for a8-task-s1a (12:55:59.95), and the S2 entry's 12:56:13 matches a8-task-s2a (12:56:13.32), so the operator can tell which agent used each invitation legitimately. The whole log (45 entries) was searched for all 4 invitation values this run created: count 0, exit status 1. No invitation leaks into the log.

## Test Output — VPS mode

### vps: operator review
```
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied --limit 1000
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T12:58:16.221689Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000016  2026-12-16T12:58:34.198119Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000023  2026-12-16T12:58:46.860843Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000026  2026-12-16T12:58:46.862023Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000027  2026-12-16T12:58:46.862351Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000028  2026-12-16T12:58:46.862662Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000029  2026-12-16T12:58:46.862993Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000030  2026-12-16T12:58:46.863331Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000031  2026-12-16T12:58:46.863665Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000032  2026-12-16T12:58:46.864042Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
evt-000033  2026-12-16T12:58:46.864379Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-b092d7 first...
Showing 11 of 11 events (offset=0, limit=1000)
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 11
[command exit status: 0]
$ jq -c ".events[] | {id, timestamp, outcome, agent_id, task_id, orch_id, detail}" "$A8_WORK/reused.json"
{"id":"evt-000009","timestamp":"2026-12-16T12:58:16.221689Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:16Z"}
{"id":"evt-000016","timestamp":"2026-12-16T12:58:34.198119Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:27Z"}
{"id":"evt-000023","timestamp":"2026-12-16T12:58:46.860843Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000026","timestamp":"2026-12-16T12:58:46.862023Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000027","timestamp":"2026-12-16T12:58:46.862351Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000028","timestamp":"2026-12-16T12:58:46.862662Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000029","timestamp":"2026-12-16T12:58:46.862993Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000030","timestamp":"2026-12-16T12:58:46.863331Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000031","timestamp":"2026-12-16T12:58:46.863665Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000032","timestamp":"2026-12-16T12:58:46.864042Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"id":"evt-000033","timestamp":"2026-12-16T12:58:46.864379Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
[command exit status: 0]
$ ./bin/awrit audit events --event-type agent_registered
ID          TIMESTAMP                    EVENT TYPE        AGENT ID                                                                OUTCOME  DETAIL
evt-000007  2026-12-16T12:58:16.187486Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/566bc83d37ffca4d     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000014  2026-12-16T12:58:27.143226Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/62735d46130289dd     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000024  2026-12-16T12:58:46.861339Z  agent_registered  spiffe://agentwrit.local/agent/a8-race-orch/a8-race-7/0ae5efe2d21f4348  success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000037  2026-12-16T12:58:51.541958Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-sdk-task/fdc8edd017955c78     success  Agent registered with scope [read:data:customer-7291] app...
Showing 4 of 4 events (offset=0, limit=100)
[command exit status: 0]
$ jq -c ".events[] | {timestamp, task_id, agent_id}" < <(./bin/awrit --json audit events --event-type agent_registered)
{"timestamp":"2026-12-16T12:58:16.187486Z","task_id":"a8-task-s1a","agent_id":"spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/566bc83d37ffca4d"}
{"timestamp":"2026-12-16T12:58:27.143226Z","task_id":"a8-task-s2a","agent_id":"spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/62735d46130289dd"}
{"timestamp":"2026-12-16T12:58:46.861339Z","task_id":"a8-race-7","agent_id":"spiffe://agentwrit.local/agent/a8-race-orch/a8-race-7/0ae5efe2d21f4348"}
{"timestamp":"2026-12-16T12:58:51.541958Z","task_id":"a8-sdk-task","agent_id":"spiffe://agentwrit.local/agent/a8-orch/a8-sdk-task/fdc8edd017955c78"}
[command exit status: 0]
$ ./bin/awrit --json audit events --limit 1000 > "$A8_WORK/all-events.json"
[command exit status: 0]
$ jq ".events | length" "$A8_WORK/all-events.json"
44
[command exit status: 0]
$ wc -l < "$A8_WORK/used-launch-tokens.txt"
       8
[command exit status: 0]
$ grep -c -F -f "$A8_WORK/used-launch-tokens.txt" "$A8_WORK/all-events.json"
0
[command exit status: 1]
```

### vps verdict

PASS (VPS) — The operator's tool lists 11 launch_token_reused entries, all denied (S1: evt-000009, S2: evt-000016, S4: evt-000023 and evt-000026 to evt-000033). Every entry has empty agent, task and orchestrator ids and names app-a8-app-b092d7; the nine S4 entries share first_used_at=2026-12-16T12:58:46Z. The S1 entry's first_used_at 12:58:16 matches the agent_registered entry for a8-task-s1a (12:58:16.19), and the S2 entry's 12:58:27 matches a8-task-s2a (12:58:27.14). The whole log (44 entries) was searched for all 8 invitation values this run created in both modes (4 per mode; the Container ones are absent here by definition, the 4 VPS ones are the real check): count 0, exit status 1. No invitation leaks into the log.

Tester observation (not a failure, nothing the story checks): in this mode the first race loser's entry (evt-000023, 12:58:46.8608) was written about half a millisecond before the winner's agent_registered entry (evt-000024, 12:58:46.8613). The reuse entry's first_used_at still names the correct second, so the operator can still match them; but someone reading the log strictly in order would see the alarm before the registration it refers to.

---

# Run on f244dba

**Banner for the f244dba run (the story's expectation changed):**

**Who:** The operator, reviewing the week's security events with the command-line tool.

**What:** The operator lists the "reused invitation" entries, reads which app each names and when the invitation was first used, finds the agents that legitimately used the S1 and S2 invitations, and checks that no invitation value is written anywhere in the log. With f244dba each invitation gets at most one entry a minute, so S1, S2 and S4 give one entry each.

**Why:** An entry is only useful if it says whose invitation leaked, so the operator can contact that app's owner and look at the agent that used it first. And the log must not itself leak the invitations it reports on.

**How to run:** Source the environment file. With `awrit`, list and count the `launch_token_reused` entries, show each entry's fields, list the `agent_registered` entries, then save the whole log as JSON and search it for every invitation value this run created (kept in a private file outside the repo, never shown).

**Expected:** 3 `launch_token_reused` entries, all `denied` (S1, S2, S4: one each). Each has empty agent, task and orchestrator ids and a detail "launch token reuse refused app_id=<the app from PC2> first_used_at=<time> suppressed=0". The S1 and S2 entries' `first_used_at` is the same second as the `agent_registered` entry for `a8-task-s1a` and `a8-task-s2a`. The search prints `0` with exit status 1.

## Test Output — Container mode (f244dba)

### container (f244dba): operator review
```
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied --limit 1000
ID          TIMESTAMP                       EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T13:09:47.592439929Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-7bd65c first...
evt-000016  2026-12-16T13:09:59.20494717Z   launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-7bd65c first...
evt-000025  2026-12-16T13:10:19.95241193Z   launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-7bd65c first...
Showing 3 of 3 events (offset=0, limit=1000)
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
$ jq -c ".events[] | {id, timestamp, outcome, agent_id, task_id, orch_id, detail}" "$A8_WORK/reused.json"
{"id":"evt-000009","timestamp":"2026-12-16T13:09:47.592439929Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:47Z suppressed=0"}
{"id":"evt-000016","timestamp":"2026-12-16T13:09:59.20494717Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:52Z suppressed=0"}
{"id":"evt-000025","timestamp":"2026-12-16T13:10:19.95241193Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:10:19Z suppressed=0"}
[command exit status: 0]
$ ./bin/awrit audit events --event-type agent_registered
ID          TIMESTAMP                       EVENT TYPE        AGENT ID                                                                OUTCOME  DETAIL
evt-000007  2026-12-16T13:09:47.547490095Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/c28d96b638bec4f8     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000014  2026-12-16T13:09:52.149739208Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/d901c75c64262273     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000023  2026-12-16T13:10:19.949195096Z  agent_registered  spiffe://agentwrit.local/agent/a8-race-orch/a8-race-9/26cea1e2e78fbc89  success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000029  2026-12-16T13:10:42.081297676Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-sdk-task/e6e040c758ad8867     success  Agent registered with scope [read:data:customer-7291] app...
Showing 4 of 4 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type agent_registered > "$A8_WORK/registered.json"; jq -c ".events[] | {timestamp, task_id}" "$A8_WORK/registered.json"
{"timestamp":"2026-12-16T13:09:47.547490095Z","task_id":"a8-task-s1a"}
{"timestamp":"2026-12-16T13:09:52.149739208Z","task_id":"a8-task-s2a"}
{"timestamp":"2026-12-16T13:10:19.949195096Z","task_id":"a8-race-9"}
{"timestamp":"2026-12-16T13:10:42.081297676Z","task_id":"a8-sdk-task"}
[command exit status: 0]
$ ./bin/awrit --json audit events --limit 1000 > "$A8_WORK/all-events.json"
[command exit status: 0]
$ jq ".events | length" "$A8_WORK/all-events.json"
36
[command exit status: 0]
$ wc -l < "$A8_WORK/used-launch-tokens.txt"
      12
[command exit status: 0]
$ grep -c -F -f "$A8_WORK/used-launch-tokens.txt" "$A8_WORK/all-events.json"
0
[command exit status: 1]
```

### container (f244dba) verdict

PASS (Container, f244dba) — 3 launch_token_reused entries, all denied (S1 evt-000009, S2 evt-000016, S4 evt-000025), each with empty agent, task and orchestrator ids and detail "launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=<time> suppressed=0". S1's first_used_at 13:09:47 matches a8-task-s1a's registration (13:09:47.55); S2's 13:09:52 matches a8-task-s2a (13:09:52.15). The whole log (36 entries) was searched for the 12 invitation values in the private list (4 from each earlier mode plus this run's 4; only this run's can be in this log): count 0, exit status 1. In this mode the S4 reuse entry (13:10:19.952) came after the winner's registration (13:10:19.949).

## Test Output — VPS mode (f244dba)

### vps (f244dba): operator review
```
$ ./bin/awrit audit events --event-type launch_token_reused --outcome denied --limit 1000
ID          TIMESTAMP                    EVENT TYPE           AGENT ID  OUTCOME  DETAIL
evt-000009  2026-12-16T13:12:25.678788Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-8da63f first...
evt-000016  2026-12-16T13:12:36.935917Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-8da63f first...
evt-000025  2026-12-16T13:12:49.053341Z  launch_token_reused            denied   launch token reuse refused app_id=app-a8-app-8da63f first...
Showing 3 of 3 events (offset=0, limit=1000)
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
$ jq -c ".events[] | {id, timestamp, outcome, agent_id, task_id, orch_id, detail}" "$A8_WORK/reused.json"
{"id":"evt-000009","timestamp":"2026-12-16T13:12:25.678788Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:25Z suppressed=0"}
{"id":"evt-000016","timestamp":"2026-12-16T13:12:36.935917Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:29Z suppressed=0"}
{"id":"evt-000025","timestamp":"2026-12-16T13:12:49.053341Z","outcome":"denied","agent_id":null,"task_id":null,"orch_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:49Z suppressed=0"}
[command exit status: 0]
$ ./bin/awrit audit events --event-type agent_registered
ID          TIMESTAMP                    EVENT TYPE        AGENT ID                                                                OUTCOME  DETAIL
evt-000007  2026-12-16T13:12:25.640368Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s1a/7c4d5f9c4da71cdb     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000014  2026-12-16T13:12:29.863463Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-task-s2a/31cc3e27f17143b4     success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000023  2026-12-16T13:12:49.0519Z    agent_registered  spiffe://agentwrit.local/agent/a8-race-orch/a8-race-1/b1b4bb6ca4ae4602  success  Agent registered with scope [read:data:*] app_id=app-a8-a...
evt-000029  2026-12-16T13:12:53.519499Z  agent_registered  spiffe://agentwrit.local/agent/a8-orch/a8-sdk-task/72617881de28d45e     success  Agent registered with scope [read:data:customer-7291] app...
Showing 4 of 4 events (offset=0, limit=100)
[command exit status: 0]
$ ./bin/awrit --json audit events --event-type agent_registered > "$A8_WORK/registered.json"; jq -c ".events[] | {timestamp, task_id}" "$A8_WORK/registered.json"
{"timestamp":"2026-12-16T13:12:25.640368Z","task_id":"a8-task-s1a"}
{"timestamp":"2026-12-16T13:12:29.863463Z","task_id":"a8-task-s2a"}
{"timestamp":"2026-12-16T13:12:49.0519Z","task_id":"a8-race-1"}
{"timestamp":"2026-12-16T13:12:53.519499Z","task_id":"a8-sdk-task"}
[command exit status: 0]
$ ./bin/awrit --json audit events --limit 1000 > "$A8_WORK/all-events.json"
[command exit status: 0]
$ jq ".events | length" "$A8_WORK/all-events.json"
36
[command exit status: 0]
$ wc -l < "$A8_WORK/used-launch-tokens.txt"
      17
[command exit status: 0]
$ grep -c -F -f "$A8_WORK/used-launch-tokens.txt" "$A8_WORK/all-events.json"
0
[command exit status: 1]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — 3 launch_token_reused entries, all denied (S1 evt-000009, S2 evt-000016, S4 evt-000025), each with empty agent, task and orchestrator ids and detail "launch token reuse refused app_id=app-a8-app-8da63f first_used_at=<time> suppressed=0". S1's first_used_at 13:12:25 matches a8-task-s1a (13:12:25.64); S2's 13:12:29 matches a8-task-s2a (13:12:29.86). The whole log (36 entries) was searched for the 17 invitation values in the private list (this run's 4 among them): count 0, exit status 1. The S4 entry (13:12:49.053) came after the winner's registration (13:12:49.052) in this mode.
