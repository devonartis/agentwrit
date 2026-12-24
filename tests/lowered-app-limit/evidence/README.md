# A lowered app limit reaches running agents: evidence

**Who:** an operator, two applications with agents that are already running, and an outside data service.
**What:** the operator takes a permission away from one application, then shortens how long its agents' tokens last. The agents carry on: they renew, and they hand access to each other.
**Why:** if running agents keep a permission the operator took away, the operator believes something is closed while it is still open.
**How to run:** `uv run --no-project tests/lowered-app-limit/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** nothing above the new limit is renewed or handed on, everything inside it keeps working, and the log says who was refused.

| Run | Result | File |
|---|---|---|
| Container | 47 of 47 passed | [container.md](container.md) |
| Bare binary | not run yet | |

After the run, the `|` signs inside one long table row of `container.md` were escaped so that the table displays correctly. Nothing else in it was changed.

| Story | What it shows | Persona | Verdict (container) |
|---|---|---|---|
| A1 | Both apps, their agents and the outside service work before the change | Operator, apps, agents, outside service | PASS |
| A2 | A running agent cannot renew above the lowered limit; its current token works until it ends | Operator, agent, outside service | PASS |
| A3 | It cannot hand on what is above the limit, and still can hand on what is inside it | Agents, outside service | PASS |
| A4 | An agent inside the limit and the other app's agent renew as before | Agents, outside service | PASS |
| A5 | A shorter lifetime applies to the next token of a running agent | Operator, agents, outside service | PASS |
| A6 | One entry for each refusal, found by the agent and by the app | Operator | PASS |
| A7 | The lowered limit holds after a restart | Operator, agent | PASS |
| A8 | The refused agent registers again within the new limit and works | Agent, outside service | PASS |
| A9 | When the limit is raised again, the old token renews; no secret is in the log | Operator, agent, outside service | PASS |

**Not shown live:** a limit lowered in the middle of a renewal, a database that fails during the check, a removed app, and tokens that name no app. Unit tests cover them.
