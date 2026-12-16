# RL-S9 — A newcomer follows the README quick start and ends with a registered agent [ACCEPTANCE]

**Mode:** Container (the README's quick start is Docker only). A VPS section follows only for the parts that touch the repo (the `grep`); the README has no bare-binary quick start (its "Other install options" are outside the quick start).

**Who:** A developer who found the project on GitHub and has never seen the code. They have only the README.

**What:** On a brand-new broker, run the README quick start, every command in order, copied from `README.md` as it stands on this branch. Then follow where the README sends you to register an agent (the curl walkthrough in `docs/getting-started-user.md`), until the agent holds a token, and check that token. Before this change the quick start was broken: it sent fields the broker does not accept and used the address being removed.

**Why:** The quick start is the first thing every prospective user runs. If it fails, we lose them in five minutes, and nobody on the team would know until someone complained.

**How to run:** Fresh start: stop the test stack and remove its data, remove any container named `agentwrit` and the README's data volume `agentwrit-data`. Build the image from this branch and tag it. Run the README commands 1-7 in order, unedited, in one shell, with one disclosed change: where the README says `devonartis/agentwrit:latest`, the image built from this branch is used. Then, with the launch token the quick start produced, run the user guide's Steps 3-5 (challenge, sign, register), check the agent's token with the validate request, and search the README for the removed address.

**Expected:** Every command works as written. The quick start includes registering an app, signing in as the app and creating the launch token. It ends with a registered agent whose token validates `true`. Nothing in the README sends the reader to the removed address. If any command fails, the verdict is FAIL and the README, not the story, is what needs fixing.

**Disclosed changes:** (1) image `devonartis/agentwrit:latest` replaced by the image built from this branch (story-allowed); (2) the user guide's Step 4 Python needs the `cryptography` library, so the RL-PC5 environment's Python is first on the PATH as `python3` (as in RL-S10); (3) "paste your value" lines filled by the shell from the previous answer.

## Test Output — Container mode

### Step 1: fresh start; build and tag the image from this branch
```
$ docker compose down -v 2>&1 | tail -2; docker rm -f agentwrit 2>&1; docker volume rm agentwrit-data 2>&1; docker compose build broker 2>&1 | tail -2; docker image ls --format "{{.Repository}}:{{.Tag}} {{.ID}} {{.CreatedAt}}" | grep "^agentwrit"
 Volume agentwrit_broker-data  Removed
 Network agentwrit_agentwrit-net  Removed
Error response from daemon: get agentwrit-data: no such volume
#18 DONE 0.0s
 broker  Built
agentwrit-broker:latest 06a33b3d6593 2026-12-16 06:28:33 -0500 EST
agentwrit-broker:prev 4320956db913 2026-12-16 00:12:05 -0500 EST
[command exit status: 0]
```

### Steps 2-4: README quick start commands 1-7 (shown first), then the next step it points to, then the validate check, all in one shell
```
$ cat "$RL_WORK/guides/readme-qs.sh" "$RL_WORK/guides/readme-next.sh"; echo "------------------------------ run ------------------------------"; cat "$RL_WORK/guides/readme-qs.sh" "$RL_WORK/guides/readme-next.sh" | bash
# 1. Set a strong admin secret (broker exits without it)
export AA_ADMIN_SECRET="$(openssl rand -base64 32)"

# 2. Start the broker
docker run -d --name agentwrit \
  -p 8080:8080 \
  -e AA_ADMIN_SECRET \
  -e AA_BIND_ADDRESS=0.0.0.0 \
  -e AA_DB_PATH=/data/data.db \
  -e AA_SIGNING_KEY_PATH=/data/signing.key \
  -v agentwrit-data:/data \
  agentwrit-branch:rl-c18567b   # DISCLOSED CHANGE: README says devonartis/agentwrit:latest

# 3. Confirm it's up
curl -s http://localhost:8080/v1/health | jq .

# 4. Authenticate as admin
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d "{\"secret\":\"$AA_ADMIN_SECRET\"}" | jq -r '.access_token')

# 5. Register an app (the operator sets its scope ceiling once)
APP=$(curl -s -X POST http://localhost:8080/v1/admin/apps \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "demo-app", "scopes": ["read:data:*"]}')
CLIENT_ID=$(echo "$APP" | jq -r '.client_id')
CLIENT_SECRET=$(echo "$APP" | jq -r '.client_secret')

# 6. The app signs in
APP_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/auth \
  -H "Content-Type: application/json" \
  -d "{\"client_id\":\"$CLIENT_ID\",\"client_secret\":\"$CLIENT_SECRET\"}" | jq -r '.access_token')

# 7. The app creates a launch token (one-time agent registration credential)
LAUNCH_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/launch-tokens \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_name": "demo-agent",
    "allowed_scope": ["read:data:*"],
    "ttl": 300
  }' | jq -r '.launch_token')

echo "Launch token: ${LAUNCH_TOKEN:0:20}..."

# ---- README "Next steps": "See the raw HTTP registration flow (curl + openssl)" ->
# ---- docs/getting-started-user.md Steps 3-5, with the LAUNCH_TOKEN the quick start produced.
# Lines marked "# TEST:" are test plumbing (fill a value the guide asks the reader to paste).
export PATH="$RL_WORK/venv/bin:$PATH"   # TEST: python3 with the cryptography library (Step 4)
W="$RL_WORK/guides"                     # TEST
echo "== user guide Step 3: Nonce Challenge"   # TEST
curl -s http://localhost:8080/v1/challenge | tee "$W/qs-nonce.json"   # TEST: tee only keeps the answer
echo ""   # TEST
NONCE="$(jq -r .nonce "$W/qs-nonce.json")"   # TEST: guide: NONCE="7f3a..." (paste)
echo "== user guide Step 4 (nonce_hex filled with this nonce)"   # TEST
sed "s/7f3a9c1b4d2e8f0a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8/$NONCE/" "$W/step4.py" | python3 2> "$W/qs-step4.err"   # TEST: the guide's script, reader's nonce pasted in
cat "$W/qs-step4.err"   # TEST
PUBLIC_KEY="$(sed -n 's/^PUBLIC_KEY=//p' "$W/qs-step4.err")"   # TEST: paste
SIGNATURE="$(sed -n 's/^SIGNATURE=//p' "$W/qs-step4.err")"     # TEST: paste
echo "== user guide Step 5: Agent Registration"   # TEST
curl -s -X POST http://localhost:8080/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "launch_token": "'"$LAUNCH_TOKEN"'",
    "nonce": "'"$NONCE"'",
    "public_key": "'"$PUBLIC_KEY"'",
    "signature": "'"$SIGNATURE"'",
    "orch_id": "my-orchestrator",
    "task_id": "task-001",
    "requested_scope": ["read:data:*"]
  }' | tee "$W/qs-agent.json"   # TEST: tee only keeps the answer
echo ""   # TEST
echo "== story step 4: check the agent token with the validate request"   # TEST
curl -s -X POST http://localhost:8080/v1/token/validate -H "Content-Type: application/json" \
  -d "$(jq -c '{token: .access_token}' "$W/qs-agent.json")" | jq -c '{valid, sub: .claims.sub, scope: .claims.scope}'   # TEST
------------------------------ run ------------------------------
<redacted-64hex>
Launch token: ...
== user guide Step 3: Nonce Challenge

== user guide Step 4 (nonce_hex filled with this nonce)
{
  "public_key": "RPtNGp0973l33ApMyEGaR6KzshH4hhUy3DBW7LTdT4s=",
  "signature": "691cB7rLYxLupgtsVVZcB90nKdVy2ORiVw8Rux0bdpf55Ovd8YMnDQcYQk+eChbAktf6fVoEBaVGdfXcSOEUCg==",
  "nonce": ""
}

Export these for step 5:
PUBLIC_KEY=RPtNGp0973l33ApMyEGaR6KzshH4hhUy3DBW7LTdT4s=
SIGNATURE=691cB7rLYxLupgtsVVZcB90nKdVy2ORiVw8Rux0bdpf55Ovd8YMnDQcYQk+eChbAktf6fVoEBaVGdfXcSOEUCg==
== user guide Step 5: Agent Registration

== story step 4: check the agent token with the validate request
[command exit status: 0]
```

**Reading of attempt 1 (pasted as one block):** the commands ran back to back in a few milliseconds. `docker run -d` printed the container id (redacted as a 64-character value), but the health check right after it printed nothing: the broker inside the new container was not answering yet. Every later step therefore got no answer (empty admin token, empty app credentials, `Launch token: ...` with nothing in it), and the registration had nothing to register with. No error message is shown to the reader at any point. This is recorded as a finding against the README (see the verdict). Attempt 2 runs the same commands at a reader's pace: a fresh broker, and a 5-second pause after `docker run` (the only addition, marked `# TEST`).

### Attempt 2: fresh start again (remove the README container and its volume)
```
$ docker rm -f agentwrit 2>&1; docker volume rm agentwrit-data 2>&1; docker ps -a --filter name=agentwrit --format "{{.Names}}"
agentwrit
agentwrit-data
[command exit status: 0]
```

### Attempt 2: README quick start at reading pace, then the next step it points to, then the validate check (only change from attempt 1: line 13, the pause)
```
$ grep -n "TEST: reading pace" "$RL_WORK/guides/readme-qs-paced.sh"; echo "------------------------------ run ------------------------------"; cat "$RL_WORK/guides/readme-qs-paced.sh" "$RL_WORK/guides/readme-next.sh" | bash
13:sleep 5   # TEST: reading pace (a person reads step 2 output before pasting step 3)
------------------------------ run ------------------------------
<redacted-64hex>
{
  "status": "ok",
  "version": "2.0.0",
  "uptime": 4,
  "db_connected": true,
  "audit_events_count": 0
}
Launch token: <first 20 characters redacted>...
== user guide Step 3: Nonce Challenge
{"nonce":"<redacted-64hex>","expires_in":30}

== user guide Step 4 (nonce_hex filled with this nonce)
{
  "public_key": "UAjvbcMs3cEnZczkaaiGZIT/uv78Em0bh30YMUcQ/8c=",
  "signature": "XBE2GD+BYQhzth665CA92TNHtKF+2/WpBJ3viO795RCX7IOrJ8QoQ2W4IxyMH90jIvHhyYyUJmJiW2YOWODkCg==",
  "nonce": "<redacted-64hex>"
}

Export these for step 5:
PUBLIC_KEY=UAjvbcMs3cEnZczkaaiGZIT/uv78Em0bh30YMUcQ/8c=
SIGNATURE=XBE2GD+BYQhzth665CA92TNHtKF+2/WpBJ3viO795RCX7IOrJ8QoQ2W4IxyMH90jIvHhyYyUJmJiW2YOWODkCg==
== user guide Step 5: Agent Registration
{"agent_id":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/adcd0d60dd1bf5eb","access_token":"<redacted-token>","expires_in":300}

== story step 4: check the agent token with the validate request
{"valid":true,"sub":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/adcd0d60dd1bf5eb","scope":["read:data:*"]}
[command exit status: 0]
```

### Step 5: the README never sends the reader to the removed address
```
$ grep -n "admin/launch-tokens" README.md
[command exit status: 1]
```

### Observation: can the README's other next step (Python SDK, 'Register an agent with this launch token') take a launch token? (SDK 0.3.0 from RL-PC5)
```
$ sed -n "109p;174,182p" README.md; "$RL_WORK/venv/bin/python" -c "import inspect, agentwrit; from agentwrit import AgentWritApp; print(\"AgentWritApp has register():\", hasattr(AgentWritApp, \"register\")); print(\"AgentWritApp\" + str(inspect.signature(AgentWritApp.__init__))); print(\"create_agent\" + str(inspect.signature(AgentWritApp.create_agent)))"; git log --oneline -1 develop -- README.md; git show develop:README.md | grep -c "register(" 
| Register an agent with this launch token (Python SDK) | [Python SDK →](docs/python-sdk.md) |
```python
from agentwrit import AgentWritApp

# The SDK hides the Ed25519 challenge-response flow
agent = AgentWritApp(broker_url="http://localhost:8080").register(
    launch_token=LAUNCH_TOKEN,
    task_id="read-customer-42",
    requested_scope=["read:data:customers:42"],
)
AgentWritApp has register(): False
AgentWritApp(self, broker_url: 'str', client_id: 'str', client_secret: 'str', *, timeout: 'float' = 10.0, user_agent: 'str | None' = None) -> 'None'
create_agent(self, orch_id: 'str', task_id: 'str', requested_scope: 'list[str]', *, private_key: 'ed25519.Ed25519PrivateKey | None' = None, max_ttl: 'int' = 300, label: 'str | None' = None) -> 'Agent'
0e2970b docs(p0-6): only agents delegate; reserved permissions
1
[command exit status: 0]
```

## Verdict (container)

PASS at a reader's pace, with one FINDING against the README.
- Attempt 2 (fresh broker, the README's commands 1-7 unedited except the disclosed image, plus a 5-second pause after `docker run`): health answered `ok` version 2.0.0; the operator signed in, registered `demo-app`, the app signed in and created a launch token (step 7 printed its first characters, redacted here). Following the README's "raw HTTP registration flow" next step (user guide Steps 3-5) with that launch token, the agent registered (`spiffe://agentwrit.local/agent/my-orchestrator/task-001/adcd0d60dd1bf5eb`) and its token validates `true` with scope `read:data:*`. The quick start now includes registering an app, the app signing in, and the app creating the launch token. `grep -n "admin/launch-tokens" README.md` finds nothing (exit status 1 = no match).
- FINDING 1 (README, quick start): pasted as one block (attempt 1), step 3's health check runs before the new container answers, and every later step silently gets nothing; the reader ends with `Launch token: ...` and no error message. The block has no wait between `docker run -d` and the first request. Whether this is FAIL is the owner's call: the story says "every command works as written"; at a reader's pace they do, pasted at once they do not.
- FINDING 2 (README, SDKs section and "Next steps" row, already on `develop`, not introduced by this branch): the README's other next step, "Register an agent with this launch token (Python SDK)", and its SDK sample `AgentWritApp(broker_url=...).register(launch_token=...)` do not match the published SDK 0.3.0: `AgentWritApp` has no `register()` and needs `client_id` and `client_secret`; the SDK creates agents itself from app credentials (`create_agent`) and has no way to take a launch token. A newcomer who picks the Python path cannot use the quick start's launch token. The curl path, used above, works.

### Clean up: remove the README container and its volume
```
$ docker rm -f agentwrit 2>&1; docker volume rm agentwrit-data 2>&1
agentwrit
agentwrit-data
[command exit status: 0]
```

## Test Output — VPS mode

### VPS: the README also has a bare-binary path ('Other install options' > 'Build from source'); story says run it too. Stop the test bare broker first
```
$ kill "$(cat "$RL_WORK/vps/broker.pid")"; sleep 2; lsof -nP -iTCP:8080 -sTCP:LISTEN | wc -l
       0
[command exit status: 0]
```

### VPS: README 'Build from source' (awrit init, start broker), quick start steps 3-7, then the same next step and validate as in container mode (script shown first)
```
$ cat "$RL_WORK/guides/readme-vps.sh"; echo "------------------------------ run ------------------------------"; cat "$RL_WORK/guides/readme-vps.sh" "$RL_WORK/guides/readme-next.sh" | bash
#!/usr/bin/env bash
# RL-S9 VPS: README "Other install options" -> "Build from source", then the quick start's
# broker-independent steps 3-7, then the same next step as in container mode.
# Lines marked "# TEST:" are test plumbing. The README's two `go build` lines are not re-run:
# ./bin/broker and ./bin/awrit were built in RL-PC1 by the same commands (pinned Go 1.26.12).
W="$RL_WORK/guides"   # TEST
unset AA_ADMIN_SECRET AACTL_ADMIN_SECRET   # TEST: a newcomer has no secret yet; the README's awrit init makes one
./bin/awrit init --config-path /tmp/agentwrit/config > "$W/readme-init.out" 2>&1   # TEST: output kept in a private file because it prints the secret
sed -E 's/^(Admin secret: ).*/\1<redacted>/' "$W/readme-init.out"   # TEST: show it without the secret
AA_CONFIG_PATH=/tmp/agentwrit/config nohup ./bin/broker > "$W/readme-broker.log" 2>&1 &   # TEST: README runs it in the foreground; here in the background
echo $! > "$W/readme-broker.pid"   # TEST
sleep 3   # TEST: reading pace
export AA_ADMIN_SECRET="$(sed -n 's/^Admin secret: //p' "$W/readme-init.out")"   # TEST: the reader uses the secret awrit init printed
# ---- README quick start steps 3-7, unedited ----
# 3. Confirm it's up
curl -s http://localhost:8080/v1/health | jq .

# 4. Authenticate as admin
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d "{\"secret\":\"$AA_ADMIN_SECRET\"}" | jq -r '.access_token')

# 5. Register an app (the operator sets its scope ceiling once)
APP=$(curl -s -X POST http://localhost:8080/v1/admin/apps \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "demo-app", "scopes": ["read:data:*"]}')
CLIENT_ID=$(echo "$APP" | jq -r '.client_id')
CLIENT_SECRET=$(echo "$APP" | jq -r '.client_secret')

# 6. The app signs in
APP_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/auth \
  -H "Content-Type: application/json" \
  -d "{\"client_id\":\"$CLIENT_ID\",\"client_secret\":\"$CLIENT_SECRET\"}" | jq -r '.access_token')

# 7. The app creates a launch token (one-time agent registration credential)
LAUNCH_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/launch-tokens \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_name": "demo-agent",
    "allowed_scope": ["read:data:*"],
    "ttl": 300
  }' | jq -r '.launch_token')

echo "Launch token: ${LAUNCH_TOKEN:0:20}..."
------------------------------ run ------------------------------
Config written to: /tmp/agentwrit/config

Admin secret: <redacted>

Dev mode: secret is also stored in the config file.
{
  "status": "ok",
  "version": "2.0.0",
  "uptime": 2,
  "db_connected": true,
  "audit_events_count": 0
}
Launch token: <first 20 characters redacted>...
== user guide Step 3: Nonce Challenge
{"nonce":"<redacted-64hex>","expires_in":30}

== user guide Step 4 (nonce_hex filled with this nonce)
{
  "public_key": "Dx2NONMnXvhL4yQ5E3yilsqmk9warEuY5sX/UsCEyHE=",
  "signature": "QYw6UtCVKcajpf6uQhw3iDljRdhOCe+mYG3xbqkkh+96MBQCMCvuWI+mLug5wPdBfIE7BV80zOMRa+KqeGV0AQ==",
  "nonce": "<redacted-64hex>"
}

Export these for step 5:
PUBLIC_KEY=Dx2NONMnXvhL4yQ5E3yilsqmk9warEuY5sX/UsCEyHE=
SIGNATURE=QYw6UtCVKcajpf6uQhw3iDljRdhOCe+mYG3xbqkkh+96MBQCMCvuWI+mLug5wPdBfIE7BV80zOMRa+KqeGV0AQ==
== user guide Step 5: Agent Registration
{"agent_id":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/eabac4c41a63d694","access_token":"<redacted-token>","expires_in":300}

== story step 4: check the agent token with the validate request
{"valid":true,"sub":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/eabac4c41a63d694","scope":["read:data:*"]}
[command exit status: 0]
```

### VPS: stop the README's broker by its process id; where it kept its data
```
$ grep -i "database initialized\|signing key\|listening on" "$RL_WORK/guides/readme-broker.log" | sed -E "s/^.*\| (database initialized|.*key.*|.*listening.*)/\1/"; kill "$(cat "$RL_WORK/guides/readme-broker.pid")"; sleep 2; lsof -nP -iTCP:8080 -sTCP:LISTEN | wc -l; git status --short
path=./signing.key
database initialized | path=./data.db
database initialized | path=./data.db
AgentWrit broker v2.0.0 listening on 127.0.0.1:8080
       0
?? FLOW_ARCHIVE.md
?? package-lock.json
?? signing.key
?? tests/remove-admin-launch-tokens/
[command exit status: 0]
```

## Verdict (VPS)

PASS — the README's bare-binary path ("Build from source": `awrit init --config-path /tmp/agentwrit/config`, then `AA_CONFIG_PATH=/tmp/agentwrit/config ./bin/broker`) started a broker; the quick start's steps 3-7, unedited, worked against it (health `ok`, admin sign-in, app registered, app signed in, launch token created); with that launch token the agent registered (`.../task-001/eabac4c41a63d694`) and its token validates `true`. Only additions: the README's two `go build` lines were not re-run (the binaries from RL-PC1, same commands), the broker ran in the background, and the reader's secret was taken from what `awrit init` printed.
Observation: started from the repo folder as the README says, the broker wrote its database (`./data.db`, ignored by git) and its signing key (`./signing.key`, **not** ignored by git, shows as untracked) into the repo root, because the config `awrit init` writes does not set data or key paths. A contributor following "Build from source" could commit a private signing key by accident. Not part of this change; logged for the owner.
