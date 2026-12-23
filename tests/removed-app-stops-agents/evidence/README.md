# Removing an app also stops its agents: evidence

**Who:** an operator, three applications and their agents, and an outside data service.
**What:** the operator removes an application. Its agents, and every agent they passed access to, are tried again before and after a broker restart.
**Why:** an application is removed when it is no longer trusted. If its agents carried on, someone we just shut out would still be reading data.
**How to run:** `uv run --no-project tests/removed-app-stops-agents/live.py container` (or `binary`, after building `./bin/broker`, `./bin/awrit`, `./bin/edsign`). For the upgrade story, build a broker from the earlier version and name it in `REMOVEDAGENTS_OLD_BROKER` for the binary run.
**Expected:** the removed app's agents are refused everywhere, the other app's agents notice nothing, and cancelling a single token reminds the operator what it does not stop.

| Run | Result | File |
|---|---|---|
| Container | 49 of 49 passed | [container.md](container.md) |
| Bare binary, started on the earlier version to check an agent from before the upgrade | 53 of 53 passed | [binary.md](binary.md) |

Both runs name commit bb9e1bc. They ran on that commit plus the small follow-up saved together with these files (the message after `awrit app remove`, one docs row and one code comment).

**Known limit, shown in the binary run (A8):** an agent that signed up on the earlier version is not stopped when its app is removed. The operator stops it by cancelling the agent.
