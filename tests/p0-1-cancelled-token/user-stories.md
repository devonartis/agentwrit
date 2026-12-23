# P0-1: A Cancelled Token Stays Cancelled — Acceptance Stories

**Branch:** `fix/p0-1-cancelled-token` · **Tracker:** `PATCH-01` · **Private issue:** #7 (SEC-RENEW-6)
**Written by:** the test-author, from the spec (`.plans/specs/P0/P0-1-cancelled-token-comes-back/spec.html`, its decisions D1 to D3 as recommended) and task T1 of the short plan, before any code. The implementer runs these stories and never edits them.
**Gherkin:** the draft `acceptance.feature` (AC-01 to AC-10, PC-01) was trimmed, not copied. The table at the end shows where each draft scenario went. Stories use the project template's format, not Gherkin.

## The change in plain words

When an operator cancels a token, the broker marks it cancelled in memory and tries to save that to its database. If the save fails today, the broker writes a line in its log and still says "done". After the next restart the list of cancelled tokens is rebuilt from the database only, so a stolen token the operator believed dead works again. An agent that gives up its own token ("release") is told "done" the same way, and a token renewal has the same gap.

After the fix, "done" means "saved". If the save fails, cancel, release and renew answer **503** with the text "cancellation was not saved; retry", and none of them is recorded as a success. The three decisions this test relies on (all as recommended in the spec):

- **D1** A cancel by the operator that cannot be saved still blocks the token in memory right away, and still reports failure. Blocked until the next restart beats not blocked at all.
- **D2** Release and renew save first. If the save fails the token stays valid, so the agent can simply try again.
- **D3** The "not saved" answer is 503, type `service_unavailable`, for all three routes.

**What these stories do not cover** (so none of them over-claims): audit entries that go missing while the database is locked (P1-3), two simultaneous renewals both succeeding (P3-8), pruning the cancelled list (P3-5). A cancelled token that was blocked in memory only (D1) and never saved comes back after a restart; the operator is told to retry, and story P01-S1 proves the retry makes it permanent.

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit` and the signing helper `./bin/edsign` | Every story runs compiled binaries, never `go run` | P01-PC1 | NOT VERIFIED |
| `curl`, `jq` 1.6 or newer, `openssl`, and the `sqlite3` command-line tool on the host | Requests, reading answers, generating a secret, and (bare-binary mode) holding the database locked | P01-PC2 | NOT VERIFIED |
| Docker and Docker Compose; broker image builds from this branch and answers health; the image's own `sqlite3` and `sh` | Container mode (runs first), and the database lock inside the container | P01-PC3 | NOT VERIFIED |
| Broker started from `./bin/broker` answers health | Bare-binary mode (runs second) | P01-PC4 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package in a fresh virtual environment | The outside consumer in P01-S5 | P01-PC5 | NOT VERIFIED |
| Operator command-line tool reaches the broker with the admin secret | Every operator step | P01-PC6 | NOT VERIFIED |
| A way to make the broker's database unwritable and writable again, and `awrit` still works while it is locked | Creates the failure the whole fix is about | P01-PC7 | NOT VERIFIED |
| An app with a "read data" limit and an agent holding a live token, created through the helpers | Starting point of every story | P01-PC8 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told. Run the preconditions once per mode (PC1, PC2 and PC5 once in total). Container mode runs first, bare-binary mode second, per project rule.

## How to run, for every story

Run from the repo root. Source the environment file once per shell: `source tests/p0-1-cancelled-token/env.sh`. It generates a random admin secret into a private file on first use (nothing secret is in the repo) and defines small helpers. The helpers do plumbing only and print answers with credentials shown as `<redacted>`:

- `ct_mode container|vps` tells the helpers which broker is running. Run it first in every shell.
- `ct_call METHOD PATH [TOKEN_FILE|none] [JSON_BODY]` sends exactly one request and prints the status and the answer.
- `ct_register_agent NAME SCOPE_JSON` emulates a production app creating an agent (app signs in, asks for a launch token, the agent proves its identity with a fresh key). Needs the app credentials from step 1 of P01-PC8.
- `ct_delegate FROM TO NEW SCOPE_JSON`, `ct_val jti|agent|task NAME`, `ct_valid NAME`, `ct_keep_new_token NAME`, `ct_audit EVENT jti|agent NAME`, `ct_exit COMMAND...` (shows output and "exit code: N"), `ct_metric_release`, `ct_log_count PATTERN`, `ct_log_show PATTERN` are small readers; each story says what it is using them for.
- `ct_lock_db` holds the broker's database locked from a second program (what a busy disk or a long backup looks like) until `ct_unlock_db`, or 300 seconds. `ct_restart` is what a deploy or crash does: stop the broker, start it again with the same database.

One shell command per call: no `&&`, `;` or pipes in anything a story tells you to run. State between commands lives in files under `$CT_WORK`, never in shell variables. Evidence files follow `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output piped straight into `tests/p0-1-cancelled-token/evidence/story-<ID>-<slug>.md`, verdict written only after reading the output. Container and bare-binary results go in the same file as two sections. **Secret scrub before commit:** evidence must hold no admin secret, client secret, token value, full token id or local path; use the redacted helpers and `ct_log_show`, and show `./bin/awrit --json app register` output only through `jq 'del(.client_secret)'`.

**Time limit that matters.** Agent tokens expire (the helper prints how many seconds). An expired token looks exactly like a cancelled one, so a "not valid" answer proves nothing once the token has expired. Every story therefore starts with a "valid=true" check on a fresh token, and must finish inside the lifetime printed at registration. If that time runs out, start the story again with a fresh agent.

**Always leave the database unlocked.** Every story ends with `ct_unlock_db`. If a story is abandoned halfway, run it before doing anything else.

**Container mode.** Fresh start so earlier runs cannot leak in: `docker compose down -v`, then `./scripts/stack_up.sh`, then `ct_mode container`, then `curl -s http://127.0.0.1:8080/v1/health`.
**Bare-binary mode.** `docker compose down`, then `ct_mode vps`, then `rm -f "$CT_VPS_DB"`, then `ct_vps_start`.

**Order within a mode:** PC1, PC2, PC3 or PC4 (the one for the mode), PC5, PC6, PC7, PC8, then S1, S2, S3, S4, S5. Re-run PC8 step 2 (a fresh agent) at the start of each story as the story says; the app from PC8 step 1 is reused.

---

## Preconditions

### P01-PC1: Compiled binaries exist [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, `ls` · **Mode:** both (built once)

- **Who:** The developer preparing the test run.
- **What:** Build the broker, the operator tool and the small signing helper agents use to prove identity, from the branch under test.
- **Why:** If we test an old build, every result below says nothing about this fix, and nobody would know.
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `./bin/awrit --help`; `git rev-parse --short HEAD` (record the commit under test), each as its own command.
- **Expected:** All three build with no error; `awrit --help` lists `revoke`, `audit`, `app`, `token`.

### P01-PC2: Host tools are present [PRECONDITION]

**Persona:** Developer · **Tool:** shell · **Mode:** both (checked once)

- **Who:** The developer.
- **What:** Confirm the small tools the helpers need are installed on this computer.
- **Why:** A missing tool shows up later as a confusing result, such as a "token is valid" that is really a failed request.
- **Steps:** `curl --version`; `jq --version`; `openssl version`; `sqlite3 --version`; `source tests/p0-1-cancelled-token/env.sh`; `ls -l "$CT_WORK/admin-secret"` (record only the file mode, never its contents).
- **Expected:** Every tool prints a version; `jq` is 1.6 or newer; the secret file exists and is readable by its owner only (`-rw-------`).

### P01-PC3: Container mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** `docker compose`, `curl` · **Mode:** Container

- **Who:** The developer.
- **What:** Start the broker the way users run it, in Docker, from this branch's code, with an empty database. Confirm the image carries the `sqlite3` tool the database lock needs.
- **Why:** Users run the image. If it will not start, or still serves an old build, container results are fiction. If the image has no `sqlite3`, the lock in PC7 cannot be made and the owner must hear that, not see stories quietly skipped.
- **Steps:** `docker --version`; `docker compose version`; `docker compose down -v`; `source tests/p0-1-cancelled-token/env.sh`; `./scripts/stack_up.sh`; `ct_mode container`; `curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health`; `docker compose exec -T broker sqlite3 --version`; `docker compose exec -T broker ls /data`.
- **Expected:** Health answers HTTP 200 and a healthy status. `sqlite3` prints a version. `/data` lists the database file (`data.db`).

### P01-PC4: Bare-binary mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** compiled `./bin/broker`, `curl` · **Mode:** Bare binary

- **Who:** The developer.
- **What:** Start the compiled broker directly on the machine with an empty database, as it would run on a server.
- **Why:** Docker can hide mistakes in paths, users and environment. The bare binary shows whether the code itself is right.
- **Steps:** `docker compose down`; `source tests/p0-1-cancelled-token/env.sh`; `ct_mode vps`; `rm -f "$CT_VPS_DB"`; `ct_vps_start`; `curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health`.
- **Expected:** Health answers HTTP 200. The log (`ct_log_show "listening|started"`) shows the broker listening on 127.0.0.1.

### P01-PC5: The Python package installs from the public package index [PRECONDITION]

**Persona:** Developer · **Tool:** Python 3.10+, `pip` · **Mode:** both (installed once)

- **Who:** The developer who will play the outside service in P01-S5.
- **What:** Make a fresh virtual environment in `$CT_WORK/venv`, install `agentwrit` from the public package index, and import it. Record the installed version.
- **Why:** P01-S5 is our proof that software we do not control relies on the fix correctly. If the package will not install, that proof cannot be made, and the owner must hear it rather than see the story quietly skipped.
- **Steps:** `python3 --version`; `python3 -m venv "$CT_WORK/venv"`; `"$CT_WORK/venv/bin/pip" install agentwrit`; `"$CT_WORK/venv/bin/pip" show agentwrit`; `"$CT_WORK/venv/bin/python" -c "import agentwrit; print(agentwrit.__name__)"`.
- **Expected:** Python 3.10 or newer; install succeeds; the import prints `agentwrit`. Record the version actually installed (the docs name v0.3.0).

### P01-PC6: The operator tool reaches the broker [PRECONDITION]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both

- **Who:** The operator.
- **What:** The operator lists registered apps with the command-line tool, which signs in with the admin secret behind the scenes.
- **Why:** Every operator step below depends on this. If sign-in fails, nothing after it can be trusted.
- **Steps:** `source tests/p0-1-cancelled-token/env.sh`; `./bin/awrit app list`.
- **Expected:** An empty table and no error on a fresh broker.

### P01-PC7: The database can be locked and unlocked, and the operator tool still works while it is locked [PRECONDITION]

**Persona:** Developer (creates the failure), Operator (checks the tool) · **Tool:** `ct_lock_db` helpers, `awrit` · **Mode:** both · **Draft scenario:** PC-01

- **Who:** The developer, who needs a safe, repeatable way to make the broker's database unwritable, and the operator, who must still be able to give commands during such an incident.
- **What:** Hold the broker's database locked from a second program. The operator runs a command that needs only a sign-in and a read of the audit record, which the broker keeps in memory (every operator command signs in, and each sign-in is written to the audit record, so the save fails). Then the lock is released and the same command is run again. Commands that read the database itself, such as `awrit app list`, are deliberately not used while locked: they fail with HTTP 500 at once, which is expected and says nothing about the operator's ability to act.
- **Why:** The whole fix is about what the broker says when it cannot save. If we cannot create that situation on demand, none of the later results mean anything. If the operator tool cannot even sign in while the database is locked, the operator could not cancel a token during a real incident, and the stories below would need to be replanned.
- **Steps:**
  1. `ct_log_count "database is locked"` (record the number, expected 0).
  2. `ct_lock_db`.
  3. `ct_exit ./bin/awrit audit events --limit 3` (record the exit code and how long it took; it must print a table of events).
  4. `ct_log_show "database is locked"` (the broker log must now say it could not save).
  5. `ct_unlock_db`.
  6. `ct_log_count "database is locked"` (record, call it N).
  7. `ct_exit ./bin/awrit audit events --limit 3`.
  8. `ct_log_count "database is locked"` (must equal N: no new failures once unlocked).
- **Expected:** Step 3 completes within about 30 seconds with exit code 0 and prints a table of events (the operator signed in and read the trail while the database was locked), and step 4 shows at least one line saying a save failed because the database is locked. Step 7 exit code 0 and step 8 shows no new failures. **If step 3 hangs, fails to sign in or prints no table, or the log never shows the lock, live testing stops and the owner is told** (see "Not confirmed" 1 and 2).

### P01-PC8: An app and an agent with a live token can be created [PRECONDITION]

**Persona:** Operator (registers the app), App (creates the agent, with curl through `ct_register_agent`) · **Tool:** `awrit`, `curl` · **Mode:** both

- **Who:** The operator, then the app, as in production.
- **What:** The operator registers an app limited to "read data". The app signs in, asks for an invitation (launch token) and an agent uses it to get its own short-lived token. The resource-server question "is this token valid?" is asked once.
- **Why:** This is the starting point of every story. If it fails, a later "token not valid" could mean the fix works, or could mean we never had a live token.
- **Steps:**
  1. Operator: `./bin/awrit --json app register --name p01-app --scopes "read:data:*" > "$CT_WORK/app.json"` (show it only through `jq 'del(.client_secret)' "$CT_WORK/app.json"`).
  2. App: `ct_register_agent pc8 '["read:data:*"]'`.
  3. `ct_valid pc8`.
- **Expected:** App registration prints no error. Registration of the agent ends `HTTP 200` and prints the token lifetime. `ct_valid pc8` prints `pc8: valid=true`.

---

## Acceptance stories

### P01-S1: The operator is told the truth about a cancel, and the retry makes it permanent [ACCEPTANCE]

**Persona:** Operator (`awrit`); Developer for the "is it valid" questions (curl, through the helper) · **Tool:** `awrit`, `curl` · **Mode:** both · **Draft scenarios:** AC-01, AC-02, AC-03, AC-04, AC-05 · **Decisions:** D1, D3

- **Who:** The operator, in the middle of an incident: a token has leaked and must be killed now. A resource server somewhere asks the broker whether that token is still good.
- **What:** The database is locked, so the broker cannot save. The operator cancels the leaked token. Before the fix the tool printed a table saying "REVOKED true" and the operator walked away, but the token would work again after the next restart. Now the tool must say plainly that the cancel was not saved and to retry, and end with a failure code. The token must already be blocked while the operator retries (D1). The audit record must not claim a cancel succeeded. The error must not reveal file names, database names or SQL. The database then recovers, the operator retries, the tool reports success, and a restart does not bring the token back.
- **Why:** If "done" is shown when it is not saved, the operator believes a stolen token is dead, leaves, and the next deploy or crash revives it. Everything the stolen token could read is exposed again with nobody watching. If the error text reveals internals, we are giving an attacker a map of the system.
- **Steps:**
  1. App: `ct_register_agent s1 '["read:data:*"]'`, then `ct_valid s1` (must print `valid=true`).
  2. `ct_lock_db`.
  3. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"`.
  4. Leak check on what the operator saw: `grep -c -i -E "sqlite|\.db|/data|select |insert |goroutine|panic|locked" "$CT_WORK/last.out"`.
  5. Developer: `ct_valid s1`.
  6. Operator: `ct_audit token_revoked jti s1` (the trail is read from memory, so it works while locked; see "Not confirmed" 3).
  7. `ct_unlock_db`.
  8. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s1)"`.
  9. Developer: `ct_valid s1`.
  10. `ct_restart`.
  11. Developer: `ct_valid s1`.
  12. Operator: `ct_audit token_revoked jti s1`.
- **Expected:**
  - Step 3: exit code is not 0. The output says HTTP 503, names the type `service_unavailable` and says "cancellation was not saved; retry". It does **not** print a table with `REVOKED` and `true`.
  - Step 4: prints `0`. (Nothing internal shown.)
  - Step 5: `s1: valid=false`. The token is already blocked while the operator retries.
  - Step 6: no event rows (`Showing 0 of 0 events`). A failed cancel is not written down as a success.
  - Step 8: exit code 0 and a table with `REVOKED true`, level `token`, count 1.
  - Step 9: `valid=false`. Step 11 (after the restart): `valid=false`. This is the line the fix is for.
  - Step 12: exactly one `token_revoked` event with outcome `success` (from step 8 only).
- **If it fails:** a step 3 exit code of 0, a table in step 3, a row in step 6, anything but 0 in step 4, or `valid=true` in step 11 each fail the story. Record which one.

### P01-S2: A saved cancel survives a restart at every level [ACCEPTANCE]

**Persona:** Operator (`awrit`); Developer for the "is it valid" questions · **Tool:** `awrit`, `curl` · **Mode:** both · **Draft scenario:** AC-06

- **Who:** The operator, who can cancel one token, everything one agent holds, everything one task holds, or everything handed down from one delegating agent.
- **What:** Five live tokens are created: one to cancel by token, one by agent, one by task, one handed down from a delegating agent (cancel by chain), and one that is never cancelled. The operator cancels each of the first four with the matching level, the database is healthy. The broker is restarted. The question "is this token valid?" is asked about all five.
- **Why:** The fix changes how every cancel level is saved. If one level quietly stops being saved, a deploy or crash revives exactly those tokens, and nobody will notice, because the other three levels work. The fifth token proves the cancels are precise and not a blanket refusal of everything.
- **Steps:**
  1. App: `ct_register_agent s2a '["read:data:*"]'` (cancelled by token).
  2. App: `ct_register_agent s2b '["read:data:*"]'` (cancelled by agent).
  3. App: `ct_register_agent s2c '["read:data:*"]'` (cancelled by task).
  4. App: `ct_register_agent s2d '["read:data:*"]'` (the delegating agent), `ct_register_agent s2e '["read:data:*"]'` (receives the handed-down token), then `ct_delegate s2d s2e s2f '["read:data:customer-1"]'` (token `s2f` is the handed-down one; cancel by chain targets `s2d`).
  5. App: `ct_register_agent s2g '["read:data:*"]'` (never cancelled).
  6. Developer: `ct_valid s2a`, `ct_valid s2b`, `ct_valid s2c`, `ct_valid s2f`, `ct_valid s2g` (all five must print `valid=true`).
  7. Operator: `./bin/awrit revoke --level token --target "$(ct_val jti s2a)"`.
  8. Operator: `./bin/awrit revoke --level agent --target "$(ct_val agent s2b)"`.
  9. Operator: `./bin/awrit revoke --level task --app "$(jq -r .app_id "$CT_WORK/app.json")" --target "$(ct_val task s2c)"`.
  10. Operator: `./bin/awrit revoke --level chain --target "$(ct_val agent s2d)"`.
  11. Developer: the same five `ct_valid` commands as step 6.
  12. `ct_restart`.
  13. Developer: the same five `ct_valid` commands again.
- **Expected:** Steps 7 to 10 each print a table with `REVOKED true` and count 1 or more. Step 6: five times `valid=true`. Step 11 and step 13 are identical: `s2a`, `s2b`, `s2c`, `s2f` print `valid=false`; `s2g` prints `valid=true`. Run the whole story inside the token lifetime printed at registration (about two minutes of work; if time is short, shorten the story by starting again).
- **If it fails:** any of the four cancelled tokens valid after step 13, or `s2g` not valid, fails the story. Name the level.

### P01-S3: An agent whose release could not be saved is told, and can try again [ACCEPTANCE]

**Persona:** Developer, emulating the agent that gives its token back (curl); Operator for the audit trail (`awrit`) · **Tool:** `curl`, `awrit` · **Mode:** both · **Draft scenario:** AC-07 · **Decisions:** D2, D3

- **Who:** An agent that has finished its task and hands its own token back, as the docs tell it to.
- **What:** The database is locked when the agent releases. Before the fix the broker answered "204 done" and wrote a success entry in the audit record, but after a restart the token worked again. Now the broker must answer 503, must not write a "released" success entry and must not count a release, and the token must stay valid so the agent can retry. After the database recovers the agent releases again and gets 204; a restart does not bring the token back.
- **Why:** An agent that is told "done" when it is not leaves a live credential behind, and the audit trail says that credential was handed back. A security review reading that trail would trust a record that is wrong.
- **Steps:**
  1. App: `ct_register_agent s3 '["read:data:*"]'`, then `ct_valid s3` (valid=true).
  2. `ct_metric_release` (record the count, call it M).
  3. `ct_lock_db`.
  4. Developer: `ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"`.
  5. Developer: `ct_valid s3`.
  6. Operator: `ct_audit token_released agent s3`.
  7. `ct_metric_release`.
  8. `ct_unlock_db`.
  9. Developer: `ct_call POST /v1/token/release "$CT_WORK/agents/s3.token"`.
  10. Operator: `ct_audit token_released agent s3`.
  11. `ct_metric_release`.
  12. Developer: `ct_valid s3`.
  13. `ct_restart`.
  14. Developer: `ct_valid s3`.
- **Expected:**
  - Step 4: HTTP 503, type `service_unavailable`, text "cancellation was not saved; retry". **Never 204.** The answer has no file path, database name, SQL text or stack trace.
  - Step 5: `s3: valid=true` (D2: left valid so the agent can retry).
  - Step 6: no event rows. Step 7: same count as step 2.
  - Step 9: HTTP 204 (the helper prints an empty body).
  - Step 10: exactly one `token_released` event with outcome `success`. Step 11: count is one higher than in step 2.
  - Step 12: `valid=false`. Step 14, after the restart: `valid=false`.
- **If it fails:** a 204 in step 4, `valid=false` in step 5, any row in step 6, a changed count in step 7, or `valid=true` in step 14 each fail the story.

### P01-S4: A renewal that cannot be saved is refused cleanly, and works after recovery [ACCEPTANCE]

**Persona:** Developer, emulating the agent that renews its token (curl); Operator for the audit trail (`awrit`) · **Tool:** `curl`, `awrit` · **Mode:** both · **Draft scenarios:** AC-08, AC-09 · **Decisions:** D2, D3

- **Who:** An agent in the middle of long work that renews its token, as the docs tell it to.
- **What:** Renewal works by cancelling the old token and then issuing a new one. With the database locked, the old token cannot be cancelled for good. Before the fix the broker could hand out a new token while the old one came back after a restart (two live tokens). Now the broker must answer 503, hand out no new token, and leave the agent's current token valid so the agent can retry. Other renewal failures (a garbage token) must still answer 401, not 503. After the database recovers the renewal succeeds, and after a restart the old token is not valid and the new one is.
- **Why:** If a busy disk makes renewal hand out a second token while the first still works, one agent holds two live credentials and a revocation can silently miss one. If a busy disk answered 401 ("your token is dead") a healthy agent would give up on work in progress; 503 tells it to retry.
- **Steps:**
  1. App: `ct_register_agent s4 '["read:data:*"]'`, then `ct_valid s4` (valid=true).
  2. `ct_lock_db`.
  3. Developer: `ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"`.
  4. `grep -c access_token "$CT_WORK/last.body"`.
  5. Developer: `ct_valid s4`.
  6. Developer: write a nonsense token with `echo "not-a-real-token" > "$CT_WORK/agents/garbage.token"`, then `ct_call POST /v1/token/renew "$CT_WORK/agents/garbage.token"`.
  7. Operator: `ct_audit token_renewed agent s4`.
  8. `ct_unlock_db`.
  9. Developer: `ct_call POST /v1/token/renew "$CT_WORK/agents/s4.token"`, then `ct_keep_new_token s4`.
  10. Developer: `ct_valid s4.new`, then `ct_valid s4` (the old one).
  11. `ct_restart`.
  12. Developer: `ct_valid s4.new`, then `ct_valid s4`.
  13. Operator: `ct_audit token_renewed agent s4`.
- **Expected:**
  - Step 3: HTTP 503, type `service_unavailable`, text "cancellation was not saved; retry". Not 200, not 401.
  - Step 4: prints `0` (no new token in the answer).
  - Step 5: `s4: valid=true` (the current token still works).
  - Step 6: the nonsense token is refused with HTTP 401, not 503. (Only the save failure becomes 503.)
  - Step 7: no event rows (no `token_renewed` success while unsaved).
  - Step 9: HTTP 200, a new token (shown redacted) and `expires_in`; the helper prints "new token saved as s4.new".
  - Step 10: `s4.new: valid=true`, `s4: valid=false`.
  - Step 12, after the restart: `s4.new: valid=true`, `s4: valid=false`.
  - Step 13: exactly one `token_renewed` event (from step 9).
- **If it fails:** a new token in step 3, `valid=false` for the current token in step 5, 503 in step 6, `s4: valid=true` in step 12, or `s4.new` not valid in step 12 each fail the story.

### P01-S5: A service using the published Python package refuses a cancelled token, before and after a restart [ACCEPTANCE]

**Persona:** Operator (`awrit`) for cancelling; the outside service is a real consumer, the one deliberate exception to "App uses curl" (it uses the published Python package) · **Tool:** `awrit`, Python package from the public index · **Mode:** both · **Draft scenario:** AC-10 · **Needs:** P01-PC5

- **Who:** The owner of a separate Python service that accepts AgentWrit tokens. Their service asks the broker, through the published `agentwrit` package, whether a token it was handed is still valid. They did not write the broker and cannot change it.
- **What:** The service is shown an agent's token and accepts it. The database is locked and the operator tries to cancel the token. The cancel is not saved (503), but the service is already told the token is not valid. The database recovers, the operator cancels again, the broker is restarted, and the service is shown the token once more.
- **Why:** This is the proof from outside the broker. Every other story reads the broker's answers with our own tools. A customer trusts what their own software is told. If a cancelled token is accepted again after a restart, the customer's service lets a stolen credential back in without any error ever being raised.
- **Steps:**
  1. Write the consumer program, as one command, to a file outside the repo:
     ```
     cat > "$CT_WORK/sdk_consumer.py" << 'PY'
     import os
     from agentwrit import validate
     token = open(os.environ["CT_TOKEN_FILE"]).read().strip()
     result = validate(os.environ["BROKER_URL"], token)
     print("service decision: valid =", getattr(result, "valid", "?"))
     PY
     ```
  2. App: `ct_register_agent s5 '["read:data:*"]'`.
  3. The service: `env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"` (we emulate the service by running the program it would run; call it CHECK below).
  4. `ct_lock_db`.
  5. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"`.
  6. The service: CHECK.
  7. `ct_unlock_db`.
  8. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"`.
  9. The service: CHECK.
  10. `ct_restart`.
  11. The service: CHECK.
  12. Record the installed package version: `"$CT_WORK/venv/bin/pip" show agentwrit`.
- **Expected:** Step 3: `valid = True`. Step 5: exit code is not 0 and the output says the cancel was not saved. Step 6: `valid = False` (blocked while the operator retries). Step 8: exit code 0, `REVOKED true`. Step 9: `valid = False`. Step 11 (after the restart): `valid = False`. If the package's call differs from the program above (name, arguments, field), the verdict records what the package actually exposes, and the test-author adjusts the program, not the implementer.
- **If it fails:** `valid = True` in step 11 fails the story and is the exact bug this fix removes. `valid = False` in step 3 means the token had already expired: start again.

---

## Coverage: where each draft scenario went

| Draft scenario | Where it is proved |
|---|---|
| PC-01 database can be locked and unlocked | P01-PC7 |
| AC-01 cancel not saved reports failure (message, exit code, no "revoked" table) | P01-S1 steps 3, 4 |
| AC-02 token is blocked while the operator retries (D1) | P01-S1 step 5, P01-S5 step 6 |
| AC-03 retry after recovery is permanent | P01-S1 steps 8 to 11 |
| AC-04 failed cancel is not recorded as a success | P01-S1 steps 6, 12 |
| AC-05 failure answer reveals nothing internal | P01-S1 step 4; the 503 bodies of S3 and S4 |
| AC-06 every level survives a restart | P01-S2 |
| AC-07 release not saved is retry-able, never 204, no success entry or count | P01-S3 |
| AC-08, AC-09 renew refused cleanly, then works after recovery; other failures stay 401 | P01-S4 |
| AC-10 outside Python service refuses a cancelled token after a restart | P01-S5 |
| Unchanged successful answers (200 / 204 / 200) | S1 step 8, S2 steps 7 to 10, S3 step 9, S4 step 9 |
| A refused, retry-able answer never reports success | S1 (exit code, no table, no success event), S3 (no 204, no event, no count), S4 (no token, no event) |

Draft scenarios merged or dropped: AC-01 to AC-05 became one operator story (one setup, one lock, one narrative). AC-08 and AC-09 became one story. Nothing from the draft is dropped.

## Not confirmed

These cannot be known without a running broker. Each is covered by a precondition step; if the answer is bad, live testing stops and the owner is told.

1. **Can `awrit` sign in while the database is locked?** CONFIRMED by the first live run (container mode, P01-PC7): `awrit app list` got past sign-in to the list request, and the broker log showed the failed audit save of the sign-in followed by the list failure. A re-check with `awrit audit events` while locked printed the event table with exit code 0. Sign-in survives a failed audit write. P01-PC7 step 3 now uses that command. Bare-binary mode still has to confirm it.
2. **How does the broker behave when its database is locked: fail at once, or wait?** CONFIRMED by the first live run (container mode): it fails at once. The whole `awrit app list` command ended in 0.24 seconds with HTTP 500 and the log showed `database is locked (5) (SQLITE_BUSY)`. No hang, so `awrit` needs no time limit here. Commands that read the database (`awrit app list`) fail with 500 while it is locked, so no operator step in these stories uses one between `ct_lock_db` and `ct_unlock_db`. Bare-binary mode still has to confirm the timing.
3. **Does `awrit audit events` work while the database is locked?** CONFIRMED in container mode by a check with the database locked: `awrit audit events --limit 3` and `awrit audit events --event-type token_revoked --agent-id <id>` both answered with a table and exit code 0, because `internal/handler/audit_hdl.go` reads the trail from memory. P01-S1 step 6, S3 step 6 and S4 step 7 rely on it. The trail read while locked can still lack a success entry whose save failed (the P1-3 gap); these stories only use it to show that no success entry was written. Bare-binary mode still has to confirm it.
4. **How long does an agent token last?** The helper asks for a 900 second maximum and prints `expires_in` at registration. If it is shorter than the time a story needs, the story must be shortened by the test-author, not skipped.
5. **The published Python package.** Whether `validate(broker_url, token)` exists with that shape and returns an object with a `valid` field is taken from an earlier story file (`tests/remove-admin-launch-tokens`), not from the package. P01-PC5 and P01-S5 step 12 record the real version and calls.
6. **The metric used in P01-S3.** The docs list `agentwrit_tokens_revoked_total` with a `level` label; that a release uses `level="release"` is taken from the spec's code excerpt. If the line is absent before the first release, `ct_metric_release` prints an empty count; treat that as zero.
7. **The exact words of the 503 answer on each route** are the spec's "cancellation was not saved; retry" and type `service_unavailable`. If the implementation words it differently, the verdict records what it says, and the owner decides whether the stories or the wording change. The test-author does that, not the implementer.
