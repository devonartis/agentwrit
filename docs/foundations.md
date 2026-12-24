# AgentWrit Foundations — What Tokens Are and Why We Use Them

## What Is a Token?

A token is proof that someone already verified who you are. Instead of proving your identity on every request, you prove it once and get a token. Then you show the token instead.

Without tokens, the flow looks like this:

```
Request 1: "I'm the admin, here's my secret. Give me the app list."
Request 2: "I'm the admin, here's my secret. Register this app."
Request 3: "I'm the admin, here's my secret. Revoke this agent."
```

The secret is sent on every request. Every request is a chance for the secret to leak — in a log, in a network trace, in a crash dump. And every request requires the server to do the expensive verification (bcrypt comparison) again.

With tokens:

```
Request 1: "Here's my secret." → Server verifies → "Here's your token (valid 5 minutes)."
Request 2: "Here's my token. Give me the app list." → Server checks token → Done.
Request 3: "Here's my token. Register this app." → Server checks token → Done.
Request 4: "Here's my token. Revoke this agent." → Server checks token → Done.
```

The secret was sent once. The token is sent repeatedly, but:
- It expires — if it leaks, the damage window is 5 minutes, not forever
- It's cheap to verify — the server checks a cryptographic signature instead of running bcrypt
- It can carry permissions — the token says what the holder is allowed to do
- It can be revoked — the server can kill it without changing the secret

That's the fundamental trade: **exchange a long-lived, powerful secret for a short-lived, scoped, revocable token.**

---

## Why Not Just Use API Keys?

API keys are tokens — but they're bad tokens. Here's why.

An API key is a random string that the server looks up in a database. If the string matches, you're in. The problem:

| Property | API Key | AgentWrit Token (JWT) |
|----------|---------|-----------------------|
| **Lifetime** | Permanent until rotated | Minutes. Expires automatically |
| **Permissions** | Whatever the key is configured for — usually everything | Explicit scope list embedded in the token |
| **Verification** | Database lookup on every request | Cryptographic signature check, plus the revocation list, which only the broker has |
| **Revocation** | Delete from database | In-memory check, 4 granularity levels |
| **Identity** | "service-account-prod" — shared across all agents | Unique per agent instance — SPIFFE ID with task and orchestrator context |
| **Audit** | "service-account-prod did something" | "agent spiffe://domain/agent/orch-456/task-789/a1b2c3d4 renewed its token" |

The critical failure: twenty agents sharing one API key means you can't tell which agent did what. You can't revoke one without revoking all. You can't scope one without scoping all. You can't even tell how many agents are using it.

---

## What Makes a Good Token?

A good token has five properties:

### 1. Self-contained

The token carries its own data — who the holder is, what they're allowed to do, when the token expires. The server doesn't need to look anything up to verify it. It checks the cryptographic signature, reads the embedded claims, and makes a decision.

In AgentWrit, this is a JWT (JSON Web Token) signed with Ed25519. The server holds the private key (signs tokens). Anyone with the public key can verify them. The broker does not publish that key: a service checks a token by asking the broker (`POST /v1/token/validate`), which also covers revocation and the key proof. An operator can take the public key from the broker's key file (`openssl pkey -in signing.key -pubout`), but a service that only checks the signature sees neither a revocation nor a missing proof.

### 2. Short-lived

The token has a defined lifetime. When it expires, it's useless. This limits the damage window if the token leaks.

In AgentWrit:
- Admin JWT: 5 minutes
- App JWT: 30 minutes (configurable per app, 60s to 24h)
- Agent JWT: set by the launch token's `max_ttl` (at most the app's `token_ttl`), clamped by the global `MaxTTL`
- Launch token: 30 seconds by default

Every token has an `exp` (expiration) claim. The server rejects any token where `now > exp`.

### 3. Scoped

The token says exactly what the holder is allowed to do. Not "everything the account can do" — just the specific permissions needed for this session or task.

In AgentWrit, scopes follow the format `action:resource:identifier`:

```
read:data:customers       — read customer data
write:logs:*              — write to any log
admin:revoke:*            — revoke any credential
```

The token's scope list is embedded in the JWT claims. The operator and app endpoints check that the token's scopes cover what the endpoint requires. If they don't: 403 Forbidden. Renew, release and delegate need no scope of their own, because they act on the token they are called with. The services your agents call must compare the scopes themselves.

### 4. Individually identifiable

Every token has a unique ID (`jti` — JWT ID). Every agent has a unique identity (`sub` — subject, in SPIFFE format). This means:

- The audit trail shows which agent did what at the broker, and names the token for each issue, renewal and release
- You can revoke one specific token without affecting any other
- You can trace the complete authorization chain: operator → app → launch token → agent → delegation

### 5. Revocable

If something goes wrong, you can kill the token immediately — before it expires. AgentWrit does this at four levels:

- **Token** — kill one specific credential by its JTI
- **Agent** — kill everything one agent holds and everything it handed on, by its SPIFFE ID
- **Task** — kill everything associated with one app's task, across all its agents
- **Chain** — kill the root delegator's own token and every token handed down from it

Removing an app stops all its agents in one step, with everything they handed on.

Revocation is checked on every authenticated request. A revoked token gets rejected even if it hasn't expired yet.

---

## How Tokens Are Built (The JWT Structure)

AgentWrit tokens are JWTs — three base64-encoded parts separated by dots:

```
header.payload.signature
```

**Header** — algorithm and key ID:
```json
{
  "alg": "EdDSA",
  "typ": "JWT",
  "kid": "RFC-7638-thumbprint-of-public-key"
}
```

`EdDSA` means Ed25519 signatures — fast, small (64 bytes), and uses only Go standard library. No RSA, no HMAC, no third-party crypto. The `kid` (Key ID) names the signing key. The broker refuses a token that names another key.

**Payload** — the claims (who you are, what you can do, when it expires):
```json
{
  "iss": "https://broker.example.com",
  "sub": "spiffe://agentwrit.local/agent/orch-456/task-789/a1b2c3d4",
  "aud": ["https://broker.example.com"],
  "exp": 1711810500,
  "nbf": 1711810200,
  "iat": 1711810200,
  "jti": "f47ac10b58cc4372",
  "scope": ["read:data:customers"],
  "task_id": "task-789",
  "orch_id": "orch-456",
  "sid": "9f2c4e7a1b3d5f6081a2b3c4d5e6f708",
  "session_exp": 1711813800,
  "delegation_chain": [],
  "chain_hash": "",
  "app_id": "app-my-pipeline-a1b2c3"
}
```

| Claim | What it carries |
|-------|----------------|
| `iss` | Issuer — the broker's identity, set by the operator via `AA_ISSUER`. Empty by default; when set, tokens with a mismatched `iss` are rejected, and when empty the issuer check is skipped (mirrors the audience contract) |
| `sub` | Subject — who this token represents. `"admin"` for operators, `"app:{id}"` for apps, SPIFFE URI for agents |
| `aud` | Audience — who this token is intended for. Set by the operator via `AA_AUDIENCE`. When it is set, the broker's own routes that need a token refuse one without it. It is one value for the whole broker. A service should compare `aud`, in the claims it gets from validate, with the value of `AA_AUDIENCE` |
| `exp` | Expiration — Unix timestamp. Token is dead after this |
| `nbf` | Not Before — Unix timestamp. Token isn't valid yet before this (prevents pre-dated tokens) |
| `iat` | Issued At — Unix timestamp. Used to derive TTL: `exp - iat` = token lifetime |
| `jti` | JWT ID — unique identifier. Used to revoke one token and to find it in the audit trail |
| `scope` | Permission list — what this token holder is allowed to do |
| `task_id` | Which task this agent was created for (agents only); set by the app on the launch token |
| `orch_id` | Which orchestrator launched this agent (agents only); set by the app on the launch token |
| `sid` | Session ID (agents only). Set at registration, carried unchanged through renewals |
| `session_exp` | Session end — Unix timestamp (agents only): registration time + `AA_MAX_SESSION_TTL` (default 3600 s). No token of the session ends after it, and renewal cannot move it |
| `delegation_chain` | Who delegated to whom, with what scope, signed by the broker |
| `chain_hash` | SHA-256 of the delegation chain. For information: the broker does not check it, because the token's signature already covers the chain |
| `app_id` | Which app the agent belongs to (agents only). Removing the app stops every token that names it |

**Signature** — Ed25519 signature over `header.payload`:

The broker signs `base64(header) + "." + base64(payload)` with its Ed25519 private key. Anyone with the public key can verify the signature — if it's valid, the token hasn't been tampered with. If any claim was changed after signing, the signature check fails.

This is why the token is self-contained: the signature proves the claims are authentic without needing a database lookup.

---

## What Tokens CANNOT Do

Tokens are not magic. Understanding their limits is as important as understanding their properties.

**A token cannot be un-leaked.** If an agent's JWT appears in a log file, whoever finds it has the token for as long as it lives. The broker, and services that check with it, refuse the copy without the agent's key, but a service that only checks the signature accepts it for everything its permissions allow until it expires ([what limits a token](concepts.md#what-limits-a-token)). An operator or app token names no key, so a copy works until it expires or is revoked. This is why tokens are short-lived — the damage window is bounded.

**A token cannot enforce what you do with the data.** A token with `read:data:customers` proves the holder is allowed to read customer data. It doesn't prevent the holder from leaking that data somewhere else. Token-based authorization is about access control, not data loss prevention.

**A token cannot prove the holder is the original recipient.** If Agent A's token is stolen and used by an attacker, the token itself doesn't know. This is why AgentWrit uses challenge-response registration (proving key possession). The agent token names the key the agent registered with (`cnf.jkt`), and using it needs a fresh proof signed with that key (a `DPoP` header), at the broker and at any service that checks with `POST /v1/token/validate` ([limits](api.md#key-proof-limits)). A copy is still accepted by a service that only checks the signature itself.

**A token cannot revoke itself automatically.** When a task finishes, the token doesn't disappear. The agent should call `POST /v1/token/release` (with a key proof) to self-revoke. If the agent crashes without releasing, the token remains valid until it expires. This is acceptable because the TTL is short (minutes, not hours).

---

## Token Lifecycle

Every token in AgentWrit follows the same lifecycle, regardless of type:

```mermaid
stateDiagram-v2
    [*] --> Issued: Broker signs JWT
    Issued --> Active: nbf time reached
    Active --> Active: Used for requests
    Active --> Renewed: POST /v1/token/renew<br/>(key proof; old token revoked)
    Renewed --> Active: New JWT issued
    Active --> Released: POST /v1/token/release<br/>(key proof; self-revoke)
    Active --> Revoked: POST /v1/revoke<br/>(admin kills it)
    Active --> Expired: exp time reached
    Released --> [*]
    Revoked --> [*]
    Expired --> [*]

    note right of Active
        Every authenticated request
        checks: not expired, not revoked,
        scopes cover the endpoint
    end note

    note right of Expired
        Refused from its exp time on.
        No audit event is recorded.
    end note
```

The key insight: tokens don't just expire — they can be **renewed** (a new JWT within the same session while revoking the old one; renewal stops at the session end, `session_exp`), **released** (self-revoked by the agent when done), or **revoked** (killed by the admin at any time). All three paths are distinct.

---

## The Three Types of Token in AgentWrit

With the foundation of what tokens are and why they matter, here's what AgentWrit actually issues:

### JWT Tokens (Admin, App, Agent, Delegated)

EdDSA-signed, self-contained, carry scopes and identity. These are the "real" tokens — they're what gets presented in the `Authorization: DPoP {token}` header (with a `DPoP` proof) by agents, and in `Authorization: Bearer {token}` by apps and operators.

Four variants exist, differing only in their `sub` (subject) and `scope` claims:

| Variant | Subject format | Scopes | Lifetime |
|---------|---------------|--------|----------|
| Admin JWT | `"admin"` | `admin:launch-tokens:*`, `admin:revoke:*`, `admin:audit:*` | 5 min |
| App JWT | `"app:{appID}"` | `app:launch-tokens:*`, `app:agents:*`, `app:audit:read` | 30 min (configurable) |
| Agent JWT | `"spiffe://{domain}/agent/{orch}/{task}/{instance}"` | Task-specific (e.g. `read:data:customers`) | Set by launch token |
| Delegated JWT | Same SPIFFE format (delegate's ID) | Narrower than delegator's | Set at delegation |

They're all signed the same way, verified the same way, and revoked the same way. The difference is what's inside.

### Launch Tokens (Opaque)

NOT a JWT. A 64-character random hex string that maps to a policy record stored in the broker. The token itself carries no data — it's a lookup key.

Launch tokens exist because agents have a chicken-and-egg problem: you need a credential to get a credential. The launch token is the bootstrap mechanism — a pre-authorized, single-use, short-lived entry pass.

The critical distinction: JWT tokens are **self-contained** (verifiable from the token alone). Launch tokens are **reference tokens** (the broker must look them up). This is by design — the launch token is consumed during registration and never used again, so there's no need for it to be self-verifiable.

### Nonces (Challenge-Response)

Also not a JWT. A 64-character random hex string used during agent registration. The agent signs the nonce with its Ed25519 private key to prove key possession. The nonce is consumed immediately and expires in 30 seconds.

Nonces aren't really "tokens" in the authorization sense — they're part of the identity verification protocol. But they're stored and managed by the same infrastructure, so they're worth mentioning.

---

## What's Next?

Tokens make sense now. Next, understand who holds them and why:

**[The Three Actors →](roles.md)**
Operator, Application, Agent — each holds a different token with different authority.

Or explore related topics:

| If you want to... | Read this |
|-------------------|-----------|
| See the permission system that gives tokens their meaning | [Scopes and Permissions](scope-model.md) |
| Understand the full credential lifecycle with sequence diagrams | [The Credential Lifecycle](credential-model.md) |
| Jump straight to getting a token | [Your First Five Minutes](getting-started-user.md) |

---

*Previous: [What Is AgentWrit?](agentwrit-explained.md) · Next: [The Three Actors](roles.md)*
