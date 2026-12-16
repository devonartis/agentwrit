# NEW-BP-A8: A Reused Invitation Is Written to the Audit Log — Acceptance Stories

**Branch:** `fix/bp-a8-launch-token-reuse-audit` (from `develop` after fix #1, P3-2, merges) · **Private issue:** agentwrit-dev#46
**Written by:** the implementer (Claude Code, Opus 5.5) on 16 Dec 2026 from the scenarios in `.plans/implementation/2026-12-16-bp-a8-launch-token-reuse-audit-plan.html`, before any code. The separate test-author is paused (owner rule, 12 Dec); fix plans are pre-approved for this session (owner, 16 Dec). The live run is done by a separate agent, which never changes what a story requires.
**Private until the fix merges** (security rule). At merge they are copied to `tests/bp-a8-launch-token-reuse-audit/`; paths below name the private location.

## The change in plain words

An AI agent joins AgentWrit with an invitation called a **launch token**, which its app creates. An invitation works once. Until now, when someone presented an invitation that had already been used, the broker refused it but wrote nothing to its audit log, so the operator had no way to see that an invitation had leaked and someone else was trying it. After this fix the first such attempt adds an audit entry of type `launch_token_reused`, outcome `denied`, saying which app the invitation belonged to and when it was first used. Further attempts with the same invitation add at most one entry a minute, and that entry counts the attempts in between (`suppressed=<n>`), so one copied invitation sent over and over cannot fill the log. This includes an attempt made after the invitation's 30 seconds were up, and the losers when several agents race with one invitation. What the caller is told does not change.

**What this fix does not change** (so no story over-claims): the answers `POST /v1/register` gives (same status, same text); invitations that were never used and have run out, and strings that were never invitations, are refused as before and are **not** logged (one is usually a slow agent, the other is guessing noise that anyone could send to fill the log); the 30-second and single-use rules themselves (fix #1). Invitations are kept only in memory, so after a broker restart an old invitation is unknown and its reuse is "not found", not logged; that is not tested.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit`, `./bin/edsign` | Every story runs the compiled programs, never `go run` | A8-PC1 | NOT VERIFIED |
| `curl`, `jq`, `openssl`, `uv` | Requests, reading answers, a random secret, running the Python consumers | A8-PC1 | NOT VERIFIED |
| Docker and Docker Compose; the broker image builds from this branch | Container mode (runs first) | A8-PC2 | NOT VERIFIED |
| Broker started from `./bin/broker` answers health | VPS mode (runs second) | A8-PC2 | NOT VERIFIED |
| The operator tool reaches the broker with the admin secret | Operator steps | A8-PC2 | NOT VERIFIED |
| Python 3.10+, the published `agentwrit` package and the `cryptography` package from the public index | The outside consumers in A8-S4 and A8-S5 | A8-PC1 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told. Container mode (Docker) runs first, VPS mode (bare binary) second, per project rule (`AGENTS.md`, `.claude/rules/testing.md`; `tests/LIVE-TEST-TEMPLATE.md` still says VPS first, the rules win).

## How to run, for every story

Run from the repo root. Source the environment file once per shell: `source tests/bp-a8-launch-token-reuse-audit/env.sh`. It makes a random admin secret in a private file on first use (nothing secret is in the repo) and defines small helpers that only do plumbing and show answers with every credential replaced by `<redacted>`:

- `a8_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]` sends one request and prints the status, the time it was sent (UTC) and the answer.
- `a8_app_login` signs the app in (token kept in `$A8_WORK/app.token`).
- `a8_new_launch_token JSON_BODY` asks for a launch token as the app and keeps it for the next step (and in a private list used by A8-S6 to prove no launch token reaches the log).
- `a8_register_agent SCOPE_JSON [TASK]` emulates what an agent does in production: fetch the challenge, sign it with a **fresh** key (`./bin/edsign`), present both with the kept launch token. A second call with the same launch token is therefore a different agent, as a thief would be.
- `a8_reuse_burst N` sends the same registration with the kept launch token N times in one curl call (well-formed but unsigned; the reuse check runs before the signature check) and prints how many answers had each status. Used only in A8-S7.
- `a8_reuse_count` is the operator's count: it runs `./bin/awrit --json audit events --event-type launch_token_reused` and prints how many entries there are.

One shell command per call: no `&&`, `;` or pipes. State between commands lives in files under `$A8_WORK`. Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output straight into `$EVIDENCE_DIR/story-<ID>-<slug>.md`, verdict written only after reading the output. Container and VPS results go in the same file as two sections. **Secret scrub before commit:** no admin secret, client secret, token value or local path in evidence; use the helpers, and `jq 'del(.client_secret)'` when showing registration output. Never print `$A8_WORK/used-launch-tokens.txt`.

**Isolation (owner rule): a fresh broker of our own, never an existing one.** Record `docker ps -a` and `docker volume ls` before the run and after; they must match apart from `a8test`.
**Container mode.** `env COMPOSE_PROJECT_NAME=a8test AA_HOST_PORT=18080 ./scripts/stack_up.sh` (builds the image from the branch, new volume), then `curl -s http://127.0.0.1:18080/v1/health`. At the end of the mode: `docker compose -p a8test down -v` (only this project).
**VPS mode.** Remove `$A8_VPS_DB` if present (our own file only); start `env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$A8_VPS_DB" AA_SIGNING_KEY_PATH="$A8_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18080 ./bin/broker > "$A8_WORK/vps/broker.log" 2>&1` in the background. Stop only that process at the end.

**Order within a mode:** PC1 (once), PC2, then S1 to S7 in order. The counts in S6 and S7 assume exactly the stories before them ran once in this mode on a fresh broker; if a story is re-run, record it and adjust the expected count by what the re-run adds. App tokens expire; run `a8_app_login` again if a story gets HTTP 401 on the app's own request, and record that you did. Launch tokens live at most 30 seconds: run each story's steps without pauses except the ones written in.

---

## Preconditions

### A8-PC1: Programs and tools are ready [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, shell, `uv` · **Mode:** both (done once)

- **Who:** The developer preparing the test run.
- **What:** Build the broker, the operator tool and the small signing helper from this branch, confirm the command-line tools exist, and confirm the two Python packages the outside consumers need install from the public index.
- **Why:** If we test an old build, every result below says nothing about this fix. If the Python packages do not install, the outside-consumer proofs in S4 and S5 cannot be made, and the owner must hear that rather than see them skipped.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `git rev-parse --short HEAD` (record the commit); `curl --version`; `jq --version`; `openssl version`; `uv --version`; `uv run --no-project --with agentwrit python -c "import agentwrit, importlib.metadata as m; print('agentwrit', m.version('agentwrit'))"`; `uv run --no-project --with cryptography python -c "import importlib.metadata as m; print('cryptography', m.version('cryptography'))"`.
- **Expected:** All three programs build with no error. Each tool prints a version. The last two commands print `agentwrit` and `cryptography` with their installed versions (record both; `agentwrit` 0.3.0 was the version on 16 Dec).

### A8-PC2: Broker up on a fresh state, app registered, no reuse entries yet [PRECONDITION]

**Persona:** Operator (registration, listing and the audit read with `awrit`); Developer for the health check (curl) · **Tool:** `docker compose` or `./bin/broker`, `curl`, `awrit` · **Mode:** both

- **Who:** The operator, setting up an app the way they would on day one.
- **What:** Record the existing containers and volumes (not touched), start our own broker fresh (Container mode, then VPS mode, as in "How to run"), check health, register one app whose limit is "read data", list it, and confirm the audit log has no `launch_token_reused` entry yet.
- **Why:** Every later story is an invitation from this app being used and reused. If the app cannot be set up, or the log already holds reuse entries, none of the counts below can be trusted.
- **Steps:**
  1. `docker ps -a --format '{{.Names}}\t{{.Status}}'` and `docker volume ls` (Container mode only; record, touch nothing).
  2. Start the broker for this mode; `curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:18080/v1/health`.
  3. `./bin/awrit --json app register --name a8-app --scopes "read:data:*" > "$A8_WORK/app.json"`
  4. `jq 'del(.client_secret)' "$A8_WORK/app.json"` (record the app id: every later entry must name it)
  5. `./bin/awrit app list`
  6. `a8_reuse_count`
- **Expected:** Health HTTP 200. The app is registered (app id and client id shown, secret not shown) and listed as active with `read:data:*`. `launch_token_reused entries: 0`.

---

## Acceptance stories

### A8-S1: A second use of an invitation is refused and written to the log [ACCEPTANCE]

**Persona:** App (creates the invitation, with curl); both agents' registrations emulated with curl through `a8_register_agent`; Operator reads the count with `awrit` · **Tool:** curl, awrit · **Mode:** both · **Covers:** the A8 reproduction (`TestBP_LaunchTokenReuseIsAudited`)

- **Who:** The app invites one agent; then a second party, holding a copy of the same invitation (from a log, a build setting, a process listing), tries to join with it a few seconds later.
- **What:** The first agent joins. The second presents the same invitation within its 30 seconds. The operator then counts reuse entries.
- **Why:** A copied invitation being tried is the clearest sign that it leaked. Before this fix the broker refused it silently: the attacker learned nothing was watching, and the operator never knew. If this story fails, a stolen invitation can be tried with no trace.
- **Steps:**
  1. `a8_app_login`
  2. `a8_new_launch_token '{"agent_name":"a8-once","allowed_scope":["read:data:*"]}'`
  3. Immediately: `a8_register_agent '["read:data:*"]' a8-task-s1a`
  4. Immediately again, same invitation, new key: `a8_register_agent '["read:data:*"]' a8-task-s1b`
  5. Operator: `a8_reuse_count`
  6. Operator: `./bin/awrit audit events --event-type launch_token_reused --outcome denied`
- **Expected:** Step 2 **HTTP 201**. Step 3 **HTTP 200** with an agent id (token redacted). Step 4 **HTTP 401** `unauthorized`, detail "launch token: launch token already consumed" (the same answer as before the fix). Step 5 `launch_token_reused entries: 1`. Step 6 shows that one entry, outcome `denied`, empty agent id, detail starting "launch token reuse refused app_id=" followed by the app id from PC2, and a `first_used_at=` time within a second or two of step 3.

### A8-S2: A late reuse, after the invitation ran out, is still logged as reuse [ACCEPTANCE]

**Persona:** App (creates the invitation, curl); agents emulated with curl; Operator counts with `awrit` · **Tool:** curl, awrit · **Mode:** both

- **Who:** The app invites an agent with a 5-second invitation; the agent joins. A second party finds the invitation later and tries it after it has run out.
- **What:** First agent joins at once; the second presents the same invitation 7 seconds later.
- **Why:** Invitations live at most 30 seconds, so a thief who copies one from a log usually tries it after it has run out. The broker answers "expired" in that case. If only the "already used" answer were logged, most real leaks would still go unseen.
- **Steps:**
  1. `a8_app_login`
  2. `a8_new_launch_token '{"agent_name":"a8-late","allowed_scope":["read:data:*"],"ttl":5}'`
  3. Immediately: `a8_register_agent '["read:data:*"]' a8-task-s2a`
  4. `sleep 7`
  5. `a8_register_agent '["read:data:*"]' a8-task-s2b`
  6. Operator: `a8_reuse_count`
- **Expected:** Step 2 **HTTP 201**. Step 3 **HTTP 200**. Step 5 **HTTP 401** `unauthorized`, detail "launch token: launch token expired" (the same answer as before the fix). Step 6 `launch_token_reused entries: 2` (one more than after S1).

### A8-S3: Refusals that are not reuse are not logged as reuse [ACCEPTANCE]

**Persona:** App (creates the invitation, curl); agents emulated with curl; Developer makes a random string with `openssl`; Operator counts with `awrit` · **Tool:** curl, openssl, awrit · **Mode:** both

- **Who:** (a) An agent that starts too late, with an invitation nobody used. (b) Someone sending a made-up invitation.
- **What:** (a) The app makes a 2-second invitation; nobody uses it; an agent presents it after 4 seconds. (b) An agent presents 64 random hex characters that were never an invitation.
- **Why:** The reuse alarm must mean reuse. If a slow agent raised it, operators would learn to ignore it. If made-up strings raised it, anyone on the network could fill the audit log without holding any secret.
- **Steps:**
  1. `a8_app_login`
  2. `a8_new_launch_token '{"agent_name":"a8-unused","allowed_scope":["read:data:*"],"ttl":2}'`
  3. `sleep 4`
  4. `a8_register_agent '["read:data:*"]' a8-task-s3a`
  5. `openssl rand -hex -out "$A8_WORK/launch.token" 32`
  6. `a8_register_agent '["read:data:*"]' a8-task-s3b`
  7. Operator: `a8_reuse_count`
- **Expected:** Step 2 **HTTP 201**. Step 4 **HTTP 401**, detail "launch token: launch token expired". Step 6 **HTTP 401**, detail "launch token: launch token not found". Step 7 `launch_token_reused entries: 2` (unchanged since S2).

### A8-S4: Ten agents race with one invitation: one gets in, nine are refused, the reuse is logged [ACCEPTANCE]

**Persona:** App and agents, as software outside the broker: a plain Python program using the standard library for HTTP and the `cryptography` package for its Ed25519 keys (the deliberate exception to "App uses curl", because the point is a real consumer outside the broker); Operator counts with `awrit` · **Tool:** `uv run` (Python), awrit · **Mode:** both · **Needs:** A8-PC1, A8-PC2

- **Who:** An orchestrator written in Python by a customer, whose invitation was copied, so that several processes try it at the same instant (or an attacker racing the real agent).
- **What:** The program signs in as the app, makes one invitation, prepares ten agents (each with its own key and its own signed challenge), then sends all ten registrations at the same moment.
- **Why:** If two agents arrive together, both pass the first check and only one can use the invitation. The loser of that race used to fail without any trace, and a race is exactly how an attacker beats the real agent to its invitation. The reuse must be in the log. (Within one minute one invitation gets one entry; the other losers are counted and reported by the next entry for that invitation, as A8-S7 shows. Unit tests prove every loser is counted.)
- **Steps:**
  1. Write the program, as one command, to a file outside the repo:
     ```
     cat > "$A8_WORK/race_consumer.py" << 'PY'
     import base64, json, os, threading, urllib.request, urllib.error
     from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
     from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
     broker = os.environ["BROKER_URL"]
     creds = json.load(open(os.environ["A8_APP_JSON"]))
     def call(method, path, body=None, token=None):
         data = json.dumps(body).encode() if body is not None else None
         req = urllib.request.Request(broker + path, data=data, method=method,
                                      headers={"Content-Type": "application/json"})
         if token:
             req.add_header("Authorization", "Bearer " + token)
         try:
             with urllib.request.urlopen(req) as r:
                 return r.status, json.loads(r.read())
         except urllib.error.HTTPError as e:
             return e.code, json.loads(e.read())
     _, auth = call("POST", "/v1/app/auth", {"client_id": creds["client_id"], "client_secret": creds["client_secret"]})
     code, lt_body = call("POST", "/v1/app/launch-tokens",
                          {"agent_name": "a8-race", "allowed_scope": ["read:data:*"]}, auth["access_token"])
     print("launch token created -> HTTP", code)
     lt = lt_body["launch_token"]
     with open(os.environ["A8_USED"], "a") as f:
         f.write(lt + "\n")
     N = 10
     bodies = []
     for i in range(N):
         key = Ed25519PrivateKey.generate()
         _, ch = call("GET", "/v1/challenge")
         nonce = ch["nonce"]
         try:
             msg = bytes.fromhex(nonce)
         except ValueError:
             msg = nonce.encode()
         pub = key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
         bodies.append({"launch_token": lt, "nonce": nonce,
                        "public_key": base64.b64encode(pub).decode(),
                        "signature": base64.b64encode(key.sign(msg)).decode(),
                        "orch_id": "a8-race-orch", "task_id": "a8-race-%d" % i,
                        "requested_scope": ["read:data:*"]})
     barrier = threading.Barrier(N)
     results = [None] * N
     def agent(i):
         barrier.wait()
         results[i] = call("POST", "/v1/register", bodies[i])
     threads = [threading.Thread(target=agent, args=(i,)) for i in range(N)]
     for t in threads:
         t.start()
     for t in threads:
         t.join()
     for i, (c, b) in enumerate(results):
         print("agent %d -> HTTP %d | %s" % (i, c, "registered" if c == 200 else b.get("detail")))
     print("registered:", sum(1 for c, _ in results if c == 200),
           "| refused with 401:", sum(1 for c, _ in results if c == 401),
           "| other:", sum(1 for c, _ in results if c not in (200, 401)))
     PY
     ```
  2. `env A8_APP_JSON="$A8_WORK/app.json" A8_USED="$A8_WORK/used-launch-tokens.txt" uv run --no-project --with cryptography python "$A8_WORK/race_consumer.py"`
  3. Operator: `a8_reuse_count`
- **Expected:** Step 2 prints `launch token created -> HTTP 201`, ten agent lines, and the summary `registered: 1 | refused with 401: 9 | other: 0`. Each refused line's detail is either "launch token: launch token already consumed" (it arrived after the winner) or "consume launch token: launch token already consumed" (it lost the race inside the broker); which one each gets depends on timing and is recorded, not judged. Step 3 `launch_token_reused entries: 3` (one more than after S3: the first loser is logged, the other eight are counted, not logged). Any `other` result, or more than one registered, is a **FAIL**.

### A8-S5: The published Python SDK still works and raises no false alarm [ACCEPTANCE]

**Persona:** App, as software outside our control: a program using the published `agentwrit` Python package; Operator counts with `awrit` · **Tool:** `uv run` (Python), awrit · **Mode:** both · **Needs:** A8-PC1, A8-PC2

- **Who:** A developer's application using our published SDK in the normal way.
- **What:** The program signs in as the app, creates an agent (the SDK makes and uses an invitation under the hood), and checks the agent's token with the broker.
- **Why:** The alarm must not fire on normal use. If the SDK's ordinary flow wrote a reuse entry, every customer's log would fill with false alarms and real ones would be missed. And the SDK must still work after the upgrade.
- **Steps:**
  1. Write the SDK program:
     ```
     cat > "$A8_WORK/sdk_consumer.py" << 'PY'
     import json, os
     from agentwrit import AgentWritApp, validate
     creds = json.load(open(os.environ["A8_APP_JSON"]))
     broker = os.environ["BROKER_URL"]
     app = AgentWritApp(broker, creds["client_id"], creds["client_secret"])
     agent = app.create_agent("a8-orch", "a8-sdk-task", ["read:data:customer-7291"])
     print("SDK agent created: yes")
     print("validate after create, valid =", getattr(validate(broker, agent.access_token), "valid", "?"))
     PY
     ```
  2. `env A8_APP_JSON="$A8_WORK/app.json" uv run --no-project --with agentwrit python "$A8_WORK/sdk_consumer.py"`
  3. Operator: `a8_reuse_count`
- **Expected:** Step 2 prints "SDK agent created: yes" and `valid = True`; record the SDK version from PC1. Step 3 `launch_token_reused entries: 3` (unchanged since S4). If the SDK's calls differ from the program above (names or fields), record what the SDK exposes and adjust only the calling code, not what is checked.

### A8-S6: The operator sees every reuse, which app it was, and no secret [ACCEPTANCE]

**Persona:** Operator · **Tool:** `awrit` (plus `jq` and `grep` on files the operator's tool wrote) · **Mode:** both · **Needs:** S1 to S5 in this mode

- **Who:** The operator, reviewing the week's security events.
- **What:** The operator lists all reuse entries, reads which app each names and when the invitation was first used, finds the agent that legitimately used the S1 invitation, and checks that no invitation value was written anywhere in the log.
- **Why:** An entry is only useful if it says whose invitation leaked, so the operator can contact that app's owner and look at the agent that used it first. And the log must not itself leak the invitations it reports on: anyone who can read the log would then hold them.
- **Steps:**
  1. `./bin/awrit audit events --event-type launch_token_reused --outcome denied --limit 1000`
  2. `a8_reuse_count`
  3. `jq -c '.events[] | {id, timestamp, outcome, agent_id, task_id, orch_id, detail}' "$A8_WORK/reused.json"`
  4. `./bin/awrit audit events --event-type agent_registered`
  5. `./bin/awrit --json audit events --limit 1000 > "$A8_WORK/all-events.json"`
  6. `grep -c -F -f "$A8_WORK/used-launch-tokens.txt" "$A8_WORK/all-events.json"` (record the exit status)
- **Expected:** Steps 1 and 2: **3** `launch_token_reused` entries, all outcome `denied` (S1: 1, S2: 1, S4: 1). Step 3: every entry has empty `agent_id`, `task_id` and `orch_id`, and a detail "launch token reuse refused app_id=<the app id from PC2> first_used_at=<time> suppressed=0" (each is the first reuse of its invitation). Step 4: for the S1 and S2 entries, an `agent_registered` entry exists (tasks `a8-task-s1a`, `a8-task-s2a`) at the same second as that entry's `first_used_at`, so the operator can tell which agent used the invitation legitimately. Step 6 prints `0` with exit status 1 (grep found no launch token value in the whole log).

### A8-S7: One copied invitation sent over and over cannot fill the log [ACCEPTANCE]

**Persona:** App (creates the invitation, curl); the repeated attempts are sent with curl through `a8_reuse_burst`; Operator reads with `awrit` · **Tool:** curl, awrit · **Mode:** both · **Needs:** S1 to S6 in this mode (runs last, so S6's counts are not affected)

- **Who:** Someone holding a copy of a used invitation, sending it as fast as they can.
- **What:** The app makes an invitation and an agent uses it. Then the same invitation is sent 50 times in a row. A minute later it is sent once more.
- **Why:** A used invitation stays known to the broker until it restarts. If every attempt wrote an entry, one copy could add thousands of entries a second, fill the disk and bury real events. The operator must still see that the invitation is being tried, and roughly how often.
- **Steps:**
  1. `a8_app_login`
  2. `a8_new_launch_token '{"agent_name":"a8-flood","allowed_scope":["read:data:*"]}'`
  3. Immediately: `a8_register_agent '["read:data:*"]' a8-task-s7`
  4. Developer (curl, the metrics page is public): `curl -s -o "$A8_WORK/metrics-before.txt" "$BROKER_URL/v1/metrics"`, then `grep "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-before.txt"` (record the value)
  5. `a8_reuse_burst 50`
  6. Operator: `a8_reuse_count`
  7. `sleep 61`
  8. `a8_reuse_burst 1`
  9. Operator: `a8_reuse_count`
  10. Operator: `jq -c '.events[-2:][] | {id, timestamp, outcome, detail}' "$A8_WORK/reused.json"`
  11. Developer: `curl -s -o "$A8_WORK/metrics-after.txt" "$BROKER_URL/v1/metrics"`, then `grep "^agentwrit_launch_token_reuse_attempts_total" "$A8_WORK/metrics-after.txt"`
- **Expected:** Step 3 **HTTP 200**. Step 4 prints one line `agentwrit_launch_token_reuse_attempts_total <n>` with no labels. Step 5 `50 x HTTP 401`. Step 6 `launch_token_reused entries: 4` (one more than after S6). Step 8 `1 x HTTP 401`. Step 9 `launch_token_reused entries: 5`. Step 10 shows the two S7 entries, both naming the app from PC2 with the same `first_used_at`: the first with `suppressed=0`, the second, about 61 seconds later, with `suppressed=49` (the 50 attempts in step 5, less the one that was logged). Step 11 shows the counter **exactly 51 higher** than in step 4 (every attempt counted, logged or not), and no launch token value in either metrics file. If `.events` is not oldest-first, record the order and pick the two S7 entries by time; what is checked is unchanged.

---

## Coverage

| Scenario (plan) | Stories |
|---|---|
| The broker and the tools are ready | A8-PC1, A8-PC2 |
| A second use of an invitation is refused and logged | A8-S1, A8-S6 |
| A late reuse is still logged as reuse | A8-S2, A8-S6 |
| Refusals that are not reuse are not logged as reuse | A8-S3 |
| Many agents race with one invitation (real consumer) | A8-S4, A8-S6 |
| The published Python SDK still works, no false alarm (real consumer) | A8-S5 |
| The operator sees every reuse, and no secret | A8-S6 |
| One copied invitation sent over and over cannot fill the log | A8-S7 |
| Exact refusal paths (lookup under lock, race loser path), every race loser counted, limit per invitation | unit tests only (`internal/store/sql_store_test.go`, `internal/identity/id_svc_test.go`, run with `-race`) |

At least one `[ACCEPTANCE]` story uses a real consumer outside the broker: A8-S4 (a plain Python program with its own Ed25519 library) and A8-S5 (the published Python SDK), with the operator reading the result through `./bin/awrit` in A8-S6.
