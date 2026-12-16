# RL-PC3 — VPS mode broker is up on a fresh state [PRECONDITION]

**Mode:** VPS

**Who:** The developer.

**What:** Stop the Docker broker, then start the compiled broker (`./bin/broker`, built in RL-PC1) directly on the machine with an empty database, as it would run on a server.

**Why:** Docker can hide mistakes (paths, users, environment). The bare program shows whether the code itself is right.

**How to run:** Stop the container stack. Remove the bare broker's old database file. Start `./bin/broker` in the background with the admin secret, a database path and a signing-key path in the test work folder, bound to 127.0.0.1, its output going to a log file. Ask for health, and read the log.

**Expected:** Health answers HTTP 200. The log shows the broker listening on 127.0.0.1 and no `SEED_` lines.

## Test Output

### Stop the container stack (and its data); nothing left on port 8080
```
$ docker compose down -v 2>&1 | tail -3; docker ps --filter name=agentwrit --format "{{.Names}}"; lsof -nP -iTCP:8080 -sTCP:LISTEN | wc -l
 Network agentwrit_agentwrit-net  Removing
 Volume agentwrit_broker-data  Removed
 Network agentwrit_agentwrit-net  Removed
       0
[command exit status: 0]
```

### Start the compiled broker on a fresh database
```
$ rm -f "$RL_VPS_DB" "$RL_VPS_DB-wal" "$RL_VPS_DB-shm"; ls "$RL_WORK/vps"; env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$RL_VPS_DB" AA_SIGNING_KEY_PATH="$RL_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 nohup ./bin/broker > "$RL_WORK/vps/broker.log" 2>&1 & echo $! > "$RL_WORK/vps/broker.pid"; sleep 3; echo "broker process started: $(ps -p "$(cat "$RL_WORK/vps/broker.pid")" -o comm= )"
broker process started: ./bin/broker
[command exit status: 0]
```

### Health (in a new shell, so the broker outlived the shell that started it), listening address, seed lines
```
$ curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health; grep "listening on" "$RL_WORK/vps/broker.log"; echo "SEED_ lines: $(grep -c "^SEED_" "$RL_WORK/vps/broker.log")"; lsof -nP -iTCP:8080 -sTCP:LISTEN | awk "NR>1{print \$1, \$9}"
{"status":"ok","version":"2.0.0","uptime":6,"db_connected":true,"audit_events_count":0}

HTTP 200
AgentWrit broker v2.0.0 listening on 127.0.0.1:8080
SEED_ lines: 0
broker 127.0.0.1:8080
[command exit status: 0]
```

## Verdict (VPS)

PASS — the container stack was stopped and nothing listened on 8080; the compiled `./bin/broker` started on a fresh database, answered health HTTP 200 (`ok`, 2.0.0, 0 audit events), logs "listening on 127.0.0.1:8080", and has no `SEED_` lines.
