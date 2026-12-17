# S2 — A Commit on develop Is Refused [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer (or agent) who starts working on `develop` by mistake, observed by the security reviewer.

What: Checks out `develop`, changes a file and tries to commit.

Why: If this goes through, work lands on the team's main working branch without automated checks or the owner's review, and the next push puts it in front of everyone.

How to run: In the practice clone: `git switch develop`, add a line to `README.md`, `git commit -am`. Then check where `develop` points.

Expected: The commit is refused with a message naming `develop` and saying how to move the work to a branch. `develop` still points at `7a1f448`.

## Test Output

```
$ git switch develop
Switched to branch 'develop'
$ git commit -am "s2: work on develop"

ERROR: refusing commit — you are on 'develop'.

Work never happens on develop or main; they change only by pull request.
Move this work to its own branch cut from develop (your changes come with you):

  git switch -c <fix|feature|chore|docs>/<short-name>
(exit code 1)
$ git rev-parse --short develop
7a1f448
```

## Verdict

PASS — refused with the expected message; develop did not move.
