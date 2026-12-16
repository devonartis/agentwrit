# RL-S13 — The developer seed no longer prints a launch token [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** A developer starting a throwaway broker for local work with the seed switch on (`AA_SEED_TOKENS=true`).

**What:** With the seed switch on, the broker used to print, at start-up, an all-powerful agent invitation (every permission, belonging to no app) next to a ready-made operator token. Now it should print only the operator token. The developer starts the broker with seeding on, counts the two kinds of line in its log (never printing their values), checks the operator token still works, and checks it cannot reach the removed address.

**Why:** An all-powerful invitation printed on every developer start is the removed address by another name. If it comes back, developers keep an unlimited, app-less way to make agents, and some will copy it into scripts.

**How to run:** Restart the broker with seeding on and save its log to a private file. Count lines starting `SEED_LAUNCH_TOKEN=` and `SEED_ADMIN_TOKEN=`. Save the operator token from the log to a private file and use it to list apps, then to call the removed address. Restart without the seed switch afterwards.

**Expected:** Zero launch-token lines, one operator-token line. Listing apps with the seed operator token answers HTTP 200. The removed address answers HTTP 404.

## Test Output — Container mode

### Container: step 1, restart with seeding on and save the log
```
$ docker compose down 2>&1 | tail -1; env AA_SEED_TOKENS=true AA_ADMIN_SECRET="$AA_ADMIN_SECRET" ./scripts/stack_up.sh 2>&1 | tail -2; sleep 4; docker compose logs --no-log-prefix broker > "$RL_WORK/seed.log"; echo "log lines saved: $(wc -l < "$RL_WORK/seed.log")"
 Network agentwrit_agentwrit-net  Removed
Stack is up.
Broker health: curl http://127.0.0.1:8080/v1/health
log lines saved:       13
[command exit status: 0]
```

### Container: steps 2-4, count the seed lines (values never shown), use the seed operator token
```
$ grep -c "^SEED_LAUNCH_TOKEN=" "$RL_WORK/seed.log"; grep -c "^SEED_ADMIN_TOKEN=" "$RL_WORK/seed.log"; grep -i "seed" "$RL_WORK/seed.log" | sed -E "s/=.*/=<value not shown>/"; sed -n "s/^SEED_ADMIN_TOKEN=//p" "$RL_WORK/seed.log" > "$RL_WORK/seed-admin.token"; rl_call GET /v1/admin/apps "$RL_WORK/seed-admin.token"; rl_call POST /v1/admin/launch-tokens "$RL_WORK/seed-admin.token" '{"agent_name":"rl-seed","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'
0
1
SEED_ADMIN_TOKEN=<value not shown>
GET /v1/admin/apps -> HTTP 200
{
  "apps": [
    {
      "app_id": "app-l2b-test-app-1797420765-78a137",
      "name": "l2b-test-app-1797420765",
      "client_id": "lta-ce430bccb683",
      "scopes": [
        "read:data:*"
      ],
      "token_ttl": 1800,
      "status": "active",
      "created_at": "2026-12-16T11:32:45Z",
      "updated_at": "2026-12-16T11:32:45Z"
    },
    {
      "app_id": "app-smoke-l25-app-1797420759-dfd902",
      "name": "smoke-l25-app-1797420759",
      "client_id": "sla-7249dab46967",
      "scopes": [
        "read:data:*"
      ],
      "token_ttl": 1800,
      "status": "active",
      "created_at": "2026-12-16T11:32:40Z",
      "updated_at": "2026-12-16T11:32:40Z"
    }
  ],
  "total": 2
}

POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

[command exit status: 0]
```

### Container: restart without the seed switch; no seed lines
```
$ docker compose down 2>&1 | tail -1; ./scripts/stack_up.sh 2>&1 | tail -2; sleep 4; docker compose logs --no-log-prefix broker | grep -c "^SEED_"; curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health
 Network agentwrit_agentwrit-net  Removed
Stack is up.
Broker health: curl http://127.0.0.1:8080/v1/health
0
{"status":"ok","version":"2.0.0","uptime":3,"db_connected":true,"audit_events_count":21}

HTTP 200
[command exit status: 0]
```

## Verdict (container)

PASS — with seeding on, the log has 0 `SEED_LAUNCH_TOKEN=` lines and 1 `SEED_ADMIN_TOKEN=` line (the only seed line). The seed operator token lists apps (HTTP 200) and gets HTTP 404 at the removed address. Restarted without the seed switch: 0 seed lines, health 200.

## Test Output — VPS mode

### VPS: step 1, stop the bare broker, remove its database, start it with seeding on
```
$ kill "$(cat "$RL_WORK/vps/broker.pid")"; sleep 2; rm -f "$RL_VPS_DB" "$RL_VPS_DB-wal" "$RL_VPS_DB-shm"; env AA_SEED_TOKENS=true AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$RL_VPS_DB" AA_SIGNING_KEY_PATH="$RL_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 nohup ./bin/broker > "$RL_WORK/vps/broker.log" 2>&1 & echo $! > "$RL_WORK/vps/broker.pid"; sleep 3; curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health
{"status":"ok","version":"2.0.0","uptime":2,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
```

### VPS: steps 2-4, count the seed lines (values never shown), use the seed operator token
```
$ grep -c "^SEED_LAUNCH_TOKEN=" "$RL_WORK/vps/broker.log"; grep -c "^SEED_ADMIN_TOKEN=" "$RL_WORK/vps/broker.log"; grep -i "seed" "$RL_WORK/vps/broker.log" | sed -E "s/=.*/=<value not shown>/"; sed -n "s/^SEED_ADMIN_TOKEN=//p" "$RL_WORK/vps/broker.log" > "$RL_WORK/seed-admin.token"; rl_call GET /v1/admin/apps "$RL_WORK/seed-admin.token"; rl_call POST /v1/admin/launch-tokens "$RL_WORK/seed-admin.token" '{"agent_name":"rl-seed","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}'
0
1
SEED_ADMIN_TOKEN=<value not shown>
GET /v1/admin/apps -> HTTP 200
{
  "apps": [],
  "total": 0
}

POST /v1/admin/launch-tokens -> HTTP 404
404
404 page not found

[command exit status: 0]
```

### VPS: restart without the seed switch; no seed lines
```
$ kill "$(cat "$RL_WORK/vps/broker.pid")"; sleep 2; env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$RL_VPS_DB" AA_SIGNING_KEY_PATH="$RL_VPS_KEY" AA_BIND_ADDRESS=127.0.0.1 nohup ./bin/broker > "$RL_WORK/vps/broker.log" 2>&1 & echo $! > "$RL_WORK/vps/broker.pid"; sleep 3; grep -c "^SEED_" "$RL_WORK/vps/broker.log"; curl -s -w "\nHTTP %{http_code}\n" http://127.0.0.1:8080/v1/health
0
{"status":"ok","version":"2.0.0","uptime":2,"db_connected":true,"audit_events_count":0}

HTTP 200
[command exit status: 0]
```

## Verdict (VPS)

PASS — with seeding on, the bare broker's log has 0 `SEED_LAUNCH_TOKEN=` lines and 1 `SEED_ADMIN_TOKEN=` line; the seed operator token lists apps (HTTP 200) and gets HTTP 404 at the removed address. Restarted without the seed switch: 0 seed lines, health 200.
