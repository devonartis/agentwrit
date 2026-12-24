# Cancelling a task also stops access handed on to its agents: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

Each agent works on its own task. "Lead" hands access to "helper", and "helper" hands it to "reviewer". "Lead" also hands access to "backup".

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | T1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | T1 | VERIFIED 2026-12-23 (container and binary runs) |
| `uv` with Python 3 | Runs the test and the outside service | T1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- T1 [PRECONDITION] The broker is healthy. The operator registers an app, the app signs in and starts its agents, each on its own task.
- T2 [ACCEPTANCE] Before any cancel, the outside service serves every agent, with its own token and with every handed-on token.
- T3 [ACCEPTANCE] The operator cancels the helper's task with `awrit revoke --level task --app`. At once the outside service refuses the helper's own token, the token it was handed, and the token it handed to the reviewer. Those tokens can no longer renew or hand access on (401).
- T4 [ACCEPTANCE] The lead tries to hand access to the helper again, and to a second agent on the cancelled task. Both are refused (403) with a plain sentence, and no token is given out.
- T5 [ACCEPTANCE] Everyone else carries on: the lead is served and renews, the backup is served with what it was handed, the reviewer is served with its own token, and the lead hands the work to the reviewer directly.
- T6 [ACCEPTANCE] In another pair, the operator cancels the giver's task. The giver and what it handed on are refused; the receiver's own token still works.
- T7 [ACCEPTANCE] After a broker restart, everything refused in T3 is still refused and the lead is still served. A new agent on the cancelled task cannot sign up (403) and is told why; new agents on other tasks sign up and hand access on. A cancel made after the restart stops a token handed on before it.
- T8 [ACCEPTANCE] The audit log shows the cancel, the refused hand-ons with the reason under the lead's name, and the stopped agents' later attempts.
