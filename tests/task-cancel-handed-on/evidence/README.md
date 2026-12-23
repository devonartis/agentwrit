# Cancelling a task also stops access handed on to its agents: evidence

**Who:** an operator, an application and its agents, and an outside data service.
**What:** agents lend each other access to get work done. The operator cancels one task. Every agent, with its own access and with everything it borrowed, is tried again before and after a broker restart.
**Why:** a task is cancelled when something has gone wrong with it. If its agents kept borrowed access, the operator would believe the problem is stopped while it is still reading data.
**How to run:** `uv run --no-project tests/task-cancel-handed-on/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** the cancelled task's agents are refused everywhere, nobody can lend them access again, and the other tasks carry on.

| Run | Result | File |
|---|---|---|
| Container | 64 of 64 passed | [container.md](container.md) |
| Bare binary | Not run yet. Both modes run on the final code, just before merging | |

| Story | What it shows | Persona | Verdict (container) |
|---|---|---|---|
| T1 | The app and its agents work | Operator, app, agents | PASS |
| T2 | Everyone is served before any cancel | Agents, outside service | PASS |
| T3 | A task cancel stops its agents' own, borrowed and lent access | Operator, agents, outside service | PASS |
| T4 | Nobody can hand access to the cancelled task | Agent | PASS |
| T5 | The other tasks carry on | Agents, outside service | PASS |
| T6 | Cancelling the giver's task stops what it gave | Operator, agents, outside service | PASS |
| T7 | All of it holds after a restart | Operator, agents, outside service | PASS |
| T8 | The audit log has the cancel, the refusals and their reason | Operator | PASS |

**Older wording in this run:** the sentence shown for a refused hand-on was made more exact after it. The run on the final code replaces this file.

**Not shown live:** tokens issued by a broker from before this change. They have the same content as today's, and unit tests check the rule on that content.
