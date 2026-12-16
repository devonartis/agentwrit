# P0-4 — Only Agent Tokens Can Be Renewed: Live Test Evidence

**Date:** 2026-12-15 / 16
**Branch:** `fix/p0-4-admin-app-renewal` · **Code under test:** commit `651e7c8` (later commits add evidence only)
**Stories:** `../user-stories.md`
**Modes:** bare binary (`./bin/broker`) and container (`./scripts/stack_up.sh`). The bare-binary pass ran first this time: the first container attempt was blocked because Docker Desktop's credential helper needed the locked macOS keychain even for public images (PC2). It was re-run with a scratch Docker config whose credential helper stores and finds nothing, so the public images were pulled anonymously.
**Python package:** `agentwrit` 0.3.0 from the public index.

## Story Results

| Story | Description | Persona | Tool | Container | Bare binary |
|---|---|---|---|---|---|
| P04-PC1 | Compiled binaries and host tools | Developer | go build, shell | PASS (once) | PASS (once) |
| P04-PC2 | Container broker up, fresh state | Developer | docker compose | PASS (second attempt) | n/a |
| P04-PC3 | Bare broker up, fresh state | Developer | ./bin/broker | n/a | PASS |
| P04-PC4 | Published Python package installs | Developer | pip | PASS (once) | PASS (once) |
| P04-PC5 | awrit reaches broker, app registered | Operator | awrit | PASS | PASS |
| P04-S1 | Operator and app tokens refused at renewal | Security Reviewer | curl | PASS | PASS |
| P04-S2 | Refused renewal does not cancel the token | Security Reviewer | curl | PASS | PASS |
| P04-S3 | Stolen operator token dies on time | Security Reviewer | curl | PASS | PASS |
| P04-S4 | Seed operator token refused | Security Reviewer | curl | PASS | PASS |
| P04-S5 | Refusal in the audit log with its owner | Operator | awrit | PASS | PASS |
| P04-S6 | Operator keeps working across lifetimes | Operator | awrit | PASS | PASS |
| P04-S7 | App signs in again after expiry | App | curl | PASS | PASS |
| P04-S8 | SDK agent renews; outside service accepts | Developer | Python SDK | PASS | PASS |
| Regression | Core contract; sec-l2b integration | Developer | scripts | PASS | PASS |
| Go 1.26.12 | Bump added to this PR (owner, 16 Dec): gates, govulncheck, rebuild, core contract, S1, S8 agent | Developer | gates, docker, curl, SDK | PASS (`go-1-26-12-recheck.md`) | gates PASS |

## Open Issues

1. **Known gap, belongs to P0-6:** an operator or app token can delegate its permissions to an agent (`POST /v1/delegate`), and that agent-owned token renews. Proven live in `known-gap-delegation.md`. P0-6 AC-02 ("Only an agent may delegate") closes it.
2. **No tracked regression runners exist** (`./scripts/gates.sh regression` skips every folder on this branch and on `develop`). See `regression.md`; the core contract and sec-l2b runs are the regression evidence.
3. **Resolved in this PR:** Go 1.26.11 standard library vulnerabilities (GO-2026-7049, -7051, -7052) failed the `govulncheck` gate here and on `develop` (#102). By owner decision the 1.26.12 bump is part of this PR; `govulncheck` now finds none (`go-1-26-12-recheck.md`).
