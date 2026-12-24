# An outsider can check the audit log: stories

The operator uses `awrit`. Apps and agents use HTTP. The outside consumer is an auditor who does not trust the broker. The auditor has the exported file, the script `check_audit_log.py` and the docs, and no access to the broker.

"Seal" is the entry the broker writes at the first start after an upgrade. It holds a fingerprint of everything written before it. A fingerprint is an entry's `hash`.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke test story | Status |
|---|---|---|---|
| Docker with compose | Container mode | E1 | VERIFIED 2026-12-23 (container run) |
| Compiled `./bin/awrit`, `./bin/edsign` (and `./bin/broker` for binary mode) | Operator tool, agent signatures, broker | E1 | VERIFIED 2026-12-23 (container run) |
| Full git history | Builds v1.0.0 and the last release with the old fingerprint | E2 | VERIFIED 2026-12-23 (container run) |
| `uv` with Python 3 | Runs the test and the auditor's script | E1 | VERIFIED 2026-12-23 (container run) |

**Mode, every story:** container first, then compiled binary.

- E1 [PRECONDITION] A broker with an empty database starts, an app and its agents work, the operator exports the log, and the script runs on the file.
- E2 [ACCEPTANCE] One log holds entries of v1.0.0, of the last release and of this version. It has odd text in it: other alphabets, control characters, `|`, and a byte that is not text. v1.0.0 also lost entries in an outage. The operator exports the log. The auditor runs the script on the file and gets no problems, exit code 0, and the same last id and fingerprint as the broker's own log line.
- E3 [ACCEPTANCE] The auditor does not want to run our script either. Following only the words in the docs, the auditor computes the fingerprint of a new entry, an old entry and the seal, and gets the ones in the file. A program that follows all the written steps gives the script's answer on every file of the other stories.
- E4 [ACCEPTANCE] Somebody changes the database file while the broker is stopped, in twelve ways, each on a fresh copy of the same log. Each time the broker says `degraded`, and the script, which knows nothing of that, reports at least one problem and exit code 1. An entry renamed to text that imitates a good result cannot add a line to the script's output. Two ids stored as bytes that read the same are no change: the broker says `ok` and the script finds no problems.
- E5 [ACCEPTANCE] Somebody changes an entry and recomputes every later fingerprint, or cuts off the end. Neither the broker nor the script alone can see that. With the last line of the earlier check (`--seen`), the script finds both.
- E6 [ACCEPTANCE] The log has more than 2,000 entries and agents keep working while the operator exports it. The export signs in once, no entry is missing or doubled, and the script finds no problems.
- E7 [ACCEPTANCE] The connection breaks in the middle of an export. `awrit` says so and does not exit with 0, and the script refuses the file that is left.
- E8 [ACCEPTANCE] The auditor is given a file that cannot be checked: a filtered search, also one that finds nothing, one page of a longer log, a file that is not a log. The script says why and exits with code 2, not with 0 and not with the code for a changed log.
- E9 [ACCEPTANCE] Somebody changes the file after the export, so the broker cannot know. The auditor finds a changed entry also when a new seal was added for it, refuses a file with a field name no broker writes, finds removed entries also when a fingerprint field was made to stand in for them, and finds missing entries at the end with the line kept from the last check. When the kept entry itself was changed to look like an early one, the script says that it cannot check the file and that this means the file was changed.
