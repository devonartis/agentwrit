# P03-PC2 — Broker up with a 120-second session limit, app registered [PRECONDITION] (PC-01)

**Mode:** both (Container section first, VPS section second)

**Who:** The operator, setting the broker up with a short session limit the way any operator sets a limit (starts the broker, registers and lists the app with `awrit`). The health check is a developer's curl.

**What:** Start a brand-new broker with the session limit set to 120 seconds (`AA_MAX_SESSION_TTL=120`), check it answers, register one app that may only "read data", and list it. Container mode uses its own Docker project (`p03test`) on port 18080 with a new volume; VPS mode runs the compiled `./bin/broker` on 127.0.0.1:18080 with a new, empty data folder.

**Why:** Every later story needs a broker that ends agent sessions two minutes after they start and an app that can invite agents. If either is missing, nothing below can be trusted.

**How to run:** Source the environment file. Container: build and start the stack with `env AA_MAX_SESSION_TTL=120 ./scripts/stack_up.sh`. VPS: `p03_broker new 120` (starts the compiled broker). Then curl the health address, register the app with `awrit` (its answer is saved to a private work file; the secret is never shown), show the answer without the secret, and list apps with `awrit`.

**Expected:** Health HTTP 200. The app is registered (app id and client id shown, secret not shown) and listed as active with `read:data:*`.

## Test Output — Container mode

### container: start the stack with a 120 s session limit, register and list the app
```
$ p03_mode container
mode: container
[command exit status: 0]
$ env AA_MAX_SESSION_TTL=120 ./scripts/stack_up.sh > "$P03_WORK/stack_up.log" 2>&1; echo "stack_up.sh exit status: $?"; grep -vE "^#[0-9]+ (sha256|extracting|transferring|\\[internal\\]|resolve)" "$P03_WORK/stack_up.log" | tail -12
stack_up.sh exit status: 0
#19 DONE 0.0s
 Image p03test-broker Built 
 Network p03test_agentwrit-net Creating 
 Volume p03test_broker-data Creating 
 Volume p03test_broker-data Created 
 Network p03test_agentwrit-net Created 
 Container p03test-broker-1 Creating 
 Container p03test-broker-1 Created 
 Container p03test-broker-1 Starting 
 Container p03test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18080/v1/health
[command exit status: 0]
$ p03_wait_health 30
broker healthy (HTTP 200)
[command exit status: 0]
$ docker compose ps -a broker --format "{{.Name}}: {{.State}} ({{.Status}})"
p03test-broker-1: running (Up 1 second (health: starting))
[command exit status: 0]
$ docker compose exec broker printenv AA_MAX_SESSION_TTL
120
[command exit status: 0]
$ curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"
{"status":"ok","version":"2.0.0","uptime":1,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name p03-app --scopes "read:data:*" > "$P03_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$P03_WORK/app.json"
{
  "app_id": "app-p03-app-bbd606",
  "name": "",
  "client_id": "pa-2a6a99118398",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p03-app  app-p03-app-bbd606  pa-2a6a99118398  active  read:data:*  1800s      2026-12-16T13:46:26Z
Total: 1
[command exit status: 0]
```

### container verdict

PASS (Container) — A new stack under project `p03test` was built from this checkout and started (new network, new volume `p03test_broker-data`). The container sees `AA_MAX_SESSION_TTL=120`. Health answered HTTP 200 with 0 audit events (a fresh database). The operator registered `p03-app` (app id and client id shown, secret not shown) and `awrit app list` shows it active with `read:data:*`. Tester note: the first start attempt ran inside the command sandbox, which blocked Docker's builder from writing its activity file; the start was run again outside the sandbox and that run is the one recorded here.


## Test Output — VPS mode

### vps: new empty work folder, start ./bin/broker with a 120 s session limit, register and list the app
```
$ p03_mode vps
mode: vps
[command exit status: 0]
$ ls -A "$P03_WORK/vps"
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_broker_state
bare broker: running
[AA:BROKER:OK] 2026-12-16T14:00:39Z | main | signing key loaded | path=$P03_WORK/vps/signing.key
[AA:store:OK] 2026-12-16T14:00:39Z | sqlite | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T14:00:39Z | main | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:store:OK] 2026-12-16T14:00:39Z | sqlite | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T14:00:39Z | main | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T14:00:39Z | main | starting broker | addr=127.0.0.1:18080, version=2.0.0
AgentWrit broker v2.0.0 listening on 127.0.0.1:18080
[AA:HTTP:OK] 2026-12-16T14:00:39Z | handler | request completed | method=GET, path=/v1/health, status=200, latency=230.75µs, request_id=e8245ac6442023ec
[command exit status: 0]
$ curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name p03-app --scopes "read:data:*" > "$P03_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$P03_WORK/app.json"
{
  "app_id": "app-p03-app-c607d6",
  "name": "",
  "client_id": "pa-b2c7b22c1e43",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p03-app  app-p03-app-c607d6  pa-b2c7b22c1e43  active  read:data:*  1800s      2026-12-16T14:00:39Z
Total: 1
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The work folder for VPS mode was new and empty. The compiled `./bin/broker` started on 127.0.0.1:18080 with `AA_MAX_SESSION_TTL=120`, a new database and a new signing key (0 audit events loaded) and answered health with HTTP 200. The operator registered `p03-app` (app id and client id shown, secret not shown) and `awrit app list` shows it active with `read:data:*`. (The 120 s limit itself shows in P03-S1, where the session end is reg+120 s.)


## Re-run on 87d2735 — vps mode

### vps (87d2735): new empty work folder, start ./bin/broker with a 120 s session limit, register and list the app
```
$ curl -s -o /dev/null -w "HTTP %{http_code} (000 = nothing listening on 18080 before the start)\n" "$BROKER_URL/v1/health"
HTTP 000 (000 = nothing listening on 18080 before the start)
[command exit status: 7]
$ p03_mode vps
mode: vps
[command exit status: 0]
$ ls -A "$P03_WORK/vps"
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_broker_state
bare broker: running
[AA:BROKER:OK] 2026-12-16T14:20:23Z | main | signing key loaded | path=$P03_WORK/vps/signing.key
[AA:store:OK] 2026-12-16T14:20:23Z | sqlite | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T14:20:23Z | main | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:store:OK] 2026-12-16T14:20:23Z | sqlite | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T14:20:23Z | main | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T14:20:23Z | main | starting broker | addr=127.0.0.1:18080, version=2.0.0
AgentWrit broker v2.0.0 listening on 127.0.0.1:18080
[AA:HTTP:OK] 2026-12-16T14:20:24Z | handler | request completed | method=GET, path=/v1/health, status=200, latency=189.542µs, request_id=788a81dc3d999a36
[command exit status: 0]
$ curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name p03-app --scopes "read:data:*" > "$P03_WORK/app.json"
[command exit status: 0]
$ jq 'del(.client_secret)' "$P03_WORK/app.json"
{
  "app_id": "app-p03-app-8b32cc",
  "name": "",
  "client_id": "pa-67c4474b9bb6",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p03-app  app-p03-app-8b32cc  pa-67c4474b9bb6  active  read:data:*  1800s      2026-12-16T14:20:24Z
Total: 1
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — Nothing was listening on port 18080 before the start and the work folder was new and empty. The rebuilt `./bin/broker` started with `AA_MAX_SESSION_TTL=120`, a new database and key (0 audit events), answered health with HTTP 200, and `p03-app` was registered and listed active with `read:data:*` (secret not shown).

## Re-run on 87d2735 — container mode

### container (87d2735): rebuild the image with stack_up.sh, start with a 120 s session limit, register and list the app
```
$ git rev-parse --short HEAD
87d2735
[command exit status: 0]
$ git status --short --untracked-files=no
 M docs/common-tasks.md
 M docs/design-decisions.md
 M docs/troubleshooting.md
[command exit status: 0]
$ p03_mode container
mode: container
[command exit status: 0]
$ env AA_MAX_SESSION_TTL=120 ./scripts/stack_up.sh > "$P03_WORK/stack_up.log" 2>&1
[command exit status: 0]
$ tail -12 "$P03_WORK/stack_up.log"
#19 DONE 0.0s
 Image p03test-broker Built 
 Network p03test_agentwrit-net Creating 
 Volume p03test_broker-data Creating 
 Volume p03test_broker-data Created 
 Network p03test_agentwrit-net Created 
 Container p03test-broker-1 Creating 
 Container p03test-broker-1 Created 
 Container p03test-broker-1 Starting 
 Container p03test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18080/v1/health
[command exit status: 0]
$ docker images p03test-broker --format "{{.Repository}}:{{.Tag}} {{.ID}} created {{.CreatedSince}}"
p03test-broker:latest 593a05a7277e created 1 second ago
[command exit status: 0]
$ p03_wait_health 30
broker healthy (HTTP 200)
[command exit status: 0]
$ docker compose ps -a broker --format "{{.Name}}: {{.State}} ({{.Status}})"
p03test-broker-1: running (Up 1 second (health: starting))
[command exit status: 0]
$ docker compose exec broker printenv AA_MAX_SESSION_TTL
120
[command exit status: 0]
$ curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"
{"status":"ok","version":"2.0.0","uptime":1,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name p03-app --scopes "read:data:*" > "$P03_WORK/app.json"
[command exit status: 0]
$ jq 'del(.client_secret)' "$P03_WORK/app.json"
{
  "app_id": "app-p03-app-982a43",
  "name": "",
  "client_id": "pa-d32d8b9c6869",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p03-app  app-p03-app-982a43  pa-d32d8b9c6869  active  read:data:*  1800s      2026-12-16T14:30:36Z
Total: 1
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — The image was rebuilt from commit 87d2735 by `stack_up.sh` (p03test-broker 593a05a7277e) and started under project `p03test` with a new volume (0 audit events). The only uncommitted changes in the checkout are three files under `docs/` (nothing under `cmd`, `internal` or `go.mod`). The container sees `AA_MAX_SESSION_TTL=120`, health is HTTP 200, and `p03-app` is registered and active with `read:data:*` (secret not shown).

### vps (87d2735): second bare-binary work folder for S9 to S13 (after the container run): new database, start with 120 s, register and list the app
```
$ curl -s -o /dev/null -w "HTTP %{http_code} (000 = nothing listening on 18080 before the start)\n" "$BROKER_URL/v1/health"
HTTP 000 (000 = nothing listening on 18080 before the start)
[command exit status: 7]
$ p03_mode vps
mode: vps
[command exit status: 0]
$ ls -A "$P03_WORK/vps"
[command exit status: 0]
$ p03_broker new 120
broker version: new, AA_MAX_SESSION_TTL: 120 (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ p03_broker_state
bare broker: running
[AA:BROKER:OK] 2026-12-16T14:42:26Z | main | signing key loaded | path=$P03_WORK/vps/signing.key
[AA:store:OK] 2026-12-16T14:42:26Z | sqlite | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T14:42:26Z | main | database initialized | path=$P03_WORK/vps/agentwrit.db
[AA:store:OK] 2026-12-16T14:42:26Z | sqlite | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T14:42:26Z | main | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T14:42:26Z | main | starting broker | addr=127.0.0.1:18080, version=2.0.0
AgentWrit broker v2.0.0 listening on 127.0.0.1:18080
[AA:HTTP:OK] 2026-12-16T14:42:27Z | handler | request completed | method=GET, path=/v1/health, status=200, latency=888.292µs, request_id=2d5887aa35f874f3
[command exit status: 0]
$ curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name p03-app --scopes "read:data:*" > "$P03_WORK/app.json"
[command exit status: 0]
$ jq 'del(.client_secret)' "$P03_WORK/app.json"
{
  "app_id": "app-p03-app-0bbb50",
  "name": "",
  "client_id": "pa-6f10cfbdecae",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p03-app  app-p03-app-0bbb50  pa-6f10cfbdecae  active  read:data:*  1800s      2026-12-16T14:42:27Z
Total: 1
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS, second work folder for S9–S13) — Nothing was listening on 18080, the folder was new and empty, the broker started with 120 s on a new database and key, health HTTP 200, app registered and active.
