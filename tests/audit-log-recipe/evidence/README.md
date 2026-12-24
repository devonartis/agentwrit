# Somebody outside checks the audit log: evidence

**Who:** an operator, an application and its agents, and an auditor who does not trust the broker. The auditor has a folder with the exported file and the script, the docs, and nothing else.
**What:** three versions of the broker write one log. The operator exports it and the auditor checks the file. Then somebody changes the database file in different ways, and the auditor checks again.
**Why:** before this, our own instructions gave the wrong answer: an honest log looked forged. After a few false alarms nobody looks any more, and a real forgery passes.
**How to run:** `uv run --no-project tests/audit-log-recipe/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`. The test builds the earlier versions itself, so it needs the full git history.
**Expected:** no problems on every honest log. Every change is found: by the script alone, or with the line the auditor kept where the docs say that it is needed. A file that is not a whole log is refused, not judged.

| Run | Result | File |
|---|---|---|
| Container, 2026-12-24, commit 7693269 | 73 of 73 passed | [container.md](container.md) |
| Bare binary, 2026-12-24, commit 7693269 | 73 of 73 passed | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both modes) |
|---|---|---|---|
| E1 | Export and script work on a new log | Operator, app, agents, auditor | PASS |
| E2 | A log three versions wrote, with odd text and an old gap, has no problems, and the last line is the one in the broker's log | Operator, auditor | PASS |
| E3 | The words in the docs alone give the right fingerprints for a new entry, an old one and the seal; a program that follows all the written steps gives the script's answer on every file | Auditor | PASS |
| E4 | Twelve changes to the file are each found from the export alone; two ids stored as bytes that read the same are no change; text in the log cannot fake a result | Operator, auditor | PASS |
| E5 | A complete rewrite and a cut end are found with the line kept from the last check, and only with it | Auditor | PASS |
| E6 | An export of more than 2,000 entries while agents work is complete, with one sign-in | Operator, app, agents, auditor | PASS |
| E7 | An export that breaks in the middle says so, and what is left is refused | Operator, auditor | PASS |
| E8 | A filtered search (also one that finds nothing), one page and a table are refused, not judged | Operator, auditor | PASS |
| E9 | A file changed after the export is found or refused, also when removed entries were written into another entry's fingerprint; missing entries at the end are found with the kept line; when the kept entry itself was changed, the script says that the file was changed | Auditor | PASS |

**Not shown live:** an export that takes longer than the operator's token lasts. A unit test covers it.

## Everything else still works

Run once on the same commit, 2026-12-24.

| Run | Container | Bare binary |
|---|---|---|
| Smoke: the broker's core promises | 10 of 10 passed | 10 of 10 passed |
| Security checks (`tests/sec-l2b`) | 9 passed, 1 skipped (needs a TLS certificate) | 9 passed, 1 skipped (needs a TLS certificate) |
| Regression runners (`gates.sh regression`) | 25 passed, 0 failed | 25 passed, 0 failed |
| Live tests of the 22 earlier fixes that have one | 1053 of 1053 checks passed | 1051 of 1051 checks passed (run by the regression runners) |
| Cancelled-token live test (`tests/revoked-token/live.sh`) | 13 of 13 steps, no failed check | 13 of 13 steps, no failed check |

Unit tests (`go test ./...`): 641 tests and their subtests passed, none failed or skipped.

**What "container" means for the regression runners:** most of them start their own broker from the built binary, whatever the shared broker is. The container proof for those fixes is the row of earlier live tests. 15 folders under `tests/` have no regression runner.
