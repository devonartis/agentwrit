# P0-4 — Only Agent Tokens Can Be Renewed: Live Test Evidence

**Date:** 2026-12-15 / 16
**Branch:** `fix/p0-4-admin-app-renewal` · **Commit under test:** `651e7c8`
**Stories:** `../user-stories.md`
**Modes:** container first (`./scripts/stack_up.sh`), bare binary second (`./bin/broker`). Container mode is **blocked**: Docker could not pull the pinned builder image because the macOS keychain was locked in the test session (see PC2). The bare-binary run was done in full.
**Python package:** `agentwrit` 0.3.0 from the public index.

## Story Results

| Story | Description | Persona | Tool | Container | Bare binary |
|---|---|---|---|---|---|
| P04-PC1 | Compiled binaries and host tools | Developer | go build, shell | PASS (once) | PASS (once) |
| P04-PC2 | Container broker up, fresh state | Developer | docker compose | BLOCKED (keychain) | n/a |
| P04-PC3 | Bare broker up, fresh state | Developer | ./bin/broker | n/a | PASS |
| P04-PC4 | Published Python package installs | Developer | pip | PASS (once) | PASS (once) |
| P04-PC5 | awrit reaches broker, app registered | Operator | awrit | NOT RUN | PASS |
| P04-S1 | Operator and app tokens refused at renewal | Security Reviewer | curl | NOT RUN | PASS |
| P04-S2 | Refused renewal does not cancel the token | Security Reviewer | curl | NOT RUN | PASS |
| P04-S3 | Stolen operator token dies on time | Security Reviewer | curl | NOT RUN | PASS |
| P04-S4 | Seed operator token refused | Security Reviewer | curl | NOT RUN | PASS |
| P04-S5 | Refusal in the audit log with its owner | Operator | awrit | NOT RUN | PASS |
| P04-S6 | Operator keeps working across lifetimes | Operator | awrit | NOT RUN | PASS |
| P04-S7 | App signs in again after expiry | App | curl | NOT RUN | PASS |
| P04-S8 | SDK agent renews; outside service accepts | Developer | Python SDK | NOT RUN | PASS |
| Regression | Core contract; sec-l2b integration; regression runners | Developer | scripts | NOT RUN | core contract PASS, sec-l2b PASS; regression gate ran 0 tracked runners (not a pass, see file) |

## Open Issues

1. **Container mode not yet run.** Blocked by the locked macOS keychain (Docker Desktop's credential helper). Unlock it and re-run PC2, PC5 and S1 to S8 in container mode.
2. **Known gap, belongs to P0-6:** an operator or app token can delegate its permissions to an agent (`POST /v1/delegate`), and that agent-owned token renews. Proven live in `known-gap-delegation.md`. P0-6 AC-02 ("Only an agent may delegate") closes it.
3. **No tracked regression runners exist** (`./scripts/gates.sh regression` skips every folder on this branch and on `develop`). See `regression.md`.
4. **Go 1.26.11 standard library vulnerabilities** (GO-2026-7049, -7051, -7052, fixed in 1.26.12) make the `govulncheck` gate fail on this branch and on `develop`; not caused by P0-4. Filed as devonartis/agentwrit#102.
