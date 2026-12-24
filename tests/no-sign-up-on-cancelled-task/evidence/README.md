# No sign-up on a cancelled task: evidence

**Who:** an operator, applications and their agents, and an outside data service.
**What:** the operator cancels a task of one application. New agents then try to sign up on it, before and after a restart, and also at the very moment of the cancel. Another application has a task of the same name.
**Why:** before this change the broker said yes to such an agent and gave it a pass that never worked. The application believed a worker had started, and nothing told it why the work was not done.
**How to run:** `uv run --no-project tests/no-sign-up-on-cancelled-task/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** every agent of the cancelled task is turned away and told the reason, the other application notices nothing, and the log shows who was turned away.

| Run | Result | File |
|---|---|---|
| Container | 35 of 35 passed | [container.md](container.md) |
| Bare binary | not run yet | |

| Story | What it shows | Persona | Verdict (container) |
|---|---|---|---|
| C1 | Two apps with a task of the same name, and their agents, work | Operator, apps, agents, outside service | PASS |
| C2 | An agent invited before the cancel is refused, told why, and its invitation is not used up | Operator, agent | PASS |
| C3 | An agent invited after the cancel is refused in the same way | App, agent | PASS |
| C4 | The other app, and the app's other tasks, carry on | Agents, outside service | PASS |
| C5 | All of it holds after a restart | Agents, outside service | PASS |
| C6 | 20 tasks are cancelled during 800 sign-ups: whoever slipped in is stopped, and the log and counters match | Operator, agents, outside service | PASS |
| C7 | A cancelled app gets the same answer, a removed app its old one | Operator, agents | PASS |
| C8 | Searching the log for the task finds the refusals, and the log is intact and holds no secret | Operator, auditor | PASS |

**What C6 also shows:** 3 of the 689 refused agents were refused by the last check, after their invitation was used up. The cancel had arrived while they were signing up.

**Not shown live:** a cancel saved by a broker from before cancels named the app, and an invitation that names no app, which today's broker cannot make. Unit tests cover both.
