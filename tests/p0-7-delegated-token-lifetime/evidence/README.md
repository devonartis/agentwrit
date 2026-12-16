# P0-7 evidence — a handed-on token never outlives its source

Build: branch `fix/p0-7-delegated-token-lifetime`, commit `f2c4567`. Run 16 Dec 2026, container mode first, then bare binary.

| Story | What it proves | Persona | Tool | Container | Bare binary |
|---|---|---|---|---|---|
| PC1 | Binaries built from this branch; host tools present | Developer | shell | PASS (once) | — |
| PC2 | Container broker up, fresh state, image built from this branch | Developer | Docker | PASS | — |
| PC3 | Bare broker up, fresh state | Developer | `./bin/broker` | — | PASS (test mistake noted: a stray second start, cleaned up) |
| PC4 | Published Python package installs (agentwrit 0.3.0, Python 3.13.5) | Developer | pip | PASS (once) | — |
| PC5 | Operator registers the app (`read:data:*`) | Operator | `awrit` | PASS | PASS |
| S1 | Asked for a day, a 60-second agent's handed-on token gets 60 s or less | Security Reviewer | curl | PASS | PASS |
| S2 | A shorter lifetime is given as asked | Developer | curl | PASS | PASS |
| S3 | The default lifetime is also cut to what is left | Developer | curl | PASS | PASS |
| S4 | A chain of three ends with the first token | Security Reviewer | curl | PASS | PASS |
| S5 | No handing access to oneself | Security Reviewer | curl | PASS (first attempt was a test-helper mistake, HTTP 429; re-run) | PASS |
| S6 | No passing access in a circle | Security Reviewer | curl | PASS | PASS |
| S7 | A handed-on token cannot be renewed and is not cancelled by the refusal | Security Reviewer | curl | PASS | PASS |
| S8 | Long work continues: the giver renews its own token and delegates again | Developer | curl | PASS | PASS |
| S9 | The refused self-delegation is in the audit log, against the agent | Operator | `awrit` | PASS | PASS |
| S10 | An outside Python service refuses the handed-on token once its source has ended | Developer + outside service | `agentwrit` package | PASS | PASS |
| Regression | Core contract, sec-l2b, chain cancel reaches a shortened token, P0-4 S1/S8, P0-6 S1/S9 | Developer, Security Reviewer, Operator | mixed | (covered by S1–S10) | PASS |

## Open issues

- None from the run. Two test mistakes are recorded in their files (S5 helper signing in too often; PC3 stray second broker start) and did not change any result.
- Note: a revoked token sent to `/v1/token/renew` gets `401 token verification failed` from the live broker (the generic answer sec-l2b requires), while the unit-test broker gives the middleware's `403 token has been revoked`. Both refuse; not part of this fix.
