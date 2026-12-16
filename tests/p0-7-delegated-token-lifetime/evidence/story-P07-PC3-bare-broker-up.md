# P07-PC3 — Bare-binary mode broker is up on a fresh state [PRECONDITION]

**Who:** The developer.

**What:** Stop Docker, then start this branch's compiled broker directly on the machine with an empty database and a new signing key, as it would run on a server.

**Why:** Docker can hide mistakes in paths, users and settings. The bare binary shows whether the code itself is right.

**How to run:** Stop the container stack, tell the helpers this is bare-binary mode, delete the database and key from earlier runs, start the broker.

**Expected:** `broker healthy (HTTP 200)`.

## Test Output

### Bare binary: stop the container, fresh database and key, start ./bin/broker
```
$ export DOCKER_CONFIG=<scratch>/dockercfg PATH=<scratch>/dockerbin:$PATH; docker compose down 2>&1 | tail -2; p7_mode vps; rm -f "$P7_VPS_DB" "$P7_VPS_KEY"; p7_vps_start; ./bin/broker --version 2>/dev/null || true
 Network agentwrit_agentwrit-net  Removing
 Network agentwrit_agentwrit-net  Removed
mode: vps
broker healthy (HTTP 200)
[AA:BROKER:WARN] 2026-12-16T06:35:00Z | main | Running in development mode -- admin secret stored in plaintext
[AA:BROKER:OK] 2026-12-16T06:35:00Z | main | signing key loaded | path=./signing.key
[AA:store:OK] 2026-12-16T06:35:00Z | sqlite | database initialized | path=./data.db
[AA:BROKER:OK] 2026-12-16T06:35:00Z | main | database initialized | path=./data.db
[AA:store:OK] 2026-12-16T06:35:00Z | sqlite | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T06:35:00Z | main | audit events loaded | count=0
[AA:BROKER:OK] 2026-12-16T06:35:00Z | main | starting broker | addr=127.0.0.1:8080, version=2.0.0
AgentWrit broker v2.0.0 listening on 127.0.0.1:8080
[command exit status: 0]
```

## Verdict (bare binary)

PASS — the container was stopped, the database and key were removed, and ./bin/broker from this branch answered health with HTTP 200. Test mistake noted: the last command (./bin/broker --version) is not a version flag; it tried to start a second broker, which could not get the port and exited (its log lines are the ones above after the health line). It had created a key and database file in the repo folder; both were removed. The broker under test is the one the helper started (pid checked).
