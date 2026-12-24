# AgentWrit Credential Model — From First Principles

## The Core Guarantee

**Permissions can never expand as they flow through the system. Each credential can grant the same scope as its creator or less — but never more.**

This is the invariant that every design decision in AgentWrit traces back to. An operator sets up an app with a permission ceiling. The app creates launch tokens within that ceiling. Agents register with launch tokens and get scoped credentials. Agents can delegate to other agents with the same scope or narrower. At every step, `ScopeIsSubset` enforces the ceiling — a delegate can receive its delegator's full scope, but never exceed it.

If an agent is compromised, the blast radius is provably contained to whatever scope it was granted. And the operator can kill it instantly at four levels of granularity.

---

## The Problem This Solves

AI agents need credentials to access resources — databases, APIs, other services. The standard approach is to give them API keys or service account tokens.

That creates three security failures:

1. **Over-permissioned.** The API key has access to everything the service account can do. An agent that only needs to read one customer record is holding credentials that can read all customer records, modify them, delete them, and access every other resource the service account touches.

2. **Long-lived.** The API key doesn't expire. An agent that finishes its 2-minute task is still holding valid credentials 24 hours later. If those credentials leak — via logs, a compromised orchestrator, or an agent that gets hijacked — the attacker has a permanent key.

3. **Unattributable.** Twenty agents sharing one API key means you can't tell which agent did what. The audit trail shows "service-account-prod accessed customer-data" but not which task, which orchestrator, or which delegation chain led to that access.

AgentWrit eliminates all three by issuing short-lived, scope-attenuated, individually-identifiable credentials with a tamper-evident audit trail.

---

## Scopes: The Permission Model

Before looking at credentials, you need to understand scopes — they're the permission system that every credential carries.

### Format

Every scope follows the pattern **`action:resource:identifier`**:

```
read:data:customers       — read the customers resource
write:logs:*              — write to any log resource
admin:revoke:*            — admin revocation on any target
app:launch-tokens:*       — app-level launch token operations
```

The `*` wildcard matches any identifier for that action:resource pair.

### Attenuation Rule

A set of requested scopes is valid only when **every scope is covered** by at least one scope in the allowed set. Coverage means: same action, same resource, and either the same identifier or the allowed identifier is `*`.

```
Allowed:    ["read:data:*", "write:logs:*"]
Requested:  ["read:data:customers"]           → ✓ covered by read:data:*
Requested:  ["read:data:customers", "admin:revoke:*"] → ✗ admin:revoke:* not covered
```

This check (`authz.ScopeIsSubset`) runs at every trust boundary in the system:
- When an app creates a launch token (requested scope vs app's ceiling)
- When an agent renews (the token's scope vs the app's current ceiling) or delegates (the delegated scope vs the same)
- When an agent registers (requested scope vs launch token's allowed scope, and vs the app's current ceiling)
- When an agent delegates (delegated scope vs delegator's scope)
- When a request hits a protected endpoint (required scope vs token's scope)

### The Scopes in the System

| Scope pattern | Carried by | Purpose |
|--------------|-----------|---------|
| `admin:launch-tokens:*` | Admin JWT | Manage apps (the name is historical; the operator no longer creates launch tokens) |
| `admin:revoke:*` | Admin JWT | Revoke credentials at any of 4 levels |
| `admin:audit:*` | Admin JWT | Query the audit trail |
| `app:launch-tokens:*` | App JWT | Create launch tokens for agents (within ceiling) |
| `app:agents:*` | App JWT | Reserved: opens no route today |
| `app:audit:read` | App JWT | Reserved: opens no route today |
| `read:data:*`, `write:logs:*`, etc. | Agent JWT | Task-specific permissions — whatever the launch token allows |

Admin and app scopes are fixed at issuance. Agent scopes are dynamic — they're whatever the launch token's `allowed_scope` permits, further constrained by what the agent requests at registration.

---

## The Six Credentials

The system has six distinct credentials. Each one exists because the previous one can't do something that's needed — they build on each other.

```mermaid
graph TD
    subgraph "Operator Bootstrap"
        AS["1. Admin Secret<br/>Permanent root credential"]
    end

    subgraph "Session Credentials"
        AJ["2. Admin JWT<br/>5 min · admin:* scopes"]
        APJ["3. App JWT<br/>30 min · app:* scopes"]
    end

    subgraph "Agent Bootstrap"
        LT["4. Launch Token<br/>30s · single-use · scope ceiling"]
    end

    subgraph "Working Credentials"
        AGJ["5. Agent JWT<br/>task TTL · task-specific scope"]
        DJ["6. Delegated JWT<br/>narrower scope + chain provenance"]
    end

    AS -->|"authenticate"| AJ
    AJ -->|"register app"| APJ
    APJ -->|"create launch token"| LT
    LT -->|"register agent<br/>(challenge-response)"| AGJ
    AGJ -->|"delegate<br/>(scope attenuation)"| DJ

    style AS fill:#8b0000,color:#fff
    style AJ fill:#b8860b,color:#fff
    style APJ fill:#2e8b57,color:#fff
    style LT fill:#4169e1,color:#fff
    style AGJ fill:#6a5acd,color:#fff
    style DJ fill:#9370db,color:#fff
```

---

### 1. Admin Secret

**What it is:** A shared secret configured at broker startup. Either plaintext (hashed to bcrypt on load) or a pre-computed bcrypt hash in the config file.

**Why it exists:** The system needs a root of trust. Someone must be able to bootstrap the broker — register the first app and set up the permission structure (the app then creates launch tokens). The admin secret is that starting point.

**What it can do:** One thing only — exchange itself for an Admin JWT via `POST /v1/admin/auth`. It cannot directly create tokens, revoke anything, or touch any other endpoint.

**How it's protected:**
- Rejected at startup if empty or matches the weak secret denylist (`"change-me-in-production"`)
- Plaintext is wiped from the config struct after hashing
- Compared using bcrypt (constant-time, resistant to brute force)
- The auth endpoint is rate-limited per address to slow down guessing. Put the broker behind a reverse proxy that sets `X-Forwarded-For` itself

**How it dies:** It doesn't. Rotation requires restarting the broker with a new secret.

---

### 2. Admin JWT

**Why the admin secret isn't enough:** You don't want to send the root secret on every request. The Admin JWT is a short-lived, scoped, auditable session credential. Authenticate once, then use the JWT for all admin operations until it expires.

**What it is:** An EdDSA-signed JWT, `sub: "admin"`, carrying the full admin scope set.

**Scopes granted:** `admin:launch-tokens:*`, `admin:revoke:*`, `admin:audit:*`

**What these scopes unlock:**

| Scope | Endpoints | What you can do |
|-------|-----------|----------------|
| `admin:launch-tokens:*` | `POST/GET/PUT/DELETE /v1/admin/apps/*` | Full app lifecycle — register, list, inspect, update ceiling, deregister |
| `admin:revoke:*` | `POST /v1/revoke` | Kill switch at 4 levels: token, agent, task, chain |
| `admin:audit:*` | `GET /v1/audit/events` | Query the tamper-evident audit trail with filters |

**Lifetime:** 5 minutes default, operator-configurable via `AA_ADMIN_TOKEN_TTL` (env var, seconds). Not renewable. Authenticate again when it expires. (TD-010 resolved 2026-04-10 — the value was previously hardcoded as `adminTTL = 300`.)

**How it dies:** Expiry, or explicit revocation by another admin session.

> **TD-013 — Closed (December 2026):** `admin:launch-tokens:*` used to let the admin create launch tokens with ANY scopes and no ceiling. Option A was chosen and done: the operator route `POST /v1/admin/launch-tokens` was removed, so the operator can no longer create launch tokens at all. The scope keeps its name but now guards only the app-management routes.

---

### 3. App JWT

**Why the Admin JWT isn't enough:** In production, apps manage their own agents. You don't want every orchestrator or CI pipeline to hold the admin secret. Apps need their own identity and their own credentials, constrained by a permission ceiling the operator set.

**What it is:** An EdDSA-signed JWT, `sub: "app:{appID}"`, carrying app-level scopes.

**How an app gets created:**
1. Operator authenticates → gets Admin JWT
2. Operator calls `POST /v1/admin/apps` with the app's name, scope ceiling, and optional per-app TTL
3. Broker returns `client_id`, `client_secret` (shown once, never stored in plaintext), and the registered scope ceiling

**How the app authenticates:**
1. App calls `POST /v1/app/auth` with `client_id` + `client_secret`
2. Broker verifies via bcrypt, returns App JWT
3. This endpoint is rate-limited per client_id to slow down guessing

**Scopes granted:** `app:launch-tokens:*`, `app:agents:*`, `app:audit:read`

**The scope ceiling — this is the critical constraint:**

When the operator registers an app, they set a **scope ceiling** — the maximum permissions that app can ever delegate to its agents. The app cannot create a launch token with scopes outside its ceiling.

```mermaid
graph TB
    subgraph "Operator sets ceiling at registration"
        Ceiling["App scope ceiling<br/>read:data:*, write:logs:*"]
    end

    subgraph "App creates launch token"
        LT1["✓ Allowed<br/>read:data:customers"]
        LT2["✗ Rejected (403)<br/>admin:revoke:*"]
    end

    Ceiling -->|"ScopeIsSubset check"| LT1
    Ceiling -.->|"not covered"| LT2

    style Ceiling fill:#2e8b57,color:#fff
    style LT1 fill:#4169e1,color:#fff
    style LT2 fill:#8b0000,color:#fff
```

This is enforced in `AdminHdl.handleCreateLaunchToken` — every caller is an app, so the handler always looks up the app record and checks `authz.ScopeIsSubset(requested, appRec.ScopeCeiling)`. If it fails, the request is denied and an audit event (`scope_ceiling_exceeded`) is recorded.

**Lifetime:** Per-app TTL (default 1800s / 30 min, configurable between 60s and 24h at registration). Not renewable. If the app is deregistered, its credentials and tokens stop working immediately and its unused launch tokens register no agent. Every agent it registered is stopped too, with everything those agents handed on (agent tokens issued before the `app_id` claim existed are the exception: they end at their session end, or when the operator revokes the agent).

---

### 4. Launch Token

**Why the App JWT isn't enough:** The agent needs its *own* credential — not the app's. But the agent has nothing yet. It can't authenticate because it hasn't been registered. The launch token bridges this gap: it's a pre-authorized, one-time entry pass that the agent trades for its own JWT.

**What it is:** An opaque 64-character hex string. Not a JWT — no signature, no claims embedded in the token itself. It's a random secret that maps to a policy record stored in the broker.

**The policy record:**

| Field | Purpose |
|-------|---------|
| `agent_name` | Human-readable label for the agent this token authorizes |
| `orch_id` | Orchestrator name, set by the app (required); the agent gets it at registration |
| `task_id` | Task name, set by the app (required); the agent gets it at registration |
| `allowed_scope` | Scope ceiling — agent's requested scope must be a subset |
| `max_ttl` | Maximum JWT lifetime the agent can get (seconds); never above the app's `token_ttl` |
| `single_use` | Always true: consumed after one successful registration (`single_use:false` is refused with 400) |
| `expires_at` | When this token becomes invalid: 1 to 30 seconds from creation, as the app asked (default 30; a longer request is refused with 400) |
| `created_by` | JWT subject of the app that created it (`app:{id}`) |
| `app_id` | Originating app's ID |

**Who creates it:**
- An authenticated app via `POST /v1/app/launch-tokens` — scope ceiling enforced. This is the only way: the operator route `POST /v1/admin/launch-tokens` was removed in December 2026 (TD-013).

**How the agent uses it:**

```mermaid
sequenceDiagram
    participant App
    participant Agent
    participant Broker

    App->>Broker: Create launch token<br/>(orch_id, task_id, allowed_scope,<br/>max_ttl, single_use)
    Broker-->>App: launch_token (64-hex)

    App->>Agent: Deliver launch token<br/>(env var, orchestrator, etc.)

    Agent->>Broker: GET /v1/challenge
    Broker-->>Agent: nonce (64-hex, 30s TTL)

    Agent->>Agent: Sign nonce with<br/>Ed25519 private key

    Agent->>Broker: POST /v1/register
    Note over Broker: Validate launch token<br/>Check scope ⊆ allowed<br/>Verify nonce signature<br/>Consume launch token<br/>Generate SPIFFE ID<br/>Issue agent JWT

    Broker-->>Agent: agent_id + access_token + expires_in
```

**The challenge-response step matters:** The agent proves it holds an Ed25519 private key by signing a nonce. This cryptographically binds the agent's identity to a key pair, so the agent can't register as the holder of a key it does not have. The agent token names that key (`cnf.jkt`), and the agent keeps the private key: renewing, releasing or handing on the token needs a fresh proof signed with it, so a copied token cannot be renewed, released or handed on ([limits](api.md#key-proof-limits)).

**How it dies:** Consumed on first successful registration, or expired after its TTL (at most 30 seconds). If the agent never registers, the token simply expires.

---

### 5. Agent JWT

**Why the launch token isn't enough:** The launch token is a one-time bootstrap credential. The agent needs an ongoing credential to prove its identity on every request — to renew its session, to delegate to sub-agents, to release its credential when done.

**What it is:** An EdDSA-signed JWT with a SPIFFE-format subject identifying the specific agent instance, carrying task-specific scopes.

**Key claims:**

| Claim | What it carries | Why it matters |
|-------|----------------|---------------|
| `sub` | `spiffe://{domain}/agent/{orchID}/{taskID}/{instanceID}` | Globally unique identity — encodes orchestrator, task, and instance |
| `scope` | `["read:data:customers"]` | Exactly what this agent is allowed to do — subset of launch token's ceiling |
| `task_id` | `"task-789"` | Which task this agent was created for, as named by the app in the launch token — revocation target |
| `orch_id` | `"orch-456"` | Which orchestrator launched this agent, as named by the app in the launch token — traceability |
| `app_id` | `"app-my-pipeline-a1b2c3"` | Which app this agent belongs to, taken from the launch token. Removing the app stops every token that names it |
| `jti` | `"a1b2c3d4..."` | Unique token ID, used to revoke it |
| `exp` | Unix timestamp | When this token becomes invalid (set by launch token's max_ttl, which is at most the app's `token_ttl`; clamped by global MaxTTL and never later than `session_exp`). On renewal and delegation the app's `token_ttl` as it is then is the limit |
| `sid` | `"9f2c4e7a..."` | The agent's session, started at registration. The same on every renewal, so one agent's renewals can be followed as one session |
| `session_exp` | Unix timestamp | Hard end of the session: registration time + `AA_MAX_SESSION_TTL` (default 3600 s). Signed into the token, so a restart or a changed setting cannot move it |
| `delegation_chain` | `[]` | Empty for directly-issued tokens. Populated when delegated |
| `chain_hash` | `""` | SHA-256 of the delegation chain, for information: the token's signature is what protects the chain. Empty when no delegation |
| `cnf.jkt` | `"kPrK_qmx..."` | RFC 7638 thumbprint of the key the agent registered with. Renew, release and delegate need a proof signed with this key (`DPoP` header, see [API: Key proof](api.md#key-proof-dpop-header)) |

**What the agent can do with this token:**

```mermaid
stateDiagram-v2
    [*] --> Active: POST /v1/register

    Active --> Active: Use for authorized operations
    Active --> Renewed: POST /v1/token/renew<br/>(with key proof)
    Active --> Released: POST /v1/token/release<br/>(with key proof)
    Active --> Revoked: POST /v1/revoke (admin)
    Active --> Expired: TTL passes

    Renewed --> Active: Fresh timestamps,<br/>same scope + original TTL,<br/>within the app's current limit,<br/>never past session_exp
    Renewed --> Revoked: POST /v1/revoke
    Renewed --> Expired: TTL passes

    note right of Renewed
        Old token is revoked BEFORE
        new one is issued. This prevents
        two valid tokens from coexisting.
        TTL carries forward from the original —
        renewal cannot escalate lifetime.
        At the session end renewal is
        refused (403); the agent registers
        again with a new launch token.
    end note

    note left of Released
        Self-revocation. Agent is done
        with its task and voluntarily
        surrenders the credential.
    end note
```

| Action | Endpoint | What happens |
|--------|----------|-------------|
| **Validate** | `POST /v1/token/validate` | External apps submit this token to check if it's valid before granting resource access. Public endpoint — no auth required on the endpoint itself |
| **Renew** | `POST /v1/token/renew` (with key proof) | Agent gets a fresh token within its session. Old token revoked first, new token issued with same scope, `sid`, `session_exp`, `cnf`, `app_id` and the original TTL, shortened to the app's current `token_ttl` and so it ends no later than `session_exp`. Prevents TTL escalation (SEC-A1). Refused with 403 when the scope is above the app's current ceiling (not revoked). Refused with 403 once the token already ends at `session_exp` (not revoked; it works until then). Needs a proof signed with the agent's key |
| **Release** | `POST /v1/token/release` (with key proof) | Agent self-revokes. Task is done, surrender the credential. A second release answers 401. Needs a proof signed with the agent's key |
| **Delegate** | `POST /v1/delegate` (with key proof) | Create a token with the same or narrower scope, inside the app's current ceiling, for another registered agent (see Credential 6). Needs a proof signed with the agent's key |

**How it dies:** Expiry, self-release, admin revocation (at 4 levels), removal of its app, or superseded by renewal (old token revoked before new one issued).

---

### 6. Delegated JWT

**Why the agent JWT isn't enough:** Multi-agent workflows require agents to hand off work to other agents. Agent A has `read:data:*` but only needs Agent B to read customer records. Delegation creates a new JWT for Agent B with only `read:data:customers` — narrower scope, full provenance chain.

**What it is:** Structurally the same as an Agent JWT, but with a non-empty `delegation_chain` and `chain_hash`. It has its own JTI, its own SPIFFE subject (the delegate's identity), its own expiry, and its own key binding: `cnf.jkt` names the receiving agent's registered key, not the giver's. Its `app_id` is the app both agents belong to. Only the receiver can release it or hand it on. It's a distinct credential.

**How delegation works:**

```mermaid
graph TD
    subgraph "Agent A"
        SA["scope: read:data:*, write:logs:*<br/>chain: []"]
    end

    subgraph "Agent B (delegated from A)"
        SB["scope: read:data:customers<br/>chain: [A delegated read:data:*, write:logs:* at T1]"]
    end

    subgraph "Agent C (delegated from B)"
        SC["scope: read:data:customers<br/>chain: [A→B delegation records]"]
    end

    SA -->|"POST /v1/delegate (key proof: A's key)<br/>scope must be ⊆ A's scope"| SB
    SB -->|"POST /v1/delegate (key proof: B's key)<br/>scope must be ⊆ B's scope"| SC

    subgraph "Rejected"
        BAD["B requests write:data:*<br/>Not in B's scope → 403"]
    end
    SB -.->|"✗"| BAD

    style SA fill:#6a5acd,color:#fff
    style SB fill:#9370db,color:#fff
    style SC fill:#b19cd9,color:#fff
    style BAD fill:#8b0000,color:#fff
```

**Each delegation records who did what:**

| Field | Value |
|-------|-------|
| `agent` | Delegator's SPIFFE ID |
| `scope` | Scope the delegator held at time of delegation |
| `delegated_at` | UTC timestamp |
| `signature` | Ed25519 signature by the broker's key over the three fields above (not checked later; the token's signature protects the chain) |

The complete chain is hashed (SHA-256) into the `chain_hash` claim. That hash needs no key, so anyone can compute it: on its own it does not show that a chain is genuine. What protects the chain is the broker's signature on the token, which covers the chain and the hash. The broker refuses a token in which either was changed. It does not check the hash or the record signatures separately.

**Constraints:**
- Scope can never expand — `authz.ScopeIsSubset(delegated, delegator)` enforced (same or narrower, never wider)
- Maximum chain depth: **5 levels** — prevents unbounded delegation
- Delegate must be a registered agent in the store — no delegation to unknown identities
- Both agents must belong to the same app — an app's access never crosses into another app
- No delegation to itself or back to an agent already in its chain — that would be a spare copy of the agent's own access
- Lifetime can never extend — a delegated token ends no later than the token that made it; a longer `ttl` is shortened and `expires_in` gives the real lifetime
- A delegated token cannot be renewed — for longer work, the agent that gave it delegates again

---

## Revocation: The Kill Switch

When something goes wrong — compromised agent, runaway task, poisoned delegation chain — the operator needs to shut it down. AgentWrit provides four revocation levels, each targeting a different blast radius:

```mermaid
graph LR
    Admin["Operator<br/>admin:revoke:*"]

    Admin --> T["token<br/>Kill ONE credential<br/>Target: JTI"]
    Admin --> A["agent<br/>Kill ALL credentials<br/>for one identity<br/>Target: SPIFFE ID"]
    Admin --> TK["task<br/>Kill ALL credentials<br/>for one app's task<br/>Target: app ID + task_id"]
    Admin --> C["chain<br/>Kill the root's own token<br/>and all handed down from it<br/>Target: root agent ID"]

    style T fill:#daa520,color:#000
    style A fill:#cd853f,color:#000
    style TK fill:#d2691e,color:#fff
    style C fill:#8b4513,color:#fff
    style Admin fill:#8b0000,color:#fff
```

| Level | Target | When to use it |
|-------|--------|---------------|
| `token` | JTI string | One specific credential is compromised. Kill it, leave everything else running |
| `agent` | SPIFFE ID | The agent itself is compromised. Kill every credential it holds and every token handed on through it, at any depth |
| `task` | App ID and task_id | A task has gone wrong. Kill all of that app's agents working on it, across all its orchestrators, and all access handed to them or on through them |
| `chain` | Root delegator agent ID | A delegation chain is poisoned. Kill the compromised root's own token and every token handed down from it |

An `agent` cancel is matched against the token's owner and against every agent in its signed delegation chain. So in a chain A → B → C, cancelling B also stops what B handed to C; A's token and C's own registration token keep working. A `token` cancel stops that one token only.

A `task` cancel is matched against the token's `task_id` and against the task in the ID of the token's owner and of every agent in its delegation chain. So if A (task-a) hands access to B (task-b), cancelling either task stops the handed-on token; cancelling task-b leaves A's own token working. The broker also refuses to hand access to an agent whose task is cancelled, and to register a new agent on that task.

The app must match too: the cancel names an app, and the token's signed `app_id` says whose agent it is. Apps choose their own task names, so without this a cancel would also stop another app's agents that happen to use the same name. Access is handed on only inside one app, so one `app_id` covers the whole delegation chain. Where the app is not known the cancel reaches further: an agent token issued before the `app_id` claim is stopped by any app's cancel of its task name, and a task cancel saved before cancels named an app stops that name in every app.

A `chain` cancel names the agent at the root of a tree. It stops that agent's own token and every token whose delegation chain starts with that agent. It does not stop other agents' own registration tokens, or a token the named agent was handed by another agent. Naming an agent in the middle of a chain A → B → C stops B's own registration token and what B handed on from it, not what A handed to B or what B passed to C from that: use `agent` for that. `agent` stops everything `chain` stops and more.

Revocation is checked on every authenticated request and on validate, inside `TknSvc.Verify`. A revoked token gets a 401 immediately, the same answer as any bad token, and `ValMw` records `token_revoked_access` naming its owner. Revocation entries are persisted to SQLite and rebuilt from disk on broker restart.

---

## The Complete Trust Chain

```mermaid
flowchart TB
    SECRET["🔑 Admin Secret<br/><i>Permanent, root of trust</i>"]
    
    ADMIN["🛡️ Admin JWT<br/><i>5 min · admin:* scopes</i>"]
    
    subgraph Production Path
        APP_REG["App Registration<br/><i>One-time · sets scope ceiling</i>"]
        APP_JWT["📦 App JWT<br/><i>30 min · ceiling-constrained</i>"]
        LAUNCH_P["🎫 Launch Token<br/><i>30s · scope ≤ ceiling</i>"]
        AGENT_P["🤖 Agent JWT<br/><i>Task TTL · scope ≤ launch token</i>"]
        DELEG["🔗 Delegated JWT<br/><i>scope ≤ delegator · max depth 5</i>"]
    end


    SECRET --> ADMIN
    ADMIN --> APP_REG
    APP_REG --> APP_JWT
    APP_JWT --> LAUNCH_P
    LAUNCH_P --> AGENT_P
    AGENT_P --> DELEG

    classDef root fill:#1a1a2e,stroke:#e94560,color:#fff,stroke-width:2px
    classDef admin fill:#16213e,stroke:#0f3460,color:#fff
    classDef prod fill:#0f3460,stroke:#53a8b6,color:#fff

    class SECRET root
    class ADMIN admin
    class APP_REG,APP_JWT,LAUNCH_P,AGENT_P,DELEG prod
```

At every arrow, the scope can never expand — same or narrower, never wider. Issuing a credential is recorded, every token has a defined lifetime, and the operator can revoke any token and remove any app. That's the design.

---

## Endpoint Reference — What Credential Opens What Door

**Public (no credential required):**

| Endpoint | Purpose |
|----------|---------|
| `GET /v1/challenge` | Get a nonce for agent registration |
| `POST /v1/register` | Agent registration (requires launch token + signed nonce in body) |
| `POST /v1/token/validate` | Check if a token is valid (token in body; an agent token also needs the agent's proof) |
| `POST /v1/admin/auth` | Operator authenticates with admin secret |
| `POST /v1/app/auth` | App authenticates with client_id + client_secret |
| `GET /v1/health` | Broker liveness check |
| `GET /v1/metrics` | Prometheus metrics scrape |

**Agent JWT required (`DPoP` scheme):**

| Endpoint | Purpose |
|----------|---------|
| `POST /v1/token/renew` | Fresh token within the session (same scope, same original TTL, within the app's current limit, never past `session_exp`); with key proof |
| `POST /v1/token/release` | Self-revoke when done; with key proof |
| `POST /v1/delegate` | Create narrower-scope token for another agent; with key proof |

**Admin JWT required (Bearer + scope check):**

| Endpoint | Required scope | Purpose |
|----------|---------------|---------|
| `POST/GET/PUT/DELETE /v1/admin/apps/*` | `admin:launch-tokens:*` | Full app lifecycle |
| `POST /v1/revoke` | `admin:revoke:*` | Revoke at 4 levels |
| `GET /v1/audit/events` | `admin:audit:*` | Query audit trail |

**App JWT required (Bearer + scope check):**

| Endpoint | Required scope | Purpose |
|----------|---------------|---------|
| `POST /v1/app/launch-tokens` | `app:launch-tokens:*` | Create launch tokens (ceiling-constrained) |

---

## What's Next?

You've seen every credential in the system. Next, understand why we built it this way:

**[Design Decisions →](design-decisions.md)**
The reasoning behind every major architectural choice — JWTs, Ed25519, SPIFFE, hash-chained audit, and more.

Or explore related topics:

| If you want to... | Read this |
|-------------------|-----------|
| Integrate these credentials into your agent code | [Getting Started: Developer](getting-started-developer.md) |
| Deploy and manage the broker in production | [Getting Started: Operator](getting-started-operator.md) |
| Look up endpoint details | [API Reference](api.md) |

---

*Previous: [Scopes and Permissions](scope-model.md) · Next: [Design Decisions](design-decisions.md)*
