# The broker checks its audit log at every start: evidence

**Who:** an operator, an application and its agents, a monitoring program, and an auditor who keeps the broker's log lines.
**What:** the broker writes a log and is stopped. Somebody changes the database file, in eight ways, one at a time. The broker is started again.
**Why:** the log is what people rely on after an incident. If the broker showed a changed log as true, the wrong person could be blamed, or nobody.
**How to run:** `uv run --no-project tests/audit-check-at-start/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`. The test builds v1.0.0 itself, so it needs the full git history.
**Expected:** the broker always starts and agents keep working. After a change it says so every time: in health, in a metric, in its log and in a new entry. On a log nobody touched it stays quiet.

| Run | Result | File |
|---|---|---|
| Container | 143 of 143 passed | [container.md](container.md) |
| Bare binary | 143 of 143 passed | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both runs) |
|---|---|---|---|
| K1 | A new database works, health is ok | Operator, app, agents, monitoring | PASS |
| K2 | A restart on an untouched log raises no alarm and adds nothing | Operator, auditor | PASS |
| K3 | Gaps v1.0.0 left are explained and do not raise an alarm | Operator, monitoring | PASS |
| K4 | Eight different changes to the file are each reported, at every start, while agents keep working | Operator, monitoring, app, agents | PASS |
| K7 | An id stored as bytes, or a number far too high, does not stop new entries from being saved, over three starts | Operator, app, agents, monitoring | PASS |
| K5 | The one harmless cause is named, and the steps in the troubleshooting guide work: they tell it from a sealed entry that was changed or removed | Operator | PASS |
| K6 | What the broker cannot find, and that a log line kept elsewhere shows it | Auditor | PASS |

**Not shown live:** a start at which the new entry cannot be saved. It is held and retried like any other entry, which `tests/audit-save-failure/` shows.
