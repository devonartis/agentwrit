# NEW-APP-N1: An Agent's Token Never Outlasts Its App's Limit — Acceptance Stories

**Branch:** `fix/app-n1-agent-ttl-under-app`
**Owner's choice (16 Dec):** "Refuse with 400 (Recommended)". Decision labels (D-A to D-G) refer to the fix's plan.
**Written by:** the implementer (Claude Code, Opus 5.5) on 16 Dec 2026 from the plan's scenarios, before any code. The separate test-author is paused (owner rule, 12 Dec); a fix's stories need no approval (owner rule, 16 Dec). The live run is done by a separate agent, which never changes what a story requires.
Kept private while the fix was open, then published here with it for regression.

## The change in plain words

The operator sets, for each app, how long the app's tokens last (`token_ttl`, between 60 seconds and one day). When the app invites an agent (a **launch token**), it also says how long the agent's token may last (`max_ttl`). Until now the broker never compared the two: on 16 Dec an app limited to 60-second tokens asked for 86,400 seconds and its agent got a token that lasted a whole day. After this fix the broker refuses (HTTP 400) any invitation whose `max_ttl` is above the app's `token_ttl`, and when the app leaves `max_ttl` out, the default (300 seconds) is cut down to the app's `token_ttl`. Invitations within the limit work exactly as before.

**What this fix does not change** (so no story over-claims): how long one agent may keep renewing (the session end, `AA_MAX_SESSION_TTL`, fix #3; it is not tied to the app's `token_ttl`), the global cap `AA_MAX_TTL`, the 30-second life of the invitation itself (P3-2), and agents already running when the operator lowers an app's `token_ttl` (when these stories were written their renewals kept the length they were issued with; they are now shortened, see `tests/lowered-app-limit/`). A stored `token_ttl` of 0 or less (plan D-E) can only come from a bad `AA_APP_TOKEN_TTL` setting and is proven by a unit test only.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit`, `./bin/edsign` from this branch | Every story runs the compiled programs, never `go run` | AN1-PC1 | NOT VERIFIED |
| `curl`, `jq` (1.6+, for `@base64d`), `openssl`, `uv` | Requests, reading answers and token contents, a random secret, running the Python programs | AN1-PC1 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package (0.3.0) from the public index | The outside consumer in AN1-S6 | AN1-PC1 | NOT VERIFIED |
| Docker and Docker Compose; the broker image builds from this branch under compose project `an1test`, host port 18080 | Container mode (runs first) | AN1-PC2 | NOT VERIFIED |
| `./bin/broker` on 127.0.0.1:18080 answers health | VPS mode (runs second) | AN1-PC2 | NOT VERIFIED |
| The operator tool reaches the broker with the admin secret | Operator steps | AN1-PC2 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told. Container mode (Docker) runs first, VPS mode (bare binary) second, per project rule (`AGENTS.md`, `.claude/rules/testing.md`; `tests/LIVE-TEST-TEMPLATE.md` still says VPS first, the rules win).

## How to run, for every story

Run from the repo root. Source the environment file once per shell: `source tests/app-n1-agent-ttl-under-app/env.sh`. It makes a random admin secret in a private file on first use (nothing secret is in the repo), points every `docker compose` command at project `an1test` on port 18080, and defines helpers that only do plumbing and never print a credential:

- `an1_app_login APP` signs the app in with the credentials the operator saved, and prints `expires_in` (the app's own `token_ttl`).
- `an1_launch APP JSON_BODY` is the app asking for a launch token; prints the status and the answer (credentials redacted) and keeps the launch token only on 201.
- `an1_register NAME` emulates an agent joining with the kept launch token (challenge, signature with a fresh key from `./bin/edsign`, `POST /v1/register`); prints `expires_in` and, for display, the token's lifetime read from the token.
- `an1_valid NAME` asks `POST /v1/token/validate` about the agent's token (what a resource server is told).
- `an1_app_id APP` prints the app id for `awrit app update`. `an1_vps_start` / `an1_vps_stop` start and stop the bare broker for VPS mode.

One shell command per call: no `&&`, `;` or pipes in the story steps. State between commands lives in files under `$AN1_WORK`. Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output straight into `$EVIDENCE_DIR/story-<ID>-<slug>.md`, verdict written only after reading the output. Container and VPS results go in the same file as two sections. **Secret scrub before commit:** no admin secret, client secret, token value or local path in evidence; use the helpers, and `jq 'del(.client_secret)'` when showing registration output.

**Container mode.** Record `docker ps -a` and `docker volume ls` first (nothing outside `an1test` may change). Start clean with `docker compose down -v` (project `an1test` only, through the exported `COMPOSE_PROJECT_NAME`), then `./scripts/stack_up.sh` (builds the image from the branch; `AA_MAX_SESSION_TTL` not set, so the shipped one-hour default applies). Image build and `docker compose` may need to run outside the command sandbox (the builder writes to `~/.docker`).
**VPS mode.** `docker compose down` (project `an1test`). Start a fresh work folder instead of deleting anything: `export AN1_WORK="$TMPDIR/app-n1-agent-ttl-under-app-work-vps"`, source `env.sh` again, then `an1_vps_start` (outside the sandbox: a sandboxed command cannot leave a server running). At the end, `an1_vps_stop`.

**Order within a mode:** PC1 (once), PC2, then S1 to S8 in order. S8 counts the refusals made by S1, S4, S5 and S6. App tokens of `an1-short` last 60 seconds: every story signs in again right before it asks (`an1_app_login`), except where a story says to reuse an older app token on purpose (S5).

---

## Preconditions

### AN1-PC1: Programs and tools are ready [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, shell, `uv` · **Mode:** both (done once)

- **Who:** The developer preparing the test run.
- **What:** Build the broker, the operator tool and the small signing helper from this branch; confirm the command-line tools exist; confirm the published Python package installs.
- **Why:** If we test an old build, every result below says nothing about this fix. If the Python package does not install, the outside-consumer proof in AN1-S6 cannot be made, and the owner must hear that rather than see it skipped.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `git rev-parse --short HEAD` (record the commit); `curl --version`; `jq --version`; `openssl version`; `uv --version`; `uv run --no-project --with agentwrit==0.3.0 python -c "import agentwrit, importlib.metadata as m; print('agentwrit', m.version('agentwrit'))"`.
- **Expected:** All three programs build with no error. Each tool prints a version. The last command prints `agentwrit 0.3.0`.

### AN1-PC2: Broker up on a fresh state, three apps registered [PRECONDITION]

**Persona:** Operator (registration and listing with `awrit`); Developer for the health check (curl) · **Tool:** `docker compose` or `./bin/broker`, `curl`, `awrit` · **Mode:** both

- **Who:** The operator, setting up apps the way they would on day one.
- **What:** Start the broker fresh (as in "How to run"), check health, and register three apps that all may hand out "read data": `an1-short` whose tokens last 60 seconds (the 16 Dec setup), `an1-std` with the default lifetime, and `an1-long` whose tokens last two hours. List them.
- **Why:** Every later story is one of these apps inviting agents. The three lifetimes are what the fix compares against; if they are not what the operator set, nothing below can be trusted.
- **Steps:**
  1. Start the broker for this mode; `curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"`.
  2. `./bin/awrit --json app register --name an1-short --scopes "read:data:*" --token-ttl 60 > "$AN1_WORK/apps/an1-short.json"`
  3. `./bin/awrit --json app register --name an1-std --scopes "read:data:*" > "$AN1_WORK/apps/an1-std.json"`
  4. `./bin/awrit --json app register --name an1-long --scopes "read:data:*" --token-ttl 7200 > "$AN1_WORK/apps/an1-long.json"`
  5. `jq -c 'del(.client_secret)' "$AN1_WORK/apps/an1-short.json" "$AN1_WORK/apps/an1-std.json" "$AN1_WORK/apps/an1-long.json"`
  6. `./bin/awrit app list`
- **Expected:** Health HTTP 200. Three apps registered (app id and client id shown, secret not shown) with `token_ttl` 60, 1800 and 7200, all `read:data:*`, all listed as active.

---

## Acceptance stories

### AN1-S1: An app limited to 60-second tokens cannot get a day-long agent token [ACCEPTANCE]

**Persona:** App · **Tool:** curl (through `an1_launch`) · **Mode:** both · **Covers:** the behaviour reproduced on 16 Dec

- **Who:** The app `an1-short`, whose operator wants every token it deals in to last at most a minute. We emulate it by sending the same request it would send. Realistic cause: a bug, a copied example, or an attacker who controls the app's code.
- **What:** The app asks for an invitation whose agent token lasts 86,400 seconds (a day), exactly as on 16 Dec, then for 61 seconds (one over its limit).
- **Why:** The operator chose 60 seconds so a stolen token is useless within a minute. If the app can hand its agents day-long tokens, one leaked agent token works for a day with the app's permissions, and the operator's setting means nothing.
- **Steps:**
  1. `an1_app_login an1-short`
  2. `an1_launch an1-short '{"agent_name":"an1-day","allowed_scope":["read:data:*"],"max_ttl":86400}'`
  3. `an1_launch an1-short '{"agent_name":"an1-edge","allowed_scope":["read:data:*"],"max_ttl":61}'`
- **Expected:** Step 1 `expires_in=60`. Steps 2 and 3 both answer **HTTP 400** `invalid_request` with the detail "max_ttl must be between 1 and 60 seconds (the app's token_ttl)", and no `launch_token` in the answer. (Before the fix: HTTP 201 and an agent token of 86,400 seconds.)

### AN1-S2: Invitations within the app's limit still work, and the agent gets exactly that [ACCEPTANCE]

**Persona:** App (asks, with curl); the agent's registration is emulated with curl through `an1_register` · **Tool:** curl · **Mode:** both

- **Who:** The app `an1-short`, doing its everyday job.
- **What:** The app asks for an invitation at exactly its limit (60 seconds) and an agent joins with it; then one below it (30 seconds) and a second agent joins.
- **Why:** A limit that also blocks requests at or below it would stop every short-lived app's agents from starting.
- **Steps:**
  1. `an1_app_login an1-short`
  2. `an1_launch an1-short '{"agent_name":"an1-at","allowed_scope":["read:data:*"],"max_ttl":60}'`
  3. Immediately: `an1_register s2a`
  4. `an1_launch an1-short '{"agent_name":"an1-below","allowed_scope":["read:data:*"],"max_ttl":30}'`
  5. Immediately: `an1_register s2b`
  6. `an1_valid s2a`
- **Expected:** Step 2 **HTTP 201** with `policy.max_ttl` 60. Step 3 **HTTP 200**, `expires_in=60`, token lifetime 60 s. Step 4 **HTTP 201** with `policy.max_ttl` 30. Step 5 **HTTP 200**, `expires_in=30`. Step 6 `valid=true` (if run within 60 seconds of step 3).

### AN1-S3: When the app does not say, the agent's token is cut to the app's limit [ACCEPTANCE]

**Persona:** App; agent registration emulated with curl · **Tool:** curl · **Mode:** both

- **Who:** A developer who writes the shortest request: no `max_ttl` at all. First for the 60-second app, then for the app with the default lifetime.
- **What:** Each app asks for an invitation without `max_ttl`, and an agent joins with it.
- **Why:** Leaving the field out must not be a way around the limit: the old default (300 seconds) is five times what `an1-short` allows. And for an ordinary app nothing may change, or every existing integration notices.
- **Steps:**
  1. `an1_app_login an1-short`
  2. `an1_launch an1-short '{"agent_name":"an1-default-short","allowed_scope":["read:data:*"]}'`
  3. Immediately: `an1_register s3a`
  4. `an1_app_login an1-std`
  5. `an1_launch an1-std '{"agent_name":"an1-default-std","allowed_scope":["read:data:*"]}'`
  6. Immediately: `an1_register s3b`
- **Expected:** Step 2 **HTTP 201** with `policy.max_ttl` **60** (not 300). Step 3 **HTTP 200**, `expires_in=60`. Step 4 `expires_in=1800`. Step 5 **HTTP 201** with `policy.max_ttl` **300** (unchanged). Step 6 **HTTP 200**, `expires_in=300`.

### AN1-S4: A zero or negative agent-token lifetime is refused [ACCEPTANCE]

**Persona:** App · **Tool:** curl (through `an1_launch`) · **Mode:** both · **Plan decision:** D-B (not the owner's choice; flagged)

- **Who:** The app `an1-std`.
- **What:** The app asks for an invitation with `max_ttl` 0, then minus 5.
- **Why:** A nonsense lifetime must be refused, not quietly turned into "some default" the caller never asked for (project security rule: reject an explicit lifetime of 0 or below).
- **Steps:**
  1. `an1_app_login an1-std`
  2. `an1_launch an1-std '{"agent_name":"an1-zero","allowed_scope":["read:data:*"],"max_ttl":0}'`
  3. `an1_launch an1-std '{"agent_name":"an1-neg","allowed_scope":["read:data:*"],"max_ttl":-5}'`
- **Expected:** Both **HTTP 400** `invalid_request`, detail "max_ttl must be between 1 and 1800 seconds (the app's token_ttl)", no `launch_token`. If the owner struck D-B before coding, both answer 201 with `policy.max_ttl` 300 instead; the verdict then checks that, and the evidence says which rule was in force.

### AN1-S5: When the operator lowers an app's limit, it applies to the next invitation at once [ACCEPTANCE]

**Persona:** Operator (changes the limit with `awrit`); App (asks, with curl) · **Tool:** `awrit`, curl · **Mode:** both

- **Who:** The operator, who decides `an1-std` should deal only in two-minute tokens; and the app, which is already signed in from before the change.
- **What:** The app signs in (30-minute token) and gets a 15-minute invitation. The operator lowers the app's `token_ttl` to 120. Using the **same** app token from before the change, the app asks again for 15 minutes, then for 2 minutes. Finally the app signs in again.
- **Why:** If the old limit stays in force until the app's token runs out, the operator's change is delayed up to 30 minutes, which is exactly when they want it to bite (a suspected compromise).
- **Steps:**
  1. `an1_app_login an1-std`
  2. `an1_launch an1-std '{"agent_name":"an1-before","allowed_scope":["read:data:*"],"max_ttl":900}'`
  3. `./bin/awrit app update --id "$(an1_app_id an1-std)" --token-ttl 120`
  4. `./bin/awrit app get "$(an1_app_id an1-std)"`
  5. `an1_launch an1-std '{"agent_name":"an1-after","allowed_scope":["read:data:*"],"max_ttl":900}'`
  6. `an1_launch an1-std '{"agent_name":"an1-after-ok","allowed_scope":["read:data:*"],"max_ttl":120}'`
  7. `an1_app_login an1-std`
- **Expected:** Step 2 **HTTP 201** (`policy.max_ttl` 900). Steps 3-4: the app now shows `token_ttl` 120. Step 5 **HTTP 400** `invalid_request`, "max_ttl must be between 1 and 120 seconds (the app's token_ttl)", no `launch_token`, even though the app token was issued under the old limit. Step 6 **HTTP 201** (`policy.max_ttl` 120). Step 7 `expires_in=120`. The invitation from step 2 is not used; agents already running are covered by `tests/lowered-app-limit/`.

### AN1-S6: Software outside the broker: the published Python SDK, and a separate service that checks its tokens [ACCEPTANCE]

**Persona:** Developer, as software outside our control: (a) an agent program using the published `agentwrit` 0.3.0 package, (b) a separate Python service that checks agent tokens with the same package. This is the deliberate exception to "App uses curl", because the point is a real consumer outside the broker. · **Tool:** `uv run` (Python) · **Mode:** both · **Needs:** AN1-PC1, AN1-PC2

- **Who:** A developer whose agents are built on the published Python SDK, and the owner of a service that trusts AgentWrit tokens. Neither wrote the broker, and the package cannot be changed on upgrade day.
- **What:** (a) With the 60-second app, the SDK creates an agent with its built-in default (it always sends `max_ttl` 300). (b) With the same app, the SDK creates an agent asking for 60 seconds. (c) With the default app (`an1-std` now at 120 after S5, so `an1-long`, 7200, is used), the SDK creates an agent with its built-in default. The separate service checks the tokens from (b) and (c).
- **Why:** (a) shows exactly what an existing SDK user with a short-lived app sees after the upgrade: a clear refusal, not a silently longer token. If (b) or (c) fail, the published SDK is broken for everyone, and we must know before merge. If the separate service does not accept the tokens, agents cannot do their work.
- **Steps:**
  1. Write the agent program, as one command, to a file outside the repo:
     ```
     cat > "$AN1_WORK/py/sdk_agent.py" << 'PY'
     import json, os, sys
     from agentwrit import AgentWritApp
     broker = os.environ["BROKER_URL"]
     app_name, label, ask = sys.argv[1], sys.argv[2], sys.argv[3]
     creds = json.load(open(os.path.join(os.environ["AN1_WORK"], "apps", app_name + ".json")))
     app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
     kwargs = {} if ask == "default" else {"max_ttl": int(ask)}
     try:
         agent = app.create_agent("an1-orch", "an1-sdk-" + label, ["read:data:*"], **kwargs)
     except Exception as e:
         print(label, "| create_agent refused:", type(e).__name__, "|", str(e)[:300])
         sys.exit(0)
     open(os.path.join(os.environ["AN1_WORK"], "tokens", "sdk-" + label + ".token"), "w").write(agent.access_token)
     print(label, "| SDK agent created: yes | expires_in =", agent.expires_in)
     PY
     ```
  2. Write the separate service, as one command:
     ```
     cat > "$AN1_WORK/py/service.py" << 'PY'
     import os, sys
     from agentwrit import validate
     broker = os.environ["BROKER_URL"]
     for label in sys.argv[1:]:
         tok = open(os.path.join(os.environ["AN1_WORK"], "tokens", "sdk-" + label + ".token")).read().strip()
         r = validate(broker, tok)
         print(label, "| service check: valid =", getattr(r, "valid", "?"))
     PY
     ```
  3. (a) `uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-short s6a default`
  4. (b) `uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-short s6b 60`
  5. (c) `uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/sdk_agent.py" an1-long s6c default`
  6. Immediately: `uv run --no-project --with agentwrit==0.3.0 python "$AN1_WORK/py/service.py" s6b s6c`
- **Expected:** (a) prints "create_agent refused:" with the SDK's error and a message carrying the broker's 400 detail "max_ttl must be between 1 and 60 seconds (the app's token_ttl)" (record the error name; we do not control it). (b) "SDK agent created: yes | expires_in = 60". (c) "SDK agent created: yes | expires_in = 300". Step 6: `valid = True` for both. If (b) or (c) fail, the verdict is **FAIL** and the owner is told before merge. If (a) is created, the verdict is **FAIL** (the limit does not hold for the SDK). If the SDK's calls differ from the programs above (names or fields), record what it exposes and adjust only the calling code, not what is checked.

### AN1-S7: A long app limit still stops at the session end [ACCEPTANCE]

**Persona:** App; agent registration emulated with curl · **Tool:** curl · **Mode:** both · **Interaction with fix #3 (P0-3)**

- **Who:** The app `an1-long`, whose operator allows two-hour tokens.
- **What:** The app asks for an invitation at its full limit, 7200 seconds, and an agent joins. The broker runs with the shipped session end (one hour).
- **Why:** The app's limit is a ceiling, not a promise: the session end must still win. If a long app limit lifted the agent past the session end, fix #3 would be undone for every app the operator trusts with long tokens.
- **Steps:**
  1. `an1_app_login an1-long`
  2. `an1_launch an1-long '{"agent_name":"an1-long","allowed_scope":["read:data:*"],"max_ttl":7200}'`
  3. Immediately: `an1_register s7`
- **Expected:** Step 1 `expires_in=7200`. Step 2 **HTTP 201** with `policy.max_ttl` 7200 (within the app's limit, accepted). Step 3 **HTTP 200** with `expires_in` at most 3600, token lifetime at most 3600 s and equal to `session_exp - iat` (the one-hour session end), never 7200.

### AN1-S8: The operator can see every refused invitation, and the limit each one hit [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Needs:** S1 to S7 in this mode

- **Who:** The operator, reviewing the day's activity.
- **What:** The operator reads the audit trail for refused invitations, then for accepted ones.
- **Why:** An app that keeps asking for longer agent tokens than it is allowed is a sign of a bug or a compromise. If the refusals leave no trace, the operator cannot spot it; if accepted invitations do not show the cut lifetime, the operator cannot tell what an agent really got.
- **Steps:**
  1. `./bin/awrit audit events --event-type launch_token_denied --outcome denied`
  2. `./bin/awrit --json audit events --event-type launch_token_denied --outcome denied > "$AN1_WORK/denied.json"` then `jq -r '.events[] | .detail' "$AN1_WORK/denied.json"` (the table cuts the detail column short; record the exact field names the tool uses if they differ)
  3. `./bin/awrit audit events --event-type launch_token_issued`
- **Expected:** Steps 1-2: exactly **6** `launch_token_denied` entries with outcome `denied`: S1 (2, app `an1-short`, limit 60), S4 (2, `an1-std`, limit 1800; 0 if D-B was struck), S5 (1, `an1-std`, limit 120), S6 (a) (1, `an1-short`, limit 60). Each names the app (`app:<id>`) and gives the reason with the same words as the 400 detail. No token or secret text in any entry. Step 3 includes the S3 invitations with `max_ttl=60` (an1-short, cut) and `max_ttl=300` (an1-std), and none for the refused requests.

---

## Coverage

| Scenario (plan) | Stories |
|---|---|
| The broker, the tools and the apps are ready | AN1-PC1, AN1-PC2 |
| An app limited to 60 s cannot get a day-long agent token (16 Dec reproduction) | AN1-S1, AN1-S8 |
| Within the limit still works, the agent gets exactly that | AN1-S2 |
| Omitted max_ttl is cut to the app's limit; ordinary apps unchanged | AN1-S3, AN1-S8 |
| Zero and negative refused (D-B) | AN1-S4, AN1-S8 |
| A lowered limit applies to the next invitation at once | AN1-S5, AN1-S8 |
| Real consumer outside the broker (published SDK + separate service) | AN1-S6 |
| The session end still wins over a long app limit | AN1-S7 |
| A stored token_ttl of 0 or less refuses every invitation (D-E) | unit test only (`internal/admin/admin_svc_test.go`); needs a bad `AA_APP_TOKEN_TTL`, see the plan |

At least one `[ACCEPTANCE]` story uses a real consumer outside the broker: AN1-S6 (the published `agentwrit` 0.3.0 package, and a separate service that checks the tokens with it), with AN1-S2, S3 and S7 (agents registering) as supporting proof.
