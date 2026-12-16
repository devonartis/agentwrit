# P04-S3 — A stolen operator token cannot outlive its own lifetime [ACCEPTANCE]

**Who:** The security reviewer, playing a thief who keeps trying.

**What:** The broker is restarted so that operator tokens live only 15 seconds, which makes the test fast. The thief holds a copy of a live operator token and tries to renew it every 5 seconds for 30 seconds. After each try the thief also uses the token on the audit trail, to see whether it still opens doors.

**Why:** This is exactly the attack the fix closes. Before the fix the thief could renew just before expiry, again and again, and hold operator power forever. After the fix the token must die on time no matter how often the thief tries.

**How to run:** Source the environment file. Restart the broker with the 15-second operator token setting. Get a live operator token and show its lifetime. Run the thief loop, which prints one line per attempt with the seconds since the token was issued.

**Expected:** The lifetime is 15 seconds. Every renewal attempt is refused and none returns a new token (403 while the token is alive, 401 once it has expired). The audit route answers 200 until about 15 seconds and 401 after.

## Test Output

### Bare-binary mode: 15-second operator tokens, thief tries every 5 seconds for 30 seconds
```
$ p4_broker short-ttl; p4_admin_token thief; p4_claims thief; p4_thief_loop thief
broker setting: short-ttl (mode: vps)
broker healthy (HTTP 200)
POST /v1/admin/auth -> HTTP 200 (operator token saved as thief, expires_in=15)
owner (sub): admin
scope: ["admin:launch-tokens:*","admin:revoke:*","admin:audit:*"]
lifetime (exp - iat): 15 seconds
t+0s  renew -> HTTP 403 (new token: no) | audit route -> HTTP 200 | detail: only agent tokens can be renewed
t+5s  renew -> HTTP 403 (new token: no) | audit route -> HTTP 200 | detail: only agent tokens can be renewed
t+10s  renew -> HTTP 403 (new token: no) | audit route -> HTTP 200 | detail: only agent tokens can be renewed
t+15s  renew -> HTTP 403 (new token: no) | audit route -> HTTP 200 | detail: only agent tokens can be renewed
t+20s  renew -> HTTP 401 (new token: no) | audit route -> HTTP 401 | detail: token verification failed
t+25s  renew -> HTTP 401 (new token: no) | audit route -> HTTP 401 | detail: token verification failed
t+30s  renew -> HTTP 401 (new token: no) | audit route -> HTTP 401 | detail: token verification failed
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the operator token lived 15 seconds. All seven renewal attempts were refused and none returned a new token: 403 'only agent tokens can be renewed' while the token was alive (t+0 to t+15s), 401 once it had expired (t+20s on). The token opened the audit trail up to t+15s (the expiry second itself) and was refused from t+20s. The thief could not keep it alive.

### Container mode: 15-second operator tokens, thief tries every 5 seconds for 30 seconds
```
$ p4_broker short-ttl; p4_admin_token thief; p4_claims thief; p4_thief_loop thief
broker setting: short-ttl (mode: container)
broker healthy (HTTP 200)
POST /v1/admin/auth -> HTTP 200 (operator token saved as thief, expires_in=15)
owner (sub): admin
scope: ["admin:launch-tokens:*","admin:revoke:*","admin:audit:*"]
lifetime (exp - iat): 15 seconds
t+0s  renew -> HTTP 403 (new token: no) | audit route -> HTTP 200 | detail: only agent tokens can be renewed
t+5s  renew -> HTTP 403 (new token: no) | audit route -> HTTP 200 | detail: only agent tokens can be renewed
t+10s  renew -> HTTP 403 (new token: no) | audit route -> HTTP 200 | detail: only agent tokens can be renewed
t+16s  renew -> HTTP 401 (new token: no) | audit route -> HTTP 401 | detail: token verification failed
t+21s  renew -> HTTP 401 (new token: no) | audit route -> HTTP 401 | detail: token verification failed
t+26s  renew -> HTTP 401 (new token: no) | audit route -> HTTP 401 | detail: token verification failed
t+31s  renew -> HTTP 401 (new token: no) | audit route -> HTTP 401 | detail: token verification failed
[command exit status: 0]
```

## Verdict (container mode)

PASS — in the container the operator token lived 15 seconds; all seven renewal attempts were refused with no new token (403 while alive, t+0 to t+10s; 401 from t+16s once expired). The audit route worked until expiry and refused from t+16s.
