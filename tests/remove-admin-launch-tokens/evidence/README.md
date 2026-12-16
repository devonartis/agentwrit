# RM-ADMIN-LT evidence — only apps create launch tokens; the operator's launch-token route is removed

**Build under test:** branch `fix/remove-admin-launch-tokens`, commit `c18567b` (commits `ca1f188`, `f5219a6`, `c18567b` on top of `develop`), no uncommitted code, script or doc changes. Binaries built with Go 1.26.12. Run 16 Dec 2026: Container mode first (image built from this checkout by `scripts/stack_up.sh`), then VPS mode (compiled `./bin/broker`), then RL-S14 once, then `regression.sh` once per mode.
**Kept private** (`.plans/security-tests/remove-admin-launch-tokens/`) while the fix is open; copied to `tests/remove-admin-launch-tokens/` with the PR.

## Story results

| Story | What it proves | Persona | Tool | Container | VPS |
|---|---|---|---|---|---|
| RL-PC1 | Binaries built from this branch | Developer | `go build` | PASS (once) | — |
| RL-PC2 | Container broker up, fresh, image built from this branch | Developer | Docker | PASS | — |
| RL-PC3 | Bare broker up, fresh, 127.0.0.1, no seed lines | Developer | `./bin/broker` | — | PASS |
| RL-PC4 | curl, jq, openssl present | Developer | shell | PASS (once) | — |
| RL-PC5 | Published Python SDK installs (agentwrit 0.3.0, Python 3.13.5) | Developer | pip | PASS (once) | — |
| RL-PC6 | Operator tool reaches the broker | Operator | `awrit` | PASS | PASS |
| RL-S1 | Old operator route answers 404 for every caller/method; nothing issued | Security Reviewer | curl | PASS | PASS |
| RL-S2 | 11 Nov escalation request refused at both doors (404 / 403) | Security Reviewer | curl, `awrit` | PASS | PASS |
| RL-S3 | Operator registers an app | Operator | `awrit` | PASS | PASS |
| RL-S4 | App creates a launch token; agent registers; third party validates | App | curl | PASS | PASS |
| RL-S5 | Launch token outside the app's limit refused and recorded | App | curl, `awrit` | PASS, deviation (see 2) | PASS, deviation (see 2) |
| RL-S6 | Operator token refused on the app route (403 insufficient_scope) | Security Reviewer | curl | PASS | PASS |
| RL-S7 | A non-app caller cannot create launch tokens | Security Reviewer | curl, `awrit`, unit test | PASS under the story's stop rule (see 3) | PASS under the story's stop rule (see 3) |
| RL-S11 | Published Python SDK still creates agents through an app | App (outside SDK) | `agentwrit` 0.3.0 | PASS, deviation (see 2) | PASS, deviation (see 2) |
| RL-S8 | Operator's other work unchanged (audit, update, cancel, remove) | Operator | `awrit` | PASS | PASS |
| RL-S10 | Operator and user getting-started guides run as written | Operator, Developer | guides' commands | PASS | PASS |
| RL-S9 | README quick start ends with a registered agent | Developer (newcomer) | README commands | PASS at reading pace; FINDING (see 4) | PASS (README "Build from source" path); observation (see 6) |
| RL-S12 | CI smoke gate and sec-l2b run through an app | Developer | the two scripts | PASS (10/10; 9 pass, 1 skip) | PASS (10/10; 9 pass, 1 skip) |
| RL-S13 | Dev seed prints no launch token | Developer | broker log, curl | PASS | PASS |
| RL-S14 | Docs and changelog tell the truth | Security Reviewer | grep, reading | **FAIL** on one criterion (see 1), run once (no broker); **PASS after re-check** (OpenAPI reworded, commit 56c3010) | — |

**Guard — `regression.sh`:** Container `Passed: 31   Failed: 1`; VPS `Passed: 31   Failed: 1` (see 2 and `regression.md`). **After the fix (implementer, fresh bare-binary broker): `Passed: 32   Failed: 0`**, plus core-contract smoke 10/10, sec-l2b 9 pass / 1 skip, and P0-4 operator-renewal refusal; see `regression.md`, "Re-run after the fixes".
**CI `smoke-l25` on the pull request:** pending until the PR is opened.

## Open issues and deviations (for the owner)

1. **RL-S14 FAIL (docs).** The story requires 0 matches of `/v1/admin/launch-tokens` in `docs/api/openapi.yaml`; there is 1, a history sentence at line 353 in the description of `POST /v1/app/launch-tokens` ("the operator's own route, POST /v1/admin/launch-tokens, was removed in December 2026 and answers 404"). No path entry exists for the removed route. Fix the sentence, or relax the criterion. Also for the owner's judgment (recorded, not failed): the CHANGELOG entry limits its claim ("This change only removes the operator's route; launch-token rules for apps are unchanged") but does not say in so many words that an operator can still register an app with a broad limit.
2. **RL-S5, RL-S11 and `regression.sh` — stories written before P0-6.** A request for `admin:revoke:*` is now refused by the P0-6 reserved-permission rule before the app-limit check: HTTP 403 `forbidden`, "admin and app permissions cannot be given to agents", audited `launch_token_denied` / `denied` against the app, so no `scope_ceiling_exceeded` event is written for it. The stories' and the script's expected wording (two `scope_ceiling_exceeded` events; the answer naming the app's scopes; a `scope_ceiling_exceeded` denial in RL-S11) therefore does not match, while the protection holds (refused, nothing issued, recorded as denied). The 16 Dec note covers this effect for RL-S2 and RL-S7 only. `regression.sh` fails its one ceiling-audit check for the same reason. The stories and the script need the owner's update; nothing was changed. **Implementer, 16 Dec:** the script's out-of-limit request now uses `delete:data:*` (an ordinary permission outside the limit), so it proves the app limit again; RL-S5 and RL-S11 keep their PASS-with-deviation verdicts (the refusal holds; only the audit event type differs).
3. **RL-S7.** As the 16 Dec note foresaw, step 2 (the app delegates `app:launch-tokens:*` to its agent) is refused: HTTP 403 `forbidden`, "only agents can delegate". Per the story, recorded and stopped. Extra proof run: the agent's own token at `POST /v1/app/launch-tokens` gets HTTP 403 `insufficient_scope`, no launch token. The handler's new "only an app" refusal is not reachable live (the route's permission check stops every non-app caller first); it is proven by `go test ./internal/admin/ -run TestHandleCreateLaunchToken_GuardWithoutMiddleware -count=1 -v`: PASS for an operator subject and an agent subject (403 `forbidden`, "launch tokens can only be created by an app", one `launch_token_denied`/`denied` entry).
4. **RL-S9 FINDING (README quick start).** Pasted as one block, step 3's health check runs before the new container answers, every later step silently gets nothing, and the reader ends with `Launch token: ...` and no error. With a 5-second pause after `docker run` (reading pace) every command works. Whether this is FAIL is the owner's call.
5. **README Python next step does not match the published SDK (already on `develop`, not from this branch).** "Register an agent with this launch token (Python SDK)" and the SDK sample `AgentWritApp(broker_url=...).register(launch_token=...)` do not exist in `agentwrit` 0.3.0: `AgentWritApp` needs `client_id` and `client_secret` and has no `register()`; the SDK cannot take a launch token. Logged; not part of this change.
6. **README "Build from source" writes a signing key into the repo root (not from this branch).** Started from the repo folder as written, the broker put `./data.db` (git-ignored) and `./signing.key` (**not** git-ignored) in the repo root. Both files from this run are still there (`signing.key` shows as untracked); not deleted, per the "never delete unless asked" rule. The owner should remove them and decide whether `signing.key` belongs in `.gitignore`.
7. **Observation:** `awrit --json app register` and `POST /v1/admin/apps` answer with `"name": ""` and `"status": ""` (list and detail views are correct). Pre-existing; not part of this change.

## How the evidence was made

- One story at a time; each command's output went straight into the story file through a small recorder that adds the command, its output and its exit status, and redacts any token (`<redacted-token>`), any 64-character hex value such as client secrets, launch tokens and nonces (`<redacted-64hex>`), the admin secret, and local paths. Verdicts were written after reading the output.
- RL-S11: the story's Python program ran **unchanged**. Before running it, the installed SDK 0.3.0 was read; every name it uses exists as written, so no adjustment was needed.
- RL-S9 and RL-S10 disclosed changes: image `agentwrit-branch:rl-c18567b` (built from this branch) instead of `devonartis/agentwrit:latest`; the RL-PC5 environment's Python (which has the `cryptography` library the user guide's Step 4 names) first on the PATH as `python3`; "paste your value" lines filled by the shell; RL-S9 attempt 2 adds a 5-second pause after `docker run`.
- Not run: the real CI `smoke-l25` check (runs on the PR). The user guide's prerequisite `docker-compose --version` (old Compose command) was outside the steps the story names.
- At the end: the container stack was stopped with its data (`docker compose down -v`), the README's container and volume removed, every broker started for this run stopped by its process id; nothing listens on 8080.
