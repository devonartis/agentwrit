# AgentWrit Scope Model — From First Principles

## What Is a Scope?

A scope is a permission statement. It says: **this credential holder is allowed to perform this action on this resource.**

Every credential in AgentWrit carries a list of scopes. The broker's operator and app endpoints check that the caller's scopes cover what the endpoint requires. If they don't, the request is denied with a 403. Renew, release and delegate need no scope of their own: they act on the token they are called with. For your own services, the broker says which scopes a token holds (`POST /v1/token/validate`); comparing them with the request is up to the service.

### Format: `action:resource:identifier`

Every scope has exactly three parts, separated by colons:

| Part | Example | Meaning |
|------|---------|---------|
| **action** | `read` | What you're doing |
| **resource** | `data` | What you're acting on |
| **identifier** | `customers` | Which specific instance (or `*` for all) |

Examples:

```
read:data:customers
write:logs:*
admin:revoke:*
app:launch-tokens:*
```

- **action** — what you're doing: `read`, `write`, `admin`, `app`
- **resource** — what you're acting on: `data`, `logs`, `revoke`, `launch-tokens`
- **identifier** — which specific instance: `customers`, `project-42`, or `*` (all)

The `*` wildcard in the identifier position means "any instance of this resource." So `read:data:*` covers `read:data:customers`, `read:data:orders`, `read:data:anything`.

The wildcard only works in the identifier position. In the action or resource position `*` is accepted but matches only a literal `*`. So `*:*:*` does not mean everything: an app with only that ceiling cannot create a launch token for `read:data:customers`.

### What Makes a Scope Valid?

A scope string is valid if it has three non-empty parts separated by colons. The third part may contain more colons: in `read:data:eu:customers` the identifier is `eu:customers`. There are no levels inside an identifier, so `read:data:eu` does not cover `read:data:eu:customers`. The broker doesn't maintain a registry of "known" scopes — any string in this form is accepted. This means:

- `read:data:customers` — valid
- `write:logs:project-42` — valid
- `custom:anything:you-want` — valid
- `read:data` — invalid (only two parts)
- `read::customers` — invalid (empty resource)

The broker doesn't know what `read:data:customers` means to your application. It only knows whether one scope covers another. Your application decides what the scope actually grants access to.

---

## Coverage: When Does One Scope Cover Another?

This is the core operation. Everything in the permission model reduces to this question: **does scope B cover scope A?**

B covers A when:
1. Same action (`read` == `read`)
2. Same resource (`data` == `data`)
3. Same identifier, OR B's identifier is `*`

```
Does read:data:* cover read:data:customers?
  action: read == read     ✓
  resource: data == data   ✓
  identifier: * covers customers  ✓
  → YES

Does read:data:customers cover read:data:orders?
  action: read == read     ✓
  resource: data == data   ✓
  identifier: customers ≠ orders, and customers is not *  ✗
  → NO

Does admin:revoke:* cover read:data:customers?
  action: admin ≠ read     ✗
  → NO (fails on first check)
```

### Subset Check: `ScopeIsSubset`

When we check a whole set of scopes (not just one), we ask: **is every requested scope covered by at least one scope in the allowed set?**

```
Allowed:   [read:data:*, write:logs:*]
Requested: [read:data:customers, write:logs:app-1]
  read:data:customers  → covered by read:data:*    ✓
  write:logs:app-1     → covered by write:logs:*    ✓
  → ALL COVERED → ALLOWED

Allowed:   [read:data:*]
Requested: [read:data:customers, write:logs:app-1]
  read:data:customers  → covered by read:data:*    ✓
  write:logs:app-1     → not covered by anything    ✗
  → NOT ALL COVERED → DENIED
```

This is `authz.ScopeIsSubset(requested, allowed)` — it runs at every trust boundary in the system.

---

## The Three Scope Families

Scopes in AgentWrit fall into three families. Each family belongs to a different role, and the families don't overlap.

### Admin Scopes (`admin:*:*`)

Carried by: **Admin JWT** (issued when operator authenticates with admin secret)

| Scope | What it unlocks |
|-------|----------------|
| `admin:launch-tokens:*` | Register, list, update and deregister apps (the name is historical: only apps create launch tokens) |
| `admin:revoke:*` | Revoke credentials at 4 levels (token, agent, task, chain) |
| `admin:audit:*` | Query the audit trail |

These are fixed — every Admin JWT gets all three. The admin is the operator; they get full system management.

### App Scopes (`app:*:*`)

Carried by: **App JWT** (issued when app authenticates with client_id + client_secret)

| Scope | What it unlocks |
|-------|----------------|
| `app:launch-tokens:*` | Create launch tokens for agents (within scope ceiling) |
| `app:agents:*` | Reserved: opens no route today |
| `app:audit:read` | Reserved: opens no route today |

These are also fixed — every App JWT gets all three. But what the app can put INTO a launch token is constrained by the scope ceiling (see below).

### Task Scopes (everything else)

Carried by: **Agent JWT** and **Delegated JWT**

These are the actual business permissions — what the agent is allowed to do with the resources it accesses:

```
read:data:customers
write:logs:*
execute:pipeline:deploy-prod
query:database:analytics
```

Task scopes are not predefined by the broker. They're defined by the operator when they set up the app's scope ceiling, and they're meaningful to the application that the agent is working with. The broker only knows how to compare them — coverage checks, subset checks — not what they mean.

### Reserved: admin and app scopes never reach an agent

A scope whose action is exactly `admin` or `app` is **reserved** for Admin and App JWTs. The broker refuses one everywhere a scope could reach an agent:

| Where | Answer |
|-------|--------|
| An app's scope ceiling (`POST`/`PUT /v1/admin/apps`) | 400 `invalid_request`, "admin and app permissions cannot be in an app's limit" |
| A launch token (`POST /v1/app/launch-tokens`) | 403 `forbidden`, "admin and app permissions cannot be given to agents" |
| Agent registration (`POST /v1/register`) | 403 `scope_violation`, "admin and app permissions cannot be given to agents"; the launch token is not used up |
| Delegation (`POST /v1/delegate`, with key proof) | 403 `scope_violation`, "admin and app permissions cannot be given to agents" |
| Renewal of an older agent token that holds one (`POST /v1/token/renew`; refused before the key proof is checked) | 403 `forbidden`, "admin and app permissions cannot be renewed"; the token expires on its own |

The match is exact on the first part: `application:data:x` is not reserved. If you named your own scopes `admin:…` or `app:…`, rename them (for example `admin:reports:*` → `reports:admin:*`). An app stored before this rule with a reserved scope in its ceiling is not rewritten; it is refused when it tries to use it.

As a second lock, routes that need an admin scope also require the caller to be the operator (owner `admin`), and routes that need an app scope require an app (owner `app:<id>`). A token issued before this rule that still carries such a scope opens none of them.

---

## Where Scopes Are Checked (The Enforcement Points)

This is where the design gets concrete. Scopes are checked when an app creates a launch token, when an agent registers, delegates or renews, and when a token is used on an operator or app endpoint. Each point enforces the attenuation invariant: permissions can never expand (same or narrower, never wider).

### Enforcement Point 1: App Creates Launch Token

**Where:** `AdminHdl.handleCreateLaunchToken` (only when caller is an app)

**What's checked:** The launch token's `allowed_scope` must be a subset of the app's scope ceiling.

```
App ceiling (set at registration):  [read:data:*, write:logs:*]
Launch token requested scope:       [read:data:customers]
ScopeIsSubset check:                read:data:customers ⊆ read:data:*  → ✓ ALLOWED
```

```
App ceiling:                        [read:data:*]
Launch token requested scope:       [admin:revoke:*]
ScopeIsSubset check:                admin:revoke:* ⊄ read:data:*  → ✗ DENIED (403)
Audit event:                        scope_ceiling_exceeded
```

```mermaid
sequenceDiagram
    participant App
    participant Broker
    participant Store

    App->>Broker: POST /v1/app/launch-tokens<br/>{allowed_scope: ["read:data:customers"]}
    Broker->>Store: Look up app record (by app: subject)
    Store-->>Broker: App ceiling: ["read:data:*", "write:logs:*"]
    Broker->>Broker: ScopeIsSubset(["read:data:customers"], ceiling)?
    alt Scope within ceiling
        Broker->>Broker: Create launch token
        Broker-->>App: 201 Created + launch_token
    else Scope exceeds ceiling
        Broker->>Broker: Audit: scope_ceiling_exceeded
        Broker-->>App: 403 Forbidden
    end
```

**What happens if the caller is admin, not an app?** The admin cannot create launch tokens at all. The operator route `POST /v1/admin/launch-tokens` used to skip this check; it was removed in December 2026 (TD-013, closed) and now answers 404. An admin token calling the app route gets 403.

### Enforcement Point 2: Agent Registers

**Where:** `IdSvc.Register`

**What's checked:** The agent's `requested_scope` must be a subset of the launch token's `allowed_scope`, and of the app's scope ceiling as it is now.

```
Launch token allowed_scope:   [read:data:customers]
Agent requested_scope:        [read:data:customers]
ScopeIsSubset check:          ✓ exact match → ALLOWED
```

```
Launch token allowed_scope:   [read:data:customers]
Agent requested_scope:        [read:data:customers, write:logs:*]
ScopeIsSubset check:          write:logs:* not covered → ✗ DENIED
Audit event:                  registration_policy_violation, agent_id app:<app_id>
```

**Critical ordering:** The scope check happens BEFORE the launch token is consumed. This way, a scope violation doesn't waste a single-use launch token — the app can fix the scope and try again with the same token.

### Enforcement Point 3: Agent Delegates

**Where:** `DelegSvc.Delegate`

**What's checked:** The delegated scope must be a subset of the delegator's scope, and of the app's scope ceiling as it is now (see [below](#when-the-operator-lowers-the-ceiling)).

```
Delegator scope:     [read:data:*, write:logs:*]
Requested for delegate: [read:data:customers]
ScopeIsSubset check:    ✓ → ALLOWED
```

```
Delegator scope:     [read:data:customers]
Requested for delegate: [read:data:*, write:logs:*]
ScopeIsSubset check:    read:data:* not covered by read:data:customers → ✗ DENIED
Audit event:            delegation_attenuation_violation
```

### When the Operator Lowers the Ceiling

**Where:** `app.CurrentLimit`, called when an agent renews (`RenewHdl`) and when it delegates (`DelegSvc.Delegate`)

**What's checked:** The app's scope ceiling as it is now, not as it was when the agent registered. A renewal needs the whole scope of the token to fit; a delegation only the scope being delegated.

```
App ceiling, lowered while the agent runs: [read:data:*]
Agent's token:                             [read:data:*, write:data:*]
Renew:                                     write:data:* not covered → ✗ 403, register again
Delegate [write:data:*]:                   not covered → ✗ 403
Delegate [read:data:customers]:            ✓ → ALLOWED
Audit events:                              token_renewal_failed, delegation_attenuation_violation
```

The agent's own token is not revoked: it works until its own end, which is minutes away with the default lifetimes. To stop an agent at once, revoke it.

### Enforcement Point 4: Endpoint Access

**Where:** `ValMw.RequireScope` and `ValMw.RequireAnyScope`

**What's checked:** The token's scopes must cover the scope required by the endpoint.

```
Endpoint requires:    admin:revoke:*
Token scopes:         [admin:launch-tokens:*, admin:revoke:*, admin:audit:*]
ScopeIsSubset check:  admin:revoke:* ⊆ token scopes → ✓ ACCESS GRANTED
```

```
Endpoint requires:    admin:revoke:*
Token scopes:         [read:data:customers]
ScopeIsSubset check:  admin:revoke:* not covered → ✗ 403 FORBIDDEN
Audit event:          scope_violation
```

The launch-token route has one caller type. `POST /v1/app/launch-tokens` requires `app:launch-tokens:*`, and only an app token can use it. (The operator route that used to require `admin:launch-tokens:*` was removed; that scope now guards only app registration and management.)

---

## The Attenuation Chain — How Scopes Narrow

Here's the complete flow from operator to working agent, showing how scopes narrow at each step:

```mermaid
graph TD
    subgraph "Step 1: Operator registers app"
        OP["Operator decides:<br/>This app can read data and write logs"]
        CEIL["App scope ceiling<br/>read:data:*, write:logs:*"]
    end

    subgraph "Step 2: App creates launch token"
        APP["App decides:<br/>This agent only needs to read customers"]
        LT["Launch token allowed_scope<br/>read:data:customers"]
    end

    subgraph "Step 3: Agent registers"
        AG["Agent requests:<br/>read:data:customers"]
        AGJWT["Agent JWT scope<br/>read:data:customers"]
    end

    subgraph "Step 4: Agent delegates"
        DEL["Agent delegates to sub-agent:<br/>read:data:customers"]
        DJWT["Delegated JWT scope<br/>read:data:customers"]
    end

    OP --> CEIL
    CEIL -->|"EP1: ScopeIsSubset<br/>read:data:customers ⊆ read:data:*  ✓"| LT
    APP --> LT
    LT -->|"EP2: ScopeIsSubset<br/>read:data:customers ⊆ read:data:customers  ✓"| AGJWT
    AG --> AGJWT
    AGJWT -->|"EP3: ScopeIsSubset<br/>read:data:customers ⊆ read:data:customers  ✓"| DJWT
    DEL --> DJWT

    style CEIL fill:#2e8b57,color:#fff
    style LT fill:#4169e1,color:#fff
    style AGJWT fill:#6a5acd,color:#fff
    style DJWT fill:#9370db,color:#fff
```

At every arrow, `ScopeIsSubset` enforces that the new scope is covered by the previous scope. The chain can never expand — a delegate can receive its delegator's full scope, but never exceed it.

---

## The Admin Launch Token Question (TD-013 — closed)

With the scope model understood, here is a question that was open until December 2026: **why would admin need to create launch tokens?** The answer turned out to be: it did not, and the route was removed. The rest of this section keeps the reasoning.

### The Production Path (App Creates Launch Token)

```
Operator → registers app with ceiling [read:data:*]
App      → authenticates, gets App JWT
App      → creates launch token with [read:data:customers]
           EP1 fires: read:data:customers ⊆ read:data:*  ✓
           Launch token is constrained by ceiling
Agent    → registers with launch token
           EP2 fires: requested ⊆ allowed  ✓
           Agent JWT scope ≤ launch token ≤ app ceiling
```

Every scope in the chain is audited, constrained, and traceable back to the app (via `app_id` on the launch token) and ultimately to the operator (who set the ceiling).

### The Admin Path (removed)

Until December 2026 the operator could also call `POST /v1/admin/launch-tokens`:

```
Operator → authenticates, gets Admin JWT with admin:launch-tokens:*
Operator → creates launch token with [read:data:*, write:data:*, admin:revoke:*]
           EP1 did NOT fire — caller is admin, not app
           Launch token had NO scope ceiling check
           Launch token had NO app_id (empty)
Agent    → registers with launch token
           EP2 fires: requested ⊆ allowed  ✓
           But "allowed" was never constrained
```

What was missing:
- **No ceiling enforcement.** Admin could put any scopes in the launch token. There was no check.
- **No app traceability.** The agent had no `app_id`. In the audit trail you could see who created the launch token (`created_by: "admin"`) but not which application context the agent belonged to.
- **No scope attenuation at EP1.** The first enforcement point was skipped entirely. The chain started at EP2 (agent registration) instead of EP1.

It was kept at first for two reasons: bootstrapping (test the system before any app exists) and emergencies (get an agent running if the app flow is broken). Neither is needed: registering a test app takes one command (`awrit app register --name NAME --scopes SCOPES`).

### What It Should NOT Have Been Used For

Production agent credentialing. In production:
- Every agent should trace back to an app
- Every launch token should be constrained by a scope ceiling
- The audit trail should show the full chain: operator → app → launch token → agent

The admin path broke all three of these properties.

### The Design Options (TD-013)

The question was what to do about it. These were the options:

| Option | What changes | Trade-off |
|--------|-------------|-----------|
| **A. Remove admin launch token creation** (chosen, done December 2026) | Delete `POST /v1/admin/launch-tokens` | Clean. The operator registers a dev app first, even for basic testing; the seed no longer prints a launch token |
| **B. Restrict to dev mode only** | Admin launch tokens only work when `MODE=development` | Production gets the clean model, dev keeps the convenience. Clear boundary |
| **C. Require app_id parameter** | Admin creating a launch token must specify which app it's for. Ceiling is enforced against that app's ceiling | Preserves admin convenience, adds traceability, enforces ceiling. More complex but most correct |
| **D. Separate the scope** | Split `admin:launch-tokens:*` into `admin:launch-tokens:create` and `admin:apps:*`. Admin gets app management but not launch token creation by default | Fine-grained, but adds scope complexity |

**Outcome:** Option A was chosen and is done. The route answers 404, every launch token now comes from an app inside its ceiling, and every agent belongs to an app. The scope name `admin:launch-tokens:*` was kept (TD-009), so despite its name it now guards only app registration and management.

---

## Summary

- Scopes are three-part permission strings: `action:resource:identifier`
- `*` in the identifier position is a wildcard covering all instances
- `ScopeIsSubset` is the single function that enforces all permission checks
- Scopes are checked at these points: app→launch token, launch token→agent, agent→delegate, renewal, and access to the operator and app endpoints. Registration, delegation and renewal also check the app's ceiling as it is now
- At every step, scope can never expand (same or narrower) — the attenuation invariant
- Admin scopes (`admin:*:*`), app scopes (`app:*:*`), and task scopes are three distinct families
- The operator can no longer create launch tokens: the admin route that bypassed EP1 was removed (TD-013, closed December 2026), so every launch token passes the app's ceiling check

---

## What's Next?

Scopes control what tokens can do. Next, see every credential type in detail:

**[The Credential Lifecycle →](credential-model.md)**
Every credential's claims, TTLs, and how they flow through the attenuation chain.

Or explore related topics:

| If you want to... | Read this |
|-------------------|-----------|
| See who holds which token | [The Three Actors](roles.md) |
| Try the registration flow hands-on | [Your First Five Minutes](getting-started-user.md) |
| Look up a specific API endpoint | [API Reference](api.md) |

---

*Previous: [The Three Actors](roles.md) · Next: [The Credential Lifecycle](credential-model.md)*
