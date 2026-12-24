# Cancelling a task names the app: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

Two apps, "billing" and "shipping", each picked the same name for one of their tasks. In each app a "lead" works on the shared task name and hands access to a "helper" on another task.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | N1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | N1 | VERIFIED 2026-12-23 (container and binary runs) |
| `uv` with Python 3 | Runs the test and the outside service | N1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- N1 [PRECONDITION] The broker is healthy. The operator registers both apps, each app signs in and starts its agents, and the outside service serves every agent, with its own token and with every handed-on token.
- N2 [ACCEPTANCE] The operator cancels the shared task name without naming an app. `awrit` refuses and says what to add. An old script that calls the broker directly is refused too (400) with the same advice. Nobody is stopped.
- N3 [ACCEPTANCE] The operator mistypes the app. The cancel is refused (404) and says the app is not known. Naming an app for another level is refused as well. Nobody is stopped.
- N4 [ACCEPTANCE] The operator cancels the task for billing with `awrit revoke --level task --app`. The answer names the app. At once the outside service refuses billing's lead and everything the lead handed on, and those tokens can no longer renew or hand access on (401).
- N5 [ACCEPTANCE] Shipping's agents on the same task name carry on: the outside service serves them and what they handed on, they renew, and they hand access on again.
- N6 [ACCEPTANCE] Inside billing nobody can hand access to an agent on the cancelled task (403). Billing's other agents keep working.
- N7 [ACCEPTANCE] After a broker restart, billing's agents are still refused and shipping's are still served. A new shipping agent on that task name works and can be handed access. A new billing agent on it cannot sign up (403) and is told why.
- N8 [ACCEPTANCE] The operator removes shipping and then cancels its task. The cancel is accepted, although the app is gone.
- N9 [ACCEPTANCE] The audit log shows each cancel once, with the task and the app, and nothing for the refused ones.
