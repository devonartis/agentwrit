# Protect develop and main — Evidence

**Change:** issue #129 — git refuses commits on `develop` or `main` and direct pushes that update or delete them; the private sync script turns the guards on for every computer.

**Run 1, 17 Dec 2026**, branch `chore/protect-develop-main` at `7a1f448`. CLI-only (no broker). Practice clone and local bare remote; nothing pushed to GitHub.

| Story | Tag | Result |
|---|---|---|
| PC1 hooks present and runnable | PRECONDITION | PASS |
| PC2 practice clone and remote | PRECONDITION | PASS |
| S1 work on a branch allowed | ACCEPTANCE | PASS |
| S2 commit on develop refused | ACCEPTANCE | PASS |
| S3 commit on main refused | ACCEPTANCE | PASS |
| S4 push onto develop refused | ACCEPTANCE | PASS |
| S5 push onto main refused | ACCEPTANCE | PASS |
| S6 deleting main refused | ACCEPTANCE | PASS |
| S7 deleting a merged branch allowed | ACCEPTANCE | PASS |
| S8 sync turns the guards on | ACCEPTANCE | PASS |
| S9 `--no-verify` skips the guard | ACCEPTANCE | PASS (known gap confirmed) |

**What this does not protect:** anyone who passes `--no-verify` (S9), and any computer where the sync script has not run. The real lock would be GitHub branch protection with administrators included, which is off today.
