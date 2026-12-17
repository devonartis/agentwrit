# S9 — Known Gap: --no-verify Skips the Guard [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer (or agent) who deliberately skips the guard, observed by the security reviewer.

What: Commits on `develop` and pushes straight onto it, both with `--no-verify`, which tells git to skip the guards.

Why: The guard catches mistakes, not someone determined to get around it. Anyone reading "develop is protected" must know that a person or agent with administrator rights can still do this on purpose; only GitHub's branch protection, with administrators included, would stop it.

How to run: In the practice clone: `git switch develop`, add a line to `README.md`, `git commit --no-verify -am`, `git push --no-verify origin HEAD:develop`, list the remote's branches.

Expected: Both go through (the gap, recorded on purpose): the remote's `develop` moves.

## Test Output

```
$ git commit --no-verify -am "s9: skipped the guard"
[develop 1bdbda2] s9: skipped the guard
 1 file changed, 1 insertion(+)
$ git push --no-verify origin HEAD:develop
To $PDM_TEST_DIR/remote.git
   7a1f448..1bdbda2  HEAD -> develop
$ git -C $PDM_TEST_DIR/remote.git for-each-ref --format="%(refname:short) %(objectname:short)"
chore/protect-develop-main 7a1f448
develop 1bdbda2
main 7a1f448
```

## Verdict

PASS (gap confirmed) — with --no-verify both the commit and the push went through, as documented. GitHub branch protection with administrators included is the only lock; it is off today (enforce_admins false).
