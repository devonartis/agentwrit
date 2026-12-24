# No sign-up on a cancelled task: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

Two apps, "billing" and "shipping", each picked the same name for one of their tasks. An app invites an agent with a launch token that works once. The agent then signs up with it.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | C1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | C1 | VERIFIED 2026-12-23 (container run) |
| `uv` with Python 3 | Runs the test and the outside service | C1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- C1 [PRECONDITION] The broker is healthy. Both apps sign in, an agent of each signs up on the shared task name, and the outside service serves both.
- C2 [ACCEPTANCE] The operator cancels billing's task. An agent that billing had already invited signs up: refused (403) with a plain sentence that says why, and no token. The invitation is not used up: a second try gets the same sentence, not "already used".
- C3 [ACCEPTANCE] Billing invites a new agent to the cancelled task. Its sign-up is refused in the same way.
- C4 [ACCEPTANCE] Everyone else carries on: a shipping agent signs up on the same task name, a billing agent signs up on another task, and the outside service serves both.
- C5 [ACCEPTANCE] After a broker restart the answers of C3 and C4 are the same.
- C6 [ACCEPTANCE] The operator cancels a task while its agents are signing up. This is repeated with new tasks until at least 50 agents got in and 50 were refused, at most 60 times. Every agent either gets in or is refused with the same sentence. The outside service refuses every agent that got in. The log and the counters hold one success for each agent that got in and one refusal for each refused agent.
- C7 [ACCEPTANCE] The operator cancels a whole app without removing it: its invited agent is refused with the same sentence. The operator removes an app: its invited agent gets the same answer as before this change (401, the app was removed).
- C8 [ACCEPTANCE] The operator searches the log for the cancelled task and finds the refused sign-ups, with the app's name and the reason. The log's fingerprints are intact, and no launch token, app secret, agent token or admin secret is in it.
