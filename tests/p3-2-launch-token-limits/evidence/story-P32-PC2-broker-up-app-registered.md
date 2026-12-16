# P32-PC2 — Broker up on a fresh state, app registered [PRECONDITION]

**Mode:** both (Container section first, VPS section second)

**Who:** The operator, setting up an app the way they would on day one. The health check is done by the developer with curl.

**What:** Start the broker fresh (an empty database), check that it answers, register one app whose limit is "read data", and list it.

**Why:** Every later story is the app asking for invitations. If the app cannot be set up, nothing below can be trusted.

**How to run:** Source the environment file. Start a fresh broker (Container: build the image from this branch and start it; VPS: start `./bin/broker` with a new empty database). Ask the broker for its health with curl. Register `p32-app` with `awrit` and show the answer with the secret removed. List apps with `awrit`.

**Expected:** Health answers HTTP 200. The app is registered (app id and client id shown, secret not shown) and listed as active with `read:data:*`.

**Isolation note (tester):** The story text says `docker compose down -v` and port 8080. The owner's standing rule for this run is to never stop, reuse or wipe an existing container or volume, and to use a fresh broker of our own. So the test broker runs as its own compose project `p32test` on host port 18080 (`COMPOSE_PROJECT_NAME=p32test AA_HOST_PORT=18080`), with its own new volume, and all helpers point at `http://127.0.0.1:18080`. `docker compose down -v` was run only against `p32test`. What the story checks is unchanged.

## Test Output — Container mode

### Container: existing containers and volumes before the run (recorded, not touched)
```
$ docker ps -a --format '{{.Names}}\t{{.Status}}'
p32test-broker-1	Up 34 seconds (healthy)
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
p32test_broker-data
[command exit status: 0]
```

### Container: start a fresh broker from this branch
```
$ docker compose -p p32test down -v
 Container p32test-broker-1 Stopping 
 Container p32test-broker-1 Stopped 
 Container p32test-broker-1 Removing 
 Container p32test-broker-1 Removed 
 Volume p32test_broker-data Removing 
 Network p32test_agentwrit-net Removing 
 Volume p32test_broker-data Removed 
 Network p32test_agentwrit-net Removed 
[command exit status: 0]
$ ./scripts/stack_up.sh 2>&1 | tail -8
 Volume p32test_broker-data Created 
 Network p32test_agentwrit-net Created 
 Container p32test-broker-1 Creating 
 Container p32test-broker-1 Created 
 Container p32test-broker-1 Starting 
 Container p32test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18080/v1/health
[command exit status: 0]
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; docker compose -p p32test ps --format '{{.Name}}\t{{.Status}}\t{{.Ports}}'
p32test-broker-1	Up 1 second (health: starting)	0.0.0.0:18080->8080/tcp, [::]:18080->8080/tcp
[command exit status: 0]
```

### container: health, register app, list apps
```
$ curl -s -w "\nHTTP %{http_code}\n" $BROKER_URL/v1/health
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name p32-app --scopes "read:data:*" > "$P32_WORK/app.json"
[command exit status: 0]
$ jq 'del(.client_secret)' "$P32_WORK/app.json"
{
  "app_id": "app-p32-app-0c2b8e",
  "name": "",
  "client_id": "pa-ce7cec19e60d",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p32-app  app-p32-app-0c2b8e  pa-ce7cec19e60d  active  read:data:*  1800s      2026-12-16T12:34:42Z
Total: 1
[command exit status: 0]
```

### container verdict

PASS (Container) — A new broker image was built from this checkout (stack_up.sh builds with no cache) and started as its own project p32test on port 18080 with a new empty volume; health answered HTTP 200 with zero audit events (fresh state). The operator registered p32-app (app id app-p32-app-0c2b8e, client id shown, secret removed) and the list shows it active with read:data:*. Tester notes: (1) the first attempt failed because the sandbox stopped Docker's builder writing its own activity file; the Docker steps were run outside the sandbox. (2) The second attempt kept its work files in a different temporary folder from later commands (outside the sandbox the temp folder differs), so the app credentials were not found by S1; the work folder was pinned and this story was re-run from scratch. The p32test-broker-1 container and p32test_broker-data volume listed above as 'before the run' are the test's own from that earlier attempt; they were removed by 'down -v' and recreated. No other container or volume was touched.


## Test Output — VPS mode

### VPS: stop the test container, start ./bin/broker with a new empty database
```
$ docker compose -p p32test down -v
time="2026-12-16T07:37:30-05:00" level=warning msg="Warning: No resource found to remove for project \"p32test\"."
[command exit status: 0]
$ rm -f "$P32_VPS_DB" "$P32_VPS_KEY"; ls -A "$P32_WORK/vps"
broker.log
broker.pid
[command exit status: 0]
$ env AA_ADMIN_SECRET=<ADMIN_SECRET> AA_DB_PATH="$P32_VPS_DB" AA_SIGNING_KEY_PATH="$P32_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18080 ./bin/broker > "$P32_WORK/vps/broker.log" 2>&1   # started as a background task
$ for i in $(seq 1 30); do curl -s -o /dev/null http://127.0.0.1:18080/v1/health && break; sleep 1; done; ps -o pid=,command= -p $(cat "$P32_WORK/vps/broker.pid") | sed 's/AA_ADMIN_SECRET=[^ ]*/AA_ADMIN_SECRET=<ADMIN_SECRET>/'; head -5 "$P32_WORK/vps/broker.log"
<TESTER_LIB>: line 23: /bin/ps: Operation not permitted
[AA:BROKER:WARN] 2026-12-16T12:37:31Z | main | Running in development mode -- admin secret stored in plaintext
[AA:BROKER:OK] 2026-12-16T12:37:31Z | main | signing key loaded | path=<P32_WORK>/vps/signing.key
[AA:store:OK] 2026-12-16T12:37:31Z | sqlite | database initialized | path=<P32_WORK>/vps/agentwrit.db
[AA:BROKER:OK] 2026-12-16T12:37:31Z | main | database initialized | path=<P32_WORK>/vps/agentwrit.db
[AA:store:OK] 2026-12-16T12:37:31Z | sqlite | audit events loaded | count=0
[command exit status: 0]
$ docker compose -p p32test ps -a
NAME      IMAGE     COMMAND   SERVICE   CREATED   STATUS    PORTS
[command exit status: 0]
```

### vps: health, register app, list apps
```
$ curl -s -w "\nHTTP %{http_code}\n" $BROKER_URL/v1/health
{"status":"ok","version":"2.0.0","uptime":1,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
$ ./bin/awrit --json app register --name p32-app --scopes "read:data:*" > "$P32_WORK/app.json"
[command exit status: 0]
$ jq 'del(.client_secret)' "$P32_WORK/app.json"
{
  "app_id": "app-p32-app-24de47",
  "name": "",
  "client_id": "pa-0bde31d72a46",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p32-app  app-p32-app-24de47  pa-0bde31d72a46  active  read:data:*  1800s      2026-12-16T12:37:33Z
Total: 1
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The test container was already gone (an earlier VPS attempt had stopped it with the same 'down -v' on p32test; that attempt's broker could not stay running from a sandboxed command and its section was replaced by this one). ./bin/broker started on 127.0.0.1:18080 with a new empty database (log: audit events loaded count=0), health HTTP 200 with zero audit events. The operator registered p32-app (app id app-p32-app-24de47, secret removed) and the list shows it active with read:data:*. The 'ps' line is the sandbox refusing to list processes, not a broker problem.
