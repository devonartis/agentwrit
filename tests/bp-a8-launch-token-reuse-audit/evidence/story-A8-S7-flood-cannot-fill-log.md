# A8-S7 — One copied invitation sent over and over cannot fill the log [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second). New story, first run on commit f244dba.

**Who:** Someone holding a copy of a used invitation, sending it as fast as they can. The operator then reads the log.

**What:** The app makes an invitation and an agent uses it. Then the same invitation is sent 50 times in a row. A minute later it is sent once more. The broker refuses every attempt as before, but writes at most one entry per invitation per minute, and the next entry says how many attempts it skipped.

**Why:** A used invitation stays known to the broker until it restarts. If every attempt wrote an entry, one copy could add thousands of entries a second, fill the disk and bury real events. The operator must still see that the invitation is being tried, and roughly how often.

**How to run:** Source the environment file. The app signs in and makes an invitation (curl); we emulate an agent using it (curl, through `a8_register_agent`). Then `a8_reuse_burst 50` sends the same registration 50 times in one curl call and prints how many answers had each status. The operator counts entries with `awrit`. After a 61-second wait, one more attempt, another count, and the last two entries are shown.

**Expected:** The agent joins (HTTP 200). The burst gives "50 x HTTP 401". The count is 4 (one more than after S6). After the wait, "1 x HTTP 401" and a count of 5. The last two entries name the app from PC2 with the same `first_used_at`: the first says `suppressed=0`, the second, about 61 seconds later, says `suppressed=49` (the 50 attempts less the one that was written).

# Run on f244dba

## Test Output — Container mode (f244dba)

### container (f244dba): one invitation used, then sent 50 times, then once more a minute later
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-flood","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:11:09Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:11:39Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s7
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:11:09Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s7/b4f7f36ea9249186",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_reuse_burst 50
50 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 4
[command exit status: 0]
$ sleep 61
[command exit status: 0]
$ a8_reuse_burst 1
1 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 5
[command exit status: 0]
$ jq -c ".events[-2:][] | {id, timestamp, outcome, detail}" "$A8_WORK/reused.json"
{"id":"evt-000041","timestamp":"2026-12-16T13:11:09.670589675Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:11:09Z suppressed=0"}
{"id":"evt-000043","timestamp":"2026-12-16T13:12:10.938067967Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:11:09Z suppressed=49"}
[command exit status: 0]
```

### container (f244dba) verdict

PASS (Container, f244dba) — The agent joined with the invitation (HTTP 200). Sending it 50 more times gave 50 x HTTP 401 and only one new entry (count 3 to 4). After 61 seconds, one more attempt (1 x HTTP 401) added one entry (count 5). The two entries (evt-000041 at 13:11:09, evt-000043 at 13:12:10, about 61 seconds apart) both name app-a8-app-7bd65c with first_used_at=2026-12-16T13:11:09Z; the first says suppressed=0, the second suppressed=49. The log grew by 2 entries for 51 attempts, and the operator can still see the invitation was tried about 50 times.

## Test Output — VPS mode (f244dba)

### vps (f244dba): one invitation used, then sent 50 times, then once more a minute later
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-flood","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:13:02Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:13:32Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s7
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:13:02Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s7/d359b5286e057ba2",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ a8_reuse_burst 50
50 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 4
[command exit status: 0]
$ sleep 61
[command exit status: 0]
$ a8_reuse_burst 1
1 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 5
[command exit status: 0]
$ jq -c ".events[-2:][] | {id, timestamp, outcome, detail}" "$A8_WORK/reused.json"
{"id":"evt-000041","timestamp":"2026-12-16T13:13:02.824466Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:13:02Z suppressed=0"}
{"id":"evt-000043","timestamp":"2026-12-16T13:14:04.068825Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:13:02Z suppressed=49"}
[command exit status: 0]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — The agent joined (HTTP 200). 50 more attempts gave 50 x HTTP 401 and one new entry (count 3 to 4). After 61 seconds one more attempt (1 x HTTP 401) gave one more entry (count 5). The two entries (evt-000041 at 13:13:02, evt-000043 at 13:14:04) name app-a8-app-8da63f with first_used_at=2026-12-16T13:13:02Z; suppressed=0, then suppressed=49.

---

# Run on c897d4f

**Banner for the c897d4f run (the story gained two steps):**

**Who:** Someone holding a copy of a used invitation, sending it as fast as they can. The operator reads the log; the developer reads the broker's public metrics page with curl.

**What:** As before, an invitation is used, then sent 50 times in a row, then once more a minute later. New in c897d4f: the broker also keeps a running count of every such attempt, written or not, on its metrics page (`agentwrit_launch_token_reuse_attempts_total`). The developer reads that count before the 50 attempts and after the last one.

**Why:** The audit log now writes at most one entry per invitation per minute, so it no longer shows how hard someone is trying. Monitoring tools read the metrics page; if the count missed suppressed attempts, a flood would look like a trickle there too. And the metrics page is public, so it must never show an invitation.

**How to run:** Source the environment file. Run the story steps in order: app signs in and makes an invitation, an agent uses it (curl); developer saves the metrics page and shows the counter line; `a8_reuse_burst 50`; operator count; wait 61 seconds; `a8_reuse_burst 1`; operator count; last two entries; developer saves the metrics page again and shows the counter line. Finally both saved metrics pages are searched for every invitation value this run created.

**Expected:** Agent joins (HTTP 200). The counter appears as one line with no labels. 50 x HTTP 401, then 1 x HTTP 401. The audit entries follow the f244dba rule (one at the burst with `suppressed=0`, one after the wait with `suppressed=49`, same `first_used_at`). The counter after is **exactly 51 higher** than before. No invitation value in either metrics page.

**Count adjustment (recorded before running):** on this commit only PC2, S1 and S7 run in each mode, so the audit counts the story gives for steps 6 and 9 (4 and 5, which assume S1 to S6 ran) are **2 and 3** here: S1 leaves 1 entry, and S7 adds one at the burst and one after the wait. The counter before the burst is expected to be **1** (S1's one reuse). What is checked is unchanged.

## Test Output — Container mode (c897d4f)

### container (c897d4f): invitation used, counter read, 50 reuses, 61 s, 1 reuse, counter read
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-flood","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:20:49Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:21:19Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s7
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:20:49Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s7/63404adc0d58fc60",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ curl -s -o "$A8_WORK/metrics-before.txt" "$BROKER_URL/v1/metrics"
[command exit status: 0]
$ grep "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-before.txt"
agentwrit_launch_token_reuse_attempts_total 1
[command exit status: 0]
$ a8_reuse_burst 50
50 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
$ sleep 61
[command exit status: 0]
$ a8_reuse_burst 1
1 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
$ jq -c ".events[-2:][] | {id, timestamp, outcome, detail}" "$A8_WORK/reused.json"
{"id":"evt-000016","timestamp":"2026-12-16T13:20:49.169518221Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-bf6538 first_used_at=2026-12-16T13:20:49Z suppressed=0"}
{"id":"evt-000018","timestamp":"2026-12-16T13:21:50.435638305Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-bf6538 first_used_at=2026-12-16T13:20:49Z suppressed=49"}
[command exit status: 0]
$ curl -s -o "$A8_WORK/metrics-after.txt" "$BROKER_URL/v1/metrics"
[command exit status: 0]
$ grep "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-after.txt"
agentwrit_launch_token_reuse_attempts_total 52
[command exit status: 0]
$ grep -c "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-before.txt" "$A8_WORK/metrics-after.txt"
<A8_WORK>/metrics-before.txt:1
<A8_WORK>/metrics-after.txt:1
[command exit status: 0]
$ echo "difference: $(( $(awk "/^agentwrit_launch_token_reuse_attempts_total /{print \$2}" "$A8_WORK/metrics-after.txt") - $(awk "/^agentwrit_launch_token_reuse_attempts_total /{print \$2}" "$A8_WORK/metrics-before.txt") ))"
difference: 51
[command exit status: 0]
$ wc -l < "$A8_WORK/used-launch-tokens.txt"
      20
[command exit status: 0]
$ grep -c -F -f "$A8_WORK/used-launch-tokens.txt" "$A8_WORK/metrics-before.txt" "$A8_WORK/metrics-after.txt"
<A8_WORK>/metrics-before.txt:0
<A8_WORK>/metrics-after.txt:0
[command exit status: 1]
```

### container (c897d4f) verdict

PASS (Container, c897d4f) — The agent joined (HTTP 200). Counter before the burst: `agentwrit_launch_token_reuse_attempts_total 1` (S1's one reuse), a single line with no labels. 50 x HTTP 401, then after 61 s 1 x HTTP 401. Audit entries 1 to 2 to 3 (the adjusted counts): evt-000016 (13:20:49, suppressed=0) and evt-000018 (13:21:50, suppressed=49), both app-a8-app-bf6538, first_used_at=2026-12-16T13:20:49Z. Counter after: 52, exactly 51 higher; one counter line in each page. Neither metrics page contains any of the 20 invitation values in the private list (0 and 0).

## Test Output — VPS mode (c897d4f)

### vps (c897d4f): invitation used, counter read, 50 reuses, 61 s, 1 reuse, counter read
```
$ a8_app_login
POST /v1/app/auth -> HTTP 200 (app token starts: eyJhbGciOiJF...)
[command exit status: 0]
$ a8_new_launch_token '{"agent_name":"a8-flood","allowed_scope":["read:data:*"]}'
POST /v1/app/launch-tokens -> HTTP 201 (sent 2026-12-16T13:22:09Z)
{
  "launch_token": "<redacted>",
  "expires_at": "2026-12-16T13:22:39Z",
  "policy": {
    "allowed_scope": [
      "read:data:*"
    ],
    "max_ttl": 300
  }
}

[command exit status: 0]
$ a8_register_agent '["read:data:*"]' a8-task-s7
POST /v1/register -> HTTP 200 (sent 2026-12-16T13:22:09Z)
{
  "agent_id": "spiffe://agentwrit.local/agent/a8-orch/a8-task-s7/767811e390d0c793",
  "access_token": "<redacted>",
  "expires_in": 300
}

[command exit status: 0]
$ curl -s -o "$A8_WORK/metrics-before.txt" "$BROKER_URL/v1/metrics"
[command exit status: 0]
$ grep "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-before.txt"
agentwrit_launch_token_reuse_attempts_total 1
[command exit status: 0]
$ a8_reuse_burst 50
50 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 2
[command exit status: 0]
$ sleep 61
[command exit status: 0]
$ a8_reuse_burst 1
1 x HTTP 401
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
$ jq -c ".events[-2:][] | {id, timestamp, outcome, detail}" "$A8_WORK/reused.json"
{"id":"evt-000016","timestamp":"2026-12-16T13:22:09.163057Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-9050a4 first_used_at=2026-12-16T13:22:09Z suppressed=0"}
{"id":"evt-000018","timestamp":"2026-12-16T13:23:10.433237Z","outcome":"denied","detail":"launch token reuse refused app_id=app-a8-app-9050a4 first_used_at=2026-12-16T13:22:09Z suppressed=49"}
[command exit status: 0]
$ curl -s -o "$A8_WORK/metrics-after.txt" "$BROKER_URL/v1/metrics"
[command exit status: 0]
$ grep "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-after.txt"
agentwrit_launch_token_reuse_attempts_total 52
[command exit status: 0]
$ grep -c "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-before.txt" "$A8_WORK/metrics-after.txt"
<A8_WORK>/metrics-before.txt:1
<A8_WORK>/metrics-after.txt:1
[command exit status: 0]
$ echo "difference: $(( $(awk "/^agentwrit_launch_token_reuse_attempts_total /{print \$2}" "$A8_WORK/metrics-after.txt") - $(awk "/^agentwrit_launch_token_reuse_attempts_total /{print \$2}" "$A8_WORK/metrics-before.txt") ))"
difference: 51
[command exit status: 0]
$ wc -l < "$A8_WORK/used-launch-tokens.txt"
      22
[command exit status: 0]
$ grep -c -F -f "$A8_WORK/used-launch-tokens.txt" "$A8_WORK/metrics-before.txt" "$A8_WORK/metrics-after.txt"
<A8_WORK>/metrics-before.txt:0
<A8_WORK>/metrics-after.txt:0
[command exit status: 1]
```

### vps (c897d4f) verdict

PASS (VPS, c897d4f) — The agent joined (HTTP 200). Counter before: 1, one line with no labels. 50 x HTTP 401, then after 61 s 1 x HTTP 401. Audit entries 1 to 2 to 3: evt-000016 (13:22:09, suppressed=0) and evt-000018 (13:23:10, suppressed=49), both app-a8-app-9050a4, first_used_at=2026-12-16T13:22:09Z. Counter after: 52, exactly 51 higher; one counter line in each page; no invitation value in either page (0 and 0).
