# P03-S12 — A bad session limit stops the broker from starting [ACCEPTANCE] (AC-09)

**Mode:** both (Container section first, VPS section second)

**Who:** An operator making a typing mistake in the setting.

**What:** The operator starts the broker with the limit set to `0`, `-1`, `abc` and `1h`, one at a time, then with a correct value (120) again.

**Why:** Most settings in this broker quietly fall back to a default on a bad value. For a security limit that is dangerous: `0` could be read as "no limit", and `1h` could be silently ignored, leaving the operator believing a limit is in force when it is not. The safe answer is to refuse to start and say why.

**How to run:** Source the environment file. For each bad value: `p03_broker new <value>` (start), then `p03_broker_state` (is it running, and its last log lines). Finally `p03_broker new 120`.

**Expected:** For each bad value the broker does NOT become healthy; it is not running (Container: state `exited`) and its log shows `FATAL:` naming `AA_MAX_SESSION_TTL`, the rule ("a whole number of seconds greater than 0") and the value given. The final start with 120 is healthy.

## Test Output — Container mode

### container: operator starts with 0, -1, abc, 1h, then 120
```
$ p03_broker new 0
broker version: new, AA_MAX_SESSION_TTL: 0 (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 19 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 (got "0")
[command exit status: 0]
$ p03_broker new -1
broker version: new, AA_MAX_SESSION_TTL: -1 (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 19 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 (got "-1")
[command exit status: 0]
$ p03_broker new abc
broker version: new, AA_MAX_SESSION_TTL: abc (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 (got "abc")
[command exit status: 0]
$ p03_broker new 1h
broker version: new, AA_MAX_SESSION_TTL: 1h (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 (got "1h")
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
```

### container verdict

PASS (Container) — For each of `0`, `-1`, `abc` and `1h` the broker did not become healthy, the container was `exited` with exit code 1, and the log said `FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 (got "<value>")`, naming the setting, the rule and the exact value. No bad value was silently replaced by a default. The final start with 120 was healthy.


## Re-run on 87d2735 — container mode

### container (87d2735): operator starts with 0, -1, abc, 1h, then 120
```
$ p03_broker new 0
broker version: new, AA_MAX_SESSION_TTL: 0 (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "0")
[command exit status: 0]
$ p03_broker new -1
broker version: new, AA_MAX_SESSION_TTL: -1 (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "-1")
[command exit status: 0]
$ p03_broker new abc
broker version: new, AA_MAX_SESSION_TTL: abc (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "abc")
[command exit status: 0]
$ p03_broker new 1h
broker version: new, AA_MAX_SESSION_TTL: 1h (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "1h")
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
```

### container (87d2735): tester extra: 2592001 and 9223372036854775807 refused, 2592000 starts, back to 120
```
$ p03_broker new 2592001
broker version: new, AA_MAX_SESSION_TTL: 2592001 (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "2592001")
[command exit status: 0]
$ p03_broker new 9223372036854775807
broker version: new, AA_MAX_SESSION_TTL: 9223372036854775807 (mode: container)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
p03test-broker-1: exited (Exited (1) 15 seconds ago)
broker-1  | FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "9223372036854775807")
[command exit status: 0]
$ p03_broker new 2592000
broker version: new, AA_MAX_SESSION_TTL: 2592000 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_broker_state
p03test-broker-1: running (Up 1 second (health: starting))
broker-1  | [AA:BROKER:OK] 2026-12-16T14:41:47Z | main | database initialized | path=/data/data.db
broker-1  | [AA:store:OK] 2026-12-16T14:41:47Z | sqlite | audit events loaded | count=78
broker-1  | [AA:BROKER:OK] 2026-12-16T14:41:47Z | main | audit events loaded | count=78
broker-1  | [AA:BROKER:OK] 2026-12-16T14:41:47Z | main | revocations loaded | count=15
broker-1  | [AA:BROKER:WARN] 2026-12-16T14:41:47Z | main | binding to 0.0.0.0 without TLS — use AA_TLS_MODE=tls in production
broker-1  | [AA:BROKER:OK] 2026-12-16T14:41:47Z | main | starting broker | addr=0.0.0.0:8080, version=2.0.0
broker-1  | AgentWrit broker v2.0.0 listening on 0.0.0.0:8080
broker-1  | [AA:HTTP:OK] 2026-12-16T14:41:48Z | handler | request completed | method=GET, path=/v1/health, status=200, latency=152.709µs, request_id=cc7c4deb59294fe0
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — For `0`, `-1`, `abc` and `1h` the broker did not become healthy, the container exited with code 1 and logged `FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "<value>")"`; 120 then started healthy. Tester extra: 2592001 and 9223372036854775807 are refused the same way; 2592000 (30 days) starts; the broker was then put back to 120.

## Re-run on 87d2735 — vps mode

### vps (87d2735): operator starts with 0, -1, abc, 1h, then 120
```
$ p03_broker new 0
broker version: new, AA_MAX_SESSION_TTL: 0 (mode: vps)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
bare broker: not running
FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "0")
[command exit status: 0]
$ p03_broker new -1
broker version: new, AA_MAX_SESSION_TTL: -1 (mode: vps)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
bare broker: not running
FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "-1")
[command exit status: 0]
$ p03_broker new abc
broker version: new, AA_MAX_SESSION_TTL: abc (mode: vps)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
bare broker: not running
FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "abc")
[command exit status: 0]
$ p03_broker new 1h
broker version: new, AA_MAX_SESSION_TTL: 1h (mode: vps)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
bare broker: not running
FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "1h")
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

### vps (87d2735): tester extra: 2592001 and 9223372036854775807 refused, 2592000 starts, back to 120
```
$ p03_broker new 2592001
broker version: new, AA_MAX_SESSION_TTL: 2592001 (mode: vps)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
bare broker: not running
FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "2592001")
[command exit status: 0]
$ p03_broker new 9223372036854775807
broker version: new, AA_MAX_SESSION_TTL: 9223372036854775807 (mode: vps)
broker did NOT become healthy within 15 seconds (last HTTP 000)
[command exit status: 1]
$ p03_broker_state
bare broker: not running
FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "9223372036854775807")
[command exit status: 0]
$ p03_broker new 2592000
broker version: new, AA_MAX_SESSION_TTL: 2592000 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_broker_state
bare broker: running
[AA:store:OK] 2026-12-16T14:44:28Z | sqlite | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T14:44:28Z | main | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:store:OK] 2026-12-16T14:44:28Z | sqlite | audit events loaded | count=22
[AA:BROKER:OK] 2026-12-16T14:44:28Z | main | audit events loaded | count=22
[AA:BROKER:OK] 2026-12-16T14:44:28Z | main | revocations loaded | count=3
[AA:BROKER:OK] 2026-12-16T14:44:28Z | main | starting broker | addr=127.0.0.1:18080, version=2.0.0
AgentWrit broker v2.0.0 listening on 127.0.0.1:18080
[AA:HTTP:OK] 2026-12-16T14:44:28Z | handler | request completed | method=GET, path=/v1/health, status=200, latency=117.75µs, request_id=3f4c5a6f1545303b
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — For `0`, `-1`, `abc` and `1h` the broker did not become healthy, was not running, and logged `FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "<value>")"`; 120 then started healthy. Tester extra: 2592001 and 9223372036854775807 are refused the same way; 2592000 starts; the broker was then put back to 120.
