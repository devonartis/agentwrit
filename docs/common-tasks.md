# Common Tasks

Step-by-step instructions for AgentWrit workflows, organized by role.

---

## Quick Reference

| Task | Endpoint | Role | Interface |
|------|----------|------|-----------|
| Register Agent | `POST /v1/register` | Developer | Broker |
| Validate a Token | `POST /v1/token/validate` | Developer | Broker |
| Renew a Token | `POST /v1/token/renew` (with key proof) | Developer | Broker |
| Release a Token | `POST /v1/token/release` (with key proof) | Developer | Broker |
| Delegate a Token | `POST /v1/delegate` (with key proof) | Developer | Broker |
| Check Broker Health | `GET /v1/health` | Developer | Broker |
| Authenticate as Admin | `POST /v1/admin/auth` | Operator | Broker |
| Register App | `POST /v1/admin/apps` | Operator | Broker |
| List Apps | `GET /v1/admin/apps` | Operator | Broker |
| App Authentication | `POST /v1/app/auth` | Developer | Broker |
| Create Launch Token (app) | `POST /v1/app/launch-tokens` | Developer | Broker |
| Revoke Tokens | `POST /v1/revoke` | Operator | Broker |
| Query Audit Trail | `GET /v1/audit/events` | Operator | Broker |
| Get Broker Metrics | `GET /v1/metrics` | Operator | Broker |
| Register App (awrit) | `awrit app register --name NAME --scopes SCOPES` | Operator | CLI |
| List Apps (awrit) | `awrit app list` | Operator | CLI |
| Revoke Tokens (awrit) | `awrit revoke --level <level> --target <target>` (`--app <app-id>` for a task) | Operator | CLI |
| Query Audit Trail (awrit) | `awrit audit events [--filters]` | Operator | CLI |
| Export the Audit Log (awrit) | `awrit audit export` | Operator | CLI |

---

## Developer Tasks

> **Persona:** Developer building an AI agent in Python or TypeScript. You interact with the broker directly. No admin credentials required.
>
> **Prerequisite:** [Getting Started: Developer](getting-started-developer.md), [API Reference](api.md)

### Register an Agent

Register an agent with the broker using a launch token. The launch token is created by an app (registered by your operator) and grants permission to register a single agent.

**What's happening:** The registration flow is challenge-response based. You request a challenge nonce from the broker, generate an Ed25519 key pair, sign the hex-decoded nonce bytes with your private key, and submit the signature plus your base64-encoded public key. The broker validates the Ed25519 signature and issues your agent an access token.

The app that creates the launch token sets `orch_id` and `task_id` (see [Create Launch Tokens](#create-launch-tokens)), so the agent does not send them.

**Python example:**

```python
import requests
import base64
import binascii
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

BROKER = "http://localhost:8080"

def register_agent(broker, launch_token, requested_scope):
    """Register an agent with the broker using Ed25519 challenge-response."""
    # Step 1: Generate an Ed25519 key pair
    private_key = Ed25519PrivateKey.generate()
    public_key_bytes = private_key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
    public_key_b64 = base64.b64encode(public_key_bytes).decode()

    # Step 2: Get a challenge nonce from the broker
    challenge_resp = requests.get(f"{broker}/v1/challenge")
    challenge_resp.raise_for_status()
    nonce = challenge_resp.json()["nonce"]

    # Step 3: Sign the hex-decoded nonce bytes with Ed25519
    nonce_bytes = binascii.unhexlify(nonce)
    signature = private_key.sign(nonce_bytes)
    signature_b64 = base64.b64encode(signature).decode()

    # Step 4: Register with the broker
    reg_resp = requests.post(f"{broker}/v1/register", json={
        "launch_token": launch_token,
        "nonce": nonce,
        "public_key": public_key_b64,
        "signature": signature_b64,
        "requested_scope": requested_scope,
    })
    reg_resp.raise_for_status()
    # Keep the private key: the token names it, and renew, release and
    # delegate need a proof signed with it (see "Build a key proof" below).
    return reg_resp.json(), private_key

# Register agent
try:
    data, private_key = register_agent(
        BROKER,
        launch_token="launch_token_from_your_app",  # it names the orchestrator and task
        requested_scope=["read:data:*"],
    )

    token = data["access_token"]
    agent_id = data["agent_id"]
    expires_in = data["expires_in"]

    print(f"Agent:       {agent_id}")
    print(f"Expires in:  {expires_in}s")
    print(f"Token:       {token}")
except requests.exceptions.HTTPError as e:
    print(f"Registration failed: {e.response.status_code} - {e.response.text}")
```

**Expected response (200 OK):**

```json
{
  "access_token": "eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJzcGlmZmU6Ly9hZ2VudGF1dGgubG9jYWwvYWdlbnQvb3JjaC8uLi4iLCJleHAiOjE3NDU0MDU2MzAsImlhdCI6MTc0NTQwNTMzMCwic2NvcGUiOlsicmVhZDpkYXRhOioiXX0.SIGNATURE",
  "agent_id": "spiffe://agentwrit.local/agent/orch-001/task-analyze-q4/proc-abc123",
  "expires_in": 300
}
```

**If this fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 400 | Invalid request (malformed JSON, missing fields, invalid signature) | Check payload syntax; ensure signature is correct |
| 401 | Launch token invalid or expired | Create a fresh launch token from your app |
| 403 | Requested scope exceeds launch token policy | Ask your operator to widen the app's ceiling and have the app create a wider launch token, or narrow `requested_scope` |
| 403 | `name_mismatch`: `orch_id` or `task_id` differs from the launch token | Leave both out of the request. The launch token is not used up |
| 403 | `forbidden`, "the launch token's task or the app that created it has been revoked": the operator stopped this task or this app | Do not retry. If the work should go on, ask your operator, then have the app create a launch token with a new `task_id` |

---

### Build a Key Proof

Every use of an agent token needs, beside `Authorization: DPoP <token>`, a fresh proof signed with the private key the agent registered with, in a `DPoP` header: at the broker (renew, release, delegate) and at the services the agent calls. The token names that key (`cnf.jkt`), so a copied token is refused ([limits](api.md#key-proof-limits)). Build a new proof for every call: it works once (per broker process), for one token, on one method and address, for 30 seconds. Full rules: [API: Key proof](api.md#key-proof-dpop-header).

**Python helper (used by the examples below):**

```python
import base64, hashlib, json, secrets, time
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

def b64url(b: bytes) -> str:
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()

def dpop_proof(private_key, method, url, access_token):
    """Key proof for one call: method + full URL + the access token it goes with."""
    x = private_key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
    header = {"typ": "dpop+jwt", "alg": "EdDSA",
              "jwk": {"kty": "OKP", "crv": "Ed25519", "x": b64url(x)}}
    payload = {"jti": secrets.token_hex(16), "htm": method, "htu": url,
               "iat": int(time.time()),
               "ath": b64url(hashlib.sha256(access_token.encode()).digest())}
    signing_input = (b64url(json.dumps(header).encode()) + "." +
                     b64url(json.dumps(payload).encode()))
    return signing_input + "." + b64url(private_key.sign(signing_input.encode()))
```

**If the proof is refused:** 401 with `error_code` `invalid_key_proof` and header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`. The token is not cancelled; fix the proof and retry. See [Troubleshooting](troubleshooting.md).

---

### Release a Token

Signal task completion by releasing your token. This is optional but creates an explicit audit trail entry.

**What's happening:** Token release records the exact moment your task completed. This allows the broker to track task duration precisely and enables resource cleanup. Released tokens are immediately marked as completed in the audit trail.

**Python example:**

```python
import requests

BROKER = "http://localhost:8080"

def release_token(broker, token, private_key):
    """Release a token when task is complete (with key proof)."""
    url = f"{broker}/v1/token/release"
    resp = requests.post(
        url,
        headers={"Authorization": f"DPoP {token}",
                 "DPoP": dpop_proof(private_key, "POST", url, token)}
    )

    if resp.status_code == 204:
        return True
    elif resp.status_code == 401:
        raise RuntimeError(f"Token invalid or expired, or key proof refused: {resp.text}")
    else:
        raise RuntimeError(f"Release failed: {resp.status_code}")

# When task completes
try:
    release_token(BROKER, your_token, private_key)
    print("Task completed and token released")
except RuntimeError as e:
    print(f"Release failed: {e}")
```

**Expected response:** 204 No Content

**If this fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 204 | Success | Token has been released |
| 401 | Token invalid or expired | Token cannot be released (already expired or revoked) |
| 401 `invalid_key_proof` | Key proof missing or invalid | Token is still valid; send a fresh proof signed with the agent's key |

---

### Validate a Token

Check whether a token is valid and inspect its claims. This endpoint does not require authentication. For an agent token you also pass on the proof the agent sent you; see [API: validate](api.md#post-v1tokenvalidate).

**What's happening:** The broker validates the JWT signature and checks if the token has been revoked. No authentication needed. An agent token is only reported valid together with the agent's proof for the request you received, so a token on its own (from a log, say) is not enough. The endpoint always returns 200 with a `valid` boolean rather than using HTTP status for validity.

**Python example:**

```python
import requests
import json
from datetime import datetime

BROKER = "http://localhost:8080"

def validate_token(broker, token, proof="", method="", url=""):
    """Validate a token and return its claims if valid.

    For an agent token, proof is the DPoP header you received, and method and
    url are the request you served. Build url from your own configured
    address, never from a header the caller controls.
    """
    resp = requests.post(
        f"{broker}/v1/token/validate",
        json={"token": token, "proof": proof, "method": method, "url": url},
    )
    resp.raise_for_status()
    result = resp.json()

    if result["valid"]:
        return result["claims"]
    else:
        raise ValueError(f"Token invalid: {result.get('error', 'unknown')}")

# Validate a token
token = "<token_to_validate>"
try:
    claims = validate_token(BROKER, token,
                            proof="<DPoP header you received>",
                            method="GET", url="https://reports.example.com/data")

    exp_timestamp = claims['exp']
    exp_datetime = datetime.utcfromtimestamp(exp_timestamp).isoformat()

    print(f"Subject:    {claims['sub']}")
    print(f"Scope:      {', '.join(claims['scope'])}")
    print(f"Task ID:    {claims.get('task_id', 'N/A')}")
    print(f"Orch ID:    {claims.get('orch_id', 'N/A')}")
    print(f"Expires:    {exp_datetime} (UTC)")
    print(f"JTI:        {claims['jti']}")
    print(f"Issued at:  {datetime.utcfromtimestamp(claims['iat']).isoformat()} (UTC)")
except ValueError as e:
    print(f"Validation failed: {e}")
except requests.exceptions.RequestException as e:
    print(f"Network error: {e}")
```

**Expected response (200 OK, valid token):**

```json
{
  "valid": true,
  "claims": {
    "iss": "https://broker.example.com",
    "sub": "spiffe://agentwrit.local/agent/orch-001/task-analyze-q4/proc-abc123",
    "exp": 1745405630,
    "iat": 1745405330,
    "jti": "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6",
    "scope": ["read:data:*"],
    "task_id": "task-analyze-q4",
    "orch_id": "orch-001"
  }
}
```

**Expected response (200 OK, invalid token):**

```json
{
  "valid": false,
  "error": "token is invalid or expired"
}
```

The invalid response is deliberately **sanitized**: an opaque `error` string and no `detail`. Expired, revoked and bad-signature tokens are indistinguishable to the caller. The one exception is a missing or failing key proof, which carries `"error_code": "invalid_key_proof"` so your service can ask its caller for a proof.

**TypeScript/Node.js example:**

```typescript
import fetch from 'node-fetch';

const BROKER = "http://localhost:8080";

interface ClaimSet {
  iss: string;
  sub: string;
  exp: number;
  iat: number;
  jti: string;
  scope: string[];
  task_id?: string;
  orch_id?: string;
}

interface ValidationResponse {
  valid: boolean;
  claims?: ClaimSet;       // present only when valid
  error?: string;          // present only when invalid (opaque, sanitized)
}

// For an agent token: proof is the DPoP header you received; method and url are
// the request you served, built from your own configured address.
async function validateToken(
  broker: string, token: string, proof = "", method = "", url = "",
): Promise<ClaimSet> {
  const response = await fetch(`${broker}/v1/token/validate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token, proof, method, url }),
  });

  if (!response.ok) {
    throw new Error(`Validation request failed: ${response.status}`);
  }

  const result = (await response.json()) as ValidationResponse;

  if (!result.valid) {
    throw new Error(`Token invalid: ${result.error}`);
  }

  return result.claims!;
}

// Usage
try {
  const claims = await validateToken(BROKER, "<token_to_validate>",
    "<DPoP header you received>", "GET", "https://reports.example.com/data");

  const expDateTime = new Date(claims.exp * 1000).toISOString();
  const iatDateTime = new Date(claims.iat * 1000).toISOString();

  console.log(`Subject:    ${claims.sub}`);
  console.log(`Scope:      ${claims.scope.join(', ')}`);
  console.log(`Task ID:    ${claims.task_id || 'N/A'}`);
  console.log(`Orch ID:    ${claims.orch_id || 'N/A'}`);
  console.log(`Expires:    ${expDateTime}`);
  console.log(`JTI:        ${claims.jti}`);
  console.log(`Issued at:  ${iatDateTime}`);
} catch (error) {
  console.error(`Validation failed: ${error.message}`);
}
```

**Claims returned when valid:**

| Claim | Type | Description |
|-------|------|-------------|
| `iss` | string | Value of `AA_ISSUER`; empty string if unset |
| `sub` | string | Agent SPIFFE ID (subject) |
| `exp` | int | Expiration timestamp (Unix seconds) |
| `iat` | int | Issued-at timestamp (Unix seconds) |
| `jti` | string | Unique token identifier (32 hex chars) |
| `scope` | string[] | Granted permissions |
| `task_id` | string | Associated task ID |
| `orch_id` | string | Associated orchestrator ID |

**If this fails:**

A `200 OK` with `"valid": false` covers every token-rejection reason — the response does **not** distinguish them. The reasons below are why a token *can* be invalid, not values you'll see in the response. Re-register to get a fresh token; an operator can see in the audit trail whether the token was revoked, released or renewed. The reason for one failed check is in the broker's log.

| Reason (not distinguishable in the response) | Meaning |
|-------|---------|
| Expired | Token timestamp has passed |
| Revoked | Token was revoked by an operator |
| Bad signature | JWT signature verification failed (corrupted or forged) |
| Malformed | Not a parseable JWT — ensure you pass the full token string |

A network error (broker unreachable) surfaces separately as a failed HTTP request, not as `valid: false`.

---

### Renew a Token

Renew a token before it expires. The renewed token has fresh timestamps but maintains the same identity and scope.

**What's happening:** Renewal extends your token's lifetime without needing to go back through the full registration flow. The broker validates your current token and issues a fresh one. This is efficient for long-running tasks. A renewal loop pattern keeps tokens fresh automatically.

**Renewal stops at the session end.** Registration starts a session that ends `AA_MAX_SESSION_TTL` seconds later (1 hour by default); the token's `session_exp` claim says when. Near the end a renewed token is shorter than usual (`expires_in` tells you how long). Once your token already ends at `session_exp`, renewal answers 403 `"session limit reached; register again"`; your current token keeps working until then. To carry on, ask your app for a new launch token and register again, which starts a new session.

**Renewal follows the app's current limit.** If the operator has lowered the app's permissions below what your token holds, renewal answers 403 `"the token's scope exceeds the app's current limit; register again"`. Your current token keeps working until its own end. Ask your app for a new launch token within the new limit and register again. If the operator has lowered the app's `token_ttl`, renewal works but `expires_in` is shorter, so always plan the next renewal from `expires_in`.

**Renewal needs a key proof** signed with the agent's registered key (see [Build a Key Proof](#build-a-key-proof)). The renewed token names the same key. A missing or invalid proof answers 401 `invalid_key_proof` and leaves the token as it was.

**Python example (simple renewal):**

```python
import requests

BROKER = "http://localhost:8080"

def renew_token(broker, token, private_key):
    """Renew a token (with key proof). Returns new token data or raises on failure."""
    url = f"{broker}/v1/token/renew"
    resp = requests.post(
        url,
        headers={"Authorization": f"DPoP {token}",
                 "DPoP": dpop_proof(private_key, "POST", url, token)},
    )

    if resp.status_code == 401 and resp.json().get("error_code") == "invalid_key_proof":
        raise RuntimeError("Key proof refused -- check the key and the clock, then retry")
    if resp.status_code == 401:
        raise RuntimeError("Token expired or revoked -- re-register to get a new one")
    if resp.status_code == 403:
        # Session limit reached, or this token may not renew: "detail" says which.
        raise RuntimeError(f"{resp.json().get('detail')} -- re-register to get a new token")

    resp.raise_for_status()
    return resp.json()

# Simple renewal
token = "<your_current_access_token>"
try:
    data = renew_token(BROKER, token, private_key)
    new_token = data["access_token"]
    new_ttl = data["expires_in"]
    print(f"Renewed. New TTL: {new_ttl}s")
except RuntimeError as e:
    print(f"Renewal failed: {e}")
```

**Python example (renewal loop for long-running tasks):**

```python
import requests
import time
import threading

BROKER = "http://localhost:8080"

class TokenManager:
    """Manages token renewal for long-running tasks."""

    def __init__(self, broker, token, private_key):
        self.broker = broker
        self.token = token
        self.private_key = private_key  # the key the agent registered with
        self.expires_at = 0
        self.lock = threading.Lock()
        self._renew_loop_thread = None
        self._stop_flag = False

    def acquire(self):
        """Get the current token, renewing if needed."""
        with self.lock:
            now = time.time()

            # If token is within 80% TTL, renew it
            if now >= self.expires_at * 0.8:
                self._refresh_token()

            return self.token

    def _refresh_token(self):
        """Refresh the token via renewal."""
        try:
            url = f"{self.broker}/v1/token/renew"
            resp = requests.post(
                url,
                headers={"Authorization": f"DPoP {self.token}",
                         "DPoP": dpop_proof(self.private_key, "POST", url, self.token)},
                timeout=5
            )
            if resp.status_code in (401, 403):
                # Token expired or revoked, or the session end was reached; cannot auto-renew
                raise RuntimeError("Token cannot be renewed; agent must re-register")

            resp.raise_for_status()
            data = resp.json()
            self.token = data["access_token"]
            self.expires_at = time.time() + data["expires_in"]
        except requests.exceptions.RequestException as e:
            raise RuntimeError(f"Renewal failed: {e}")

    def start_renewal_loop(self):
        """Start a background thread that renews the token periodically."""
        if self._renew_loop_thread is not None:
            return  # Already running

        self._stop_flag = False
        self._renew_loop_thread = threading.Thread(target=self._renewal_loop, daemon=True)
        self._renew_loop_thread.start()

    def _renewal_loop(self):
        """Background loop: renew token at 80% TTL."""
        while not self._stop_flag:
            time.sleep(1)  # Check every second

            try:
                with self.lock:
                    now = time.time()
                    if now >= self.expires_at * 0.8:
                        self._refresh_token()
            except Exception as e:
                print(f"Renewal loop error: {e}")

    def stop(self):
        """Stop the renewal loop."""
        self._stop_flag = True
        if self._renew_loop_thread:
            self._renew_loop_thread.join(timeout=2)

# Usage
# Assuming you already have a token from registration
current_token = "<your_access_token>"
manager = TokenManager(BROKER, current_token, private_key)
manager.start_renewal_loop()

# In your main loop, get the token whenever needed
active_token = manager.acquire()
print(f"Using token: {active_token[:40]}...")

# Cleanup
manager.stop()
```

**Expected response (200 OK):**

```json
{
  "access_token": "eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9...",
  "expires_in": 300
}
```

**TypeScript/Node.js example (renewal loop):**

```typescript
import fetch from 'node-fetch';
import { createHash, randomBytes, sign, KeyObject } from 'node:crypto';

const BROKER = "http://localhost:8080";

interface TokenData {
  access_token: string;
  expires_in: number;
}

// registerFresh registers again and returns the new token and the key it registered with.
type RegisterFresh = () => Promise<TokenData & { privateKey: KeyObject }>;

const b64url = (b: Buffer) => b.toString('base64url');

// Key proof (DPoP header) for one call, signed with the agent's registered Ed25519 key.
function dpopProof(privateKey: KeyObject, method: string, url: string, token: string): string {
  const { x } = privateKey.export({ format: 'jwk' }) as { x: string };
  const header = { typ: 'dpop+jwt', alg: 'EdDSA', jwk: { kty: 'OKP', crv: 'Ed25519', x } };
  const payload = {
    jti: randomBytes(16).toString('hex'), htm: method, htu: url,
    iat: Math.floor(Date.now() / 1000),
    ath: b64url(createHash('sha256').update(token).digest()),
  };
  const input = `${b64url(Buffer.from(JSON.stringify(header)))}.${b64url(Buffer.from(JSON.stringify(payload)))}`;
  return `${input}.${b64url(sign(null, Buffer.from(input), privateKey))}`;
}

class TokenManager {
  private broker: string;
  private registerFresh: RegisterFresh;
  private token: string | null = null;
  private privateKey: KeyObject | null = null;
  private expiresAt: number = 0;
  private renewalTimer: NodeJS.Timeout | null = null;

  constructor(broker: string, registerFresh: RegisterFresh) {
    this.broker = broker;
    this.registerFresh = registerFresh;
  }

  async acquire(): Promise<string> {
    const now = Date.now() / 1000;

    // If no token or within 80% of TTL, refresh
    if (!this.token || now >= this.expiresAt * 0.8) {
      await this.refresh();
    }

    return this.token!;
  }

  private async refresh(): Promise<void> {
    if (this.token && this.privateKey) {
      try {
        const url = `${this.broker}/v1/token/renew`;
        const response = await fetch(url, {
          method: 'POST',
          headers: {
            'Authorization': `DPoP ${this.token}`,
            'DPoP': dpopProof(this.privateKey, 'POST', url, this.token),
            'Content-Type': 'application/json',
          },
          signal: AbortSignal.timeout(5000),
        });

        if (response.status === 401 || response.status === 403) {
          // Token expired or revoked, or the session end was reached; re-acquire
          await this.acquireFresh();
        } else if (response.ok) {
          const data = (await response.json()) as TokenData;
          this.token = data.access_token;
          this.expiresAt = Date.now() / 1000 + data.expires_in;
        } else {
          throw new Error(`Renewal failed: ${response.status}`);
        }
      } catch (error) {
        // Network error; try to re-acquire
        await this.acquireFresh();
      }
    } else {
      await this.acquireFresh();
    }
  }

  private async acquireFresh(): Promise<void> {
    // registerFresh must perform the full challenge-response registration flow:
    // GET /v1/challenge -> sign the hex-decoded nonce with Ed25519 ->
    // POST /v1/register with launch_token, nonce, public_key, signature,
    // orch_id, task_id, and requested_scope.
    const data = await this.registerFresh();
    this.token = data.access_token;
    this.privateKey = data.privateKey;
    this.expiresAt = Date.now() / 1000 + data.expires_in;
  }

  startRenewalLoop(): void {
    if (this.renewalTimer) {
      return;  // Already running
    }

    // Renewal every second; check if refresh needed
    this.renewalTimer = setInterval(async () => {
      const now = Date.now() / 1000;
      if (this.token && now >= this.expiresAt * 0.8) {
        try {
          await this.refresh();
        } catch (error) {
          console.error(`Renewal loop error: ${error}`);
        }
      }
    }, 1000);
  }

  stop(): void {
    if (this.renewalTimer) {
      clearInterval(this.renewalTimer);
      this.renewalTimer = null;
    }
  }
}

// Usage: wire in the same registration helper you use during startup.
const registerFreshToken = async (): Promise<TokenData & { privateKey: KeyObject }> => {
  // This callback needs a fresh launch token each time (launch tokens are
  // single use). registerAgent must return the token and the private key it
  // registered with: renewal proves that key. The launch token names the
  // orchestrator and task.
  return registerAgent(BROKER, getLaunchToken(), ["read:data:*"]);
};

const manager = new TokenManager(BROKER, registerFreshToken);
manager.startRenewalLoop();

// Get token whenever needed
const token = await manager.acquire();
console.log(`Using token: ${token.substring(0, 40)}...`);

// Cleanup
manager.stop();
```

**When to renew:** At 80% of the TTL. For a 300-second token, renew at the 240-second mark.

**If renewal fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 401 | Token expired, or issued before session ends or key binding existed | Re-run the full registration flow with a fresh launch token |
| 401 `invalid_key_proof` | Key proof missing or invalid (wrong key, old or reused proof, wrong URL, clock more than about 30 seconds off) | The token is still valid: build a fresh proof with the registered key and retry |
| 403 | Session end reached (`"session limit reached; register again"`) | Expected for long work: get a new launch token from your app and register again; the current token works until `session_exp` |
| 403 | The operator lowered the app's scopes (`"the token's scope exceeds the app's current limit; register again"`) | Get a launch token within the new limit and register again; the current token works until its own end |
| 401 | Token revoked (answered like any other token the broker does not accept) | Re-run the full registration flow with a fresh launch token; ask your operator to check the audit log |
| 502 | Broker unreachable | Retry with exponential backoff |
| 503 | The broker could not finish the renewal; your current token still works until its own end | Retry with exponential backoff and a fresh key proof each time |

---

### Validate and Inspect Token Claims

Programmatically check token expiration and scope before making requests.

**Python example:**

```python
import requests
from datetime import datetime, timedelta
import time

BROKER = "http://localhost:8080"

def token_is_valid_and_has_scope(broker, token, required_scope, proof="", method="", url=""):
    """Check if token is valid and has required scope. proof, method and url as for validate_token."""
    resp = requests.post(
        f"{broker}/v1/token/validate",
        json={"token": token, "proof": proof, "method": method, "url": url},
    )
    resp.raise_for_status()
    result = resp.json()

    if not result["valid"]:
        return False, f"Token invalid: {result.get('error')}"

    claims = result["claims"]

    # Check expiration
    now = time.time()
    if claims["exp"] <= now:
        return False, "Token expired"

    # Check scope
    token_scopes = set(claims.get("scope", []))
    if not required_scope.issubset(token_scopes):
        return False, f"Token lacks required scope: {required_scope}"

    return True, "Token valid"

# Usage
token = "<token_to_check>"
required_scope = {"read:data:users"}

valid, message = token_is_valid_and_has_scope(
    BROKER, token, required_scope,
    proof="<DPoP header you received>", method="GET", url="https://reports.example.com/data")
if valid:
    print("✓ Token is valid and has required scope")
else:
    print(f"✗ {message}")
```

---

### Delegate a Token to Another Agent

Delegation lets your agent issue a token to another registered agent with the same scope or less. Scopes can never expand — the delegate can receive your full scope, but never exceed it. It must also be inside the app's limit as it is now: if the operator has lowered it, delegating more answers 403 even though your token still holds it.

The delegated token also never outlives yours: if you ask for a longer `ttl` than your token has left, you get what is left, and `expires_in` tells you how long it really is. You cannot delegate to yourself or back to an agent that handed this access to you, and a delegated token cannot be renewed — when the work needs more time, delegate again from your own (renewed) token.

**What's happening:** Delegation creates a new token signed by the broker, with a reference back to your token in the delegation chain. This allows you to hand off work to another agent without exposing your full token. The scope you hand on must be covered by your own. The chain is part of the signed token, so nobody can change it without breaking the signature. The call needs a key proof signed with your registered key ([Build a Key Proof](#build-a-key-proof)), and the new token names the receiving agent's registered key: only that agent can hand it on or release it.

**Python example:**

```python
import requests

BROKER = "http://localhost:8080"

def delegate_token(broker, my_token, private_key, delegate_agent_id, scope, ttl=60):
    """Delegate a scope-attenuated token to another agent (equal or narrower), with key proof."""
    url = f"{broker}/v1/delegate"
    resp = requests.post(
        url,
        headers={"Authorization": f"DPoP {my_token}",
                 "DPoP": dpop_proof(private_key, "POST", url, my_token)},
        json={
            "delegate_to": delegate_agent_id,
            "scope": scope,
            "ttl": ttl,
        },
    )

    if resp.status_code == 400:
        error = resp.json()
        raise ValueError(f"Invalid delegation request: {error.get('detail')}")
    if resp.status_code == 403:
        error = resp.json()
        raise ValueError(f"Scope escalation attempted: {error.get('detail')}")
    if resp.status_code == 404:
        raise ValueError("Delegate agent not found")

    resp.raise_for_status()
    return resp.json()

# Delegate a token
my_token = "<your_access_token_with_read:data:*>"
delegate_agent_id = "spiffe://agentwrit.local/agent/orch-001/task-002/abc123"

try:
    result = delegate_token(
        BROKER,
        my_token,
        private_key,  # the key you registered with
        delegate_agent_id,
        scope=["read:data:users"],  # Narrower than read:data:*
        ttl=60
    )

    delegated_token = result["access_token"]
    chain = result["delegation_chain"]

    print(f"Delegated token acquired (expires in {result['expires_in']}s)")
    print(f"Delegation chain depth: {len(chain)}")
    for i, entry in enumerate(chain):
        print(f"  [{i}] {entry['agent']} -> scope: {entry['scope']}")
except ValueError as e:
    print(f"Delegation failed: {e}")
except requests.exceptions.RequestException as e:
    print(f"Network error: {e}")
```

**Expected response (200 OK):**

```json
{
  "access_token": "eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9...",
  "expires_in": 60,
  "delegation_chain": [
    {
      "agent": "spiffe://agentwrit.local/agent/orch-001/task-001/abc",
      "scope": ["read:data:*"]
    },
    {
      "agent": "spiffe://agentwrit.local/agent/orch-001/task-002/def",
      "scope": ["read:data:users"]
    }
  ]
}
```

The broker computes a delegation chain hash and embeds it inside the delegated
JWT claims; it is not returned as a top-level JSON response field.

**TypeScript/Node.js example:**

```typescript
import fetch from 'node-fetch';
import { KeyObject } from 'node:crypto';
// dpopProof: the helper from the renewal example above.

const BROKER = "http://localhost:8080";

interface DelegationChainEntry {
  agent: string;
  scope: string[];
}

interface DelegationResponse {
  access_token: string;
  expires_in: number;
  delegation_chain: DelegationChainEntry[];
}

async function delegateToken(
  broker: string,
  myToken: string,
  privateKey: KeyObject,
  delegateAgentId: string,
  scope: string[],
  ttl: number = 60
): Promise<DelegationResponse> {
  const url = `${broker}/v1/delegate`;
  const response = await fetch(url, {
    method: 'POST',
    headers: {
      'Authorization': `DPoP ${myToken}`,
      'DPoP': dpopProof(privateKey, 'POST', url, myToken),
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      delegate_to: delegateAgentId,
      scope,
      ttl,
    }),
  });

  if (!response.ok) {
    const error = await response.json();
    if (response.status === 400) {
      throw new Error(`Invalid delegation request: ${error.detail}`);
    }
    if (response.status === 403) {
      throw new Error(`Scope escalation attempted: ${error.detail}`);
    }
    if (response.status === 404) {
      throw new Error('Delegate agent not found');
    }
    throw new Error(`Delegation failed: ${response.status}`);
  }

  return response.json() as Promise<DelegationResponse>;
}

// Usage
try {
  const result = await delegateToken(
    BROKER,
    "<your_access_token_with_read:data:*>",
    privateKey,  // the key you registered with
    "spiffe://agentwrit.local/agent/orch-001/task-002/abc123",
    ["read:data:users"],
    60
  );

  console.log(`Delegated token acquired (expires in ${result.expires_in}s)`);
  console.log(`Delegation chain depth: ${result.delegation_chain.length}`);
  result.delegation_chain.forEach((entry, i) => {
    console.log(`  [${i}] ${entry.agent} -> scope: ${entry.scope.join(', ')}`);
  });
} catch (error) {
  console.error(`Delegation failed: ${error.message}`);
}
```

**Delegation rules:**

- The delegated `scope` must be a subset of your token's scope.
- You cannot escalate: `read:data:*` cannot delegate `write:data:*`.
- You cannot widen resources: `read:data:users` cannot delegate `read:data:*`.
- Maximum delegation chain depth is 5.
- The `delegate_to` must be the SPIFFE ID of a registered agent.
- The receiving agent and its task must not be revoked.
- Default TTL is 60 seconds if not specified.
- The chain and its `chain_hash` are inside the token, and the token's signature protects them. The broker does not check the entries' own signatures later.

**If delegation fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 400 | Invalid request (bad format, missing fields) | Verify `delegate_to` is a valid SPIFFE ID and `scope` is an array |
| 403 | Scope escalation or widening attempted | Ensure delegated scope does not widen your scope (equal or narrower is accepted) |
| 403 `forbidden`, "the receiving agent, its task or the access being handed on has been revoked" | The operator revoked that agent or its task, or your own access while you were calling | Hand the work to an agent of another task. If your next call answers 401, your own access was revoked |
| 404 | Delegate agent not found in broker | Verify the agent's SPIFFE ID is correct and it has registered |
| 401 | Your token is invalid or expired | Renew or re-register to get a fresh token |
| 401 `invalid_key_proof` | Key proof missing or invalid | Build a fresh proof with your registered key and retry; no token was issued |

---

### Handle Token Expiration Gracefully

Implement graceful token expiration with automatic re-acquisition.

**Python example:**

```python
import os
import requests
import time
from functools import wraps

BROKER = "http://localhost:8080"

def acquire_token(broker, launch_token_provider, requested_scope):
    """Acquire a fresh token by re-running the full registration flow."""
    launch_token = launch_token_provider()
    data, _private_key = register_agent(
        broker,
        launch_token=launch_token,
        requested_scope=requested_scope,
    )
    # This example only calls resource servers, so the key is not kept;
    # keep it if the agent will renew, release or delegate.
    return data

def handle_token_expiration(broker_url, launch_token_provider, scope):
    """Decorator: handle token expiration and retry requests."""
    def decorator(func):
        @wraps(func)
        def wrapper(*args, **kwargs):
            # Get token from kwargs or acquire fresh
            token = kwargs.get("token")
            if not token:
                token_data = acquire_token(
                    broker_url,
                    launch_token_provider,
                    scope,
                )
                token = token_data["access_token"]

            kwargs["token"] = token
            max_retries = 3

            for attempt in range(max_retries):
                try:
                    return func(*args, **kwargs)
                except requests.exceptions.HTTPError as e:
                    if e.response.status_code == 401:
                        # Token expired; re-acquire and retry
                        if attempt < max_retries - 1:
                            token_data = acquire_token(
                                broker_url,
                                launch_token_provider,
                                scope,
                            )
                            kwargs["token"] = token_data["access_token"]
                            continue
                    raise

            raise RuntimeError("Max retries exceeded")
        return wrapper
    return decorator

def get_launch_token():
    # Replace this with your operator/app callback if launch tokens are
    # single-use and must be reissued before every re-registration.
    # The app sets orch_id and task_id on each launch token it issues.
    return os.environ["AGENTWRIT_LAUNCH_TOKEN"]

@handle_token_expiration(
    BROKER,
    get_launch_token,
    ["read:data:*"],
)
def make_api_call(endpoint, token):
    """Example API call using an agent token and a proof for this call."""
    headers = {"Authorization": f"DPoP {token}",
               "DPoP": dpop_proof(private_key, "GET", endpoint, token)}
    resp = requests.get(endpoint, headers=headers)
    resp.raise_for_status()
    return resp.json()

# Usage
try:
    result = make_api_call("http://api.example.com/data", token=None)
    print(result)
except Exception as e:
    print(f"API call failed: {e}")
```

---

### Check Broker Health

Verify that the broker is running and ready to serve requests.

**What's happening:** The health endpoint reports on broker status, database connectivity, and audit event count. Use this for startup checks and monitoring.

**Python example:**

```python
import requests
import json

BROKER = "http://localhost:8080"

def check_broker_health(broker):
    """Check broker health status."""
    resp = requests.get(f"{broker}/v1/health")
    resp.raise_for_status()
    return resp.json()

try:
    health = check_broker_health(BROKER)

    print(f"Status:              {health['status']}")
    print(f"Version:             {health['version']}")
    print(f"Database connected:  {health['db_connected']}")
    print(f"Audit events:        {health['audit_events_count']}")
    print(f"Uptime:              {health['uptime']}s")

    if health['status'] != 'ok':
        print(f"⚠ Warning: Broker status is {health['status']}")
except requests.exceptions.ConnectionError:
    print("✗ Broker unreachable at", BROKER)
except requests.exceptions.HTTPError as e:
    print(f"✗ Health check failed: {e.response.status_code}")
```

**Expected response (200 OK):**

```json
{
  "status": "ok",
  "version": "2.0.0",
  "uptime": 1234,
  "db_connected": true,
  "audit_events_count": 42,
  "audit_unsaved_events": 0,
  "audit_integrity_problems": 0
}
```

**TypeScript/Node.js example:**

```typescript
import fetch from 'node-fetch';

const BROKER = "http://localhost:8080";

interface HealthStatus {
  status: string;
  version: string;
  uptime: number;
  db_connected: boolean;
  audit_events_count: number;
}

async function checkBrokerHealth(broker: string): Promise<HealthStatus> {
  try {
    const response = await fetch(`${broker}/v1/health`, {
      method: 'GET',
      signal: AbortSignal.timeout(5000),
    });

    if (!response.ok) {
      throw new Error(`Health check failed: ${response.status}`);
    }

    return response.json() as Promise<HealthStatus>;
  } catch (error) {
    throw new Error(`Broker unreachable: ${error}`);
  }
}

// Usage
try {
  const health = await checkBrokerHealth(BROKER);

  console.log(`Status:              ${health.status}`);
  console.log(`Version:             ${health.version}`);
  console.log(`Database connected:  ${health.db_connected}`);
  console.log(`Audit events:        ${health.audit_events_count}`);
  console.log(`Uptime:              ${health.uptime}s`);

  if (health.status !== 'ok') {
    console.warn(`⚠ Warning: Broker status is ${health.status}`);
  }
} catch (error) {
  console.error(`✗ ${error.message}`);
}
```

**If this fails:**

| Issue | Meaning | Action |
|-------|---------|--------|
| Connection refused | Broker is not running | Start the broker container or process |
| `db_connected: false` | Broker cannot reach database | Check database is running; verify data path |
| HTTP 503 | Broker is starting up | Retry in a few seconds |

---

## Operator Tasks

> **Persona:** Platform Operator managing AgentWrit deployments.
>
> These tasks cover administrative operations: authentication, app management, revocation, audit, and monitoring. All examples use curl or similar.
>
> **Prerequisite:** [Getting Started: Operator](getting-started-operator.md), Broker running, `AA_ADMIN_SECRET` set.

### Authenticate as Admin

Every admin operation requires a Bearer token obtained from the admin auth endpoint. Admin tokens have a 300-second TTL and include all admin scopes.

**What's happening:** Admin authentication is separate from agent authentication. You provide your admin secret, get back a short-lived admin token, and use that Bearer token for all subsequent admin operations. Cache and reuse the token within its TTL.

**Using awrit (recommended):**

awrit reads `AACTL_ADMIN_SECRET` and `AACTL_BROKER_URL` from environment variables and authenticates automatically before every command. No explicit login step is needed:

```bash
export AACTL_BROKER_URL=http://localhost:8080
export AACTL_ADMIN_SECRET=my-secure-admin-secret-here

# awrit then auto-authenticates on each invocation
awrit app list
```

**Bash/curl example:**

```bash
#!/bin/bash
set -e

BROKER="http://localhost:8080"
ADMIN_SECRET="my-secure-admin-secret-here"

# Get admin token
ADMIN_TOKEN=$(curl -s -X POST "$BROKER/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

echo "Admin token acquired (first 40 chars): ${ADMIN_TOKEN:0:40}..."
echo "TTL: 300s"
```

**Expected response (200 OK):**

```json
{
  "access_token": "eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9...",
  "expires_in": 300,
  "token_type": "Bearer"
}
```

**Python example:**

```python
import requests
import os
import time

BROKER = "http://localhost:8080"

class AdminTokenManager:
    """Manage admin token acquisition and caching."""

    def __init__(self, broker, admin_secret):
        self.broker = broker
        self.admin_secret = admin_secret
        self.token = None
        self.expires_at = 0

    def get_token(self):
        """Get a cached admin token or acquire a fresh one."""
        now = time.time()

        if self.token and now < self.expires_at:
            return self.token

        # Acquire fresh
        resp = requests.post(
            f"{self.broker}/v1/admin/auth",
            json={"secret": self.admin_secret}
        )
        resp.raise_for_status()
        data = resp.json()

        self.token = data["access_token"]
        self.expires_at = now + data["expires_in"] - 10  # 10s buffer

        return self.token

# Usage
admin_secret = os.getenv("AA_ADMIN_SECRET")
token_mgr = AdminTokenManager(BROKER, admin_secret)

try:
    token = token_mgr.get_token()
    print(f"Admin token acquired: {token[:40]}...")
except requests.exceptions.RequestException as e:
    print(f"Authentication failed: {e}")
```

**Admin token scopes:** `admin:launch-tokens:*`, `admin:revoke:*`, `admin:audit:*` (`admin:launch-tokens:*` now guards only app registration and management, despite its name)

**Rate limit:** 5 requests/second, burst 10, per IP address. Exceeding returns 429 with `Retry-After: 1`.

**If authentication fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 401 | Bad credentials | Verify `AA_ADMIN_SECRET` is correct and matches broker |
| 400 | Missing `secret` field | Ensure `secret` field is present in the request |
| 429 | Rate limited | Wait for `Retry-After` seconds before retrying |

---

### Create Launch Tokens

Launch tokens are the "secret zero" that bootstraps agent identity. Design the launch token policy carefully—it defines the maximum scope and TTL that any agent using this token can receive.

**Who does this:** Only a registered app creates launch tokens, with `POST /v1/app/launch-tokens`. The operator registers the app (see [Register and Manage Apps](#register-and-manage-apps)); the operator route `POST /v1/admin/launch-tokens` was removed and answers 404. The app can only create launch tokens inside its scope ceiling.

**What's happening:** When you create a launch token, the broker generates a single-use bootstrap credential that lives at most 30 seconds. One agent uses it to register and receive its SPIFFE identity; the registration consumes it. The policy attached to the launch token is enforced during agent registration, preventing agents from requesting excessive scopes.

**Bash/curl example:**

```bash
#!/bin/bash
set -e

BROKER="http://localhost:8080"

# CLIENT_ID and CLIENT_SECRET come from registering the app
# Sign in as the app first
APP_TOKEN=$(curl -s -X POST "$BROKER/v1/app/auth" \
  -H "Content-Type: application/json" \
  -d "{\"client_id\": \"$CLIENT_ID\", \"client_secret\": \"$CLIENT_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

# Create launch token
RESPONSE=$(curl -s -X POST "$BROKER/v1/app/launch-tokens" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $APP_TOKEN" \
  -d '{
    "agent_name": "data-processor",
    "orch_id": "orch-001",
    "task_id": "task-analyze-q4",
    "allowed_scope": ["read:data:*"],
    "max_ttl": 300,
    "single_use": true,
    "ttl": 30
  }')

echo "$RESPONSE" | python3 -m json.tool

LAUNCH_TOKEN=$(echo "$RESPONSE" | python3 -c "import sys,json; print(json.load(sys.stdin)['launch_token'])")
echo ""
echo "Launch token: $LAUNCH_TOKEN"
```

**Expected response (201 Created):**

```json
{
  "launch_token": "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0",
  "expires_at": "2026-02-15T12:00:30Z",
  "policy": {
    "allowed_scope": ["read:data:*"],
    "max_ttl": 300
  }
}
```

**Python example:**

```python
import requests
import json
from datetime import datetime

BROKER = "http://localhost:8080"

def create_launch_token(broker, app_token, agent_name, orch_id, task_id,
                        allowed_scope, max_ttl, ttl=30):
    """Create a launch token for one agent's registration (single use, ttl 1-30 s)."""
    resp = requests.post(
        f"{broker}/v1/app/launch-tokens",
        headers={
            "Authorization": f"Bearer {app_token}",
            "Content-Type": "application/json",
        },
        json={
            "agent_name": agent_name,
            "orch_id": orch_id,
            "task_id": task_id,
            "allowed_scope": allowed_scope,
            "max_ttl": max_ttl,
            "ttl": ttl,
        }
    )

    if resp.status_code == 400:
        raise ValueError(f"Invalid request: {resp.json().get('detail')}")
    if resp.status_code == 401:
        raise ValueError("App token invalid or expired")

    resp.raise_for_status()
    return resp.json()

# Create launch token
try:
    result = create_launch_token(
        BROKER,
        app_token="<app_token>",
        agent_name="data-processor",
        orch_id="orch-001",
        task_id="task-analyze-q4",
        allowed_scope=["read:data:*"],
        max_ttl=300,
        ttl=30
    )

    launch_token = result["launch_token"]
    expires_at = result["expires_at"]
    policy = result["policy"]

    print(f"Launch token created")
    print(f"  Token:        {launch_token}")
    print(f"  Expires at:   {expires_at}")
    print(f"  Allowed scope: {', '.join(policy['allowed_scope'])}")
    print(f"  Max TTL:      {policy['max_ttl']}s")
except ValueError as e:
    print(f"Failed to create launch token: {e}")
except requests.exceptions.RequestException as e:
    print(f"Network error: {e}")
```

**Request fields:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `agent_name` | string | Yes | Agent identifier |
| `orch_id` | string | Yes | Orchestrator name the agent will carry. One path segment: letters, digits, dot, dash or underscore |
| `task_id` | string | Yes | Task name the agent will carry, same format. Task-level revocation targets it, together with the app |
| `allowed_scope` | string[] | Yes | Maximum scope agents can request (principle of least privilege) |
| `max_ttl` | int | No | Maximum agent token lifetime in seconds, 1 to the app's `token_ttl` (default 300, or `token_ttl` if lower) |
| `single_use` | boolean | No | Always single use: the first successful registration consumes the token. Omit it or send `true`; `false` is refused with 400. |
| `ttl` | int | No | Launch token lifetime in seconds, 1 to 30 (default: 30). Above 30, 0 or negative is refused with 400. |

**Policy design guidance:**

| Decision | Recommendation |
|----------|---------------|
| **One launch token per agent** | Each launch token registers exactly one agent. An orchestrator that starts several agents creates one launch token for each, just before that agent registers. |
| **`ttl`** (launch token lifetime) | 30 seconds at most (the default). This controls how long the token is valid for initiating registration, not the agent token lifetime. Create the launch token right before the agent registers. |
| **`max_ttl`** (agent token cap) | Match to expected task duration: 300s (5 min) for short tasks, up to 900s (15 min) for longer workflows. It cannot be above the app's `token_ttl`. |
| **`allowed_scope`** | Principle of least privilege. A data-reader agent gets `["read:data:*"]`, not `["read:data:*", "write:data:*"]`. |

**Key distinction:** `ttl` controls how long the launch token itself is valid (default 30s). `max_ttl` caps the TTL of the agent token issued during registration (default 300s, at most the app's `token_ttl`). These are independent.

**If creation fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 400 | Invalid policy (e.g., empty allowed_scope, or a missing `orch_id` / `task_id`) | Verify `allowed_scope` is not empty and contains valid scope strings, and that `orch_id` and `task_id` are each letters, digits, dot, dash or underscore |
| 401 | App token invalid or expired | Sign in again with `POST /v1/app/auth` and get a fresh app token |
| 403 | Policy violates constraints | Check that `allowed_scope` is inside the app's scope ceiling and holds no `admin:` or `app:` scope |

---

### Revoke Tokens at Different Levels

AgentWrit provides four revocation levels, each with a different blast radius. Use the narrowest level that addresses the incident.

**What's happening:** The broker keeps a list of what was revoked and looks at it on every check, so a revoked token is refused the next time the broker sees it. A service that never asks the broker does not notice. The four levels allow you to target the exact scope of compromise—single token, all tokens for one agent, all tokens for one app's task and the access handed to or by its agents, or a root agent's token and everything handed down from it.

**Using awrit (recommended):**

> **Note:** awrit authenticates using `AACTL_ADMIN_SECRET` against the broker's admin auth endpoint. Set `AACTL_BROKER_URL` and `AACTL_ADMIN_SECRET` before use.

```bash
# Token-level: revoke a single token by JTI (tokens handed on from it keep working)
awrit revoke --level token --target a1b2c3d4e5f6...

# Agent-level: revoke all tokens for one agent, and every token handed on through it
awrit revoke --level agent --target spiffe://agentwrit.local/agent/orch/task/instance

# Task-level: revoke all tokens for one app's task, and all access handed to or by its agents
# (awrit app list shows the app IDs; another app's task-001 keeps working)
# No new agent of that app can register on the task afterwards. It cannot be undone:
# give new work a new task name
awrit revoke --level task --app app-my-pipeline-a1b2c3 --target task-001

# Chain-level: revoke a root agent's own token and every token handed down from it
awrit revoke --level chain --target spiffe://agentwrit.local/agent/orch/task/instance
```

**Bash/curl example (token-level revocation):**

```bash
#!/bin/bash
set -euo pipefail  # stop when a call fails

BROKER="http://localhost:8080"

# Authenticate
ADMIN_TOKEN=$(curl -sS --fail-with-body -X POST "$BROKER/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

# Read the JTI from the token itself. validate only answers for an agent token
# together with the agent's proof, which an operator does not have.
JTI=$(python3 -c 'import base64,json,sys; p=sys.argv[1].split(".")[1]; print(json.loads(base64.urlsafe_b64decode(p+"="*(-len(p)%4)))["jti"])' "TOKEN_TO_REVOKE")

# Revoke by JTI (token-level)
curl -sS --fail-with-body -X POST "$BROKER/v1/revoke" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d "{\"level\": \"token\", \"target\": \"$JTI\"}" \
  | python3 -m json.tool

echo "Token revoked: $JTI"
```

**Expected response (200 OK, all revocation types):**

```json
{
  "revoked": true,
  "level": "token",
  "target": "a1b2c3d4e5f6...",
  "count": 1
}
```

This answer means that the cancel was saved, not that the target exists: see [Check that a cancel hit the right agent](#check-that-a-cancel-hit-the-right-agent). `count` is always 1.

**Bash/curl example (agent-level revocation):**

```bash
#!/bin/bash
set -euo pipefail  # stop when a call fails

BROKER="http://localhost:8080"
SPIFFE_ID="spiffe://agentwrit.local/agent/orch/task/instance"

# Authenticate
ADMIN_TOKEN=$(curl -sS --fail-with-body -X POST "$BROKER/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

# Revoke all tokens for this agent
curl -sS --fail-with-body -X POST "$BROKER/v1/revoke" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d "{\"level\": \"agent\", \"target\": \"$SPIFFE_ID\"}" \
  | python3 -m json.tool
```

**Bash/curl example (task-level revocation):**

```bash
#!/bin/bash
set -euo pipefail  # stop when a call fails

BROKER="http://localhost:8080"
APP_ID="app-my-pipeline-a1b2c3"   # the app whose task it is
TASK_ID="task-001"

# Authenticate
ADMIN_TOKEN=$(curl -sS --fail-with-body -X POST "$BROKER/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

# Revoke all tokens for this app's task
curl -sS --fail-with-body -X POST "$BROKER/v1/revoke" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d "{\"level\": \"task\", \"app_id\": \"$APP_ID\", \"target\": \"$TASK_ID\"}" \
  | python3 -m json.tool
```

**Bash/curl example (chain-level revocation):**

```bash
#!/bin/bash
set -euo pipefail  # stop when a call fails

BROKER="http://localhost:8080"
ROOT_DELEGATOR="spiffe://agentwrit.local/agent/orch/task/instance"

# Authenticate
ADMIN_TOKEN=$(curl -sS --fail-with-body -X POST "$BROKER/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

# Revoke this root agent's own token and every token handed down from it
curl -sS --fail-with-body -X POST "$BROKER/v1/revoke" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d "{\"level\": \"chain\", \"target\": \"$ROOT_DELEGATOR\"}" \
  | python3 -m json.tool
```

**Python example (all revocation levels):**

```python
import requests

BROKER = "http://localhost:8080"

def revoke_tokens(broker, admin_token, level, target, app_id=None):
    """Revoke tokens at the specified level. app_id: for level "task" only, and required there."""
    body = {"level": level, "target": target}
    if app_id:
        body["app_id"] = app_id
    resp = requests.post(
        f"{broker}/v1/revoke",
        headers={
            "Authorization": f"Bearer {admin_token}",
            "Content-Type": "application/json",
        },
        json=body,
    )

    if resp.status_code == 400:
        raise ValueError(f"Invalid request: {resp.json().get('detail')}")
    if resp.status_code == 401:
        raise ValueError("Admin token invalid or expired")
    if resp.status_code == 404:
        raise ValueError(f"App not found, nothing was revoked: {app_id}")

    resp.raise_for_status()
    return resp.json()

# Example: revoke a single token by JTI
try:
    result = revoke_tokens(
        BROKER,
        admin_token="<admin_token>",
        level="token",
        target="a1b2c3d4e5f6..."
    )
    print(f"✓ Cancel saved at level '{result['level']}' for {result['target']}")
except ValueError as e:
    print(f"✗ Revocation failed: {e}")

# Example: revoke all tokens for an agent
try:
    result = revoke_tokens(
        BROKER,
        admin_token="<admin_token>",
        level="agent",
        target="spiffe://agentwrit.local/agent/orch/task/instance"
    )
    print(f"✓ Cancel saved for agent {result['target']}")
except ValueError as e:
    print(f"✗ Revocation failed: {e}")

# Example: revoke all tokens for one app's task
try:
    result = revoke_tokens(
        BROKER,
        admin_token="<admin_token>",
        level="task",
        target="task-001",
        app_id="app-my-pipeline-a1b2c3"
    )
    print(f"✓ Cancel saved for task {result['target']} of app {result['app_id']}")
except ValueError as e:
    print(f"✗ Revocation failed: {e}")

# Example: revoke a root agent's token and everything handed down from it
try:
    result = revoke_tokens(
        BROKER,
        admin_token="<admin_token>",
        level="chain",
        target="spiffe://agentwrit.local/agent/orch/task/root"
    )
    print(f"✓ Cancel saved for the chain that starts at {result['target']}")
except ValueError as e:
    print(f"✗ Revocation failed: {e}")
```

**Revocation decision tree:**

```mermaid
flowchart TD
    Q{"What happened?"}
    T1["Single token leaked"]
    T2["Agent instance compromised"]
    T3["Entire task suspect"]
    T4["Delegation chain exploited"]
    R1["Token-level revocation<br/><i>target = JTI</i>"]
    R2["Agent-level revocation<br/><i>target = SPIFFE ID</i>"]
    R3["Task-level revocation<br/><i>target = task_id, plus app_id</i>"]
    R4["Chain-level revocation<br/><i>target = root delegator SPIFFE ID</i>"]

    Q --> T1 --> R1
    Q --> T2 --> R2
    Q --> T3 --> R3
    Q --> T4 --> R4

    classDef question fill:#533483,stroke:#e94560,color:#fff,stroke-width:2px
    classDef scenario fill:#16213e,stroke:#0f3460,color:#fff
    classDef action fill:#0f3460,stroke:#53a8b6,color:#fff

    class Q question
    class T1,T2,T3,T4 scenario
    class R1,R2,R3,R4 action
```

#### Check that a cancel hit the right agent

**A mistyped name also gets "success".** The broker saves a cancel for any name and answers 200, even if no such token, agent or task exists. The agent you meant then keeps working. The only name it checks is the app of a task cancel.

Before you cancel, look the name up and copy it from the answer:

```bash
# The agent (levels agent and chain): must show one row, with this exact ID
awrit audit events --event-type agent_registered --agent-id "spiffe://agentwrit.local/agent/orch/task/instance"

# The task: shows its agents; "app_id=" at the end of each detail names the app
awrit audit events --event-type agent_registered --task-id "task-001" --json

# The token: "jti=" for the first token, "new_jti=" for each renewed one
awrit audit events --event-type token_issued --agent-id "spiffe://agentwrit.local/agent/orch/task/instance" --json
awrit audit events --event-type token_renewed --agent-id "spiffe://agentwrit.local/agent/orch/task/instance" --limit 1000 --json
```

No events means that the name is wrong, or that this broker's audit trail does not go back that far. For a handed-on token, take `jti=` from its `delegation_created` event, which a search by the giver or the receiver finds. Hand-offs saved by earlier versions do not have it: read it from the token itself.

After the cancel, check two things. For `--since`, use a time just before the cancel, in UTC:

```bash
# 1. The name you cancelled ("target="): must be exactly the one you looked up
awrit audit events --event-type token_revoked --since 2026-12-23T19:40:00Z --json

# 2. The agent's renewals: none may be dated after the cancel
awrit audit events --event-type token_renewed --since 2026-12-23T19:40:00Z --agent-id "spiffe://agentwrit.local/agent/orch/task/instance" --json
```

The exact name is what counts: the broker matches it letter for letter. For an agent's own token, it must be the newest JTI, because renewing replaces the older ones. For a handed-on token, it is that token's own JTI. A renewal dated more than a moment after the cancel means that the cancel missed. Seeing no renewal is not proof by itself, because the agent may not have tried yet, and a handed-on token is never renewed.

Do not take a `token_revoked_access` event as proof. It says that some revoked token of that agent was used, and a token the agent had already renewed or released gives the same event, even when the cancel missed. The `jti=` in the event's detail is the token that was refused; events saved by earlier versions do not have it. When an outside service has a token checked and it is refused because it was cancelled, nothing is recorded.

If the name was wrong, cancel again with the right one.

**If revocation fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 400 | Level or target missing, or an unknown level | Send both. Level `task` also needs `app_id`; the other levels refuse it. The broker does not check the target's format: a task name sent with level `agent` answers 200 and stops nobody |
| 401 | Admin token invalid | Re-authenticate and get a fresh admin token |
| 404 | The app named for a task revocation does not exist. Nothing was revoked. Other unknown names answer 200 | Check the ID with `awrit app list` |
| 503 | The cancel could not be saved, so it ends when the broker restarts | Send it again until you get 200 |

Cancelling the same target twice is safe: it answers 200 again.

---

### Query the Audit Trail

The audit trail is an append-only, hash-chained log of what the broker issues, changes and revokes, and of most refusals. Use it for forensics, compliance, and incident investigation.

**What's happening:** Issuing, renewing, handing on and revoking tokens, changes to apps, and most refusals are recorded in a hash chain. You can query by agent, task, time range, or event type. The hash chain lets you detect a record that was changed later, [within limits](concepts.md#what-the-chain-does-not-show).

**Using awrit (recommended):**

> **Note:** awrit authenticates using `AACTL_ADMIN_SECRET` against the broker's admin auth endpoint. Set `AACTL_BROKER_URL` and `AACTL_ADMIN_SECRET` before use.

```bash
# All events (table output)
awrit audit events

# Filter by event type
awrit audit events --event-type token_revoked

# Filter by agent
awrit audit events --agent-id spiffe://agentwrit.local/agent/orch/task/instance

# Filter by time range with limit
awrit audit events --since 2026-02-19T00:00:00Z --limit 50

# Raw JSON output
awrit audit events --json
```

**Bash/curl examples:**

```bash
#!/bin/bash
set -e

BROKER="http://localhost:8080"

# Authenticate
ADMIN_TOKEN=$(curl -s -X POST "$BROKER/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$AA_ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

# All events (default: the oldest 100; use since, or limit and offset, for later ones)
echo "=== Oldest 100 events ==="
curl -s "http://localhost:8080/v1/audit/events" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

# Filter by agent
echo "=== Events for specific agent ==="
curl -s "http://localhost:8080/v1/audit/events?agent_id=spiffe://agentwrit.local/agent/orch/task/instance" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

# Filter by event type
echo "=== Token revocation events ==="
curl -s "http://localhost:8080/v1/audit/events?event_type=token_revoked" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

# Filter by time range
echo "=== Events from past hour ==="
curl -s "http://localhost:8080/v1/audit/events?since=2026-02-15T11:00:00Z&until=2026-02-15T12:00:00Z" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

# Filter by task
echo "=== Events for specific task ==="
curl -s "http://localhost:8080/v1/audit/events?task_id=task-001" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

# Filter by outcome (success or denied)
echo "=== Denied operations ==="
curl -s "http://localhost:8080/v1/audit/events?outcome=denied" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

# Paginate through large result sets
echo "=== Paginated results (50 per page, skip first 100) ==="
curl -s "http://localhost:8080/v1/audit/events?limit=50&offset=100" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool
```

**Expected response (200 OK):**

```json
{
  "events": [
    {
      "id": "evt-000001",
      "timestamp": "2026-02-15T11:00:00Z",
      "event_type": "token_issued",
      "agent_id": "spiffe://agentwrit.local/agent/orch/task/instance",
      "task_id": "task-001",
      "orch_id": "orch-001",
      "detail": "Token issued, jti=397e8062..., ttl=300, sid=e58dc057... app_id=app-my-pipeline-a1b2c3",
      "outcome": "success",
      "hash": "a1b2c3d4...",
      "prev_hash": "0000000..."
    }
  ],
  "total": 1,
  "limit": 100,
  "offset": 0
}
```

**Python example:**

```python
import requests
from datetime import datetime, timedelta
import json

BROKER = "http://localhost:8080"

def query_audit_trail(broker, admin_token, **filters):
    """Query the audit trail with optional filters."""
    resp = requests.get(
        f"{broker}/v1/audit/events",
        headers={"Authorization": f"Bearer {admin_token}"},
        params=filters
    )
    resp.raise_for_status()
    return resp.json()

# Example 1: Get all events
try:
    result = query_audit_trail(BROKER, admin_token="<admin_token>")
    print(f"Total events: {result['total']}")
    for event in result["events"]:
        print(f"  {event['timestamp']} {event['event_type']}: {event.get('agent_id', '-')}")
except requests.exceptions.RequestException as e:
    print(f"Query failed: {e}")

# Example 2: Filter by agent
try:
    result = query_audit_trail(
        BROKER,
        admin_token="<admin_token>",
        agent_id="spiffe://agentwrit.local/agent/orch/task/instance"
    )
    print(f"Events for agent: {result['total']}")
except requests.exceptions.RequestException as e:
    print(f"Query failed: {e}")

# Example 3: Filter by event type
try:
    result = query_audit_trail(
        BROKER,
        admin_token="<admin_token>",
        event_type="token_revoked"
    )
    print(f"Revocation events: {result['total']}")
except requests.exceptions.RequestException as e:
    print(f"Query failed: {e}")

# Example 4: Filter by time range (past 24 hours)
try:
    now = datetime.utcnow()
    yesterday = now - timedelta(hours=24)

    result = query_audit_trail(
        BROKER,
        admin_token="<admin_token>",
        since=yesterday.isoformat() + "Z",
        until=now.isoformat() + "Z"
    )
    print(f"Events in past 24h: {result['total']}")
except requests.exceptions.RequestException as e:
    print(f"Query failed: {e}")

# Example 5: Paginate through large result sets
try:
    all_events = []
    limit = 100
    offset = 0

    while True:
        result = query_audit_trail(
            BROKER,
            admin_token="<admin_token>",
            limit=limit,
            offset=offset
        )
        all_events.extend(result["events"])

        if len(result["events"]) < limit:
            break

        offset += limit

    print(f"Retrieved all {len(all_events)} events")
except requests.exceptions.RequestException as e:
    print(f"Query failed: {e}")
```

**Available filter parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `agent_id` | string | Filter by agent SPIFFE ID, or `app:<app_id>` for the refusals recorded against one app; an agent's ID also finds the hand-offs it gave |
| `task_id` | string | Filter by task ID; for a cancelled task, also finds later tries at the broker with access that passed through its agents |
| `event_type` | string | Filter by event type (e.g., `token_issued`, `token_revoked`, `delegation_created`) |
| `outcome` | string | Filter by outcome: `success` or `denied` |
| `since` | string | Start time (RFC 3339 format, e.g., `2026-02-15T00:00:00Z`) |
| `until` | string | End time (RFC 3339 format) |
| `limit` | int | Max results (default: 100, max: 1000) |
| `offset` | int | Skip N results for pagination |

**Common event types:**

| Type | Meaning |
|------|---------|
| `token_issued` | Token issued to agent |
| `token_renewed` | Token renewed by agent (detail names the replaced token, `old_jti`, and the new one, `new_jti`) |
| `token_revoked` | Token revoked by operator |
| `delegation_created` | Token delegated from one agent to another; the detail has both agents, their tasks, the permissions, the seconds asked for and given, and the ID of the new token (`jti=`) and of the giver's (`giver_jti=`) |
| `agent_registered` | New agent registered with broker |
| `registration_policy_violation` | An agent's sign-up was refused (outcome `denied`; `agent_id` is `app:<app_id>`, the app that invited it) |
| `launch_token_issued` | Launch token created by an app |
| `launch_token_denied` | An app's request for a launch token was refused |
| `app_registration_denied`, `app_update_denied` | The operator's new app, or change to an app, was refused; the detail gives the reason |
| `launch_token_reused` | A used launch token was presented again (outcome `denied`; detail names the app); a likely leaked launch token |
| `key_proof_failed` | Renew, release or delegate refused because the key proof was missing or invalid (outcome `denied`; detail names the route, the reason and the token's ID). Repeated entries for one agent can mean its token was copied |
| `admin_auth` | Admin authentication occurred |

A field that has no value is left out, so not every event has an `agent_id`.

The broker checks at every start that no event was changed or removed, and reports what does not fit in `GET /v1/health`. To check it yourself, see [Check the Audit Log From Outside](#check-the-audit-log-from-outside).

**If audit query fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 400 | Invalid filter parameters | Check date format (RFC 3339), numeric limits, and enum values |
| 401 | Admin token invalid | Re-authenticate and get a fresh admin token |
| 500 | Audit database error | Check broker logs; may be transient |

---

### Check the Audit Log From Outside

Anyone can check that the audit log is complete and unchanged, without access to the broker and without trusting it. It takes an exported log and a short script, [`scripts/check_audit_log.py`](../scripts/check_audit_log.py). The script needs Python 3.9 or later and nothing else.

1. **The operator exports the log.** This signs in once and writes every event into one file:

   ```bash
   awrit audit export > audit.json
   ```

   Go on only if the command succeeded. After a failure the file is not complete, and the script refuses it. Export while `audit_unsaved_events` in `GET /v1/health` is 0: events that are not saved yet are lost if the broker stops, and other events then get their ids.

2. **The auditor checks the file:**

   ```bash
   python3 check_audit_log.py audit.json
   ```

   ```
   1204 entries, 310 under the old rule, 0 old gaps, 0 problems
   last: evt-001204=3f0c...
   ```

3. **The auditor keeps the `last:` line** where nobody with access to the broker's server can change it, and gives it to the next check:

   ```bash
   python3 check_audit_log.py --seen evt-001204=3f0c... audit.json
   ```

   Only this finds a log that was rewritten with every later hash computed again, or cut off at the end. Without `--seen` such a log has no problems. The broker writes the same id and hash to its own log at every start and clean stop, so a copy of that line on another machine works too. One such line is too early: at the first start after an upgrade the broker writes it before the `audit_log_sealed` event. The script then exits with 2 and says so; use a later line. With a line from an earlier check that found no problems, the same answer means that the file was changed: such a check leaves nothing uncovered up to its last line.

| Exit code | Meaning |
|---|---|
| 0 | No problems |
| 1 | Problems. Each has a line that starts with `PROBLEM:`. See [what to do](troubleshooting.md#the-saved-audit-log-does-not-check-out) |
| 2 | The file cannot be checked. The reason is on standard error. This says nothing about the log, with one exception: with `--seen` and a line from an earlier check that found no problems, a message about events that no seal covers, or that are `covered only by a seal` written later, means the file was changed. The first of the two can also mean that the broker went back to an earlier version since |

**Only the whole log can be checked.** A search that finds nothing gives a file with no events, which the script refuses. In a filtered search (`awrit audit events --agent-id ...`) most events do not follow the one before them, so it looks like a log with events removed. The script often recognizes this and exits with 2, but a search with `--since` looks exactly like a log whose beginning was removed, and exits with 1. A search with `--until`, or a file with the last events taken out and `total` corrected, looks like a whole, shorter log and passes with 0. `--seen` finds this if the kept event is no longer in the file. So does the broker's log: the event in the newest `saved audit log` line from before the export must be in the file.

**Lines that start with `note:` are not problems.** An event from an early version can have a gap before it, because those versions lost an event when a save failed. An event that holds a byte that is not text cannot be checked by its own hash; the seal covers it. The script accepts this only if the broker wrote that seal before any other new event.

**What a result of 0 does not show** is listed under [what the chain does not show](concepts.md#what-the-chain-does-not-show). It says nothing about changes made before the log was sealed, or about a broker that is itself taken over.

A log of a million events needs about 2.5 GB of memory to check.

**To write your own check,** follow the steps below. They give the same three answers as the script: problems, the file cannot be checked, or no problems. Go through the events in the order of the file. Do not sort them. It is the order in which the broker checks them: by number, and in front of all others any event whose `id` is not one the broker writes, or whose number is more than 1,000,000,000 above the number before it. The steps below find such an event; it needs no rule of its own.

1. **Refuse the file: it cannot be checked.** Do this if it is not a JSON object in UTF-8 with a list `events` and a whole number `total`, or if any of these is true:
   - A name appears twice in one object. Programs differ in which of the two they use.
   - `offset` is there and is not 0, or the number of events is not `total`: this is a part of the log.
   - There are no events. An export holds at least its own sign-in.
   - An event lacks `id`, `timestamp`, `event_type`, `detail`, `hash` or `prev_hash`.
   - A field name is anything but small letters, digits and `_`, starting with a letter. Another name could hide a field.
   - A value is of a kind the broker does not write. `deleg_depth` and `bytes_transferred` are whole numbers, `hash` and the other values named in step 3 are texts, and any other field is a text or a whole number.
   - A text holds half of a surrogate pair, so it has no UTF-8.
2. **Compute the event's new hash.** Take the text `agentwrit-audit-v2` and a line feed. Add one line `<name>:<length>:<value>` and a line feed for each field of the event except `hash`, sorted by name. Leave out fields that are empty or 0. The length is the number of bytes in UTF-8. The hash is the SHA-256 of that text in lowercase hex. If it is the event's `hash`, the event is under the new rule.
3. **If it is not, compute the old one.** Join these 13 values with `|`: `prev_hash`, `id`, `timestamp`, `event_type`, `agent_id`, `task_id`, `orch_id`, `detail`, `resource`, `outcome`, `deleg_depth`, `deleg_chain_hash`, `bytes_transferred`. A missing text is empty, a missing number is 0. If `prev_hash` is 64 lowercase hex digits and this hash is the event's `hash`, the event is under the old rule. If not, the event was changed: a problem.
   - One exception. The event is **unreadable** if its `prev_hash` and `hash` are both 64 lowercase hex digits and one of its values holds the character `U+FFFD`: it may be an early event with a byte that is not text. Treat it as under the old rule for now. The `hash` must be checked because it goes into the seal as it is: longer text there could stand for the lines of events that were removed.
4. **Compare `prev_hash` with the `hash` of the event before it,** or with 64 zeros for the first one. If they differ, an event was removed or replaced: a problem. For an event under the old rule, unreadable or not, it can also be a gap an early version left, and is no problem.
5. **Unreadable events need their seal first.** When you come to an event under the new rule that is neither `audit_log_sealed` nor `audit_log_check_failed`, every unreadable event that has no seal that fits yet was changed: a problem. The broker seals such events before it writes anything else, and a seal needs no key, so a later one proves nothing.
6. **Check each `audit_log_sealed` event under the new rule.** Its detail ends with a space and `sha256=<hash>`. That is the SHA-256 of one line for each event before it: the event's new hash from step 2, a space, its saved `hash`, and a line feed. If it fits, it covers every event under the old rule before it. If it does not, an event before the seal was changed, removed or added: a problem. [Going back to v1.0.0](troubleshooting.md#the-saved-audit-log-does-not-check-out) can also be the cause.
7. **Check the broker's count.** Do this for each `audit_log_check_failed` event under the new rule that has an unreadable event somewhere before it. Its detail starts with `changed=<n>` and a space. If `<n>` is more than the number of events you have found changed up to here, in steps 3 and 5, the broker saw a change that the file cannot show: a problem. The broker reads the bytes themselves.
8. **At the end, look for events under the old rule that no seal covers.** If one of them fits its old hash, the log cannot be checked, unless you found a problem: a removed event cannot be told from one an early version lost. A broker that was not upgraded, or a filtered search, looks like this. If only unreadable events are left, they were changed: a problem.
9. **Recognize a filtered search.** If you found a problem, or a log that cannot be checked in step 8, but no event changed in step 3, and more than half of the events differ in step 4, gaps included, the log cannot be checked.
10. **If you kept the `id` and `hash` of an event,** look for it. If no event has both, the log was rewritten or cut off: a problem. If it is there, but when you reach it an event under the old rule, that one or an earlier one, has no seal that fits yet, the log cannot be checked, unless you found a problem: a seal written later could be anybody's. If the line came from an earlier check that found no problems, this means the file was changed.

If nothing above refused the file, the answer is: cannot be checked if step 9 said so, else problems if you found one, else cannot be checked if step 8 or 10 said so, else no problems.

Without a kept `id` and `hash` the end of the log stays open: somebody can change the last events this way and add a seal, also after removing the events that followed them. [Concepts](concepts.md#component-5-tamper-evident-audit-logging) explains these events and gives an example to test your program with.

---

### Register and Manage Apps

Apps are third-party services that call AgentWrit to create launch tokens and manage agents.

**What's happening:** Each app gets a `client_id` and `client_secret` for API authentication. The app can then authenticate to the broker via `POST /v1/app/auth`, which returns an app token with restricted scopes. The app can use this token to create launch tokens for agents it manages. The broker enforces a scope ceiling—the app cannot request scopes beyond the scope ceiling assigned during app registration.

**Using awrit (recommended):**

```bash
# Register a new app with specific scope ceiling
awrit app register --name "my-pipeline" --scopes "read:data:*,write:results:*"

# List all registered apps
awrit app list

# Get details of a specific app
awrit app get my-app-id

# Update an app's scopes
awrit app update --id my-app-id --scopes "read:data:reports"
# Agents already running are held to the new scopes at their next renewal or hand-off;
# to stop one at once, use awrit revoke

# Deregister an app: also stops its agents and everything they handed on
awrit app remove --id my-app-id
```

**Bash/curl example for app authentication:**

```bash
#!/bin/bash
set -e

BROKER="http://localhost:8080"
CLIENT_ID="app-pipeline-123"
CLIENT_SECRET="sk_app_abc123..."

# Step 1: Get an app token using client credentials
APP_TOKEN=$(curl -s -X POST "$BROKER/v1/app/auth" \
  -H "Content-Type: application/json" \
  -d "{\"client_id\": \"$CLIENT_ID\", \"client_secret\": \"$CLIENT_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

echo "App token acquired: ${APP_TOKEN:0:40}..."

# Step 2: Use the app token to create launch tokens
curl -s -X POST "$BROKER/v1/app/launch-tokens" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $APP_TOKEN" \
  -d '{
    "agent_name": "processor-1",
    "orch_id": "orch-001",
    "task_id": "task-001",
    "allowed_scope": ["read:data:*"],
    "ttl": 30
  }' | python3 -m json.tool
```

**Expected response for app auth (200 OK):**

```json
{
  "access_token": "eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9...",
  "expires_in": 1800,
  "token_type": "Bearer",
  "scopes": ["app:launch-tokens:*", "app:agents:*", "app:audit:read"]
}
```

**Python example:**

```python
import requests

BROKER = "http://localhost:8080"

def authenticate_app(broker, client_id, client_secret):
    """Authenticate as an app and get a short-lived token."""
    resp = requests.post(
        f"{broker}/v1/app/auth",
        json={
            "client_id": client_id,
            "client_secret": client_secret,
        }
    )

    if resp.status_code == 401:
        raise ValueError("Invalid app credentials")
    if resp.status_code == 429:
        raise ValueError("Rate limited; retry later")

    resp.raise_for_status()
    return resp.json()

# Get app token
try:
    result = authenticate_app(
        BROKER,
        client_id="app-pipeline-123",
        client_secret="sk_app_abc123..."
    )

    print(f"App authenticated")
    print(f"  Token: {result['access_token'][:40]}...")
    print(f"  Scopes: {', '.join(result['scopes'])}")
    print(f"  TTL: {result['expires_in']}s")
except ValueError as e:
    print(f"Authentication failed: {e}")
except requests.exceptions.RequestException as e:
    print(f"Network error: {e}")
```

**If app auth fails:**

| Status | Meaning | Action |
|--------|---------|--------|
| 400 | Missing client credentials | Verify both `client_id` and `client_secret` are present |
| 401 | Invalid credentials | Verify credentials match the registered app |
| 429 | Rate limited | Wait before retrying; apps are limited to 10 requests/minute per client_id |

---

### Monitor Health and Metrics

Track broker health and token activity.

**What's happening:** The broker exposes a health endpoint and Prometheus-compatible metrics. These let you build dashboards, set up alerts, and investigate performance issues in real time.

**Bash/curl examples:**

```bash
#!/bin/bash

# Check broker health
curl -s http://localhost:8080/v1/health | python3 -m json.tool

# Scrape Prometheus metrics from broker
curl -s http://localhost:8080/v1/metrics | head -20
```

**Expected broker health response:**

```json
{
  "status": "ok",
  "version": "2.0.0",
  "uptime": 12345,
  "db_connected": true,
  "audit_events_count": 42,
  "audit_unsaved_events": 0,
  "audit_integrity_problems": 0
}
```

**Key metrics to watch:**

| What to monitor | Metric | Alert when |
|-----------------|--------|------------|
| Failed admin auth | `agentwrit_admin_auth_total{status="failure"}` | Sustained increase |
| Registration failures | `agentwrit_registrations_total{status="failure"}` | Unexpected failures |
| Revocation activity | `agentwrit_tokens_revoked_total` | Unexpected spike |

**Python example (health checks):**

```python
import requests
import json

BROKER = "http://localhost:8080"

def check_broker_health(broker):
    """Check broker health."""
    resp = requests.get(f"{broker}/v1/health")
    resp.raise_for_status()
    return resp.json()

def fetch_metrics(broker):
    """Fetch Prometheus metrics."""
    resp = requests.get(f"{broker}/v1/metrics")
    resp.raise_for_status()
    return resp.text

# Check health
try:
    broker_health = check_broker_health(BROKER)
    print(f"Broker status: {broker_health['status']}")
    print(f"Version: {broker_health['version']}")
    print(f"Database connected: {broker_health['db_connected']}")
    print(f"Audit events: {broker_health['audit_events_count']}")
except requests.exceptions.RequestException as e:
    print(f"Health check failed: {e}")

# Fetch and parse metrics
try:
    metrics = fetch_metrics(BROKER)

    # Simple example: look for specific metrics
    for line in metrics.split('\n'):
        if 'agentwrit_tokens_revoked_total' in line and not line.startswith('#'):
            print(f"Revocation metric: {line}")
except requests.exceptions.RequestException as e:
    print(f"Metrics fetch failed: {e}")
```

**Prometheus scrape configuration:**

```yaml
scrape_configs:
  - job_name: 'agentwrit-broker'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: /v1/metrics
    scrape_interval: 15s
```

**Docker health check:**

```dockerfile
HEALTHCHECK --interval=2s --timeout=3s --retries=10 \
  CMD curl -f http://localhost:8080/v1/health || exit 1
```

**Kubernetes liveness and readiness probes:**

```yaml
livenessProbe:
  httpGet:
    path: /v1/health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /v1/health
    port: 8080
  initialDelaySeconds: 2
  periodSeconds: 5
```

**If health checks fail:**

| Issue | Meaning | Action |
|-------|---------|--------|
| Connection refused | Broker is not running | Start broker process |
| `status` != "ok" | Audit events cannot be saved, or the saved audit log does not check out | See [Health Says `degraded`](troubleshooting.md#health-says-degraded) |

---

### Emergency Response: Token Revocation

In a security incident, immediately revoke compromised tokens or all tokens for a specific task.

**What's happening:** If you detect a compromise, you can revoke tokens at the agent, task, or chain level. This immediately invalidates all affected tokens. Combined with targeted scope restrictions for apps, this limits further damage while you investigate.

**Bash/curl example:**

```bash
#!/bin/bash
set -eo pipefail   # stop at the first call that fails

BROKER="http://localhost:8080"
ADMIN_SECRET="my-secure-admin-secret-here"
APP_ID="affected-app"          # the app's ID, from: awrit app list
TASK_ID="task-compromised"
RESTRICT_APP="no"              # "yes" only if the whole app is suspect: it limits all its tasks

# EMERGENCY: Authenticate as admin
ADMIN_TOKEN=$(curl -s -X POST "$BROKER/v1/admin/auth" \
  -H "Content-Type: application/json" \
  -d "{\"secret\": \"$ADMIN_SECRET\"}" \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")

echo "[INCIDENT] Revoking all tokens for compromised task..."

# Step 1: Revoke all tokens for the affected task
curl -s --fail-with-body -X POST "$BROKER/v1/revoke" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d "{\"level\": \"task\", \"app_id\": \"$APP_ID\", \"target\": \"$TASK_ID\"}" | python3 -m json.tool

echo "[INCIDENT] Cancel saved for task $TASK_ID of app $APP_ID"

# Step 2 (optional): Restrict the app's scope ceiling. This limits all its tasks, not only the bad one
if [ "$RESTRICT_APP" = "yes" ]; then
  curl -s --fail-with-body -X PUT "$BROKER/v1/admin/apps/$APP_ID" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $ADMIN_TOKEN" \
    -d '{
      "scopes": ["read:data:*"]
    }' | python3 -m json.tool

  echo "[INCIDENT] Restricted app $APP_ID to read-only scope. Restore it when safe."
fi

# Step 3: Query audit trail for evidence
curl -s --fail-with-body "$BROKER/v1/audit/events?task_id=$TASK_ID&limit=20" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

echo "[INCIDENT] Check the events above: agent_registered must show this task's agents with app_id=$APP_ID."
echo "[INCIDENT] No events means the task name is wrong and nothing was stopped."
```

**Python emergency response script:**

```python
import requests
import os
import sys
from datetime import datetime, timedelta

BROKER = "http://localhost:8080"

def emergency_incident_response(broker, admin_secret, compromised_task_id, affected_app_id, restrict_app=False):
    """Execute emergency incident response: revoke one app's task and, if asked, restrict the whole app's scope."""

    print(f"[{datetime.utcnow().isoformat()}] EMERGENCY INCIDENT RESPONSE INITIATED")

    # Step 1: Authenticate
    try:
        auth_resp = requests.post(
            f"{broker}/v1/admin/auth",
            json={"secret": admin_secret}
        )
        auth_resp.raise_for_status()
        admin_token = auth_resp.json()["access_token"]
        print("[✓] Admin authenticated")
    except requests.exceptions.RequestException as e:
        print(f"[✗] Authentication failed: {e}")
        return False

    # Step 2: Revoke all tokens for the compromised task
    try:
        revoke_resp = requests.post(
            f"{broker}/v1/revoke",
            headers={"Authorization": f"Bearer {admin_token}"},
            json={"level": "task", "app_id": affected_app_id, "target": compromised_task_id}
        )
        revoke_resp.raise_for_status()
        print(f"[✓] Cancel saved for task {compromised_task_id} of app {affected_app_id}")
    except requests.exceptions.RequestException as e:
        print(f"[✗] Revocation failed: {e}")
        return False

    # Step 3 (optional): Restrict the app's scope to read-only. This limits all its tasks, not only the bad one
    if restrict_app:
        try:
            app_resp = requests.put(
                f"{broker}/v1/admin/apps/{affected_app_id}",
                headers={"Authorization": f"Bearer {admin_token}"},
                json={"scopes": ["read:data:*"]}
            )
            app_resp.raise_for_status()
            print(f"[✓] Restricted app {affected_app_id} to read-only scope")
        except requests.exceptions.RequestException as e:
            print(f"[✗] App scope restriction failed: {e}")
            return False

    # Step 4: Audit trail check
    try:
        now = datetime.utcnow()
        one_hour_ago = now - timedelta(hours=1)

        audit_resp = requests.get(
            f"{broker}/v1/audit/events",
            headers={"Authorization": f"Bearer {admin_token}"},
            params={
                "task_id": compromised_task_id,
                "since": one_hour_ago.isoformat() + "Z",
                "until": now.isoformat() + "Z",
                "limit": 20
            }
        )
        audit_resp.raise_for_status()
        events = audit_resp.json()["events"]
        print(f"[✓] Audit trail retrieved: {len(events)} event(s) in past hour")

        for event in events:
            print(f"    {event['timestamp']} {event['event_type']}: {event.get('agent_id', '')}")
        if not events:
            print("[!] No events for this task in the past hour. Check the task name: a wrong one is accepted too")
    except requests.exceptions.RequestException as e:
        print(f"[✗] Audit trail query failed: {e}")
        return False

    print(f"[{datetime.utcnow().isoformat()}] EMERGENCY RESPONSE COMPLETE")
    print("[!] Check that the cancel hit the right agents before you rely on it.")
    if restrict_app:
        print(f"[!] App {affected_app_id} is now read-only. Restore its scope once the incident is resolved.")

    return True

# Usage
admin_secret = os.getenv("AA_ADMIN_SECRET")
if not admin_secret:
    print("Error: AA_ADMIN_SECRET not set")
    sys.exit(1)

# Add restrict_app=True if the whole app is suspect, not only this task
success = emergency_incident_response(BROKER, admin_secret, "task-compromised", "affected-app")
sys.exit(0 if success else 1)
```

**Incident response checklist:**

1. ✓ Authenticate with admin credentials
2. ✓ Revoke all tokens for the compromised task
3. ✓ [Check that the cancel hit the right agents](#check-that-a-cancel-hit-the-right-agent): a mistyped task name also gets "success"
4. ✓ Only if the whole app is suspect: restrict its scope to minimal permissions. This limits all its tasks, not only the bad one
5. ✓ Query audit trail to identify affected agents and users
6. ✓ Document the timeline and scope of compromise
7. ✓ Notify relevant teams
8. ⧗ Wait for investigation to complete
9. ⧗ If you restricted the app, restore its normal scope settings once safe

---

## Error Handling Reference

AgentWrit uses RFC 7807 `application/problem+json` error responses.

**Broker error format (RFC 7807):**

```json
{
  "type": "urn:agentwrit:error:scope_violation",
  "title": "Forbidden",
  "status": 403,
  "detail": "requested scope exceeds allowed scope",
  "instance": "/v1/register",
  "error_code": "scope_violation",
  "request_id": "a1b2c3d4",
  "hint": "requested scope must be a subset of allowed scope"
}
```

**Broker error format:**

```json
{
  "error": "Forbidden",
  "detail": "requested scope exceeds scope ceiling"
}
```

**Universal status code reference:**

| Status | Meaning | Retry? | Action |
|--------|---------|--------|--------|
| 200–299 | Success | N/A | Proceed |
| 400 | Bad request | No | Fix the request body |
| 401 | Unauthorized | Yes (after re-auth) | Re-acquire token; check credentials |
| 403 | Forbidden | No | Check scope or permissions |
| 404 | Not found | No | Verify resource ID |
| 429 | Rate limited | Yes | Wait for `Retry-After` header |
| 500 | Server error | Yes (with backoff) | Check service logs; may be transient |
| 502 | Bad gateway | Yes (with backoff) | Broker unreachable |
| 503 | Service unavailable | Yes (with backoff) | Service starting up or recovering |

---

## Cross-References

- **API Reference:** [api.md](api.md) — Complete endpoint documentation
- **Developer Guide:** [getting-started-developer.md](getting-started-developer.md) — Setup and first agent
- **Operator Guide:** [getting-started-operator.md](getting-started-operator.md) — Deployment and administration
- **Concepts:** [concepts.md](concepts.md) — SPIFFE, token lifetime, delegation, scopes
- **Architecture:** [architecture.md](architecture.md) — Broker, key management, trust model
- **Troubleshooting:** [troubleshooting.md](troubleshooting.md) — Common problems and solutions

---

## What's Next?

| If you want to... | Read this |
|-------------------|-----------|
| See end-to-end usage scenarios | [Scenarios](scenarios.md) |
| Integrate with resource servers and orchestrators | [Integration Patterns](integration-patterns.md) |
| Debug issues | [Troubleshooting](troubleshooting.md) |
| Look up endpoints | [API Reference](api.md) |

---

*Previous: [Getting Started: Operator](getting-started-operator.md) · Next: [Integration Patterns](integration-patterns.md)*
