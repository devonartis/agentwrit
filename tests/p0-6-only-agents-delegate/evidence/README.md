# P0-6 — Only Agents Delegate: Live Test Evidence

**Date:** 2026-12-16
**Branch:** `fix/p0-6-only-agents-delegate` · **Code under test:** commit `a51d42c` (after the code-review fixes)
**Stories:** `../user-stories.md`
**Modes:** container first (`./scripts/stack_up.sh`), bare binary second (`./bin/broker`). The previous version for the upgrade stories is `develop` 6a3c10b (`./bin/broker-prev`, image `agentwrit-broker:prev`), on the same database and signing key.
**Python package:** `agentwrit` 0.3.0 from the public index.

## Story Results

| Story | Description | Persona | Tool | Container | Bare binary |
|---|---|---|---|---|---|
| P06-PC1 | Compiled binaries and host tools | Developer | go build, shell | PASS (once) | PASS (once) |
| P06-PC2 | Previous broker version available | Developer | git, go, docker | PASS (once) | PASS (once) |
| P06-PC3 | Container broker up, fresh state | Developer | docker compose | PASS | n/a |
| P06-PC4 | Bare broker up, fresh state | Developer | ./bin/broker | n/a | PASS |
| P06-PC5 | Published Python package installs | Developer | pip | PASS (once) | PASS (once) |
| P06-PC6 | App registered; its agent has a live token | Operator, App | awrit, curl | PASS (re-run after a helper fix, recorded) | PASS |
| P06-S1 | 11 Nov escape refused at delegation | Security Reviewer | curl | PASS | PASS |
| P06-S2 | Only an agent may delegate | Security Reviewer | curl | PASS | PASS |
| P06-S3 | App limit with reserved permissions refused | Operator | awrit | PASS | PASS |
| P06-S4 | App limit cannot be changed to include them | Operator | awrit | PASS | PASS |
| P06-S5 | Pre-upgrade app cannot use its reserved limit | Operator, App | awrit, curl | PASS | PASS |
| P06-S6 | Agent cannot register with a reserved permission | Security Reviewer | curl | PASS (re-run after a test-command error, recorded) | PASS |
| P06-S7 | Pre-upgrade agent token refused at 4 doors (+ renewal) | Security Reviewer | curl | PASS | PASS |
| P06-S8 | Refused delegation in the audit log | Operator | awrit | PASS | PASS |
| P06-S9 | Agent delegates narrower to agent | Developer | curl | PASS | PASS |
| P06-S10 | SDK app's agents delegate; service accepts | Developer | Python SDK | PASS | PASS |
| Regression | Core contract; sec-l2b; P0-4 gap closed; P0-4 renewal | Developer | scripts, curl, SDK | PASS | PASS |

**After the live run:** one commit followed it, from the security review: the four new audit lines now put quotes around a caller-supplied reserved permission. It changes no answer and no decision, only audit wording that none of the stories above show; it is pinned by `TestDelegate_ReservedScopeAuditIsQuoted`.

## Open Issues

1. **No tracked regression runners exist** (`./scripts/gates.sh regression` skips every folder on `develop`). The runs in `regression.md` carry the regression proof.
2. **Two first attempts were test mistakes, not broker results** (PC6 helper, S6 command); both are recorded in their evidence files with the re-runs.
3. **P06-S6 passes before and after the fix** for this scenario (the launch token never allowed the permission), as the spec says; the new reserved-permission refusal at registration is proven by `TestRegister_ReservedScope`.
