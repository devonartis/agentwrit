# RL-S10 — The getting-started guides run as written [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** A new operator reading `docs/getting-started-operator.md` ("The Bootstrap Flow"), then a new developer reading `docs/getting-started-user.md`.

**What:** On a fresh broker, run the operator guide's bootstrap flow command by command as written on this branch (operator signs in, registers an app, the app signs in and creates a launch token), then the user guide's launch-token and registration steps (operator signs in, registers an app, the app signs in and creates a launch token, the agent fetches a challenge, signs it, registers). Finally ask the broker whether the agent's token is genuine.

**Why:** These two pages are where people learn how to run the system. A guide that teaches an address that is gone, or a command that fails, produces a wrong first impression and support tickets.

**How to run:** Start a fresh broker. Run each guide's commands in the order the guide gives them, copied from the file. Only values the guide tells the reader to supply are filled in (the app's client id and secret from the registration answer, the launch token, nonce, public key and signature from the previous answers). Because a launch token in the guides lives 30 seconds, each guide's steps run as one sequence, with the "paste your value here" lines filled from the previous answer by the shell instead of by hand.

**Expected:** Each guide leads to a registered agent without an error. Neither guide uses the removed operator address. Each shows the app path: operator registers an app, the app signs in, the app creates the launch token. Any edit beyond supplying the values the guide asks for means FAIL.

**Disclosed environment note:** the user guide's Step 4 says "Using Python with the `cryptography` library". This machine's system Python does not have that library, so the Python from RL-PC5's fresh environment (which has it, as a dependency of the `agentwrit` package) is put first on the PATH as `python3`. No guide command is changed.

## Test Output — Container mode

### Container: fresh broker for the guides
```
$ docker compose down -v 2>&1 | tail -2; ./scripts/stack_up.sh 2>&1 | tail -3; sleep 3; curl -s -w "\nHTTP %{http_code}\n" http://localhost:8080/v1/health
 Volume agentwrit_broker-data  Removed
 Network agentwrit_agentwrit-net  Removed
 Container agentwrit-broker-1  Started
Stack is up.
Broker health: curl http://127.0.0.1:8080/v1/health
{"status":"ok","version":"2.0.0","uptime":2,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
```

### Container: operator guide bootstrap flow (Steps 1-3), then the agent registers (user guide Steps 3-5). The script is shown first, then its run.
```
$ cat "$RL_WORK/guides/guide-op.sh"; echo "------------------------------ run ------------------------------"; bash "$RL_WORK/guides/guide-op.sh"
#!/usr/bin/env bash
# RL-S10 part 1: docs/getting-started-operator.md "The Bootstrap Flow", Steps 1-3, as written,
# then the agent registers with that launch token using docs/getting-started-user.md Steps 3-5
# (the operator guide's Step 4 is a diagram with no commands).
# Lines marked "# TEST:" are test plumbing (fill a value the guide asks the reader to supply,
# or show progress). Every other command line is copied from the guide.
# TEST: environment (guide line 163-164 export AACTL_BROKER_URL/AACTL_ADMIN_SECRET; env.sh sets both)
export PATH="$RL_WORK/venv/bin:$PWD/bin:$PATH"   # TEST: python3 with cryptography; awrit on PATH
W="$RL_WORK/guides"                               # TEST
echo "== operator guide Step 1: Authenticate as Admin"   # TEST
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")
echo "admin token obtained: $([ -n "$ADMIN_TOKEN" ] && echo yes || echo no)"   # TEST
echo "== operator guide Step 2: Register an App (CLI form)"   # TEST
awrit app register --name data-app --scopes "read:data:*,write:data:*" 2>&1 | tee "$W/op-app.txt"   # TEST: tee only keeps the answer
echo "== operator gives client_id and client_secret to the app"   # TEST
CLIENT_ID=$(awk '$1=="CLIENT_ID"{print $2}' "$W/op-app.txt")          # TEST: value the guide says to give the app
CLIENT_SECRET=$(awk '$1=="CLIENT_SECRET"{print $2}' "$W/op-app.txt")  # TEST: value the guide says to give the app
echo "== operator guide Step 3: The App Creates a Launch Token"   # TEST
APP_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/auth \
  -H "Content-Type: application/json" \
  -d "{\"client_id\": \"$CLIENT_ID\", \"client_secret\": \"$CLIENT_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")
echo "app token obtained: $([ -n "$APP_TOKEN" ] && echo yes || echo no)"   # TEST
curl -s -X POST http://localhost:8080/v1/app/launch-tokens \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $APP_TOKEN" \
  -d '{
    "agent_name": "data-processor",
    "allowed_scope": ["read:data:*", "write:data:*"],
    "max_ttl": 300,
    "single_use": true,
    "ttl": 30
  }' | tee "$W/op-lt.json"   # TEST: tee only keeps the answer
echo ""   # TEST
LAUNCH_TOKEN=$(jq -r .launch_token "$W/op-lt.json")   # TEST: "Save the launch token" (paste)
echo "== agent registers: user guide Step 3: Nonce Challenge"   # TEST
curl -s http://localhost:8080/v1/challenge | tee "$W/op-nonce.json"   # TEST: tee only keeps the answer
echo ""   # TEST
NONCE=$(jq -r .nonce "$W/op-nonce.json")   # TEST: "Save the nonce" (paste)
echo "== user guide Step 4: Key Generation and Proof of Identity (nonce_hex filled with this nonce)"   # TEST
sed "s/7f3a9c1b4d2e8f0a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8/$NONCE/" "$W/step4.py" | python3 2> "$W/op-step4.err"   # TEST: the guide's script, reader's nonce pasted in
cat "$W/op-step4.err"   # TEST
PUBLIC_KEY=$(sed -n 's/^PUBLIC_KEY=//p' "$W/op-step4.err")   # TEST: "Save the output values" (paste)
SIGNATURE=$(sed -n 's/^SIGNATURE=//p' "$W/op-step4.err")     # TEST: "Save the output values" (paste)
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
  }' | tee "$W/op-agent.json"   # TEST: tee only keeps the answer
echo ""   # TEST
echo "== third party checks the agent token (POST /v1/token/validate)"   # TEST
curl -s -X POST http://localhost:8080/v1/token/validate -H "Content-Type: application/json" \
  -d "$(jq -c '{token: .access_token}' "$W/op-agent.json")" | jq -c '{valid, sub: .claims.sub, scope: .claims.scope}'   # TEST
------------------------------ run ------------------------------
== operator guide Step 1: Authenticate as Admin
admin token obtained: yes
== operator guide Step 2: Register an App (CLI form)
FIELD          VALUE
APP_ID         app-data-app-0197e2
CLIENT_ID      da-a9329ca1be3a
CLIENT_SECRET  <redacted-64hex>
SCOPES         read:data:*, write:data:*
TOKEN_TTL      1800s

WARNING: Save the client_secret — it cannot be retrieved again.
== operator gives client_id and client_secret to the app
== operator guide Step 3: The App Creates a Launch Token
app token obtained: yes
{"launch_token":"<redacted-64hex>","expires_at":"2026-12-16T11:30:02Z","policy":{"allowed_scope":["read:data:*","write:data:*"],"max_ttl":300}}

== agent registers: user guide Step 3: Nonce Challenge
{"nonce":"<redacted-64hex>","expires_in":30}

== user guide Step 4: Key Generation and Proof of Identity (nonce_hex filled with this nonce)
{
  "public_key": "VzbyjR2sKs/EnSQLdM0FCS2SqOujNZ20lKgJmgpSH9E=",
  "signature": "PIYmpayqlIuKEU3KBb02sWei2ZaMkg0OL74xLypA2pl8H+iRnMdXQjl67d2xncd0WA6q190a07smNZSOBE1ZBw==",
  "nonce": "<redacted-64hex>"
}

Export these for step 5:
PUBLIC_KEY=VzbyjR2sKs/EnSQLdM0FCS2SqOujNZ20lKgJmgpSH9E=
SIGNATURE=PIYmpayqlIuKEU3KBb02sWei2ZaMkg0OL74xLypA2pl8H+iRnMdXQjl67d2xncd0WA6q190a07smNZSOBE1ZBw==
== user guide Step 5: Agent Registration
{"agent_id":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/6b3849ac931f363f","access_token":"<redacted-token>","expires_in":300}

== third party checks the agent token (POST /v1/token/validate)
{"valid":true,"sub":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/6b3849ac931f363f","scope":["read:data:*"]}
[command exit status: 0]
```

### Container: user guide Steps 1-5. The script is shown first, then its run.
```
$ cat "$RL_WORK/guides/guide-user.sh"; echo "------------------------------ run ------------------------------"; bash "$RL_WORK/guides/guide-user.sh"
#!/usr/bin/env bash
# RL-S10 part 2: docs/getting-started-user.md "Quick Start: Get a Token in 6 Steps", Steps 1-5,
# as written. Step 6 calls an example downstream API (your-api.example.com), so in its place a
# third party checks the token with the broker.
# Lines marked "# TEST:" are test plumbing (fill a value the guide asks the reader to paste,
# or show progress). Every other command line is copied from the guide.
export PATH="$RL_WORK/venv/bin:$PATH"   # TEST: python3 with the cryptography library (Step 4)
W="$RL_WORK/guides"                     # TEST
echo "== Step 1: Admin Authentication"   # TEST
curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}"
echo ""   # TEST
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

echo "Admin token saved: $ADMIN_TOKEN"
echo "== Step 2: Launch Token Creation (register an app, sign in as the app, create the launch token)"   # TEST
curl -s -X POST http://localhost:8080/v1/admin/apps \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"name": "my-app", "scopes": ["read:data:*"]}' | tee "$W/user-app.json"   # TEST: tee only keeps the answer
echo ""   # TEST
CLIENT_ID="$(jq -r .client_id "$W/user-app.json")"          # TEST: guide: CLIENT_ID="paste-client_id-here"
CLIENT_SECRET="$(jq -r .client_secret "$W/user-app.json")"  # TEST: guide: CLIENT_SECRET="paste-client_secret-here"
APP_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/auth \
  -H "Content-Type: application/json" \
  -d "{\"client_id\": \"$CLIENT_ID\", \"client_secret\": \"$CLIENT_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")
echo "app token obtained: $([ -n "$APP_TOKEN" ] && echo yes || echo no)"   # TEST
curl -s -X POST http://localhost:8080/v1/app/launch-tokens \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $APP_TOKEN" \
  -d '{
    "agent_name": "my-agent",
    "allowed_scope": ["read:data:*"],
    "max_ttl": 300,
    "single_use": true,
    "ttl": 30
  }' | tee "$W/user-lt.json"   # TEST: tee only keeps the answer
echo ""   # TEST
LAUNCH_TOKEN="$(jq -r .launch_token "$W/user-lt.json")"   # TEST: guide: LAUNCH_TOKEN="a1b2c3d4e5f6...paste-your-value-here"
echo "== Step 3: Nonce Challenge"   # TEST
curl -s http://localhost:8080/v1/challenge | tee "$W/user-nonce.json"   # TEST: tee only keeps the answer
echo ""   # TEST
NONCE="$(jq -r .nonce "$W/user-nonce.json")"   # TEST: guide: NONCE="7f3a..." (paste)
echo "== Step 4: Key Generation and Proof of Identity (nonce_hex filled with this nonce)"   # TEST
sed "s/7f3a9c1b4d2e8f0a5b6c7d8e9f0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8/$NONCE/" "$W/step4.py" | python3 2> "$W/user-step4.err"   # TEST: the guide's script, reader's nonce pasted in
cat "$W/user-step4.err"   # TEST
PUBLIC_KEY="$(sed -n 's/^PUBLIC_KEY=//p' "$W/user-step4.err")"   # TEST: guide: PUBLIC_KEY="<base64-encoded-public-key>"
SIGNATURE="$(sed -n 's/^SIGNATURE=//p' "$W/user-step4.err")"     # TEST: guide: SIGNATURE="<base64-encoded-signature>"
echo "== Step 5: Agent Registration"   # TEST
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
  }' | tee "$W/user-agent.json"   # TEST: tee only keeps the answer
echo ""   # TEST
echo "== in place of Step 6: a third party checks the agent token (POST /v1/token/validate)"   # TEST
curl -s -X POST http://localhost:8080/v1/token/validate -H "Content-Type: application/json" \
  -d "$(jq -c '{token: .access_token}' "$W/user-agent.json")" | jq -c '{valid, sub: .claims.sub, scope: .claims.scope}'   # TEST
------------------------------ run ------------------------------
== Step 1: Admin Authentication
{"access_token":"<redacted-token>","expires_in":300,"token_type":"Bearer"}

Admin token saved: <redacted-token>
== Step 2: Launch Token Creation (register an app, sign in as the app, create the launch token)
{"app_id":"app-my-app-7b6aea","name":"","client_id":"ma-c6d5ff626360","client_secret":"<redacted-64hex>","scopes":["read:data:*"],"token_ttl":1800,"status":""}

app token obtained: yes
{"launch_token":"<redacted-64hex>","expires_at":"2026-12-16T11:30:24Z","policy":{"allowed_scope":["read:data:*"],"max_ttl":300}}

== Step 3: Nonce Challenge
{"nonce":"<redacted-64hex>","expires_in":30}

== Step 4: Key Generation and Proof of Identity (nonce_hex filled with this nonce)
{
  "public_key": "XD7Xg67qlXSUcCxeT+DDfVdFb574NM7VVUn8NEeKJA8=",
  "signature": "wuF+XnMMmqCuJOdBfvGkPrn6dhouFH8WP9JaAksaEWDIrVxd2Tq3oy5pk5nwrh7pydS4C3kN/AGK4GfRmynMDA==",
  "nonce": "<redacted-64hex>"
}

Export these for step 5:
PUBLIC_KEY=XD7Xg67qlXSUcCxeT+DDfVdFb574NM7VVUn8NEeKJA8=
SIGNATURE=wuF+XnMMmqCuJOdBfvGkPrn6dhouFH8WP9JaAksaEWDIrVxd2Tq3oy5pk5nwrh7pydS4C3kN/AGK4GfRmynMDA==
== Step 5: Agent Registration
{"agent_id":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/dc15e3282ade4d99","access_token":"<redacted-token>","expires_in":300}

== in place of Step 6: a third party checks the agent token (POST /v1/token/validate)
{"valid":true,"sub":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/dc15e3282ade4d99","scope":["read:data:*"]}
[command exit status: 0]
```

### Neither guide mentions the removed address (mode-independent)
```
$ grep -c "admin/launch-tokens" docs/getting-started-operator.md docs/getting-started-user.md
docs/getting-started-operator.md:0
docs/getting-started-user.md:0
[command exit status: 1]
```

## Verdict (container)

PASS — on a fresh broker, the operator guide's Bootstrap Flow ran as written: the operator signed in, registered `data-app` with `awrit`, the app signed in and created a launch token (`read:data:*`, `write:data:*`, max 300 s); with that launch token the agent fetched a challenge, signed it with the guide's own Python and registered (`spiffe://agentwrit.local/agent/my-orchestrator/task-001/6b3849ac931f363f`), and its token validates `true`. The user guide's Steps 1-5 ran as written: admin sign-in, app `my-app` registered, app signed in, launch token created, challenge, signature, registration (`.../task-001/dc15e3282ade4d99`), token validates `true`. No command errored. Only values the guides tell the reader to supply were filled in (client id and secret, launch token, nonce, public key, signature). Neither guide contains `admin/launch-tokens` (0 matches each; grep's exit status 1 just means "no match"); both teach the app path.
Notes, not failures: the operator guide's Step 4 (agent registers) is a diagram with no commands, so the registration used the user guide's Steps 3-5; the user guide's prerequisites line `docker-compose --version` (the old Compose command) was not part of the steps run.

## Test Output — VPS mode

### VPS: fresh bare broker for the guides (stop the running one by its process id, remove its database, start again)
```
$ kill "$(cat "$RL_WORK/vps/broker.pid")"; sleep 2; rm -f "$RL_VPS_DB" "$RL_VPS_DB-wal" "$RL_VPS_DB-shm"; env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$RL_VPS_DB" AA_SIGNING_KEY_PATH="$RL_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 nohup ./bin/broker > "$RL_WORK/vps/broker.log" 2>&1 & echo $! > "$RL_WORK/vps/broker.pid"; sleep 3; curl -s -w "\nHTTP %{http_code}\n" http://localhost:8080/v1/health
{"status":"ok","version":"2.0.0","uptime":2,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
```

### VPS: operator guide bootstrap flow then agent registration (same script as in container mode, shown there)
```
$ bash "$RL_WORK/guides/guide-op.sh"
== operator guide Step 1: Authenticate as Admin
admin token obtained: yes
== operator guide Step 2: Register an App (CLI form)
FIELD          VALUE
APP_ID         app-data-app-b85e42
CLIENT_ID      da-eb7b04972e7e
CLIENT_SECRET  <redacted-64hex>
SCOPES         read:data:*, write:data:*
TOKEN_TTL      1800s

WARNING: Save the client_secret — it cannot be retrieved again.
== operator gives client_id and client_secret to the app
== operator guide Step 3: The App Creates a Launch Token
app token obtained: yes
{"launch_token":"<redacted-64hex>","expires_at":"2026-12-16T11:36:33Z","policy":{"allowed_scope":["read:data:*","write:data:*"],"max_ttl":300}}

== agent registers: user guide Step 3: Nonce Challenge
{"nonce":"<redacted-64hex>","expires_in":30}

== user guide Step 4: Key Generation and Proof of Identity (nonce_hex filled with this nonce)
{
  "public_key": "lWtzpwlWC2zoyszcsHRV6CO0RIqwmItwtkX5r94kZCA=",
  "signature": "WxNoI+NWmORqVAxWXKD66MEofJ5TJ9seE+krem0jwpRbJ8Zf76yhZsUR4FGGHtBIZTthV9qhtGY53WzH9ArkDg==",
  "nonce": "<redacted-64hex>"
}

Export these for step 5:
PUBLIC_KEY=lWtzpwlWC2zoyszcsHRV6CO0RIqwmItwtkX5r94kZCA=
SIGNATURE=WxNoI+NWmORqVAxWXKD66MEofJ5TJ9seE+krem0jwpRbJ8Zf76yhZsUR4FGGHtBIZTthV9qhtGY53WzH9ArkDg==
== user guide Step 5: Agent Registration
{"agent_id":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/5fc23761b00b9b81","access_token":"<redacted-token>","expires_in":300}

== third party checks the agent token (POST /v1/token/validate)
{"valid":true,"sub":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/5fc23761b00b9b81","scope":["read:data:*"]}
[command exit status: 0]
```

### VPS: user guide Steps 1-5 (same script as in container mode, shown there)
```
$ bash "$RL_WORK/guides/guide-user.sh"
== Step 1: Admin Authentication
{"access_token":"<redacted-token>","expires_in":300,"token_type":"Bearer"}

Admin token saved: <redacted-token>
== Step 2: Launch Token Creation (register an app, sign in as the app, create the launch token)
{"app_id":"app-my-app-8549b3","name":"","client_id":"ma-089e67cbae7f","client_secret":"<redacted-64hex>","scopes":["read:data:*"],"token_ttl":1800,"status":""}

app token obtained: yes
{"launch_token":"<redacted-64hex>","expires_at":"2026-12-16T11:36:37Z","policy":{"allowed_scope":["read:data:*"],"max_ttl":300}}

== Step 3: Nonce Challenge
{"nonce":"<redacted-64hex>","expires_in":30}

== Step 4: Key Generation and Proof of Identity (nonce_hex filled with this nonce)
{
  "public_key": "blvShbss/sAHLfDlQea45boa6sCdViYymJyh6a4bABQ=",
  "signature": "HjPEl7UijGYWjIA+oFqjUuu929uM/pg5bzFMv77hpMiWocCvk1LQEuw04LF1E3nXYzsi9pdrvKZ3+AalPM4aDA==",
  "nonce": "<redacted-64hex>"
}

Export these for step 5:
PUBLIC_KEY=blvShbss/sAHLfDlQea45boa6sCdViYymJyh6a4bABQ=
SIGNATURE=HjPEl7UijGYWjIA+oFqjUuu929uM/pg5bzFMv77hpMiWocCvk1LQEuw04LF1E3nXYzsi9pdrvKZ3+AalPM4aDA==
== Step 5: Agent Registration
{"agent_id":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/0766a2d06ab0f458","access_token":"<redacted-token>","expires_in":300}

== in place of Step 6: a third party checks the agent token (POST /v1/token/validate)
{"valid":true,"sub":"spiffe://agentwrit.local/agent/my-orchestrator/task-001/0766a2d06ab0f458","scope":["read:data:*"]}
[command exit status: 0]
```

## Verdict (VPS)

PASS — on a fresh bare broker both guides ran as written to a registered agent whose token validates `true`: operator guide (app `data-app` via `awrit`, app signs in, launch token, agent `.../task-001/5fc23761b00b9b81`) and user guide (app `my-app` via HTTP, app signs in, launch token, agent `.../task-001/0766a2d06ab0f458`). No command errored; only the values the guides ask the reader to supply were filled in.
