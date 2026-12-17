# PC1 — The Hooks Are on the Branch and Can Run [PRECONDITION]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: The security reviewer.

What: Checks that the two guard files are part of the branch and are marked as programs git can run.

Why: Git quietly skips a guard file that is not marked runnable. Every later "it went through" would then look like the guard failing, when it never ran.

How to run: In the repository, run `git ls-files -s .githooks`.

Expected: `pre-commit` and `pre-push` are listed with mode `100755` (runnable).

## Test Output

```
$ git ls-files -s .githooks
100755 7882884a30a2808b7764ba8f398a5f3c7be528db 0	.githooks/pre-commit
100755 531b7d477799143ecc0583c76e99334a5bfe2b61 0	.githooks/pre-push
100755 9b46fe75d308ae6778cc25892f7874a23f8273a6 0	.githooks/prepare-commit-msg
```

## Verdict

PASS — both guard files are tracked with mode 100755.
