# RL-PC2 — Container mode broker is up on a fresh state [PRECONDITION]

**Mode:** Container

**Who:** The developer.

**What:** Start the broker the way most users run it, in Docker, built from this branch's code, with an empty database.

**Why:** Users run the image. If it will not start, or still serves an old build, every container result below is fiction.

**How to run:** Check Docker is installed, remove any old stack and its data, build and start the stack with `./scripts/stack_up.sh` (it builds the image from this checkout), then ask the broker for its health.

**Expected:** Health answers HTTP 200 with a healthy status. The version in the answer is recorded.

## Test Output

### Docker present; remove old stack and its data
```
$ docker --version; docker compose version; docker compose down -v 2>&1
Docker version 29.10.1, build c48360f
Docker Compose version v2.38.2-desktop.1
 Volume agentwrit_broker-data  Removing
 Volume agentwrit_broker-data  Removed
[command exit status: 0]
```

### Build the image from this branch and start it
```
$ ./scripts/stack_up.sh 2>&1 | tail -12
#18 DONE 0.0s
 broker  Built
 Network agentwrit_agentwrit-net  Creating
 Network agentwrit_agentwrit-net  Created
 Volume "agentwrit_broker-data"  Creating
 Volume "agentwrit_broker-data"  Created
 Container agentwrit-broker-1  Creating
 Container agentwrit-broker-1  Created
 Container agentwrit-broker-1  Starting
 Container agentwrit-broker-1  Started
Stack is up.
Broker health: curl http://127.0.0.1:8080/v1/health
[command exit status: 0]
```

### Health, and when the running image was built
```
$ sleep 3; curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health; docker inspect --format "image created: {{.Created}}" "$(docker inspect --format "{{.Image}}" agentwrit-broker-1)"; date -u "+now: %Y-%m-%dT%H:%M:%SZ"
{"status":"ok","version":"2.0.0","uptime":6,"db_connected":true,"audit_events_count":0}

HTTP 200
image created: 2026-12-16T11:23:30.636267679Z
now: 2026-12-16T11:23:38Z
[command exit status: 0]
```

## Verdict (container)

PASS — old data volume removed, image built from this checkout seconds before (11:23:30Z, checked at 11:23:38Z), broker answers health HTTP 200 `status: ok`, version `2.0.0`, database connected, 0 audit events (fresh state).
