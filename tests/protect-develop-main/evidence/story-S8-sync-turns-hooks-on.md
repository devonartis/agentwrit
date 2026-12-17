# S8 — The Sync Script Turns the Guards On for a Computer That Lacks Them [ACCEPTANCE]

Run 1, 17 Dec 2026, on branch `chore/protect-develop-main` at `7a1f448`, macOS, practice clone and local bare remote under `$PDM_TEST_DIR` (see `env.sh`). Nothing was pushed to GitHub.

Who: The operator setting up or syncing a computer, observed by the security reviewer.

What: On a copy where git is not told to use the project's guards (as on a freshly set-up computer), runs the sync script's guard check twice.

Why: A guard stored in the project does nothing on a computer where git is not told to use it. This is how every computer gets the guard: the owner asked for it on both machines.

How to run: In the practice clone: `git config --unset core.hooksPath`. Run only the "public repo hooks" section of `.plans/sync.sh` (the private sync script) with its folder set to the practice clone, so the test touches no real repository. Check `git config --get core.hooksPath`. Run the section again.

Expected: First run says the guards were off and are now on; the setting reads `.githooks`; the second run says they are on.

## Test Output

```
$ git config --unset core.hooksPath
$ (sync.sh "public repo hooks" section, ROOT = practice clone)
public hooks: were off on this computer — turned on (.githooks)
$ git config --get core.hooksPath
.githooks
$ (same section again)
public hooks: on (.githooks)
```

## Verdict

PASS — the guards were turned on, and the second run reports them on.
