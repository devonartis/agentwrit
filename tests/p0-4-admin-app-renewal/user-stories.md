# P0-4: Only Agent Tokens Can Be Renewed — Acceptance Stories

**Branch:** `fix/p0-4-admin-app-renewal` · **Tracker:** `PATCH-12` · **Private issue:** #8 (SEC-RENEW-7)
**Written by:** the implementer, from the approved Gherkin (`.plans/specs/P0/P0-4-admin-and-app-token-renewal/acceptance.feature`, AC-01 to AC-08) and the approved spec decisions D1 and D2, before any code (owner rule of 12 Dec 2026: the separate test-author is paused). No scenario's requirement was changed. The owner waived his approval of these stories on 15 Dec 2026 ("Finish p0-4 fix without owner approving story").

## The change in plain words

The broker has a door, `POST /v1/token/renew`, that swaps a live token for a fresh one. It exists for agents on long tasks. Today it does not check who owns the token, so a stolen operator token (the most powerful token there is) or a stolen app token can be renewed again and again and never dies.

After the fix, only agent tokens are renewed. An operator or app token gets **403**, type `forbidden`, text "only agent tokens can be renewed" (D2). No new token is handed out, the presented token is **not** cancelled (so a thief poking the door cannot lock the real owner out), and the audit log records `token_renewal_failed`, outcome `denied`, naming the owner (D1: operator and app tokens are both refused). Operators and apps already sign in again when their token runs out; that does not change.

**Not covered here** (already filed, so no story over-claims): an agent token that carries operator permissions (P0-6); app removal not stopping live tokens at once (P1-4).

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit`, `./bin/edsign` | Compiled binaries only | P04-PC1 | NOT VERIFIED |
| `curl`, `jq` 1.6+, `openssl` | Requests, reading answers, the random admin secret | P04-PC1 | NOT VERIFIED |
| Docker and Docker Compose; image built from this branch | Container mode (runs first) | P04-PC2 | NOT VERIFIED |
| `./bin/broker` started on the host | Bare-binary mode (runs second) | P04-PC3 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package in a fresh virtual environment | The outside consumer in P04-S8 | P04-PC4 | NOT VERIFIED |
| `awrit` reaches the broker; an app limited to `read:data:*` | Every story's starting point (Gherkin background) | P04-PC5 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told.

## How to run, for every story

From the repo root, `source tests/p0-4-admin-app-renewal/env.sh` once per shell. It makes a random admin secret in a private work folder (`$P4_WORK`, outside the repo; nothing secret is in the repo) and defines plumbing helpers that print answers with every credential shown as `<redacted>`:

- `p4_mode container|vps`, then `p4_broker default|short-ttl|seed` (re)starts the broker with one setting: as shipped, operator tokens living 15 seconds, or development seed tokens on.
- `p4_admin_token NAME` (a live operator token, as a thief would copy it in transit), `p4_app_token APP NAME` (an app signs in), `p4_register_agent APP NAME SCOPE_JSON` (an app creates an agent the production way).
- `p4_renew NAME` asks for renewal and says whether a new token came back. `p4_audit_route NAME` tries the operator token on its own route (the audit log). `p4_launch NAME` tries the app token on its own route (create a launch token). `p4_thief_loop NAME` repeats a renewal attempt every 5 seconds for 30 seconds. `p4_valid NAME` asks "is this token valid?" as a resource server would.
- `p4_claims NAME` shows who owns a token and its lifetime. `p4_exit CMD...` shows output and the exit code. `p4_count_text FILE NAME` counts lines of FILE holding token NAME's text.

Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected), output piped straight into `tests/p0-4-admin-app-renewal/evidence/story-<ID>-<slug>.md`, verdict only after reading the output. Container and bare-binary results go in the same file as two sections. **Secret scrub before commit:** no admin secret, client secret, token text or local path in evidence; app registration output is shown only through `jq 'del(.client_secret)'`.

**Order per mode:** PC1 (once), PC2 or PC3, PC4 (once), PC5, then S1 to S8. Container mode first, bare-binary second (project rule).
**Fresh state.** Container: `docker compose down -v`, `./scripts/stack_up.sh`, `p4_mode container`. Bare binary: `docker compose down`, `p4_mode vps`, `rm -f "$P4_VPS_DB"`, `p4_broker default`.

---

## Preconditions

### P04-PC1: Compiled binaries and host tools [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, shell · **Mode:** both (once)

- **Who / What:** The developer builds the broker, the operator tool and the agent signing helper from the branch under test, and checks the small host tools exist.
- **Why:** Testing an old build proves nothing about this fix, and nobody would notice.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `git rev-parse --short HEAD`; `curl --version`; `jq --version`; `openssl version`.
- **Expected:** Everything builds; every tool prints a version; the commit is recorded.

### P04-PC2: Container mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** `docker compose`, `curl` · **Mode:** Container

- **Steps:** `docker compose down -v`; `source tests/p0-4-admin-app-renewal/env.sh`; `./scripts/stack_up.sh`; `p4_mode container`; `p4_wait_health`.
- **Expected:** `broker healthy (HTTP 200)`.

### P04-PC3: Bare-binary mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** `./bin/broker`, `curl` · **Mode:** Bare binary

- **Steps:** `docker compose down`; `p4_mode vps`; `rm -f "$P4_VPS_DB"`; `p4_broker default`.
- **Expected:** `broker setting: default (mode: vps)` and `broker healthy (HTTP 200)`.

### P04-PC4: The published Python package installs [PRECONDITION]

**Persona:** Developer · **Tool:** Python, `pip` · **Mode:** both (once)

- **Steps:** `python3 --version`; `python3 -m venv "$P4_WORK/venv"`; `"$P4_WORK/venv/bin/pip" install agentwrit`; `"$P4_WORK/venv/bin/pip" show agentwrit`.
- **Expected:** Python 3.10+; install succeeds; version recorded.

### P04-PC5: The operator tool reaches the broker and registers the app [PRECONDITION]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** Background

- **Steps:** `./bin/awrit app list`; `./bin/awrit --json app register --name p04-app --scopes "read:data:*" > "$P4_WORK/apps/p04.json"`; `jq 'del(.client_secret)' "$P4_WORK/apps/p04.json"`.
- **Expected:** The list prints with no error; registration prints an app id and client id (secret not shown).

---

## Acceptance stories

### P04-S1: Operator and app tokens are refused at renewal [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** `curl` (helpers) · **Mode:** both · **Gherkin:** AC-01 · **Decisions:** D1, D2

- **Who:** The security reviewer, playing someone who has copied a live token they should not have.
- **What:** Ask the renewal door to renew a live operator token, then a live app token.
- **Why:** Today both are renewed, so a stolen operator token lives forever. An operator token can register apps, cancel tokens and read the whole audit trail.
- **Steps:** `p4_admin_token op1`; `p4_claims op1`; `p4_renew op1`; `p4_app_token p04 app1`; `p4_claims app1`; `p4_renew app1`.
- **Expected:** `p4_claims` shows owner `admin` and owner `app:<id>`. Both renewals: `HTTP 403`, type ending `forbidden`, detail `only agent tokens can be renewed`, `new token in the answer: no`.
- **Fails if:** either renewal answers 200 or carries `access_token`.

### P04-S2: A refused renewal does not cancel the real owner's token [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** `curl` (helpers) · **Mode:** both · **Gherkin:** AC-02 · **Decision:** D2

- **Who:** The security reviewer, checking that the refusal does not hurt the legitimate holder.
- **What:** After S1's refused renewals, the same operator token is used on the audit log, and the same app token is used to create a launch token.
- **Why:** If a refused renewal cancelled the token, anyone could lock out the operator or an app by poking the door with a copied token.
- **Steps:** `p4_audit_route op1`; `p4_launch app1`; `p4_valid app1`.
- **Expected:** audit route `HTTP 200`; launch token `HTTP 201`; `app1: valid=true`.

### P04-S3: A stolen operator token cannot outlive its own lifetime [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** `curl` (helpers) · **Mode:** both · **Gherkin:** AC-03

- **Who:** The security reviewer, playing a thief who keeps trying.
- **What:** The broker gives operator tokens 15 seconds. The thief holds a copy and tries to renew it every 5 seconds for 30 seconds, also trying it on the audit log each time.
- **Why:** This is the attack the fix closes: renew before it expires, forever.
- **Steps:** `p4_broker short-ttl`; `p4_admin_token thief`; `p4_claims thief`; `p4_thief_loop thief`.
- **Expected:** lifetime 15 seconds. Every renewal attempt is refused with no new token (403 while the token is alive, 401 once it has expired). The audit route answers 200 up to about t+15s and 401 after.
- **Fails if:** any attempt shows `new token: YES`, or the audit route answers 200 after t+16s.

### P04-S4: The development seed operator token is refused too [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** `curl` (helpers) · **Mode:** both · **Gherkin:** AC-04

- **Who / What:** With development seed tokens switched on, the broker prints an operator token at startup. The reviewer tries to renew it.
- **Why:** The seed token is minted by a different code path; it must not be a back door.
- **Steps:** `p4_broker seed`; `p4_capture_seed`; `p4_claims seed`; `p4_renew seed`; then `p4_broker default`.
- **Expected:** owner `admin`; `HTTP 403`, detail `only agent tokens can be renewed`, no new token.

### P04-S5: The refused renewal is in the audit log with its owner [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** AC-05

- **Who / What:** The operator reads the audit log after an app token's renewal was refused.
- **Why:** A refused renewal of an app or operator token means that token has leaked. If it is not recorded, the operator never learns of the leak.
- **Steps:** `p4_app_token p04 app5`; `p4_renew app5`; `./bin/awrit audit events --event-type token_renewal_failed --outcome denied > "$P4_WORK/audit5.txt"`; `cat "$P4_WORK/audit5.txt"`; `p4_count_text "$P4_WORK/audit5.txt" app5`.
- **Expected:** At least one `token_renewal_failed` row, outcome `denied`, naming `app:<the app id>` and saying renewal is for agents only; the count of token text is `0`.

### P04-S6: The operator keeps working across token lifetimes [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** AC-06

- **Who / What:** With operator tokens living 15 seconds, the operator lists apps, waits 20 seconds, and lists them again.
- **Why:** The fix must not break the operator's normal work; `awrit` signs in again on its own.
- **Steps:** `p4_broker short-ttl`; `p4_exit ./bin/awrit app list`; `sleep 20`; `p4_exit ./bin/awrit app list`; then `p4_broker default`.
- **Expected:** Both print the app table and `exit code: 0`.

### P04-S7: An app signs in again when its token runs out [ACCEPTANCE]

**Persona:** Operator (registers), App (curl) · **Tool:** `awrit`, `curl` · **Mode:** both · **Gherkin:** AC-07

- **Who / What:** An app whose tokens live 60 seconds lets its token expire, then signs in again with its client id and secret and creates a launch token.
- **Why:** This is how apps keep working now that they cannot renew.
- **Steps:** `./bin/awrit --json app register --name p04-short --scopes "read:data:*" --token-ttl 60 > "$P4_WORK/apps/p04short.json"`; `jq 'del(.client_secret)' "$P4_WORK/apps/p04short.json"`; `p4_app_token p04short s7old`; `sleep 62`; `p4_launch s7old`; `p4_app_token p04short s7new`; `p4_launch s7new`.
- **Expected:** first sign-in `expires_in=60`; the expired token is refused (`HTTP 401`); the new sign-in `HTTP 200`; launch token `HTTP 201`.

### P04-S8: A Python agent built on the published SDK still renews, and a separate service accepts the new token [ACCEPTANCE]

**Persona:** Developer (writes and runs the programs); the outside service is a real consumer · **Tool:** published `agentwrit` Python package · **Mode:** both · **Gherkin:** AC-08 · **Needs:** P04-PC4

- **Who:** A developer whose AI agent is built on the published Python SDK, and the owner of a separate Python service that checks AgentWrit tokens with the same SDK. Neither wrote the broker.
- **What:** The agent is created through the SDK, renews with `Agent.renew()`, and hands the new token to the service, which asks the broker whether to trust it.
- **Why:** The fix must not break the one legitimate user of renewal. If agents stop renewing, long tasks fail in the field.
- **Steps:**
  1. Write the agent program to `$P4_WORK/sdk_agent.py`: build `AgentWritApp(BROKER_URL, client_id, client_secret)` from `$P4_WORK/apps/p04.json`; `create_agent(orch_id="p04-orch", task_id="p04-s8", requested_scope=["read:data:*"])`; save the token to `$P4_WORK/tokens/s8old.token`; call `agent.renew()`; save the new token to `$P4_WORK/tokens/s8new.token`; print `renewed: yes` and whether the token changed (never the token).
  2. Write the service program to `$P4_WORK/sdk_service.py`: `agentwrit.validate(BROKER_URL, token)` on the file named by `P4_TOKEN_FILE`; print `service decision: valid = <bool>`.
  3. `"$P4_WORK/venv/bin/python" "$P4_WORK/sdk_agent.py"`.
  4. The service on the new token, then on the old one.
- **Expected:** step 3 prints `renewed: yes` and `token changed: True`; service: new token `valid = True`, old token `valid = False`.

---

## Coverage

| Gherkin | Story |
|---|---|
| Background (broker; app limited to `read:data:*`) | PC2, PC3, PC5 |
| AC-01 refused with 403, no new token | S1 |
| AC-02 refused token still works for its own route | S2 |
| AC-03 stolen operator token dies on time | S3 |
| AC-04 seed operator token refused | S4 |
| AC-05 refusal audited with owner, no token text | S5 |
| AC-06 operator keeps working across lifetimes | S6 |
| AC-07 app signs in again after expiry | S7 |
| AC-08 SDK agent renews; outside service accepts | S8 |

## Not confirmed before the run

1. AC-03 after expiry: the renewal door answers 401 (the token is dead before the new check is reached). The Gherkin only asks that every attempt is refused; 401 after expiry is still a refusal.
2. `awrit` signs in on every command (S6 relies on it); if it caches a token, S6 shows it.
