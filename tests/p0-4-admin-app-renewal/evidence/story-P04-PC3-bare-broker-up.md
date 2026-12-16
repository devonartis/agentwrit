# P04-PC3 — Bare-binary mode broker is up on a fresh state [PRECONDITION]

**Who:** The developer.

**What:** Stop Docker, then start the compiled broker directly on this machine with an empty database, as it would run on a server.

**Why:** Docker can hide mistakes in paths, users and settings. The bare binary shows whether the code itself is right.

**How to run:** Stop the container stack, tell the helpers this is bare-binary mode, delete the bare-binary database file from earlier runs, and start the broker with its shipped settings.

**Expected:** `broker setting: default (mode: vps)` and `broker healthy (HTTP 200)`.

## Test Output

### Bare-binary mode: fresh database, start, health
```
$ docker compose down >/dev/null 2>&1; p4_mode vps; rm -f "$P4_VPS_DB"; p4_broker default
mode: vps
broker setting: default (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the compiled ./bin/broker started on a fresh database with shipped settings and answered health with HTTP 200.
