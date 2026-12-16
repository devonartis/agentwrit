# P01-PC4 — Bare-binary mode broker is up on a fresh state [PRECONDITION]

**Persona:** Developer · **Tool:** compiled `./bin/broker`, `curl` · **Mode:** Bare binary

Who: The developer.

What: Start the compiled broker directly on the machine with an empty database, as it would run on a server.

Why: Docker can hide mistakes in paths, users and environment. The bare binary shows whether the code itself is right.

How to run: `docker compose down`; `source tests/p0-1-cancelled-token/env.sh`; `ct_mode vps`; `rm -f "$CT_VPS_DB"`; `ct_vps_start`; `curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health`.

Expected: Health answers HTTP 200. The log (`ct_log_show "listening|started"`) shows the broker listening on 127.0.0.1.

## Test Output

### Bare-binary mode: stop the container broker (keeps its data)
```
$ docker compose down
 Container agentwrit-broker-1 Stopping 
 Container agentwrit-broker-1 Stopped 
 Container agentwrit-broker-1 Removing 
 Container agentwrit-broker-1 Removed 
 Network agentwrit_agentwrit-net Removing 
 Network agentwrit_agentwrit-net Removed 
[command exit status: 0]
```

### Bare-binary mode: tell the helpers which broker
```
$ ct_mode vps
mode: vps
[command exit status: 0]
```

### Bare-binary mode: confirm there is no old database (nothing to remove)
```
$ -e ls -l "$CT_WORK/vps"
total 0
[command exit status: 0]
```

### Bare-binary mode: start the compiled broker
```
$ ct_vps_start
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode: health
```
$ curl -s -w \nHTTP %{http_code}\n http://127.0.0.1:8080/v1/health
{"status":"ok","version":"2.0.0","uptime":8,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
```

### Bare-binary mode: the log shows it listening on 127.0.0.1
```
$ ct_log_show listening|started
AgentWrit broker v2.0.0 listening on 127.0.0.1:8080
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the container broker was stopped (its data kept), there was no old bare-binary database to remove (the folder was empty, so the story's `rm -f` had nothing to do and was not run), the compiled `./bin/broker` started, answers health with HTTP 200 and an audit count of 0, and its log shows it listening on 127.0.0.1:8080.
