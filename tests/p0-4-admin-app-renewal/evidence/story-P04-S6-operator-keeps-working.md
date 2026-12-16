# P04-S6 — The operator keeps working across token lifetimes [ACCEPTANCE]

**Who:** The operator, using the `awrit` command-line tool.

**What:** The broker is restarted so that operator tokens live only 15 seconds. The operator lists apps, waits 20 seconds (longer than a token lives) and lists apps again.

**Why:** The fix takes renewal away from operators. If the operator's tool relied on renewal, every operator would be locked out of routine work as soon as a token ran out. The tool must simply sign in again.

**How to run:** Source the environment file. Restart the broker with the 15-second setting. Run `awrit app list`, wait 20 seconds, run `awrit app list` again. Then restart the broker with its shipped settings.

**Expected:** Both commands print the app table and end with exit code 0.

## Test Output

### Bare-binary mode: 15-second operator tokens; list, wait 20 s, list
```
$ p4_broker short-ttl; p4_exit ./bin/awrit app list; sleep 20; echo "(waited 20 seconds)"; p4_exit ./bin/awrit app list; p4_broker default
broker setting: short-ttl (mode: vps)
broker healthy (HTTP 200)
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p04-app  app-p04-app-66b763  pa-2160308b751e  active  read:data:*  1800s      2026-12-16T04:55:34Z
Total: 1
exit code: 0
(waited 20 seconds)
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p04-app  app-p04-app-66b763  pa-2160308b751e  active  read:data:*  1800s      2026-12-16T04:55:34Z
Total: 1
exit code: 0
broker setting: default (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — with 15-second operator tokens, awrit app list worked, and after a 20-second wait (longer than one token's life) it worked again: both printed the app table with exit code 0. awrit signs in on each command and does not depend on renewal.

### Container mode: 15-second operator tokens; list, wait 20 s, list
```
$ p4_broker short-ttl; p4_exit ./bin/awrit app list; sleep 20; echo "(waited 20 seconds)"; p4_exit ./bin/awrit app list; p4_broker default
broker setting: short-ttl (mode: container)
broker healthy (HTTP 200)
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p04-app  app-p04-app-96a9ed  pa-9c6037fe49b5  active  read:data:*  1800s      2026-12-16T05:04:03Z
Total: 1
exit code: 0
(waited 20 seconds)
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p04-app  app-p04-app-96a9ed  pa-9c6037fe49b5  active  read:data:*  1800s      2026-12-16T05:04:03Z
Total: 1
exit code: 0
broker setting: default (mode: container)
broker healthy (HTTP 200)
[command exit status: 0]
```

## Verdict (container mode)

PASS — with 15-second operator tokens in the container, awrit app list worked before and after a 20-second wait (exit code 0 both times).
