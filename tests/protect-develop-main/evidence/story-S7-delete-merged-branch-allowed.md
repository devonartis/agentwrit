# S7 — Deleting an Ordinary Merged Branch Still Works [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer finishing a piece of work, observed by the security reviewer.

What: Deletes a finished branch on the remote, as we do after every merge.

Why: The rules require deleting a merged branch before starting the next piece of work. If the guard blocked that, it would block our own close-out.

How to run: In the practice clone: `git push origin --delete chore/s1-ok`, then list the remote's branches.

Expected: The branch is gone from the remote; `develop` and `main` untouched.

## Test Output

```
$ git push origin --delete chore/s1-ok
To $PDM_TEST_DIR/remote.git
 - [deleted]         chore/s1-ok
$ git -C $PDM_TEST_DIR/remote.git for-each-ref --format="%(refname:short) %(objectname:short)"
chore/protect-develop-main 7a1f448
develop 7a1f448
main 7a1f448
```

## Verdict

PASS — the branch was deleted; develop and main unchanged.
