# The Three Actors — Who Holds What and Why

Every token in the system is held by one of three actors. Each has a different job, a different token, and different authority. Understanding who holds what is the key to understanding how AgentWrit's security model works.

---

## The Three Actors

The system has three actors. Each has a different job and holds a different token.

| Actor | What they are | Their token |
|---|---|---|
| **Operator** | The human or script that runs and manages the broker | Admin JWT |
| **Application** | Software your organization deploys that manages its own agents | App JWT |
| **Agent** | An AI agent executing a specific task | Agent JWT |

These three should never be confused. An operator is not an application. An application is not an agent. The token architecture enforces this separation.

---

## The Admin Token — Operator Authority

**How it's obtained:** `POST /v1/admin/auth` with the master admin secret.

**What it carries:**
```
admin:launch-tokens:*
admin:revoke:*
admin:audit:*
```

**What each scope actually unlocks** (from the route guards in the code):

| Scope | Routes it opens |
|---|---|
| `admin:launch-tokens:*` | `POST/GET/PUT/DELETE /v1/admin/apps/*` — register, list, update, deregister apps. The name is historical: since December 2026 this scope guards only app management, because the operator no longer creates launch tokens. |
| `admin:revoke:*` | `POST /v1/revoke` — kill any token, agent, task, or chain |
| `admin:audit:*` | `GET /v1/audit/events` — read the full audit trail |

**What it cannot do:**
- Create launch tokens — `POST /v1/app/launch-tokens` returns 403 for an admin token, and the old operator route `POST /v1/admin/launch-tokens` was removed (404)
- Call agent endpoints (`/v1/token/renew`, `/v1/delegate`, which also need a key proof from the agent's key) meaningfully — the admin JWT has no `task_id` or `orch_id`, it does not represent an agent identity
- It expires in **5 minutes** and is not renewable

The admin token is for a human or a deployment script. It's short-lived by design — the operator authenticates, does what they need to do, and the session expires.

---

## The App Token — Bounded Application Authority

**How it's obtained:** `POST /v1/app/auth` with a `client_id` and `client_secret` that were issued when the admin registered the app.

**What it carries:**
```
app:launch-tokens:*
app:agents:*
app:audit:read
```

**What each scope actually unlocks:**

| Scope | Routes it opens |
|---|---|
| `app:launch-tokens:*` | `POST /v1/app/launch-tokens` — create a launch token, **ceiling enforced** |
| `app:agents:*` | (reserved: opens no route today) |
| `app:audit:read` | (reserved: opens no route today) |

**What it cannot do:**
- Call `POST /v1/revoke` — no `admin:revoke:*` scope
- Call `GET /v1/audit/events` — no `admin:audit:*` scope
- Register or deregister other apps
- Create a launch token that exceeds its own scope ceiling — the broker enforces this

The app token is designed for software running autonomously in production. It lasts 30 minutes (configurable between 60 seconds and 24 hours). It authenticates with `client_id` + `client_secret` — a machine-to-machine credential shape, not a human one.

---

## The Agent Token — Short-Lived Working Credential

**How it's obtained:** `POST /v1/register` — the agent presents a launch token and proves it controls its own cryptographic key.

**What it carries:** the scopes the agent asked for at registration, within what the launch token allows. Those scopes and the lifetime are its limits; the task's name is not ([what limits a token](concepts.md#what-limits-a-token)). Examples:
```
read:data:customers
write:logs:agent-run-42
```

**What the agent can do with its token:**

| Endpoint | Purpose |
|---|---|
| `POST /v1/token/validate` | External services check this token to decide if the agent is authorized |
| `POST /v1/token/renew` | Extend the session — same scope, same original TTL, old token revoked first. The app's current limit applies: more scope than it allows is refused, a longer TTL is shortened. With key proof: a `DPoP` header signed with the agent's registered key |
| `POST /v1/token/release` | Self-revoke when the task is done. With key proof |
| `POST /v1/delegate` | Create a scope-attenuated token (equal or narrower) for another registered agent, bound to that agent's key. With key proof |

The agent keeps the Ed25519 private key it registered with. Its token names that key (`cnf.jkt`), so a copied token cannot be renewed, released or handed on without it. See [API: Key proof](api.md#key-proof-dpop-header) and its [limits](api.md#key-proof-limits).

**What the agent cannot do:** call any admin or app endpoint. It has no `admin:*` or `app:*` scopes. The broker enforces this.

---

## The Central Question: Why Can't the Admin Token Create Agents?

This is the architectural question the system actually raises. Here is what the code does and why.

Only `POST /v1/app/launch-tokens` creates launch tokens. The operator route `POST /v1/admin/launch-tokens` existed until December 2026 and was removed (it now answers 404). Both routes used to call the same handler, and one check made the difference:

```go
// If caller is an app, enforce scope ceiling.
if strings.HasPrefix(claims.Sub, "app:") {
    // denied — 403 when the request exceeds the app's ceiling
}
// Admin callers: no ceiling check. Pass straight through.   <-- removed
```

Admin callers had no scope ceiling check, so a launch token made by the operator was never checked against any ceiling, and the agent registered with it belonged to no app. That was a hole in the model, not a feature, so it was closed: **every agent now belongs to an app, and every launch token passes the app's ceiling check.**

The admin is still the authority that defines ceilings. The admin secret is the root of trust: every app ceiling traces back to a decision the admin made. But the admin sets the ceiling by registering the app. It does not hand out agent credentials itself.

To credential the first agent, the operator registers an app (`awrit app register --name NAME --scopes SCOPES`), the app signs in (`POST /v1/app/auth`), and the app creates the launch token. Development and testing use the same path; the dev seed (`AA_SEED_TOKENS=true`) prints only an admin token.

The app creating launch tokens has these properties:
- The app holds its own credential — the admin secret is not embedded in production software
- The ceiling is enforced mechanically by the broker — not by developer convention or code review
- The app's blast radius is contained — if the app credential is compromised, it can only affect agents within its ceiling, not the broker itself

---

## Why the App Token Exists as a Separate Concept

This is the first principle the architecture is built around.

Without the app token, every agent is credentialed by the operator. The operator manually decides what each agent is allowed to do. If the operator's tooling is compromised, or the operator makes a mistake, there is no mechanical safety net.

With the app token, the operator makes **one decision at registration time**: what this application is allowed to delegate to its agents. After that, the application handles its own agents autonomously, and the broker enforces the ceiling on every single launch token the app creates.

The ceiling is not a suggestion. It is checked in code on every call to `POST /v1/app/launch-tokens`:

```go
if !authz.ScopeIsSubset(req.AllowedScope, appRec.ScopeCeiling) {
    // 403 — cannot exceed ceiling
}
```

---

## The Three Actors — How They Interact

```mermaid
flowchart LR
    subgraph Operator["🛡️ Operator"]
        direction TB
        OP_DESC["Human or deploy script<br/>Manages the system<br/>Holds: Admin JWT"]
    end

    subgraph Application["📦 Application"]
        direction TB
        APP_DESC["Software running in production<br/>Manages its own agents<br/>Holds: App JWT"]
    end

    subgraph Agent["🤖 Agent"]
        direction TB
        AG_DESC["AI agent executing a task<br/>Does the actual work<br/>Holds: Agent JWT"]
    end

    Operator -->|"registers app<br/>sets scope ceiling"| Application
    Application -->|"creates launch token<br/>ceiling enforced"| Agent
    Agent -.->|"can delegate to<br/>sub-agents"| Agent
    Operator -->|"can revoke<br/>any credential"| Application
    Operator -->|"can revoke<br/>any credential"| Agent

    classDef op fill:#16213e,stroke:#0f3460,color:#fff
    classDef app fill:#0f3460,stroke:#53a8b6,color:#fff
    classDef ag fill:#2b4865,stroke:#256d85,color:#fff

    class Operator op
    class Application app
    class Agent ag
```

---

## The Authority Chain in One Picture

```mermaid
flowchart TB
    SECRET["🔑 Admin Secret<br/><i>Root of trust — sent to the broker only at sign-in, never expires</i>"]
    ADMIN["🛡️ Admin JWT<br/><i>5 min · human/script — manages the system</i>"]
    APP["📦 App JWT<br/><i>30 min · software — manages its own agents</i>"]
    LAUNCH["🎫 Launch Token<br/><i>30s · one-time-use — delivered to the agent</i>"]
    AGENT["🤖 Agent JWT<br/><i>Task TTL · specific agent — does the work</i>"]
    DELEG["🔗 Delegated JWT<br/><i>Sub-agent — subset of parent scope, max 5 levels</i>"]

    SECRET -->|"authenticates"| ADMIN
    ADMIN -->|"registers App<br/>sets scope ceiling"| APP
    APP -->|"creates launch token<br/>ceiling enforced ✓"| LAUNCH
    LAUNCH -->|"agent registers<br/>proves key ownership"| AGENT
    AGENT -->|"delegates<br/>scope can never expand"| DELEG

    classDef root fill:#1a1a2e,stroke:#e94560,color:#fff,stroke-width:2px
    classDef admin fill:#16213e,stroke:#0f3460,color:#fff
    classDef app fill:#0f3460,stroke:#53a8b6,color:#fff
    classDef launch fill:#533483,stroke:#e94560,color:#fff
    classDef agent fill:#2b4865,stroke:#256d85,color:#fff
    classDef deleg fill:#334756,stroke:#548ca8,color:#fff

    class SECRET root
    class ADMIN admin
    class APP app
    class LAUNCH launch
    class AGENT agent
    class DELEG deleg
```

At every step, authority can never expand. The admin defines what apps can do. Apps define what agents can do. Agents define what sub-agents can do. A delegate can receive its delegator's full scope or less — but never more. The admin, as root of trust, is the ceiling above everything.

---

## Quick Reference: Who Can Call What

| Endpoint | Admin JWT | App JWT | Agent JWT |
|---|---|---|---|
| `POST /v1/admin/auth` | — (produces it) | ✗ | ✗ |
| `POST /v1/app/auth` | ✗ | — (produces it) | ✗ |
| `POST /v1/admin/apps` | ✓ | ✗ | ✗ |
| `GET /v1/admin/apps` | ✓ | ✗ | ✗ |
| `PUT /v1/admin/apps/{id}` | ✓ | ✗ | ✗ |
| `DELETE /v1/admin/apps/{id}` | ✓ | ✗ | ✗ |
| `POST /v1/app/launch-tokens` | ✗ | ✓ (ceiling enforced) | ✗ |
| `POST /v1/register` | ✗ | ✗ | — (produces agent JWT) |
| `POST /v1/token/validate` (public, needs no token) | ✓ | ✓ | ✓ |
| `POST /v1/token/renew` (with key proof) | ✗ | ✗ | ✓ |
| `POST /v1/token/release` (the token's own holder) | ✓ | ✓ | ✓ (with key proof) |
| `POST /v1/delegate` (with key proof) | ✗ | ✗ | ✓ |
| `POST /v1/revoke` | ✓ | ✗ | ✗ |
| `GET /v1/audit/events` | ✓ | ✗ | ✗ |

---

---

## What's Next?

You know who holds which token. Next, understand what those tokens can actually *do*:

**[Scopes and Permissions →](scope-model.md)**
The `action:resource:identifier` format, coverage rules, and the enforcement points.

Or explore related topics:

| If you want to... | Read this |
|-------------------|-----------|
| See every credential's claims and TTLs | [The Credential Lifecycle](credential-model.md) |
| Understand the full registration flow hands-on | [Your First Five Minutes](getting-started-user.md) |
| See the plain-language version for sales teams | [What Is AgentWrit?](agentwrit-explained.md) |

---

*Previous: [Foundations](foundations.md) · Next: [Scopes and Permissions](scope-model.md)*

