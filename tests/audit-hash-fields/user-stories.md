# Every audit entry has one meaning, and older entries are sealed: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is an auditor, who recomputes every fingerprint with a separate program that shares no code with the broker, from what `awrit audit events --json` prints.

"Fingerprint" is the entry's `hash`. "Seal" is the one entry the broker writes at the first start after an upgrade. It holds a fingerprint of everything written before it.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | H1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | H1 | VERIFIED 2026-12-23 (container run) |
| Full git history | Builds release v1.0.0 and the last release before this change | H2 | VERIFIED 2026-12-23 (container run) |
| `uv` with Python 3 | Runs the test and the auditor's program | H1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- H1 [PRECONDITION] A broker with an empty database starts and works. Its log has no seal, and the auditor's program agrees with every fingerprint.
- H2 [ACCEPTANCE] A log is started by release v1.0.0 and continued by the last release before this change, with odd text in it. The operator upgrades. The older entries in the database file are not changed by a single character. Exactly one seal is added, it counts the older entries, and it fits them. A second start adds nothing.
- H3 [ACCEPTANCE] After the upgrade an app and its agents work and refused requests come in. The auditor's program agrees with every new fingerprint, and a new entry's fingerprint fits only that one reading of its fields.
- H4 [ACCEPTANCE] The operator goes back to the last release, works, and upgrades again. Both starts succeed, one more seal is added, and the auditor finds no problem.
- H5 [ACCEPTANCE] Somebody with access to the database file changes how an older entry reads, in a way its own fingerprint cannot show. The seal no longer fits, so the auditor finds it. The broker still starts and works. It adds a new seal, because the older entries have none that fits, and the auditor still sees that the earlier seals do not fit.
- H6 [ACCEPTANCE] v1.0.0 loses entries in an outage. The operator upgrades, goes back to v1.0.0 and upgrades again. v1.0.0 wrote new entries in front of the seal, so it no longer fits. This version adds one new seal that fits, once, and the auditor sees which seal does not. Each start also adds one `audit_log_check_failed` entry, see `tests/audit-check-at-start/`.
