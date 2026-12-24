# No sign-up on a cancelled task: evidence

**Who:** an operator, applications and their agents, and an outside data service.
**What:** the operator cancels a task of one application. New agents then try to sign up on it, before and after a restart, and also at the very moment of the cancel. Another application has a task of the same name.
**Why:** before this change the broker said yes to such an agent and gave it a pass that never worked. The application believed a worker had started, and nothing told it why the work was not done.
**How to run:** `uv run --no-project tests/no-sign-up-on-cancelled-task/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** every agent of the cancelled task is turned away and told the reason, the other application notices nothing, and the log shows who was turned away.

| Run | Result | File |
|---|---|---|
| Container | 35 of 35 passed | [container.md](container.md) |
| Bare binary | 35 of 35 passed | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both modes) |
|---|---|---|---|
| C1 | Two apps with a task of the same name, and their agents, work | Operator, apps, agents, outside service | PASS |
| C2 | An agent invited before the cancel is refused, told why, and its invitation is not used up | Operator, agent | PASS |
| C3 | An agent invited after the cancel is refused in the same way | App, agent | PASS |
| C4 | The other app, and the app's other tasks, carry on | Agents, outside service | PASS |
| C5 | All of it holds after a restart | Agents, outside service | PASS |
| C6 | Tasks are cancelled while their agents are signing up: whoever slipped in is stopped, and the log and counters match | Operator, agents, outside service | PASS |
| C7 | A cancelled app gets the same answer, a removed app its old one | Operator, agents | PASS |
| C8 | Searching the log for the task finds the refusals, and the log is intact and holds no secret | Operator, auditor | PASS |

**How long C6 runs:** it cancels tasks until at least 50 agents got in and 50 were refused, so the speed of the machine does not decide the result. After 60 tasks it gives up and fails, and says so. In the container, 7 tasks were cancelled: 62 agents got in and 218 were refused. As a bare binary, 5 tasks: 54 got in and 146 were refused. In neither run was an agent refused by the last check, after its invitation was used up. An earlier run of 20 tasks had 3 of those among 689 refusals, and unit tests cover that moment.

**Does the test notice a broken broker?** While the fix was built, three brokers were broken on purpose and tested in a container. Each run failed:

| What was broken | Result | What C6 said |
|---|---|---|
| Sign-up does not look at cancels | 26 of 35 | gave up after 60 tasks: 2400 got in, 0 were refused |
| The last check comes after the success is logged | 32 of 35 | 97 successes in the log for 52 agents that got in |
| A cancel misses the agents that slipped in | 32 of 35 | 0 of 50 agents were stopped |

**What it does not notice:** a broker where only the last check is missing. That broker was tested too and passed 35 of 35: an agent the last check would have refused gets in instead, and is stopped at first use like the others that slipped in. Two unit tests in `internal/identity` do fail on that broker: `TestRegister_CanceledTaskAtTheLastCheck` for a cancelled task, and `TestRegister_RefusedAtTheLastCheckLeavesNothing` for a removed or narrowed app.

**Not shown live:** a cancel saved by a broker from before cancels named the app, and an invitation that names no app, which today's broker cannot make. Unit tests cover both.
