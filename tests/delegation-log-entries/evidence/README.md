# What the audit log says about a hand-off: evidence

**Who:** an operator, an application and its three agents, and an outside data service.
**What:** agents lend each other access to get work done. The operator reads in the log who lent what to whom, for which tasks and for how long, then cancels one task and looks for anyone who keeps trying.
**Why:** after an incident the log is all there is. If it leaves out who lent the access, or hides later tries under another task's name, the operator closes the case while someone is still at the door.
**How to run:** `uv run --no-project tests/delegation-log-entries/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** one entry for each hand-off, complete and found from either agent. A search for the cancelled task finds every later try at the broker, also after a restart.

| Run | Result | File |
|---|---|---|
| Container | 42 of 42 passed | [container.md](container.md) |
| Bare binary | 42 of 42 passed | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both runs) |
|---|---|---|---|
| L1 | The app and its agents work | Operator, app, agents, outside service | PASS |
| L2 | One entry says who, what, for which tasks, how long was asked for and given | Agents, operator, outside service | PASS |
| L3 | The entry is found by the giver and by the receiver | Operator | PASS |
| L4 | The same for a second step, with no time asked for; the token is cancelled by the ID in the entry | Agents, operator, outside service | PASS |
| L5 | A search for the cancelled task finds a later try with lent access | Operator, agents, outside service | PASS |
| L6 | A caller cannot put its try under a task it makes up | Agent, operator | PASS |
| L7 | All of it holds after a restart | Operator, agent | PASS |

**Not shown live:** a giver whose token runs out during its own request, a cancel that lands during a renewal, and entries saved by an earlier version. Unit tests cover them.
