# AN1-PC2 — Broker up on a fresh state, three apps registered [PRECONDITION]

Who: The operator, setting up apps as on day one. The health check is a developer's curl.

What: Start a brand new broker (empty database, new signing key, new admin secret), check it answers, and register three apps that may all hand out "read data": one whose tokens last 60 seconds, one with the normal lifetime, one whose tokens last two hours. Then list them.

Why: Every later story is one of these apps inviting agents. If the three lifetimes are not what the operator set, nothing that follows can be trusted.

How to run: From the repository folder, source the environment file, start the broker for the mode, then run the commands below.

Expected: Health HTTP 200. Three apps registered with token lifetimes 60, 1800 and 7200 seconds, all "read:data:*", all active. No secret shown.

## Container mode

```
$ docker compose down -v
```

```
$ ./scripts/stack_up.sh > "$AN1_WORK/stack_up.log" 2>&1; echo "stack_up exit $?"; tail -n 8 "$AN1_WORK/stack_up.log"
stack_up exit 0
 Volume an1test_broker-data Created 
 Network an1test_agentwrit-net Created 
 Container an1test-broker-1 Creating 
 Container an1test-broker-1 Created 
 Container an1test-broker-1 Starting 
 Container an1test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18080/v1/health
```

```
$ docker compose ps --format "table {{.Name}}\t{{.Service}}\t{{.Status}}\t{{.Ports}}"
NAME               SERVICE   STATUS                           PORTS
an1test-broker-1   broker    Up 1 second (health: starting)   0.0.0.0:18080->8080/tcp, [::]:18080->8080/tcp
```

```
$ docker compose exec -T broker sh -c 'echo "AA_MAX_SESSION_TTL=[$AA_MAX_SESSION_TTL]"'
AA_MAX_SESSION_TTL=[]
```

```
$ curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"
{"status":"ok","version":"2.0.0","uptime":1,"db_connected":true,"audit_events_count":0}

HTTP 200
```

```
$ ./bin/awrit --json app register --name an1-short --scopes "read:data:*" --token-ttl 60 > "$AN1_WORK/apps/an1-short.json"; echo "exit $?"
exit 0
```

```
$ ./bin/awrit --json app register --name an1-std --scopes "read:data:*" > "$AN1_WORK/apps/an1-std.json"; echo "exit $?"
exit 0
```

```
$ ./bin/awrit --json app register --name an1-long --scopes "read:data:*" --token-ttl 7200 > "$AN1_WORK/apps/an1-long.json"; echo "exit $?"
exit 0
```

```
$ jq -c 'del(.client_secret)' "$AN1_WORK/apps/an1-short.json" "$AN1_WORK/apps/an1-std.json" "$AN1_WORK/apps/an1-long.json"
{"app_id":"app-an1-short-1be368","name":"","client_id":"as-df9281f85572","scopes":["read:data:*"],"token_ttl":60,"status":""}
{"app_id":"app-an1-std-4c6620","name":"","client_id":"as-1ffb06bb927d","scopes":["read:data:*"],"token_ttl":1800,"status":""}
{"app_id":"app-an1-long-580dc8","name":"","client_id":"al-1d49086a26e8","scopes":["read:data:*"],"token_ttl":7200,"status":""}
```

```
$ ./bin/awrit app list
NAME       APP_ID                CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
an1-long   app-an1-long-580dc8   al-1d49086a26e8  active  read:data:*  7200s      2026-12-16T16:40:53Z
an1-std    app-an1-std-4c6620    as-1ffb06bb927d  active  read:data:*  1800s      2026-12-16T16:40:53Z
an1-short  app-an1-short-1be368  as-df9281f85572  active  read:data:*  60s        2026-12-16T16:40:53Z
Total: 3
```

Before the run, `docker ps -a` and `docker volume ls` showed no container, volume or network of project an1test; the image and volume above were created by this run.

### Verdict

PASS - A fresh broker (0 audit events) answered health with HTTP 200, and the three apps are registered and active with lifetimes 60, 1800 and 7200 seconds, all read:data:*. No secret is shown. (The registration answer leaves name and status empty; the list shows both.)

## Bare binary (VPS) mode

```
$ docker compose down
 Container an1test-broker-1 Stopping 
 Container an1test-broker-1 Stopped 
 Container an1test-broker-1 Removing 
 Container an1test-broker-1 Removed 
 Network an1test_agentwrit-net Removing 
 Network an1test_agentwrit-net Removed 
```

```
$ ls "$AN1_WORK/vps"
```

```
$ an1_vps_start
broker healthy (HTTP 200)
```

```
$ curl -s -w "\nHTTP %{http_code}\n" "$BROKER_URL/v1/health"
{"status":"ok","version":"2.0.0","uptime":0,"db_connected":true,"audit_events_count":0}

HTTP 200
```

```
$ ./bin/awrit --json app register --name an1-short --scopes "read:data:*" --token-ttl 60 > "$AN1_WORK/apps/an1-short.json"; echo "exit $?"
exit 0
```

```
$ ./bin/awrit --json app register --name an1-std --scopes "read:data:*" > "$AN1_WORK/apps/an1-std.json"; echo "exit $?"
exit 0
```

```
$ ./bin/awrit --json app register --name an1-long --scopes "read:data:*" --token-ttl 7200 > "$AN1_WORK/apps/an1-long.json"; echo "exit $?"
exit 0
```

```
$ jq -c 'del(.client_secret)' "$AN1_WORK/apps/an1-short.json" "$AN1_WORK/apps/an1-std.json" "$AN1_WORK/apps/an1-long.json"
{"app_id":"app-an1-short-73e477","name":"","client_id":"as-26726631606e","scopes":["read:data:*"],"token_ttl":60,"status":""}
{"app_id":"app-an1-std-6f6c4d","name":"","client_id":"as-ea6fd22957f9","scopes":["read:data:*"],"token_ttl":1800,"status":""}
{"app_id":"app-an1-long-ba4c09","name":"","client_id":"al-3d80088e4496","scopes":["read:data:*"],"token_ttl":7200,"status":""}
```

```
$ ./bin/awrit app list
NAME       APP_ID                CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
an1-long   app-an1-long-ba4c09   al-3d80088e4496  active  read:data:*  7200s      2026-12-16T16:42:43Z
an1-std    app-an1-std-6f6c4d    as-ea6fd22957f9  active  read:data:*  1800s      2026-12-16T16:42:43Z
an1-short  app-an1-short-73e477  as-26726631606e  active  read:data:*  60s        2026-12-16T16:42:42Z
Total: 3
```

### Verdict

PASS - The container was stopped and a bare broker started on 127.0.0.1:18080 with an empty database, new key and new secret (0 audit events); health HTTP 200; the three apps registered and active with 60, 1800 and 7200 seconds. No secret shown.
