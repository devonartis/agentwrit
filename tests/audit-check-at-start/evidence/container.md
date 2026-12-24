# The broker checks its audit log at every start: live test, container mode

**Who:** an operator, an application and its agents, a monitoring program, and an auditor who keeps the broker's log lines.  
**What:** the broker writes a log and is stopped. Somebody changes the database file, in eight ways, one at a time. The broker is started again.  
**Why:** the log is what people rely on after an incident. If the broker showed a changed log as true, the wrong person could be blamed, or nobody.  
**How to run:** `uv run --no-project tests/audit-check-at-start/live.py container`  
**Expected:** the broker always starts and agents keep working. After a change it says so every time: in health, in a metric, in its log and in a new entry. On a log nobody touched it stays quiet. The last story shows what it cannot find, and how an auditor finds it. Every row PASS.  
In the tables, 200 is the broker's code for yes. A fingerprint is the entry's `hash`.  
Run 2026-12-23 21:18 at commit 55cf9cc.

## K1 [PRECONDITION]: a new database

**Who:** Operator, an app and its agents, a monitoring program  
**Why it matters:** The starting point.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| the app signs in, two agents sign up, one hands access to the other | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| monitoring: health, problems, metric | (200, 'ok', 0, 0) | (200, 'ok', 0, 0) | PASS |

## K2 [ACCEPTANCE]: a restart, nobody touched the log

**Who:** Operator, an auditor reading the broker log  
**Why it matters:** A false alarm teaches people to ignore the real one.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the log line at the stop names the last entry in the file | ('10', 'evt-000010', '8fb0c1799f89af06490685588e29f032a15ead8af2c170561f558527548ac8b6') | ('10', 'evt-000010', '8fb0c1799f89af06490685588e29f032a15ead8af2c170561f558527548ac8b6') | PASS |
| the broker starts | True | True | PASS |
| the log line at the start names the same | ('10', 'evt-000010', '8fb0c1799f89af06490685588e29f032a15ead8af2c170561f558527548ac8b6') | ('10', 'evt-000010', '8fb0c1799f89af06490685588e29f032a15ead8af2c170561f558527548ac8b6') | PASS |
| monitoring: health, problems, metric | (200, 'ok', 0, 0) | (200, 'ok', 0, 0) | PASS |
| log lines about a problem or a gap | 0 | 0 | PASS |
| entries added by the start | 0 | 0 | PASS |

## K3 [ACCEPTANCE]: upgrade of a log with gaps that v1.0.0 left

**Who:** Operator, a monitoring program  
**Why it matters:** v1.0.0 lost entries when a save failed. Nobody did anything wrong, so nobody should be alarmed, but it must be said.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| v1.0.0 starts on an empty log | True | True | PASS |
| numbers in the file: 7 and 8 were lost, then 10 and 11 were given out twice | [1, 2, 3, 4, 5, 6, 9, 10, 11, 12] | [1, 2, 3, 4, 5, 6, 9, 10, 11, 12] | PASS |
| this version starts | True | True | PASS |
| monitoring: health, problems, metric | (200, 'ok', 0, 0) | (200, 'ok', 0, 0) | PASS |
| the broker log explains the gaps, once | [1, True] | [1, True] | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| the old entries in the file are as they were | True | True | PASS |

## K4 [ACCEPTANCE]: a new entry names another agent

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 1 | 1 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 1] | ['degraded', 1] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K4 [ACCEPTANCE]: a new entry is removed

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 1 | 1 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 1] | ['degraded', 1] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K4 [ACCEPTANCE]: a new entry is changed and given a fingerprint of the old kind

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 1 | 1 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 1] | ['degraded', 1] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K4 [ACCEPTANCE]: an old entry is removed

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 1 | 1 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 1] | ['degraded', 1] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K4 [ACCEPTANCE]: the seal is removed

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 1 | 1 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 1] | ['degraded', 1] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K4 [ACCEPTANCE]: a time is replaced by a word

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 1 | 1 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 1] | ['degraded', 1] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K4 [ACCEPTANCE]: a number is replaced by a word

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 1 | 1 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 1] | ['degraded', 1] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K4 [ACCEPTANCE]: the last entry gets another name

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If the broker shows a changed record as true, the wrong person can be blamed, or nobody.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| monitoring: health answers 200, says degraded, 1 or more problems | [200, 'degraded', True] | [200, 'degraded', True] | PASS |
| monitoring: the metric agrees | 3 | 3 | PASS |
| lines about it in the broker log | 1 | 1 | PASS |
| the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator, with awrit: entries about it | 1 | 1 | PASS |
| the entry and the log line say the same | True | True | PASS |
| entries waiting to be saved | 0 | 0 | PASS |
| the broker starts again | True | True | PASS |
| monitoring: still degraded, same number of problems | ['degraded', 3] | ['degraded', 3] | PASS |
| entries added by the second start | ['audit_log_check_failed'] | ['audit_log_check_failed'] | PASS |

## K7 [ACCEPTANCE]: the last entry's id is stored as bytes, and still says the same

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If new entries get numbers that are taken, the broker can save none of them, and they are gone when it stops.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| first start: health | ok | ok | PASS |
| first start: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| first start: entries waiting to be saved | 0 | 0 | PASS |
| second start: health | ok | ok | PASS |
| second start: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| second start: entries waiting to be saved | 0 | 0 | PASS |
| third start: health | ok | ok | PASS |
| third start: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| third start: entries waiting to be saved | 0 | 0 | PASS |
| sign-ups in the file after three starts | 8 | 8 | PASS |
| numbers used twice | 0 | 0 | PASS |

## K7 [ACCEPTANCE]: the last entry gets a number far too high

**Who:** Somebody with access to the server; then the operator, a monitoring program, an app and its agents  
**Why it matters:** If new entries get numbers that are taken, the broker can save none of them, and they are gone when it stops.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| first start: health | degraded | degraded | PASS |
| first start: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| first start: entries waiting to be saved | 0 | 0 | PASS |
| second start: health | degraded | degraded | PASS |
| second start: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| second start: entries waiting to be saved | 0 | 0 | PASS |
| third start: health | degraded | degraded | PASS |
| third start: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| third start: entries waiting to be saved | 0 | 0 | PASS |
| sign-ups in the file after three starts | 8 | 8 | PASS |
| numbers used twice | 0 | 0 | PASS |

## K5 [ACCEPTANCE]: back to v1.0.0 on a log with gaps, then forward

**Who:** Operator following docs/troubleshooting.md  
**Why it matters:** Nobody touched this log, yet its seal no longer fits. The operator needs to know that this can happen, and what to do.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| numbers in the file: 16 follows the outage, 17 is the seal, 13 was written last | [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 13, 16, 17] | [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 13, 16, 17] | PASS |
| this version starts | True | True | PASS |
| monitoring: health, problems | ('degraded', 1) | ('degraded', 1) | PASS |
| the log line names a seal and v1.0.0 | [1, True, True] | [1, True, True] | PASS |
| the statement in the docs finds the entry v1.0.0 wrote after the seal | ['evt-000013'] | ['evt-000013'] | PASS |
| without that entry the seal fits: no sealed entry was changed or removed | True | True | PASS |
| the same check when a sealed entry was changed | False | False | PASS |
| the same check when a sealed entry was removed | False | False | PASS |
| after starting a new log as the docs say, the broker starts | True | True | PASS |
| monitoring: health, problems, metric | (200, 'ok', 0, 0) | (200, 'ok', 0, 0) | PASS |
| the app is still registered, and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |

## K6 [ACCEPTANCE]: what the broker cannot find

**Who:** Somebody who knows how the log works; then an auditor who kept the last line of the broker log  
**Why it matters:** Nobody should believe the check sees everything. The line kept on another machine closes this gap.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| an entry changed and every later fingerprint computed again: health | ok | ok | PASS |
| auditor: the kept entry still has the kept fingerprint | False | False | PASS |
| the last entry cut off: health | ok | ok | PASS |
| auditor: the kept entry still has the kept fingerprint | False | False | PASS |
| an entry added at the end: health | ok | ok | PASS |
| auditor: the line at this start names the entry the line at the last stop named | False | False | PASS |

## What the broker log said

```
old gaps: [AA:audit:WARN] 2026-12-24T02:19:05Z | check | the part of the audit log an earlier version wrote has gaps; those versions could leave one when a save failed, so they are not counted as problems | old_gaps=2
a new entry names another agent: [AA:audit:FAIL] 2026-12-24T02:19:07Z | check | the saved audit log does not check out: entries were changed or removed. The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md | changed=1, missing=0, bad_seals=0, first=evt-000016
a new entry is removed: [AA:audit:FAIL] 2026-12-24T02:19:10Z | check | the saved audit log does not check out: entries were changed or removed. The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md | changed=0, missing=1, bad_seals=0, first=evt-000017
a new entry is changed and given a fingerprint of the old kind: [AA:audit:FAIL] 2026-12-24T02:19:13Z | check | the saved audit log does not check out: entries were changed or removed. The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md | changed=0, missing=1, bad_seals=0, first=evt-000017
an old entry is removed: [AA:audit:FAIL] 2026-12-24T02:19:17Z | check | the saved audit log does not check out: a seal does not fit the entries before it. Either entries were changed, removed or added, or this broker went back to v1.0.0 for a while on a log with gaps and wrote in front of the seal. The broker keeps serving. Keep the database file as evidence; docs/troubleshooting.md says how to check the sealed entries | changed=0, missing=0, bad_seals=1, first=evt-000013
the seal is removed: [AA:audit:FAIL] 2026-12-24T02:19:20Z | check | the saved audit log does not check out: entries were changed or removed. The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md | changed=0, missing=1, bad_seals=0, first=evt-000014
a time is replaced by a word: [AA:audit:FAIL] 2026-12-24T02:19:23Z | check | the saved audit log does not check out: entries were changed or removed. The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md | changed=1, missing=0, bad_seals=0, first=evt-000016
a number is replaced by a word: [AA:audit:FAIL] 2026-12-24T02:19:27Z | check | the saved audit log does not check out: entries were changed or removed. The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md | changed=1, missing=0, bad_seals=0, first=evt-000021
the last entry gets another name: [AA:audit:FAIL] 2026-12-24T02:19:30Z | check | the saved audit log does not check out: entries were changed or removed. The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md | changed=1, missing=1, bad_seals=1, first="the last entry" evt-000013
back to v1.0.0: [AA:audit:FAIL] 2026-12-24T02:19:48Z | check | the saved audit log does not check out: a seal does not fit the entries before it. Either entries were changed, removed or added, or this broker went back to v1.0.0 for a while on a log with gaps and wrote in front of the seal. The broker keeps serving. Keep the database file as evidence; docs/troubleshooting.md says how to check the sealed entries | changed=0, missing=0, bad_seals=1, first=evt-000017
```

**Result: 143 of 143 passed.**
