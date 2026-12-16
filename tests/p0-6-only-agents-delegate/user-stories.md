# P0-6: Only Agents Delegate, and Agents Never Hold Operator or App Permissions — Acceptance Stories

**Branch:** `fix/p0-6-only-agents-delegate` · **Tracker:** `PATCH-13` · **Private issue:** agentwrit-dev#12 (SEC-DELEG-1)
**Written by:** the implementer, from the approved Gherkin (`.plans/specs/P0/P0-6-app-escapes-its-limit/acceptance.feature`, AC-01 to AC-10) and the approved decisions D1 A, D2 A, D3 A, before any code (owner rule of 12 Dec 2026: the separate test-author is paused). No scenario's requirement was changed. Two wording notes are recorded where they apply (P06-S3, P06-S5).

## The change in plain words

The operator sets the most an app may hand out to its agents (its "limit"). Today an app can step outside that limit: it can *delegate* (hand over) its own power to create agent invitations to one of its agents, and that agent can then use it. Four requests and no admin secret were enough to reach the operator's cancel route (proven 11 Nov). On 15 Dec we also proved that a stolen operator token can hand operator permissions to an agent, whose token then renews forever (`tests/p0-4-admin-app-renewal/evidence/known-gap-delegation.md`).

After the fix there are three locks, so one missed check is never enough:

1. **Only agents delegate (D1).** An operator or app token at the delegation route gets **403**, type `forbidden`, "only agents can delegate", and the attempt is written to the audit log as `scope_violation`, outcome `denied`.
2. **Operator and app permissions stay with operators and apps.** A permission starting `admin:` or `app:` is *reserved*. It cannot go into an app's limit (400), a launch token (403), an agent's registration (403, and the launch token is not used up) or a delegation (403). An app stored before the upgrade with a reserved limit is refused when it tries to use it; nothing is rewritten silently (D3).
3. **Operator and app doors check who is asking (D2).** An operator route opens only for the operator; an app route only for an app. A bad token issued before the upgrade is useless.

**Not covered here** (named so no story over-claims): removing the operator's launch-token route (RM-ADMIN-LT), splitting the operator's launch-token permission (P4-4), a removed app's live tokens (P1-4).

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit`, `./bin/edsign` from this branch | Compiled binaries only | P06-PC1 | NOT VERIFIED |
| The previous broker version (`develop` 6a3c10b): `./bin/broker-prev` and image `agentwrit-broker:prev` | "Stored by the previous version" and "upgraded in place" (AC-05, AC-07) | P06-PC2 | NOT VERIFIED |
| `curl`, `jq` 1.6+, `openssl`, `git` | Requests, reading answers, the random admin secret, the previous-version worktree | P06-PC1 | NOT VERIFIED |
| Docker and Docker Compose; image builds from this branch | Container mode (runs first) | P06-PC3 | NOT VERIFIED |
| `./bin/broker` started on the host | Bare-binary mode (runs second) | P06-PC4 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package in a fresh virtual environment | The outside consumer in P06-S10 | P06-PC5 | NOT VERIFIED |
| `awrit` reaches the broker; an app limited to `read:data:*` with one agent holding a live token | Every story's starting point (Gherkin background) | P06-PC6 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told.

## How to run, for every story

From the repo root, `source tests/p0-6-only-agents-delegate/env.sh` once per shell. It makes a random admin secret in a private work folder (`$P6_WORK`, outside the repo) and defines plumbing helpers that print every credential as `<redacted>`:

- `p6_mode container|vps`; `p6_broker new|prev` starts this branch's broker or the previous version on the **same database and signing key** (that is what "upgrade in place" means); `p6_build_prev` builds the previous version once, from a separate git worktree.
- `p6_admin_token NAME` (a live operator token), `p6_app_token APP NAME` (an app signs in), `p6_launch TOKEN LT SCOPE_JSON` (ask for a launch token), `p6_register LT NAME SCOPE_JSON` (an agent registers with a fresh key), `p6_register_agent APP NAME SCOPE_JSON` (app and agent in one step, as in production).
- `p6_delegate FROM_TOKEN TO_AGENT NEW SCOPE_JSON` (ask the delegation route), `p6_route TOKEN revoke|audit|apps|launch` (use a token on one operator or app route), `p6_claims NAME` (who owns a token and what it may do), `p6_valid NAME` (what a resource server is told), `p6_exit CMD...` (output and exit code), `p6_count_text FILE NAME`.

Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output straight into `tests/p0-6-only-agents-delegate/evidence/story-<ID>-<slug>.md`, verdict only after reading the output. Container and bare-binary results go in the same file as two sections. **Secret scrub before commit:** no admin secret, client secret, token text, launch token or local path; app registration output is shown only through `jq 'del(.client_secret)'`.

**Order per mode:** PC1 and PC2 (once), PC3 or PC4, PC5 (once), PC6, then S1 to S10. S5 and S7 restart the broker (previous version, then this branch) and leave this branch's broker running. Container mode first, bare-binary second (project rule).
**Fresh state.** Container: `docker compose down -v`, `./scripts/stack_up.sh`, `p6_mode container`. Bare binary: `docker compose down`, `p6_mode vps`, `rm -f "$P6_VPS_DB" "$P6_VPS_KEY"`, `p6_broker new`.

---

## Preconditions

### P06-PC1: Compiled binaries and host tools [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, shell · **Mode:** both (once)

- **Who / What:** The developer builds the broker, the operator tool and the agent signing helper from this branch, records the commit, and checks the host tools.
- **Why:** Testing an old build proves nothing about this fix, and nobody would notice.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `git rev-parse --short HEAD`; `curl --version`; `jq --version`; `openssl version`; `git --version`.
- **Expected:** everything builds; each tool prints a version; the commit is recorded.

### P06-PC2: The previous broker version is available [PRECONDITION]

**Persona:** Developer · **Tool:** `git worktree`, `go build`, `docker build` · **Mode:** both (once)

- **Who / What:** The developer builds the last broker version before this fix (`develop` 6a3c10b) as a binary and as a container image, from a separate git worktree, so the repo checkout is not touched.
- **Why:** Two scenarios (AC-05, AC-07) are about data and tokens created *before* the upgrade. Without the real previous version we would be faking that history.
- **Steps:** `p6_build_prev`; `./bin/broker-prev --help 2>&1 | head -3`; `docker image ls agentwrit-broker:prev`.
- **Expected:** "previous source at commit 6a3c10b", "built ./bin/broker-prev", "built image agentwrit-broker:prev"; the image is listed.

### P06-PC3: Container mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** `docker compose`, `curl` · **Mode:** Container

- **Steps:** `docker compose down -v`; `./scripts/stack_up.sh`; `p6_mode container`; `p6_wait_health`.
- **Expected:** `broker healthy (HTTP 200)`.

### P06-PC4: Bare-binary mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** `./bin/broker` · **Mode:** Bare binary

- **Steps:** `docker compose down`; `p6_mode vps`; `rm -f "$P6_VPS_DB" "$P6_VPS_KEY"`; `p6_broker new`.
- **Expected:** `broker version: new (mode: vps)`, `broker healthy (HTTP 200)`.

### P06-PC5: The published Python package installs [PRECONDITION]

**Persona:** Developer · **Tool:** Python, `pip` · **Mode:** both (once)

- **Steps:** `python3 --version`; `python3 -m venv "$P6_WORK/venv"`; `"$P6_WORK/venv/bin/pip" install -q agentwrit`; `"$P6_WORK/venv/bin/pip" show agentwrit`.
- **Expected:** Python 3.10+; install succeeds; version recorded.

### P06-PC6: The operator registers the app, and the app has an agent [PRECONDITION]

**Persona:** Operator (`awrit`), then App (curl) · **Mode:** both · **Gherkin:** Background

- **Steps:** Operator: `./bin/awrit app list`; `./bin/awrit --json app register --name p06-app --scopes "read:data:*" > "$P6_WORK/apps/p06.json"`; `jq 'del(.client_secret)' "$P6_WORK/apps/p06.json"`. App: `p6_register_agent p06 a1 '["read:data:*"]'`; `p6_claims a1`; `p6_valid a1`.
- **Expected:** the app is registered with limit `read:data:*`; launch token `HTTP 201`, registration `HTTP 200`; `a1` is owned by an agent id (`spiffe://…/agent/…`) with scope `["read:data:*"]`; `a1: valid=true`.

---

## Acceptance stories

### P06-S1: The escape proven on 11 November is refused at the delegation step [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** curl (helpers) · **Mode:** both · **Gherkin:** AC-01 · **Decision:** D1

- **Who:** The security reviewer, replaying the attack from 11 November with a stolen app secret.
- **What:** The app signs in. Its token holds the app's power to create agent invitations (`app:launch-tokens:*`). It asks the delegation route to hand that power to its own agent `a1`.
- **Why:** That was step 3 of the proven escape: once an agent holds it, the app's limit is no longer checked, and four requests later the attacker reached the operator's cancel route.
- **Steps:** `p6_app_token p06 app1`; `p6_claims app1`; `p6_delegate app1 a1 esc1 '["app:launch-tokens:*"]'`.
- **Expected:** `app1` holds `app:launch-tokens:*`; delegation `HTTP 403`, refused; `token in the answer: no`.

### P06-S2: Only an agent may delegate [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** curl (helpers) · **Mode:** both · **Gherkin:** AC-02 (both Examples rows) · **Decision:** D1

- **Who:** The security reviewer, holding a copied operator token and a copied app token.
- **What:** Each holder asks the delegation route to hand one of its own permissions to the registered agent `a1`: the operator hands `admin:audit:*`, the app hands `app:agents:*`. This is the 15 Dec path that let operator power renew forever.
- **Why:** If an operator or app token can delegate, a thief can turn it into an agent token carrying operator power, and every other lock is bypassed.
- **Steps:** `p6_admin_token op1`; `p6_delegate op1 a1 d-op '["admin:audit:*"]'`; `p6_app_token p06 app2`; `p6_delegate app2 a1 d-app '["app:agents:*"]'`.
- **Expected:** both `HTTP 403`, type ending `forbidden`, detail `only agents can delegate`, `token in the answer: no`.

### P06-S3: An app cannot be registered with a limit that includes reserved permissions [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** AC-03 (all four Examples rows)

- **Who:** The operator, registering apps with the command-line tool.
- **What:** The operator tries to register four apps whose limits contain an operator or app permission: `admin:revoke:*`; `app:launch-tokens:*`; `read:data:*,admin:audit:*`; `admin:revoke:one-token`. Then lists the apps.
- **Why:** An app's limit is what it may hand to its agents. If it can hold operator permissions, its agents can be given operator power, and the limit protects nothing.
- **Steps:** `p6_exit ./bin/awrit app register --name p06-bad1 --scopes "admin:revoke:*"`; the same for `p06-bad2` `"app:launch-tokens:*"`, `p06-bad3` `"read:data:*,admin:audit:*"`, `p06-bad4` `"admin:revoke:one-token"`; `./bin/awrit app list`.
- **Expected:** each register prints an error containing **`admin and app permissions cannot be in an app's limit`** (HTTP 400) and a non-zero exit code; the list shows only `p06-app` (none of `p06-bad1..4`).
- **Wording note:** the scenario says awrit shows that these permissions "cannot be given to an app's agents"; the spec's contract table gives the exact text above. They say the same thing; this story checks the contract's exact text.

### P06-S4: An app's limit cannot be changed to include reserved permissions [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** AC-04

- **Who / What:** The operator tries to widen `p06-app`'s limit to `read:data:*,admin:revoke:*`, then looks at the app.
- **Why:** Blocking reserved permissions at registration means nothing if an update can add them later.
- **Steps:** `p6_exit ./bin/awrit app update --id "$(jq -r .app_id "$P6_WORK/apps/p06.json")" --scopes "read:data:*,admin:revoke:*"`; `./bin/awrit app get --id "$(jq -r .app_id "$P6_WORK/apps/p06.json")"`.
- **Expected:** the update prints an error and a non-zero exit code; the app's limit is still `read:data:*`.

### P06-S5: An app registered before the upgrade with a reserved limit cannot use it [ACCEPTANCE]

**Persona:** Operator (registers, on the previous version), then App (curl) · **Mode:** both · **Gherkin:** AC-05 · **Decision:** D3 · **Needs:** P06-PC2

- **Who:** An app that the operator registered before this fix, when nothing stopped a limit of `admin:revoke:*`.
- **What:** The broker runs the previous version. The operator registers `p06-old` with exactly `admin:revoke:*`. The operator upgrades the broker in place (same database). The app then asks for a launch token with `admin:revoke:*`.
- **Why:** Upgrades do not clean old data. If an old app with an operator permission in its limit can still use it, every install that ever made that mistake stays open after the fix.
- **Steps:** `p6_broker prev`; `./bin/awrit --json app register --name p06-old --scopes "admin:revoke:*" > "$P6_WORK/apps/p06old.json"`; `jq 'del(.client_secret)' "$P6_WORK/apps/p06old.json"`; `p6_broker new`; `./bin/awrit app get --id "$(jq -r .app_id "$P6_WORK/apps/p06old.json")"`; `p6_app_token p06old old1`; `p6_launch old1 old1lt '["admin:revoke:*"]'`.
- **Expected:** on the previous version the registration succeeds with limit `admin:revoke:*`; after the upgrade the app is still stored with that limit (nothing rewritten, D3); the app signs in (`HTTP 200`); the launch token request is refused with `HTTP 403`, no launch token.
- **Note:** the scenario's app has exactly `admin:revoke:*`; this story uses exactly that, separate from the app in P06-S7.

### P06-S6: An agent cannot register with a reserved permission [ACCEPTANCE]

**Persona:** Security Reviewer (emulating an agent with curl) · **Mode:** both · **Gherkin:** AC-06

- **Who:** The security reviewer, playing an agent that tries to give itself operator power at registration.
- **What:** The app creates a launch token for `read:data:*`. An agent uses it to register but asks for `admin:revoke:*`. Then a second agent uses the **same** launch token for `read:data:*`.
- **Why:** If registration handed out a reserved permission, an agent would hold operator power. If a refused attempt used up the launch token, an attacker could burn every invitation an app creates.
- **Steps:** `p6_app_token p06 app6`; `p6_launch app6 lt6 '["read:data:*"]'`; `p6_register lt6 bad6 '["admin:revoke:*"]'`; `p6_register lt6 good6 '["read:data:*"]'`; `p6_claims good6`.
- **Expected:** launch token `HTTP 201`; `bad6` `HTTP 403` (scope_violation), no token; `good6` `HTTP 200`, scope `["read:data:*"]`.
- **Note (from the spec):** this already passes before the fix, because the launch token does not allow `admin:revoke:*`. It is kept as a guard.

### P06-S7: An agent token from before the upgrade that holds operator permissions is refused [ACCEPTANCE]

**Persona:** Operator and App (on the previous version, to create the old token), then Security Reviewer (curl) · **Mode:** both · **Gherkin:** AC-07 (all four Examples rows) · **Decision:** D2 · **Needs:** P06-PC2

- **Who:** The security reviewer, holding an agent token that the previous version should never have issued.
- **What:** On the previous version, the operator registers `p06-wide` with limit `read:data:*,admin:revoke:*,admin:audit:*,admin:launch-tokens:*,app:launch-tokens:*`. That app creates a launch token for all of them and agent `old7` registers with all of them. The operator upgrades the broker in place (same database and signing key, so the token is still genuine). The agent token is then used on four doors: the cancel route, the audit route, the app registration route and the app launch-token route.
- **Why:** Tokens issued before an upgrade live on until they expire. If the operator's and apps' doors only check the permission written in a token, one such token is a master key. The doors must also check who is asking.
- **Steps:** `p6_broker prev`; `./bin/awrit --json app register --name p06-wide --scopes "read:data:*,admin:revoke:*,admin:audit:*,admin:launch-tokens:*,app:launch-tokens:*" > "$P6_WORK/apps/p06wide.json"`; `p6_register_agent p06wide old7 '["read:data:*","admin:revoke:*","admin:audit:*","admin:launch-tokens:*","app:launch-tokens:*"]'`; `p6_claims old7`; `p6_broker new`; `p6_valid old7`; `p6_route old7 revoke`; `p6_route old7 audit`; `p6_route old7 apps`; `p6_route old7 launch`.
- **Expected:** on the previous version the agent registers and its token holds all five permissions; after the upgrade the token is still valid (genuine signature, not expired); all four routes answer `HTTP 403` `insufficient_scope`, and no app `p06-probe` is created and no launch token is returned.

### P06-S8: A refused delegation by an app is in the audit log [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** AC-08

- **Who / What:** After P06-S1, the operator reads the audit log, filtered to refused permission events.
- **Why:** An app trying to delegate means its secret has probably been stolen or it is trying to escape its limit. If the attempt is not recorded against the app, the operator never finds out.
- **Steps:** `./bin/awrit audit events --event-type scope_violation --outcome denied > "$P6_WORK/audit8.txt"`; `cat "$P6_WORK/audit8.txt"`; `./bin/awrit --json audit events --event-type scope_violation --outcome denied | jq -c '.events[] | select(.agent_id | startswith("app:")) | {id, agent_id, outcome, detail}'`; `p6_count_text "$P6_WORK/audit8.txt" app1`.
- **Expected:** at least one `scope_violation` row, outcome `denied`, naming `app:<p06-app's id>` (the delegation from P06-S1); no line holds the app token's text (`0`).

### P06-S9: An agent delegates a narrower permission to another agent [ACCEPTANCE]

**Persona:** Developer (emulating an agent with curl) · **Mode:** both · **Gherkin:** AC-09

- **Who:** A developer whose agent hands one narrow piece of its work to a helper agent.
- **What:** Agent `a1` holds `read:data:*`. A second agent `a2` is registered. `a1` delegates `read:data:report-7` to `a2`.
- **Why:** Multi-agent work depends on agents delegating to agents. The fix must not break it.
- **Steps:** `p6_register_agent p06 a2 '["read:data:*"]'`; `p6_delegate a1 a2 d9 '["read:data:report-7"]'`; `p6_claims d9`; `p6_valid d9`.
- **Expected:** delegation `HTTP 200`, token returned; `d9` is owned by `a2`'s agent id with scope exactly `["read:data:report-7"]`; `d9: valid=true`.

### P06-S10: A Python app built on the SDK still creates agents that a separate service accepts [ACCEPTANCE]

**Persona:** Developer (writes and runs the programs); the outside service is a real consumer · **Tool:** published `agentwrit` Python package · **Mode:** both · **Gherkin:** AC-10 · **Needs:** P06-PC5

- **Who:** A developer whose app is built on the published Python SDK, and the owner of a separate Python service that checks AgentWrit tokens with the same SDK. Neither wrote the broker.
- **What:** The app (inside its `read:data:*` limit) creates two agents through the SDK. The first agent delegates `read:data:report-7` to the second with `Agent.delegate()`. The service is handed both tokens and asks the broker whether to trust them, and looks at the permissions each one carries.
- **Why:** This is the proof from outside the broker that normal multi-agent work still runs, and that no token handed to a customer's service carries operator or app power.
- **Steps:**
  1. Write the app program to `$P6_WORK/sdk_app.py`: `AgentWritApp(BROKER_URL, client_id, client_secret)` from `$P6_WORK/apps/p06.json`; `create_agent(orch_id="p06-orch", task_id="p06-s10a", requested_scope=["read:data:*"])` and a second with task `p06-s10b`; `first.delegate(second.agent_id, ["read:data:report-7"])`; save the first agent's token and the delegated token to `$P6_WORK/tokens/s10agent.token` and `s10deleg.token`; print the two agent ids and `delegated: yes` (never a token).
  2. Write the service program to `$P6_WORK/sdk_service.py`: `agentwrit.validate(BROKER_URL, token)` on the file named by `P6_TOKEN_FILE`; print `valid = <bool>`, the scope, and `reserved permission present: <True|False>` (any scope starting `admin:` or `app:`).
  3. `"$P6_WORK/venv/bin/python" "$P6_WORK/sdk_app.py"`.
  4. The service on `s10agent.token`, then on `s10deleg.token`.
- **Expected:** the app program prints two agent ids and `delegated: yes`; the service says `valid = True` for both, scope `['read:data:*']` and `['read:data:report-7']`, and `reserved permission present: False` for both.

---

## Coverage

| Gherkin | Story |
|---|---|
| Background (broker; app limited to `read:data:*`; an agent with a live token) | PC3, PC4, PC6 |
| AC-01 the 11 Nov escape refused at delegation | S1 |
| AC-02 only an agent may delegate (operator, app) | S2 |
| AC-03 app limit with reserved permissions refused (4 limits) | S3 |
| AC-04 app limit cannot be changed to include them | S4 |
| AC-05 app stored before the upgrade cannot use its reserved limit | S5 (PC2) |
| AC-06 agent cannot register with a reserved permission; launch token still usable | S6 |
| AC-07 pre-upgrade agent token with operator/app permissions refused at 4 routes | S7 (PC2) |
| AC-08 refused delegation by an app in the audit log | S8 |
| AC-09 agent delegates narrower to agent | S9 |
| AC-10 SDK app, agent-to-agent delegation, outside service accepts, no reserved permission | S10 (PC5) |

Also re-run after the fix, as regression (not P0-6 stories): the steps in `tests/p0-4-admin-app-renewal/evidence/known-gap-delegation.md` (its delegation step must now be refused with 403), and P0-4 stories S1 and S8.

## Not confirmed before the run

1. **The exact status for P06-S1.** The spec's contract gives an app token at the delegation route `403 forbidden, "only agents can delegate"`; the app is refused for being an app before its permission is looked at. The story checks for 403 and no token, as the scenario says.
2. **Upgrade in container mode** relies on the database and signing key living in the `broker-data` volume (`docker-compose.yml`: `AA_DB_PATH=/data/data.db`, `AA_SIGNING_KEY_PATH=/data/signing.key`); P06-S7's `p6_valid old7` after the upgrade confirms the key survived.
3. **Token lifetimes.** `old7` is issued with a launch token allowing up to 900 seconds; P06-S7 must finish inside its lifetime (`p6_claims` prints it).
