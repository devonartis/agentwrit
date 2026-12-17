# PC2 — A Practice Clone and Remote Exist [PRECONDITION]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: The security reviewer.

What: Builds a throwaway copy of the branch and an empty throwaway "GitHub" on the same machine, turns the guards on in the copy, and puts `develop`, `main` and the branch on the practice remote as the starting point.

Why: Every test below commits and pushes here. If the tests pushed to the real GitHub, a guard that failed would damage the real project.

How to run: Create an empty bare repository; clone the branch; point the clone's `origin` at the bare repository; set `core.hooksPath` to `.githooks`; create `develop` and `main`; push the three branches with `--no-verify` (setup only, not a test). List the remote's branches.

Expected: The remote holds `develop`, `main` and the branch, all at the same commit.

## Test Output

```
$ git init --bare -q $PDM_TEST_DIR/remote.git
$ git clone -q --branch chore/protect-develop-main <repo> $PDM_TEST_DIR/clone
$ git remote set-url origin $PDM_TEST_DIR/remote.git
$ git config core.hooksPath .githooks
$ git branch develop
$ git branch main
$ git push -q --no-verify origin develop main chore/protect-develop-main
$ git -C $PDM_TEST_DIR/remote.git for-each-ref --format="%(refname:short) %(objectname:short)"
chore/protect-develop-main 7a1f448
develop 7a1f448
main 7a1f448
```

## Verdict

PASS — the practice remote holds develop, main and the branch at 7a1f448.
