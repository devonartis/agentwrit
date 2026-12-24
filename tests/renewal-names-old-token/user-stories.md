# A renewal names the token it replaced: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good, and notes the serial number of each token it served.

Every token has a serial number. It identifies the token but does not work as one. An agent swaps its token for a new one every few minutes, so one piece of work is done with many tokens.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | T1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | T1 | VERIFIED 2026-12-23 (container run; `./bin/broker` not yet) |
| `uv` with Python 3 | Runs the test and the outside service | T1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- T1 [PRECONDITION] The broker is healthy. The operator registers an app, the app starts two agents on the same task, and the outside service serves both. The app, task and orchestrator names hold the words "secret" and "password", which the log hides text after.
- T2 [ACCEPTANCE] One agent renews three times and uses each token at the outside service. The other renews twice in between. The answers agents get look as before.
- T3 [ACCEPTANCE] The operator reads the log with `awrit audit events` only. Starting at the agent's sign-up and going from old to new, they reach the token the agent holds now, for each agent, and the two never mix.
- T4 [ACCEPTANCE] The outside service gives the operator the serial numbers it noted. The operator finds each one in the right agent's history, in the order they were used.
- T5 [ACCEPTANCE] Renewals are refused for different reasons: no signature, a stranger's signature, an already replaced token, the wrong way of presenting it, a token lent by another agent, an app's own token, a session at its end. For each, the log gives the reason and names the token that was tried, and hides neither.
- T6 [ACCEPTANCE] Someone changes the serial number inside a token to another agent's. The renewal is refused, and the log does not repeat the made-up claim.
- T7 [ACCEPTANCE] The broker restarts and the agent renews again. The history still runs from sign-up to the newest token.
- T8 [ACCEPTANCE] None of the tokens used in the test can be found in the log.
