# Getting Started: Developer

Build an AI agent that authenticates with AgentWrit. This guide walks you through requesting tokens, using them in your code, and validating them at your resource server — in Python, TypeScript, or Go.

**Prerequisites:** A running AgentWrit broker ([Your First Five Minutes](getting-started-user.md)) and familiarity with HTTP APIs.

## How It Works: The Registration Flow

Before you write any code, here is what already happened:

1. **Your operator deployed a broker** -- the security service that issues identity tokens
2. **You received the broker URL and a launch token** -- your operator's app (or your own app) created it and gave you: "Here is the broker URL. Use this launch token to register your agent."
3. **You follow the registration flow** -- you generate keys, get a nonce, sign it, register with the broker, and exchange for a scoped JWT.

The registration flow gives you full control over your keys. You manage the cryptographic operations explicitly:
- **App** (registered by the operator) creates a launch token with allowed scopes
- **Developer** uses the launch token to register and get tokens
- **Developer** holds their own Ed25519 keys, for as long as the agent runs: the token names the key, and renew, release and delegate need a proof signed with it ([Key Proof](#key-proof-keep-your-key))

## What You Need

- Broker URL from your operator (e.g., `https://broker.internal.company.com`)
- A launch token from your app (the operator registers the app; the app creates the launch token)
- Your allowed scopes from your operator (e.g., `read:data:*`, `write:data:*`)
- One of:
  - Python 3.8+ with `requests` and `cryptography`
  - Go 1.24+ with the standard library

The [AgentWrit Python SDK](python-sdk.md) is on hold: its v0.3.0 cannot register agents with the current broker. This guide covers the raw HTTP API for any language.

---

## Agent Registration and Token Exchange

Follow these steps to register your agent and get tokens.

### Complete Working Example

```python
import base64
import os
import requests
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat

BROKER = os.environ.get("AGENTWRIT_BROKER_URL", "https://broker.internal.company.com")
# Your app creates the launch token and names the orchestrator and task in it
# (orch_id, task_id), so the agent does not send them when it registers.
LAUNCH_TOKEN = os.environ.get("AGENTWRIT_LAUNCH_TOKEN")

# 1. Generate Ed25519 keypair
private_key = Ed25519PrivateKey.generate()
pub_raw = private_key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
pub_b64 = base64.b64encode(pub_raw).decode()

# 2. Get challenge nonce
challenge = requests.get(f"{BROKER}/v1/challenge")
challenge.raise_for_status()
nonce_hex = challenge.json()["nonce"]

# 3. Sign nonce bytes (hex-decode first)
nonce_bytes = bytes.fromhex(nonce_hex)
signature = private_key.sign(nonce_bytes)
sig_b64 = base64.b64encode(signature).decode()

# 4. Register with broker
reg = requests.post(f"{BROKER}/v1/register", json={
    "launch_token": LAUNCH_TOKEN,
    "public_key": pub_b64,
    "signature": sig_b64,
    "nonce": nonce_hex,
    "requested_scope": ["read:data:*"],
})
reg.raise_for_status()
data = reg.json()

token = data["access_token"]
agent_id = data["agent_id"]
expires_in = data["expires_in"]

print(f"Token acquired for {agent_id}, expires in {expires_in}s")

# 5. Use the token in downstream requests: DPoP scheme, plus a fresh proof per call
# (dpop_proof: see "Key proof: keep your key" below)
url = "https://your-api/resource"
headers = {"Authorization": f"DPoP {token}",
           "DPoP": dpop_proof(private_key, "GET", url, token)}
# resource_resp = requests.get(url, headers=headers)
```

### Go Working Example

```go
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type challengeResp struct {
	Nonce     string `json:"nonce"`
	ExpiresIn int    `json:"expires_in"`
}

type registerResp struct {
	AccessToken string `json:"access_token"`
	AgentID     string `json:"agent_id"`
	ExpiresIn   int    `json:"expires_in"`
}

func main() {
	broker := os.Getenv("AGENTWRIT_BROKER_URL")
	if broker == "" {
		broker = "https://broker.internal.company.com"
	}
	// The app named the orchestrator and task when it created this launch token.
	launchToken := os.Getenv("AGENTWRIT_LAUNCH_TOKEN")
	if launchToken == "" {
		panic("AGENTWRIT_LAUNCH_TOKEN is required")
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pub)

	challengeRes, err := http.Get(broker + "/v1/challenge")
	if err != nil {
		panic(err)
	}
	defer challengeRes.Body.Close()

	if challengeRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(challengeRes.Body)
		panic(fmt.Sprintf("challenge failed: HTTP %d: %s", challengeRes.StatusCode, string(body)))
	}

	var challenge challengeResp
	if err := json.NewDecoder(challengeRes.Body).Decode(&challenge); err != nil {
		panic(err)
	}

	nonceBytes, err := hex.DecodeString(challenge.Nonce)
	if err != nil {
		panic(err)
	}
	sigB64 := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, nonceBytes))

	payload := map[string]any{
		"launch_token":    launchToken,
		"nonce":           challenge.Nonce,
		"public_key":      pubB64,
		"signature":       sigB64,
		"requested_scope": []string{"read:data:*"},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}

	regRes, err := http.Post(broker+"/v1/register", "application/json", bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	defer regRes.Body.Close()

	if regRes.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(regRes.Body)
		panic(fmt.Sprintf("register failed: HTTP %d: %s", regRes.StatusCode, string(body)))
	}

	var reg registerResp
	if err := json.NewDecoder(regRes.Body).Decode(&reg); err != nil {
		panic(err)
	}

	fmt.Printf("Token acquired for %s, expires in %ds\n", reg.AgentID, reg.ExpiresIn)
	fmt.Printf("Bearer token: %s\n", reg.AccessToken)
}
```

### What Just Happened

```mermaid
sequenceDiagram
    participant App as Your App
    participant B as Broker

    App->>App: Generate Ed25519 keypair
    App->>B: GET /v1/challenge
    B-->>App: nonce (hex, 30s TTL)
    App->>App: Sign bytes.fromhex(nonce)
    App->>B: POST /v1/register<br/>{"launch_token", "nonce", "public_key", "signature", "requested_scope"}
    B-->>App: {"access_token", "agent_id", "expires_in"}
```

You interact directly with the broker. The launch token authorizes registration and carries the orchestrator and task names your app chose, and the signed nonce proves you hold the private key. You may still send `orch_id` and `task_id` at registration, but each must equal the launch token's, or the broker answers 403 `name_mismatch`.

---

## Using Your Token

Send the token with `Authorization: DPoP` and a fresh key proof for the exact method and URL you call (`dpop_proof` and `private_key` are from [Key proof: keep your key](#key-proof-keep-your-key)):

```python
import requests

token = "<your access_token from above>"
url = "https://your-api.example.com/data"

headers = {"Authorization": f"DPoP {token}",
           "DPoP": dpop_proof(private_key, "GET", url, token)}
response = requests.get(url, headers=headers)
```

The service checks both with the broker, as below. A token without your key's proof is refused.

---

## Enforcing Scopes in Your Resource Server

> The principle never changes: **validate first, check scope second, act third.** Never skip the scope check — a valid token does not mean the agent is authorized for this specific action.

Every resource server endpoint that accepts agent tokens must do three things, in order:

1. **Validate the token** -- call `POST /v1/token/validate` on the broker
2. **Check the scope** -- verify the token's scopes cover the action
3. **Act or deny** -- if scope doesn't cover, return 403

### Python Example

```python
import os
import requests

BROKER = os.environ.get("AGENTWRIT_BROKER_URL", "https://agentwrit.internal.company.com")
# This service's own public address. Never take it from the Host header or any
# other value the caller controls.
SERVICE_URL = os.environ.get("SERVICE_URL", "https://reports.example.com")


def require_scope(request, required_scope):
    """Validate token and proof, check scope. Call this in every endpoint handler."""
    scheme, _, token = request.headers.get("Authorization", "").partition(" ")
    if scheme != "DPoP" or not token:
        raise HTTPException(401, "missing agent token")

    # Step 1: Validate token and the agent's proof for this request
    resp = requests.post(f"{BROKER}/v1/token/validate", json={
        "token": token,
        "proof": request.headers.get("DPoP", ""),
        "method": request.method,
        "url": SERVICE_URL + request.path,
    })
    result = resp.json()
    if not result["valid"]:
        raise HTTPException(401, f"invalid token: {result.get('error', 'unknown')}")

    # Step 2: Check scope
    claims = result["claims"]
    if not scope_covers(claims["scope"], required_scope):
        raise HTTPException(403,
            f"scope {claims['scope']} does not cover {required_scope}")

    return claims  # Pass to handler for audit/attribution


def scope_covers(allowed_scopes, required_scope):
    """Check if any allowed scope covers the required scope.
    Uses the same action:resource:identifier matching as the broker."""
    r_parts = required_scope.split(":")
    if len(r_parts) != 3:
        return False
    for allowed in allowed_scopes:
        a_parts = allowed.split(":")
        if len(a_parts) != 3:
            continue
        if a_parts[0] == r_parts[0] and a_parts[1] == r_parts[1]:
            if a_parts[2] == "*" or a_parts[2] == r_parts[2]:
                return True
    return False
```

### Go Example

```go
// serviceURL is this service's own configured address, never the request's Host.
func requireScope(brokerURL, serviceURL string, r *http.Request, required string) (*Claims, error) {
    token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "DPoP ")
    if !ok {
        return nil, fmt.Errorf("missing agent token")
    }

    // Step 1: Validate token and the agent's proof for this request
    body, err := json.Marshal(map[string]string{
        "token":  token,
        "proof":  r.Header.Get("DPoP"),
        "method": r.Method,
        "url":    serviceURL + r.URL.Path,
    })
    if err != nil {
        return nil, fmt.Errorf("encode validation request: %w", err)
    }
    resp, err := http.Post(brokerURL+"/v1/token/validate",
        "application/json", bytes.NewReader(body))
    if err != nil {
        return nil, fmt.Errorf("validation request failed: %w", err)
    }
    defer resp.Body.Close()

    var result struct {
        Valid  bool   `json:"valid"`
        Error  string `json:"error,omitempty"`
        Claims Claims `json:"claims"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("decode response: %w", err)
    }
    if !result.Valid {
        return nil, fmt.Errorf("invalid token: %s", result.Error)
    }

    // Step 2: Check scope
    if !scopeCovers(result.Claims.Scope, required) {
        return nil, fmt.Errorf("scope %v does not cover %s", result.Claims.Scope, required)
    }

    return &result.Claims, nil
}
```

### TypeScript Example

```typescript
const BROKER = process.env.AGENTWRIT_BROKER_URL || "https://agentwrit.internal.company.com";
// This service's own public address, never taken from the request's Host header.
const SERVICE_URL = process.env.SERVICE_URL || "https://reports.example.com";

async function requireScope(request: Request, requiredScope: string) {
  const [scheme, token] = (request.headers.get("Authorization") ?? "").split(" ");
  if (scheme !== "DPoP" || !token) throw new Error("missing agent token");

  // Step 1: Validate token and the agent's proof for this request
  const resp = await fetch(`${BROKER}/v1/token/validate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      token,
      proof: request.headers.get("DPoP") ?? "",
      method: request.method,
      url: SERVICE_URL + new URL(request.url).pathname,
    }),
  });
  const result = await resp.json();
  if (!result.valid) throw new Error(`invalid token: ${result.error}`);

  // Step 2: Check scope
  const claims = result.claims;
  if (!scopeCovers(claims.scope, requiredScope)) {
    throw new Error(`scope ${claims.scope} does not cover ${requiredScope}`);
  }

  return claims;
}

function scopeCovers(allowed: string[], required: string): boolean {
  const [rAct, rRes, rId] = required.split(":");
  if (!rAct || !rRes || !rId) return false;
  return allowed.some((a) => {
    const [aAct, aRes, aId] = a.split(":");
    return aAct === rAct && aRes === rRes && (aId === "*" || aId === rId);
  });
}
```

---

## Token Renewal and Release

Tokens are short-lived (default 5 minutes). Renew before expiry to avoid interruption. When your task completes, you can optionally release the token to signal completion.

### Key Proof (keep your key)

Your token names the key you registered with (`cnf.jkt`). Every use of the token, at the broker and at the services you call, needs `Authorization: DPoP <token>` and a fresh proof signed with that key in a `DPoP` header, so a copied token is refused ([limits](api.md#key-proof-limits)). Keep `private_key` from registration for as long as the agent runs, and build a new proof for every call (one use, one token, one method and address, 30 seconds). Full rules: [API: Key proof](api.md#key-proof-dpop-header).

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

The same in Go (standard library only):

```go
// dpopProof builds a key proof for one call, signed with the agent's registered key.
func dpopProof(priv ed25519.PrivateKey, method, url, token string) (string, error) {
	enc := base64.RawURLEncoding
	pub := priv.Public().(ed25519.PublicKey)
	header, err := json.Marshal(map[string]any{
		"typ": "dpop+jwt", "alg": "EdDSA",
		"jwk": map[string]string{"kty": "OKP", "crv": "Ed25519", "x": enc.EncodeToString(pub)},
	})
	if err != nil {
		return "", err
	}
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", err
	}
	ath := sha256.Sum256([]byte(token))
	payload, err := json.Marshal(map[string]any{
		"jti": hex.EncodeToString(jti), "htm": method, "htu": url,
		"iat": time.Now().Unix(), "ath": enc.EncodeToString(ath[:]),
	})
	if err != nil {
		return "", err
	}
	input := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	return input + "." + enc.EncodeToString(ed25519.Sign(priv, []byte(input))), nil
}
```

A refused proof answers 401 with `error_code` `invalid_key_proof` and leaves the token as it was; see [Troubleshooting](troubleshooting.md).

### Token Release

When your agent completes its task, call the release endpoint to signal completion. This is optional but recommended for:
- Audit trail clarity (exact completion time)
- Resource cleanup
- Billing/metering accuracy
- Compliance documentation

```python
import requests

BROKER = "https://broker.internal.company.com"

def release_token(broker, token, private_key):
    """Signal token release when task completes (with key proof)."""
    url = f"{broker}/v1/token/release"
    resp = requests.post(
        url,
        headers={"Authorization": f"DPoP {token}",
                 "DPoP": dpop_proof(private_key, "POST", url, token)}
    )

    if resp.status_code == 204:
        print("Token released successfully")
    else:
        print(f"Release failed: {resp.status_code}")

# When your task is done
release_token(BROKER, your_token, private_key)
```

Response: 204 No Content (or 401 if token is invalid/expired, or 401 `invalid_key_proof` if the proof is missing or invalid; then the token is not released).

### Token Release in Go

```go
func releaseToken(brokerURL, token string, priv ed25519.PrivateKey) error {
	url := brokerURL + "/v1/token/release"
	proof, err := dpopProof(priv, http.MethodPost, url, token)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "DPoP "+token)
	req.Header.Set("DPoP", proof)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("release failed: HTTP %d: %s", resp.StatusCode, string(body))
}
```

### Token Renewal

Tokens are short-lived (default 5 minutes). Renew before expiry to avoid interruption.

```python
import os
import requests
import time

BROKER = os.environ.get("AGENTWRIT_BROKER_URL", "https://broker.internal.company.com")

def renew_token(broker, token, private_key):
    """Renew a token before it expires (with key proof)."""
    url = f"{broker}/v1/token/renew"
    resp = requests.post(
        url,
        headers={"Authorization": f"DPoP {token}",
                 "DPoP": dpop_proof(private_key, "POST", url, token)},
    )
    resp.raise_for_status()
    return resp.json()

# After initial registration (see Agent Registration section above)
token = "<your access_token>"
ttl = 300  # seconds

while True:
    # Do work with the token
    # ... your agent logic here ...

    # Sleep until 80% of TTL, then renew
    time.sleep(ttl * 0.8)

    try:
        data = renew_token(BROKER, token, private_key)
        token = data["access_token"]
        ttl = data["expires_in"]
        print(f"Renewed, new TTL: {ttl}s")
    except requests.HTTPError as e:
        if e.response.status_code in (401, 403):
            # Token expired or revoked, or the session end was reached -- re-register
            print("Token invalid, re-registering...")
            # Go back to the Agent Registration section to get a fresh token
            break
        else:
            raise
```

```mermaid
sequenceDiagram
    participant App as Your App
    participant B as Broker

    App->>B: POST /v1/register<br/>(initial registration)
    B-->>App: token (TTL=300s)
    Note over App: Work for 240s (80% of 300)
    App->>B: POST /v1/token/renew<br/>Authorization: DPoP <token><br/>DPoP: <key proof>
    B-->>App: new token (TTL=300s)
    Note over App: Work for 240s
    App->>B: POST /v1/token/renew (with key proof)
    B-->>App: new token (TTL=300s)
```

If renewal fails with 401 `invalid_key_proof`, the proof was refused and your token is unchanged: build a fresh proof and retry. If renewal fails with another 401, your token was expired or revoked; with a 403, your session has reached its end, the operator has lowered your app's scopes below what the token holds, or the token may not renew. Re-register with a new launch token from your app to get a fresh token.

Renewal does not go on forever. Registration starts a session that ends `AA_MAX_SESSION_TTL` seconds later (1 hour by default, the token's `session_exp` claim). Near the end a renewed token is shorter than usual, so always use the returned `expires_in`. Once your token already ends at `session_exp`, renewal answers 403 `"session limit reached; register again"` and your current token keeps working until then. Registering again with a new launch token starts a new session.

### Token Renewal in Go

```go
type renewResp struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

func renewToken(brokerURL, token string, priv ed25519.PrivateKey) (*renewResp, error) {
	url := brokerURL + "/v1/token/renew"
	proof, err := dpopProof(priv, http.MethodPost, url, token)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "DPoP "+token)
	req.Header.Set("DPoP", proof)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("renewal failed: HTTP %d: %s", resp.StatusCode, string(body))
	}

	var out renewResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

func renewalLoop(brokerURL, token string, ttl int, priv ed25519.PrivateKey) error {
	currentToken := token
	currentTTL := ttl

	for {
		time.Sleep(time.Duration(float64(currentTTL) * 0.8 * float64(time.Second)))

		renewed, err := renewToken(brokerURL, currentToken, priv)
		if err != nil {
			return err
		}

		currentToken = renewed.AccessToken
		currentTTL = renewed.ExpiresIn
	}
}
```

---

## TypeScript Examples

### Agent Registration with tweetnacl

```typescript
import nacl from "tweetnacl";

const BROKER = process.env.AGENTWRIT_BROKER_URL || "https://broker.internal.company.com";
const LAUNCH_TOKEN = process.env.AGENTWRIT_LAUNCH_TOKEN || "";

function b64(bytes: Uint8Array): string {
  return Buffer.from(bytes).toString("base64");
}

function hexToBytes(hex: string): Uint8Array {
  const out = new Uint8Array(hex.length / 2);
  for (let i = 0; i < hex.length; i += 2) {
    out[i / 2] = parseInt(hex.slice(i, i + 2), 16);
  }
  return out;
}

// The app named the orchestrator and task when it created LAUNCH_TOKEN.

// 1. Generate Ed25519 keypair
const kp = nacl.sign.keyPair();
const pubB64 = b64(kp.publicKey);

// 2. Get challenge nonce
const challengeResp = await fetch(`${BROKER}/v1/challenge`);
if (!challengeResp.ok) throw new Error("Challenge failed");
const { nonce } = await challengeResp.json();

// 3. Sign nonce bytes (hex-decode first)
const nonceBytes = hexToBytes(nonce);
const sig = nacl.sign.detached(nonceBytes, kp.secretKey);
const sigB64 = b64(sig);

// 4. Register with broker
const regResp = await fetch(`${BROKER}/v1/register`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    launch_token: LAUNCH_TOKEN,
    public_key: pubB64,
    signature: sigB64,
    nonce: nonce,
    requested_scope: ["read:data:*"],
  }),
});
if (!regResp.ok) throw new Error("Registration failed");
const { access_token, agent_id, expires_in } = await regResp.json();
console.log(`Registered as ${agent_id}, token expires in ${expires_in}s`);
```

### Token Renewal

```typescript
import nacl from "tweetnacl";
import { createHash, randomBytes } from "node:crypto";

const BROKER = process.env.AGENTWRIT_BROKER_URL || "https://broker.internal.company.com";

const b64url = (b: Uint8Array) => Buffer.from(b).toString("base64url");

// Key proof (DPoP header) for one call, signed with the key pair `kp` from registration.
function dpopProof(kp: nacl.SignKeyPair, method: string, url: string, token: string): string {
  const header = { typ: "dpop+jwt", alg: "EdDSA", jwk: { kty: "OKP", crv: "Ed25519", x: b64url(kp.publicKey) } };
  const payload = {
    jti: randomBytes(16).toString("hex"), htm: method, htu: url,
    iat: Math.floor(Date.now() / 1000),
    ath: b64url(createHash("sha256").update(token).digest()),
  };
  const input = `${b64url(Buffer.from(JSON.stringify(header)))}.${b64url(Buffer.from(JSON.stringify(payload)))}`;
  return `${input}.${b64url(nacl.sign.detached(Buffer.from(input), kp.secretKey))}`;
}

async function renewToken(broker: string, token: string) {
  const url = `${broker}/v1/token/renew`;
  const resp = await fetch(url, {
    method: "POST",
    headers: { Authorization: `DPoP ${token}`, DPoP: dpopProof(kp, "POST", url, token) },
  });
  if (!resp.ok) throw new Error(`Renewal failed: ${resp.status}`);
  return resp.json();
}

// Renew at 80% of each token's own lifetime. Near the session end the broker
// returns shorter tokens, so the delay comes from the latest expires_in.
let currentToken = "<initial token>";

function scheduleRenewal(ttl: number) {
  setTimeout(async () => {
    try {
      const data = await renewToken(BROKER, currentToken);
      currentToken = data.access_token;
      scheduleRenewal(data.expires_in);
    } catch {
      // Session limit reached or renewal failed: get a new launch token
      // from your app and register again.
    }
  }, ttl * 0.8 * 1000);
}

scheduleRenewal(300); // expires_in from registration
```

---

## Common Mistakes

### 1. Signing the nonce text instead of hex-decoded bytes

The nonce from `GET /v1/challenge` is a 64-character hex string representing 32 random bytes. You must hex-decode it before signing.

```python
# WRONG -- signs the ASCII text of the hex string
signature = private_key.sign(nonce_hex.encode())

# RIGHT -- signs the actual 32 bytes
signature = private_key.sign(bytes.fromhex(nonce_hex))
```

### 2. Using DER-encoded keys instead of raw 32-byte keys

The broker expects raw 32-byte Ed25519 public keys, not PEM or DER format.

```python
# WRONG -- DER encoding produces more than 32 bytes
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
pub_der = key.public_key().public_bytes(Encoding.DER, PublicFormat.SubjectPublicKeyInfo)

# RIGHT -- raw encoding produces exactly 32 bytes
pub_raw = key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw)
```

### 3. Requesting scope broader than allowed

If your launch token specifies `allowed_scope: ["read:data:*"]` and you request `write:data:*`, the broker returns 403. Check with your operator about your allowed scopes.

```python
# This will fail if your launch token only allows ["read:data:*"]
reg = requests.post(f"{BROKER}/v1/register", json={
    "launch_token": LAUNCH_TOKEN,
    "public_key": pub_b64,
    "signature": sig_b64,
    "nonce": nonce_hex,
    "requested_scope": ["write:data:*"],  # not in launch token
})
# HTTP 403: "requested scope exceeds launch token policy"
```

### 4. Reusing a nonce

Each nonce is single-use and expires after 30 seconds. Always get a fresh nonce immediately before signing and registering.

---

## TLS Connections

If your operator has enabled TLS or mTLS on the broker, use `https://` URLs. For mTLS deployments, your operator will provide you with a client certificate and key — pass them on every request:

```python
import requests

# mTLS: operator provides cert and key
session = requests.Session()
session.verify = "/path/to/ca.crt"        # CA to verify broker identity
session.cert = ("/path/to/client.crt", "/path/to/client.key")  # your client cert

resp = session.post(f"{BROKER}/v1/challenge")
```

For TLS (one-way), you only need `verify`:

```python
session.verify = "/path/to/ca.crt"
```

See [Getting Started: Operator — TLS/mTLS Configuration](getting-started-operator.md#tlsmtls-configuration) for deployment details.

---

---

## What's Next?

Your agent can authenticate. Now learn the everyday operations:

**[Common Tasks →](common-tasks.md)**
Token renewal, delegation, revocation, and audit queries.

Or explore related topics:

| If you want to... | Read this |
|-------------------|-----------|
| Deploy and operate the broker | [Getting Started: Operator](getting-started-operator.md) |
| See integration patterns for resource servers | [Integration Patterns](integration-patterns.md) |
| Understand scopes in depth | [Scopes and Permissions](scope-model.md) |
| Look up a specific endpoint | [API Reference](api.md) |

---

*Previous: [Your First Five Minutes](getting-started-user.md) · Next: [Getting Started: Operator](getting-started-operator.md)*
