# A lowered app limit reaches running agents: stories

The operator uses `awrit`. The apps and their agents use HTTP. The outside consumer is a small web service, separate from the broker, that asks the broker who is calling. It hands out data to a caller that may read, and accepts changes only from a caller that may write.

App "reports" may read and write. It has three agents that are already running: "editor" may read and write, "reader" may only read, and "helper" may only read. App "other" has one agent that may read and write.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | A1 | VERIFIED (container run, 2026-12-23) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | A1 | VERIFIED (container run, 2026-12-23) |
| `uv` with Python 3 | Runs the test and the outside service | A1 | VERIFIED (container run, 2026-12-23) |

**Mode, every story:** container first, then compiled binary.

- A1 [PRECONDITION] The broker is healthy. The operator registers both apps, their agents sign up, and the outside service lets each agent do what it may. The editor renews its token and hands write access to the helper, so both work before the change.
- A2 [ACCEPTANCE] The operator lowers "reports" to reading only. The editor, which was already running, tries to renew: refused, and told to register again. The answer does not say what the limit is. The outside service still accepts the editor's current token until it runs out.
- A3 [ACCEPTANCE] The editor tries to hand write access to the helper, and to an agent that signed up after the change: both refused. It can still hand on reading, and the outside service lets the receiver read but not write.
- A4 [ACCEPTANCE] The reader, which is inside the new limit, renews as before and the outside service serves it. So does the agent of the other app, with writing.
- A5 [ACCEPTANCE] The operator shortens the app's token lifetime to 60 seconds. The reader renews and gets 60 seconds instead of 300. It hands on access and asks for 300 seconds: the receiver gets no more than 60. Neither is refused.
- A6 [ACCEPTANCE] The operator reads the log: one entry for each refusal, with the agent, the app, the token's ID and the reason. A search by the agent finds them, and so does a search by the app. No token is in the log.
- A7 [ACCEPTANCE] The broker restarts. The editor's token is still refused a renewal.
- A8 [ACCEPTANCE] The editor registers again with a new invitation inside the new limit, and the outside service serves it.
- A9 [ACCEPTANCE] The operator allows writing again. The editor's old token, which was never cancelled, renews.

**Not shown live:** a limit lowered in the middle of a renewal, a database that fails during the check, and tokens that name no app. Unit tests cover them.
