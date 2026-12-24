# A refused sign-up leaves nothing: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

An app invites many agents. While they are signing up, the operator removes the app, or takes a permission away from it. Some agents get in just before, the others are refused. The question is whether the log and the counters tell exactly that.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | S1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | S1 | VERIFIED 2026-12-23 (container run) |
| `uv` with Python 3 | Runs the test and the outside service | S1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- S1 [PRECONDITION] The broker is healthy. An app signs in, its agent signs up, and the outside service serves the agent.
- S2 [ACCEPTANCE] A sign-up that succeeds leaves what it always left: `agent_registered`, then `token_issued`, with the same text, and one success in each counter.
- S3 [ACCEPTANCE] The operator removes an app while its agents are signing up. This is repeated with at least 20 new apps, and on until at least 50 agents got in and 50 were refused, so that agents are caught at every stage of signing up. After 60 apps the test gives up and says so. For every app: as many agents in the log and in the counters as got a token, and one refusal in the log for each refused agent, naming the app. The refused agents get the same answer as before. (Corrected after the first run: the story first asked to go on until some agents were refused after their invitation was used up. With the change that moment is so short that it did not happen once in 7,200 sign-ups. A unit test covers it.)
- S4 [ACCEPTANCE] Agents that got in just before the removal are stopped by it: the outside service refuses every one of them.
- S5 [ACCEPTANCE] The operator takes a permission away from an app while its agents are signing up with that permission. The log and the counters add up in the same way. Afterwards the app's agents can still sign up within the new limit, and the outside service serves them.
- S6 [ACCEPTANCE] After a restart the agents of the removed apps are still refused, the entries are all there and the log's fingerprints are intact. No launch token, app secret, agent token or admin secret is in it.
