# Removing or cancelling works while the broker is busy: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is a small web service, separate from the broker, that hands out data only when the broker says the caller's token is good.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | B1 | VERIFIED 2026-12-23 |
| Compiled `./bin/broker`, `./bin/awrit` | Binary mode, operator tool | B1 | VERIFIED 2026-12-23 |
| `uv` with Python 3 and the `cryptography` package | Runs the agents, the test and the outside service | B1 | VERIFIED 2026-12-23 |

**Mode, every story:** container first, then compiled binary. B2 to B4 also run against the version before the fix, to show what changed.

- B1 [PRECONDITION] The broker is healthy. The operator registers an app that stays. Its agents sign up, and the outside service serves them.
- B2 [ACCEPTANCE] An app's agents renew and hand access on without a pause. While they do, the operator removes the app with `awrit app remove`. It works on the first try, every round, and the outside service refuses all of that app's agents.
- B3 [ACCEPTANCE] While other agents keep the broker just as busy, the operator cancels with `awrit revoke` at each level: token, agent, task and chain. Each works on the first try, and the outside service refuses the cancelled agent.
- B4 [ACCEPTANCE] During all of that, the outside service keeps asking the broker about a good token. It is served every time, and the longest wait is recorded. The health check answers too. An auditor searches the audit log with `awrit audit events` the whole time.
- B5 [ACCEPTANCE] After a broker restart, everything removed or cancelled in B2 and B3 is still refused, and the agent that was left alone is still served.
- B6 [ACCEPTANCE] Another program holds the broker's database, so a cancel really cannot be saved. `awrit revoke` says so (503) within 3 seconds, the token is blocked anyway, and the outside service is still answered about other tokens. When the database is free again the operator repeats the cancel and it works.
- B7 [ACCEPTANCE] An agent sends 20 copies of the same renewal at the same moment, each correctly signed, for 200 tokens in a row while the broker is idle and for 200 more while other agents keep it busy. Exactly one copy of each gets a new token. The other 19 get the answer that any canceled token gets, and the audit log has one entry for each of them.
