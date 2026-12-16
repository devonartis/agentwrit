# P0-3: Every Agent Session Has a Hard End — Acceptance Stories

**Branch:** `fix/p0-3-session-end` (re-cut from `develop` after fix #2 merges)
**Requirements:** the approved Gherkin scenarios (AC-01 to AC-12), owner's choice of 16 Dec: "Session end, 1 h (Recommended)".
**Written by:** the implementer (Claude Code, Opus 5.5) on 16 Dec 2026 from those scenarios, before any code. The separate test-author is paused (owner rule, 12 Dec); a fix's stories need no approval (owner rule, 16 Dec). The live run is done by a separate agent, which never changes what a story requires.

## The change in plain words

An AI agent joins AgentWrit and gets a token that lasts minutes. Before it runs out, the agent can swap it for a fresh one (**renewal**). Until now it could do that for ever: a stolen agent token, renewed every few minutes, never stopped working, and nobody had to notice for it to carry on. After this fix, joining starts a **session** with a fixed end: the moment of joining plus the operator's limit (`AA_MAX_SESSION_TTL`, one hour unless the operator sets it). The end is written into the token and signed, so restarting the broker or changing the setting cannot move it. No token of that session lasts past the end: the last renewal is shortened to fit, and a renewal that could add no time is refused with HTTP 403 "session limit reached; register again", while the agent's current token keeps working until the end. To carry on, the agent's app gives it a new invitation and it starts a new session. Every token of one session carries the same session id (`sid`).

**Why the stories use 120 seconds.** The default is one hour; nobody can wait an hour per story. Every story starts the broker with `AA_MAX_SESSION_TTL=120`, so a session ends two minutes after the agent joins. P03-S11 checks the one-hour default without waiting: it only reads the end written into a fresh token. One mode takes about 20 minutes, most of it waiting.

**What this fix does not change** (so no story over-claims): how long one token lives (`max_ttl`, `AA_MAX_TTL`), operator and app tokens (they cannot renew, P0-4), delegated tokens (they cannot renew and never outlive the token that made them, P0-7). Cancelling a whole session by its id, a different limit per app, and counting renewals are out of scope (spec §8).

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit`, `./bin/edsign` from this branch | Every story runs the compiled programs, never `go run` | P03-PC1 | NOT VERIFIED |
| `curl`, `jq` (1.6+, for `@base64d`), `openssl`, `uv` | Requests, reading answers and token contents, a random secret, running the Python programs | P03-PC1 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package (0.3.0) from the public index | The outside consumer in P03-S8 | P03-PC1 | NOT VERIFIED |
| Docker and Docker Compose; the broker image builds from this branch under compose project `p03test`, host port 18080 | Container mode (runs first) | P03-PC2 | NOT VERIFIED |
| `./bin/broker` on 127.0.0.1:18080 answers health | VPS mode (runs second) | P03-PC2 | NOT VERIFIED |
| The operator tool reaches the broker with the admin secret | Operator steps | P03-PC2 | NOT VERIFIED |
| The previous version (the `develop` commit this branch was cut from) builds as `./bin/broker-prev` and image `agentwrit-broker:p03prev` | The upgrade story P03-S13 | P03-S13 step 1 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told. Container mode (Docker) runs first, VPS mode (bare binary) second, per project rule (`AGENTS.md`, `.claude/rules/testing.md`; `tests/LIVE-TEST-TEMPLATE.md` still says VPS first, the rules win).

## How to run, for every story

Run from the repo root. Source the environment file once per shell: `source tests/p0-3-session-end/env.sh`. It makes a random admin secret in a private file on first use (nothing secret is in the repo), points every `docker compose` command at project `p03test` on port 18080, and defines helpers that only do plumbing and never print a credential:

- `p03_broker new|prev SESSION` (re)starts the broker on the same database and key with `AA_MAX_SESSION_TTL=SESSION` (or `unset`) and waits for health. `p03_broker_state` shows whether it is running and its last log lines.
- `p03_new_agent NAME MAX_TTL` is the app and the agent back to back: the app signs in and asks for a launch token with that `max_ttl`, then the agent proves its key and registers. It prints the answer (token redacted) and the token's session facts.
- `p03_claims NAME` prints the session facts of the agent's current token, all times relative to when it registered ("reg+N s"): `sid`, `exp`, `session_exp`, lifetime, and whether `exp` ≤ `session_exp`. It decodes the token's middle part for display; the broker's own answer is what is tested.
- `p03_renew NAME` renews once and prints the time since registration, the status, and `expires_in` or the refusal. `p03_renew_every NAME INTERVAL COUNT` repeats it on a fixed beat.
- `p03_valid NAME` asks `POST /v1/token/validate` about the agent's current token (what a resource server is told). `p03_history NAME` lists every token the agent has held.
- `p03_wait_until NAME SECONDS` sleeps until that many seconds after the agent registered.

One shell command per call: no `&&`, `;` or pipes in the story steps. State between commands lives in files under `$P03_WORK`. Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output straight into `$EVIDENCE_DIR/story-<ID>-<slug>.md`, verdict written only after reading the output. Container and VPS results go in the same file as two sections. Times may slip by a second or two; the checks below say what must hold exactly. **Secret scrub before commit:** no admin secret, client secret, token value or local path in evidence.

**Container mode.** `p03_mode container`. Record `docker ps -a` and `docker volume ls` first (nothing outside `p03test` may change). Start clean with `docker compose down -v` (project `p03test` only, through the exported `COMPOSE_PROJECT_NAME`), then `env AA_MAX_SESSION_TTL=120 ./scripts/stack_up.sh`. Image build and `docker compose` may need to run outside the command sandbox (the builder writes to `~/.docker`).
**VPS mode.** `docker compose down` (project `p03test`). Start a fresh work folder instead of deleting anything: `export P03_WORK="$TMPDIR/p0-3-session-end-work-vps"`, source `env.sh` again, `p03_mode vps`, then `p03_broker new 120`. A sandboxed command cannot leave a server running; start the bare broker outside the sandbox.

**Order within a mode:** PC1 (once), PC2, then S1 to S13 in order. S3 continues S2's agent, S6 and S7 use S2's agent, S9 to S13 restart the broker. App tokens last 30 minutes; `p03_new_agent` signs in again each time.

---

## Preconditions

### P03-PC1: Programs and tools are ready [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, shell, `uv` · **Mode:** both (done once)

- **Who:** The developer preparing the test run.
- **What:** Build the broker, the operator tool and the small signing helper from this branch; confirm the command-line tools exist; confirm the published Python package installs.
- **Why:** If we test an old build, every result below says nothing about this fix. If the Python package does not install, the outside-consumer proof in P03-S8 cannot be made, and the owner must hear that rather than see it skipped.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `git rev-parse --short HEAD` (record the commit); `curl --version`; `jq --version`; `openssl version`; `uv --version`; `uv run --no-project --with agentwrit==0.3.0 python -c "import agentwrit, importlib.metadata as m; print('agentwrit', m.version('agentwrit'))"`.
- **Expected:** All three programs build with no error. Each tool prints a version. The last command prints `agentwrit 0.3.0`.

### P03-PC2: Broker up with a 120-second session limit, app registered [PRECONDITION] (PC-01)

**Persona:** Operator (starts the broker; registers and lists the app with `awrit`); Developer for the health check (curl) · **Tool:** `docker compose` or `./bin/broker`, `curl`, `awrit` · **Mode:** both

- **Who:** The operator, setting the broker up with a short session limit the way any operator sets a limit.
- **What:** Start the broker fresh with `AA_MAX_SESSION_TTL=120` (Container mode, then VPS mode, as in "How to run"), check health, register one app limited to "read data", and list it.
- **Why:** Every later story needs a broker that ends sessions after two minutes and an app that can invite agents. If either is missing, nothing below can be trusted.
- **Steps:**
  1. Start the broker for this mode (Container: `env AA_MAX_SESSION_TTL=120 ./scripts/stack_up.sh`; VPS: `p03_broker new 120`).
  2. `curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"`
  3. `./bin/awrit --json app register --name p03-app --scopes "read:data:*" > "$P03_WORK/app.json"`
  4. `jq 'del(.client_secret)' "$P03_WORK/app.json"`
  5. `./bin/awrit app list`
- **Expected:** Health HTTP 200. The app is registered (app id and client id shown, secret not shown) and listed as active with `read:data:*`.

---

## Acceptance stories

### P03-S1: An agent that keeps renewing is stopped at the limit [ACCEPTANCE] (AC-01)

**Persona:** Developer (the agent, through curl) · **Tool:** curl (`p03_new_agent`, `p03_renew_every`) · **Mode:** both

- **Who:** An agent, or someone who stole its token, renewing on a steady beat to stay in forever.
- **What:** The agent joins with a 60-second token, then renews every 20 seconds for 140 seconds, longer than the 120-second session.
- **Why:** This is the hole itself. Before the fix, these renewals succeed for ever, so a stolen token is permanent access. If any renewal hands out a token that lives past the session end, the limit is a label, not a control.
- **Steps:**
  1. `p03_new_agent a1 60`
  2. `p03_renew_every a1 20 7`
  3. `p03_history a1`
- **Expected:** Step 1 HTTP 200, `expires_in` 60, `sid` set, `session_exp=reg+120s`. Step 2: HTTP 200 at about reg+20 and reg+40 s (lifetime 60, `exp` about reg+80 and reg+100), and at about reg+60 s with `exp=reg+120s` (the session end); from then on every renewal is refused: **HTTP 403** "session limit reached; register again" while the token still lives (about reg+80 to reg+120 s) and **HTTP 401** after it has ended (about reg+140 s). Step 3: every token has the same `sid` and `session_exp=reg+120s`, "every exp <= its session_exp: true", "latest exp: reg+120s". **Fail** if any HTTP 200 comes after a token already ended at `session_exp`, or any token's `exp` is later than reg+120 s. (Before the fix: all seven renewals HTTP 200, the last token ending about reg+200 s.)

### P03-S2: The last renewal is shortened, not extended past the end [ACCEPTANCE] (AC-02)

**Persona:** Developer (the agent) · **Tool:** curl · **Mode:** both

- **Who:** A well-behaved agent that renews shortly before its token runs out, as our docs teach.
- **What:** The agent joins with a 60-second token, renews at about 50 seconds, and renews again at about 100 seconds, when only 20 seconds of its session are left.
- **Why:** If the broker gave the full 60 seconds at 100 s, the token would live 40 seconds past the end, and the "hard end" would really be "end plus one more token".
- **Steps:**
  1. `p03_new_agent a2 60`
  2. `p03_wait_until a2 50`
  3. `p03_renew a2`
  4. `p03_wait_until a2 100`
  5. `p03_renew a2`
- **Expected:** Step 3 HTTP 200, `expires_in` 60, `exp` about reg+110 s. Step 5 **HTTP 200** with `expires_in` about 20 (not 60), `exp=reg+120s`, equal to `session_exp`; "exp<=session_exp: true"; same `sid` as step 1.

### P03-S3: A renewal that can add no time is refused and leaves the token alone [ACCEPTANCE] (AC-03)

**Persona:** Developer (the agent); a resource server's check through curl · **Tool:** curl · **Mode:** both · **Needs:** P03-S2 just before (same agent)

- **Who:** The agent from P03-S2, whose token already ends at the session end, and a service that checks its token.
- **What:** The agent tries to renew again. Then the service checks the agent's current token, once right away and once after the session end.
- **Why:** If the refusal also cancelled the current token, an agent would lose its last minutes of work for asking; worse, someone holding a copy of a token could kill the real agent early. And if the service still accepted the token after the end, the end would not be real for the software that matters.
- **Steps:**
  1. `p03_renew a2`
  2. `p03_valid a2`
  3. `p03_wait_until a2 125`
  4. `p03_valid a2`
  5. `p03_renew a2`
- **Expected:** Step 1 **HTTP 403**, `title` forbidden, `detail` "session limit reached; register again". Step 2 `valid=true` (before reg+120 s). Step 4 `valid=false`. Step 5 **HTTP 401** (the token has ended).

### P03-S4: A first token longer than the session is shortened to the session [ACCEPTANCE] (AC-04)

**Persona:** App (asks for the invitation), Developer (the agent registers) · **Tool:** curl · **Mode:** both

- **Who:** An app that asks for long agent tokens (10 minutes), longer than the operator's session limit.
- **What:** The app makes an invitation allowing a 600-second agent token; the agent joins with it.
- **Why:** Without this, a long first token would simply outlive the session, and the limit would be whatever the app asks for.
- **Steps:**
  1. `p03_new_agent a4 600`
- **Expected:** Launch token HTTP 201. Registration HTTP 200 with `expires_in` at most 120 (not 600); `exp=reg+120s`, `session_exp=reg+120s`, "exp<=session_exp: true".

### P03-S5: The session id stays the same through renewals and differs between registrations [ACCEPTANCE] (AC-07)

**Persona:** Security Reviewer · **Tool:** curl (`p03_new_agent`, `p03_renew`, `p03_history`) · **Mode:** both

- **Who:** The security reviewer, following one agent's chain of renewals.
- **What:** Two agents join separately; each renews twice; the reviewer compares the session ids of all six tokens.
- **Why:** Without one id per session, the renewals of one agent cannot be told apart from another agent's, and an investigation after a leak cannot follow what one stolen token did.
- **Steps:**
  1. `p03_new_agent a5a 60`
  2. `p03_new_agent a5b 60`
  3. `p03_renew_every a5a 3 2`
  4. `p03_renew_every a5b 3 2`
  5. `p03_history a5a`
  6. `p03_history a5b`
- **Expected:** Steps 3-4: four renewals, all HTTP 200. Step 5: 3 tokens, "distinct sids: 1", "every sid non-empty: true". Step 6: the same for a5b, and its `sid` is different from a5a's (compare the printed `sid` values).

### P03-S6: A refused renewal is recorded against the agent [ACCEPTANCE] (AC-10)

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Needs:** P03-S1 and P03-S3 in this mode

- **Who:** The operator, reviewing what happened.
- **What:** The operator reads the audit trail for refused renewals of the agent from P03-S2/S3, then its successful renewals.
- **Why:** An agent that keeps hitting the session end is either a long task that needs a new invitation or a stolen token being kept alive. If the refusals leave no trace, the operator cannot tell or even see it.
- **Steps:**
  1. `./bin/awrit audit events --event-type token_renewal_failed --outcome denied --agent-id "$(p03_agent_id a2)"`
  2. `./bin/awrit --json audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a2)" > "$P03_WORK/s6.json"`
  3. `jq -r '.events[] | [.event_type, .outcome, .detail] | @tsv' "$P03_WORK/s6.json"`
  4. `./bin/awrit audit events --event-type token_renewed --agent-id "$(p03_agent_id a2)"`
- **Expected:** Step 1 lists `token_renewal_failed` entries with outcome `denied` for a2 (at least the 403 of P03-S3 step 1; the 401 after the end may also be listed). Step 3 shows the full detail of the 403 entry containing "session limit reached". Step 4 lists a2's two successful renewals, each detail with `sid=` and a2's session id. No token or secret text in any entry.

### P03-S7: The app gives the agent a new launch token and a new session starts [ACCEPTANCE] (AC-11)

**Persona:** App (new invitation), Developer (the agent registers again) · **Tool:** curl · **Mode:** both · **Needs:** P03-S3 (a2's session has ended)

- **Who:** A developer whose agent's legitimate long task outlasted its session.
- **What:** The agent from P03-S2/S3 has been refused. Its app makes a new invitation and the agent joins again (as a7).
- **Why:** The fix must not leave honest long work stranded: the supported way to carry on is a new session, with the app's permission. If this failed, operators would raise the limit to hours to avoid outages, defeating the fix.
- **Steps:**
  1. `p03_claims a2`
  2. `p03_new_agent a7 60`
- **Expected:** Step 2 HTTP 200 with a token whose `sid` is different from a2's (step 1) and whose `session_exp=reg+120s` counted from a7's own registration (a new end, later than a2's). The broker gives every registration a new agent id, so a7's id also differs.

### P03-S8: A Python service refuses a Python agent after its session end [ACCEPTANCE] (AC-12) — real outside consumer

**Persona:** Developer, as software outside our control: (a) an agent program built on the published `agentwrit` Python package, (b) a separate service program that checks tokens with the same package. This is the deliberate exception to "Developer uses curl": the point is a real consumer outside the broker. · **Tool:** `uv run` (Python) · **Mode:** both · **Needs:** P03-PC1, P03-PC2

- **Who:** A developer whose agent uses our published Python package, and the owner of a service that trusts AgentWrit tokens. Neither wrote the broker or can change it.
- **What:** The agent joins through the package and renews on time, every 20 seconds, with the package's `renew()`, until the broker refuses. It keeps every token it received. The service checks all of them twice: before the session end and after it.
- **Why:** The promise "access ends in minutes" is made to the service owner. If any token the agent received still passes the service's check after the session end, the promise is broken where it matters. We also learn what the package does when the broker refuses a renewal, before customers do.
- **Steps:**
  1. Write the agent program to the work folder, as one command:
     ```
     cat > "$P03_WORK/py/sdk_agent.py" << 'PY'
     import base64, json, os, time
     from agentwrit import AgentWritApp
     work = os.environ["P03_WORK"]
     creds = json.load(open(os.path.join(work, "app.json")))
     app = AgentWritApp(os.environ["BROKER_URL"], creds["client_id"], creds["client_secret"])
     agent = app.create_agent(orch_id="p03-orch", task_id="p03-sdk", requested_scope=["read:data:*"])
     def claims(tok):
         p = tok.split(".")[1]
         return json.loads(base64.urlsafe_b64decode(p + "=" * (-len(p) % 4)))
     reg = claims(agent.access_token)["iat"]
     open(os.path.join(work, "py", "reg"), "w").write(str(reg))
     toks = [agent.access_token]
     c = claims(agent.access_token)
     print(f"registered: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c.get('session_exp', reg)-reg}s sid set: {bool(c.get('sid'))}")
     while True:
         time.sleep(20)
         try:
             agent.renew()
         except Exception as e:
             print(f"reg+{int(time.time())-reg}s renew refused by the SDK: {type(e).__name__}: {e}")
             break
         toks.append(agent.access_token)
         c = claims(agent.access_token)
         print(f"reg+{int(time.time())-reg}s renewed: expires_in={agent.expires_in} exp=reg+{c['exp']-reg}s session_exp=reg+{c['session_exp']-reg}s")
         if time.time() - reg > 180:
             print("STILL RENEWING after reg+180s: no session end")
             break
     for i, t in enumerate(toks):
         open(os.path.join(work, "py", f"tok{i:02d}"), "w").write(t)
     print(f"tokens kept: {len(toks)}")
     PY
     ```
  2. Write the service program:
     ```
     cat > "$P03_WORK/py/sdk_service.py" << 'PY'
     import glob, os, time
     from agentwrit import validate
     work = os.environ["P03_WORK"]
     reg = int(open(os.path.join(work, "py", "reg")).read())
     until = int(os.environ.get("WAIT_UNTIL", "0"))
     if until and reg + until > time.time():
         time.sleep(reg + until - time.time())
     for f in sorted(glob.glob(os.path.join(work, "py", "tok*"))):
         r = validate(os.environ["BROKER_URL"], open(f).read().strip())
         print(f"reg+{int(time.time())-reg}s service check {os.path.basename(f)}: valid = {getattr(r, 'valid', '?')}")
     PY
     ```
  3. `uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_agent.py"`
  4. `uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"`
  5. `env WAIT_UNTIL=125 uv run --no-project --with agentwrit==0.3.0 python "$P03_WORK/py/sdk_service.py"`
- **Expected:** Step 3: registered with `session_exp=reg+120s` and `sid set: True` (`expires_in` at most 120, whatever `max_ttl` the package asks for); renewals succeed until one ends at reg+120 s; the next `renew()` is refused by the broker and the package reports it (record the exception name and message; we do not control it). "STILL RENEWING" must not appear. Step 4 (before reg+120 s): the latest token `valid = True`, earlier ones `valid = False` (replaced by renewal). Step 5 (after reg+125 s): **every** token `valid = False`. If the package's calls differ from the program above (names or fields), record what it exposes and adjust only the calling code, not what is checked.

### P03-S9: A broker restart does not reset the session [ACCEPTANCE] (AC-05)

**Persona:** Security Reviewer; Operator restarts the broker · **Tool:** curl, `p03_broker` · **Mode:** both

- **Who:** The security reviewer, checking whether a restart (a crash, an upgrade, a deliberate one by an attacker with access to the host) gives live sessions a fresh start.
- **What:** An agent joins and renews once; the operator restarts the broker with the same settings; the agent renews again.
- **Why:** If the end were kept only in memory, every restart would hand every agent a new full session, and a stolen token could be kept alive by anything that restarts the broker.
- **Steps:**
  1. `p03_new_agent a9 60`
  2. `p03_renew a9`
  3. `p03_broker new 120`
  4. `p03_renew a9`
- **Expected:** Steps 2 and 4 HTTP 200. Step 4's `sid` and `session_exp` are exactly those of step 2 (`session_exp=reg+120s`). Step 3 shows the broker healthy again within 15 seconds.

### P03-S10: Raising the limit does not extend sessions that already exist [ACCEPTANCE] (AC-06)

**Persona:** Security Reviewer; Operator restarts the broker with a new limit · **Tool:** curl, `p03_broker` · **Mode:** both

- **Who:** The security reviewer, checking whether an operator (or an attacker who can change the setting) can stretch live sessions.
- **What:** An agent joins while the limit is 120 seconds; the operator restarts the broker with a limit of 3600 seconds; the agent renews. Then a new agent joins, to show the new limit really took effect.
- **Why:** If a setting change reached into existing sessions, the end would not be fixed at joining, and anyone able to change one setting could extend every stolen token at once.
- **Steps:**
  1. `p03_new_agent a10 60`
  2. `p03_broker new 3600`
  3. `p03_renew a10`
  4. `p03_new_agent a10b 60`
- **Expected:** Step 3 HTTP 200, `session_exp=reg+120s` (unchanged) and `exp` at most reg+120 s. Step 4 HTTP 200 with `session_exp=reg+3600s` (the new limit applies to new sessions only).

### P03-S11: The default limit applies when nothing is set [ACCEPTANCE] (AC-08)

**Persona:** Operator (starts the broker without the setting); Developer (the agent) · **Tool:** `p03_broker`, curl · **Mode:** both

- **Who:** An operator who has never heard of the new setting, the most common case after an upgrade.
- **What:** The broker starts with no `AA_MAX_SESSION_TTL` at all (in Container mode, compose then passes it empty). An agent joins.
- **Why:** If "not set" meant "no limit", every operator who did not read the release notes would still have the hole. If "empty" stopped the broker, every container user would have an outage on upgrade.
- **Steps:**
  1. `p03_broker new unset`
  2. `p03_new_agent a11 60`
- **Expected:** Step 1 healthy. Step 2 HTTP 200, `expires_in` 60, `session_exp=reg+3600s` (the documented default, one hour).

### P03-S12: A bad session limit stops the broker from starting [ACCEPTANCE] (AC-09)

**Persona:** Operator · **Tool:** `p03_broker`, `p03_broker_state` · **Mode:** both

- **Who:** An operator making a typing mistake in the setting.
- **What:** The operator starts the broker with the limit set to `0`, `-1`, `abc` and `1h`, one at a time, then with a correct value again.
- **Why:** Most settings in this broker quietly fall back to a default on a bad value. For a security limit that is dangerous: `0` could be read as "no limit", and `1h` could be silently ignored. The safe answer is to refuse to start and say why.
- **Steps:** for each value `0`, `-1`, `abc`, `1h`:
  1. `p03_broker new <value>`
  2. `p03_broker_state`
  then `p03_broker new 120`.
- **Expected:** For each value: step 1 says the broker did NOT become healthy; step 2 shows it is not running (Container: state `exited`) and the log shows `FATAL:` with `AA_MAX_SESSION_TTL`, the rule ("a whole number of seconds greater than 0") and the value given. The final `p03_broker new 120` is healthy.

### P03-S13: A token from before the upgrade cannot be renewed, and still works until it ends [ACCEPTANCE] (beyond AC-01..12, plan D-F)

**Persona:** Developer (the agent); Operator (upgrades the broker, reads the audit trail) · **Tool:** `p03_build_prev`, `p03_broker`, curl, `awrit` · **Mode:** both

- **Who:** An agent that joined on the previous version and is still running when the operator upgrades.
- **What:** The operator runs the previous version; an agent joins (its token has no session end). The operator upgrades in place (same database and key); the agent tries to renew.
- **Why:** A token from before the upgrade has no end written in it. If the new broker renewed it, every agent running at upgrade time would keep the old unlimited renewal. If the refusal also cancelled it, the upgrade would cut running work off mid-task instead of letting it finish its current token.
- **Steps:**
  1. `p03_build_prev` (record the commit)
  2. `p03_broker prev 120`
  3. `p03_new_agent a13 60`
  4. `p03_broker new 120`
  5. `p03_valid a13`
  6. `p03_renew a13`
  7. `p03_valid a13`
  8. `./bin/awrit audit events --event-type token_renewal_failed --agent-id "$(p03_agent_id a13)"`
  9. `p03_broker new 120` (leave the current version running)
- **Expected:** Step 3 HTTP 200, `sid=(none)`, `session_exp=(none)`. Step 5 `valid=true`. Step 6 **HTTP 401**, detail "token renewal failed". Step 7 still `valid=true` (not cancelled; steps 4-7 complete within the token's 60 seconds). Step 8 lists a `token_renewal_failed` entry, outcome `denied`, for a13 (its detail, via `--json` if cut short, says the token has no session).

---

## Coverage

| Scenario (spec `acceptance.feature`) | Stories |
|---|---|
| PC-01 The broker starts with a short session limit | P03-PC1, P03-PC2 |
| AC-01 An agent that keeps renewing is stopped at the limit | P03-S1 |
| AC-02 The last renewal is shortened | P03-S2 |
| AC-03 A renewal that can add no time is refused and leaves the token alone | P03-S3 |
| AC-04 A first token longer than the session is shortened | P03-S4 |
| AC-05 A broker restart does not reset the session | P03-S9 |
| AC-06 Raising the limit does not extend existing sessions | P03-S10 |
| AC-07 Same session id through renewals, different between registrations | P03-S5 |
| AC-08 The default limit applies when nothing is set | P03-S11 |
| AC-09 A bad session limit stops the broker | P03-S12 |
| AC-10 A refused renewal is recorded against the agent | P03-S6 |
| AC-11 A new launch token starts a new session | P03-S7 |
| AC-12 A service refuses a Python agent after its session end (real consumer) | P03-S8 |
| Contract: a pre-upgrade token is refused at renewal with 401 (spec §5, no scenario) | P03-S13 |

At least one `[ACCEPTANCE]` story uses a real consumer outside the broker: P03-S8 (the published Python SDK, as both the agent and the checking service).
