# Refusals are recorded, with a name: evidence

**Who:** an operator, three applications and their agents, an outside data service, and a stranger.
**What:** each of them asks for something the broker must refuse. The operator then reads the audit log to find out who tried, which application it was and why it was refused.
**Why:** someone who tries to give an application the operator's powers, or an agent that reaches for too much, is an early warning. If the log is silent, or says only that somebody was refused, the warning is lost and nobody knows whom to ask.
**How to run:** `uv run --no-project tests/record-refusals/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** every refusal by someone the broker can name leaves exactly one entry with the name, the application and the reason. A stranger's made-up sign-ups leave none.

| Run | Result | File |
|---|---|---|
| Container | 72 of 72 passed | [container.md](container.md) |
| Bare binary | 72 of 72 passed | [binary.md](binary.md) |

The first container run gave 70 of 71. The failing row expected a request for a new app without signing in to leave no entry; the broker already recorded that as `token_auth_failed` before this change. The story and the row were corrected, the broker was not changed.

| Story | What it shows | Persona | Verdict (both runs) |
|---|---|---|---|
| R1 | Both apps and their agents work, and nothing is refused | Operator, apps, agents, outside service | PASS |
| R2 | A refused new app is recorded with the operator, the name and the reason | Operator | PASS |
| R3 | A refused change to an app is recorded the same way, and changes nothing | Operator | PASS |
| R4 | A refused sign-up names the app whose agent it was | Agents, operator | PASS |
| R5 | A refusal does not cost the agent its invitation | Agent, outside service | PASS |
| R6 | An app's broken request, and an app without a record, are recorded | Apps, operator | PASS |
| R7 | Made-up sign-ups add nothing to the log | Stranger | PASS |
| R8 | The entries survive a restart, the log is intact and holds no secret | Operator, auditor | PASS |

**Not shown live:** an app that cannot be looked up because the database does not answer, a removed or narrowed app at sign-up, and a launch token that expired unused. Unit tests cover them.
