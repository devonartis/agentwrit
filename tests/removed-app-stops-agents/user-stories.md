# Removing an app also stops its agents: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

This replaces one line of the earlier `tests/removed-app/` stories (R7), where an agent of a removed app kept working on purpose.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | A1 | VERIFIED 2026-12-23 |
| Compiled `./bin/broker`, `./bin/awrit`, `./bin/edsign` | Binary mode, operator tool, agent signatures | A1 | VERIFIED 2026-12-23 |
| `uv` with Python 3 | Runs the test and the outside service | A1 | VERIFIED 2026-12-23 |

**Mode, every story:** container first, then compiled binary. A8 is binary only.

- A1 [PRECONDITION] The broker is healthy. The operator registers three apps: "leaving", "staying" and "later". Each signs in and starts its agents.
- A2 [ACCEPTANCE] Before removal, an agent of "leaving" renews, hands access to a second agent, and that one hands it to a third. The outside service serves all of them and sees which app each came from, also on the renewed and handed-on tokens.
- A3 [ACCEPTANCE] The operator removes "leaving" with `awrit app remove`. At once the outside service refuses its agent and both handed-on tokens, and the agents can no longer renew or hand access on (401).
- A4 [ACCEPTANCE] The agent of "staying" is not affected: it is served, it renews, it hands access on.
- A5 [ACCEPTANCE] After a broker restart everything in A3 is still refused, and the agent of "staying" is still served and renews.
- A6 [ACCEPTANCE] The agent of "later" signed up before that restart. It still works after it. The operator then removes "later", and the agent is refused.
- A7 [ACCEPTANCE] The operator cancels a single token with `awrit revoke --level token`. That token stops, the token handed on from it keeps working, and awrit prints a reminder of both facts and of `--level agent`. With `--json` the output is only JSON. The other levels print no reminder.
- A8 [ACCEPTANCE] An agent that signed up on the earlier version carries no app name. After the upgrade, removing its app does not stop it (a known limit); cancelling the agent does.
- A9 [ACCEPTANCE] The audit log shows the removal, and each later attempt by the stopped agents under the agent's own name.
