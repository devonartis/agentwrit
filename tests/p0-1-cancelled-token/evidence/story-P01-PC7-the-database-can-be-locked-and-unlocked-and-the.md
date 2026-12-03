# P01-PC7 — The database can be locked and unlocked, and the operator tool still works while it is locked [PRECONDITION]

**Persona:** Developer (creates the failure), Operator (checks the tool) · **Tool:** `ct_lock_db` helpers, `awrit` · **Mode:** both · **Draft scenario:** PC-01

Who: The developer, who needs a safe, repeatable way to make the broker's database unwritable, and the operator, who must still be able to give commands during such an incident.

What: Hold the broker's database locked from a second program. Ask the broker to do something that must be written (every operator command signs in, and each sign-in is written to the audit record). Then release the lock and do the same again.

Why: The whole fix is about what the broker says when it cannot save. If we cannot create that situation on demand, none of the later results mean anything. If the operator tool cannot even sign in while the database is locked, the operator could not cancel a token during a real incident, and the stories below would need to be replanned.

How to run: 
  1. `ct_log_count "database is locked"` (record the number, expected 0).
  2. `ct_lock_db`.
  3. `ct_exit ./bin/awrit app list` (record the exit code and how long it took).
  4. `ct_log_show "database is locked"` (the broker log must now say it could not save).
  5. `ct_unlock_db`.
  6. `ct_log_count "database is locked"` (record, call it N).
  7. `ct_exit ./bin/awrit app list`.
  8. `ct_log_count "database is locked"` (must equal N: no new failures once unlocked).

Expected: Step 3 completes within about 30 seconds with exit code 0, and step 4 shows at least one line saying a save failed because the database is locked. Step 7 exit code 0 and step 8 shows no new failures. **If step 3 hangs, fails to sign in, or the log never shows the lock, live testing stops and the owner is told** (see "Not confirmed" 1 and 2).

## Test Output

### Container mode, step 1: failed-save lines before the lock (expect 0)
```
$ ct_log_count database is locked
0
[command exit status: 1]
```

### Container mode, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode, step 3: the operator lists apps while the database is locked (60 second limit)
```
$ ct_exit sh -c time perl -e "alarm 60; exec @ARGV" ./bin/awrit app list
Error: HTTP 500: {"type":"urn:agentwrit:error:internal_error","title":"Internal Server Error","status":500,"detail":"failed to list apps","instance":"/v1/admin/apps","error_code":"internal_error","request_id":"f57c76c1def7edaf"}

Usage:
  awrit app list [flags]

Flags:
  -h, --help   help for list

Global Flags:
      --json   output raw JSON

HTTP 500: {"type":"urn:agentwrit:error:internal_error","title":"Internal Server Error","status":500,"detail":"failed to list apps","instance":"/v1/admin/apps","error_code":"internal_error","request_id":"f57c76c1def7edaf"}


real	0m0.236s
user	0m0.004s
sys	0m0.011s
exit code: 1
[command exit status: 0]
```

### Container mode, step 4: what the broker log says
```
$ ct_log_show database is locked
[AA:store:FAIL] 2026-12-03T08:33:05Z | sqlite | failed to save audit event | id=evt-000003, error=database is locked (5) (SQLITE_BUSY)
[AA:audit:FAIL] 2026-12-03T08:33:05Z | persist | failed to persist audit event | id=evt-000003, error=save audit event evt-000003: database is locked (5) (SQLITE_BUSY)
[AA:store:FAIL] 2026-12-03T08:33:05Z | sqlite | failed to list apps | error=database is locked (5) (SQLITE_BUSY)
[AA:app:FAIL] 2026-12-03T08:33:05Z | handler | list apps failed | err=list apps: database is locked (5) (SQLITE_BUSY)
[command exit status: 0]
```

### Container mode, step 5: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Container mode, step 6: failed-save lines after the lock (call it N)
```
$ ct_log_count database is locked
4
[command exit status: 0]
```

### Container mode, step 7: the operator lists apps again
```
$ ct_exit ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
exit code: 0
[command exit status: 0]
```

### Container mode, step 8: failed-save lines again (must equal N)
```
$ ct_log_count database is locked
4
[command exit status: 0]
```

## Verdict (container mode)

NOT MET AS WRITTEN — the stories' own expectation for step 3 (exit code 0) was not met: the exit code was 1. Everything else matched.

What the output shows:
- The lock works on demand: step 4 shows the broker logging "database is locked" for the failed audit save, and step 6/8 show no new failures after the unlock (4 and 4).
- A locked database fails at once, not after a wait: the whole command ended in 0.24 seconds, so "the broker hangs" does not happen.
- The operator tool DID sign in while the database was locked (it got as far as the list request). The 500 came from `awrit app list`, which reads the database, so it cannot work while the database is locked.

So the question the story was really asking (can the operator still act during the incident?) is answered yes for sign-in, but the probe chosen in step 3 (`app list`) cannot show it. A probe that does not read the database (for example the audit query, which the test-author noted reads from memory) or the cancel command itself would. The implementer does not edit the test-author's stories: this goes back to the test-author, and the owner is told, as the story requires.

## Re-run (container mode) after the test-author changed steps 3 and 7

The banner above is from the first version of the story. The test-author then changed steps 3 and 7 to `./bin/awrit audit events --limit 3`, a command that signs in and reads the audit record from memory. Same steps, same order, recorded again below.

### Container mode re-run, step 1: failed-save lines before the lock (expect 0)
```
$ ct_log_count database is locked
8
[command exit status: 0]
```

### Container mode re-run, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode re-run, step 3: the operator signs in and reads the audit record while locked (60 second limit)
```
$ ct_exit sh -c time perl -e "alarm 60; exec @ARGV" ./bin/awrit audit events --limit 3
ID          TIMESTAMP                       EVENT TYPE  AGENT ID  OUTCOME  DETAIL
evt-000001  2026-12-03T08:30:21.023576594Z  admin_auth            success  admin authenticated as admin
evt-000002  2026-12-03T08:32:40.789643797Z  admin_auth            success  admin authenticated as admin
evt-000003  2026-12-03T08:33:05.076822169Z  admin_auth            success  admin authenticated as admin
Showing 3 of 7 events (offset=0, limit=3)

real	0m0.242s
user	0m0.005s
sys	0m0.010s
exit code: 0
[command exit status: 0]
```

### Container mode re-run, step 4: what the broker log says
```
$ ct_log_show database is locked
[AA:store:FAIL] 2026-12-03T08:33:05Z | sqlite | failed to save audit event | id=evt-000003, error=database is locked (5) (SQLITE_BUSY)
[AA:audit:FAIL] 2026-12-03T08:33:05Z | persist | failed to persist audit event | id=evt-000003, error=save audit event evt-000003: database is locked (5) (SQLITE_BUSY)
[AA:store:FAIL] 2026-12-03T08:33:05Z | sqlite | failed to list apps | error=database is locked (5) (SQLITE_BUSY)
[AA:app:FAIL] 2026-12-03T08:33:05Z | handler | list apps failed | err=list apps: database is locked (5) (SQLITE_BUSY)
[AA:store:FAIL] 2026-12-03T08:35:40Z | sqlite | failed to save audit event | id=evt-000005, error=database is locked (5) (SQLITE_BUSY)
[AA:audit:FAIL] 2026-12-03T08:35:40Z | persist | failed to persist audit event | id=evt-000005, error=save audit event evt-000005: database is locked (5) (SQLITE_BUSY)
[AA:store:FAIL] 2026-12-03T08:35:44Z | sqlite | failed to save audit event | id=evt-000006, error=database is locked (5) (SQLITE_BUSY)
[AA:audit:FAIL] 2026-12-03T08:35:44Z | persist | failed to persist audit event | id=evt-000006, error=save audit event evt-000006: database is locked (5) (SQLITE_BUSY)
[AA:store:FAIL] 2026-12-03T08:36:58Z | sqlite | failed to save audit event | id=evt-000007, error=database is locked (5) (SQLITE_BUSY)
[AA:audit:FAIL] 2026-12-03T08:36:58Z | persist | failed to persist audit event | id=evt-000007, error=save audit event evt-000007: database is locked (5) (SQLITE_BUSY)
[command exit status: 0]
```

### Container mode re-run, step 5: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Container mode re-run, step 6: failed-save lines after the lock (call it N)
```
$ ct_log_count database is locked
10
[command exit status: 0]
```

### Container mode re-run, step 7: the operator does the same again
```
$ ct_exit ./bin/awrit audit events --limit 3
ID          TIMESTAMP                       EVENT TYPE  AGENT ID  OUTCOME  DETAIL
evt-000001  2026-12-03T08:30:21.023576594Z  admin_auth            success  admin authenticated as admin
evt-000002  2026-12-03T08:32:40.789643797Z  admin_auth            success  admin authenticated as admin
evt-000003  2026-12-03T08:33:05.076822169Z  admin_auth            success  admin authenticated as admin
Showing 3 of 8 events (offset=0, limit=3)
exit code: 0
[command exit status: 0]
```

### Container mode re-run, step 8: failed-save lines again (must equal N)
```
$ ct_log_count database is locked
10
[command exit status: 0]
```

## Verdict (container mode, re-run of the amended story)

PASS — with the database locked, the operator signed in and read the audit record: step 3 printed a table of events with exit code 0 in 0.24 seconds. Step 4 shows a new "database is locked" line from this run (08:36:58, the failed save of that sign-in). After the unlock, the same command worked and no new failures appeared (step 6 and step 8 both 10).

Note on step 1: it printed 8, not 0, because this is a re-run on the same broker; the log already held the lines from the first run and from the test-author's check. The comparison that matters is the new line in step 4 and steps 6 and 8 being equal, and both hold.

Seen in passing, not part of this story: the record read from memory shows sign-in entries (for example evt-000003) whose save failed, so after a restart those entries would be missing. That is the known P1-3 gap, not P0-1.
### Bare-binary mode, step 1: failed-save lines before the lock (expect 0)
```
$ ct_log_count database is locked
0
[command exit status: 1]
```

### Bare-binary mode, step 2: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Bare-binary mode, step 3: the operator signs in and reads the audit record while locked (60 second limit)
```
$ ct_exit sh -c time perl -e "alarm 60; exec @ARGV" ./bin/awrit audit events --limit 3
ID          TIMESTAMP                    EVENT TYPE  AGENT ID  OUTCOME  DETAIL
evt-000001  2026-12-03T08:44:06.390945Z  admin_auth            success  admin authenticated as admin
evt-000002  2026-12-03T08:44:16.457478Z  admin_auth            success  admin authenticated as admin
Showing 2 of 2 events (offset=0, limit=3)

real	0m0.196s
user	0m0.004s
sys	0m0.005s
exit code: 0
[command exit status: 0]
```

### Bare-binary mode, step 4: what the broker log says
```
$ ct_log_show database is locked
[AA:store:FAIL] 2026-12-03T08:44:16Z | sqlite | failed to save audit event | id=evt-000002, error=database is locked (5) (SQLITE_BUSY)
[AA:audit:FAIL] 2026-12-03T08:44:16Z | persist | failed to persist audit event | id=evt-000002, error=save audit event evt-000002: database is locked (5) (SQLITE_BUSY)
[command exit status: 0]
```

### Bare-binary mode, step 5: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Bare-binary mode, step 6: failed-save lines after the lock (call it N)
```
$ ct_log_count database is locked
2
[command exit status: 0]
```

### Bare-binary mode, step 7: the operator does the same again
```
$ ct_exit ./bin/awrit audit events --limit 3
ID          TIMESTAMP                    EVENT TYPE  AGENT ID  OUTCOME  DETAIL
evt-000001  2026-12-03T08:44:06.390945Z  admin_auth            success  admin authenticated as admin
evt-000002  2026-12-03T08:44:16.457478Z  admin_auth            success  admin authenticated as admin
evt-000003  2026-12-03T08:44:18.814413Z  admin_auth            success  admin authenticated as admin
Showing 3 of 3 events (offset=0, limit=3)
exit code: 0
[command exit status: 0]
```

### Bare-binary mode, step 8: failed-save lines again (must equal N)
```
$ ct_log_count database is locked
2
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — step 1 printed 0 (a fresh log). With the database locked by the host's sqlite3, the operator signed in and read the audit record: step 3 printed a table with exit code 0 in 0.20 seconds. Step 4 shows the failed save of that sign-in. After the unlock the same command worked and no new failures appeared (steps 6 and 8 both 2). "Not confirmed" items 1 to 3 now hold in both modes.
