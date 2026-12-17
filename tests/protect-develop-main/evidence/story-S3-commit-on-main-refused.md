# S3 — A Commit on main Is Refused [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: A developer (or agent) who starts working on `main` by mistake, observed by the security reviewer.

What: Checks out `main`, changes a file and tries to commit.

Why: `main` is what users download. A commit made there skips every check before release.

How to run: In the practice clone: set the S2 change aside (`git stash`), `git switch main`, add a line to `README.md`, `git commit -am`. Then check where `main` points.

Expected: Refused with a message naming `main`; `main` still at `7a1f448`.

## Test Output

```
$ git switch main
Switched to branch 'main'
$ git commit -am "s3: work on main"

ERROR: refusing commit — you are on 'main'.

Work never happens on develop or main; they change only by pull request.
Move this work to its own branch cut from develop (your changes come with you):

  git switch -c <fix|feature|chore|docs>/<short-name>
(exit code 1)
$ git rev-parse --short main
7a1f448
```

## Verdict

PASS — refused with the expected message; main did not move.
