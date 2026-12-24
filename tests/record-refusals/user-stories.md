# Refusals are recorded, with a name: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

Two apps, "billing" and "shipping", each invite agents. The question in every story is what the operator can read in the audit log afterwards: who tried, which app, and why it was refused.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | R1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | R1 | VERIFIED 2026-12-23 (container run) |
| `uv` with Python 3 | Runs the test and the outside service | R1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- R1 [PRECONDITION] The broker is healthy. The operator registers both apps, each app signs in and an agent of each signs up, and the outside service serves both. No refusal is on the record.
- R2 [ACCEPTANCE] The operator tries to register apps the broker does not accept: an operator permission in the limit, a malformed permission, a bad name, a bad token lifetime. `awrit` shows the same answers as before. Each try leaves one entry with the operator, the app name and the reason.
- R3 [ACCEPTANCE] The operator tries to change billing in ways the broker does not accept, and to change an app that does not exist. Each try leaves one entry with the operator, the app and the reason. Billing's limit is unchanged.
- R4 [ACCEPTANCE] Billing's and shipping's agents are refused at sign-up: too much access, an operator permission, another task's name, a missing field, a wrong nonce, a bad key, a wrong signature. Each try leaves one entry that names the right app, and the operator finds one app's refusals with `awrit audit events --agent-id app:<id>`.
- R5 [ACCEPTANCE] The refusals did not use up the invitation: billing's agent asks again correctly, signs up, and the outside service serves it.
- R6 [ACCEPTANCE] An app sends a broken launch token request, and an app whose record is gone from the database asks for one. Both are refused as before and both leave one entry that names the app.
- R7 [ACCEPTANCE] A stranger sends made-up launch tokens and broken sign-ups. They are refused and add nothing to the log. A stranger who asks for a new app without signing in leaves only the `token_auth_failed` entry the broker already wrote for that before this change. (Corrected after the first run: the story first said that this adds nothing either.)
- R8 [ACCEPTANCE] After a restart every entry is still there and the log's fingerprints are intact. No launch token, app secret, app token or admin secret is in it.
