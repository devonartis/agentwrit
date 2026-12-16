# A8-S4 — Ten agents race with one invitation: one gets in, nine are refused and logged [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** An orchestrator written in Python by a customer, software outside the broker, whose invitation was copied so that several processes try it at the same instant (or an attacker racing the real agent to its invitation). The operator then counts reuse entries.

**What:** The program signs in as the app, makes one invitation, prepares ten agents (each with its own key and its own signed challenge), then sends all ten registrations at the same moment. Only one can win; every loser must be refused and written to the audit log.

**Why:** If two agents arrive together, both pass the first check and only one can use the invitation. The loser of that race used to fail without any trace, and a race is exactly how an attacker beats the real agent to its invitation. Every loser must be in the log.

**How to run:** Source the environment file. Write the Python program from the story to a file outside the repo. It uses only the standard library for HTTP and the public `cryptography` package for its Ed25519 keys; it is the real consumer here (the deliberate exception to "App uses curl"). Run it with `uv`. Then the operator counts reuse entries with `awrit`.

**Expected:** The program prints "launch token created -> HTTP 201", ten agent lines, and the summary "registered: 1 | refused with 401: 9 | other: 0". Each refused line says "launch token: launch token already consumed" or "consume launch token: launch token already consumed" (which one depends on timing and is recorded, not judged). The operator's count is 11 (nine more than after S3). Any "other" result, or more than one registered, is a FAIL.

## Test Output — Container mode

### container: the Python consumer races ten agents on one invitation; operator counts
```
$ cat > "$A8_WORK/race_consumer.py" << 'PY'   # the program exactly as written in the story (A8-S4 step 1), not repeated here
$ env A8_APP_JSON="$A8_WORK/app.json" A8_USED="$A8_WORK/used-launch-tokens.txt" uv run --no-project --with cryptography python "$A8_WORK/race_consumer.py"
launch token created -> HTTP 201
agent 0 -> HTTP 401 | launch token: launch token already consumed
agent 1 -> HTTP 401 | launch token: launch token already consumed
agent 2 -> HTTP 200 | registered
agent 3 -> HTTP 401 | launch token: launch token already consumed
agent 4 -> HTTP 401 | launch token: launch token already consumed
agent 5 -> HTTP 401 | launch token: launch token already consumed
agent 6 -> HTTP 401 | launch token: launch token already consumed
agent 7 -> HTTP 401 | launch token: launch token already consumed
agent 8 -> HTTP 401 | launch token: launch token already consumed
agent 9 -> HTTP 401 | launch token: launch token already consumed
registered: 1 | refused with 401: 9 | other: 0
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 11
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T12:55:59.987348629Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:55:59Z"}
{"timestamp":"2026-12-16T12:56:20.39613593Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:56:13Z"}
{"timestamp":"2026-12-16T12:57:12.777323718Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.779190301Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.780281051Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.781721718Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.783636843Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.784750801Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.785784051Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.786669676Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
{"timestamp":"2026-12-16T12:57:12.78858751Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-314056 first_used_at=2026-12-16T12:57:12Z"}
[command exit status: 0]
```

### container verdict

PASS (Container) — The outside Python program created the invitation (HTTP 201) and sent ten registrations at once. Exactly one agent got in (agent 2); the other nine were refused with HTTP 401, all with "launch token: launch token already consumed" (no loser hit the inside-the-broker race path this time; recorded, not judged); "other: 0". The operator's count went from 2 to 11: nine new entries, all denied, no agent id, all naming app-a8-app-314056 with the same first_used_at=2026-12-16T12:57:12Z. Every loser of the race is in the log.

## Test Output — VPS mode

### vps: the Python consumer races ten agents on one invitation; operator counts
```
$ cat > "$A8_WORK/race_consumer.py" << 'PY'   # the program exactly as written in the story (A8-S4 step 1), not repeated here
$ env A8_APP_JSON="$A8_WORK/app.json" A8_USED="$A8_WORK/used-launch-tokens.txt" uv run --no-project --with cryptography python "$A8_WORK/race_consumer.py"
launch token created -> HTTP 201
agent 0 -> HTTP 401 | launch token: launch token already consumed
agent 1 -> HTTP 401 | launch token: launch token already consumed
agent 2 -> HTTP 401 | launch token: launch token already consumed
agent 3 -> HTTP 401 | launch token: launch token already consumed
agent 4 -> HTTP 401 | launch token: launch token already consumed
agent 5 -> HTTP 401 | launch token: launch token already consumed
agent 6 -> HTTP 401 | launch token: launch token already consumed
agent 7 -> HTTP 200 | registered
agent 8 -> HTTP 401 | launch token: launch token already consumed
agent 9 -> HTTP 401 | launch token: launch token already consumed
registered: 1 | refused with 401: 9 | other: 0
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 11
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T12:58:16.221689Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:16Z"}
{"timestamp":"2026-12-16T12:58:34.198119Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:27Z"}
{"timestamp":"2026-12-16T12:58:46.860843Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.862023Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.862351Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.862662Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.862993Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.863331Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.863665Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.864042Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
{"timestamp":"2026-12-16T12:58:46.864379Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-b092d7 first_used_at=2026-12-16T12:58:46Z"}
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The outside Python program created the invitation (HTTP 201) and sent ten registrations at once. Exactly one agent got in (agent 7); the other nine were refused with HTTP 401 "launch token: launch token already consumed" (again none took the inside-the-broker race path; recorded, not judged); "other: 0". The count went from 2 to 11: nine new entries, all denied, no agent id, naming app-a8-app-b092d7 with the same first_used_at=2026-12-16T12:58:46Z.

---

# Run on f244dba

**Banner for the f244dba run (the story's expectation changed):**

**Who:** An orchestrator written in Python by a customer, software outside the broker, whose invitation was copied so that several processes try it at the same instant (or an attacker racing the real agent).

**What:** The program makes one invitation and sends ten registrations with it at the same moment. One gets in, nine are refused. With f244dba the broker writes one reuse entry for that invitation per minute: the first loser is written, the other eight are counted and reported by the next entry for that invitation (A8-S7 shows that next entry).

**Why:** A race is exactly how an attacker beats the real agent to its invitation, and it used to leave no trace. The reuse must be in the log, but nine identical entries in the same millisecond add nothing an operator needs and let a flood fill the log.

**How to run:** Source the environment file. Run the Python program from the story (standard-library HTTP, the public `cryptography` package for keys) with `uv`. The operator counts reuse entries with `awrit`.

**Expected:** The program prints "launch token created -> HTTP 201", ten agent lines and "registered: 1 | refused with 401: 9 | other: 0". The operator's count is 3 (one more than after S3). Any "other" result, or more than one registered, is a FAIL.

## Test Output — Container mode (f244dba)

### container (f244dba): the Python consumer races ten agents on one invitation; operator counts
```
$ diff <(sed -n "/^     cat > \"\$A8_WORK\/race_consumer.py\"/,/^     PY\$/p" .plans/security-tests/bp-a8-launch-token-reuse-audit/user-stories.md | sed "1d;\$d" | sed "s/^     //") "$A8_WORK/race_consumer.py" && echo "program identical to the story text"
diff: /dev/fd/63: Operation not permitted
[command exit status: 2]
$ env A8_APP_JSON="$A8_WORK/app.json" A8_USED="$A8_WORK/used-launch-tokens.txt" uv run --no-project --with cryptography python "$A8_WORK/race_consumer.py"
launch token created -> HTTP 201
agent 0 -> HTTP 401 | launch token: launch token already consumed
agent 1 -> HTTP 401 | launch token: launch token already consumed
agent 2 -> HTTP 401 | launch token: launch token already consumed
agent 3 -> HTTP 401 | launch token: launch token already consumed
agent 4 -> HTTP 401 | launch token: launch token already consumed
agent 5 -> HTTP 401 | launch token: launch token already consumed
agent 6 -> HTTP 401 | launch token: launch token already consumed
agent 7 -> HTTP 401 | launch token: launch token already consumed
agent 8 -> HTTP 401 | launch token: launch token already consumed
agent 9 -> HTTP 200 | registered
registered: 1 | refused with 401: 9 | other: 0
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:09:47.592439929Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:47Z suppressed=0"}
{"timestamp":"2026-12-16T13:09:59.20494717Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:09:52Z suppressed=0"}
{"timestamp":"2026-12-16T13:10:19.95241193Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-7bd65c first_used_at=2026-12-16T13:10:19Z suppressed=0"}
[command exit status: 0]
```

### container (f244dba) verdict

Tester note: the first line of the block above is an extra check of mine (the race program is word for word the story's); it failed only because the command sandbox blocks the `<(...)` form. Here it is again with a temporary file:

### container (f244dba): program-matches-story check, re-run
```
$ sed -n "/^     cat > \"\$A8_WORK\/race_consumer.py\"/,/^     PY\$/p" .plans/security-tests/bp-a8-launch-token-reuse-audit/user-stories.md | sed "1d;\$d" | sed "s/^     //" > "$A8_WORK/race_story.py"; diff "$A8_WORK/race_story.py" "$A8_WORK/race_consumer.py" && echo "program identical to the story text"
program identical to the story text
[command exit status: 0]
```

PASS (Container, f244dba) — The outside Python program (word for word the story's) created the invitation (HTTP 201) and raced ten agents: one registered (agent 9), nine refused with HTTP 401 "launch token: launch token already consumed", other 0. The count went from 2 to 3: one new entry, denied, no agent id, app-a8-app-7bd65c, first_used_at=2026-12-16T13:10:19Z suppressed=0. The other eight losers were counted, not written, as f244dba intends (their count appears only in a later entry for this invitation, which this story does not produce).

## Test Output — VPS mode (f244dba)

### vps (f244dba): the Python consumer races ten agents on one invitation; operator counts
```
$ sed -n "/^     cat > \"\$A8_WORK\/race_consumer.py\"/,/^     PY\$/p" .plans/security-tests/bp-a8-launch-token-reuse-audit/user-stories.md | sed "1d;\$d" | sed "s/^     //" > "$A8_WORK/race_story.py"; diff "$A8_WORK/race_story.py" "$A8_WORK/race_consumer.py" && echo "program identical to the story text"
program identical to the story text
[command exit status: 0]
$ env A8_APP_JSON="$A8_WORK/app.json" A8_USED="$A8_WORK/used-launch-tokens.txt" uv run --no-project --with cryptography python "$A8_WORK/race_consumer.py"
launch token created -> HTTP 201
agent 0 -> HTTP 401 | launch token: launch token already consumed
agent 1 -> HTTP 200 | registered
agent 2 -> HTTP 401 | launch token: launch token already consumed
agent 3 -> HTTP 401 | launch token: launch token already consumed
agent 4 -> HTTP 401 | launch token: launch token already consumed
agent 5 -> HTTP 401 | launch token: launch token already consumed
agent 6 -> HTTP 401 | launch token: launch token already consumed
agent 7 -> HTTP 401 | launch token: launch token already consumed
agent 8 -> HTTP 401 | launch token: launch token already consumed
agent 9 -> HTTP 401 | launch token: launch token already consumed
registered: 1 | refused with 401: 9 | other: 0
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
$ jq -c ".events[] | {timestamp, outcome, agent_id, detail}" "$A8_WORK/reused.json"
{"timestamp":"2026-12-16T13:12:25.678788Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:25Z suppressed=0"}
{"timestamp":"2026-12-16T13:12:36.935917Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:29Z suppressed=0"}
{"timestamp":"2026-12-16T13:12:49.053341Z","outcome":"denied","agent_id":null,"detail":"launch token reuse refused app_id=app-a8-app-8da63f first_used_at=2026-12-16T13:12:49Z suppressed=0"}
[command exit status: 0]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — Program identical to the story text. Invitation created (HTTP 201); of ten simultaneous agents one registered (agent 1) and nine were refused with HTTP 401 "launch token: launch token already consumed"; other 0. Count 2 to 3: one entry, denied, no agent id, app-a8-app-8da63f, first_used_at=2026-12-16T13:12:49Z suppressed=0.
