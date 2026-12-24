# One meaning for every audit entry, and a seal over the older ones: evidence

**Who:** an operator who upgrades, an application and its agents, and an auditor with a program of their own.
**What:** two earlier versions write a log, the operator upgrades, goes back and upgrades again. The auditor recomputes every entry's fingerprint. Then an older entry is changed in the database file. At the end the operator goes back to v1.0.0 on a log with gaps.
**Why:** the log is what people rely on after an incident. If an entry could be made to read differently without anyone noticing, the wrong person could be blamed, or nobody.
**How to run:** `uv run --no-project tests/audit-hash-fields/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`. The test builds the two earlier versions itself, so it needs the full git history.
**Expected:** the upgrade leaves the older entries as they are and adds one seal. The auditor finds no problem until the file is changed, and then finds it. A seal that no longer fits is replaced by a new one and stays visible.

| Run | Result | File |
|---|---|---|
| Container | 47 of 47 passed | [container.md](container.md) |
| Bare binary | 47 of 47 passed, before the broker checked the log itself: two rows of H6 now expect its report too | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both runs) |
|---|---|---|---|
| H1 | A new database works and gets no seal | Operator, app, agents, auditor | PASS |
| H2 | An upgrade changes no older entry and adds one seal, once | Operator, auditor | PASS |
| H3 | Every new entry can be checked from outside and read in one way only | App, agents, auditor | PASS |
| H4 | Going back to the last release and forward again works and raises no false alarm | Operator, auditor | PASS |
| H5 | An older entry changed in the file is found, although its own fingerprint still fits, and the new seal written after it does not hide that | Auditor | PASS |
| H6 | Going back to v1.0.0 on a log with gaps makes the seal stop fitting. The next upgrade adds one that fits, once | Operator, auditor | PASS |

**Not shown live:** a seal that cannot be saved, and a broker that stops before it is saved. Unit tests cover both. How the broker itself reports a changed log is shown in `tests/audit-check-at-start/`.
