# API Reference

Complete HTTP API specification for all endpoints.

---

## Overview

AgentWrit exposes a JSON HTTP API. All request and response bodies use `Content-Type: application/json`. The broker listens on port 8080 by default (`AA_PORT`).

Error responses use RFC 7807 `application/problem+json` format. Two answers do not: an unknown path (404) and a wrong method (405) are plain text.

```json
{
  "type": "urn:agentwrit:error:{errType}",
  "title": "HTTP Status Text",
  "status": 400,
  "detail": "human-readable description",
  "instance": "/v1/endpoint",
  "error_code": "specific_code",
  "request_id": "hex-id",
  "hint": "optional guidance"
}
```

In this format the `error_code` field is always present. The `hint` field is optional and present on extended error responses.

All responses include an `X-Request-ID` header. If the client sends `X-Request-ID`, it is propagated; otherwise the broker generates one.

Responses include security headers: `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, and `X-Frame-Options: DENY`. When TLS is enabled (`AA_TLS_MODE=tls` or `mtls`), responses also include `Strict-Transport-Security` (HSTS).

Request bodies are limited to 1 MB on ALL endpoints (enforced by global middleware). A larger body answers 413.

**Error sanitization:** Token validation, renewal, and auth middleware endpoints return generic error messages (e.g., `"token is invalid or expired"`, `"token renewal failed"`, `"token verification failed"`) to prevent leaking internal details to clients.

---

## Rate Limiting

Authentication endpoints are rate-limited to protect against brute-force attacks.

| Endpoint | Rate | Burst | Key | Retry-After |
|----------|------|-------|-----|-------------|
| `POST /v1/admin/auth` | 5 req/s | 10 | Per IP address | 1 second |
| `POST /v1/app/auth` | 10 req/min | 3 | Per `client_id` (falls back to IP) | 60 seconds |

When a rate limit is exceeded, the broker returns `429 Too Many Requests` in RFC 7807 Problem Details format with a `Retry-After` header.

**Production note:** The broker extracts client IP from the `X-Forwarded-For` header. In production, always place the broker behind a reverse proxy that overwrites this header — otherwise clients can spoof their IP to bypass rate limits.

---

## End-to-End Authentication Flows

Launch tokens come only from a registered app. The operator registers the app once, the app signs in, and the app creates launch tokens for its agents within its scope ceiling. The operator route `POST /v1/admin/launch-tokens` was removed in December 2026 and now answers 404.

### The flow

The app manages its own agents within its scope ceiling.

```mermaid
sequenceDiagram
    participant Op as Operator
    participant App as App
    participant BR as Broker
    participant Agent as Agent

    Note over Op,BR: 1. One-time setup: operator registers app
    Op->>BR: POST /v1/admin/apps<br/>{"name", "scopes", "token_ttl"}
    BR-->>Op: {"app_id", "client_id", "client_secret"}

    Note over App,BR: 2. App authenticates
    App->>BR: POST /v1/app/auth<br/>{"client_id", "client_secret"}
    BR-->>App: {"access_token": "app-jwt"}

    Note over App,BR: 3. App creates launch token (app route)
    App->>BR: POST /v1/app/launch-tokens<br/>Bearer: app-jwt<br/>{"agent_name", "orch_id", "task_id",<br/>"allowed_scope", ...}
    BR-->>App: {"launch_token": "64-hex-chars"}

    Note over App,Agent: 4. App delivers launch token to agent

    Note over Agent,BR: 5. Agent registers
    Agent->>BR: GET /v1/challenge
    BR-->>Agent: {"nonce": "64-hex-chars"}
    Agent->>BR: POST /v1/register<br/>{"launch_token", "nonce", "public_key",<br/>"signature", "requested_scope"}
    BR-->>Agent: {"access_token": "agent-jwt", "agent_id"}
```

**Scope ceiling:** The app route (`/v1/app/launch-tokens`) enforces the app's registered scope ceiling — the app can only create launch tokens within the scopes it was registered with. Admin tokens cannot call it (403). There is no operator route for launch tokens.

---

## Authentication Mechanisms

Three mechanisms are used, depending on the endpoint:

1. **None** -- Public endpoints (health, metrics, challenge, token validate). Admin auth and app auth need no token either: they take the credentials in the body
2. **Access token** -- JWT in the `Authorization` header. App and operator tokens use `Authorization: Bearer <token>`. Agent tokens (they name a key, `cnf.jkt`) use `Authorization: DPoP <token>` with a [key proof](#key-proof-dpop-header) where the endpoint requires one. The wrong scheme answers `401` "invalid authorization scheme" and is audited as `token_auth_failed`, not `key_proof_failed`. The `ValMw` middleware verifies signature, checks revocation, and injects claims into context. Where an endpoint below says "Bearer token" and an agent token is used, send it as `DPoP`.
3. **Launch token** -- Passed in the request body field `launch_token` during agent registration. Not a Bearer token.

Some endpoints require specific scopes in addition to a valid Bearer token. These are noted per-endpoint below.

---

## Broker Endpoints

### Public Endpoints (no auth required)

---

#### GET /v1/challenge

Generate a cryptographic nonce for agent registration.

**Auth:** None

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `nonce` | string | 64-character hex nonce |
| `expires_in` | int | TTL in seconds (always 30) |

```bash
curl http://localhost:8080/v1/challenge
```

```json
{
  "nonce": "a1b2c3d4e5f6...64chars",
  "expires_in": 30
}
```

---

#### GET /v1/health

Broker health check.

**Auth:** None

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `status` | string | `"ok"`, or `"degraded"` while `audit_unsaved_events` or `audit_integrity_problems` is above 0. The HTTP status is 200 either way. |
| `version` | string | Broker version (currently `"2.0.0"`) |
| `uptime` | int | Seconds since startup |
| `db_connected` | bool | Whether the broker has its SQLite database open. It does not test that writes work; see `audit_unsaved_events`. |
| `audit_events_count` | int | Total number of audit events in the in-memory log. Useful for verifying persistence — this count should survive broker restarts when `AA_DB_PATH` is configured. |
| `audit_unsaved_events` | int | Audit events held in memory because saving them failed. `0` when all are saved. See [Audit events that cannot be saved](#audit-events-that-cannot-be-saved). |
| `audit_integrity_problems` | int | Problems the broker found in the saved audit log when it started: events that were changed, removed or added, or a seal that no longer fits after going back to v1.0.0. `0` when it checks out. It does not change until the next start. This route is public, so it does not say which events. See [Troubleshooting](troubleshooting.md#the-saved-audit-log-does-not-check-out). |

```bash
curl http://localhost:8080/v1/health
```

```json
{
  "status": "ok",
  "version": "2.0.0",
  "uptime": 42,
  "db_connected": true,
  "audit_events_count": 56,
  "audit_unsaved_events": 0,
  "audit_integrity_problems": 0
}
```

#### Audit events that cannot be saved

If writing an audit event to the database fails (locked, disk full, read-only), the request that caused it is **not** refused. The broker keeps the event in memory and retries, oldest first, on every new event, every second, and at shutdown. A newer event is never written before an older one, so the saved trail has no gap. Once writes work again, a small backlog is saved in about a second; a large one, or a slow disk, takes longer, and requests that record an event wait while each batch of up to 100 is written.

While events are waiting, `status` is `"degraded"`, `audit_unsaved_events` and the `agentwrit_audit_unsaved_events` gauge show how many, and the log has `audit entries are not being saved`. **Events still waiting when the broker stops are lost.** A normal shutdown tries once more, for at most a few seconds, and logs how many are lost; a crash or kill logs nothing more. After the restart the saved trail does not show that events are missing, and their ids are used again by new events, so an id seen before the restart (in a log line or a query result) can name a different event afterwards. Fix the database before restarting the broker.

One event that can never be saved, because its id is already taken by a different event (for example two brokers writing one database), holds back every event behind it. `status` stays `degraded` until the broker is restarted, and the held events are then lost.

---

#### GET /v1/metrics

Prometheus metrics endpoint.

**Auth:** None

Returns Prometheus text exposition format. See [Prometheus Metrics](#prometheus-metrics) for the full metric list.

```bash
curl http://localhost:8080/v1/metrics
```

---

#### POST /v1/token/validate

Verify a token and return its claims. Also checks revocation status.

**Auth:** None

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `token` | string | Yes | JWT string to validate |
| `proof` | string | For agent tokens | The `DPoP` header your service received with the token |
| `method` | string | For agent tokens | Method of the request your service received, for example `GET` |
| `url` | string | For agent tokens | Full URL of that request, built from **your service's own configured address** and the path, never from the `Host` header or anything else the caller controls |

A token with `cnf.jkt` is reported valid only with a proof that is signed by that key, was made for this `method` and `url` (query and fragment are ignored), names this token, is at most 30 seconds old and has not been used. Operator and app tokens need only `token`.

**Response 200 (valid):**

```json
{
  "valid": true,
  "claims": {
    "iss": "https://broker.example.com",
    "sub": "spiffe://agentwrit.local/agent/orch/task/instance",
    "exp": 1707600000,
    "nbf": 1707599700,
    "iat": 1707599700,
    "jti": "a1b2c3d4e5f67890...",
    "scope": ["read:data:*"],
    "task_id": "task-001",
    "orch_id": "my-orchestrator",
    "sid": "9f2c4e7a1b3d5f6081a2b3c4d5e6f708",
    "session_exp": 1707603300,
    "cnf": {"jkt": "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k"},
    "app_id": "app-my-pipeline-a1b2c3"
  }
}
```

`sid` and `session_exp` appear on agent tokens only. `sid` names the agent's session (set at registration, the same on every renewal). `session_exp` is the session's hard end (Unix seconds, registration time + `AA_MAX_SESSION_TTL`): no token of the session is valid after it. Operator, app and delegated tokens carry neither.

`cnf.jkt` names the agent's own key: the RFC 7638 thumbprint (base64url SHA-256) of the Ed25519 public key the agent registered with. It appears on agent tokens only, including delegated ones, where it names the receiving agent's key, not the giver's. Every use of the token needs a proof signed with this key (see [Key proof](#key-proof-dpop-header)). Operator and app tokens carry no `cnf`; agent tokens issued before this field existed carry none either.

`app_id` names the app the agent belongs to, as in the app's own record. It appears on agent tokens only, including renewed and delegated ones, and it is what lets removing an app stop its agents and a task cancel reach one app's task only. Operator and app tokens carry no `app_id` (an app token's `sub` already names the app); agent tokens issued before this field existed carry none either, and renewing one does not add it.

**Response 200 (invalid or revoked):**

```json
{
  "valid": false,
  "error": "token is invalid or expired"
}
```

> **Note:** Error messages are intentionally generic to prevent information leakage. The broker does not distinguish between expired, revoked, malformed, or otherwise invalid tokens in its client-facing error responses.

**Response 200 (proof missing or invalid):**

```json
{
  "valid": false,
  "error": "proof of the agent's key is missing or invalid",
  "error_code": "invalid_key_proof"
}
```

The broker records the reason in the audit trail as `key_proof_failed`; the token is not cancelled.

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing `token` field or malformed JSON |

```bash
# $PROOF and the URL come from the request your service received
curl -X POST http://localhost:8080/v1/token/validate \
  -H "Content-Type: application/json" \
  -d "{\"token\": \"$TOKEN\", \"proof\": \"$PROOF\", \"method\": \"GET\", \"url\": \"https://reports.example.com/data\"}"
```

---

#### POST /v1/admin/auth

Authenticate as an administrator using the shared secret.

**Auth:** None (rate-limited: 5 req/s, burst 10)

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `secret` | string | Yes | The plaintext admin secret (compared against the stored bcrypt hash) |

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `access_token` | string | Admin JWT |
| `expires_in` | int | Seconds until the token expires: 300, unless `AA_ADMIN_TOKEN_TTL` sets another value |
| `token_type` | string | Always `"Bearer"` |

The admin JWT carries scopes: `admin:launch-tokens:*`, `admin:revoke:*`, `admin:audit:*`.

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing `secret` field or malformed JSON |
| 401 | `unauthorized` | Invalid credentials |
| 429 | `rate_limited` | Rate limit exceeded (`Retry-After: 1` header) |

```bash
curl -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d '{"secret": "my-dev-secret"}'
```

```json
{
  "access_token": "eyJ...",
  "expires_in": 300,
  "token_type": "Bearer"
}
```

---

### Agent Endpoints (access token required)

---

#### POST /v1/register

Register an agent via challenge-response. The agent must have obtained a nonce from `GET /v1/challenge` and signed it with its Ed25519 private key.

**Auth:** Launch token (in request body, not Bearer)

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `launch_token` | string | Yes | 64-char hex launch token from an app |
| `nonce` | string | Yes | Nonce from GET /v1/challenge |
| `public_key` | string | Yes | Base64-encoded Ed25519 public key (32 bytes) |
| `signature` | string | Yes | Base64-encoded Ed25519 signature of nonce bytes |
| `orch_id` | string | No | Comes from the launch token. If sent, it must equal the launch token's `orch_id` |
| `task_id` | string | No | Comes from the launch token. If sent, it must equal the launch token's `task_id` |
| `requested_scope` | string[] | Yes | Scopes to request (must be subset of launch token's allowed_scope) |

The app names the orchestrator and task when it creates the launch token. The agent's ID, token and audit entries carry those names.

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `agent_id` | string | SPIFFE ID: `spiffe://{domain}/agent/{orch}/{task}/{instance}` |
| `access_token` | string | EdDSA-signed JWT. Registration starts the agent's session: the token carries a new `sid` and a `session_exp` (now + `AA_MAX_SESSION_TTL`) |
| `expires_in` | int | Token TTL in seconds: the launch token's `max_ttl` (never above the app's `token_ttl`), capped by `AA_MAX_TTL` and by `AA_MAX_SESSION_TTL` (a longer `max_ttl` is shortened to the session end) |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Malformed JSON or missing required fields |
| 401 | `unauthorized` | Invalid/expired/consumed launch token, invalid nonce, bad signature, bad public key. A launch token that was already used, presented again before or after it expired, is also recorded in the audit trail as `launch_token_reused` |
| 403 | `scope_violation` | Requested scope exceeds launch token's allowed scope, or includes an `admin:` or `app:` scope (the launch token is not used up) |
| 403 | `name_mismatch` | `orch_id` or `task_id` was sent and differs from the launch token's. Detail: `"orch_id or task_id differs from the launch token"`. The launch token is not used up |
| 403 | `forbidden` | The launch token's task, or the app that created it, has been [revoked](#post-v1revoke), so the agent's token would never work. Detail: `"the launch token's task or the app that created it has been revoked"`. No token is issued. The launch token is not used up, unless the revocation arrived while the registration was running. Trying again does not help: a revocation is not undone |
| 500 | `internal_error` | Unexpected failure |

A refusal of a good launch token is recorded as `registration_policy_violation`, outcome `denied`, naming the app that made the launch token. Two of the above are not: malformed JSON, because the broker does not read a launch token from it, and 500.

A registration already in progress when the task or app is revoked can still answer 200 just after the revocation has answered. It counts as registered just before the revocation, and its token is refused from its first use.

```bash
curl -X POST http://localhost:8080/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "launch_token": "a1b2c3d4...64chars",
    "nonce": "deadbeef...64chars",
    "public_key": "base64EncodedEd25519PubKey==",
    "signature": "base64EncodedSignatureOfNonceBytes==",
    "requested_scope": ["read:data:*"]
  }'
```

```json
{
  "agent_id": "spiffe://agentwrit.local/agent/my-orchestrator/task-001/a1b2c3d4e5f6",
  "access_token": "eyJ...",
  "expires_in": 300
}
```

---

#### Key proof (DPoP header)

An agent token names the agent's own key (`cnf.jkt`, see [POST /v1/token/validate](#post-v1tokenvalidate)). Using it needs, beside `Authorization: DPoP <token>`, a fresh proof signed with that key in a `DPoP` header: on `POST /v1/token/renew`, `POST /v1/token/release` and `POST /v1/delegate`, and at any outside service, which passes the proof to [validate](#post-v1tokenvalidate). A copied token is refused without the key, within the [limits](#key-proof-limits) below. The proof is an RFC 9449 DPoP proof using Ed25519 only.

The agent keeps the Ed25519 private key it registered with. For each call it builds a compact JWS `header.payload.signature`, each part base64url without padding:

| Part | Content |
|---|---|
| Header | `{"typ":"dpop+jwt","alg":"EdDSA","jwk":{"kty":"OKP","crv":"Ed25519","x":"<base64url public key>"}}` |
| Payload | `{"jti":"<random, 16-128 characters>","htm":"<method of the call>","htu":"<full URL of the call>","iat":<now, Unix seconds>,"ath":"<base64url SHA-256 of the access token>"}` |
| Signature | Ed25519 signature of the ASCII bytes `header.payload` |

The broker accepts a proof only if: there is exactly one `DPoP` header of at most 8192 bytes; `typ` is `dpop+jwt` and `alg` is `EdDSA`; the `jwk` is an Ed25519 public key (no `d`, and not one of a few degenerate keys the broker refuses) whose RFC 7638 thumbprint equals the token's `cnf.jkt`; the signature is valid; `htm` is the request method and `htu` is the address of that request (scheme, host, port and path are compared, with the default port filled in; query and fragment are not); `iat` is at most 30 seconds old and at most 5 seconds ahead of the broker's clock; `ath` matches the access token; and the proof has not been used before. A proof works once (per broker process; forgotten at restart), for one token, on one method and address, for 30 seconds.

**The broker's own address.** On the broker's routes `htu` must be `AA_PUBLIC_URL` (including any path prefix in it) followed by the route. If `AA_PUBLIC_URL` is unset, only a loopback host (`localhost`, `127.0.0.1`, `::1`) with the broker's own scheme (`https` when `AA_TLS_MODE` is `tls` or `mtls`, else `http`) and its listen port `AA_PORT` (default 8080) is accepted, and the broker warns at startup. An agent that reaches the broker by a service name, a domain, a remapped port (for example `AA_HOST_PORT` other than 8080) or a proxy needs it set. Once it is set, only that one address works: `localhost` is then refused. There is no switch to turn the check off.

On the broker's routes every failure answers `401` with the header `WWW-Authenticate: DPoP error="invalid_dpop_proof"` and this body; the token is not cancelled or changed:

```json
{
  "type": "urn:agentwrit:error:unauthorized",
  "title": "Unauthorized",
  "status": 401,
  "detail": "proof of the agent's key is missing or invalid",
  "instance": "/v1/token/renew",
  "error_code": "invalid_key_proof",
  "request_id": "..."
}
```

The reason is recorded in the audit trail as `key_proof_failed`. Tokens without `cnf` (operator and app tokens, and agent tokens issued before key binding) need no proof on release and delegate; such an agent token cannot be renewed.

##### Key proof limits

Key binding stops a copied token from being used without the agent's key. It has these limits:

- **Tokens from before the upgrade.** An agent token issued before key binding names no key. Until it expires it can still be released or delegated without a proof; it cannot be renewed.
- **One broker process.** The list of used proofs is kept in memory. It is cleared when the broker restarts and is not shared between several broker processes, so "works once" holds within one running broker.
- **The body is not signed.** The proof covers the method, the address and the token, not the request body. On `POST /v1/delegate`, the receiving agent and scope in the body are not part of the proof.
- **Proof and token together.** The proof protects against someone who has only the token. Anyone who obtains an unused proof together with its token can use that proof once within its 30 seconds, for the same method and address. Do not log the `DPoP` header, and send it only over TLS.
- **What a service that receives a proof can do.** A dishonest service holds a real token and a proof made for its own address. The broker's routes refuse that proof because it names another address, and it cannot make new ones. It could show the unused pair, within 30 seconds, to anything that accepts a proof for that same method and address. A service that accepts agent tokens must take `url` from its own configuration, and two services must not share an address.
- **One validation per proof.** If a gateway and the backend behind it both call validate for the same request, the second call is refused as a replay. Validate in one place.
- **Services must call validate with the proof.** A service that only checks the token's signature itself gets no protection from key binding.

Building a proof in Python (`cryptography` package):

```python
import base64, hashlib, json, secrets, time
from cryptography.hazmat.primitives import serialization

def b64url(b: bytes) -> str:
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()

def dpop_proof(private_key, method: str, url: str, access_token: str) -> str:
    """private_key: the Ed25519PrivateKey the agent registered with."""
    x = private_key.public_key().public_bytes(
        serialization.Encoding.Raw, serialization.PublicFormat.Raw)
    header = {"typ": "dpop+jwt", "alg": "EdDSA",
              "jwk": {"kty": "OKP", "crv": "Ed25519", "x": b64url(x)}}
    payload = {"jti": secrets.token_hex(16), "htm": method, "htu": url,
               "iat": int(time.time()),
               "ath": b64url(hashlib.sha256(access_token.encode()).digest())}
    signing_input = (b64url(json.dumps(header).encode()) + "." +
                     b64url(json.dumps(payload).encode()))
    return signing_input + "." + b64url(private_key.sign(signing_input.encode()))
```

The examples below use `dpop_proof`, or `$DPOP` for a proof built this way.

---

#### POST /v1/token/renew

Renew an existing token with fresh timestamps and a new JTI. The original token's TTL is preserved — a token issued with 120s TTL renews to 120s, not the broker's DefaultTTL, unless the app's current `token_ttl` is lower. The MaxTTL ceiling still applies. The predecessor token is revoked, and that revocation saved, before the replacement is issued. If the revocation cannot be saved, nothing changes: the broker answers 503, the presented token stays valid, and the caller can retry with a fresh key proof. If the revocation is saved but issuing the replacement then fails, the old token is no longer valid and the agent must register again.

Only agent tokens can be renewed. Operator (admin) and app tokens are refused with 403 and are not revoked; operators and apps sign in again when their token runs out.

The app's limit is checked as it is now, not as it was at registration. If the operator has lowered the app's scope ceiling and the token holds more, renewal is refused with 403; the presented token is not revoked and works until its own end, and the agent registers again within the new limit. If the operator has lowered `token_ttl`, the renewed token is shortened to it. A lifetime shortened this way stays short until the agent registers again, even if the limit is raised.

Renewal stops at the session end. Registration starts a session that ends `AA_MAX_SESSION_TTL` seconds later (default 3600). The renewed token keeps the same `sid` and `session_exp` and never ends after `session_exp`: near the end, `expires_in` is shorter than the original lifetime. Once the presented token already ends at `session_exp`, renewal is refused with 403 and the token keeps working until then. To continue, the agent's app creates a new launch token and the agent registers again, which starts a new session.

**Auth:** `Authorization: DPoP <token>` (validated by `ValMw`) and a [key proof](#key-proof-dpop-header) in the `DPoP` header, signed with the agent's registered key. The renewed token names the same key.

**Request body:** None (token is read from Authorization header)

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `access_token` | string | New JWT with fresh timestamps |
| `expires_in` | int | TTL in seconds: the original lifetime, or less when the app's current `token_ttl` is lower or the session end is closer |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 401 | `unauthorized` | Missing, invalid, expired, or revoked token, or an agent token issued before session ends existed (it has no `session_exp`; it is not revoked and works until its own end, then the agent registers again), or an agent token issued before key binding (it has no `cnf`; same: not revoked, the agent registers again), or the token's app has been removed. Error detail: `"token verification failed"` for an invalid, expired or revoked token, `"token renewal failed"` for the other cases (generic, no internal details leaked). If several copies of one renewal arrive together, one gets the new token and the others get this 401. |
| 401 | `unauthorized`, `error_code` `invalid_key_proof` | The key proof is missing or invalid. Detail: `"proof of the agent's key is missing or invalid"`, header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`. Not revoked; the agent sends a correct proof. |
| 403 | `forbidden` | The agent's session has reached its end: the presented token already ends at `session_exp`. Detail: `"session limit reached; register again"`. No new token is issued and the presented token is not revoked; it works until `session_exp`. Get a new launch token from the app and register again. |
| 403 | `forbidden` | The token is not an agent token (operator or app token). Detail: `"only agent tokens can be renewed"`. No new token is issued and the presented token is not revoked. |
| 403 | `forbidden` | The agent token holds an `admin:` or `app:` scope (only possible for a token issued before that was refused). Detail: `"admin and app permissions cannot be renewed"`. Not revoked; it expires on its own. |
| 403 | `forbidden` | The token was delegated (it has a delegation chain). Detail: `"delegated tokens cannot be renewed"`. Not revoked; it works until its own end. For longer work the delegating agent delegates again. |
| 403 | `scope_violation` | The token's scope is above the app's current limit. Detail: `"the token's scope exceeds the app's current limit; register again"`. Not revoked; it works until its own end. Audited as `token_renewal_failed`, outcome `denied`. |
| 503 | `service_unavailable` | The app's current limit could not be read. Detail: `"the app's current limit could not be checked; retry"`. No new token is issued and the current token is still valid; send the request again with a fresh key proof. |
| 503 | `service_unavailable` | The revocation of the old token could not be saved. Detail: `"cancellation was not saved; retry"`. No new token is issued and the current token is still valid; send the request again with a fresh key proof. |

```bash
# DPOP: a proof for POST http://localhost:8080/v1/token/renew and this token
curl -X POST http://localhost:8080/v1/token/renew \
  -H "Authorization: DPoP eyJ..." \
  -H "DPoP: $DPOP"
```

```json
{
  "access_token": "eyJ...",
  "expires_in": 300
}
```

---

#### POST /v1/delegate

Create a scope-attenuated delegation token for another registered agent. Only agents can delegate: operator and app tokens are refused with 403. Admin and app scopes are never delegated. The new token names the receiving agent's registered key (`cnf.jkt`), not the giver's: only the receiver can release it or hand it on. Nobody can renew it: [renewal](#post-v1tokenrenew) always answers 403 for a delegated token.

**Auth:** `Authorization: DPoP <token>` (validated by `ValMw`) and a [key proof](#key-proof-dpop-header) in the `DPoP` header, checked before the body is read.

```mermaid
sequenceDiagram
    participant A as Agent A (delegator)
    participant BR as Broker
    participant B as Agent B (delegate)

    A->>BR: POST /v1/delegate<br/>DPoP agent-a-token, DPoP: proof (A's key)<br/>{"delegate_to", "scope", "ttl"}
    BR->>BR: Verify token (ValMw)
    BR->>BR: Check key proof against cnf.jkt
    BR->>BR: Check depth < 5
    BR->>BR: ScopeIsSubset(requested, delegator)
    BR->>BR: Verify delegate agent exists
    BR->>BR: Check the new token would not be revoked at once
    BR->>BR: ScopeIsSubset(requested, app's current limit)
    BR->>BR: Sign DelegRecord, compute chain_hash
    BR->>BR: Issue JWT (sub=agentB, attenuated scope, cnf=B's key)
    BR-->>A: {"access_token", "delegation_chain"}
    A->>B: Deliver delegated token
```

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `delegate_to` | string | Yes | SPIFFE ID of the delegate agent |
| `scope` | string[] | Yes | Scopes to grant (must be a subset of the delegator's scope and inside the app's current scope ceiling) |
| `ttl` | int | No | TTL in seconds (default 60). Never more than the delegating token has left, or than the app's current `token_ttl`: a longer request is shortened. |

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `access_token` | string | JWT for the delegate agent |
| `expires_in` | int | The real lifetime in seconds: the requested (or default) `ttl`, shortened if the delegating token ends sooner or the app's current `token_ttl` is lower. A delegated token never ends later than the token that made it, at any depth. |
| `delegation_chain` | DelegRecord[] | Complete chain including new entry |

Each `DelegRecord`:

| Field | Type | Description |
|---|---|---|
| `agent` | string | SPIFFE ID of the delegating agent |
| `scope` | string[] | Scope held at time of delegation |
| `delegated_at` | string | RFC3339 timestamp |
| `signature` | string | Ed25519 hex signature of the record. The broker does not check it later: the signature on the token protects the whole chain |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing `delegate_to` or `scope` |
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 401 | `unauthorized`, `error_code` `invalid_key_proof` | The token names a key and the key proof is missing or invalid (checked before the body). Detail: `"proof of the agent's key is missing or invalid"`, header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`. No token is issued. |
| 403 | `forbidden` | The caller is not an agent (operator or app token). Detail: `"only agents can delegate"`. No token is issued; the attempt is audited as `scope_violation`, outcome `denied`. |
| 403 | `forbidden` | `delegate_to` is the caller itself or an agent already in the caller's delegation chain. Detail: `"an agent cannot delegate to itself or back along its chain"`. Audited as `scope_violation`, outcome `denied`. |
| 403 | `forbidden` | The receiving agent, or its task, has been revoked, so the new token would never work. The caller's side can be the cause only if the caller, its task, its app, or an agent earlier in its delegation chain or that agent's task was revoked while this request was running; before that it gets 401. Detail: `"the receiving agent, its task or the access being handed on has been revoked"`. Only for an agent of the caller's app. No token is issued. Audited as `scope_violation`, outcome `denied`. |
| 403 | `forbidden` | The delegating token has no time left. Detail: `"the delegating token has expired"`. Audited as `token_auth_failed` under the giver, outcome `denied`. |
| 403 | `scope_violation` | Requested scope exceeds delegator's scope, includes an `admin:` or `app:` scope, or depth limit (5) exceeded |
| 403 | `scope_violation` | Requested scope is above the app's current limit, although the delegator's token holds it: the operator lowered the limit after that token was issued. Scope inside the limit can still be delegated. Detail: `"delegated scope exceeds the app's current limit"`. Audited as `delegation_attenuation_violation`, outcome `denied`. |
| 404 | `not_found` | Delegate agent not registered, or not an agent of the caller's app (also a caller registered before a broker restart). Audited as `scope_violation`, outcome `denied`, with the real reason. |
| 500 | `internal_error` | Delegation failed (including a receiving agent whose stored key is not a usable Ed25519 key) |
| 503 | `service_unavailable` | The app's current limit could not be read. Detail: `"the app's current limit could not be checked; retry"`. No token is issued; send the request again with a fresh key proof. Audited as `scope_violation`, outcome `denied`. |

```bash
# DPOP: a proof for POST http://localhost:8080/v1/delegate, signed with the delegator's key
curl -X POST http://localhost:8080/v1/delegate \
  -H "Authorization: DPoP <delegator-token>" \
  -H "DPoP: $DPOP" \
  -H "Content-Type: application/json" \
  -d '{
    "delegate_to": "spiffe://agentwrit.local/agent/orch/task/instance2",
    "scope": ["read:data:*"],
    "ttl": 60
  }'
```

```json
{
  "access_token": "eyJ...",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/orch/task/instance1",
      "scope": ["read:data:*", "write:data:*"],
      "delegated_at": "2026-02-15T12:00:00Z",
      "signature": "a1b2c3..."
    }
  ]
}
```

---

### Admin Endpoints (Bearer + admin scope required)

---

#### POST /v1/app/launch-tokens

Create a launch token for an agent. This is the **app/runtime path** — used during normal application operations. The app can only create launch tokens within its registered scope ceiling.

**Auth:** Bearer token with `app:launch-tokens:*` scope (from `POST /v1/app/auth`)

**Request body:**

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `agent_name` | string | Yes | -- | Name of the agent this token is for |
| `orch_id` | string | Yes | -- | Orchestrator name the agent will carry. 1 to 128 letters, digits, dot, dash or underscore |
| `task_id` | string | Yes | -- | Task name the agent will carry, same format. Task-level revocation targets it, together with the app |
| `allowed_scope` | string[] | Yes | -- | Scope ceiling for the agent |
| `max_ttl` | int | No | 300, or the app's `token_ttl` if that is lower | Longest agent token this launch token can give, in seconds: 1 to the app's `token_ttl`. `0`, a negative value or one above `token_ttl` is refused with 400 |
| `single_use` | bool | No | true | Launch tokens are always single use: consumed by the first successful registration. Only `true` is accepted; `false` is refused with 400. |
| `ttl` | int | No | 30 | Launch token lifetime in seconds, 1 to 30. Omitted or `null` means 30. A value above 30, 0 or negative is refused with 400 (never shortened). |

**Response 201:**

| Field | Type | Description |
|---|---|---|
| `launch_token` | string | 64-character hex token |
| `expires_at` | string | RFC3339 expiration timestamp |
| `policy.allowed_scope` | string[] | Scope ceiling bound to this token |
| `policy.max_ttl` | int | TTL ceiling for issued agent tokens (the value in force, after any cut to the app's `token_ttl`) |

**Scope ceiling enforcement:** The broker checks that `allowed_scope` is a subset of the app's registered scope ceiling. If any requested scope exceeds the ceiling, the request is rejected with 403.

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing `agent_name` or empty `allowed_scope` |
| 400 | `invalid_request` | `orch_id` or `task_id` missing or not one path segment. Detail: `"orch_id and task_id are required: 1 to 128 letters, digits, dot, dash or underscore"` |
| 400 | `invalid_request` | `ttl` outside 1 to 30. Detail: `"ttl must be between 1 and 30 seconds"` |
| 400 | `invalid_request` | `single_use` is `false`. Detail: `"launch tokens are single use; single_use:false is not allowed"` |
| 400 | `invalid_request` | `max_ttl` below 1 or above the app's `token_ttl`. Detail: `"max_ttl must be between 1 and T seconds (the app's token_ttl)"`, where `T` is the app's `token_ttl` |
| 400 | `invalid_request` | The app has no token lifetime stored (only possible with an out-of-range `AA_APP_TOKEN_TTL`). Detail: `"this app has no token lifetime set; the operator must set token_ttl"` |
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `app:launch-tokens:*` scope, or the caller is not an app |
| 403 | `forbidden` | Requested scopes exceed app's scope ceiling |
| 403 | `forbidden` | The app has no record, or it could not be looked up. Detail: `"app not found"`. The audit entry says which |
| 403 | `forbidden` | `allowed_scope` includes an `admin:` or `app:` scope, even if the app's stored ceiling holds it. Detail: `"admin and app permissions cannot be given to agents"` |
| 500 | `internal_error` | Token creation failed |

When the request itself is refused, the entry has `agent_id` `app:<app_id>`: `scope_ceiling_exceeded` when it is beyond the ceiling, otherwise `launch_token_denied`. A token that is invalid, revoked or lacks the permission is recorded as on every other route (`token_auth_failed`, `token_revoked_access`, `scope_violation`). A body over 1 MB is not recorded.

```bash
curl -X POST http://localhost:8080/v1/app/launch-tokens \
  -H "Authorization: Bearer <app-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_name": "data-reader",
    "orch_id": "my-orchestrator",
    "task_id": "task-001",
    "allowed_scope": ["read:data:*"],
    "max_ttl": 300,
    "ttl": 30
  }'
```

> **Note:** Admin tokens cannot call this endpoint (403). The operator registers an app (`POST /v1/admin/apps`) and the app creates launch tokens. `POST /v1/admin/launch-tokens` was removed and answers 404.

---

#### POST /v1/revoke

Revoke tokens at one of four levels.

An `agent` cancel reaches further than the agent's own tokens: every token handed on through that agent with `/v1/delegate` is cancelled too, at any depth. In a chain A → B → C, cancelling B stops B's and C's handed-on tokens; A's keeps working, and so does any token C got another way. It holds after a broker restart. A `token` cancel stops only that one token, not tokens handed on from it.

The `agent` level also takes an app, written `app:<app_id>`: it stops the app's own tokens, every agent of that app and everything those agents handed on. This is the entry the broker saves when an app is removed. Used directly, it cannot be undone and the app stays registered but every token it gets is refused and its agents cannot register, so remove the app instead.

A `task` cancel names the app as well as the task (`app_id`), because apps choose their own task names and two apps can use the same one. It stops every token of that app's agents on the task, and every token whose access passed through one of them, as giver or receiver, at any depth. If A (task-a) hands access to B (task-b), a cancel of either task stops the handed-on token. A cancel of task-b leaves A's own token and what A handed to other agents working. It holds after a broker restart. Nobody can hand access to an agent whose task is revoked (403, see [POST /v1/delegate](#post-v1delegate)), and no new agent of that app can register on the task (403, see [POST /v1/register](#post-v1register)). The app can still create launch tokens for it, but they cannot be used; give new work a new `task_id`. Another app's task of the same name keeps working. Two cases reach further, because the app is not known:

- A task cancel saved before `app_id` was required names no app. It keeps stopping that task name in every app, and no app's agents can register on it.
- An agent token issued before tokens carried `app_id` names no app. Any app's cancel of its task name stops it.

A removed app is accepted. An app the broker never had answers 404 and nothing is cancelled. If the broker cannot look the app up because of a database problem, it goes ahead with the cancel and writes a warning to its log, so check the `app_id` in the answer.

If the database was replaced, or restored from before the app was registered, while the signing key was kept, the app's agents still hold working tokens but the broker does not know the app. A `task` cancel then answers 404 and stops those agents only until the broker restarts. Cancel them by their agent ID (`level: "agent"`) instead: that is saved and lasts.

A `chain` cancel stops the tree that starts at the target agent's own access: that agent's own token and every token whose delegation chain starts with it. Other agents' own registration tokens keep working, and so does a token the target was handed by another agent. If the target is in the middle of a chain A → B → C (cancel B), only B's own registration token and what B handed on from it are stopped; what A handed to B, and what B passed to C from that, keep working. To stop those, use `agent`, which covers everything `chain` covers and more.

**A mistyped name also answers 200.** The broker saves a cancel for any `target` and does not check that such a token, agent or task exists. The only name it checks is `app_id`. After a cancel with a wrong name the real agent keeps working, so copy the name from the audit trail and [check that the cancel hit the right agent](common-tasks.md#check-that-a-cancel-hit-the-right-agent). Cancelling something twice also answers 200.

**Auth:** Bearer token with `admin:revoke:*` scope

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `level` | string | Yes | One of: `token`, `agent`, `task`, `chain` |
| `target` | string | Yes | JTI (`token`), SPIFFE ID or `app:<app_id>` (`agent`), task ID (`task`), or root delegator agent ID (`chain`) |
| `app_id` | string | For `task` only | The app whose task to cancel. Required for level `task`, refused with 400 for the other levels |

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `revoked` | bool | Always `true`: the cancel was saved. It does not say that the target exists |
| `level` | string | The revocation level applied |
| `target` | string | The revocation target |
| `app_id` | string | The app whose task was cancelled (level `task` only) |
| `count` | int | Always `1`: one cancel was saved. It is not a number of tokens |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing level/target, or invalid revocation level |
| 400 | `invalid_request` | Level `task` without `app_id`. Detail: `"app_id is required for level task: name the app whose task to revoke"`. Nothing is cancelled |
| 400 | `invalid_request` | `app_id` with another level. Detail: `"app_id is only for level task; remove it to revoke at this level"`. Nothing is cancelled |
| 404 | `not_found` | The broker never had an app with this `app_id`. Detail: `"app not found; nothing was revoked"` |
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `admin:revoke:*` scope, or the caller is not the operator |
| 500 | `internal_error` | Revocation failed |
| 503 | `service_unavailable` | The cancellation could not be saved to the database. Detail: `"cancellation was not saved; retry"`. The token is blocked until the broker restarts but the cancel is not permanent: retry until you get 200. |

```bash
curl -X POST http://localhost:8080/v1/revoke \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"level": "token", "target": "a1b2c3d4e5f67890..."}'
```

```json
{
  "revoked": true,
  "level": "token",
  "target": "a1b2c3d4e5f67890...",
  "count": 1
}
```

Cancelling a task:

```bash
curl -X POST http://localhost:8080/v1/revoke \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"level": "task", "app_id": "app-my-pipeline-a1b2c3", "target": "task-001"}'
```

```json
{
  "revoked": true,
  "level": "task",
  "target": "task-001",
  "app_id": "app-my-pipeline-a1b2c3",
  "count": 1
}
```

---

#### GET /v1/audit/events

Query the hash-chained audit trail with filters and pagination.

**Auth:** Bearer token with `admin:audit:*` scope

**Query parameters:**

| Parameter | Type | Default | Description |
|---|---|---|---|
| `agent_id` | string | -- | Filter by agent SPIFFE ID, or `app:<app_id>` for the refusals recorded against one app, including renewals and delegations of its agents refused because of the app's current limit. An agent's ID also finds the `delegation_created` events in which it is the giver |
| `task_id` | string | -- | Filter by task ID. Also finds the `token_revoked_access` events that name this task in `canceled_tasks` |
| `event_type` | string | -- | Filter by event type |
| `outcome` | string | -- | Filter by outcome (e.g. `success`, `denied`) |
| `since` | string | -- | RFC3339 timestamp lower bound |
| `until` | string | -- | RFC3339 timestamp upper bound |
| `limit` | int | 100 | Max events to return (max 1000) |
| `offset` | int | 0 | Pagination offset |

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `events` | AuditEvent[] | Array of audit events |
| `total` | int | Total matching events (before pagination) |
| `offset` | int | Applied offset |
| `limit` | int | Applied limit |

Each `AuditEvent`:

| Field | Type | Description |
|---|---|---|
| `id` | string | Sequential ID (`evt-000001`) |
| `timestamp` | string | RFC3339 timestamp |
| `event_type` | string | What happened. All event types are listed in [Concepts](concepts.md#component-5-tamper-evident-audit-logging) |
| `agent_id` | string | Agent SPIFFE ID. For a refusal before an agent has one: `app:<app_id>`, or `admin` for the operator. `launch_token_reused` and `app_auth_failed` leave it empty and name the app or client in the detail |
| `task_id` | string | Task ID (if applicable) |
| `orch_id` | string | Orchestration ID (if applicable) |
| `detail` | string | Human-readable description. Values after the words `secret`, `password`, `token_value` and `private_key` are masked; other personal data is not recognized. Values the caller chose may appear in quotes, see below |
| `resource` | string | Target resource path (e.g. API endpoint) |
| `outcome` | string | Event outcome: `success` or `denied` |
| `deleg_depth` | int | Delegation chain depth (0 = direct) |
| `deleg_chain_hash` | string | SHA-256 hash of the delegation chain |
| `bytes_transferred` | int | Bytes transferred (for metered operations) |
| `hash` | string | SHA-256 hex hash of this event's other fields. See [how it is computed](concepts.md#component-5-tamper-evident-audit-logging) |
| `prev_hash` | string | SHA-256 hex hash of the previous event |

**Caller-chosen text.** A name, permission, client id, revoke target, delegation target or request path is written as it is when it holds only letters, digits and `. _ - : / * @` and does not end in `:`. Otherwise it is written as a quoted ASCII string with backslash escapes (for example `agent="data reader"`), so that it cannot be read as part of the broker's own words. Treat everything between the quotes as the caller's text. A refused reserved permission (`reserved=`, `reserved permission`) is always quoted. Unprintable characters and invalid UTF-8 in any text field are written as escapes. Events saved by earlier versions are not rewritten.

**Permissions are not hidden.** A list of permissions is stored as written when every entry in it is a well-formed `action:resource:identifier`, even if a permission holds a word such as `secret` or `password`, so the list shows everything that was granted or asked for. Never put a password or key inside a permission: it is readable in the audit log, in the token and in the app record. A list holding anything that is not a well-formed permission (possible only in a refused request) is still masked from the separator after such a word to the end of that list.

The event types span the lifecycle events (`admin_auth`, `agent_registered`, `token_issued`, `token_revoked`, `token_renewed`, `delegation_created`, etc.), the app-management events (`app_registered`, `app_authenticated`, `app_updated`, …), and the enforcement audit events below:

| Event Type | Description |
|---|---|
| `token_auth_failed` | Bad signature, expired, or malformed JWT presented, or a delegation whose giver's token ran out during the request. A valid token sent with the wrong authorization scheme or for the wrong audience is recorded here too, and only then does the detail name the token (`jti=…`) |
| `delegation_created` | An agent handed access to another. One event per hand-off, filed under the receiver (`agent_id`) and the task that started the chain (`task_id`); a search by the giver finds it too. Detail: `delegation from <giver> to <receiver> scope=[…] depth=N requested_ttl=S ttl=S giver_task=T receiver_task=T jti=J giver_jti=J`. `requested_ttl` is the number of seconds asked for (0: none was asked for, so the default applied), `ttl` the number given. `ttl` is lower when the giver's token ended sooner or the broker's limit is lower. `jti` is the ID of the new token: revoke at level `token` with it to stop just that token. `giver_jti` is the ID of the token it was made from. Events saved by earlier versions end at `depth=N` and are found by the giver as well |
| `token_revoked_access` | Revoked token used on an authenticated endpoint; names the token's subject, task and orchestrator, and the token itself (`jti=…`). When a cancelled task covers the token, the detail ends with `canceled_tasks=[…]`, every such task. For access that was handed on, that can be another task than `task_id`; a search for either finds the event. Events saved by earlier versions have neither the token's ID nor this list. The caller only sees 401. A retried release produces the same event, so check the path and timing before treating it as theft |
| `scope_violation` | Token lacks required scope for endpoint |
| `delegation_attenuation_violation` | Delegation attempted to widen scope, or asked for scope above the app's current limit. In the second case the detail is `delegation refused \| caller=<giver> \| target=<receiver> \| scope exceeds the app's current limit \| requested=[…] \| app_limit=[…] \| app_id=<app> \| jti=<giver's token ID>` |
| `token_released` | Agent voluntarily surrendered its credential |
| `registration_policy_violation` | `POST /v1/register` was refused although the launch token was good: too much scope, an `admin:` or `app:` scope, another task's name, a removed or narrowed app, a revoked task or app, a missing field, or a nonce, key or signature that was not accepted. `agent_id` is `app:<app_id>`, the app that made the launch token, and the detail ends with `app_id=…`. A refused registration leaves no `agent_registered` or `token_issued` event. Malformed JSON, and a launch token the broker does not know or that expired unused, are not recorded |
| `launch_token_denied` | `POST /v1/app/launch-tokens` was refused. `agent_id` is `app:<app_id>`. A request beyond the app's scope ceiling is `scope_ceiling_exceeded` instead |
| `app_registration_denied` | `POST /v1/admin/apps` was refused with 400. The detail holds the app name as sent, the operator and the reason (`app=… created_by=… reason=…`), and the scopes when they are the reason |
| `app_update_denied` | `PUT /v1/admin/apps/{id}` was refused with 400 or 404 (`app_id=… updated_by=… reason=…`). `scopes` and `token_ttl` are saved one after the other, so one request can leave `app_updated` for the scopes and `app_update_denied` for the lifetime |
| `token_renewed` | An agent's token was replaced. Detail: `token renewed for agent=<id> new_jti=<new token ID> sid=<session ID> old_jti=<replaced token ID>` |
| `token_renewal_failed` | A renewal was refused; the detail gives the owner, the reason and the token that was tried (`jti=…`), outcome `denied`. When the app was removed, its record could not be read, or the token's scope is above its current limit, the detail also gives the app (`app_id=…`). Only for scope above the limit does it give what the token holds (`requested=[…]`) and the limit (`app_limit=[…]`). A renewal can also be refused as `token_auth_failed`, `token_revoked_access` or `key_proof_failed` |
| `key_proof_failed` | Renew, release or delegate of a token that names a key, or a check of one at `POST /v1/token/validate`, was refused because the key proof was missing or invalid (outcome `denied`, `resource` = the route). Detail: `key proof refused \| route=<path> \| reason=<word> \| jti=<token ID>`, the word one of `missing`, `malformed`, `wrong_key`, `bad_signature`, `wrong_route`, `stale`, `wrong_token`, `replayed`. It never holds the token, the proof, the key or its thumbprint |
| `launch_token_reused` | A launch token that was already used was presented again at `POST /v1/register` (outcome `denied`). The detail names the app the launch token belonged to and when it was first used (`app_id=… first_used_at=… suppressed=…`); it never holds the launch token or text sent by the caller. The first reuse of a launch token is always recorded; after that, at most one entry per launch token per 60 seconds, and `suppressed` counts the reuses not recorded since the previous entry. Reuses in the last minute appear only if another reuse of that launch token follows, so every attempt, recorded or not, is also counted in the metric `agentwrit_launch_token_reuse_attempts_total`: alert on that. A launch token that was never valid, or that expired unused, is not recorded. Launch tokens are kept in memory only, so after a broker restart an old launch token is unknown and its reuse is not recorded |

**Reading or checking the whole log.** Without filters, raise `offset` by `limit` until you have `total` events of the first answer; new events are only added at the end. `awrit audit export` does this. To check that no event was changed or removed, see [Check the Audit Log From Outside](common-tasks.md#check-the-audit-log-from-outside). A filtered answer cannot be checked.

**After an upgrade.** `audit_log_sealed` is written by the broker itself, at the first start on a log that an earlier version wrote. It covers the events before it, so that a later change to one of them can be found. A new log has none. See [the seal](concepts.md#component-5-tamper-evident-audit-logging).

**When the log does not check out.** At each start with problems in the saved log the broker writes one `audit_log_check_failed`. Detail: `changed=<n> missing=<n> bad_seals=<n> first=<id>`, with the `id` of the first event where it found something, in quotes if that is not an id the broker writes. It has no `outcome`. See [Troubleshooting](troubleshooting.md#the-saved-audit-log-does-not-check-out).

**Following an agent through its renewals.** A `jti` is a token's ID. It is not the token and cannot be used as one. `token_issued` gives the first token's `jti=`. Each `token_renewed` gives the replaced token as `old_jti=` and the new one as `new_jti=`, so every `old_jti` is the `jti` or `new_jti` of an earlier event. `sid=` is the same in all of them. A token handed on by another agent starts at `delegation_created` instead and is never renewed. Renewals saved by versions before this had no `old_jti`. See [the awrit reference](awrit-reference.md#follow-one-agent-through-its-renewals) for the command.

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `admin:audit:*` scope, or the caller is not the operator |

```bash
curl "http://localhost:8080/v1/audit/events?event_type=agent_registered&limit=10" \
  -H "Authorization: Bearer <admin-token>"
```

```json
{
  "events": [
    {
      "id": "evt-000001",
      "timestamp": "2026-02-15T12:00:00Z",
      "event_type": "agent_registered",
      "agent_id": "spiffe://agentwrit.local/agent/orch/task/instance",
      "task_id": "task-001",
      "orch_id": "my-orchestrator",
      "detail": "Agent registered with scope [read:data:*]",
      "hash": "abc123...",
      "prev_hash": "0000000000000000000000000000000000000000000000000000000000000000"
    }
  ],
  "total": 1,
  "offset": 0,
  "limit": 10
}
```

---

### App Management Endpoints (Bearer + `admin:launch-tokens:*` scope)

All app management endpoints require a Bearer token with `admin:launch-tokens:*` scope.

---

#### POST /v1/admin/apps

Register a new application. The broker generates a `client_id` and `client_secret` automatically.

**Auth:** Bearer token with `admin:launch-tokens:*` scope

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `name` | string | Yes | Application name |
| `scopes` | string[] | Yes | Scope ceiling for this app's tokens |
| `token_ttl` | int | No | Lifetime of the app's own token in seconds, 60 to 86400, and the longest agent token the app can create (default: `AA_APP_TOKEN_TTL`, typically 1800) |

**Response 201:**

| Field | Type | Description |
|---|---|---|
| `app_id` | string | Application ID, for example `app-my-pipeline-a1b2c3` |
| `client_id` | string | Generated client identifier |
| `client_secret` | string | Generated secret (**returned only once**) |
| `scopes` | string[] | Scope ceiling |
| `token_ttl` | int | Configured token TTL in seconds |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing `name` or `scopes` |
| 400 | `invalid_request` | `scopes` includes an `admin:` or `app:` scope. Detail: `"admin and app permissions cannot be in an app's limit"`. Nothing is saved. |
| 400 | `invalid_ttl` | `token_ttl` is outside 60 to 86400 |
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `admin:launch-tokens:*` scope, or the caller is not the operator |

```bash
curl -X POST http://localhost:8080/v1/admin/apps \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"name": "my-app", "scopes": ["read:data:*"], "token_ttl": 1800}'
```

Every 400 is recorded as `app_registration_denied`.

---

#### GET /v1/admin/apps

List all registered applications. Returns all apps (no pagination).

**Auth:** Bearer token with `admin:launch-tokens:*` scope

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `apps` | App[] | Array of application objects |
| `total` | int | Total application count |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `admin:launch-tokens:*` scope, or the caller is not the operator |

```bash
curl http://localhost:8080/v1/admin/apps \
  -H "Authorization: Bearer <admin-token>"
```

---

#### GET /v1/admin/apps/{id}

Get details of a specific application (without `client_secret`).

**Auth:** Bearer token with `admin:launch-tokens:*` scope

**Response 200:** Application object with all fields except `client_secret`.

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `admin:launch-tokens:*` scope, or the caller is not the operator |
| 404 | `not_found` | Application not found |

```bash
curl http://localhost:8080/v1/admin/apps/{id} \
  -H "Authorization: Bearer <admin-token>"
```

---

#### PUT /v1/admin/apps/{id}

Update an application's scope ceiling or token TTL.

**Auth:** Bearer token with `admin:launch-tokens:*` scope

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `scopes` | string[] | No | New scope ceiling |
| `token_ttl` | int | No | New lifetime in seconds, 60 to 86400, for the app's own token and as the ceiling for its agent tokens. A lower value also shortens agent tokens from launch tokens already made, and the next token of every running agent |

A narrowed limit also binds launch tokens the app already made: `/v1/register` refuses a request outside the current limit with 403 `scope_violation`, leaving the launch token unused. If the limit changes while a registration is running, the registration is either refused, which can use the launch token up, or counts as made before the change.

Agents already registered are held to the new limit the next time they renew or delegate. A token that holds more than the new scope ceiling cannot be renewed, and only scope inside the ceiling can be delegated, both 403 `scope_violation`. A longer lifetime is shortened to the new `token_ttl`. Tokens already issued are not revoked: each works until its own end. To stop an agent sooner, [revoke](#post-v1revoke) it. A raised limit does not widen tokens already issued; the agent registers again. Agent tokens issued before the `app_id` claim existed name no app, so their renewal is not checked; they end at their session end at the latest.

**Response 200:** Updated application object.

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Malformed request |
| 400 | `invalid_request` | `scopes` includes an `admin:` or `app:` scope. Detail: `"admin and app permissions cannot be in an app's limit"`. The stored ceiling is unchanged. |
| 400 | `invalid_ttl` | `token_ttl` is outside 60 to 86400 |
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `admin:launch-tokens:*` scope, or the caller is not the operator |
| 404 | `not_found` | Application not found |

```bash
curl -X PUT http://localhost:8080/v1/admin/apps/{id} \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{"scopes": ["read:data:*", "write:data:reports"], "token_ttl": 3600}'
```

Every 400 and 404 is recorded as `app_update_denied`.

---

#### DELETE /v1/admin/apps/{id}

Deregister an application.

The app can no longer sign in. Every token the app holds is revoked (it answers 401 and validates as not valid), and launch tokens it created but no agent has used are refused at `/v1/register` with 401.

Every agent the app registered is stopped at once, together with everything those agents handed on by delegation: their tokens answer 401 and validate as not valid, so they can no longer renew or delegate. Work in progress stops. It holds after a broker restart. Other apps' agents are not affected.

**Limit:** agent tokens issued before the broker version that added the `app_id` claim do not name their app, so removing the app does not stop them. They end at their session end at the latest; revoke such an agent by its ID (`level: "agent"`) to stop it sooner.

**Auth:** Bearer token with `admin:launch-tokens:*` scope

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `app_id` | string | Application ID |
| `status` | string | Always `"inactive"` |
| `deregistered_at` | string | RFC3339 deregistration timestamp |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 403 | `insufficient_scope` | Token lacks `admin:launch-tokens:*` scope, or the caller is not the operator |
| 404 | `not_found` | Application not found |
| 500 | `internal_error` | The database could not be read or written before anything was stopped; the app is still active. Send the request again |
| 503 | `revocation_not_saved` | The app was removed, and its tokens and agents are blocked until the broker restarts, but the cancel was not saved; send the request again until you get 200 |

```bash
curl -X DELETE http://localhost:8080/v1/admin/apps/{id} \
  -H "Authorization: Bearer <admin-token>"
```

---

#### POST /v1/app/auth

Authenticate as an application using client credentials.

**Auth:** None (rate-limited: 10 req/min per client_id, burst 3)

**Request body:**

| Field | Type | Required | Description |
|---|---|---|---|
| `client_id` | string | Yes | Application client ID |
| `client_secret` | string | Yes | Application client secret |

**Response 200:**

| Field | Type | Description |
|---|---|---|
| `access_token` | string | App JWT (TTL = app's configured `token_ttl`, default 1800s; the same value caps the app's agent tokens) |
| `expires_in` | int | Token lifetime in seconds |
| `token_type` | string | Always `"Bearer"` |
| `scopes` | string[] | Fixed operational scopes: `["app:launch-tokens:*", "app:agents:*", "app:audit:read"]` |

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing `client_id` or `client_secret` |
| 401 | `unauthorized` | Invalid credentials |
| 429 | `rate_limited` | Rate limit exceeded |

```bash
curl -X POST http://localhost:8080/v1/app/auth \
  -H "Content-Type: application/json" \
  -d '{"client_id": "app-001", "client_secret": "secret..."}'
```

```json
{
  "access_token": "eyJ...",
  "expires_in": 1800,
  "token_type": "Bearer",
  "scopes": ["app:launch-tokens:*", "app:agents:*", "app:audit:read"]
}
```

---

#### POST /v1/token/release

Agent self-revocation. An authenticated agent surrenders its credential by revoking its own token's JTI. This is a task-completion signal — the agent is done and no longer needs its token.

**Auth:** Bearer token (any valid token — no admin scope required). An agent token that names a key (`cnf.jkt`) also needs a [key proof](#key-proof-dpop-header) in the `DPoP` header, signed with that key, so a copied token cannot be used to cancel the agent's work. Operator and app tokens, and agent tokens issued before key binding, are released without a proof.

**Request body:** None (the token in the Authorization header identifies the token to release)

**Response 204:** No Content (success)

**Error responses:**

| Status | Type | Condition |
|---|---|---|
| 401 | `unauthorized` | Missing or invalid Bearer token |
| 401 | `unauthorized`, `error_code` `invalid_key_proof` | The token names a key and the key proof is missing or invalid. Detail: `"proof of the agent's key is missing or invalid"`, header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`. The token is not released. |
| 401 | `unauthorized` | The broker does not accept the token: already released, revoked, expired, malformed or issued by another broker. Detail: `"token verification failed"` |
| 503 | `service_unavailable` | The release could not be saved to the database. Detail: `"cancellation was not saved; retry"`. The token is still valid; release it again until you get 204, for a token that names a key with a fresh key proof each time. |

**Retrying a release:** releasing an already-released token returns 401 `"token verification failed"`, the same answer as for any token the broker does not accept. Each retry before the token expires is recorded as `token_revoked_access`. The `awrit` CLI reports that there is nothing to release and exits 0; it cannot tell this apart from a token this broker never issued, so check which broker you are calling.

**Audit event:** `token_released` with the agent's SPIFFE ID and JTI.

```bash
# DPOP: a proof for POST http://localhost:8080/v1/token/release and this token
curl -X POST http://localhost:8080/v1/token/release \
  -H "Authorization: DPoP eyJ..." \
  -H "DPoP: $DPOP"
```

---

## Configuration

### Config File

The broker reads configuration from a config file and environment variables. Environment variables always override config file values.

**Config file location priority:**

1. `AA_CONFIG_PATH` environment variable (explicit path)
2. `/etc/broker/config` (system-wide)
3. `~/.broker/config` (user-local)

**Config file format:** Simple KEY=VALUE, one per line. Comments (`#`) and blank lines are ignored.

```
# AgentWrit Configuration
MODE=production
ADMIN_SECRET=$2a$12$...bcrypt-hash...
```

**Supported keys:**

| Key | Description |
|---|---|
| `MODE` | `development` or `production` (default: `development`) |
| `ADMIN_SECRET` | Admin secret — plaintext (dev) or bcrypt hash (prod) |

### `awrit init`

Generate a secure admin secret and write a config file:

```bash
# Development mode: plaintext secret stored in config
awrit init --mode=dev

# Production mode: only bcrypt hash stored, plaintext shown once
awrit init --mode=prod

# Custom config path
awrit init --mode=prod --config-path=/etc/broker/config

# Overwrite existing config
awrit init --mode=dev --force
```

### Admin Secret Handling

- **Development mode:** Plaintext secret stored in config file. Bcrypt hash derived at broker startup.
- **Production mode:** Only the bcrypt hash is stored. The plaintext is shown once during `awrit init` and never saved to disk.
- **Environment variable:** `AA_ADMIN_SECRET` continues to work (backward compatible). If set, it overrides the config file value.
- **Authentication:** `POST /v1/admin/auth` always uses `bcrypt.CompareHashAndPassword` regardless of mode.

---

## Scope System

### Format

Scopes follow a three-part colon-separated format:

```
action:resource:identifier
```

Examples:
- `read:data:*` -- Read any data resource
- `write:data:customer-123` -- Write to a specific data resource
- `admin:revoke:*` -- Admin revocation on any target
- `admin:launch-tokens:*` -- App registration and management (the name is historical; the operator no longer creates launch tokens)
- `admin:audit:*` -- Admin audit access
- `app:launch-tokens:*` -- App-issued launch token management

### Wildcard Rules

A `*` in the identifier position of an allowed scope covers any specific identifier in a requested scope:

- `read:data:*` covers `read:data:customer-123` (wildcard covers specific)
- `read:data:customer-123` does NOT cover `read:data:*` (specific does not cover wildcard)
- Action and resource parts must match exactly

### Attenuation

Scopes can never expand — same or narrower, never wider. This is enforced at these points:

1. **Launch token:** `allowed_scope` must be a subset of the app's scope ceiling
2. **Registration:** `requested_scope` must be a subset of `launch_token.allowed_scope` and of the app's current scope ceiling
3. **Delegation:** the requested `scope` must be a subset of the delegator's scope and of the app's current scope ceiling
4. **Renewal:** the token's scope must be a subset of the app's current scope ceiling

---

## JWT Claims

All tokens issued by AgentWrit use EdDSA (Ed25519) signing with compact JWT serialization.

### TknClaims Fields

| Field | JSON Key | Type | Description |
|---|---|---|---|
| `Iss` | `iss` | string | Value of `AA_ISSUER`; empty string if unset (issuer validation skipped) |
| `Sub` | `sub` | string | SPIFFE agent ID, `"admin"`, or `"app:{internal_app_id}"` |
| `Aud` | `aud` | string[] | Value of `AA_AUDIENCE`; omitted if unset. The broker's own routes that need a token check it when it is set; a service should compare it with that value in the claims it gets from validate |
| `Exp` | `exp` | int64 | Expiration timestamp (Unix seconds) |
| `Nbf` | `nbf` | int64 | Not-before timestamp (Unix seconds) |
| `Iat` | `iat` | int64 | Issued-at timestamp (Unix seconds) |
| `Jti` | `jti` | string | Unique token ID (32 hex chars from 16 random bytes) |
| `Sid` | `sid` | string | Agent session ID, set at registration and kept on renewal (agent tokens only; optional) |
| `SessionExp` | `session_exp` | int64 | Session hard end (Unix seconds); no token of the session is valid after it (agent tokens only; optional) |
| `Scope` | `scope` | string[] | Granted scopes |
| `TaskId` | `task_id` | string | Task identifier (optional) |
| `OrchId` | `orch_id` | string | Orchestration identifier (optional) |
| `DelegChain` | `delegation_chain` | DelegRecord[] | Delegation provenance chain (optional) |
| `ChainHash` | `chain_hash` | string | SHA-256 hex hash of delegation chain (optional) |
| `Cnf` | `cnf` | object | `{"jkt": "<thumbprint>"}`: RFC 7638 thumbprint of the key the token is bound to (agent tokens only, including delegated ones, where it names the receiver's key; optional) |
| `AppId` | `app_id` | string | App the agent belongs to (agent tokens only, including renewed and delegated ones; optional) |

### Token Format

```
base64url({"alg":"EdDSA","typ":"JWT"}).base64url(claims).base64url(ed25519_signature)
```

---

## Error Reference

### RFC 7807 Error Types

| Error Type | Status | Description |
|---|---|---|
| `invalid_request` | 400 | Malformed JSON, missing required fields, invalid scope format, invalid TTL |
| `unauthorized` | 401 | Bad credentials, invalid/expired/consumed token or launch token. With `error_code` `invalid_key_proof` and header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`: the [key proof](#key-proof-dpop-header) on renew, release or delegate is missing or invalid |
| `scope_violation` | 403 | Requested scope exceeds allowed scope |
| `name_mismatch` | 403 | `orch_id` or `task_id` sent at registration differs from the launch token's |
| `insufficient_scope` | 403 | Bearer token lacks required scope for endpoint |
| `not_found` | 404 | Agent or resource not found |
| `internal_error` | 500 | Unexpected server failure |

### Extended Error Codes (App Endpoints)

| Error Code | Status | Description |
|---|---|---|
| `invalid_request` | 400 | Missing or malformed fields |
| `unauthorized` | 401 | Invalid or missing credentials |
| `insufficient_scope` | 403 | Caller token lacks required scope |
| `conflict` | 409 | Resource already exists (e.g., duplicate client_id) |
| `not_found` | 404 | Resource not found |
| `internal_error` | 500 | Server-side failure |

### Rate Limiting

| Endpoint | Counted per | Rate | Burst | `Retry-After` |
|---|---|---|---|---|
| `POST /v1/admin/auth` | IP address: `X-Forwarded-For` (first entry) or `RemoteAddr` | 5 per second | 10 | 1 |
| `POST /v1/app/auth` | `client_id` | 10 per minute | 3 | 60 |

Above the limit the answer is HTTP 429. Set limits for the other endpoints at your reverse proxy.

---

## Prometheus Metrics

### Broker Metrics

| Metric | Type | Labels | Description |
|---|---|---|---|
| `agentwrit_tokens_issued_total` | CounterVec | `scope` | Tokens issued by primary scope |
| `agentwrit_tokens_revoked_total` | CounterVec | `level` | Revocations by level |
| `agentwrit_registrations_total` | CounterVec | `status` | Registration attempts (success/failure) |
| `agentwrit_admin_auth_total` | CounterVec | `status` | Admin auth attempts (success/failure) |
| `agentwrit_launch_tokens_created_total` | Counter | -- | Launch tokens created |
| `agentwrit_launch_token_reuse_attempts_total` | Counter | -- | Refused attempts to use a launch token that was already used. Rises on every attempt; the `launch_token_reused` audit entries are limited per launch token |
| `agentwrit_active_agents` | Gauge | -- | Registrations since the broker started. Never goes down, so it does not show how many agents are active |
| `agentwrit_audit_unsaved_events` | Gauge | -- | Audit events held in memory because saving them failed |
| `agentwrit_audit_integrity_problems` | Gauge | -- | Problems found in the saved audit log at startup |

---

## What's Next?

| If you want to... | Read this |
|-------------------|-----------|
| Use the operator CLI instead | [CLI Reference (awrit)](awrit-reference.md) |
| See the internal architecture | [Architecture](architecture.md) |
| Find where features live in code | [Implementation Map](implementation-map.md) |

---

*Previous: [Troubleshooting](troubleshooting.md) · Next: [CLI Reference (awrit)](awrit-reference.md)*
