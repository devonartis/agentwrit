# A refused sign-up leaves nothing: evidence

**Who:** an operator, applications with many agents, and an outside data service.
**What:** while an application's agents are signing up, the operator removes the application or takes a permission away from it. Some agents get in just before, the others are refused. We compare what each agent was told with what the log and the counters say.
**Why:** the log is where the operator looks to learn who came in. Before this change it could say that an agent of a removed application came in although the agent had been turned away.
**How to run:** `uv run --no-project tests/refused-sign-up-leaves-nothing/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** the numbers agree exactly: one success for each agent that got in, one refusal for each agent turned away.

| Run | Result | File |
|---|---|---|
| Container | 36 of 36 passed | [container.md](container.md) |
| Bare binary | 36 of 36 passed | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both runs) |
|---|---|---|---|
| S1 | An app and its agent work | Operator, app, agent, outside service | PASS |
| S2 | A sign-up that succeeds leaves the same entries and counts as before | Agent, operator | PASS |
| S3 | An app is removed during 1,200 sign-ups: the log and the counters match what each agent was told | Operator, apps, agents | PASS |
| S4 | Agents that got in just before the removal are stopped by it | Agents, outside service | PASS |
| S5 | The same when a permission is taken away, and the app can go on within its new limit | Operator, apps, agents, outside service | PASS |
| S6 | It holds after a restart, the log is intact and holds no secret | Operator, auditor | PASS |

**What the numbers also show:** in the container, 55 of the 454 agents that got in before a removal, and 63 of the 445 before a narrowing, have a success entry that comes after the operator's change in the log. The broker had accepted them before the change and wrote the entry a moment later. The removed ones are stopped all the same (S4). As a bare binary, 7 of the 653 agents refused at a narrowing had already used up their invitation: the last check caught those, and they left no success either.

**Earlier runs.** The same test on the broker before the change failed: 7 agents got in and the log named 14. The first run after the change stopped on a fault in the test's own outside service. The second gave 34 of 36, because it waited for refusals at a moment that is now too short to hit reliably; the story was corrected and the broker was not changed. A later run on a busy machine also gave 34 of 36: the test had measured once when to send the agents, and all 2,400 came too late.

**How the test finds the moment.** Each application now corrects when the next one's agents are sent. The test uses at least 20 applications and goes on until 50 agents got in, 50 were refused and one application had both; after 60 it gives up and says so. Started on purpose 3 seconds too early and 3 seconds too late, it found the moment within 15 applications and passed 36 of 36 both times.

**Does the test still notice the fault?** Yes. We ran it once in a container on a throwaway copy of the broker with the last check of the application moved back behind the success entries. It failed, 28 of 36: 339 agents got in and the log named 459 when applications were removed, 402 and 525 when a permission was taken away.

**Not shown live:** a token that cannot be made, and a change that arrives exactly while a success is being written. Unit tests cover them.
