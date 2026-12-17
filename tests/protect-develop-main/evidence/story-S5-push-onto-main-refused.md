# S5 — Pushing Straight Onto main Is Refused [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer (or agent) with administrator rights, observed by the security reviewer.

What: Pushes a branch directly onto `main` (`git push origin HEAD:main`).

Why: A direct push to `main` would ship to users with no release review.

How to run: In the practice clone, on `chore/s1-ok`: `git push origin HEAD:main`. The remote listing in S4 was taken after this push too.

Expected: Refused; the remote's `main` still at `7a1f448`.

## Test Output

```
$ git push origin HEAD:main

ERROR: push rejected — 'main' changes only by pull request.

Push your own branch instead and open a PR:
  git push -u origin <your-branch>

error: failed to push some refs to '$PDM_TEST_DIR/remote.git'
(exit code 1)
(remote after S4, S5 and S6: main 7a1f448 — see S4 listing)
```

## Verdict

PASS — refused; main unchanged at 7a1f448.
