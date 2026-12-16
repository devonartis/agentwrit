# P06-PC4 — Bare-binary mode broker is up on a fresh state [PRECONDITION]

**Who:** The developer.

**What:** Stop Docker, then start this branch's compiled broker directly on the machine with an empty database and a new signing key, as it would run on a server.

**Why:** Docker can hide mistakes in paths, users and settings. The bare binary shows whether the code itself is right.

**How to run:** Stop the container stack, tell the helpers this is bare-binary mode, delete the database and signing key from earlier runs, and start the broker.

**Expected:** `broker version: new (mode: vps)` and `broker healthy (HTTP 200)`.

## Test Output

### Bare-binary mode: fresh database and key, start this branch's broker
```
$ docker compose down >/dev/null 2>&1; p6_mode vps; rm -f "$P6_VPS_DB" "$P6_VPS_KEY"; p6_broker new
mode: vps
broker version: new (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the compiled ./bin/broker from this branch started on an empty database with a new signing key and answered health with HTTP 200.
