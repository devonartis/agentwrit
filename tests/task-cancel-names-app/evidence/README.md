# Cancelling a task names the app: evidence

**Who:** an operator, two applications and their agents, and an outside data service.
**What:** two applications, billing and shipping, each picked the same name for a task. The operator cancels billing's. Every agent of both is tried before and after, and again after a broker restart.
**Why:** if a cancel also hit the other application, stopping one team's faulty agent would shut down another team in the middle of its work, and an operator who fears that will hesitate in an emergency.
**How to run:** `uv run --no-project tests/task-cancel-names-app/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** a cancel without an application, or with a mistyped one, is refused and stops nobody. A cancel that names billing stops billing's agents on that task and nobody else.

| Run | Result | File |
|---|---|---|
| Container | 86 of 86 passed | [container.md](container.md) |
| Bare binary | 86 of 86 passed (run before sign-up on a cancelled task was refused; N7 then expected a 200) | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both modes) |
|---|---|---|---|
| N1 | Both apps and their agents work, on tasks of the same name | Operator, apps, agents, outside service | PASS |
| N2 | A cancel without the app is refused and stops nobody | Operator | PASS |
| N3 | A mistyped app is refused and stops nobody | Operator | PASS |
| N4 | Billing's agents stop at once, with everything they lent out | Operator, agents, outside service | PASS |
| N5 | Shipping's agents on the same task name carry on | Agents, outside service | PASS |
| N6 | Nobody can lend access to billing's cancelled task, and its other work goes on | Agents, outside service | PASS |
| N7 | All of it holds after a restart. Shipping's new agents work, and billing's cannot sign up on the cancelled task | Agents, outside service | PASS |
| N8 | The task of a removed app can be cancelled | Operator, outside service | PASS |
| N9 | The audit log names the app and the task | Operator | PASS |

**Not shown live:** cancels saved, and tokens issued, by a broker from before this change, and a cancel while the database is slow or failing. Unit tests cover them. In N8 shipping's agent is already stopped because its app was removed; the story shows that the cancel is accepted.
