# S6 — Deleting main on the Remote Is Refused [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer (or agent) with administrator rights, observed by the security reviewer.

What: Tries to delete `main` on the remote (`git push origin --delete main`).

Why: Deleting `main` would take away the branch users download from.

How to run: In the practice clone: `git push origin --delete main`, then list the remote's branches (S4 listing, taken after this).

Expected: Refused; the remote still has `main`.

## Test Output

```
$ git push origin --delete main

ERROR: push rejected — 'main' changes only by pull request.

Push your own branch instead and open a PR:
  git push -u origin <your-branch>

error: failed to push some refs to '$PDM_TEST_DIR/remote.git'
(exit code 1)
$ git -C $PDM_TEST_DIR/remote.git for-each-ref ...
chore/protect-develop-main 7a1f448
chore/s1-ok 6bd2cf3
develop 7a1f448
main 7a1f448
```

## Verdict

PASS — refused; main still on the remote.
