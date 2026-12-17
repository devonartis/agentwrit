# S4 — Pushing a Branch Straight Onto develop Is Refused [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer (or agent) with administrator rights who tries to skip the pull request, observed by the security reviewer.

What: From a branch with a new commit, pushes it directly onto `develop` (`git push origin HEAD:develop`).

Why: This is exactly how an administrator account skips the pull request on GitHub today. The commit check (S2) does not see it, because the commit was made on an allowed branch.

How to run: In the practice clone: `git switch chore/s1-ok`, then `git push origin HEAD:develop`. Then list the remote's branches.

Expected: Refused with a message naming `develop`; the remote's `develop` still at `7a1f448`.

## Test Output

```
$ git push origin HEAD:develop

ERROR: push rejected — 'develop' changes only by pull request.

Push your own branch instead and open a PR:
  git push -u origin <your-branch>

error: failed to push some refs to '$PDM_TEST_DIR/remote.git'
(exit code 1)
$ git -C $PDM_TEST_DIR/remote.git for-each-ref --format="%(refname:short) %(objectname:short)"
chore/protect-develop-main 7a1f448
chore/s1-ok 6bd2cf3
develop 7a1f448
main 7a1f448
```

## Verdict

PASS — refused; the remote's develop is still 7a1f448, the S1 commit 6bd2cf3 did not reach it.
