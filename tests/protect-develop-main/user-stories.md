# Protect develop and main — User Stories

**Change:** issue #129. The project's git hooks refuse work done straight on `develop` or `main`:
- `.githooks/pre-commit` refuses a commit while `develop` or `main` is checked out.
- `.githooks/pre-push` refuses a push that would update or delete `develop` or `main` on any remote.
- The private sync script (`.plans/sync.sh`) makes sure every computer runs the project's hooks
  (`core.hooksPath = .githooks`), setting it when it is missing.

**Why it exists:** every change must reach `develop` and `main` through a GitHub pull request, where
CI and the owner's review happen. GitHub requires a PR for `develop`, but administrators can push
past it, and the agents work through the owner's administrator account. Nothing on the computer
stopped a commit on `develop` or a direct push to it. Owner, 2026-12-17: "Don't do the work on
Deb." / "we need to have that. That doesn't make sense that we don't." / "we gotta make sure that
hook is on both machines."

**Persona:** Security Reviewer. Their job is to prove the guard stops work on `develop` and `main`
and to state plainly what it does not stop. They use `git`, the real tool that runs the hooks.
No broker, `awrit` or `curl` is involved.

**Mode:** CLI-only. The broker is not involved, so VPS and Container modes do not apply.

**Real consumer:** `git` itself. The hooks are run by git on a real commit and a real push to a
local bare repository standing in for GitHub, not called as scripts. Nothing reaches GitHub.

**Authored by:** the implementer, from issue #129 and the owner's words above (test-author paused,
owner rule 2026-12-12; fix stories need no approval, owner rule 2026-12-16).

---

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story |
|-------------|---------|-----------------|
| `git` and `bash` on the machine | The hooks are bash scripts run by git | PC1 |
| `.githooks/pre-commit` and `.githooks/pre-push` tracked and executable | The things under test | PC1 |
| A throwaway clone with `core.hooksPath = .githooks`, and an empty local bare remote | Safe place to commit and push; proves what arrived | PC2 |

If a prerequisite cannot be verified, the live tests stop.

---

## PC1 — [PRECONDITION] The hooks are on the branch and can run

The reviewer checks that both hook files are tracked and executable.

**Tool:** `git ls-files -s .githooks`. **Expected:** both files listed with mode `100755`.

**Why it is a precondition:** git silently skips a hook that is not executable, so every later
"it went through" would look like the guard failing when it never ran.

## PC2 — [PRECONDITION] A throwaway clone and remote exist

The reviewer clones the branch under test into a scratch folder, creates `develop` and `main` in
it, points it at an empty local bare repository, and sets `core.hooksPath = .githooks`. Before the
hooks are tested, `develop`, `main` and a feature branch are seeded on the remote with
`--no-verify` (the seeding is setup, not a test).

**Tool:** `git clone`, `git init --bare`, `git config`, `git push --no-verify`.
**Expected:** the remote holds `develop`, `main` and the seed branch, each at a known commit.

---

## S1 — [ACCEPTANCE] Work on a branch cut from develop is allowed

The reviewer cuts `chore/s1-ok` from `develop`, changes a file, commits, and pushes the branch.

**Expected:** the commit is made and the push goes through; the remote has `chore/s1-ok`.
**Why:** a guard that also blocks normal work would be switched off within a day.

## S2 — [ACCEPTANCE] A commit on develop is refused

The reviewer checks out `develop`, changes a file and runs `git commit`.

**Expected:** the commit is refused with a message naming `develop` and telling the developer to
cut a branch from it. `develop` still points at the same commit as before.
**Why:** if this goes through, work lands on the integration branch without CI or review.

## S3 — [ACCEPTANCE] A commit on main is refused

Same as S2 on `main`.

**Expected:** refused, message names `main`; `main` unchanged.

## S4 — [ACCEPTANCE] Pushing a branch straight onto develop is refused

From `chore/s1-ok` (a branch with a new commit), the reviewer runs
`git push origin HEAD:develop`.

**Expected:** the push is refused with a message naming `develop` and saying it changes only by
pull request. The remote's `develop` is still at the commit it had before.
**Why:** this is how an administrator account skips the PR on GitHub. The commit-time check does
not see it, because the commit was made on an allowed branch.

## S5 — [ACCEPTANCE] Pushing straight onto main is refused

Same as S4 with `HEAD:main`.

**Expected:** refused; the remote's `main` unchanged.

## S6 — [ACCEPTANCE] Deleting develop or main on the remote is refused

The reviewer runs `git push origin --delete main`.

**Expected:** refused; the remote still has `main`.

## S7 — [ACCEPTANCE] Deleting an ordinary merged branch still works

The reviewer runs `git push origin --delete chore/s1-ok` (what we do after every merge).

**Expected:** the branch is gone from the remote.

## S8 — [ACCEPTANCE] The sync script turns the hooks on for a computer that lacks them

On a clone where `core.hooksPath` is not set (as on a freshly set-up computer), the reviewer runs
the sync script's hook check.

**Expected:** it reports that it set `core.hooksPath` to `.githooks`, and afterwards
`git config --get core.hooksPath` prints `.githooks`. Run again, it reports the hooks are already on.
**Why:** a hook in the repository does nothing on a computer where git is not told to use it. This
is how "both machines" get the guard.

## S9 — [ACCEPTANCE] Known gap: `--no-verify` skips the guard

The reviewer commits on `develop` with `git commit --no-verify` and pushes with
`git push --no-verify origin HEAD:develop`.

**Expected (gap, recorded on purpose):** both go through on the practice remote. Git hooks are a
seat belt, not a lock: anyone can skip them on purpose. The lock is GitHub's branch protection,
which does not stop administrators today (`enforce_admins` is off).
