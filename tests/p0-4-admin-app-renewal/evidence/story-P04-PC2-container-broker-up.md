# P04-PC2 — Container mode broker is up on a fresh state [PRECONDITION]

**Who:** The developer.

**What:** Start the broker the way most users run it, in Docker, built from this branch's code, with an empty database.

**Why:** Users run the image. If it will not start, or still serves an old build, every container result below is fiction.

**How to run:** Remove any old container and its data, source the environment file, build and start the stack with `./scripts/stack_up.sh`, tell the helpers this is container mode, and wait for the health check.

**Expected:** `broker healthy (HTTP 200)`.

## Test Output

### Container mode: fresh stack, build from this branch, health
```
$ docker compose down -v >/dev/null 2>&1; ./scripts/stack_up.sh >/dev/null 2>&1; echo "stack_up exit: $?"; p4_mode container; p4_wait_health
stack_up exit: 1
mode: container
broker did NOT become healthy within 30 seconds (last HTTP 000)
[command exit status: 1]
```

## Verdict (first attempt)

BLOCKED — not a product failure. stack_up.sh could not build the image: Docker could not pull the pinned public builder image golang:1.26.11-alpine because Docker Desktop's credential helper needs the macOS keychain, which is locked in this session ('keychain cannot be accessed because the current session does not allow user interaction'). An anonymous pull with a scratch Docker config failed the same way. The owner has to unlock the keychain; container mode is re-run after that.
