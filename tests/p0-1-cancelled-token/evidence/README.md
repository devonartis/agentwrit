# P0-1: a cancelled token stays cancelled — live test evidence

**Date:** 2026-12-03
**Branch:** `fix/p0-1-cancelled-token`, commit under test `2ee202b`
**Binaries:** `./bin/broker`, `./bin/awrit`, `./bin/edsign`, built from that commit with Go 1.26.10 (the version the project pins)
**Modes:** container (Docker image built from the branch) first, then the bare compiled broker on the host
**How the failure was made:** a second program held the broker's database locked (`ct_lock_db`), the same method as the 11 Nov check that first proved the bug

## Results

| Story | What it proves | Persona | Container | Bare binary |
|---|---|---|---|---|
| P01-PC1 | The three programs build from the branch | Developer | PASS | (built once) |
| P01-PC2 | Host tools are present | Developer | PASS | (checked once) |
| P01-PC3 | The broker runs in Docker on a fresh state | Developer | PASS, one step not run (see Open issues) | — |
| P01-PC4 | The compiled broker runs on the host on a fresh state | Developer | — | PASS |
| P01-PC5 | The published Python package installs (0.3.0) | Developer | PASS | (installed once) |
| P01-PC6 | The operator tool reaches the broker | Operator | PASS | PASS |
| P01-PC7 | The database can be locked on demand, and the operator can still sign in | Developer, Operator | not met as first written; PASS after the test-author fixed step 3 | PASS |
| P01-PC8 | An app and an agent with a live token can be created | Operator, App | PASS | PASS |
| P01-S1 | A cancel that is not saved says so (503), blocks the token meanwhile, and the retry survives a restart | Operator | PASS | PASS |
| P01-S2 | A saved cancel survives a restart at all four levels, and only the cancelled tokens are refused | Operator | PASS (over two attempts, see the file) | PASS |
| P01-S3 | A release that is not saved says so (503, never 204), leaves the token valid for a retry, and records nothing | Developer | PASS | PASS |
| P01-S4 | A renewal that is not saved says so (503), gives no new token and leaves the current one working; a bad token still gets 401 | Developer | PASS | PASS |
| P01-S5 | A separate Python service using the published package refuses the cancelled token, before and after a restart | Outside consumer | PASS | PASS |

## Regression

| Check | Result |
|---|---|
| Core-contract smoke test, the one CI runs (`regression-core-contract.md`) | PASS, 10 of 10 |
| Full unit suite, `go test ./...` | PASS, all packages |

## Reviews

- **Code review (independent, devflow step 7):** no blockers. One should-fix shared with the security review (below), one should-fix for a heartbeat test, three nits left as they are.
- **Security review (independent, devflow step 9):** no critical findings. Two important:
  1. A refused renewal's audit entry carried the store's error text (database name, file path). **Fixed** (commit "fix(renew): keep the store's error text out of the audit entry"), test written first and seen failing, then re-checked live in both modes: the S4 file has the full story again plus a check of the entry, read while the database was locked.
  2. A cancel that blocks the token in memory but cannot be saved leaves no audit entry. This is what the spec and the approved stories define (S1 checks there is none), so it is put to the owner as a decision, not changed here.
- Re-checked after the fix: full unit suite green; gates pass except `govulncheck` (the pinned Go version, agentwrit-dev#37).

## Open issues

- **PC3 step not run.** `docker compose down -v` (fresh start) was refused by the permission check as destructive and was not worked around. The state was fresh anyway (new data volume, no apps, audit count 0). For the owner to accept or not.
- **PC7 step 3 changed during the run.** As first written it used `awrit app list`, which reads the database and so must fail while it is locked. The test-author changed it to `awrit audit events`; the implementer did not edit the story. Both runs are in the file.
- **S2 needed a second attempt.** The helper signs the app in for every agent, and the app sign-in limit (10 a minute, burst 3) refused the fourth agent. The re-run paused 7 seconds between registrations; the story's commands are unchanged. Task ids also repeat across runs. Both are noted for the test-author.
- **Seen in passing, not P0-1.** Audit entries whose save failed while the database was locked are still shown from memory but would be missing after a restart (the known P1-3 gap). `govulncheck` fails on the pinned Go 1.26.10 itself (private agentwrit-dev#37).
