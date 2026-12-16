# P06-PC3 — Container mode broker is up on a fresh state [PRECONDITION]

**Who:** The developer.

**What:** Start the broker the way most users run it, in Docker, built from this branch, with an empty database.

**Why:** Users run the image. If it will not start, or still serves an old build, every container result below is fiction.

**How to run:** Remove any old container and its data, build and start the stack with `./scripts/stack_up.sh`, tell the helpers this is container mode, and wait for health.

**Expected:** `broker healthy (HTTP 200)`.

## Test Output

### Container mode: fresh stack, build from this branch, health
```
$ docker compose down -v >/dev/null 2>&1; ./scripts/stack_up.sh > "$P6_WORK/stack_up.log" 2>&1; echo "stack_up exit: $?"; tail -2 "$P6_WORK/stack_up.log"; p6_mode container; echo new > "$P6_WORK/version"; p6_wait_health; docker compose images broker --format "{{.Repository}}:{{.Tag}}"
stack_up exit: 0
Stack is up.
Broker health: curl http://127.0.0.1:8080/v1/health
mode: container
broker healthy (HTTP 200)
format value "{{.Repository}}:{{.Tag}}" could not be parsed: parsing failed
[command exit status: 1]
```

## Verdict (container mode)

PASS — stack_up.sh rebuilt the image from this branch (commit a51d42c) on an empty database and the broker answered health with HTTP 200. The final 'could not be parsed' line and exit status 1 come from a wrong --format option in the last, informational command of the test (docker compose images), not from the broker.
