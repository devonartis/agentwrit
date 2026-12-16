# P3-2: An Invitation Lasts at Most 30 Seconds and Works Once — Acceptance Stories

**Branch:** `fix/p3-2-launch-token-limits` · **Private issue:** agentwrit-dev#23
**Written by:** the implementer (Claude Code, Opus 5.5) on 16 Dec 2026 from the scenarios in `.plans/implementation/2026-12-16-p3-2-launch-token-limits-plan.html`, before any code. The separate test-author is paused (owner rule, 12 Dec); a fix's stories need no approval (owner rule, 16 Dec). The live run is done by a separate agent, which never changes what a story requires.
**Private until the fix merges** (security rule). At merge they are copied to `tests/p3-2-launch-token-limits/`; paths below name the private location.

## The change in plain words

An AI agent joins AgentWrit with an invitation called a **launch token**, which its app creates. Until now the app chose how long the invitation lived and whether it could be used again, with no limit: on 16 Dec an app made an invitation that lived a whole year and two different agents joined with it. If such an invitation leaks, strangers can keep signing up agents for a year. After this fix the broker refuses (HTTP 400) any invitation asked to live longer than 30 seconds, or to be reusable, and every invitation is used up the first time an agent joins with it. Normal invitations (30 seconds or less, one use) work exactly as before.

**What this fix does not change** (so no story over-claims): how long the *agent's* own token lives (`max_ttl`, a separate fix), and whether a second attempt to reuse an invitation is written to the audit trail (a separate fix). A reusable invitation made before the upgrade cannot be tested live: invitations are kept only in memory, so restarting the broker to upgrade it already removes them. That part is proven by a unit test.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit`, `./bin/edsign` | Every story runs the compiled programs, never `go run` | P32-PC1 | NOT VERIFIED |
| `curl`, `jq`, `openssl`, `uv` | Requests, reading answers, a random secret, running the Python consumers | P32-PC1 | NOT VERIFIED |
| Docker and Docker Compose; the broker image builds from this branch | Container mode (runs first) | P32-PC2 | NOT VERIFIED |
| Broker started from `./bin/broker` answers health | VPS mode (runs second) | P32-PC2 | NOT VERIFIED |
| The operator tool reaches the broker with the admin secret | Operator steps | P32-PC2 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package from the public index | The outside consumer in P32-S6 | P32-PC1 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told. Container mode (Docker) runs first, VPS mode (bare binary) second, per project rule (`AGENTS.md`, `.claude/rules/testing.md`; `tests/LIVE-TEST-TEMPLATE.md` still says VPS first, the rules win).

## How to run, for every story

Run from the repo root. Source the environment file once per shell: `source .plans/security-tests/p3-2-launch-token-limits/env.sh`. It makes a random admin secret in a private file on first use (nothing secret is in the repo) and defines small helpers that only do plumbing and show answers with every credential replaced by `<redacted>`:

- `p32_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]` sends one request and prints the status, the time it was sent (UTC) and the answer.
- `p32_app_login` signs the app in (token kept in `$P32_WORK/app.token`).
- `p32_new_launch_token JSON_BODY` is `p32_call` for the launch-token address that also keeps the launch token for the next step.
- `p32_register_agent SCOPE_JSON [TASK]` emulates what an agent does in production: fetch the challenge, sign it with a fresh key (`./bin/edsign`), present both with the kept launch token.

One shell command per call: no `&&`, `;` or pipes. State between commands lives in files under `$P32_WORK`. Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output straight into `$EVIDENCE_DIR/story-<ID>-<slug>.md`, verdict written only after reading the output. Container and VPS results go in the same file as two sections. **Secret scrub before commit:** no admin secret, client secret, token value or local path in evidence; use the helpers, and `jq 'del(.client_secret)'` when showing registration output.

**Container mode.** `docker compose down -v`, then `./scripts/stack_up.sh` (builds the image from the branch), then `curl -s http://127.0.0.1:8080/v1/health`.
**VPS mode.** `docker compose down`; remove `$P32_VPS_DB` if present; start `env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$P32_VPS_DB" AA_SIGNING_KEY_PATH="$P32_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 ./bin/broker > "$P32_WORK/vps/broker.log" 2>&1` in the background.

**Order within a mode:** PC1 (once), PC2, then S1 to S7. S1 to S6 need the app registered in PC2. App tokens expire; run `p32_app_login` again if a story gets HTTP 401 on the app's own request, and record that you did.

---

## Preconditions

### P32-PC1: Programs and tools are ready [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, shell, `uv` · **Mode:** both (done once)

- **Who:** The developer preparing the test run.
- **What:** Build the broker, the operator tool and the small signing helper from this branch, confirm the command-line tools exist, and confirm the published Python package installs.
- **Why:** If we test an old build, every result below says nothing about this fix. If the Python package does not install, the outside-consumer proof in P32-S6 cannot be made, and the owner must hear that rather than see it skipped.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `git rev-parse --short HEAD` (record the commit); `curl --version`; `jq --version`; `openssl version`; `uv --version`; `uv run --no-project --with agentwrit python -c "import agentwrit, importlib.metadata as m; print('agentwrit', m.version('agentwrit'))"`.
- **Expected:** All three programs build with no error. Each tool prints a version. The last command prints `agentwrit` and its installed version (record it).

### P32-PC2: Broker up on a fresh state, app registered [PRECONDITION]

**Persona:** Operator (registration and listing with `awrit`); Developer for the health check (curl) · **Tool:** `docker compose` or `./bin/broker`, `curl`, `awrit` · **Mode:** both

- **Who:** The operator, setting up an app the way they would on day one.
- **What:** Start the broker fresh (Container mode, then VPS mode, as in "How to run"), check health, register one app whose limit is "read data", and list it.
- **Why:** Every later story is the app asking for invitations. If the app cannot be set up, nothing below can be trusted.
- **Steps:**
  1. Start the broker for this mode; `curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health`.
  2. `./bin/awrit --json app register --name p32-app --scopes "read:data:*" > "$P32_WORK/app.json"`
  3. `jq 'del(.client_secret)' "$P32_WORK/app.json"`
  4. `./bin/awrit app list`
- **Expected:** Health HTTP 200. The app is registered (app id and client id shown, secret not shown) and listed as active with `read:data:*`.

---

## Acceptance stories

### P32-S1: A year-long invitation is refused [ACCEPTANCE]

**Persona:** App · **Tool:** curl (through `p32_call`) · **Mode:** both · **Covers:** the 16 Dec reproduction (recheck P3-2, `repros/p23/live1.out`)

- **Who:** The app, the software that creates invitations for its agents. We emulate it by sending the same request it would send. Realistic cause: a bug, a copied example, or an attacker who controls the app's code.
- **What:** The app asks for an invitation that lives one year (31,536,000 seconds), exactly as in the 16 Dec reproduction, which the broker accepted that day.
- **Why:** A year-long invitation that leaks (in a log, a build setting, a chat message) lets anyone sign up agents for this app for a year. That is a standing back door with this app's permissions.
- **Steps:**
  1. `p32_app_login`
  2. `p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-year","allowed_scope":["read:data:*"],"ttl":31536000}'`
  3. Same request with the reusable flag as well, as on 16 Dec: `p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-year","allowed_scope":["read:data:*"],"ttl":31536000,"single_use":false}'`
- **Expected:** Both answer **HTTP 400** `invalid_request` with the detail "ttl must be between 1 and 30 seconds". No `launch_token` field in either answer. (Before the fix: HTTP 201 with an expiry one year away.)

### P32-S2: Any lifetime outside 1 to 30 seconds is refused [ACCEPTANCE]

**Persona:** App · **Tool:** curl (through `p32_call`) · **Mode:** both

- **Who:** The app.
- **What:** The app asks for invitations that live 31 seconds (one over the limit), 300 seconds (the value an old README example used), 0 seconds, and minus 5 seconds.
- **Why:** The limit must hold at its edge, not only for absurd values. An invitation that quietly lives 5 minutes instead of 30 seconds gives a leak ten times the window. Zero and negative values must not slip through as "use some default".
- **Steps:** `p32_app_login`, then one call per value of `ttl`: 31, 300, 0, -5:
  `p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-edge","allowed_scope":["read:data:*"],"ttl":31}'` (repeat with 300, 0, -5).
- **Expected:** All four answer **HTTP 400** `invalid_request`, "ttl must be between 1 and 30 seconds", with no `launch_token` in the answer. No silent shortening: nothing is created.

### P32-S3: A reusable invitation is refused [ACCEPTANCE]

**Persona:** App · **Tool:** curl (through `p32_call`) · **Mode:** both

- **Who:** The app. Our own docs used to tell orchestrators to ask for reusable invitations, so a real app may still send this.
- **What:** The app asks for an invitation with `single_use` set to false, with an allowed lifetime (30 seconds), so only the reuse rule is tested.
- **Why:** A reusable invitation lets a second, unknown party join with the same pass as the intended agent, and nobody can tell which agent was meant. One invitation, one agent.
- **Steps:** `p32_app_login`, then `p32_call POST /v1/app/launch-tokens "$P32_WORK/app.token" '{"agent_name":"p32-reuse","allowed_scope":["read:data:*"],"ttl":30,"single_use":false}'`
- **Expected:** **HTTP 400** `invalid_request`, detail "launch tokens are single use; single_use:false is not allowed". No `launch_token` in the answer.

### P32-S4: A normal invitation still works, and only once [ACCEPTANCE]

**Persona:** App (creates the invitation, with curl); the agent's registration is emulated with curl through `p32_register_agent` · **Tool:** curl · **Mode:** both

- **Who:** The app, doing its everyday job: inviting one agent for one task.
- **What:** The app asks for an invitation of 30 seconds, marked one-use; an agent joins with it; then a second agent tries to join with the same invitation. Then the app asks for an invitation with no lifetime and no flag at all, the shortest request a developer can write.
- **Why:** A fix that breaks normal invitations stops every customer's agents from starting. And if the second agent in step 3 gets in, the invitation was not really single-use, which is the leak this fix closes.
- **Steps:**
  1. `p32_app_login`
  2. `p32_new_launch_token '{"agent_name":"p32-normal","allowed_scope":["read:data:*"],"ttl":30,"single_use":true}'`
  3. Immediately: `p32_register_agent '["read:data:*"]' p32-task-s4a`
  4. Immediately again, same invitation, a second agent: `p32_register_agent '["read:data:*"]' p32-task-s4b`
  5. `p32_new_launch_token '{"agent_name":"p32-default","allowed_scope":["read:data:*"]}'`
- **Expected:** Step 2 **HTTP 201**; `expires_at` is no more than 30 seconds after the "sent" time shown. Step 3 **HTTP 200** with an agent id and a token (redacted). Step 4 **HTTP 401** `unauthorized`, detail mentioning the launch token was already consumed. Step 5 **HTTP 201**; `expires_at` about 30 seconds after the "sent" time.

### P32-S5: An invitation not used in time stops working [ACCEPTANCE]

**Persona:** App (creates the invitation); agent registration emulated with curl · **Tool:** curl · **Mode:** both

- **Who:** The app, inviting an agent that starts too late.
- **What:** The app asks for an invitation that lives 5 seconds. The agent waits 7 seconds, then tries to join.
- **Why:** The short lifetime is only worth something if the broker really stops honouring the invitation when it ends. Otherwise the 30-second limit is a label, not a control.
- **Steps:**
  1. `p32_app_login`
  2. `p32_new_launch_token '{"agent_name":"p32-late","allowed_scope":["read:data:*"],"ttl":5}'`
  3. `sleep 7`
  4. `p32_register_agent '["read:data:*"]' p32-task-s5`
- **Expected:** Step 2 **HTTP 201** with `expires_at` 5 seconds after "sent". Step 4 **HTTP 401** `unauthorized`, detail saying the launch token expired. No agent id in the answer.

### P32-S6: Software outside the broker: the Python SDK still works; a plain Python app is refused the old way [ACCEPTANCE]

**Persona:** App, as software outside our control: (a) a program using the published `agentwrit` Python package, (b) a plain Python program using only the standard library, acting as an app that was written against the old docs. This is the deliberate exception to "App uses curl", because the point is a real consumer outside the broker. · **Tool:** `uv run` (Python), `awrit` for the operator's audit read · **Mode:** both · **Needs:** P32-PC1, P32-PC2

- **Who:** Developers' applications written in Python. We do not own the published package and cannot change it on upgrade day.
- **What:** (a) The SDK program signs in as the app, creates an agent, and checks the agent's token with the broker. (b) The plain program signs in as the app and asks for a one-hour invitation and a reusable one, the way the old docs taught.
- **Why:** If the published SDK asks for a long or reusable invitation under the hood, every Python customer breaks on upgrade, and we must know before merge. If the plain program still gets an invitation, the fix does not hold for software we do not control.
- **Steps:**
  1. Write the SDK program, as one command, to a file outside the repo:
     ```
     cat > "$P32_WORK/sdk_consumer.py" << 'PY'
     import json, os
     from agentwrit import AgentWritApp, validate
     creds = json.load(open(os.environ["P32_APP_JSON"]))
     broker = os.environ["BROKER_URL"]
     app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
     agent = app.create_agent("p32-orch", "p32-sdk-task", ["read:data:customer-7291"])
     print("SDK agent created: yes")
     print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
     PY
     ```
  2. `env P32_APP_JSON="$P32_WORK/app.json" uv run --no-project --with agentwrit python "$P32_WORK/sdk_consumer.py"`
  3. Write the plain program:
     ```
     cat > "$P32_WORK/plain_app.py" << 'PY'
     import json, os, urllib.request, urllib.error
     broker = os.environ["BROKER_URL"]
     creds = json.load(open(os.environ["P32_APP_JSON"]))
     def post(path, body, token=None):
         req = urllib.request.Request(broker + path, data=json.dumps(body).encode(), method="POST",
                                      headers={"Content-Type": "application/json"})
         if token:
             req.add_header("Authorization", "Bearer " + token)
         try:
             with urllib.request.urlopen(req) as r:
                 return r.status, json.loads(r.read())
         except urllib.error.HTTPError as e:
             return e.code, json.loads(e.read())
     _, auth = post("/v1/app/auth", {"client_id": creds["client_id"], "client_secret": creds["client_secret"]})
     tok = auth["access_token"]
     for label, extra in [("one hour", {"ttl": 3600}), ("reusable", {"single_use": False})]:
         code, body = post("/v1/app/launch-tokens", dict({"agent_name": "p32-plain", "allowed_scope": ["read:data:*"]}, **extra), tok)
         print(label, "-> HTTP", code, "|", body.get("detail"), "| launch token returned:", "launch_token" in body)
     PY
     ```
  4. `env P32_APP_JSON="$P32_WORK/app.json" uv run --no-project python "$P32_WORK/plain_app.py"`
  5. Operator: `./bin/awrit audit events --event-type launch_token_issued`
- **Expected:** Step 2 prints "SDK agent created: yes" and `valid = True`; record the SDK version from P32-PC1. If the SDK fails with a 400 about `ttl` or `single_use`, the verdict is **FAIL** and the owner is told before merge (it means the published SDK breaks on upgrade). Step 4 prints, for both lines, `HTTP 400`, the matching detail ("ttl must be between 1 and 30 seconds" / "launch tokens are single use; single_use:false is not allowed") and `launch token returned: False`. Step 5 lists `launch_token_issued` events only for invitations that were accepted (S4, S5 and the SDK's), none for the refused ones. If the SDK's calls differ from the program above (names or fields), record what the SDK exposes and adjust only the calling code, not what is checked.

### P32-S7: The operator can see every refused invitation [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Needs:** S1 to S6 in this mode

- **Who:** The operator, reviewing the week's activity.
- **What:** The operator reads the audit trail for refused invitations.
- **Why:** An app repeatedly asking for year-long or reusable invitations is a sign of a bug or a compromise. If the refusals leave no trace, the operator cannot spot it.
- **Steps:** `./bin/awrit audit events --event-type launch_token_denied --outcome denied`
- **Expected:** One `launch_token_denied` entry with outcome `denied` for each refused request in S1 (2), S2 (4), S3 (1) and S6 step 4 (2): 9 in this mode. Each names the app (`app:<id>`) and the reason (the same text as the 400 detail). No token or secret text in any entry.

---

## Coverage

| Scenario (plan) | Stories |
|---|---|
| The broker and the tools are ready | P32-PC1, P32-PC2 |
| A year-long invitation is refused | P32-S1, P32-S7 |
| Any lifetime above 30 seconds, zero or negative is refused | P32-S2, P32-S7 |
| A reusable invitation is refused | P32-S3, P32-S7 |
| Normal invitations still work and work once | P32-S4 |
| An invitation not used in time stops working | P32-S5 |
| Software outside the broker (real consumer) | P32-S6 |
| A stored reusable record is consumed on first use | unit test only (`internal/identity/id_svc_test.go`); not reachable live, see "What this fix does not change" |

At least one `[ACCEPTANCE]` story uses a real consumer outside the broker: P32-S6 (the published Python SDK, and a plain Python app), with P32-S4 (an agent registering) as supporting proof.
