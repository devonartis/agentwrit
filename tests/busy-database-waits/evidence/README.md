# Removing and canceling while the broker is busy: evidence

**Who:** an operator, six applications and their agents, and an outside data service.
**What:** the operator removes applications and cancels agents while other agents keep the broker as busy as they can. The same load is put on the version before the fix.
**Why:** an application is removed when it is no longer trusted. If being busy makes the removal fail, it can keep itself inside.
**How to run:** build `./bin/broker` and `./bin/awrit`, then `uv run --no-project tests/busy-database-waits/live.py container` (or `binary`). For the version before the fix, put its source in a folder, build `bin/broker` there and name the folder in `BUSY_BEFORE`.
**Expected:** with the fix, every removal and cancel works on the first try and nobody else waits long. Before the fix, most of them fail.

| Run | Removals: tries needed, 5 rounds | Cancels that worked on the first try | Agents' requests that failed | Longest wait, outside service | Longest wait, health check | File |
|---|---|---|---|---|---|---|
| Container, before the fix | 71, 65, 33, 47, 22 | 1 of 20 | 64,171 of 132,418 | 1.081 s | 3.122 s | [before-container.md](before-container.md) |
| Container, with the fix | 1, 1, 1, 1, 1 | 20 of 20 | 0 of 6,722 | 0.010 s | 0.114 s | [container.md](container.md) |
| Bare binary, before the fix | 63, 17, 1, 9, 23 | 0 of 20 | 143,513 of 290,594 | 2.824 s | 2.981 s | [before-binary.md](before-binary.md) |
| Bare binary, with the fix | 1, 1, 1, 1, 1 | 20 of 20 | 0 of 14,770 | 0.144 s | 0.118 s | [binary.md](binary.md) |

With the fix, both runs passed 36 of 36 checks. The runs before the fix fail on purpose: 11 of 25 and 13 of 25 checks passed. They made more requests because the operator had to keep trying, so they lasted longer.

**Known limits:** if another program holds the database file, a cancel still answers 503 at once. The agent is blocked until the broker restarts, and the operator repeats the cancel until it is saved. A disk that hangs in the middle of a write was tested in the unit tests, not here.
