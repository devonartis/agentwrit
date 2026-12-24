# What the audit log says about a hand-off: stories

The operator uses `awrit`. The app and its agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

One app has three agents, each on its own task: "lead", "helper" and "clerk". The lead hands access to the helper, and the helper hands it on to the clerk.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | L1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | L1 | VERIFIED 2026-12-23 (container run); `./bin/broker` NOT VERIFIED, binary mode not run yet |
| `uv` with Python 3 | Runs the test and the outside service | L1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- L1 [PRECONDITION] The broker is healthy. The operator registers the app, the app signs in and starts its three agents, and the outside service serves each of them.
- L2 [ACCEPTANCE] The lead asks for a day of access for the helper and the helper gets only what the lead has left. The outside service serves the helper with it. The operator finds one entry, which says who gave what to whom, for which tasks, how long was asked for and how long was given. The time given is the time the agent was told. The entry also has the ID of the new token and of the token it was made from, never a token itself.
- L3 [ACCEPTANCE] The operator searches by the lead (giver) and by the helper (receiver). Both searches find that same entry. A search by the clerk does not.
- L4 [ACCEPTANCE] The helper hands the access on to the clerk without naming a time. The entry shows that none was asked for and that the default was given, and names the helper's and the clerk's tasks. A search by the helper now finds both hand-offs. The operator takes the new token's ID from the entry and cancels just that token: the outside service refuses it, and still serves the helper.
- L5 [ACCEPTANCE] The operator cancels the helper's task. The outside service refuses the handed-on tokens. The clerk tries to renew with one. A search for the cancelled task finds that try, once. A search for the lead's task still finds it, and so does a search by the clerk.
- L6 [ACCEPTANCE] A caller with a refused token puts text that looks like a cancelled task in the web address. A search for that made-up task finds nothing.
- L7 [ACCEPTANCE] After a broker restart all these searches give the same entries, and a new try by the clerk is found under the cancelled task too.

**Not shown live:** a giver whose token runs out during its own request. The broker refuses expired tokens before that point, so it needs a request in the token's last second. Unit tests cover it.
