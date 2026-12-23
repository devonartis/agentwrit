# Removing and canceling while the broker is busy: evidence

**Who:** an operator, six applications and their agents, and an outside data service.
**What:** the operator removes applications and cancels agents while other agents keep the broker as busy as they can. The same load is put on the version before the fix.
**Why:** an application is removed when it is no longer trusted. If being busy makes the removal fail, it can keep itself inside.
**How to run:** build `./bin/broker` and `./bin/awrit`, then `uv run --no-project tests/busy-database-waits/live.py container` (or `binary`). For the version before the fix, put its source in a folder, build `bin/broker` there and name the folder in `BUSY_BEFORE`.
**Expected:** with the fix, every removal and cancel works on the first try and nobody else waits long. Before the fix, most of them fail.

| Run | Removals: tries needed, 5 rounds | Cancels that worked on the first try | Agents' requests that failed | Longest wait, outside service | Longest wait, health check | File |
|---|---|---|---|---|---|---|
| Container, before the fix | 71, 65, 33, 47, 22 | 1 of 20 | 64,171 of 132,418 | 1.081 s | 3.122 s | [before-container.md](before-container.md) |
| Container, with the fix | 1, 1, 1, 1, 1 | 20 of 20 | 0 of 6,328 | 0.011 s | 0.020 s | [container.md](container.md) |
| Bare binary, before the fix | 63, 17, 1, 9, 23 | 0 of 20 | 143,513 of 290,594 | 2.824 s | 2.981 s | [before-binary.md](before-binary.md) |
| Bare binary, with the fix | 1, 1, 1, 1, 1 | 20 of 20 | 0 of 16,870 | 0.009 s | 0.008 s | [binary.md](binary.md) |

An agent also sent 20 copies of the same renewal at the same moment, for 200 tokens on an idle broker and 200 on a busy one. In both runs exactly one copy of each got a new token, and the other 7,600 were refused like any canceled token, each with its own audit entry.

With the fix, both runs passed 44 of 44 checks. Both are on commit 0ebe904. The runs before the fix fail on purpose: 11 of 25 and 13 of 25 checks passed. They made more requests because the operator had to keep trying, so they lasted longer. They were recorded before the test with the copies was added, so it is not in them.

**Known limits:** if another program holds the database file, a cancel still answers 503 at once. The agent is blocked until the broker restarts, and the operator repeats the cancel until it is saved. If a disk hangs in the middle of a write, that call waits until the disk answers, and so do renewals and releases queued behind it. If more work is waiting than the disk can do in 2 seconds, the requests at the back fail and have to be sent again. The hanging disk and too much waiting work are covered by the unit tests, not by these runs.

**On a slow disk:** the container test was also run once with the disk slowed to about 48 ms a save instead of 1 ms, on commit 0743b8f, shortly before the final version. All 5 removals and 20 cancels worked on the first try, with no server errors. The slowest removal took 3.687 s, which is over the test's limit of 3 s, so that check failed. It took 3.578 s before the last changes. That run is not in the files here.
