# P01-S5 — A service using the published Python package refuses a cancelled token, before and after a restart [ACCEPTANCE]

**Persona:** Operator (`awrit`) for cancelling; the outside service is a real consumer, the one deliberate exception to "App uses curl" (it uses the published Python package) · **Tool:** `awrit`, Python package from the public index · **Mode:** both · **Draft scenario:** AC-10 · **Needs:** P01-PC5

Who: The owner of a separate Python service that accepts AgentWrit tokens. Their service asks the broker, through the published `agentwrit` package, whether a token it was handed is still valid. They did not write the broker and cannot change it.

What: The service is shown an agent's token and accepts it. The database is locked and the operator tries to cancel the token. The cancel is not saved (503), but the service is already told the token is not valid. The database recovers, the operator cancels again, the broker is restarted, and the service is shown the token once more.

Why: This is the proof from outside the broker. Every other story reads the broker's answers with our own tools. A customer trusts what their own software is told. If a cancelled token is accepted again after a restart, the customer's service lets a stolen credential back in without any error ever being raised.

How to run: 
  1. Write the consumer program, as one command, to a file outside the repo:
     ```
     cat > "$CT_WORK/sdk_consumer.py" << 'PY'
     import os
     from agentwrit import validate
     token = open(os.environ["CT_TOKEN_FILE"]).read().strip()
     result = validate(os.environ["BROKER_URL"], token)
     print("service decision: valid =", getattr(result, "valid", "?"))
     PY
     ```
  2. App: `ct_register_agent s5 '["read:data:*"]'`.
  3. The service: `env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"` (we emulate the service by running the program it would run; call it CHECK below).
  4. `ct_lock_db`.
  5. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"`.
  6. The service: CHECK.
  7. `ct_unlock_db`.
  8. Operator: `ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"`.
  9. The service: CHECK.
  10. `ct_restart`.
  11. The service: CHECK.
  12. Record the installed package version: `"$CT_WORK/venv/bin/pip" show agentwrit`.

Expected: Step 3: `valid = True`. Step 5: exit code is not 0 and the output says the cancel was not saved. Step 6: `valid = False` (blocked while the operator retries). Step 8: exit code 0, `REVOKED true`. Step 9: `valid = False`. Step 11 (after the restart): `valid = False`. If the package's call differs from the program above (name, arguments, field), the verdict records what the package actually exposes, and the test-author adjusts the program, not the implementer.
- **If it fails:** `valid = True` in step 11 fails the story and is the exact bug this fix removes. `valid = False` in step 3 means the token had already expired: start again.

## Test Output

### Container mode, step 1: the consumer program the outside service runs
```
$ -e cat "$CT_WORK/sdk_consumer.py"
import os
from agentwrit import validate
token = open(os.environ["CT_TOKEN_FILE"]).read().strip()
result = validate(os.environ["BROKER_URL"], token)
print("service decision: valid =", getattr(result, "valid", "?"))
[command exit status: 0]
```

### Container mode, step 2: app creates the agent
```
$ ct_register_agent s5 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s5, token lasts 900 seconds)
[command exit status: 0]
```

### Container mode, step 3: the service checks the token
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = True
[command exit status: 0]
```

### Container mode, step 4: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Container mode, step 5: operator cancels the token while the database is locked
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"
Error: HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"1a5c8f09eaaf739f"}

Usage:
  awrit revoke [flags]

Flags:
  -h, --help            help for revoke
      --level string    revocation level: token|agent|task|chain (required)
      --target string   revocation target (required)

Global Flags:
      --json   output raw JSON

HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"1a5c8f09eaaf739f"}

exit code: 1
[command exit status: 0]
```

### Container mode, step 6: the service checks the token
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = False
[command exit status: 0]
```

### Container mode, step 7: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Container mode, step 8: operator retries the cancel
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"
REVOKED  LEVEL  TARGET                            COUNT
true     token  d5714117…  1
exit code: 0
[command exit status: 0]
```

### Container mode, step 9: the service checks the token
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = False
[command exit status: 0]
```

### Container mode, step 10: restart the broker
```
$ ct_restart
broker healthy (HTTP 200)
[command exit status: 0]
```

### Container mode, step 11: the service checks the token after the restart
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = False
[command exit status: 0]
```

### Container mode, step 12: installed package version
```
$ -e "$CT_WORK/venv/bin/pip" show agentwrit
Name: agentwrit
Version: 0.3.0
Summary: Python SDK for the AgentWrit broker -- ephemeral scoped credentials for AI agents via Ed25519 challenge-response
Home-page: 
Author: 
Author-email: 
License: MIT
Location: $CT_WORK/venv/lib/python3.13/site-packages
Requires: cryptography, httpx
Required-by: 
[command exit status: 0]
```

## Verdict (container mode)

PASS — the outside service, using the published `agentwrit` package 0.3.0 and its `validate` call exactly as the program above, decided:
- Step 3: `valid = True` for the fresh token.
- Step 5: with the database locked the operator's cancel ended with exit code 1 and "cancellation was not saved; retry" (503).
- Step 6: `valid = False`. The service was already told the token is not valid while the operator retries.
- Step 8: after the unlock the retry printed `REVOKED true`, count 1, exit code 0.
- Steps 9 and 11: `valid = False`, and still `valid = False` after the restart. Software we do not control does not let the cancelled token back in.
### Bare-binary mode, step 1: the consumer program the outside service runs
```
$ -e cat "$CT_WORK/sdk_consumer.py"
import os
from agentwrit import validate
token = open(os.environ["CT_TOKEN_FILE"]).read().strip()
result = validate(os.environ["BROKER_URL"], token)
print("service decision: valid =", getattr(result, "valid", "?"))
[command exit status: 0]
```

### Bare-binary mode, step 2: app creates the agent
```
$ ct_register_agent s5 ["read:data:*"]
POST /v1/app/auth -> HTTP 200
POST /v1/app/launch-tokens -> HTTP 201
POST /v1/register -> HTTP 200 (agent s5, token lasts 900 seconds)
[command exit status: 0]
```

### Bare-binary mode, step 3: the service checks the token
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = True
[command exit status: 0]
```

### Bare-binary mode, step 4: hold the database locked
```
$ ct_lock_db
database lock: HELD
[command exit status: 0]
```

### Bare-binary mode, step 5: operator cancels the token while the database is locked
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"
Error: HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"17ea27659578e418"}

Usage:
  awrit revoke [flags]

Flags:
  -h, --help            help for revoke
      --level string    revocation level: token|agent|task|chain (required)
      --target string   revocation target (required)

Global Flags:
      --json   output raw JSON

HTTP 503: {"type":"urn:agentwrit:error:service_unavailable","title":"Service Unavailable","status":503,"detail":"cancellation was not saved; retry","instance":"/v1/revoke","error_code":"service_unavailable","request_id":"17ea27659578e418"}

exit code: 1
[command exit status: 0]
```

### Bare-binary mode, step 6: the service checks the token
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = False
[command exit status: 0]
```

### Bare-binary mode, step 7: release the lock
```
$ ct_unlock_db
database lock: RELEASED
[command exit status: 0]
```

### Bare-binary mode, step 8: operator retries the cancel
```
$ -e ct_exit ./bin/awrit revoke --level token --target "$(ct_val jti s5)"
REVOKED  LEVEL  TARGET                            COUNT
true     token  b5de34d9…  1
exit code: 0
[command exit status: 0]
```

### Bare-binary mode, step 9: the service checks the token
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = False
[command exit status: 0]
```

### Bare-binary mode, step 10: restart the broker
```
$ ct_restart
bare broker stopped
broker healthy (HTTP 200)
[command exit status: 0]
```

### Bare-binary mode, step 11: the service checks the token after the restart
```
$ -e env CT_TOKEN_FILE="$CT_WORK/agents/s5.token" BROKER_URL="$BROKER_URL" "$CT_WORK/venv/bin/python" "$CT_WORK/sdk_consumer.py"
service decision: valid = False
[command exit status: 0]
```

### Bare-binary mode, step 12: installed package version
```
$ -e "$CT_WORK/venv/bin/pip" show agentwrit
Name: agentwrit
Version: 0.3.0
Summary: Python SDK for the AgentWrit broker -- ephemeral scoped credentials for AI agents via Ed25519 challenge-response
Home-page: 
Author: 
Author-email: 
License: MIT
Location: $CT_WORK/venv/lib/python3.13/site-packages
Requires: cryptography, httpx
Required-by: 
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — the same as container mode: the outside service said `valid = True` for the fresh token (step 3); the locked-database cancel ended with exit code 1 and the 503 wording (step 5); the service was told `valid = False` while the operator retried (step 6); the retry printed `REVOKED true` (step 8); and the service said `valid = False` after the retry and after the restart of the compiled broker (steps 9, 11). Package 0.3.0.
