# Remove the Operator's Launch-Token Route — Acceptance Stories

**Branch:** `fix/remove-admin-launch-tokens` · **Tracker:** `RM-ADMIN-LT`
**Written by:** the test-author on 11 Nov, from the problem write-up (R1 to R12), the design (D1 to D5) and the spec (section 3), before any code. The implementer runs these stories and never changes what they require.
**16 Dec 2026 note (implementer, Claude Code Opus 5.5, plan refresh approved by Devon):** the separate test-author is paused, so the implementer carries these stories. While the work is open they live in the private repo (`.plans/security-tests/remove-admin-launch-tokens/`) and are copied to `tests/remove-admin-launch-tokens/` in the pull request; paths below name the public location. Since P0-6 (merged 16 Dec) no agent can hold an `app:` or `admin:` permission and only agents delegate, so RL-S2 step 3 and RL-S7 step 2 now meet the P0-6 refusals first. RL-S7's own rule ("if the broker refuses delegation here, record it and stop") applies: the run records that refusal as proof the path is shut, and the new "only an app" check is proven by its unit test (`internal/admin/admin_hdl_test.go`). SEC-DELEG (private #12, #13) was fixed by P0-6; the line below was true on 11 Nov.
**Source documents:** `.plans/designs/2026-11-11-remove-admin-launch-tokens-problem.html`, `…-design.html`, `.plans/specs/2026-11-11-remove-admin-launch-tokens-spec.html`, `.plans/implementation/2026-11-11-remove-admin-launch-tokens-plan.html`.

## The change in plain words

An AI agent can only join the system with a one-time invitation called a **launch token**. Until now two parties could write those invitations: an **app** (inside a limit the operator set for it) and the **operator** (with no limit at all, and the agent belonging to no app). We proved on 11 Nov that the operator route let an agent end up with the operator's cancel permission. The operator's route is removed. Only apps write invitations, always inside their limit. A caller that is not an app is refused on the app route as well. The developer seed no longer prints a launch token.

**What this change does not fix** (so no story over-claims): an operator can still register an app with any limit, and an app can still hand its own permissions to an agent by delegation. Those are SEC-DELEG (private issues 12 and 13). Story RL-S7 proves only the one new refusal in spec section 3.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit` and the signing helper `./bin/edsign` | Every story runs the compiled binaries, never `go run` | RL-PC1 | NOT VERIFIED |
| Docker and Docker Compose; broker image builds from this branch and answers health | Container mode (runs first) | RL-PC2 | NOT VERIFIED |
| Broker started from `./bin/broker` answers health | VPS mode (runs second) | RL-PC3 | NOT VERIFIED |
| `curl`, `jq`, `openssl` | Requests, reading answers, generating a secret | RL-PC4 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package in a fresh virtual environment | The outside consumer in RL-S11 | RL-PC5 | NOT VERIFIED |
| Operator command-line tool can reach the broker with the admin secret | Operator steps in every story | RL-PC6 | NOT VERIFIED |

If any row cannot be verified, live testing stops. Container mode (Docker) runs first, VPS mode (bare binary) second, per project rule. Run the verified preconditions once per mode.

## How to run, for every story

Run from the repo root. Source the environment file once per shell: `source tests/remove-admin-launch-tokens/env.sh`. It generates a random admin secret into a private file on first use (nothing secret is in the repo), and defines four small helpers used below. The helpers only do plumbing and print redacted answers (credential values are shown as `<redacted>`):

- `rl_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]` sends exactly one request and prints the HTTP status and the answer.
- `rl_admin_login` / `rl_app_login` sign in and keep the token in a file under `$RL_WORK`.
- `rl_register_agent LAUNCH_TOKEN SCOPE_JSON [TASK]` emulates what an agent does in production: fetch the challenge, sign it with a fresh Ed25519 key (`./bin/edsign`), present both at the registration URL.

One shell command per call: no `&&`, `;` or pipes. State between commands lives in files under `$RL_WORK`, never in shell variables. Evidence files follow `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output piped straight into `tests/remove-admin-launch-tokens/evidence/story-<ID>-<slug>.md`, verdict written only after reading the output. Container and VPS results go in the same file as two sections. **Secret scrub before commit:** evidence must hold no admin secret, client secret, token value or local path; use the redacted helpers, and `jq 'del(.client_secret)'` when showing registration output.

**Container mode.** Fresh start so earlier runs cannot leak in: `docker compose down -v`, then `./scripts/stack_up.sh` (builds the image from the branch), then `curl -s http://127.0.0.1:8080/v1/health`.
**VPS mode.** Stop the container (`docker compose down`), then start the compiled broker in the background with `env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$RL_VPS_DB" AA_SIGNING_KEY_PATH="$RL_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 ./bin/broker > "$RL_WORK/vps/broker.log" 2>&1`, and remove `$RL_WORK/vps/agentwrit.db` first so state is fresh.

**Order within a mode:** PC1 to PC6, then S1, S2, S3, S4, S5, S6, S7, S11, S8, S10, S9, S12, S13, then S14 once (it does not touch the broker). S8 removes the app that S3 to S7 used, so it runs after them. S9 needs its own fresh broker. S13 restarts the broker with seeding on.

---

## Preconditions

### RL-PC1: Compiled binaries exist [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, `ls` · **Mode:** both (built once, used by both)

The developer builds `./bin/broker`, `./bin/awrit` and `./bin/edsign` from the branch and confirms they run.

- **Who:** The developer preparing the test run.
- **What:** Build the two real programs and the small signing helper agents use to prove identity, from the branch under test.
- **Why:** If we test an old build, every result below says nothing about this change, and nobody would know.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `./bin/awrit --help`; `git rev-parse --short HEAD` (record the commit under test).
- **Expected:** All three build with no error; `awrit --help` lists `app`, `audit`, `revoke` and `token` and no launch-token command.

### RL-PC2: Container mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** `docker compose`, `curl` · **Mode:** Container

- **Who:** The developer.
- **What:** Start the broker the way users run it, in Docker, from this branch's code, with an empty database.
- **Why:** Users run the image. If it will not start or still serves an old build, Container-mode results are fiction.
- **Steps:** `docker --version`; `docker compose version`; `docker compose down -v`; `./scripts/stack_up.sh`; `curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health`.
- **Expected:** Health answers HTTP 200 with a healthy status. Record the version in the answer.

### RL-PC3: VPS mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** compiled `./bin/broker`, `curl` · **Mode:** VPS

- **Who:** The developer.
- **What:** Start the compiled broker directly on the machine with an empty database, as it would run on a server.
- **Why:** Docker can hide mistakes (paths, users, environment). The bare binary shows whether the code itself is right.
- **Steps:** Start as described in "VPS mode" above, then `curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health`.
- **Expected:** Health answers HTTP 200. The broker log shows it listening on 127.0.0.1 with no `SEED_` lines.

### RL-PC4: Command-line tools are present [PRECONDITION]

**Persona:** Developer · **Tool:** shell · **Mode:** both

- **Who:** The developer.
- **What:** Confirm `curl`, `jq` and `openssl` are installed.
- **Why:** Without them the stories fail for reasons unrelated to the broker, and a failure could be mistaken for a bug.
- **Steps:** `curl --version`; `jq --version`; `openssl version`.
- **Expected:** Each prints a version.

### RL-PC5: Python SDK installs from the public package index [PRECONDITION]

**Persona:** Developer · **Tool:** Python 3.10+, `pip` · **Mode:** both (installed once)

- **Who:** The developer who will play the outside consumer in RL-S11.
- **What:** Make a fresh virtual environment in `$RL_WORK/venv`, install `agentwrit` from the public package index, and import it. Record the installed version.
- **Why:** RL-S11 is our proof that software we do not control still works. If the package does not install, that proof cannot be made, and the owner must hear it rather than see the story quietly skipped.
- **Steps:** `python3 --version`; `python3 -m venv "$RL_WORK/venv"`; `"$RL_WORK/venv/bin/pip" install agentwrit`; `"$RL_WORK/venv/bin/pip" show agentwrit`; `"$RL_WORK/venv/bin/python" -c "import agentwrit; print(agentwrit.__name__)"`.
- **Expected:** Python is 3.10 or newer, install succeeds, the import prints `agentwrit`. (The docs say the package is `agentwrit` v0.3.0 on the public index; record whatever version is actually installed.)

### RL-PC6: The operator tool reaches the broker [PRECONDITION]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both

- **Who:** The operator.
- **What:** The operator lists registered apps with the command-line tool, which signs in with the admin secret behind the scenes.
- **Why:** Every operator step below depends on this. If sign-in fails, nothing after it can be trusted.
- **Steps:** `source tests/remove-admin-launch-tokens/env.sh`; `./bin/awrit app list`.
- **Expected:** An empty table and "Total: 0" on a fresh broker; no error.

---

## Acceptance stories

### RL-S1: The operator's launch-token route no longer exists [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** curl (through `rl_call`) · **Mode:** both · **Covers:** R1, spec section 3 rows 1 and 2

- **Who:** The security reviewer. Their job is to check that a door we meant to close is really closed, for every kind of caller.
- **What:** Until now the operator could ask the broker for an agent invitation with no limit. We removed that. The reviewer signs in as the operator and sends the old request, then repeats it with other callers and other request types.
- **Why:** If this route still answers, a stolen operator login can mint agents with any permissions, outside any app. We proved on 11 Nov that this reached the operator's cancel power.
- **Steps:**
  1. `source tests/remove-admin-launch-tokens/env.sh`, then `rl_admin_login`.
  2. `rl_call POST /v1/admin/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-old-route","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'`
  3. Repeat step 2 with no token (`none`), then with GET and DELETE and the operator token.
  4. Count what was created: `./bin/awrit --json audit events --event-type launch_token_issued` (record the `total`; it must be 0 on a fresh broker).
- **Expected:** Every request in steps 2 and 3 answers **HTTP 404**, the same "not found" answer the broker gives any unknown address. No `launch_token` appears in any answer. The audit trail has no launch-token-issued event. (Before the change, step 2 answered 201.)

### RL-S2: The escalation proven on 11 Nov is closed at the operator door [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** curl (through `rl_call`), `awrit` for the audit read · **Mode:** both · **Covers:** R1, R3

- **Who:** The security reviewer, replaying the attack that was proven live on 11 Nov.
- **What:** That attack asked the operator route for an invitation carrying the operator's own cancel permission, registered an agent with it, and used the agent to cancel tokens. The reviewer replays the first step with the same request, and tries the only other route that creates invitations.
- **Why:** An agent holding the operator's cancel permission can switch off any other agent's access, or anyone's evidence of what happened. If any route hands out that invitation to an operator token, the 11 Nov hole is still open.
- **Steps:**
  1. `rl_admin_login`.
  2. `rl_call POST /v1/admin/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-escalate","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'`
  3. `rl_call POST /v1/app/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-escalate","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'`
  4. `./bin/awrit --json audit events --event-type launch_token_issued` and `./bin/awrit --json audit events --event-type agent_registered`.
- **Expected:** Step 2 is HTTP 404. Step 3 is HTTP 403 `insufficient_scope`. Both audit reads show `total` 0 (no invitation was ever issued, so no agent could register). Note in the verdict that this closes the operator door only, not the delegation path (SEC-DELEG).

### RL-S3: The operator registers an app, the first step of the new first-run path [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Covers:** R4, R5

- **Who:** The operator, setting up the system for a team for the first time.
- **What:** With the operator route gone, the operator's job is to register an app and decide its limit. The operator registers an app that may only read data and write logs, then lists it and views it.
- **Why:** If this step breaks, nobody can get an agent into a fresh system at all, because the app is now the only way in.
- **Steps:**
  1. `./bin/awrit --json app register --name rl-pipeline --scopes "read:data:*,write:logs:*" > "$RL_WORK/app.json"` (the credentials are saved to a private file, not shown).
  2. `jq 'del(.client_secret)' "$RL_WORK/app.json"` (show the result without the secret).
  3. `./bin/awrit app list`, then `./bin/awrit app get <app_id from step 2>`.
- **Expected:** Registration returns an app id, a client id and a client secret. The app appears in the list as active, with exactly the two scopes. The secret never appears in the evidence.

### RL-S4: The app creates a launch token and an agent joins [ACCEPTANCE]

**Persona:** App (the registered software) · **Tool:** curl · **Mode:** both · **Covers:** R2, R5 · **Needs:** RL-S3

- **Who:** The app, the real production caller. It runs unattended, holds its own credentials, and starts agents for its tasks. We emulate it by sending the same requests it would send.
- **What:** The app signs in with the credentials the operator gave it, writes a launch token for one agent inside its limit, and the agent uses it to join and receive its own short-lived token. A third party (any service) then checks that token with the broker.
- **Why:** This is now the only way an agent gets in. If it fails, every customer's agents are locked out.
- **Steps:**
  1. `rl_app_login`.
  2. `rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-reader","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'` and keep the launch token from `$RL_WORK/last.body` for step 3: `jq -r .launch_token "$RL_WORK/last.body" > "$RL_WORK/launch.token"`.
  3. Immediately (the launch token lives about a minute, the challenge 30 seconds): `rl_register_agent "$(cat "$RL_WORK/launch.token")" '["read:data:*"]' rl-task-s4`.
  4. `rl_call POST /v1/token/validate none "$(jq -nc --rawfile t "$RL_WORK/agent.token" '{token:($t|rtrimstr("\n"))}')"`.
- **Expected:** App sign-in HTTP 200. Launch token creation **HTTP 201**, answer carries a launch token (shown redacted). Agent registration succeeds and returns an agent id and expiry. Validation answers `valid: true`. The request, answer shape and status codes are the same as before the change (R2).

### RL-S5: A launch token outside the app's limit is still refused and recorded [ACCEPTANCE]

**Persona:** App · **Tool:** curl, `awrit` for the audit read · **Mode:** both · **Covers:** R2 · **Needs:** RL-S4

- **Who:** The app, asking for more than the operator allowed. Realistic: a bug or a compromised app trying to widen its reach.
- **What:** The app (limit: read data, write logs) asks for an invitation carrying the operator's cancel permission, then for one carrying a data permission it was never given.
- **Why:** The limit is the safety rail between "an app" and "the whole system". If it stops holding, one buggy app can give agents powers nobody approved.
- **Steps:**
  1. `rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-greedy","allowed_scope":["admin:revoke:*"],"max_ttl":300,"ttl":60}'`
  2. `rl_call POST /v1/app/launch-tokens "$RL_WORK/app.token" '{"agent_name":"rl-greedy","allowed_scope":["read:data:*","delete:data:*"],"max_ttl":300,"ttl":60}'`
  3. `./bin/awrit audit events --event-type scope_ceiling_exceeded`
- **Expected:** Both requests **HTTP 403** `forbidden`, the answer naming the app's allowed scopes; no launch token. The audit trail shows two `scope_ceiling_exceeded` events with outcome `denied`, for this app.

### RL-S6: The operator's token is still refused on the app route [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** curl (through `rl_call`) · **Mode:** both · **Covers:** R3

- **Who:** The security reviewer. Removing one route must not quietly open the other.
- **What:** The reviewer presents the operator's token at the app's launch-token address.
- **Why:** If the operator token worked here, the operator would be back to writing unlimited invitations, through the other door.
- **Steps:** `rl_admin_login`, then `rl_call POST /v1/app/launch-tokens "$RL_WORK/admin.token" '{"agent_name":"rl-op-on-app","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'`.
- **Expected:** **HTTP 403** `insufficient_scope`, naming the missing app permission. Nothing created.

### RL-S7: A caller that is not an app is refused on the app route [ACCEPTANCE]

**Persona:** Security Reviewer · **Tool:** curl (through `rl_call`), `awrit` for the audit read · **Mode:** both · **Covers:** spec section 3 (the one new behaviour), R1, R11 · **Needs:** RL-S4

- **Who:** The security reviewer, checking the one new rule: only an app may write launch tokens.
- **What:** The app gives one of its own agents the "create launch tokens" permission by delegation (a path that exists today and is not being fixed here). That agent is not an app. It then calls the app's launch-token address. Before this change the broker accepted it with no limit check; now it must refuse.
- **Why:** This is the last step of the 11 Nov escape: an agent writing invitations with no one's limit applied. If the refusal is missing, the new rule does nothing, and the route removal can be bypassed by calling the other route as an agent.
- **Steps:**
  1. From RL-S4 the agent id is in `$RL_WORK/agent.json` (`jq -r .agent_id "$RL_WORK/agent.json"`). Make sure the app token is current (`rl_app_login`).
  2. The app delegates: `rl_call POST /v1/delegate "$RL_WORK/app.token" "$(jq -nc --arg to "$(jq -r .agent_id "$RL_WORK/agent.json")" '{delegate_to:$to, scope:["app:launch-tokens:*"]}')"`, then `jq -r .access_token "$RL_WORK/last.body" > "$RL_WORK/delegated.token"`.
  3. The agent calls the app route: `rl_call POST /v1/app/launch-tokens "$RL_WORK/delegated.token" '{"agent_name":"rl-by-agent","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'`.
  4. `./bin/awrit audit events --event-type launch_token_denied`.
- **Expected:** Step 2 succeeds (HTTP 200 or 201; if the broker refuses delegation here, record it and stop: the story cannot be run as written and the owner is told). Step 3 is **HTTP 403** `forbidden` with the detail "launch tokens can only be created by an app". No launch token. Step 4 shows a `launch_token_denied` event with outcome `denied`. Verdict wording: this is the one new refusal, not the SEC-DELEG fix.

### RL-S8: Everything else the operator does still works [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Covers:** R4 · **Needs:** RL-S3 to RL-S7 done first

- **Who:** The operator, in a normal week.
- **What:** The operator reviews the audit trail, updates the app's limit, cancels the agent from RL-S4, and finally removes the app.
- **Why:** Removing a route must not damage the operator's other tools. If cancel or audit broke, the operator could neither stop a bad agent nor see what happened.
- **Steps:**
  1. `./bin/awrit audit events --limit 100` (the trail should show app registration, app sign-in, the launch token issued, the agent registered, the two denials from RL-S5 and the one from RL-S7).
  2. `./bin/awrit app update --id <app_id> --scopes "read:data:*"`, then `./bin/awrit app get <app_id>`.
  3. `./bin/awrit revoke --level agent --target <agent_id from RL-S4>`, then check the agent's token: `rl_call POST /v1/token/validate none "$(jq -nc --rawfile t "$RL_WORK/agent.token" '{token:($t|rtrimstr("\n"))}')"`.
  4. `./bin/awrit app remove --id <app_id>`, then `rl_app_login`.
- **Expected:** The audit table lists those events and shows no client secret or token text. The app's limit now reads only `read:data:*`. The cancel reports revoked and validation answers `valid: false`. App removal reports `inactive`, and the app can no longer sign in (HTTP 401). Same commands, same result shapes as before the change.

### RL-S9: A newcomer follows the README quick start and ends with a registered agent [ACCEPTANCE]

**Persona:** Developer (a newcomer who has only the README) · **Tool:** exactly the commands the README gives (curl, `docker run`, and `awrit` where the README says) · **Mode:** Container; VPS only if the README has a bare-binary path (then run that path too) · **Covers:** R5, R6, R8

- **Who:** A developer who found the project on GitHub and has never seen the code.
- **What:** Run the README quick start on a brand-new broker, every command in order, copied from the file as it stands on the branch, then follow where it sends you to register an agent. Today the quick start is broken: it sends fields the broker does not accept and uses the route being removed.
- **Why:** The quick start is the first thing every prospective user runs. If it fails, we lose them in five minutes, and nobody on the team would know until someone complained.
- **Steps:**
  1. Fresh start: `docker compose down -v`; remove any container named `agentwrit` left over from earlier runs. Use a fresh admin secret as the README says.
  2. Run each quick-start command from `README.md` in order, unedited, with one disclosed change: where the README says `devonartis/agentwrit:latest`, run the image built from this branch (`docker compose build broker` gives it; tag it locally and use that tag). Record the change in the evidence.
  3. Follow the "next steps" the README gives to register an agent with the launch token the quick start produced (Python SDK or the curl walkthrough in `docs/getting-started-user.md`), until the agent holds a token.
  4. Check the agent token with the validate request.
  5. `grep -n "admin/launch-tokens" README.md` (see RL-S14 for the allowed history lines).
- **Expected:** Every command works as written (a placeholder the README tells you to replace is the only thing you edit). The quick start now includes registering an app, signing in as the app and creating the launch token. It ends with a registered agent whose token validates `true`. Nothing in the README sends the reader to the removed route. If any command fails, the verdict is FAIL and the README, not the story, is what needs fixing.

### RL-S10: The getting-started guides run as written [ACCEPTANCE]

**Persona:** Operator (for the operator guide) and Developer (for the user guide) · **Tool:** the commands in the guides (`awrit` and curl, as each guide says) · **Mode:** both · **Covers:** R5, R8

- **Who:** A new operator reading `docs/getting-started-operator.md` ("The Bootstrap Flow"), then a new developer reading `docs/getting-started-user.md`.
- **What:** Run the bootstrap section of each guide against a fresh broker, command by command, as written.
- **Why:** These two pages are where people learn how to run the system. A guide that teaches a route that is gone produces a wrong first impression and support tickets.
- **Steps:** Fresh broker. Run the commands of the operator guide's bootstrap flow in order, then the launch-token and registration steps of the user guide, with the credentials each guide tells you to create. Place the guide's own commands in the evidence, with output.
- **Expected:** Each guide leads to a registered agent without an error. Neither guide uses the removed route. Each shows the app path: operator registers an app, the app signs in, the app creates the launch token. (Where a guide asks for a value only the operator can supply, such as the client secret from the previous step, that is allowed; any other edit means FAIL.)

### RL-S11: The Python SDK, an outside consumer, still creates agents through an app [ACCEPTANCE]

**Persona:** App, using the Python SDK as software outside our control (the one deliberate exception to "App uses curl") · **Tool:** Python SDK from the public package index, `awrit` for the operator setup · **Mode:** both · **Covers:** R2 · **Needs:** RL-PC5

- **Who:** A developer's application written in Python with the published `agentwrit` package, which we do not own and cannot change. Its operator set it up with `awrit` first.
- **What:** The operator registers an app with the limit "read data". The Python program signs in as the app, creates an agent for one customer's data, checks the token with the broker, tries to create an agent with the operator's cancel permission, then releases the agent.
- **Why:** It is the proof that nothing a real third party depends on broke. The package never used the removed route, and this is how we know. If it fails, every Python customer is down on upgrade.
- **Steps:**
  1. Operator: `./bin/awrit --json app register --name rl-sdk-app --scopes "read:data:*" > "$RL_WORK/sdk-app.json"`.
  2. Write the consumer program, as one command, to a file outside the repo:
     ```
     cat > "$RL_WORK/sdk_consumer.py" << 'PY'
     import json, os
     from agentwrit import AgentWritApp, validate
     creds = json.load(open(os.environ["RL_APP_JSON"]))
     broker = os.environ["BROKER_URL"]
     app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
     agent = app.create_agent("rl-orch", "rl-sdk-task", ["read:data:customer-7291"])
     print("agent created inside the limit: yes")
     print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
     try:
         app.create_agent("rl-orch", "rl-sdk-greedy", ["admin:revoke:*"])
         print("asking beyond the limit: ALLOWED (unexpected)")
     except Exception as e:
         print("asking beyond the limit: refused with", type(e).__name__)
     agent.release()
     print("validate after release, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
     PY
     ```
  3. Run it with the SDK's own interpreter: `env RL_APP_JSON="$RL_WORK/sdk-app.json" "$RL_WORK/venv/bin/python" "$RL_WORK/sdk_consumer.py"`.
  4. Operator: `./bin/awrit audit events --event-type launch_token_issued` (one event for the app's agent).
- **Expected:** The program prints: agent created inside the limit; `valid = True` after create; the beyond-the-limit request refused with an authorization error; `valid = False` after release. The audit trail shows the launch token issued to this app's agent and a `scope_ceiling_exceeded` denial. Record the installed SDK version in the evidence. If the SDK's calls differ from the program above (names or fields), the verdict records what the SDK actually exposes and the program is adjusted by the test-author, not the implementer.

### RL-S12: The CI smoke gate and the integration script run through an app [ACCEPTANCE]

**Persona:** Developer (a contributor whose pull request runs the gate) · **Tool:** the two scripts as committed, `grep` · **Mode:** both (against each running broker) · **Covers:** R7

- **Who:** A contributor opening a pull request. The required CI check `smoke-l25` runs `scripts/smoke/core-contract.sh`.
- **What:** Run `scripts/smoke/core-contract.sh` and `tests/sec-l2b/integration.sh` against the running broker, as CI does. Both used to get their launch token from the operator route. Also check they no longer mention it.
- **Why:** `smoke-l25` is a required gate. If it breaks, no pull request can merge, and if it were quietly changed to skip the step, we would have lost our only automatic check of the core flow.
- **Steps:**
  1. `grep -c "admin/launch-tokens" scripts/smoke/core-contract.sh` and the same for `tests/sec-l2b/integration.sh`.
  2. `./scripts/smoke/core-contract.sh` with `AA_ADMIN_SECRET` set from `env.sh` (`env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" BROKER_URL="$BROKER_URL" ./scripts/smoke/core-contract.sh`).
  3. `env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" BROKER_URL="$BROKER_URL" ./tests/sec-l2b/integration.sh`.
  4. Read the smoke script's header: it must list the new steps (register app, app signs in, app creates launch token).
- **Expected:** Step 1 prints 0 for both files. The smoke script ends `L2.5 SMOKE: PASS` with every numbered step passing, including agent registration, validate, revoke, and the out-of-scope refusal. The integration script ends with no failures. The header describes the app path. The real CI run (`smoke-l25` on the pull request) is checked at PR time and noted in the evidence README as pending until then.

### RL-S13: The developer seed no longer prints a launch token [ACCEPTANCE]

**Persona:** Developer · **Tool:** compiled `./bin/broker` or `docker compose`, `curl` · **Mode:** both · **Covers:** R10, spec section 3 last row

- **Who:** A developer starting a throwaway broker for local work with the seed switch on.
- **What:** Start the broker with `AA_SEED_TOKENS=true`. Before, it printed an all-powerful launch token (every permission, no app) next to a seed operator token. Now only the operator token.
- **Why:** An all-powerful invitation printed on every dev start is the removed route by another name. If it comes back, developers keep an unlimited, app-less way to make agents, and some will copy it into scripts.
- **Steps:**
  1. Restart the broker with seeding on. Container: `docker compose down`, then `env AA_SEED_TOKENS=true AA_ADMIN_SECRET="$AA_ADMIN_SECRET" ./scripts/stack_up.sh`, then `docker compose logs --no-log-prefix broker > "$RL_WORK/seed.log"`. VPS: stop the broker, remove the database file, start it with `AA_SEED_TOKENS=true` added to the command in "VPS mode", and read `$RL_WORK/vps/broker.log`.
  2. Count lines: `grep -c "^SEED_LAUNCH_TOKEN=" "$RL_WORK/seed.log"` and `grep -c "^SEED_ADMIN_TOKEN=" "$RL_WORK/seed.log"` (use the VPS log path in VPS mode). Never print the token values.
  3. Check the seed operator token still works: `sed -n 's/^SEED_ADMIN_TOKEN=//p' "$RL_WORK/seed.log" > "$RL_WORK/seed-admin.token"`, then `rl_call GET /v1/admin/apps "$RL_WORK/seed-admin.token"`.
  4. Check the seed token cannot reach the old route: `rl_call POST /v1/admin/launch-tokens "$RL_WORK/seed-admin.token" '{"agent_name":"rl-seed","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'`.
- **Expected:** Zero lines for the launch token, one for the operator token. Step 3 HTTP 200 (operator token kept, R10 and D2). Step 4 HTTP 404. Restart without the seed switch afterwards.

### RL-S14: Docs and the changelog tell the truth about the removal [ACCEPTANCE]

**Persona:** Security Reviewer (reading as a customer would) · **Tool:** `grep`, reading the files · **Mode:** CLI-only (no broker) · **Covers:** R8, R9, R12

- **Who:** The security reviewer, who checks that the public record matches the code.
- **What:** Search the public docs for the removed route and read the changelog entry and the decision record.
- **Why:** Customers act on the docs. A page that still teaches a route that answers 404 loses trust, and a changelog that does not call the change breaking lets customers upgrade blind. A changelog that claims the change fixes more than it does is worse: it makes people think the escalation problem is solved.
- **Steps:**
  1. `grep -rn "admin/launch-tokens" README.md docs` and `grep -c "/v1/admin/launch-tokens" docs/api/openapi.yaml`.
  2. Read the matches. Each one that remains must be a history line that says the route was removed (changelog, Decision 10), never an instruction.
  3. `grep -n "Removed" CHANGELOG.md` and read the top Unreleased entry.
  4. Read Decision 10 in `docs/design-decisions.md` and the section in `docs/roles.md` about who creates launch tokens.
  5. `grep -rn "TD-013" internal cmd` (comments must no longer treat it as an open question).
- **Expected:** The OpenAPI file has 0 matches. Every other remaining mention is clearly history. `CHANGELOG.md` has a "Removed (breaking)" entry under Unreleased that names the route, says to use `POST /v1/app/launch-tokens` through a registered app, and says plainly what it does not fix (apps with broad limits, delegation). Decision 10 says removed, when and why. `roles.md` explains why only apps create launch tokens. No code comment calls the operator bypass an open design question.

---

## Coverage

| Requirement | Stories |
|---|---|
| R1 old route creates nothing | RL-S1, RL-S2, RL-S13 |
| R2 app route unchanged | RL-S4, RL-S5, RL-S11 |
| R3 operator token refused on app route | RL-S2, RL-S6 |
| R4 operator's other work unchanged | RL-S3, RL-S8 |
| R5 first-run path through an app | RL-S3, RL-S4, RL-S9, RL-S10 |
| R6 README quick start runs | RL-S9 |
| R7 smoke and sec-l2b on the app path | RL-S12 |
| R8 no doc teaches the route | RL-S9, RL-S10, RL-S14 |
| R9 CHANGELOG records it as breaking | RL-S14 |
| R10 dev seed | RL-S13 |
| R11 comments | RL-S14 (step 5); the rest is code review |
| R12 decision recorded | RL-S14 (TD-001 and the F04 spec live in the private repo and are checked at records time, not here) |
| Spec section 3, non-app caller refused | RL-S7 |

`regression.sh` re-runs the unchanged behaviour (app route, operator tools, old route staying 404, the non-app refusal) in one pass for both modes; it is a guard, not evidence.

At least one `[ACCEPTANCE]` story uses a real consumer outside the broker: RL-S11 (the published Python SDK), with RL-S9 (a newcomer following the README) and RL-S4 (an agent registering and a third party validating its token) as supporting proof.
