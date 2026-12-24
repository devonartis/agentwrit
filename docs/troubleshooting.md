# Troubleshooting

Exact error messages, their causes, and fixes organized by role.

## Diagnostic Flowchart

Start here. Follow the branch that matches your HTTP status code.

```mermaid
flowchart TD
    Start["What HTTP status<br/>did you get?"] --> S400
    Start --> S401
    Start --> S403
    Start --> S429
    Start --> S500

    S400["400 Bad Request"]
    S401["401 Unauthorized"]
    S403["403 Forbidden"]
    S429["429 Too Many Requests"]
    S500["500 Internal Error"]

    S400 --> B1["Missing or malformed<br/>request fields"]
    B1 --> B1F["Fix: Check JSON body<br/>for required fields"]

    S401 --> A1{"Which endpoint?"}
    A1 --> A1R["/v1/register"]
    A1 --> A1N["/v1/token/renew"]
    A1 --> A1A["/v1/admin/auth"]

    A1R --> A2{"Error detail?"}
    A2 --> A2LT["launch token<br/>not found/expired/consumed"]
    A2 --> A2NC["nonce not found<br/>or expired"]
    A2 --> A2SIG["signature<br/>verification failed"]
    A2 --> A2KEY["invalid public key"]

    A2LT --> A2LTF["Fix: Get new launch<br/>token from your app"]
    A2NC --> A2NCF["Fix: Get fresh nonce,<br/>register within 30s"]
    A2SIG --> A2SIGF["Fix: Sign bytes.fromhex(nonce)<br/>not nonce text"]
    A2KEY --> A2KEYF["Fix: Use Encoding.Raw,<br/>PublicFormat.Raw"]

    A1N --> A3{"Error detail?"}
    A3 --> A3EXP["token verification failed<br/>(expired or revoked)"]
    A3 --> A3CLAMP["invalid authorization<br/>scheme"]
    A3 --> A3KP["invalid_key_proof<br/>(also on release, delegate)"]

    A3KP --> A3KPF["Fix: Fresh DPoP proof signed<br/>with the registered key"]
    A3EXP --> A3EXPF["Fix: Renew at 80% TTL,<br/>or re-acquire via /v1/register"]
    A3CLAMP --> A3CLAMPF["Fix: Send agent tokens as<br/>DPoP, not Bearer"]

    A1A --> A4{"How was the<br/>secret set?"}
    A4 --> A4CREDS["AA_ADMIN_SECRET"]
    A4 --> A4WEAK["config file from<br/>awrit init"]

    A4CREDS --> A4CREDSF["Fix: Check<br/>AA_ADMIN_SECRET"]
    A4WEAK --> A4WEAKF["Fix: Send the secret awrit init<br/>printed, not the hash"]

    S403 --> F1{"Error code?"}
    F1 --> F1SV["scope_violation"]
    F1 --> F1IS["insufficient_scope"]
    F1 --> F1NM["name_mismatch"]
    F1 --> F1RV["forbidden at register:<br/>task or app revoked"]

    F1SV --> F1SVF["Fix: Request narrower<br/>scope within ceiling"]
    F1IS --> F1ISF["Fix: Token does not have<br/>required scope"]
    F1NM --> F1NMF["Fix: Leave orch_id and<br/>task_id out of register"]
    F1RV --> F1RVF["Fix: Ask your operator,<br/>then use a new task_id"]

    S429 --> R1["Rate limited"]
    R1 --> R1F["Fix: Wait Retry-After<br/>seconds, use backoff"]

    S500 --> G1["Broker error"]
    G1 --> G1F["Fix: Check broker logs,<br/>restart if needed"]

    classDef question fill:#e3f2fd,stroke:#42a5f5,color:#0d47a1
    classDef status fill:#fff3e0,stroke:#ffb74d,color:#e65100
    classDef error fill:#ffebee,stroke:#ef5350,color:#b71c1c
    classDef fix fill:#e8f5e9,stroke:#66bb6a,color:#1b5e20
    classDef rate fill:#f3e5f5,stroke:#ba68c8,color:#4a148c

    class Start,A1,A2,A3,A4,F1 question
    class S400,S401,S403,S500 status
    class S429,R1 rate
    class B1,A1R,A1N,A1A,A2LT,A2NC,A2SIG,A2KEY,A3EXP,A3REV,A3CLAMP,A3KP,A4CREDS,A4WEAK,F1SV,F1IS,F1NM,F1RV,F1REV,G1 error
    class B1F,A2LTF,A2NCF,A2SIGF,A2KEYF,A3EXPF,A3REVF,A3CLAMPF,A3KPF,A4CREDSF,A4WEAKF,F1SVF,F1ISF,F1NMF,F1RVF,F1REVF,R1F,G1F fix
```

---

## Developer Errors

> **Persona:** Developer integrating an AI agent. You interact with the broker directly through Python/TypeScript or via your orchestration platform's credential service.

### 401 at /v1/register: "nonce signature verification failed"

**Cause:** You signed the nonce as text instead of hex-decoding it to bytes first. The nonce from `GET /v1/challenge` is a 64-character hex string representing 32 bytes. The broker expects a signature over the decoded bytes, not the ASCII text.

**Fix:**

```python
# WRONG -- signs the ASCII hex string (64 bytes of text)
signature = private_key.sign(nonce_hex.encode("utf-8"))

# RIGHT -- signs the decoded 32 bytes
signature = private_key.sign(bytes.fromhex(nonce_hex))
```

**Other causes of this error:**
- You used a different private key than the one corresponding to the `public_key` you submitted.
- The nonce value was modified between obtaining it and submitting it.

---

### 401 at /v1/register: "invalid Ed25519 public key: wrong key size"

**Cause:** The `public_key` field decoded to something other than 32 bytes. This happens when you encode a DER/PEM-format key instead of the raw 32-byte Ed25519 public key.

**Fix:**

```python
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

# WRONG -- DER encoding adds ASN.1 headers, producing 44 bytes
pub_der = key.public_key().public_bytes(Encoding.DER, PublicFormat.SubjectPublicKeyInfo)

# RIGHT -- raw encoding produces exactly 32 bytes
pub_raw = key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
pub_b64 = base64.b64encode(pub_raw).decode()
```

---

### 401 at /v1/register: "launch token not found"

**Cause:** The launch token string does not match any token in the broker's store.

**Possible reasons:**
- The launch token string was copied incorrectly.
- The broker restarted after the launch token was created. Launch tokens are kept in memory only.

A launch token that expired, or was already used, gets its own message instead: "launch token expired" or "launch token already consumed". A launch token lives at most 30 seconds and works once. A used launch token that is presented again (answered with either message) is also recorded in the audit trail as `launch_token_reused`, naming the app it belonged to, so the operator can see a copied launch token being tried. Repeated tries with the same launch token are recorded at most once a minute, with a count of the tries in between. Because launch tokens are kept in memory only, reuse detection ends at a broker restart: after it, an old launch token is unknown and its reuse is not recorded.

The `suppressed=<n>` count is written only when a reuse arrives after the 60-second window. If the tries stop within a window, or the broker restarts, the last count never reaches the audit trail. The metric `agentwrit_launch_token_reuse_attempts_total` has the full number of tries.

**Fix:** Create a new launch token from your app. Only a registered app can create one; the operator route `POST /v1/admin/launch-tokens` was removed and answers 404. If you do not have an app yet, the operator registers one first:

```bash
# Operator authenticates and registers an app (once)
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d '{"secret":"'"$AA_ADMIN_SECRET"'"}' | jq -r '.access_token')

APP=$(curl -s -X POST http://localhost:8080/v1/admin/apps \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"my-app","scopes":["read:data:*"]}')

# The app signs in
APP_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/auth \
  -H "Content-Type: application/json" \
  -d "{\"client_id\":\"$(echo "$APP" | jq -r '.client_id')\",\"client_secret\":\"$(echo "$APP" | jq -r '.client_secret')\"}" | jq -r '.access_token')

# The app creates a launch token for your agent
LAUNCH_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/launch-tokens \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"agent_name":"my-agent","orch_id":"orch-001","task_id":"task-001","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":30}' | jq -r '.launch_token')

# Agent receives the launch token and uses it to register
```

---

### 401 at /v1/register: "nonce not found or expired"

**Cause:** The nonce has a 30-second TTL. If more than 30 seconds pass between `GET /v1/challenge` and `POST /v1/register`, the nonce expires.

**Fix:** Get a fresh nonce and complete registration immediately:

```python
# Get nonce and register in one sequence -- no delay between them
challenge = requests.get(f"{BROKER}/v1/challenge")
nonce_hex = challenge.json()["nonce"]

nonce_bytes = bytes.fromhex(nonce_hex)
signature = private_key.sign(nonce_bytes)
sig_b64 = base64.b64encode(signature).decode()

reg = requests.post(f"{BROKER}/v1/register", json={
    "launch_token": launch_token,
    "public_key": pub_b64,
    "signature": sig_b64,
    "nonce": nonce_hex,
    "requested_scope": ["read:data:*"],
})
```

Each nonce is also single-use. A nonce consumed by one registration attempt cannot be reused.

---

### 403 at /v1/register: "requested scope exceeds allowed scope"

**Cause:** Your `requested_scope` includes permissions not covered by the launch token's `allowed_scope`. Scopes can never expand — every requested scope must be covered by the launch token's ceiling.

**Fix:** Request a scope that is a subset of the allowed scope:

```python
# If allowed_scope is ["read:data:*"], these work:
scope = ["read:data:*"]            # exact match
scope = ["read:data:users"]        # narrower identifier

# These FAIL:
scope = ["write:data:*"]           # different action
scope = ["read:orders:*"]          # different resource
scope = ["read:data:*", "admin:*"] # includes unauthorized scope
```

If you need broader permissions, ask your operator to widen the app's scope ceiling, then have the app create a launch token with a wider `allowed_scope`.

---

### 400 at /v1/app/launch-tokens: "orch_id and task_id are required"

**Cause:** The launch-token request is missing `orch_id` or `task_id`, or one of them is not a single path segment.

**Fix:** Send both, using only letters, digits, dot, dash and underscore. The app names the orchestrator and task here; the agent gets those names when it registers.

---

### 403 at /v1/register: "orch_id or task_id differs from the launch token"

**Cause:** The error code is `name_mismatch`. The agent sent an `orch_id` or `task_id` that is not the one in its launch token. The audit trail records `registration_policy_violation` with the app that made the launch token (`agent_id` is `app:<app_id>`).

**Fix:** Leave `orch_id` and `task_id` out of the register request. The launch token is not used up, so you can retry with it while it is still valid (get a fresh nonce first). If the names themselves are wrong, have the app create a new launch token with the right ones.

---

### 403 at /v1/register: "the launch token's task or the app that created it has been revoked"

**Cause:** The operator revoked the task that the launch token names, or the whole app. An agent that registered now would get a token that is refused everywhere, so the broker does not register it. Another app's task of the same name is not affected, with one exception: a task revocation saved by an older version, before revocations named an app, stops that task name in every app. The audit trail records `registration_policy_violation` with the task and the app (`agent_id` is `app:<app_id>`), so the operator can find it with `awrit audit events --task-id <task>`.

**Fix:** Do not retry: a revocation is not undone. Ask your operator why the task was stopped. If the work should go on, have the app create a launch token with a new `task_id`. If the whole app was revoked, a new task name does not help either.

---

### 401 at /v1/token/renew after a revocation: "token verification failed"

**Cause:** The answer does not say why a token was refused. If the operator's audit log shows `token_revoked_access` for your agent, your app was removed or your token was revoked at one of four levels:
- **App removed:** The operator removed the app your agent belongs to. All its agents are stopped, and the app can no longer create launch tokens, so registering again is not possible.
- **Token-level:** Your specific token's JTI was revoked.
- **Agent-level:** All tokens for your SPIFFE agent ID were revoked, or an agent earlier in your token's delegation chain was.
- **Task-level:** All tokens for your app's task were revoked. For a delegated token, this can also be the task of an agent earlier in its delegation chain.
- **Chain-level:** The root of your token's delegation chain was revoked. For a token that was not delegated, the root is your own agent.

**Fix:** You cannot unrevoke a token. Re-acquire a fresh token by re-registering:

```python
# Get a fresh nonce and a new launch token from your app
challenge = requests.get(f"{BROKER}/v1/challenge")
nonce_hex = challenge.json()["nonce"]

nonce_bytes = bytes.fromhex(nonce_hex)
signature = private_key.sign(nonce_bytes)
sig_b64 = base64.b64encode(signature).decode()

reg = requests.post(f"{BROKER}/v1/register", json={
    "launch_token": new_launch_token,
    "public_key": pub_b64,
    "signature": sig_b64,
    "nonce": nonce_hex,
    "requested_scope": ["read:data:*"],
})
new_token = reg.json()["access_token"]
```

If the task was revoked, no agent can register on it again (403), so have the app create a fresh launch token with a new `task_id`. If only the agent or its delegation chain was revoked, the same `task_id` still works.

---

### 403 at /v1/token/renew or /v1/delegate: "exceeds the app's current limit"

**Cause:** The operator lowered the app's scope ceiling after your agent registered. Renewal answers `"the token's scope exceeds the app's current limit; register again"` when the token holds more than the new ceiling. Delegation answers `"delegated scope exceeds the app's current limit"` when the scope you hand on is above it.

**Fix:** Your token still works until its own end. Have the app create a launch token within the new ceiling and register again. To hand access on in the meantime, ask only for scope inside the ceiling. The operator sees what was asked for and what is allowed with `awrit audit events --agent-id app:<app-id>`.

A 503 `"the app's current limit could not be checked; retry"` is different: the broker could not read the app's record. Nothing was changed, so send the request again with a fresh key proof.

---

### 401 "invalid authorization scheme"

**Cause:** An agent token (one with `cnf.jkt`) was sent as `Authorization: Bearer`, or an app or operator token was sent as `DPoP`. Agent tokens use `DPoP`; app and operator tokens use `Bearer`. `awrit token release` sends `Bearer`, so it gets this answer for a key-bound agent token. The audit trail records `token_auth_failed`, not `key_proof_failed`.

---

### A service gets `"valid": false` with `"error_code": "invalid_key_proof"`

**Cause:** The token names a key and the proof the service passed to `POST /v1/token/validate` was missing or did not pass. Check that the service sends `proof`, `method` and `url`; that `url` is the service's own configured address and matches what the agent called (scheme, host, port, path); that the agent built a new proof for this request; that nothing else already validated the same proof (a gateway in front of a backend makes the second call a replay); and that clocks agree. The reason is in the audit trail under `key_proof_failed`.

---

### 403 at any endpoint: "insufficient_scope"

**Cause:** Your token does not include the scope required by the endpoint you are calling.

**Example:** Calling `POST /v1/revoke` with an agent token fails because revocation requires `admin:revoke:*` scope. Agent tokens only have resource scopes like `read:data:*`.

**Fix:** Verify your token's scope matches the endpoint's requirements. You can check your token's scope with the validation endpoint:

```python
import base64, json

# Read your own token's claims locally (validate needs a proof for an agent token).
p = your_token.split(".")[1]
claims = json.loads(base64.urlsafe_b64decode(p + "=" * (-len(p) % 4)))
print(f"Your scope: {claims.get('scope')}")
```

If you need a different scope, request a new token with the correct scope via registration or delegation.

---

### 401 at /v1/token/renew: "token expired"

**Cause:** The token's `exp` claim has passed. Default token TTL is 300 seconds (5 minutes). The renew endpoint also rejects expired tokens.

**Fix:** Renew earlier. The recommended pattern is to renew at 80% of the TTL:

```python
import time

ttl = 300  # seconds
renewal_time = ttl * 0.8  # renew at 240 seconds

time.sleep(renewal_time)
# Renew here, before the token expires at 300s
```

If the token is already expired, re-acquire a fresh one via registration.

---

### 401 at /v1/token/renew, /v1/token/release or /v1/delegate: "proof of the agent's key is missing or invalid"

The response has `error_code` `invalid_key_proof` and the header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`.

**Cause:** Your agent token names the key you registered with (`cnf.jkt`), and these three calls need `Authorization: DPoP <token>` and a fresh proof signed with that key in a `DPoP` header ([API: Key proof](api.md#key-proof-dpop-header)). The proof was missing or did not pass. Common reasons:
- **No `DPoP` header**, for example a client or SDK that predates key binding (Python SDK 0.3.0 does not send it; upgrade to 0.4.0 or later).
- **Wrong key**: signed with a key other than the one the agent registered with, or a delegated token signed with the giver's key instead of the receiver's. A delegated token names the key of the agent it was given to.
- **Reused proof**: each proof works once (the broker remembers used proofs per process, until restart). Build a new one for every call, including retries.
- **Wrong route or address**: `htm` must be `POST` and `htu` must be the broker's full address plus the path you call (`/v1/token/renew`, `/v1/token/release` or `/v1/delegate`). Scheme, host, port and path are all compared, with `AA_PUBLIC_URL`; when it is unset only a loopback host (`localhost`, `127.0.0.1`, `::1`) with the broker's own scheme (`https` when `AA_TLS_MODE` is `tls` or `mtls`, else `http`) and its listen port `AA_PORT` (default 8080) passes. Agents that call a service name (`http://broker:8080`), a remapped port (`AA_HOST_PORT` other than 8080) or a proxy need `AA_PUBLIC_URL` set to that address. Once it is set, only that one address works: `localhost` is then refused.
- **Wrong token**: `ath` must be the base64url SHA-256 of the exact access token sent with it. After a renewal, prove the new token.
- **Clock**: `iat` must be at most 30 seconds old and at most 5 seconds ahead of the broker's clock. Keep clocks in sync (NTP).
- **Format**: header `typ` `dpop+jwt`, `alg` `EdDSA`, `jwk` with `kty` `OKP`, `crv` `Ed25519`, a 32-byte `x` and no `d`; all parts base64url without padding.

**Fix:** Keep the private key from registration and send a fresh proof on every call (helpers in [Common Tasks: Build a Key Proof](common-tasks.md#build-a-key-proof)). The token is not cancelled by a refused proof; once the proof is right, retry. The operator sees each refusal in the audit trail as `key_proof_failed`, with the route and the reason (`missing`, `malformed`, `wrong_key`, `bad_signature`, `wrong_route`, `stale`, `wrong_token`, `replayed`).

An agent token issued before the broker had key binding has no `cnf`: it cannot be renewed (401 "token renewal failed"), but it is released or delegated without a proof until it expires. Register again to get a key-bound token.

To cancel an agent token as the operator, use `awrit revoke --level token --target <jti>`; `awrit token release` cannot release a key-bound token.

---

## RFC 7807 Error Format

Broker error responses use the [RFC 7807](https://www.rfc-editor.org/rfc/rfc7807) `application/problem+json` content type. This provides a standardized, machine-readable error structure. An unknown path (404) and a wrong method (405) are the exceptions: they answer in plain text.

### Structure

```json
{
  "type": "urn:agentwrit:error:scope_violation",
  "title": "Forbidden",
  "status": 403,
  "detail": "requested scope exceeds allowed scope",
  "instance": "/v1/register",
  "error_code": "scope_violation",
  "request_id": "a1b2c3d4e5f67890",
  "hint": "requested scope must be a subset of allowed scope"
}
```

### Fields

| Field | Type | Always Present | Description |
|-------|------|----------------|-------------|
| `type` | string | Yes | URN identifying the error category: `urn:agentwrit:error:{errType}` |
| `title` | string | Yes | HTTP status text (e.g., "Forbidden", "Unauthorized") |
| `status` | int | Yes | HTTP status code |
| `detail` | string | Yes | Human-readable description of what went wrong |
| `instance` | string | Yes | The request path that produced the error |
| `error_code` | string | Sometimes | Machine-readable error code for programmatic handling |
| `request_id` | string | Yes | Correlation ID for log tracing (also in `X-Request-ID` header) |
| `hint` | string | Sometimes | Actionable suggestion for fixing the error |

### Error Codes

| Error Code | HTTP Status | Description |
|-----------|-------------|-------------|
| `invalid_request` | 400 | Malformed JSON, missing required fields |
| `invalid_scope_format` | 400 | Scope not in `action:resource:identifier` format |
| `invalid_ttl` | 400 | TTL negative or exceeds maximum |
| `unauthorized` | 401 | Missing/invalid Bearer token, bad credentials, invalid launch token |
| `invalid_key_proof` | 401 | Key proof (`DPoP` header) missing or invalid on renew, release or delegate. `/v1/token/validate` reports it in a 200 body with `valid: false` |
| `scope_violation` | 403 | Requested scope exceeds allowed scope |
| `name_mismatch` | 403 | `orch_id` or `task_id` sent at registration differs from the launch token's |
| `insufficient_scope` | 403 | Token lacks required scope for this endpoint |
| `not_found` | 404 | Agent or resource not found |
| `rate_limited` | 429 | Rate limit exceeded |
| `internal_error` | 500 | Unexpected server failure |

### Using request_id for Debugging

Every response has an `X-Request-ID` header, and JSON error responses repeat it as `request_id` in the body. When reporting issues to your operator, include the `request_id` -- it correlates directly to the broker's server-side logs.

```python
resp = requests.post(f"{BROKER}/v1/register", json={...})
if not resp.ok:
    error = resp.json()
    request_id = error.get("request_id", resp.headers.get("X-Request-ID"))
    print(f"Failed: {error.get('detail')}")
    print(f"Request ID for operator: {request_id}")
```

---

## Operator Errors

> **Target persona:** Platform Operator
>
> These entries cover infrastructure and deployment errors that operators encounter when managing the broker.

---

### Broker Exits on Startup: AA_ADMIN_SECRET Not Set or Not Accepted

**Symptom:**

```
FATAL: admin secret is a known-weak default; run 'awrit init' to generate a secure config, or set a strong AA_ADMIN_SECRET
```

The broker process exits immediately with exit code 1.

**Cause:** The `AA_ADMIN_SECRET` environment variable is not set, is empty, or is a known default value. This is a required configuration value with no default -- the broker refuses to start without it.

**Fix:**

```bash
export AA_ADMIN_SECRET="$(openssl rand -hex 32)"
go build -o bin/broker ./cmd/broker && ./bin/broker
```

For Docker Compose:

```bash
AA_ADMIN_SECRET="your-secret" docker compose up
```

Do not save the secret in a file. Fill the variable from your secret store when you start the broker.

---


### 401 at /v1/admin/auth: Invalid Credentials

**Symptom:**

```json
{
  "type": "urn:agentwrit:error:unauthorized",
  "status": 401,
  "detail": "invalid credentials"
}
```

**Cause:** The `secret` in the request does not match the broker's admin secret. The broker compares it with a bcrypt hash.

Use a long random secret: `openssl rand -base64 32` or `awrit init` makes one.

**Fix:**

1. If you do not know the secret, use `awrit init` to generate a new one. It prints the secret; sign in with that, not with the hash in the config file:

```bash
awrit init --mode dev
# or
awrit init --mode prod --config-path /path/to/config
```

This creates a `KEY=VALUE` configuration file (not YAML — lines like `MODE=prod`, `ADMIN_SECRET=<bcrypt-hash>`) with a bcrypt-hashed admin secret. Set `AA_CONFIG_PATH` to point to this file:

```bash
export AA_CONFIG_PATH="/path/to/config"
unset AA_ADMIN_SECRET  # Must be UNSET (not empty) to fall through to config file
go build -o bin/broker ./cmd/broker && ./bin/broker
```

> **Warning:** Do not set `AA_ADMIN_SECRET=""` — an empty string is on the denylist and will cause the broker to exit. Leave the variable **unset** to let the config file provide the secret.

2. If the secret is correct but doesn't match, verify the `AA_ADMIN_SECRET` environment variable is set on the broker:

```bash
# Check if it's set (don't print the actual value)
env | grep AA_ADMIN_SECRET | wc -l
```

3. Ensure the `client_secret` in your curl command matches exactly:

```bash
curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}"
```

4. If using Docker Compose, check that the `AA_ADMIN_SECRET` in the environment you started it from matches what your admin scripts expect.

---

### 429 at /v1/admin/auth: Rate Limited

**Symptom:**

```json
{
  "type": "urn:agentwrit:error:rate_limited",
  "status": 429,
  "detail": "rate limit exceeded, try again later"
}
```

Response includes header: `Retry-After: 1`

**Cause:** More than 5 requests per second (burst 10) to `POST /v1/admin/auth` from the same IP address.

**Fix:**

- Wait at least 1 second and retry.
- Cache admin tokens and reuse them within their 300-second TTL. Do not re-authenticate for every operation.
- If you have automated scripts hitting admin auth in a loop, add exponential backoff with jitter:

```bash
# Simple retry with backoff
for i in 1 2 4 8; do
  RESULT=$(curl -s -w "%{http_code}" -o /tmp/auth_resp.json \
    -X POST http://localhost:8080/v1/admin/auth \
    -H "Content-Type: application/json" \
    -d "{\"secret\": \"$AA_ADMIN_SECRET\"}")
  [ "$RESULT" = "200" ] && break
  sleep "$i"
done
```

---

### Token Expires Sooner Than Requested

**Symptom:** The `expires_in` of a token is shorter than the lifetime you asked for.

**Cause:** The broker is configured with a `AA_MAX_TTL` ceiling (default 86400 seconds = 24 hours). Any token TTL exceeding this ceiling is shortened to the maximum. This is not an error: the token is issued, and `expires_in` says how long it lasts.

For agent tokens there is a second cap: no agent token ends after its session end, `AA_MAX_SESSION_TTL` seconds after registration (default 3600). A launch token with `max_ttl` above that gives a first token that ends at the session end, and renewed tokens near the end are shorter too. Raising `AA_MAX_TTL` alone does not change this; raise `AA_MAX_SESSION_TTL` (at most 2592000, 30 days) if agents legitimately need longer sessions.

A launch token's `max_ttl` also cannot be above the app's `token_ttl`, so a longer agent token needs that limit raised too (`awrit app update --id <app-id> --token-ttl N`, at most 86400).

**Fix:**

1. **If you want longer-lived tokens, increase the ceiling:**

```bash
export AA_MAX_TTL=604800  # 7 days
go build -o bin/broker ./cmd/broker && ./bin/broker
```

2. **If you want to disable the ceiling entirely:**

```bash
export AA_MAX_TTL=0  # 0 disables the ceiling
go build -o bin/broker ./cmd/broker && ./bin/broker
```

3. **If you want shorter-lived tokens (recommended for security), set a smaller `max_ttl` on the launch token.**

   The agent token's lifetime comes from the launch token's `max_ttl` (set by the app when creating the launch token), clamped by `AA_MAX_TTL`. The `/v1/register` request has no TTL field — it only takes `launch_token`, `nonce`, `public_key`, `signature`, `requested_scope`, and optionally `orch_id` and `task_id`. To cap a token at 5 minutes, create the launch token with `"max_ttl": 300`.

   `max_ttl` cannot be above the app's `token_ttl`. If the launch token request answers 400 `"max_ttl must be between 1 and T seconds (the app's token_ttl)"`, send a `max_ttl` of `T` or less, or ask the operator to raise the app's limit with `awrit app update --id <app-id> --token-ttl N`.

4. **For Docker Compose, add the env var to the broker service:**

```yaml
broker:
  environment:
    - AA_MAX_TTL=604800
```

---

### Broker Config File Issues: awrit init

**Symptom:**

You set `AA_CONFIG_PATH`, but the broker stops with:

```
FATAL: admin secret is a known-weak default; run 'awrit init' to generate a secure config, or set a strong AA_ADMIN_SECRET
```

**Cause:** The broker found no usable admin secret. With `AA_ADMIN_SECRET` unset, that means one of these:
1. There is no file at the path in `AA_CONFIG_PATH`. The broker does not name the missing file.
2. The broker is not allowed to read the file, for example because it belongs to another user. The broker does not say so.
3. The path is a symbolic link, so the broker skipped it. The log has the warning `config path is a symlink, skipping`.
4. The file's permissions are too open, so the broker skipped it. The log has the warning `config file has insecure permissions, skipping`.
5. The file has no `ADMIN_SECRET`, or a known default value.

**Fix:**

1. **Generate a config file using awrit init:**

```bash
# Development mode (shorter TTLs, simpler config)
awrit init --mode dev

# Production mode (longer TTLs, bcrypt-hashed admin secret, config file)
awrit init --mode prod --config-path /etc/broker/config
```

2. **For development, use environment variables instead of a config file:**

```bash
export AA_ADMIN_SECRET="test-secret-at-least-16-chars"
export AA_DEFAULT_TTL=300
export AA_MAX_TTL=3600
go build -o bin/broker ./cmd/broker && ./bin/broker
```

3. **Ensure the config file is readable by the broker process:**

```bash
ls -la /etc/broker/config
# Should have read permissions for the broker user
```

4. **To use the config file with the broker:**

```bash
export AA_CONFIG_PATH=/etc/broker/config
# Leave AA_ADMIN_SECRET unset or it will override the config file
go build -o bin/broker ./cmd/broker && ./bin/broker
```

5. **Env vars override config file values.** If both `AA_CONFIG_PATH` and individual env vars are set, env vars take precedence.

---

### Broker Restart: All Tokens Invalidated

**Symptom:**

After restarting the broker, all previously issued tokens fail validation:

```json
{
  "type": "urn:agentwrit:error:unauthorized",
  "status": 401,
  "detail": "token verification failed: signature verification failed"
}
```

**Cause:** The broker normally persists its Ed25519 signing key at `AA_SIGNING_KEY_PATH` and reloads it on restart. Tokens only start failing after a restart if the key file is missing, the path points to ephemeral storage, or the broker starts with a different key path.

**Fix:**

This is not expected in a stable deployment. After a restart that changes the signing key:

1. **Agents must re-register.** Any agent holding a token from before the key change will get 401 errors and must go through the registration flow again.

2. **Verify `AA_SIGNING_KEY_PATH`.** Make sure it points to persistent storage and that the key file survives restarts.

3. **Preserve the key file.** Do not delete or rotate the signing key unless you intentionally want all existing tokens to become invalid.

4. **Audit events survive restarts** when `AA_DB_PATH` is configured. The broker reloads all audit events from SQLite on startup, [checks them](#the-saved-audit-log-does-not-check-out) and continues the hash chain from the last one. Verify with `curl http://localhost:8080/v1/health` — the `audit_events_count` field should reflect previously recorded events.

---

### SQLite Database Issues

**Symptom:** The broker exits at startup with `FATAL: init database`.

**Cause:** The broker cannot create or open the SQLite database file at the path specified by `AA_DB_PATH`.

**Fix:**

1. **Check the directory exists and is writable** by the broker process. In Docker, ensure the volume mount target directory exists inside the container.

2. **Check disk space.** SQLite requires free disk to write audit events.

3. **Check file permissions.** The broker process must have read-write access to both the database file and its parent directory (SQLite creates WAL/journal files alongside the main database).

4. **There is no fallback:** the broker does not start without its database. An empty `AA_DB_PATH` means the default `./data.db`.

### A Removal or Revocation Answers 500 or 503

**Symptom:** `awrit app remove` or `awrit revoke` fails with 500 or 503, and the log has `database is locked` or `wait for database`.

**Cause:** The broker's own requests wait for each other, in the order they came, and do not refuse each other. `database is locked` means another program holds the database file: a `sqlite3` session, a backup that copies the live file, or a second broker on the same file. `wait for database` means a request waited 2 seconds and did not get its turn: a write is stuck, or the disk is too slow for the amount of work. If a write is stuck, renewals and releases may hang instead of failing, until that write ends.

**Fix:** Close the other program or repair the disk, then run the same command again until it succeeds. After a 503 the target is already blocked, but only until the broker restarts. After a 500 from `awrit app remove` nothing has been stopped yet.

### Health Says `degraded`

There are two reasons, each with its own number: `audit_unsaved_events` (this section) and `audit_integrity_problems` ([next section](#the-saved-audit-log-does-not-check-out)).

**Symptom:** `GET /v1/health` returns `"status":"degraded"` with `audit_unsaved_events` above 0, and the log has `audit entries are not being saved`.

**Cause:** Writing audit events to the database is failing: another process holds a lock on the file, the disk is full, or the file is not writable. If the log shows `UNIQUE constraint failed: audit_events.id`, an event's id is already taken by a different event (two brokers writing one database, for example).

**Fix:** Repair the database **without stopping the broker**. Held events are retried every second, so a small backlog is written soon after writes work again; a large one or a slow disk takes longer. When all are written the log says `audit entries are saved again` (shown at every log level). A taken id does not clear by itself: nothing behind that event is saved, and a restart loses the held events. Events still held when the broker stops or restarts are lost. See [Audit events that cannot be saved](api.md#audit-events-that-cannot-be-saved).

### The Saved Audit Log Does Not Check Out

**Symptom:** `GET /v1/health` returns `"status":"degraded"` with `audit_integrity_problems` above 0. The broker log has `the saved audit log does not check out`, and every start adds one `audit_log_check_failed` event. The broker works as usual.

**Cause:** At startup the broker found that the events in its database file are not as they were written. The log line says what it found and where first:

| In the log line | Meaning |
|---|---|
| `changed` | This many events do not fit their own hash |
| `missing` | At this many places an event does not link to the one before it: one was removed or replaced |
| `bad_seals` | This many `audit_log_sealed` events do not fit the events before them |

One change can count more than once. `first` lists up to five event ids, in the order of the log: the events at which a problem shows. For `changed` that is the event itself. For `missing` it is the event that does not link: the next one after a removed event, or an event that was itself moved, for example by changing its `id`. For `bad_seals` it is the seal, which can come long after the change.

**One harmless cause, only for `bad_seals`:** you went back to v1.0.0 for a while, on a log with gaps. v1.0.0 can give new events free numbers in front of a seal, which then no longer fits. To look for this, make the copy in step 1 below and list the events that are numbered before a seal but written after it:

```bash
sqlite3 audit-evidence.db "SELECT e.id, e.timestamp, s.id AS seal FROM audit_events s JOIN audit_events e
  ON (length(e.id), e.id) < (length(s.id), s.id) AND julianday(e.timestamp) > julianday(s.timestamp)
  WHERE s.event_type = 'audit_log_sealed' ORDER BY length(e.id), e.id"
```

If it lists nothing, or you never went back, treat the log as changed. If it lists events from the time you ran v1.0.0, compute the seal's hash again without the listed events that use the old rule. [Concepts](concepts.md#component-5-tamper-evident-audit-logging) has the rules for both hashes. If the result is the `sha256` in the seal's `detail`, no event that was sealed has been changed or removed. That does not show who added the events you left out: v1.0.0, or somebody who can change the file. If it is a different hash, treat the log as changed.

**What to do:**

1. **Keep the file as evidence.** If health also shows `audit_unsaved_events` above 0, [fix saving first](api.md#audit-events-that-cannot-be-saved): stopping the broker loses the events it holds. Then stop the broker, copy the database file, and store the copy where nobody can change it. With Docker Compose:

   ```bash
   docker compose stop broker
   docker compose cp broker:/data/data.db ./audit-evidence.db
   ```

2. **List every problem.** The broker log names only the first five events. Start the broker again and check an export, which prints a line for every problem it finds: [Check the Audit Log From Outside](common-tasks.md#check-the-audit-log-from-outside).
3. **Compare it with what you kept.** The broker writes the last event's `last_id` and `last_hash` to its log at every start and clean stop. Take such a line from a copy of the broker log on another machine, or from a backup, and look that event up in the audit log. If its hash is different or the event is gone, the log was rewritten or cut off. If it is the same, `bad_seals` is 0 and no problem is named at or before it, the log up to that event is as it was. For events an earlier version wrote, this holds only if the line is from after the `audit_log_sealed` event: seals need no key, so a later one can be anybody's.
4. **Find out who could write to the file.** It also holds your apps and revocations, so check those too: `awrit app list`, and repeat any revocation you are not sure of.
5. **Start a new log.** The broker stays `degraded` as long as the damaged events are there, and there is no command to accept them. With the broker stopped and the copy safe, remove the events. Apps and revocations stay:

   ```bash
   docker compose run --rm --no-deps --entrypoint sqlite3 broker /data/data.db "DELETE FROM audit_events"
   docker compose start broker
   ```

   Without Docker, run `sqlite3 <AA_DB_PATH> "DELETE FROM audit_events"` instead. The new log starts at `evt-000001`.

**No alarm:** the warning `the part of the audit log an earlier version wrote has gaps` alone is not counted, and health stays `ok`. Early versions could lose an event when a save failed, and could use a number again after a restart. The broker cannot tell such a gap from an event somebody removed before you upgraded.

A log that checks out is not proof that nobody changed it. See [what the chain does not show](concepts.md#what-the-chain-does-not-show).

---

### TLS/mTLS Configuration for Broker

**Symptom:**

Agents fail to connect with TLS errors:

```json
{
  "type": "urn:agentwrit:error:unauthorized",
  "status": 401,
  "detail": "TLS certificate verification failed"
}
```

Or:

```
tls: failed to verify certificate: x509: certificate signed by unknown authority
```

**Cause:** TLS certificate configuration is incorrect or certificates are invalid. Common issues:
- Client does not trust the broker's CA certificate
- Broker's certificate CN/SAN does not match the hostname
- Certificate has expired
- Broker is configured for TLS but clients are connecting via HTTP

**Fix:**

1. **Check broker TLS configuration:**

```bash
# Verify AA_TLS_MODE is set correctly
echo "TLS Mode: $AA_TLS_MODE"  # Should be "none", "tls", or "mtls"
```

2. **If using TLS, verify the broker certificate exists:**

```bash
ls -la $AA_TLS_CERT $AA_TLS_KEY
openssl x509 -in $AA_TLS_CERT -text -noout
```

3. **For mTLS, verify client CA is available:**

```bash
ls -la $AA_TLS_CLIENT_CA
openssl x509 -in $AA_TLS_CLIENT_CA -text -noout
```

4. **When connecting as a client, provide the CA certificate:**

```python
import requests

# For TLS
response = requests.get(
    "https://broker:8080/v1/health",
    verify="/path/to/ca.crt"  # Broker's CA certificate
)

# For mTLS
response = requests.get(
    "https://broker:8080/v1/health",
    verify="/path/to/ca.crt",
    cert=("/path/to/client.crt", "/path/to/client.key")
)
```

5. **In Docker Compose, mount certificates into the broker container:**

```yaml
broker:
  environment:
    - AA_TLS_MODE=tls
    - AA_TLS_CERT=/certs/broker.crt
    - AA_TLS_KEY=/certs/broker.key
    - AA_TLS_CLIENT_CA=/certs/ca.crt  # For mTLS
  volumes:
    - /etc/broker/certs:/certs:ro
```

---

## Prometheus Metrics Reference

The broker exposes metrics at `GET /v1/metrics` in Prometheus format. Use these to monitor health, detect anomalies, and build dashboards.

### Counters

| Metric | Labels | What it measures |
|--------|--------|-----------------|
| `agentwrit_tokens_issued_total` | `scope` | Total tokens issued, by scope |
| `agentwrit_tokens_revoked_total` | `level` | Revocations by level: `token`, `agent`, `task`, `chain` |
| `agentwrit_registrations_total` | `status` | Agent registrations: `success` or `failure` |
| `agentwrit_admin_auth_total` | `status` | Admin auth attempts: `success` or `failure` |
| `agentwrit_launch_tokens_created_total` | — | Launch tokens created by apps |
| `agentwrit_launch_token_reuse_attempts_total` | — | Every refused attempt to use a launch token that was already used |
| `agentwrit_audit_events_total` | `event_type` | Audit events recorded, by type |
| `agentwrit_db_errors_total` | `operation` | Database operation errors |

### Gauges

| Metric | What it measures |
|--------|-----------------|
| `agentwrit_active_agents` | Registrations since the broker started. Never goes down, so it does not show how many agents are active |
| `agentwrit_audit_events_loaded` | Audit events loaded from SQLite at startup (set once) |
| `agentwrit_audit_unsaved_events` | Audit events that could not be saved yet. Above 0 means the trail is not being saved |
| `agentwrit_audit_integrity_problems` | Problems found in the saved audit log at startup. Above 0 means events were changed, removed or added, or a seal no longer fits after going back to v1.0.0. See [The Saved Audit Log Does Not Check Out](#the-saved-audit-log-does-not-check-out) |

### Histograms

| Metric | Labels | What it measures |
|--------|--------|-----------------|
| `agentwrit_audit_write_duration_seconds` | — | Time to persist an audit event to SQLite |

### Key Alerts to Consider

- **`agentwrit_admin_auth_total{status="failure"}` rising** — possible brute-force attempt on the admin secret
- **`agentwrit_registrations_total{status="failure"}` rising** — agents failing to register (expired launch tokens? wrong signatures?)
- **`agentwrit_tokens_revoked_total` spike** — mass revocation event, investigate the cause
- **`agentwrit_db_errors_total` > 0** — database issues, check SQLite file permissions and disk space

---

## What's Next?

| If you want to... | Read this |
|-------------------|-----------|
| Look up endpoint details | [API Reference](api.md) |
| Use the operator CLI | [CLI Reference (awrit)](awrit-reference.md) |
| See the internal architecture | [Architecture](architecture.md) |
| Find where features live in code | [Implementation Map](implementation-map.md) |

---

*Previous: [Scenarios](scenarios.md) · Next: [API Reference](api.md)*
