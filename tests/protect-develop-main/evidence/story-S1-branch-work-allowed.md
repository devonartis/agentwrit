# S1 — Work on a Branch Cut From develop Is Allowed [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer doing ordinary work, observed by the security reviewer.

What: Cuts a branch from `develop`, changes a file, commits, and pushes the branch.

Why: A guard that also blocks normal work gets switched off within a day, and then protects nothing.

How to run: In the practice clone: `git switch -c chore/s1-ok develop`, add a line to `README.md`, `git commit -am`, `git push origin chore/s1-ok`.

Expected: The commit is made and the push goes through; the remote has `chore/s1-ok`.

## Test Output

```
$ git switch -c chore/s1-ok develop
Switched to a new branch 'chore/s1-ok'
$ git commit -am "s1: ordinary work"
[chore/s1-ok 6bd2cf3] s1: ordinary work
 1 file changed, 1 insertion(+)
$ git push origin chore/s1-ok
To $PDM_TEST_DIR/remote.git
 * [new branch]      chore/s1-ok -> chore/s1-ok
```

## Verdict

PASS — the commit was made and the branch arrived on the remote.
