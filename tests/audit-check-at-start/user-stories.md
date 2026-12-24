# The broker checks its audit log at every start: stories

The operator uses `awrit`. Apps and agents use HTTP. Two outside consumers: a monitoring program that reads only the public health and metrics pages, and an auditor who reads the broker's log lines.

"Seal" is the entry the broker writes at the first start after an upgrade. It holds a fingerprint of everything written before it.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | K1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | K1 | VERIFIED 2026-12-23 (container run) |
| Full git history | Builds release v1.0.0 | K3 | VERIFIED 2026-12-23 (container run) |
| `uv` with Python 3 | Runs the test | K1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- K1 [PRECONDITION] A broker with an empty database starts. An app and its agents work. Health is `ok` with 0 audit problems.
- K2 [ACCEPTANCE] Nobody touches the log and the operator restarts the broker. Health stays `ok`, the start adds no entry, and the broker log names the same last entry at the stop and at the next start.
- K3 [ACCEPTANCE] Release v1.0.0 lost entries in an outage and used a number again after a restart. The operator upgrades. Health is `ok`, and the broker log counts the old gaps and explains them.
- K4 [ACCEPTANCE] Somebody changes the database file while the broker is stopped. Each of these is done alone, on a fresh copy of the same log: a new entry edited, a new entry removed, a new entry edited and given a fingerprint of the old kind, an old entry removed, the seal removed, a time that cannot be read, a number that cannot be read, the last entry renamed. Each time the broker starts and serves, the monitoring program sees `degraded` with 1 or more problems, the broker log says what was found, and the log has one new `audit_log_check_failed` entry. Agents keep working and their entries are saved. After another restart it still says `degraded`, with the same number of problems.
- K7 [ACCEPTANCE] Somebody changes only how the last entry is numbered while the broker is stopped: the id is stored as bytes, or it gets a number far too high. The broker is started three times. Every time the app and its agents work and every new entry is saved. (Run after K4.)
- K5 [ACCEPTANCE] The operator went back to v1.0.0 on a log with gaps and upgrades again. Nobody touched the log, but the seal no longer fits. The broker reports it, and its log line names this cause. The operator follows docs/troubleshooting.md: without the entries v1.0.0 wrote late, the seal fits again, so no sealed entry was changed or removed. The same check on a copy with one sealed entry changed, or one removed, does not fit.
- K6 [ACCEPTANCE] The known limit. Somebody changes an entry and recomputes every later fingerprint, or cuts entries off the end, or adds one at the end, while the broker is stopped. The broker cannot find any of these: health is `ok`. An auditor who kept the last line of the broker log finds all three.
