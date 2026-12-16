# P03-S3 — A renewal that can add no time is refused and leaves the token alone [ACCEPTANCE] (AC-03)

**Mode:** both (Container section first, VPS section second) · **Needs:** P03-S2 just before (same agent, a2)

**Who:** The agent from P03-S2, whose token already ends at the session end (its requests sent with curl), and a service that checks the agent's token with the broker before trusting it (we emulate that service by sending the same check it sends).

**What:** The agent tries to renew once more, with nothing left to add. Then the service checks the agent's current token, once right away and once after the session end; finally the agent tries to renew after the end.

**Why:** If the refusal also cancelled the current token, an honest agent would lose its last minutes of work just for asking, and anyone holding a copy of a token could cut the real agent off early. If the service still accepted the token after the end, the end would not be real for the software that matters.

**How to run:** Source the environment file. `p03_renew a2`, `p03_valid a2`, wait until reg+125 s, `p03_valid a2`, `p03_renew a2`.

**Expected:** The first renewal is refused with HTTP 403, title "Forbidden", detail "session limit reached; register again". The check right after says the token is still valid. After reg+125 s the check says it is not valid, and the last renewal is refused with HTTP 401 (the token has ended).

## Test Output — Container mode

### container: same agent a2: renew with nothing left, check token before and after the end
```
$ p03_renew a2
reg+106s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
[command exit status: 0]
$ p03_valid a2
reg+106s  a2 current token: valid=true
[command exit status: 0]
$ p03_wait_until a2 125
now reg+125s
[command exit status: 0]
$ p03_valid a2
reg+125s  a2 current token: valid=false
[command exit status: 0]
$ p03_renew a2
reg+125s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
```

### container verdict

PASS (Container) — At reg+106 s the renewal was refused with HTTP 403, title "Forbidden", detail "session limit reached; register again". The service check right after said the token was still valid (the refusal did not cancel it). At reg+125 s, past the session end, the check said not valid, and a renewal was refused with HTTP 401 (detail "token verification failed": the token has ended).


## Test Output — VPS mode

### vps: same agent a2: renew with nothing left, check token before and after the end
```
$ p03_renew a2
reg+106s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
[command exit status: 0]
$ p03_valid a2
reg+106s  a2 current token: valid=true
[command exit status: 0]
$ p03_wait_until a2 125
now reg+125s
[command exit status: 0]
$ p03_valid a2
reg+125s  a2 current token: valid=false
[command exit status: 0]
$ p03_renew a2
reg+125s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
```

### vps verdict

PASS (VPS) — At reg+106 s the renewal was refused with HTTP 403, "Forbidden", "session limit reached; register again"; the service check right after said the token was still valid. At reg+125 s the check said not valid and a renewal got HTTP 401.


## Re-run on 87d2735 — vps mode

### vps (87d2735): a2 renews with no time left; its token is checked before and after the end
```
$ p03_renew a2
reg+105s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
[command exit status: 0]
$ p03_valid a2
reg+105s  a2 current token: valid=true
[command exit status: 0]
$ p03_wait_until a2 125
now reg+125s
[command exit status: 0]
$ p03_valid a2
reg+125s  a2 current token: valid=false
[command exit status: 0]
$ p03_renew a2
reg+125s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
```

### vps verdict (87d2735)

PASS (VPS) — At reg+105 s the renewal was refused with HTTP 403 forbidden "session limit reached; register again" and the current token was still valid (not cancelled). At reg+125 s the token was invalid and renewal returned HTTP 401.

## Re-run on 87d2735 — container mode

### container (87d2735): a2 renews with no time left; its token is checked before and after the end
```
$ p03_renew a2
reg+104s  POST /v1/token/renew -> HTTP 403, {"title":"Forbidden","status":403,"detail":"session limit reached; register again"}
[command exit status: 0]
$ p03_valid a2
reg+104s  a2 current token: valid=true
[command exit status: 0]
$ p03_wait_until a2 125
now reg+125s
[command exit status: 0]
$ p03_valid a2
reg+125s  a2 current token: valid=false
[command exit status: 0]
$ p03_renew a2
reg+125s  POST /v1/token/renew -> HTTP 401, {"title":"Unauthorized","status":401,"detail":"token verification failed"}
[command exit status: 0]
```

### container verdict (87d2735)

PASS (Container) — At reg+104 s the renewal was refused with HTTP 403 forbidden "session limit reached; register again" and the current token was still valid. At reg+125 s the token was invalid and renewal returned HTTP 401.
