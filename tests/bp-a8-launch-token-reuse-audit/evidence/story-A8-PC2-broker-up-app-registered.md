# A8-PC2 — Broker up on a fresh state, app registered, no reuse entries yet [PRECONDITION]

**Mode:** both (Container section first, VPS section second)

**Who:** The operator, setting up an app the way they would on day one. The health check is done by the developer with curl.

**What:** Record the containers and volumes that already exist on this computer (they are not touched), start our own broker fresh, check that it answers, register one app whose limit is "read data", list it, and confirm the audit log has no "reused invitation" entry yet.

**Why:** Every later story is an invitation from this app being used and reused. If the app cannot be set up, or the log already holds reuse entries, none of the counts below can be trusted.

**How to run:** Source the environment file. Container mode: list existing containers and volumes, then build the broker image from this branch and start it as its own project `a8test` on port 18080 with a new volume. VPS mode: start `./bin/broker` on 127.0.0.1:18080 with a new empty database. Ask the broker for its health with curl. Register `a8-app` with `awrit` and show the answer with the secret removed. List apps with `awrit`. Count `launch_token_reused` entries with `awrit`.

**Expected:** Health answers HTTP 200. The app is registered (app id and client id shown, secret not shown) and listed as active with `read:data:*`. `launch_token_reused entries: 0`.

## Test Output — Container mode

### Container: existing containers and volumes before the run (recorded, not touched)
```
$ docker ps -a --format '{{.Names}}\t{{.Status}}'
hindsight	Up 4 days
lab01-jupyter	Created
lab01-chatbot	Created
lab01-ollama-setup	Created
lab01-chromadb	Exited (0) 7 weeks ago
lab01-ollama	Exited (0) 7 weeks ago
hindsight-openai-backup	Exited (0) 4 days ago
goofy_elbakyan	Exited (255) 2 months ago
[command exit status: 0]
$ docker volume ls --format '{{.Name}}'
agentwrit-demo_broker-data
awrit-secbump_broker-data
hindsight-data
lab01-foundations_chroma_data
lab01-foundations_ollama_data
[command exit status: 0]
```

### Container: start a fresh broker built from this branch (own project a8test, port 18080, new volume)
```
$ env COMPOSE_PROJECT_NAME=a8test AA_HOST_PORT=18080 ./scripts/stack_up.sh 2>&1 | tail -8
 Volume a8test_broker-data Created 
 Network a8test_agentwrit-net Created 
 Container a8test-broker-1 Creating 
 Container a8test-broker-1 Created 
 Container a8test-broker-1 Starting 
 Container a8test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18080/v1/health
[command exit status: 0]
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; docker compose -p a8test ps --format "{{.Name}}\t{{.Status}}\t{{.Ports}}"
a8test-broker-1	Up 1 second (health: starting)	0.0.0.0:18080->8080/tcp, [::]:18080->8080/tcp
[command exit status: 0]
```

### container: health, register app, list apps, count reuse entries
```
$ curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name a8-app --scopes "read:data:*" > "$A8_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$A8_WORK/app.json"
{
  "app_id": "app-a8-app-314056",
  "name": "",
  "client_id": "aa-c103d0a770bd",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME    APP_ID             CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
a8-app  app-a8-app-314056  aa-c103d0a770bd  active  read:data:*  1800s      2026-12-16T12:55:44Z
Total: 1
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 0
[command exit status: 0]
```

### container verdict

PASS (Container) — The existing containers and volumes were listed and left alone (no a8test entries before the run). A new broker image was built from this checkout (stack_up.sh builds with no cache) and started as its own project a8test on port 18080 with a new volume a8test_broker-data. Health answered HTTP 200 with zero audit events (fresh state). The operator registered a8-app (app id app-a8-app-314056, client id shown, secret removed); the list shows it active with read:data:*. The reuse count is 0. Tester note: the Docker steps ran outside the command sandbox (the image builder writes to the user's Docker folder).

## Test Output — VPS mode

### VPS: stop our test container (project a8test only), clear our own VPS database, start ./bin/broker
```
$ docker compose -p a8test down -v
 Container a8test-broker-1 Stopping 
 Container a8test-broker-1 Stopped 
 Container a8test-broker-1 Removing 
 Container a8test-broker-1 Removed 
 Volume a8test_broker-data Removing 
 Network a8test_agentwrit-net Removing 
 Volume a8test_broker-data Removed 
 Network a8test_agentwrit-net Removed 
[command exit status: 0]
$ rm -f "$A8_VPS_DB" "$A8_VPS_KEY" "$A8_WORK/vps/broker.log"; ls -A "$A8_WORK/vps"
[command exit status: 0]
$ env AA_ADMIN_SECRET=<ADMIN_SECRET> AA_DB_PATH="$A8_VPS_DB" AA_SIGNING_KEY_PATH="$A8_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18080 ./bin/broker > "$A8_WORK/vps/broker.log" 2>&1   # started as a background task
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; head -5 "$A8_WORK/vps/broker.log"
[AA:BROKER:WARN] 2026-12-16T12:58:08Z | main | Running in development mode -- admin secret stored in plaintext
[AA:BROKER:OK] 2026-12-16T12:58:08Z | main | signing key loaded | path=<A8_WORK>/vps/signing.key
[AA:store:OK] 2026-12-16T12:58:08Z | sqlite | database initialized | path=<A8_WORK>/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T12:58:08Z | main | database initialized | path=<A8_WORK>/vps/agentwrit.db
[AA:store:OK] 2026-12-16T12:58:08Z | sqlite | audit events loaded | count=0
[command exit status: 0]
$ ps -o pid=,command= -p "$(cat "$A8_WORK/vps/broker.pid")"
99541 ./bin/broker
[command exit status: 0]
$ docker compose -p a8test ps -a
NAME      IMAGE     COMMAND   SERVICE   CREATED   STATUS    PORTS
[command exit status: 0]
```

### vps: health, register app, list apps, count reuse entries
```
$ curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
{"status":"ok","version":"2.0.0","uptime":1,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name a8-app --scopes "read:data:*" > "$A8_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$A8_WORK/app.json"
{
  "app_id": "app-a8-app-b092d7",
  "name": "",
  "client_id": "aa-c7fbedd15622",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME    APP_ID             CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
a8-app  app-a8-app-b092d7  aa-c7fbedd15622  active  read:data:*  1800s      2026-12-16T12:58:10Z
Total: 1
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 0
[command exit status: 0]
```

### vps verdict

PASS (VPS) — Our own test container, volume and network (project a8test only) were stopped and removed; nothing else was touched, and `docker compose -p a8test ps -a` is empty. `./bin/broker` (built in PC1) started on 127.0.0.1:18080 with a new empty database (log: audit events loaded count=0; process 99541 is ./bin/broker). Health HTTP 200 with zero audit events. The operator registered a8-app (app id app-a8-app-b092d7, secret removed); the list shows it active with read:data:*. The reuse count is 0. Tester note: the broker was started as a background task outside the command sandbox, because a sandboxed command cannot leave a server running.

### Cleanup after both modes: our broker stopped, Docker state compared with before the run
```
$ ps -o pid=,command= -p "$(cat "$A8_WORK/vps/broker.pid")"
[command exit status: 1]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
HTTP 000
[command exit status: 7]
$ docker ps -a --format '{{.Names}}\t{{.Status}}'
hindsight	Up 4 days
lab01-jupyter	Created
lab01-chatbot	Created
lab01-ollama-setup	Created
lab01-chromadb	Exited (0) 7 weeks ago
lab01-ollama	Exited (0) 7 weeks ago
hindsight-openai-backup	Exited (0) 4 days ago
goofy_elbakyan	Exited (255) 2 months ago
[command exit status: 0]
$ docker volume ls --format '{{.Name}}'
agentwrit-demo_broker-data
awrit-secbump_broker-data
hindsight-data
lab01-foundations_chroma_data
lab01-foundations_ollama_data
[command exit status: 0]
$ diff <(docker ps -a --format "{{.Names}}" | sort) "$A8_WORK/docker-ps-before.txt"
[command exit status: 0]
$ diff <(docker volume ls --format "{{.Name}}" | sort) "$A8_WORK/docker-vol-before.txt"
[command exit status: 0]
$ docker compose -p a8test ps -a
NAME      IMAGE     COMMAND   SERVICE   CREATED   STATUS    PORTS
[command exit status: 0]
```

Cleanup record: our VPS broker (the background task) was stopped; its process is gone and nothing answers on port 18080. The container list and volume list are identical to the lists taken before the run (both `diff` commands empty, exit 0), and project a8test has nothing left. One thing remains by design: the image `a8test-broker:latest` that stack_up.sh built for this run (`down -v` does not remove images). It was left in place for the owner to keep or remove (`docker image rm a8test-broker:latest`).

---

# Run on f244dba

The banner at the top of this file applies unchanged. A new fresh broker of our own is started for each mode from the f244dba build: Container mode builds a new image and a new a8test volume; VPS mode uses a new empty database.

## Test Output — Container mode (f244dba)

### Container: existing containers and volumes before this run (recorded, not touched)
```
$ docker ps -a --format '{{.Names}}\t{{.Status}}'
hindsight	Up 4 days
lab01-jupyter	Created
lab01-chatbot	Created
lab01-ollama-setup	Created
lab01-chromadb	Exited (0) 7 weeks ago
lab01-ollama	Exited (0) 7 weeks ago
hindsight-openai-backup	Exited (0) 4 days ago
goofy_elbakyan	Exited (255) 2 months ago
[command exit status: 0]
$ docker volume ls --format '{{.Name}}'
agentwrit-demo_broker-data
awrit-secbump_broker-data
hindsight-data
lab01-foundations_chroma_data
lab01-foundations_ollama_data
[command exit status: 0]
$ docker images --format '{{.Repository}}:{{.Tag}}\t{{.ID}}' --filter 'reference=a8test*'
a8test-broker:latest	1bdd842bb558
[command exit status: 0]
```

### Container: start a fresh broker built from f244dba (own project a8test, port 18080, new volume)
```
$ env COMPOSE_PROJECT_NAME=a8test AA_HOST_PORT=18080 ./scripts/stack_up.sh 2>&1 | tail -8
 Volume a8test_broker-data Created 
 Network a8test_agentwrit-net Created 
 Container a8test-broker-1 Creating 
 Container a8test-broker-1 Created 
 Container a8test-broker-1 Starting 
 Container a8test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18080/v1/health
[command exit status: 0]
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; docker compose -p a8test ps --format "{{.Name}}\t{{.Status}}\t{{.Ports}}"
a8test-broker-1	Up 1 second (health: starting)	0.0.0.0:18080->8080/tcp, [::]:18080->8080/tcp
[command exit status: 0]
```

### container (f244dba): health, register app, list apps, count reuse entries
```
$ curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name a8-app --scopes "read:data:*" > "$A8_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$A8_WORK/app.json"
{
  "app_id": "app-a8-app-7bd65c",
  "name": "",
  "client_id": "aa-9b7deb2efa36",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME    APP_ID             CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
a8-app  app-a8-app-7bd65c  aa-9b7deb2efa36  active  read:data:*  1800s      2026-12-16T13:09:30Z
Total: 1
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 0
[command exit status: 0]
```

### container (f244dba) verdict

PASS (Container, f244dba) — Containers and volumes are the same as before the first run (only the a8test image from that run exists). A new image was built from f244dba (no cache) and started as project a8test on port 18080 with a new volume; health HTTP 200 with zero audit events. The operator registered a8-app (app id app-a8-app-7bd65c, secret removed), listed active with read:data:*; reuse count 0.

## Test Output — VPS mode (f244dba)

### VPS: stop our test container (project a8test only), clear our own VPS database, start ./bin/broker
```
$ docker compose -p a8test down -v
 Container a8test-broker-1 Stopping 
 Container a8test-broker-1 Stopped 
 Container a8test-broker-1 Removing 
 Container a8test-broker-1 Removed 
 Volume a8test_broker-data Removing 
 Network a8test_agentwrit-net Removing 
 Volume a8test_broker-data Removed 
 Network a8test_agentwrit-net Removed 
[command exit status: 0]
$ rm -f "$A8_VPS_DB" "$A8_VPS_KEY" "$A8_WORK/vps/broker.log"; ls -A "$A8_WORK/vps"
broker.pid
[command exit status: 0]
$ env AA_ADMIN_SECRET=<ADMIN_SECRET> AA_DB_PATH="$A8_VPS_DB" AA_SIGNING_KEY_PATH="$A8_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18080 ./bin/broker > "$A8_WORK/vps/broker.log" 2>&1   # started as a background task
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; head -5 "$A8_WORK/vps/broker.log"
[AA:BROKER:WARN] 2026-12-16T13:12:19Z | main | Running in development mode -- admin secret stored in plaintext
[AA:BROKER:OK] 2026-12-16T13:12:19Z | main | signing key loaded | path=<A8_WORK>/vps/signing.key
[AA:store:OK] 2026-12-16T13:12:19Z | sqlite | database initialized | path=<A8_WORK>/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T13:12:19Z | main | database initialized | path=<A8_WORK>/vps/agentwrit.db
[AA:store:OK] 2026-12-16T13:12:19Z | sqlite | audit events loaded | count=0
[command exit status: 0]
$ ps -o pid=,command= -p "$(cat "$A8_WORK/vps/broker.pid")"
10659 ./bin/broker
[command exit status: 0]
$ docker compose -p a8test ps -a
NAME      IMAGE     COMMAND   SERVICE   CREATED   STATUS    PORTS
[command exit status: 0]
```

### vps (f244dba): health, register app, list apps, count reuse entries
```
$ curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
{"status":"ok","version":"2.0.0","uptime":1,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name a8-app --scopes "read:data:*" > "$A8_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$A8_WORK/app.json"
{
  "app_id": "app-a8-app-8da63f",
  "name": "",
  "client_id": "aa-cce6a5d92269",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME    APP_ID             CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
a8-app  app-a8-app-8da63f  aa-cce6a5d92269  active  read:data:*  1800s      2026-12-16T13:12:20Z
Total: 1
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 0
[command exit status: 0]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — Our a8test container, volume and network were removed (project a8test only; `ps -a` empty). `./bin/broker` built from f244dba started on 127.0.0.1:18080 with a new empty database (audit events loaded count=0; process 10659). Health HTTP 200 with zero events. The operator registered a8-app (app id app-a8-app-8da63f, secret removed), listed active with read:data:*; reuse count 0.

### Cleanup after both modes (f244dba run): our broker stopped, Docker state compared with before the run
```
$ ps -o pid=,command= -p "$(cat "$A8_WORK/vps/broker.pid")"
[command exit status: 1]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
HTTP 000
[command exit status: 7]
$ docker ps -a --format '{{.Names}}\t{{.Status}}'
hindsight	Up 4 days
lab01-jupyter	Created
lab01-chatbot	Created
lab01-ollama-setup	Created
lab01-chromadb	Exited (0) 7 weeks ago
lab01-ollama	Exited (0) 7 weeks ago
hindsight-openai-backup	Exited (0) 4 days ago
goofy_elbakyan	Exited (255) 2 months ago
[command exit status: 0]
$ docker volume ls --format '{{.Name}}'
agentwrit-demo_broker-data
awrit-secbump_broker-data
hindsight-data
lab01-foundations_chroma_data
lab01-foundations_ollama_data
[command exit status: 0]
$ diff <(docker ps -a --format "{{.Names}}" | sort) "$A8_WORK/docker-ps-before.txt"
[command exit status: 0]
$ diff <(docker volume ls --format "{{.Name}}" | sort) "$A8_WORK/docker-vol-before.txt"
[command exit status: 0]
$ docker compose -p a8test ps -a
NAME      IMAGE     COMMAND   SERVICE   CREATED   STATUS    PORTS
[command exit status: 0]
$ docker images --format '{{.Repository}}:{{.Tag}}\t{{.ID}}' --filter 'reference=a8test*'
a8test-broker:latest	9c5844b1bce9
[command exit status: 0]
$ docker images --filter dangling=true --format '{{.ID}}\t{{.CreatedSince}}'
b4d3b76f363a	2 months ago
[command exit status: 0]
```

Cleanup record (f244dba run): our VPS broker (background task) was stopped; process gone, port 18080 silent. The container and volume lists are identical to the lists taken before this run (`diff` empty, exit 0); project a8test has nothing left. Images: only `a8test-broker:latest` (9c5844b1bce9, built from f244dba) remains from this test. The first run's image (1bdd842bb558) is no longer listed. The one untagged image left (b4d3b76f363a, 2 months old) is older than this test and is not ours. The a8test image was left for the owner to keep or remove (`docker image rm a8test-broker:latest`).

---

# Run on c897d4f

The banner at the top of this file applies unchanged. A new fresh broker of our own is started for each mode from the c897d4f build: Container mode builds a new image and a new a8test volume; VPS mode uses a new empty database. The health check also reads the broker's public metrics page once, to show the new reuse counter starts at 0.

## Test Output — Container mode (c897d4f)

### Container: existing containers and volumes before this run (recorded, not touched)
```
$ docker ps -a --format '{{.Names}}\t{{.Status}}'
hindsight	Up 4 days
lab01-jupyter	Created
lab01-chatbot	Created
lab01-ollama-setup	Created
lab01-chromadb	Exited (0) 7 weeks ago
lab01-ollama	Exited (0) 7 weeks ago
hindsight-openai-backup	Exited (0) 4 days ago
goofy_elbakyan	Exited (255) 2 months ago
[command exit status: 0]
$ docker volume ls --format '{{.Name}}'
agentwrit-demo_broker-data
awrit-secbump_broker-data
hindsight-data
lab01-foundations_chroma_data
lab01-foundations_ollama_data
[command exit status: 0]
$ docker images --format '{{.Repository}}:{{.Tag}}\t{{.ID}}' --filter 'reference=a8test*'
a8test-broker:latest	9c5844b1bce9
[command exit status: 0]
```

### Container: start a fresh broker built from c897d4f (own project a8test, port 18080, new volume)
```
$ env COMPOSE_PROJECT_NAME=a8test AA_HOST_PORT=18080 ./scripts/stack_up.sh 2>&1 | tail -8
 Volume a8test_broker-data Created 
 Network a8test_agentwrit-net Created 
 Container a8test-broker-1 Creating 
 Container a8test-broker-1 Created 
 Container a8test-broker-1 Starting 
 Container a8test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18080/v1/health
[command exit status: 0]
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; docker compose -p a8test ps --format "{{.Name}}\t{{.Status}}\t{{.Ports}}"
a8test-broker-1	Up 1 second (health: starting)	0.0.0.0:18080->8080/tcp, [::]:18080->8080/tcp
[command exit status: 0]
```

### container (c897d4f): health, metrics counter, register app, list apps, count reuse entries
```
$ curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ curl -s http://127.0.0.1:18080/v1/metrics | grep "launch_token_reuse_attempts"
# HELP agentwrit_launch_token_reuse_attempts_total Refused attempts to use a launch token that was already used
# TYPE agentwrit_launch_token_reuse_attempts_total counter
agentwrit_launch_token_reuse_attempts_total 0
[command exit status: 0]
$ ./bin/awrit --json app register --name a8-app --scopes "read:data:*" > "$A8_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$A8_WORK/app.json"
{
  "app_id": "app-a8-app-bf6538",
  "name": "",
  "client_id": "aa-c8f9fd5b5925",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME    APP_ID             CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
a8-app  app-a8-app-bf6538  aa-c8f9fd5b5925  active  read:data:*  1800s      2026-12-16T13:20:20Z
Total: 1
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 0
[command exit status: 0]
```

### container (c897d4f) verdict

PASS (Container, c897d4f) — Containers and volumes unchanged from before the earlier runs (only the a8test image from the f244dba run existed). A new image was built from c897d4f and started as project a8test on port 18080 with a new volume; health HTTP 200 with zero events; the new reuse counter reads 0. The operator registered a8-app (app-a8-app-bf6538, secret removed), listed active with read:data:*; reuse count 0.

## Test Output — VPS mode (c897d4f)

### VPS: stop our test container (project a8test only), clear our own VPS database, start ./bin/broker
```
$ docker compose -p a8test down -v
 Container a8test-broker-1 Stopping 
 Container a8test-broker-1 Stopped 
 Container a8test-broker-1 Removing 
 Container a8test-broker-1 Removed 
 Volume a8test_broker-data Removing 
 Network a8test_agentwrit-net Removing 
 Volume a8test_broker-data Removed 
 Network a8test_agentwrit-net Removed 
[command exit status: 0]
$ rm -f "$A8_VPS_DB" "$A8_VPS_KEY" "$A8_WORK/vps/broker.log"; ls -A "$A8_WORK/vps"
broker.pid
[command exit status: 0]
$ env AA_ADMIN_SECRET=<ADMIN_SECRET> AA_DB_PATH="$A8_VPS_DB" AA_SIGNING_KEY_PATH="$A8_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18080 ./bin/broker > "$A8_WORK/vps/broker.log" 2>&1   # started as a background task
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; head -5 "$A8_WORK/vps/broker.log"
[AA:BROKER:WARN] 2026-12-16T13:21:58Z | main | Running in development mode -- admin secret stored in plaintext
[AA:BROKER:OK] 2026-12-16T13:21:58Z | main | signing key loaded | path=<A8_WORK>/vps/signing.key
[AA:store:OK] 2026-12-16T13:21:58Z | sqlite | database initialized | path=<A8_WORK>/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T13:21:58Z | main | database initialized | path=<A8_WORK>/vps/agentwrit.db
[AA:store:OK] 2026-12-16T13:21:58Z | sqlite | audit events loaded | count=0
[command exit status: 0]
$ ps -o pid=,command= -p "$(cat "$A8_WORK/vps/broker.pid")"
17123 ./bin/broker
[command exit status: 0]
$ docker compose -p a8test ps -a
NAME      IMAGE     COMMAND   SERVICE   CREATED   STATUS    PORTS
[command exit status: 0]
```

### vps (c897d4f): health, metrics counter, register app, list apps, count reuse entries
```
$ curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
{"status":"ok","version":"2.0.0","uptime":1,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ curl -s http://127.0.0.1:18080/v1/metrics | grep "launch_token_reuse_attempts"
# HELP agentwrit_launch_token_reuse_attempts_total Refused attempts to use a launch token that was already used
# TYPE agentwrit_launch_token_reuse_attempts_total counter
agentwrit_launch_token_reuse_attempts_total 0
[command exit status: 0]
$ ./bin/awrit --json app register --name a8-app --scopes "read:data:*" > "$A8_WORK/app.json"
[command exit status: 0]
$ jq "del(.client_secret)" "$A8_WORK/app.json"
{
  "app_id": "app-a8-app-9050a4",
  "name": "",
  "client_id": "aa-fbe7276f5efe",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME    APP_ID             CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
a8-app  app-a8-app-9050a4  aa-fbe7276f5efe  active  read:data:*  1800s      2026-12-16T13:22:00Z
Total: 1
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 0
[command exit status: 0]
```

### vps (c897d4f) verdict

PASS (VPS, c897d4f) — Our a8test project was removed (only that project). `./bin/broker` built from c897d4f started on 127.0.0.1:18080 with a new empty database (count=0; process 17123). Health HTTP 200, zero events; reuse counter 0. The operator registered a8-app (app-a8-app-9050a4, secret removed), listed active; reuse count 0.

### Cleanup after both modes (c897d4f run): our broker stopped, Docker state compared with before the run
```
$ ps -o pid=,command= -p "$(cat "$A8_WORK/vps/broker.pid")"
[command exit status: 1]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" http://127.0.0.1:18080/v1/health
HTTP 000
[command exit status: 7]
$ docker ps -a --format '{{.Names}}\t{{.Status}}'
hindsight	Up 4 days
lab01-jupyter	Created
lab01-chatbot	Created
lab01-ollama-setup	Created
lab01-chromadb	Exited (0) 7 weeks ago
lab01-ollama	Exited (0) 7 weeks ago
hindsight-openai-backup	Exited (0) 4 days ago
goofy_elbakyan	Exited (255) 2 months ago
[command exit status: 0]
$ docker volume ls --format '{{.Name}}'
agentwrit-demo_broker-data
awrit-secbump_broker-data
hindsight-data
lab01-foundations_chroma_data
lab01-foundations_ollama_data
[command exit status: 0]
$ diff <(docker ps -a --format "{{.Names}}" | sort) "$A8_WORK/docker-ps-before.txt"
[command exit status: 0]
$ diff <(docker volume ls --format "{{.Name}}" | sort) "$A8_WORK/docker-vol-before.txt"
[command exit status: 0]
$ docker compose -p a8test ps -a
NAME      IMAGE     COMMAND   SERVICE   CREATED   STATUS    PORTS
[command exit status: 0]
$ docker images --format '{{.Repository}}:{{.Tag}}\t{{.ID}}' --filter 'reference=a8test*'
a8test-broker:latest	12df392b7792
[command exit status: 0]
$ docker images --filter dangling=true --format '{{.ID}}\t{{.CreatedSince}}'
b4d3b76f363a	2 months ago
[command exit status: 0]
```

Cleanup record (c897d4f run): our VPS broker (background task) was stopped; process gone, port 18080 silent. Containers and volumes are identical to the before-run lists (`diff` empty, exit 0); project a8test has nothing left. Only `a8test-broker:latest` (12df392b7792, built from c897d4f) remains from this test; earlier runs' images are no longer listed; the 2-month-old untagged image is not ours. Left for the owner (`docker image rm a8test-broker:latest`).
