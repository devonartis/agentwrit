# Concepts — The Security Pattern Behind AgentWrit

AgentWrit implements the Ephemeral Agent Credentialing pattern — a security architecture purpose-built for AI agents. This page covers the full pattern: the industry context, the six principles, and all eight components that work together to eliminate the credential exposure problem.

---

## The AI Agent Credential Crisis

Modern AI systems deploy autonomous agents that complete tasks in minutes: analyzing customer data, processing transactions, orchestrating multi-step workflows, and accessing sensitive resources. These agents spawn dynamically, operate independently, and terminate upon task completion.

Traditional identity and access management (IAM) systems -- OAuth, AWS IAM, service accounts -- were designed for a different world:

- **Long-lived services** with persistent identities
- **Deterministic workloads** with predictable behavior
- **Permissions defined at deploy time**, not at task time
- **Services that never need to verify each other's** identity directly

AI agents break every one of these assumptions:

- **Ephemeral instances** with lifetimes measured in minutes
- **Non-deterministic behavior** driven by LLM decisions
- **Task-specific permissions** needed at runtime, not deploy time
- **Autonomous operation** without human review of each action
- **Multi-agent systems** where agents must authenticate to each other
- **Delegation chains** where agents spawn or invoke other agents

### The Scale of the Problem

Recent industry research quantifies the severity:

- **97% of non-human identities have excessive privileges** (Entro Security 2025)
- **80% of IT professionals have seen AI agents act unexpectedly** or perform unauthorized actions (SailPoint 2025)
- **Machine identities now outnumber humans 45:1 to 92:1** in enterprise environments
- **Only 20% of organizations have formal processes** for offboarding and revoking API keys
- **40% of non-human identities are unused but remain enabled** (OWASP NHI Top 10)

### Industry Recognition

The AI agent identity crisis is now formally recognized across major standards bodies:

- **OWASP Top 10 for Agentic Applications (2026)** identifies ASI03 (Identity and Privilege Abuse) and ASI07 (Insecure Inter-Agent Communication) as critical risks
- **Cloud Security Alliance** published "Agentic AI Identity and Access Management: A New Approach" (August 2025) declaring traditional IAM "fundamentally inadequate"
- **NIST IR 8596 (Cyber AI Profile)** explicitly calls for "issuing AI systems unique identities and credentials"
- **IETF WIMSE Working Group** is standardizing workload identity specifically addressing AI agent scenarios

### Quantifying the Risk

Consider a multi-agent orchestration system with 100 concurrent agents, each completing tasks in 2 minutes but holding standard 15-minute OAuth tokens:

| Metric | Value |
|--------|-------|
| Unnecessary credential lifetime per agent | 13 minutes (15 min token - 2 min task) |
| Total unnecessary exposure per cycle | 1,300 agent-minutes |
| Daily exposure across 1,000 cycles | 21,666 agent-hours of unnecessary credential exposure |

This represents a massive attack surface where stolen credentials remain valid long after legitimate work completes. Every minute a credential exists beyond its task is a minute an attacker can use it.

---

## The Ephemeral Agent Credentialing Pattern

AgentWrit implements the **Ephemeral Agent Credentialing** pattern, a security architecture built on six principles:

1. **Identity Ephemeral by Default** -- Every agent instance receives a unique, non-reusable identity
2. **Task-Scoped Authorization** -- The app gives each agent only the permissions its task needs. The permissions are the limit, not the task's name ([what limits a token](#what-limits-a-token))
3. **Zero-Trust Enforcement** -- Every request is authenticated and authorized independently
4. **Automatic Expiration** -- Credentials expire on their own within minutes by default, and an agent can release its token as soon as the task is done
5. **Accountability** -- Issuing, handing on and revoking credentials, and most refusals, are recorded in a tamper-evident audit trail
6. **Delegation Chain Integrity** -- Multi-agent workflows maintain cryptographic proof of authorization lineage

These principles manifest as **eight concrete components** that work together to eliminate the credential exposure problem:

```mermaid
flowchart TB
    subgraph pattern["Ephemeral Agent Credentialing Pattern"]
        direction TB
        C1["C1: Ephemeral Identity Issuance<br/>Challenge-response + SPIFFE IDs"]
        C2["C2: Short-Lived Task-Scoped Tokens<br/>JWTs with action:resource:identifier scope"]
        C3["C3: Zero-Trust Enforcement<br/>Per-request validation, no implicit trust"]
        C4["C4: Automatic Expiration & Revocation<br/>Time-based + 4-level revocation"]
        C5["C5: Tamper-Evident Audit Logging<br/>Hash-chained trail"]
        C6["C6: Agent-to-Agent Mutual Auth<br/>Go package, not in the running broker"]
        C7["C7: Delegation Chain Verification<br/>Scope attenuation + chain in the signed token"]
    end

    C1 -->|"issues identity for"| C2
    C2 -->|"validated by"| C3
    C3 -->|"checks"| C4
    C1 & C2 & C3 & C4 -->|"recorded in"| C5
    C6 -->|"uses identities from"| C1
    C6 -->|"validates tokens via"| C3
    C7 -->|"attenuates"| C2
    C7 -->|"revocable via"| C4
```

---

## The 8 Components

Each component follows the same structure: the **problem** it solves, the **solution** it provides, a **diagram** of the flow, and what **AgentWrit implements** concretely.

---

### Component 1: Ephemeral Identity Issuance

**Problem:** How does an AI agent prove who it is? Traditional systems use long-lived credentials like API keys or service account passwords. But an agent that exists for 2 minutes should not carry credentials that last for months. And if 100 agents share one service account, you cannot tell which agent did what.

**Solution:** Each agent instance receives a unique, cryptographically-bound identity through a challenge-response flow. The agent proves it holds a private key by signing a nonce (a one-time random challenge). The broker then assigns a SPIFFE-format identity that encodes the agent's orchestration context, task context, and instance identity.

The SPIFFE ID format:

```
spiffe://{trust_domain}/agent/{orchestration_id}/{task_id}/{instance_id}
```

For example: `spiffe://agentwrit.local/agent/orch-456/task-789/a1b2c3d4`

**Who names a task:** the app, not the agent. The app sets `orch_id` and `task_id` when it creates the launch token (both required; each one path segment of up to 128 letters, digits, dot, dash or underscore). The agent that registers with that token gets those names in its SPIFFE ID, its token and its audit entries. It may repeat them in the register request, but a different value is refused with 403 `name_mismatch` and the launch token is not used up. The broker generates the instance ID.

This identity is globally unique per agent instance, includes task context and orchestration lineage, and is signed into the token together with the agent's Ed25519 key, so nobody can change it without breaking the signature. A copied token still carries the same identity: [What limits a token](#what-limits-a-token) says where a copy is refused.

```mermaid
sequenceDiagram
    participant Agent
    participant Broker

    Agent->>Broker: GET /v1/challenge
    Broker-->>Agent: { nonce: "64-char-hex", expires_in: 30 }

    Note over Agent: Sign nonce bytes<br/>with Ed25519 private key

    Agent->>Broker: POST /v1/register<br/>{ launch_token, nonce, public_key,<br/>signature, requested_scope }

    Note over Broker: 1. Validate fields<br/>2. Check launch token and names<br/>3. Verify scope subset<br/>4. Consume nonce (one-time)<br/>5. Validate Ed25519 public key<br/>6. Verify nonce signature<br/>7. Consume launch token<br/>8. Generate SPIFFE ID<br/>9. Issue JWT token<br/>10. Persist agent record

    Broker-->>Agent: { agent_id: "spiffe://...", access_token: "jwt", expires_in: 300 }
```

**What AgentWrit implements:**
- `GET /v1/challenge` returns a 64-character hex nonce with a 30-second TTL
- `POST /v1/register` performs the full 10-step registration flow
- Ed25519 signatures verify agent identity cryptographically
- SPIFFE IDs follow the standard format using the `go-spiffe/v2` library for validation
- Nonces are single-use and expire after 30 seconds, preventing replay attacks

---

### Component 2: Short-Lived Task-Scoped Tokens

**Problem:** How do you limit what an agent can access? A customer-analysis agent should read customer records for one specific customer -- not have write access to the entire database. And its credentials should last only as long as the task, not a minute longer.

**Solution:** AgentWrit issues JWT tokens with narrow scope limited to specific resources and actions. The scope format is `action:resource:identifier` (for example, `read:customers:12345`). Token TTL defaults to 5 minutes -- long enough for a task, short enough to limit exposure.

Scope attenuation is a one-way operation: permissions can never expand. A delegate can receive the same scope as its creator or less, but never more. When an agent registers, its requested scope must be covered by what the launch token allows. This ensures least-privilege access at every step.

```mermaid
stateDiagram-v2
    [*] --> Issued: Agent registers or<br/>receives delegation
    Issued --> Valid: Cryptographic signature<br/>verified on first use

    Valid --> Valid: Used for authorized requests
    Valid --> Renewed: POST /v1/token/renew<br/>(before expiration, key proof)
    Valid --> Released: POST /v1/token/release<br/>(task complete, key proof)
    Valid --> Expired: TTL elapsed
    Valid --> Revoked: Admin revokes at any<br/>of 4 levels

    Renewed --> Valid: Fresh timestamps,<br/>same scope + identity
    Renewed --> Expired: TTL elapsed
    Renewed --> Revoked: Admin revokes

    Released --> [*]: Token explicitly completed<br/>(audit logged)
    Expired --> [*]: Token is permanently unusable
    Revoked --> [*]: Token is permanently unusable
```

**What AgentWrit implements:**
- JWTs signed with EdDSA (Ed25519), containing claims: `iss`, `sub` (SPIFFE ID), `aud`, `scope`, `task_id`, `orch_id`, `delegation_chain`, `chain_hash`, `jti`, `sid`, `session_exp`, `cnf`, `app_id` (agent tokens: the app the agent belongs to), `exp`, `nbf`, `iat`
- Agent tokens are bound to the agent's registered key (`cnf.jkt`, RFC 7638 thumbprint); renew, release and delegate need a fresh proof signed with that key in a `DPoP` header (RFC 9449 format, Ed25519), so a copied token cannot be renewed, released or handed on. Exceptions: agent tokens issued before this change (no key named) can still be released or delegated until they expire, and a proof obtained together with its token can be used once within its 30 seconds. Used proofs are remembered per broker process only, and the proof does not cover the request body ([limits](api.md#key-proof-limits))
- Scope format: `action:resource:identifier` with wildcard `*` support in the identifier position
- Default TTL of 300 seconds (5 minutes), configurable via `AA_DEFAULT_TTL`
- Scope attenuation enforced at registration, delegation, and app-authenticated launch token creation
- Token renewal via `POST /v1/token/renew` (with key proof) issues fresh timestamps while preserving identity, scope, key binding and original TTL (clamped by MaxTTL and the app's current `token_ttl`); it is refused when the scope is above the app's current ceiling
- Token release via `POST /v1/token/release` (with key proof) signals task completion (optional but recommended for audit clarity)

#### What limits a token

A token is limited by its permissions (`scope`) and its lifetime. **It is not limited to one task.** `task_id` says which task the agent was registered for; a handed-on token carries the task of the agent that started the chain. The broker uses it for the agent's ID, the audit trail and task-level revocation, and does not compare it with what the token is being used for. A token with `read:customers:*` can read every customer, as often as its holder likes, until it expires or is revoked. To keep an agent to one job, give it only the permissions that job needs, such as `read:customers:12345`.

What someone who steals an agent token can do depends on whether they also have the agent's private key:

| The thief has | At the broker | At a service that sends the token and proof to `POST /v1/token/validate` | At a service that only checks the signature itself |
|---|---|---|---|
| The token only | Cannot renew it, release it or hand it on | Refused | Accepted for everything its permissions allow, until it expires. Such a service does not see a revocation either |
| The token and the key | Can renew it until the agent's session ends (1 hour after registration by default) and hand its access to other agents of the same app | Accepted for everything its permissions allow, until the session ends or it is revoked | Accepted for everything its permissions allow, until the session ends. A revocation stops renewal, so access then ends when the current token expires |

A handed-on token cannot be renewed, so it ends at its own expiry in every case. The first row has a few exceptions, such as tokens issued before key binding: see [key proof limits](api.md#key-proof-limits). Operator and app tokens name no key, so whoever copies one can use it until it expires or is revoked.

---

### Component 3: Zero-Trust Enforcement

**Problem:** How do you verify every request? In traditional systems, once a client authenticates, subsequent requests may ride on session state or network-level trust. But an agent operating autonomously cannot be trusted based on where it sits on the network or what it did previously.

**Solution:** Every single request is authenticated and authorized independently. There is no session state, no cookie-based trust, and no network-location trust. The validation pipeline checks the full chain: signature validity, token expiration, scope match, and revocation status.

```mermaid
flowchart LR
    A["Incoming Request<br/>+ Token and Key Proof"] --> B{"Extract<br/>token"}
    B -->|"Missing"| Z1["401 Unauthorized"]
    B -->|"Present"| C{"Verify EdDSA<br/>signature"}
    C -->|"Invalid"| Z2["401 Invalid Token"]
    C -->|"Valid"| D{"Check token<br/>expiration"}
    D -->|"Expired"| Z3["401 Token Expired"]
    D -->|"Valid"| E{"Check<br/>revocation"}
    E -->|"Revoked"| Z4["401 Token Verification Failed"]
    E -->|"Not revoked"| F{"Check scope<br/>matches endpoint"}
    F -->|"Insufficient"| Z5["403 Insufficient Scope"]
    F -->|"Sufficient"| G["Request Allowed"]
```

**What AgentWrit implements:**
- `ValMw` (validation middleware) wraps every protected endpoint, performing the full pipeline on every request
- `ValMw.RequireScope` checks that the token's scope covers the endpoint's requirement
- No session caching -- tokens are verified from scratch on each request
- Revocation is checked against all 4 levels (token, agent, task, chain) on every validation
- Refusals by `ValMw` are recorded in the audit trail, and so are sign-ins, registrations, and tokens issued, renewed, released, handed on or revoked. The broker does not see calls to your services. A service that needs a record of each access must keep its own
- Error responses are sanitized -- `ValMw` returns a generic `"token verification failed"` message regardless of the specific failure reason, preventing information leakage about token state
- Global `SecurityHeaders` middleware sets `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `X-Frame-Options: DENY` on responses, with HSTS added when TLS is enabled
- Global `MaxBytesBody` middleware limits all request bodies to 1 MB, protecting against oversized payloads

---

### Component 4: Automatic Expiration and Revocation

**Problem:** How do you stop a compromised agent? If an agent is hijacked through prompt injection or a runtime exploit, its credentials must be invalidated immediately -- not after a 15-minute OAuth timer runs out. And different incidents require different blast radii: sometimes you revoke one token, sometimes every token in a task.

**Solution:** Two complementary mechanisms work together. Time-based expiration ensures tokens die automatically when their TTL elapses. Active revocation provides four levels of granularity for immediate credential invalidation, each with a different blast radius.

```mermaid
flowchart TB
    subgraph levels["4 Revocation Levels"]
        direction TB
        L1["Token Level<br/>Revoke by JTI"]
        L2["Agent Level<br/>Revoke by SPIFFE ID"]
        L3["Task Level<br/>Revoke by app and task_id"]
        L4["Chain Level<br/>Revoke by root delegator"]
    end

    subgraph blast["Blast Radius"]
        direction TB
        B1["Single credential<br/>1 token invalidated"]
        B2["All credentials for one agent<br/>Every token for that SPIFFE ID"]
        B3["All credentials for one app's entire task<br/>and all access handed to or by its agents"]
        B4["The root's own token<br/>and every token handed down from it"]
    end

    L1 --> B1
    L2 --> B2
    L3 --> B3
    L4 --> B4

    style L1 fill:#e8f5e9,stroke:#66bb6a,color:#1b5e20
    style B1 fill:#e8f5e9,stroke:#66bb6a,color:#1b5e20
    style L2 fill:#fff3e0,stroke:#ffb74d,color:#e65100
    style B2 fill:#fff3e0,stroke:#ffb74d,color:#e65100
    style L3 fill:#fce4ec,stroke:#f06292,color:#880e4f
    style B3 fill:#fce4ec,stroke:#f06292,color:#880e4f
    style L4 fill:#f3e5f5,stroke:#ba68c8,color:#4a148c
    style B4 fill:#f3e5f5,stroke:#ba68c8,color:#4a148c
```

| Level | When to Use | Target |
|-------|-------------|--------|
| **Token** | Single credential stolen or leaked | The token's JTI |
| **Agent** | Agent instance compromised (prompt injection, exploit); also stops what it handed on | The agent's SPIFFE ID |
| **Task** | Entire task is suspect (data poisoning, wrong inputs); also stops what its agents were handed and what they handed on, and no new agent of that app can register on the task. Another app's task of the same name keeps working | The app ID and the task_id |
| **Chain** | Delegation chain exploited (privilege escalation); stops the root's own token and everything handed down from it | The root delegator's agent ID |

**What AgentWrit implements:**
- `RevSvc` maintains revocation lists at all 4 levels, persisted to SQLite for durability across broker restarts
- `POST /v1/revoke` requires admin scope (`admin:revoke:*`)
- Every token validation checks all 4 revocation levels via `RevSvc.IsRevoked()`
- Removing an app stops the app's own tokens, every agent it registered and everything those agents handed on, also after a broker restart
- Time-based expiration is enforced during signature verification -- expired tokens are rejected regardless of revocation state
- Revocation events are recorded in the audit trail

---

### Component 5: Tamper-Evident Audit Logging

**Problem:** How do you know what happened? When an incident occurs, you need to reconstruct exactly which agents accessed which resources, in what order, and whether any actions were unauthorized. Logs that can be modified after the fact are worthless for forensics.

**Solution:** An append-only, hash-chained audit trail records what the broker issues, hands on and revokes, changes to apps, and most refusals. Each event includes a SHA-256 hash of the previous event, creating a tamper-evident chain. If an event is changed or removed, the chain no longer fits, and the broker reports it at its next start. That has limits, see [what the chain does not show](#what-the-chain-does-not-show).

```mermaid
flowchart LR
    subgraph chain["Hash Chain Structure"]
        direction LR
        E0["Genesis Event<br/>prev_hash: 000...000<br/>hash: SHA-256 of its fields"]
        E1["Event N<br/>prev_hash: hash of N-1<br/>hash: SHA-256 of its fields"]
        E2["Event N+1<br/>prev_hash: hash of N<br/>hash: SHA-256 of its fields"]
        E3["Event N+2<br/>prev_hash: hash of N+1<br/>hash: SHA-256 of its fields"]
    end

    E0 -->|"hash feeds into"| E1
    E1 -->|"hash feeds into"| E2
    E2 -->|"hash feeds into"| E3
```

**How an event's hash is computed.** It is the SHA-256, in lowercase hex, of this text:

```
agentwrit-audit-v2
<name>:<length>:<value>
<name>:<length>:<value>
...
```

- One line for each field that `GET /v1/audit/events` returns for the event, except `hash`, sorted by field name. Every line ends with a line feed, the first and the last too.
- `<length>` is the number of bytes of the value in UTF-8. Numbers are written in decimal.
- A field that is empty, 0 or not in the JSON has no line.
- `timestamp` is the text the API returns.
- `prev_hash` is the `hash` of the event before it, or 64 zeros for the first event.

The length says where each value ends, so two different events never produce the same text, as long as every field name has only small letters, digits and `_`, as the broker's do. If you check a log, refuse one with any other name: a name has no length in front of it, so it could hide a field. Example: the event `id` `evt-000001`, `timestamp` `2026-12-23T19:00:00.5Z`, `event_type` `token_revoked`, `agent_id` `naïve | x`, `outcome` `success`, `deleg_depth` 2, `prev_hash` 64 zeros and nothing else has the hash `8e17b5b5623761e9edc83df7d881e970e3768106cc566edcf84905dcd413080d`.

**Events saved by earlier versions** keep the hash they have. It is the SHA-256 of these 13 values joined with `|`: `prev_hash`, `id`, `timestamp`, `event_type`, `agent_id`, `task_id`, `orch_id`, `detail`, `resource`, `outcome`, `deleg_depth`, `deleg_chain_hash`, `bytes_transferred`, with 0 for a number that is not there. Events carry no mark saying which rule they use: try the new rule first, then the old one. The old rule counts only if `prev_hash` is 64 lowercase hex digits.

Some early events hold bytes that are not valid UTF-8, for example from a request path. The API shows each such byte as `U+FFFD` (`�`), so the old hash of that event cannot be recomputed from what the API returns, and an event nobody touched looks changed. Check it through the seal instead: its line in the seal is made from what the API shows. The broker writes that seal before any other new event except `audit_log_check_failed`. If another new event comes first, treat the event as changed: a seal needs no key, so a later one proves nothing. Treat it as changed, too, if its `prev_hash` or saved `hash` is not 64 lowercase hex digits: the seal takes the saved hash as it is. The broker reads the bytes themselves, so its `audit_log_check_failed` event can count a change that the file cannot show: [Common Tasks](common-tasks.md#check-the-audit-log-from-outside) says how to compare.

**The seal.** An earlier event's own hash is not enough to check it. So at the first start after an upgrade the broker writes one event, `audit_log_sealed`, with the detail `old_entries=<n> old_gaps=<n> sha256=<hash>`. That hash is the SHA-256 of one line for each event before the seal, in order: the event's hash under the new rule, a space, the `hash` it was saved with, and a line feed. A change to any of those events, or a removed one, no longer fits the seal. `old_gaps` counts earlier events that do not link to the one before them. Early versions left an event out when it could not be saved, so a gap that was there before the upgrade is not proof that someone removed one. The seal says nothing about changes made before it was written. If you go back to an earlier version and upgrade again, the next start adds another seal.

A seal that does not fit protects nothing. The next start then adds a new one, and the one that does not fit stays in the log. There are two possible reasons: someone changed the log, or you went back to v1.0.0 on a log with gaps. v1.0.0 numbers new events by counting the saved ones, so some can get free numbers in front of the seal. To tell the two apart, compute the seal's hash again without the events in front of it that use the old rule and have a `timestamp` later than the seal's. If it fits then, the events that were sealed are unchanged and all there, and only the events you left out were added. If it still does not fit, treat the log as changed.

**The broker checks the log at every start**, before it serves. It goes through all saved events in order of their number and counts three kinds of problem:

| Name | Meaning |
|---|---|
| `changed` | The event's hash fits neither rule |
| `missing` | An event that is not under the old rule does not link to the one before it |
| `bad_seals` | A seal does not fit the events before it |

If it finds any, it keeps serving, because otherwise anyone able to change one row could turn off every credential. It says so in four places until the log is replaced: `GET /v1/health` answers `degraded` with the number in `audit_integrity_problems`, the gauge `agentwrit_audit_integrity_problems` has the same number, the broker log names the first events it found, and each start adds one `audit_log_check_failed` event. [Troubleshooting](troubleshooting.md#the-saved-audit-log-does-not-check-out) says what to do. Gaps between events under the old rule are logged as a warning and not counted, for the reason above.

An event whose `id` is not one the broker writes comes first in the log. So does one whose number is more than 1,000,000,000 above the number before it, so that no single row can use up the numbers for new events. A time that cannot be read is shown as `0001-01-01T00:00:00Z`. All of these are reported as problems.

#### What the chain does not show

The hashes need no key, so anyone can check them, and anyone can compute them:

- Someone who can write to the database file, changes an event and recomputes every hash after it, while the broker is stopped or just before it stops, leaves a log that checks out. The same goes for the seal.
- Events cut off the end of the log while the broker is stopped, or just before it stops, leave no trace in it.
- Someone who can write to the database file can also add an event at the end.
- They can also change the table itself, for example with a trigger that alters or deletes events as they are saved. If the database does not add an event, the broker counts it in `audit_unsaved_events`. Anything else shows at the next start at the earliest, within the limits above.
- Events the broker held and could not save before it stopped are lost ([details](api.md#audit-events-that-cannot-be-saved)).
- Changes made before the log was sealed cannot be proven.
- A broker that is itself taken over can write or answer what it likes.

To detect the first two, keep the `id` and `hash` of the last event somewhere the broker's server cannot write to. The broker writes both to its log at every start and every clean stop, as `saved audit log | entries=<n>, last_id=<id>, last_hash=<hash>`, so sending the broker log to another machine is enough. Later, check that the audit log still has that event with that hash; the script described next does it with `--seen`. The same lines show an event added at the end while the broker was stopped: after a clean stop, the next start must name the same event as the stop did. At the log level `quiet` this line is not written.

**Checking the log from outside.** Somebody who does not trust the broker can check an exported log with a short script, or with a program of their own that follows the rules above. [Common Tasks](common-tasks.md#check-the-audit-log-from-outside) has the steps.

**What AgentWrit implements:**
- `AuditLog` provides append-only storage with automatic hash chaining using SHA-256
- Audit events persist to SQLite (configured via `AA_DB_PATH`); if no database path is set, events are stored in memory only
- Event types covering the full lifecycle: `admin_auth`, `admin_auth_failed`, `launch_token_issued`, `launch_token_denied`, `launch_token_reused`, `agent_registered`, `registration_policy_violation`, `token_issued`, `token_revoked`, `token_renewed`, `token_released`, `token_renewal_failed`, `key_proof_failed`, `delegation_created`, `token_auth_failed`, `token_revoked_access`, `scope_violation`, `scope_ceiling_exceeded`, `delegation_attenuation_violation`, `app_registered`, `app_registration_denied`, `app_authenticated`, `app_auth_failed`, `app_updated`, `app_update_denied`, `app_deregistered`, `audit_log_sealed`, `audit_log_check_failed`
- Structured audit fields include: `resource` (resource being accessed), `outcome` (`success` or `denied`), `deleg_depth` (delegation chain depth), `deleg_chain_hash` (chain integrity hash), `bytes_transferred` (data size)
- The log masks values that follow the words `secret`, `password`, `token_value` and `private_key`. It does not recognize names, email addresses or other personal data, so keep those out of the app, agent, task and orchestrator names you choose. How the masking works: a list made only of well-formed permissions (`action:resource:identifier`) is stored as written, whatever a permission is named; inside any other value the caller chose it masks to the end of that value or list and keeps the rest of the entry, elsewhere a sensitive word before the first `=` or `: ` masks everything after it
- Text a caller chose is quoted in `detail` unless it is plain, and unprintable characters are escaped (see [API Reference](api.md))
- `GET /v1/audit/events` supports filtering by `agent_id`, `task_id`, `event_type`, `outcome`, `since`, `until`, with pagination via `limit` and `offset`
- Every event includes `hash` and `prev_hash`, so you can check the trail yourself, within the limits above

---

### Component 6: Agent-to-Agent Mutual Authentication (not in the running broker)

**Status:** this is what the pattern asks for. AgentWrit has the handshake as a Go package with unit tests (`internal/mutauth`), but the broker does not use it: no route offers it and no agent is protected by it.

**Problem:** How do agents verify each other? In multi-agent workflows, Agent A may need to request data from Agent B. Without mutual authentication, a rogue agent could impersonate Agent B and intercept sensitive data, or impersonate Agent A to trick Agent B into performing unauthorized actions.

**Solution in the pattern:** A 3-step cryptographic handshake where both agents present and validate each other's credentials. The initiating agent generates a challenge nonce. The responding agent signs it with its Ed25519 key. The initiator verifies the signature against the responder's registered public key. Anti-spoofing checks ensure that the agent presenting credentials is the same agent the token was issued to.

```mermaid
sequenceDiagram
    participant A as Agent A (Initiator)
    participant Store as Broker Store
    participant B as Agent B (Responder)

    Note over A: Step 1: Initiate
    A->>Store: Verify own token is valid
    A->>Store: Verify Agent B exists
    Note over A: Generate 32-byte hex nonce

    A->>B: HandshakeReq { initiator_id, token, nonce }

    Note over B: Step 2: Respond
    B->>Store: Verify Agent A's token
    Note over B: Anti-spoof: token.sub == declared initiator_id?
    Note over B: Sign nonce with own Ed25519 key
    Note over B: Generate counter-nonce

    B-->>A: HandshakeResp { responder_id, token, nonce_signature, counter_nonce }

    Note over A: Step 3: Complete
    A->>Store: Look up Agent B's registered public key
    Note over A: Anti-spoof: token.sub == declared responder_id?
    Note over A: Verify nonce signature with Agent B's public key

    Note over A,B: Mutual authentication complete.<br/>Both agents verified.
```

**What the broker does today:**
- Agents register with the broker via `POST /v1/register` and get a unique SPIFFE ID and a token bound to their key
- An agent that receives a request from another agent can check that agent's token with `POST /v1/token/validate`, passing on the key proof that came with the request. The answer names the agent and its permissions, and covers expiry, revocation and the key proof
- That checks one side only. To know who is answering, the calling agent has to check the other side the same way, or use TLS certificates
- The broker does not publish its public key. `/v1/health` does not contain it

---

### Component 7: Delegation Chain Verification

**Problem:** How do you prevent privilege escalation in multi-agent workflows? When Agent A delegates work to Agent B, which delegates to Agent C, how do you ensure that Agent C only has the permissions it legitimately needs? Without verification, a malicious agent could forge delegation claims to access resources it was never authorized to touch.

**Solution:** A delegation chain where permissions can never expand at each hop (same scope or narrower, never wider). Each delegation step adds a record to the chain, and the chain travels inside the token. The broker signs the whole token, so changing the chain breaks the token's signature. Maximum delegation depth is limited to 5 hops.

```mermaid
sequenceDiagram
    participant A as Agent A<br/>scope: read:data:*
    participant Broker
    participant B as Agent B<br/>scope: read:data:customers

    A->>Broker: POST /v1/delegate (key proof signed by A)<br/>{ delegate_to: B, scope: ["read:data:customers"], ttl: 60 }

    Note over Broker: 1. Verify depth < 5<br/>2. Verify scope is subset<br/>(read:data:customers subset of read:data:*)<br/>3. Verify Agent B exists<br/>4. Sign delegation record<br/>5. Verify Agent B, its task and the access<br/>handed on are not revoked<br/>6. Compute chain_hash = SHA256(chain)<br/>7. Issue token for Agent B

    Broker-->>A: { access_token: "jwt-for-B",<br/>delegation_chain: [{ agent: A, scope: "read:data:*",<br/>signature: "..." }], chain_hash: "sha256..." }

    Note over A: Deliver token to Agent B

    Note over B: Agent B can now use this token.<br/>Scope limited to read:data:customers.<br/>Cannot escalate to read:data:* or write:*.
```

Scope attenuation rules at each delegation hop:

| Delegator Scope | Valid Delegation | Invalid Delegation |
|-----------------|------------------|-------------------|
| `read:data:*` | `read:data:customers` | `write:data:*` (different action) |
| `read:data:customers` | `read:data:customers` | `read:data:*` (broader identifier) |
| `read:data:*` and `write:data:*` | `read:data:customers` | Adding `admin:*` (new scope) |

**What AgentWrit implements:**
- `DelegSvc` manages the delegation flow with scope attenuation enforcement
- Maximum delegation depth of 5 hops, enforced before processing
- Each delegation record also carries its own signature by the broker's Ed25519 key. Nothing checks that signature later: the signature on the token is what protects the chain
- Chain hash is SHA-256 of the JSON-serialized delegation chain, embedded in the `chain_hash` JWT claim. The broker does not compare it later
- Chain-level revocation (`POST /v1/revoke` with `level: "chain"`) invalidates the root agent's own token and every token handed down from it
- Default delegation token TTL is 60 seconds

---

### Component 8: Operational Observability

**Problem:** How do you know the credential system is healthy? Agents come and go in seconds. If the broker is silently dropping registrations, issuing tokens with wrong scopes, or experiencing latency spikes, no one notices until agents start failing in production. Traditional application monitoring (CPU, memory, disk) doesn't tell you whether the security system is working correctly.

**Solution:** The broker exposes structured metrics, health checks, and error contracts that make security-relevant operational state visible to monitoring systems. Every request produces a structured log entry. Tokens, registrations, operator sign-ins and revocations are counted; most refused requests are in the audit trail. Health checks report not just "up/down" but whether the database is connected and how many audit events have been recorded.

**What AgentWrit implements:**

- `internal/obs/obs.go` provides structured logging (`Ok`, `Warn`, `Fail`, `Trace`) and Prometheus metrics:
  - `agentwrit_tokens_issued_total` (by scope) — are tokens being issued?
  - `agentwrit_tokens_revoked_total` (by level) — is revocation working?
  - `agentwrit_registrations_total` (by status) — are agents registering successfully?
  - `agentwrit_admin_auth_total` (by status) — are admin logins working?
  - `agentwrit_active_agents` — registrations since the broker started. It never goes down, so it does not show how many agents are active
  - `agentwrit_audit_events_total` — total audit trail size
  - `agentwrit_audit_write_duration_seconds` — audit write latency
  - `agentwrit_db_errors_total` — database error count
  - `agentwrit_launch_tokens_created_total` — launch tokens created
  - `agentwrit_launch_token_reuse_attempts_total` — every refused attempt to use a launch token that was already used
  - `agentwrit_audit_events_loaded` — events loaded from SQLite on startup
  - `agentwrit_audit_unsaved_events` — audit events that could not be saved yet
  - `agentwrit_audit_integrity_problems` — problems found in the saved audit log at startup
- `GET /v1/health` returns `{"status":"ok","version":"2.0.0","uptime":N,"db_connected":true,"audit_events_count":N,"audit_unsaved_events":0,"audit_integrity_problems":0}` (`status` is `"degraded"` while either of the last two is above 0)
- `GET /v1/metrics` exposes all Prometheus metrics for scraping
- `internal/problemdetails/problemdetails.go` provides RFC 7807 `application/problem+json` error responses with request IDs, enabling correlation between client errors and broker logs. An unknown path (404) and a wrong method (405) answer in plain text, with the request ID in the `X-Request-ID` header only
- Every HTTP request is logged with method, path, status code, latency, and request ID via `handler.LoggingMiddleware`

---

## Pattern Component → Code Reference

The broker implements seven of the 8 components of the [Ephemeral Agent Credentialing v1.4](https://github.com/devonartis/AI-Security-Blueprints/blob/main/patterns/ephemeral-agent-credentialing/versions/v1.4-technical.md) pattern. Component 6 exists as a Go package that the broker does not use:

| # | Pattern Component | Go Packages | Key Endpoints |
|---|---|---|---|
| 1 | Ephemeral Identity Issuance | `identity`, `handler`, `store` | `GET /v1/challenge`, `POST /v1/register` |
| 2 | Short-Lived Task-Scoped Tokens | `token`, `cfg` | `POST /v1/token/renew` (with key proof), `POST /v1/token/validate` |
| 3 | Zero-Trust Enforcement | `authz`, `token` | Every authenticated endpoint (ValMw middleware) |
| 4 | Automatic Expiration & Revocation | `revoke`, `token`, `handler` | `POST /v1/revoke`, `POST /v1/token/release` (with key proof) |
| 5 | Tamper-Evident Audit Logging | `audit`, `store` | `GET /v1/audit/events` |
| 6 | Agent-to-Agent Mutual Auth | `mutauth` | Go API only (not HTTP-exposed) |
| 7 | Delegation Chain Verification | `deleg`, `token` | `POST /v1/delegate` (with key proof) |
| 8 | Operational Observability | `obs`, `handler`, `problemdetails` | `GET /v1/health`, `GET /v1/metrics` |

---

## Threat Model Summary

Understanding what AgentWrit defends against -- and what it does not -- is essential for proper deployment.

### What We Defend Against

| Threat | How AgentWrit Mitigates |
|--------|------------------------|
| **Credential theft** | The broker, and services that check with it, refuse a copied agent token without the agent's key. Where a copy is accepted, short lifetimes (minutes by default) limit how long. See [what limits a token](#what-limits-a-token). |
| **Compromised agents** | The agent's permissions limit what it can reach. Unique identity per instance prevents cross-agent access. Revocation enables immediate invalidation. |
| **Lateral movement** | Scope boundaries prevent accessing resources outside the token's permissions. Zero-trust validation on every request. |
| **Agent impersonation** | Registering proves that the agent holds its key, and the identity is signed into its token. The broker, and services that check with it, then ask for a proof made with that key. Agents that call each other directly must check each other's tokens: the broker has no agent-to-agent handshake. |
| **Delegation exploitation** | Scope attenuation is one-way (narrow only). The delegation chain is inside the signed token, so its holder cannot edit it. Depth limit (5) prevents unbounded chains. |
| **Malicious insiders** | A tamper-evident audit trail creates accountability. Scope enforcement limits what even authorized users can issue. |
| **Rogue/misbehaving agents** | Credentials expire regardless of agent behavior. An operator can revoke them earlier; the broker does not look for unusual behavior. |

### What We Do NOT Defend Against

| Threat | Why It Is Out of Scope |
|--------|----------------------|
| **Credential service compromise** | If the broker itself is compromised, all guarantees fail. The broker is the root of trust and must be protected as critical infrastructure. |
| **LLM-level attacks** | Prompt injection may cause agents to misuse legitimate credentials. AgentWrit limits the blast radius but cannot prevent the attack itself. Requires LLM guardrails as a complementary control. |
| **Data poisoning** | Corrupted training data affects agent decisions at a layer below credential management. |
| **Physical access** | An attacker with physical access can extract signing keys. Physical security is a separate concern. |
| **Cryptographic breaks** | The pattern assumes Ed25519, SHA-256, and TLS remain secure. |
| **Denial of service** | A determined attacker could disrupt credential issuance. Requires infrastructure-level mitigations. |

### Trust Boundaries

```mermaid
flowchart TB
    subgraph root["Root of Trust"]
        Broker["Credential Service (Broker)<br/>Must be protected as critical infrastructure"]
    end

    subgraph orchestrators["Trusted Within Policy"]
        Orch["Orchestrators<br/>Trusted to request appropriate credentials<br/>but validated against policy limits"]
    end

    subgraph agents["Not Trusted Beyond Credentials"]
        AgentA["Agent A<br/>Validated per-request"]
        AgentB["Agent B<br/>Validated per-request"]
    end

    subgraph resources["Independent Validation"]
        RS["Resource Servers<br/>Trust broker signatures<br/>but independently validate<br/>expiration, scope, revocation"]
    end

    subgraph audit["Append-Only"]
        AuditTrail["Audit Trail<br/>Trusted to record accurately<br/>Shows most later changes"]
    end

    Broker -->|"issues admin / app / agent credentials to"| Orch
    Broker -->|"issues agent credentials to"| AgentA
    Broker -->|"issues agent credentials to"| AgentB
    Broker -->|"answers token checks from"| RS
    AgentA -->|"presents tokens to"| RS
    AgentB -->|"presents tokens to"| RS
    Broker -->|"records events in"| AuditTrail
    RS -->|"records each access in"| OwnLog["Its own access log"]

    style Broker fill:#e3f2fd,stroke:#42a5f5,color:#0d47a1
    style Orch fill:#e8f5e9,stroke:#66bb6a,color:#1b5e20
    style AgentA fill:#fff3e0,stroke:#ffb74d,color:#e65100
    style AgentB fill:#fff3e0,stroke:#ffb74d,color:#e65100
    style RS fill:#fce4ec,stroke:#f06292,color:#880e4f
    style AuditTrail fill:#f3e5f5,stroke:#ba68c8,color:#4a148c
```

---

## How AgentWrit Compares

| Capability | Shared Service Accounts | OAuth 2.0 (15-min tokens) | Cloud IAM (AWS/Azure/GCP) | AgentWrit |
|------------|------------------------|---------------------------|---------------------------|-----------|
| Unique identity per agent | No -- all agents share one identity | Possible but not default | Possible with workload identity | Yes -- every instance gets a SPIFFE ID |
| Narrowly scoped credentials | No -- broad permissions | Token scope exists but rarely task-specific | IAM conditions can scope | Yes -- `action:resource:identifier`, chosen for each agent |
| Credential lifetime | Months or years | 15-60 minutes | 1-12 hours | 1-15 minutes (default 5) |
| Immediate revocation | Rotate shared secret (breaks everything) | Token revocation (not always supported) | IAM policy change (propagation delay) | 4-level revocation (token, agent, task, chain) |
| Per-agent audit trail | No (shared identity, no attribution) | Partial (if tokens are unique) | Yes (via CloudTrail/Activity Log) | Yes -- hash-chained, per-agent, tamper-evident |
| Delegation verification | No | No standard mechanism | No (trust is binary) | Yes -- scope attenuation at every hop, chain carried in the signed token |
| Mutual agent authentication | No | No | No | No -- a Go package exists, the broker does not use it |
| Designed for AI agents | No | No | No (designed for services) | Yes -- built for ephemeral, autonomous agents |

**When to use AgentWrit:** Multi-agent AI systems where agents need privileged access, lifetimes are measured in minutes, compliance requires least-privilege controls, and you need delegation chain integrity.

**When NOT to use AgentWrit:** Agents that run for hours or days (use credential rotation instead), fully offline environments, agents that only access public non-sensitive resources, or environments where dynamic credential issuance infrastructure is unavailable.

---

## The Bootstrap Problem (Secret Zero)

A fundamental challenge in any identity system: how does an agent get its first credential before it has any credentials? This is the "secret zero" problem.

Traditional approaches provision a long-lived API key or certificate that agents use to request short-lived credentials. But this initial secret becomes a single point of failure -- if it leaks, attackers can request credentials for arbitrary agents.

AgentWrit solves this with **single-use launch tokens**:

1. An operator authenticates with the broker using `AA_ADMIN_SECRET` and registers an app with a scope ceiling
2. The app signs in and creates a launch token inside that ceiling, naming the orchestrator and task, with a short TTL
3. The launch token is delivered to the agent (or its orchestrator)
4. The agent uses the launch token exactly once during registration
5. The launch token is consumed and can never be reused; any later attempt to use it is refused and recorded in the audit trail as `launch_token_reused`, naming the app it belonged to

```mermaid
sequenceDiagram
    participant Admin as Operator
    participant App
    participant Broker
    participant Agent

    Admin->>Broker: POST /v1/admin/auth<br/>{ secret }
    Broker-->>Admin: { access_token: "admin-jwt" }

    Admin->>Broker: POST /v1/admin/apps<br/>{ name, scopes }
    Broker-->>Admin: { client_id, client_secret }

    App->>Broker: POST /v1/app/auth<br/>{ client_id, client_secret }
    Broker-->>App: { access_token: "app-jwt" }

    App->>Broker: POST /v1/app/launch-tokens<br/>{ agent_name, orch_id, task_id,<br/>allowed_scope, max_ttl: 300, single_use: true, ttl: 30 }
    Broker-->>App: { launch_token: "64-char-hex",<br/>expires_at: "30 seconds from now" }

    Note over App: Deliver launch token<br/>to agent or orchestrator

    App->>Agent: launch_token

    Agent->>Broker: GET /v1/challenge
    Broker-->>Agent: { nonce }

    Agent->>Broker: POST /v1/register<br/>{ launch_token, nonce, public_key,<br/>signature, requested_scope }
    Note over Broker: Launch token consumed.<br/>Cannot be reused.
    Broker-->>Agent: { agent_id, access_token, expires_in }

    Note over Agent: Agent now has an ephemeral<br/>identity and scoped token.<br/>No long-lived secret needed.
```

**Apps create launch tokens for their own agents** via `POST /v1/app/launch-tokens` — the operator only registers the app once. The operator has no route of its own for launch tokens (`POST /v1/admin/launch-tokens` was removed in December 2026). See the [API Reference](api.md#end-to-end-authentication-flows) for the full flow.

The launch token has several properties that limit risk:

- **Short TTL** (default 30 seconds) -- the window for theft is tiny
- **Single-use** -- even if intercepted, it can only be used once
- **Scope ceiling** -- the launch token limits what scope the agent can request. On the app route, the broker also enforces the app's registered scope ceiling.
- **Operator-controlled** -- launch tokens are created on demand, not pre-provisioned

---

## Case Study: CVE-2025-68664 (LangGrinch)

In December 2025, CVE-2025-68664 (CVSS 9.3, Critical) was disclosed in langchain-core. A serialization injection flaw in LangChain's `dumps()`/`dumpd()` functions allowed attackers to craft inputs masquerading as legitimate LangChain objects through the `lc` marker key.

**The attack chain:**

1. Attacker injects malicious content via user input or compromised data source
2. The injected prompt steers the AI agent to generate output containing malicious serialization
3. When the output is deserialized, the payload executes
4. The payload accesses environment variables containing cloud credentials, database connection strings, and API keys

**How ephemeral credentialing limits the blast radius:**

| Without Ephemeral Credentialing | With Ephemeral Credentialing |
|--------------------------------|------------------------------|
| Static API keys in environment variables | No credentials stored in agent environment -- obtained at runtime |
| Cloud credentials with broad permissions | Narrow credentials: access only to what the agent's permissions allow |
| Credentials valid indefinitely | Tokens expire in minutes. With the agent's key they can be renewed, but only until the agent's session ends |
| Single compromise exposes all resources | Compromise limited to the agent's permissions, until its session ends or it is revoked |
| No visibility into credential usage | The audit trail shows what the agent did at the broker: registered, renewed, handed on access, was refused. The broker does not look for unusual patterns: read the trail or set alerts on it |

The core lesson: agents should never hold long-lived secrets in their environment. With ephemeral credentialing, even a successful exploitation of CVE-2025-68664 would yield credentials that end with the agent's session at the latest and only grant access to a narrow slice of resources.

---

---

## What's Next?

You now understand the security pattern behind AgentWrit. Pick your next step:

**[Architecture →](architecture.md)**
See how the pattern maps to actual code — packages, components, and data flow diagrams.

Or explore by interest:

| If you want to... | Read this |
|-------------------|-----------|
| Try the registration flow hands-on | [Your First Five Minutes](getting-started-user.md) |
| See every API endpoint | [API Reference](api.md) |
| Understand the scope system in detail | [Scopes and Permissions](scope-model.md) |
| Find where a feature lives in the codebase | [Implementation Map](implementation-map.md) |

---

*Previous: [Documentation Home](README.md) · Next: [Architecture](architecture.md)*
