# P07-PC2 — Container mode broker is up on a fresh state [PRECONDITION]

**Who:** The developer.

**What:** Start the broker the way most users run it, in Docker, built from this branch, with an empty database.

**Why:** Users run the image. If it will not start, or still serves an old build, every container result below is fiction.

**How to run:** Remove any old container and its data, build and start the stack with `./scripts/stack_up.sh`, tell the helpers this is container mode, and wait for health.

**Expected:** `broker healthy (HTTP 200)`.

## Test Output

### Fresh container stack from this branch
```
$ export DOCKER_CONFIG=<scratch>/dockercfg PATH=<scratch>/dockerbin:$PATH; docker compose down -v 2>&1 | tail -3; ./scripts/stack_up.sh 2>&1 | tail -8; p7_mode container; p7_wait_health
 Volume agentwrit_broker-data  Removing
 Volume agentwrit_broker-data  Removed
 Volume "agentwrit_broker-data"  Creating
 Volume "agentwrit_broker-data"  Created
 Container agentwrit-broker-1  Creating
 Container agentwrit-broker-1  Created
 Container agentwrit-broker-1  Starting
 Container agentwrit-broker-1  Started
Stack is up.
Broker health: curl http://127.0.0.1:8080/v1/health
mode: container
broker healthy (HTTP 200)
[command exit status: 0]
```

### The running image was built just now
```
$ export DOCKER_CONFIG=<scratch>/dockercfg PATH=<scratch>/dockerbin:$PATH; docker inspect --format "image created: {{.Created}}" "$(docker inspect --format "{{.Image}}" agentwrit-broker-1)"; date -u "+now: %Y-%m-%dT%H:%M:%SZ"
image created: 2026-12-16T06:31:05.504646468Z
now: 2026-12-16T06:31:12Z
[command exit status: 0]
```

## Verdict (container)

PASS — old data removed, the image was built seconds before from this branch, and the broker answered health with HTTP 200.
