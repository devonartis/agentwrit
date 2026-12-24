# Implementation Map — Ephemeral Agent Credentialing v1.4

Trace every component of the security pattern to the exact Go file, function, and HTTP endpoint that implements it.

---

## Component 1: Ephemeral Identity Issuance

**Pattern requirement:** Each agent instance receives a unique, cryptographically-bound identity through a challenge-response flow.

### Code Path

```
GET /v1/challenge
  → internal/handler/challenge_hdl.go:ServeHTTP()
    → internal/store/sql_store.go:CreateNonce()
      Creates 64-char hex nonce, 30s TTL, single-use
    ← Returns {nonce, expires_in}

POST /v1/register
  → internal/handler/reg_hdl.go:ServeHTTP()
    → internal/identity/id_svc.go:Register()
      Step 1:  Validate required fields (launch_token, nonce, public_key, signature)
      Step 2:  store.GetLaunchToken(token) — look up and validate
               orch_id and task_id are taken from the record; a different value in the
               request is refused (403 name_mismatch) before nonce or token are used
      Step 3:  authz.ScopeIsSubset(requested, allowed) — enforce ceiling BEFORE consuming token
               checkApp(): refuse if the app was removed or narrowed, or if the new token would be
               revoked at once because the task or the app is (tknSvc.WouldBeRevoked). Nothing is used up
      Step 4:  store.ConsumeNonce(nonce) — single-use enforcement
      Step 5:  base64.StdEncoding.DecodeString(req.PublicKey) — decode Ed25519 public key
      Step 6:  ed25519.Verify(pubKey, nonceBytes, sigBytes) — cryptographic proof of key ownership
      Step 7:  store.ConsumeLaunchToken(token) — always (every launch token works once, P3-2)
      Step 8:  identity.NewSpiffeId(trustDomain, orchID, taskID, instanceID)
              Format: spiffe://{trustDomain}/agent/{orchID}/{taskID}/{instanceID}
              checkApp() once more, before anything is made, saved or logged as a success
      Step 9:  token.TknSvc.Issue() — EdDSA JWT with sub=SPIFFE_ID, scope, exp, jti
      Step 10: store.SaveAgent() — persist agent record
    ← Returns {agent_id, access_token, expires_in}
```

### Key Files

| File | What it does |
|------|-------------|
| `internal/identity/id_svc.go:136` | `Register()` — 10-step registration flow |
| `internal/identity/spiffe.go:19` | `NewSpiffeId()` — SPIFFE URI generation |
| `internal/handler/challenge_hdl.go` | HTTP handler for `GET /v1/challenge` |
| `internal/handler/reg_hdl.go` | HTTP handler for `POST /v1/register` |
| `internal/store/sql_store.go` | Nonce and launch token storage |

### Security Properties

- Nonces are single-use and expire in 30 seconds (replay prevention)
- Scope check happens before launch token consumption (no wasted tokens on policy violations)
- Ed25519 signature proves the agent holds the private key corresponding to the submitted public key
- Each agent gets a unique SPIFFE ID encoding its orchestration context

---

## Component 2: Short-Lived Task-Scoped Tokens

**Pattern requirement:** Tokens are short-lived (minutes, not hours), scoped to specific resources, and carry task context.

### Code Path

```
Token Issuance (called by Register, Renew, admin auth, app auth):
  → internal/token/tkn_svc.go:Issue()
    1. TTL resolution: req.TTL > 0 ? req.TTL : cfg.DefaultTTL (300s)
    2. MaxTTL clamping: if cfg.MaxTTL > 0 && ttl > cfg.MaxTTL → ttl = cfg.MaxTTL
    3. Generate JTI: 16 random bytes → 32-char hex string
    4. Build TknClaims: iss, sub, aud, exp, nbf, iat, jti, scope, task_id, orch_id, sid, session_exp, cnf, app_id, delegation_chain, chain_hash
       (cnf.jkt names the agent's key: set by Register for the registering agent, by Delegate for the receiver)
       (app_id names the agent's app: set by Register from the launch token, by Delegate from the giver's record, copied by Renew)
    5. Sign: EdDSA (Ed25519) over base64url(header).base64url(claims)
    6. JWT header includes kid (RFC 7638 JWK Thumbprint of signing public key)
    ← Returns {access_token, expires_in, token_type, claims}

Token Verification (called on every authenticated request):
  → internal/token/tkn_svc.go:Verify()
    1. Format check: split on ".", must have 3 parts
    2. Algorithm check: header.alg must be "EdDSA" (prevents CVE-2015-9235)
    3. Key ID check: if header.kid present, must match broker's kid (prevents cross-broker replay)
    4. Signature check: ed25519.Verify(pubKey, signingInput, sigBytes)
    5. Claims decode and validate: iss = AA_ISSUER (only when set), sub non-empty, jti non-empty, exp>0, exp>now, nbf<=now
    6. Revocation check: revoker.IsRevoked(claims)
    ← Returns TknClaims or error

Token Renewal:
  → internal/handler/renew_hdl.go: owner checks, then the key proof
    (no cnf → 401 "token renewal failed"; bad proof → 401 invalid_key_proof)
  → internal/app/current_limit.go:CurrentLimit() — the app's limit as it is now, before anything is revoked
    (scope above it → 403; app not readable → 503; gives Renew the app's token_ttl)
  → internal/token/tkn_svc.go:Renew()
    1. Verify(tokenStr) — full verification pipeline
    2. revoker.RevokeByJTI(claims.Jti) — revoke predecessor BEFORE issuing new token
    3. Compute originalTTL = claims.Exp - claims.Iat (preserve launch-time TTL)
    4. Issue(TTL: originalTTL, or the app's token_ttl when lower) — new token with same sub, scope, task, orch, delegation chain, cnf, TTL
       MaxTTL clamp still applies in Issue()
    ← Returns new IssueResp
```

### Key Files

| File | What it does |
|------|-------------|
| `internal/token/tkn_svc.go:209` | `Issue()` — token creation with TTL clamping |
| `internal/token/tkn_svc.go:291` | `Verify()` — 6-step verification pipeline |
| `internal/token/tkn_svc.go:392` | `Renew()` — predecessor revocation + reissuance (returns generic `"token renewal failed"` on error) |
| `internal/token/tkn_svc.go:146` | `Thumbprint()` — RFC 7638 JWK Thumbprint, used for the broker's `kid` and the agent token's `cnf.jkt` |
| `internal/token/tkn_claims.go:61` | `Validate()` — claim-level checks (exp, nbf, iss, sub, jti) |
| `internal/token/revoker.go` | `Revoker` interface — breaks circular dependency |
| `internal/cfg/cfg.go:63` | `MaxTTL` field — `AA_MAX_TTL` env var (default 86400) |

### Configuration

| Env Var | Default | Effect |
|---------|---------|--------|
| `AA_DEFAULT_TTL` | 300 | Default token lifetime in seconds |
| `AA_MAX_TTL` | 86400 | Hard ceiling on all token lifetimes (0 = no ceiling) |
| `AA_MAX_SESSION_TTL` | 3600 | Hard end of an agent session, seconds after registration; renewal cannot pass it (`session_exp` claim). Must be 1 to 2592000 (30 days) or the broker does not start |
| `AA_SIGNING_KEY_PATH` | `./signing.key` | Ed25519 key file (persistent across restarts) |

---

## Component 3: Zero-Trust Enforcement

**Pattern requirement:** Every request is validated. No trust based on network position or prior authentication.

### Code Path

```
Every authenticated HTTP request:
  → internal/authz/val_mw.go:Wrap()
    1. Extract "Authorization: Bearer|DPoP <token>" header (a token with cnf must use DPoP, any other Bearer)
    2. Call TknSvc.Verify(token) — full 6-step pipeline (Component 2)
       (a revoked token fails here: 401, audited as token_revoked_access)
    3. If audience configured: check claims.Aud contains broker audience
    4. Inject claims into request context
    → next handler

Scope enforcement (on endpoints requiring specific scopes):
  → internal/authz/val_mw.go:RequireScope()
    1. Extract claims from context
    2. authz.ScopeIsSubset([]string{required}, claims.Scope)
    3. If insufficient: 403 + audit event (scope_violation)

  → internal/authz/val_mw.go:RequireAnyScope()
    1. Extract claims from context
    2. Check if any required scope matches any token scope
    3. No route uses it now: it served the operator launch-token route, removed in Dec 2026

Rate limiting:
  → internal/authz/rate_mw.go:RateLimiter
    POST /v1/admin/auth — 5 req/s, burst 10, per IP
    POST /v1/app/auth — 10 req/min, burst 3, per client_id
```

### Key Files

| File | What it does |
|------|-------------|
| `internal/authz/val_mw.go:64` | `Wrap()` — token verification middleware (returns generic `"token verification failed"` on error) |
| `internal/authz/val_mw.go:173` | `RequireScope()` — single scope enforcement |
| `internal/authz/val_mw.go:208` | `RequireAnyScope()` — multi-scope enforcement |
| `internal/authz/scope.go` | `ScopeIsSubset()` — scope comparison logic |
| `internal/authz/rate_mw.go` | `RateLimiter` — per-IP and per-key rate limiting |
| `internal/handler/security_hdl.go` | `SecurityHeaders` — global middleware: `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `X-Frame-Options: DENY`, HSTS when TLS enabled. |
| `internal/problemdetails/problemdetails.go` | `MaxBytesBody` — global middleware: 1 MB request body limit on all endpoints. Returns HTTP 413 for oversized requests. |

### Scope Format

```
action:resource:identifier
```

Examples: `read:data:*`, `admin:revoke:*`, `app:launch-tokens:*`

Wildcard `*` in identifier covers any specific value. Scopes can never expand — same or narrower, never wider.

---

## Component 4: Automatic Expiration & Revocation

**Pattern requirement:** Credentials automatically expire and can be revoked at multiple granularity levels.

### Code Path

```
Four-level revocation:
  → internal/revoke/rev_svc.go:Revoke(level, target)
    level="token" → revoke single JTI
    level="agent" → revoke all tokens for a SPIFFE ID, and tokens handed on through it
                    (target app:<app id>: the app's own tokens, its agents and what they handed on;
                    internal/app/app_svc.go:DeregisterApp saves this entry when an app is removed)
    level="task"  → refused here; a task goes through RevokeTask(app, task)
    level="chain" → revoke the root agent's own token and every token handed down from it

  → internal/revoke/rev_svc.go:RevokeTask(app, task)
    revoke all tokens of one app's agents on a task, and tokens handed to them or on through them.
    Saved as level "task", target <app_id>/<task_id>; a target without a slash is from before and
    counts for every app. internal/handler/revoke_hdl.go calls HoldTask first, which stops the app's
    tokens in memory, then looks the app up (404 if it never existed)

  → internal/revoke/rev_svc.go:IsRevoked(claims)
    Check order: JTI → agent (sub, earlier holders in delegation_chain, app:<app_id>) → task (task_id, or the task in the ID of sub or an earlier holder; in the token's app_id, or in any app when the token or the saved cancel names none) → chain (delegation_chain[0].agent, or sub when there is no chain)

Revocation inside Verify() (the only check):
  → internal/token/tkn_svc.go:Verify() step 6
    revoker.IsRevoked(claims) — covers authenticated routes and /v1/token/validate

Predecessor revocation on renewal:
  → internal/token/tkn_svc.go:Renew()
    revoker.RevokeByJTI(oldJTI) BEFORE Issue(newToken)
    If revocation fails, renewal fails — no orphaned valid tokens

Agent self-revocation:
  → internal/handler/release_hdl.go:ServeHTTP()
    POST /v1/token/release — agent revokes its own JTI (task completion signal)
    A token with cnf first passes the key proof (internal/handler/key_proof_hdl.go → authz.KeyProofChecker)

Background jobs:
  → cmd/broker/main.go (goroutine, 60s ticker)
    store.PruneProofIDs() — forgets used key-proof ids that are too old to matter
```

### Key Files

| File | What it does |
|------|-------------|
| `internal/revoke/rev_svc.go:220` | `Revoke()` — token, agent and chain revocation with SQLite persistence |
| `internal/revoke/rev_svc.go:246` | `RevokeTask()` — task revocation for one app, with SQLite persistence |
| `internal/revoke/rev_svc.go:114` | `IsRevoked()` — checks all 4 levels |
| `internal/revoke/rev_svc.go:336` | `RevokeByJTI()` — implements `token.Revoker` interface |
| `internal/token/revoker.go` | `Revoker` interface — `RevokeByJTI()` + `IsRevoked()` |
| `internal/handler/release_hdl.go` | `POST /v1/token/release` — self-revocation (with key proof for a token with `cnf`) |
| `internal/handler/revoke_hdl.go` | `POST /v1/revoke` — admin revocation |

---

## Component 5: Tamper-Evident Audit Logging

**Pattern requirement:** Every security-relevant action is recorded in a tamper-evident, append-only audit trail.

### Code Path

```
Recording an event:
  → internal/audit/audit_log.go:Record()
    1. Create AuditEvent with all fields (type, agent_id, task_id, orch_id, detail, outcome, resource, etc.)
    2. Masking: values after the words "secret", "password", "token_value", "private_key"; other personal data is not recognized (lists of well-formed permissions are kept whole); escape unprintable characters
       (caller-chosen values arrive already formatted by audit.Value / audit.Values)
    3. Link to previous event's hash (prev_hash)
    4. Compute SHA-256 over every field, each with its name and length: internal/audit/hash.go:computeHash()
    5. Persist to SQLite via store.SaveAuditEvent()

Checking the saved log (at every start, before serving):
  → internal/audit/check.go:Check()
    1. Log the number of saved events and the last one's id and hash (also at a clean stop: LogLastSaved())
    2. Walk every event: its hash, its link to the one before, the seals
    3. On problems: one log line, one audit_log_check_failed event, the count for GET /v1/health and the gauge
    4. Records one audit_log_sealed event if events of an earlier version are not covered by one that fits

Querying events:
  → internal/handler/audit_hdl.go:ServeHTTP()
    GET /v1/audit/events?agent_id=X&task_id=Y&event_type=Z&outcome=success&since=T&until=T&limit=100&offset=0
    → audit.AuditLog.Query(filters)
    ← Returns paginated AuditEvent array
```

### Event Types

| Category | Events |
|----------|--------|
| Admin | `admin_auth`, `admin_auth_failed` |
| Launch tokens | `launch_token_issued`, `launch_token_denied`, `launch_token_reused` |
| Registration | `agent_registered`, `registration_policy_violation` |
| Token lifecycle | `token_issued`, `token_revoked`, `token_renewed`, `token_released`, `token_renewal_failed` |
| Enforcement | `token_auth_failed`, `token_revoked_access`, `scope_violation`, `scope_ceiling_exceeded`, `delegation_attenuation_violation`, `key_proof_failed` |
| Delegation | `delegation_created` |
| App lifecycle | `app_registered`, `app_registration_denied`, `app_authenticated`, `app_auth_failed`, `app_updated`, `app_update_denied`, `app_deregistered` |
| The log itself | `audit_log_sealed`, `audit_log_check_failed` |

### Key Files

| File | What it does |
|------|-------------|
| `internal/audit/audit_log.go` | `Record()` — append event with hash chain |
| `internal/audit/audit_log.go` | Event type constants and the `AuditEvent` struct |
| `internal/audit/hash.go` | The hash rule for new events, and the old one for checking saved events |
| `internal/audit/check.go` | The check of the saved log at startup, and the seal over older events |
| `internal/handler/audit_hdl.go` | `GET /v1/audit/events` — query with filters |
| `cmd/awrit/audit_export.go` | `awrit audit export` — the whole log as one JSON document |
| `scripts/check_audit_log.py` | The same check as `check.go`, for somebody outside. It shares no code with the broker |

### Tamper Evidence

Each event contains `hash` (SHA-256 of current event) and `prev_hash` (hash of previous event). The broker recomputes them from the beginning at every start and reports an event that was changed or removed. Not detectable from the log alone: someone with write access to the database file who, while the broker is stopped, recomputes every later hash or cuts events off the end. Keep the last `id` and `hash` somewhere else to detect that. The exact rules and limits are in [Concepts](concepts.md#component-5-tamper-evident-audit-logging). `internal/audit/outside_check_test.go` runs the broker's check and the script on the same logs and compares their verdicts, and those of `internal/audit/testdata/by_the_docs.py`, which follows the steps written for a check of your own.

---

## Component 6: Agent-to-Agent Mutual Authentication

**Status:** a Go package with unit tests that is **not part of the running broker**. `cmd/broker` does not mount these handlers, so agents have no mutual authentication in a live deployment.

**Pattern requirement:** Agents can verify each other's identity before sharing data or delegating work.

### Code Path (package only)

```
3-step handshake (Go API only — not HTTP-exposed):

Step 1 — Initiate:
  → internal/mutauth/mut_auth_hdl.go:InitiateHandshake(initiatorToken, targetAgentID)
    1. Verify initiator's token
    2. Look up target agent in DiscoveryRegistry
    3. Generate handshake nonce
    ← Returns HandshakeReq (nonce, initiator identity)

Step 2 — Respond:
  → internal/mutauth/mut_auth_hdl.go:RespondToHandshake(responderToken, handshakeReq)
    1. Verify responder's token
    2. Verify handshake nonce
    3. Sign nonce with responder's identity
    ← Returns HandshakeResp (signed nonce, responder identity)

Step 3 — Complete:
  → internal/mutauth/mut_auth_hdl.go:CompleteHandshake(handshakeResp)
    1. Verify responder's signature
    2. Confirm identities match
    ← Returns MutualAuthResult (both identities verified)
```

### Key Files

| File | What it does |
|------|-------------|
| `internal/mutauth/mut_auth_hdl.go:91` | `InitiateHandshake()` — step 1 |
| `internal/mutauth/mut_auth_hdl.go` | `RespondToHandshake()` — step 2 |
| `internal/mutauth/mut_auth_hdl.go` | `CompleteHandshake()` — step 3 |
| `internal/mutauth/discovery.go` | `DiscoveryRegistry` — agent lookup |
| `internal/mutauth/heartbeat.go` | `HeartbeatMgr` — liveness monitoring |

---

## Component 7: Delegation Chain Verification

**Pattern requirement:** Agents can delegate scoped access to other agents with cryptographic proof of the authorization lineage.

### Code Path

```
POST /v1/delegate
  → internal/handler/deleg_hdl.go:ServeHTTP()
    Key proof first, before the body is read, for a token with cnf
    (internal/handler/key_proof_hdl.go → internal/authz/key_proof.go:KeyProofChecker.Check)
    → internal/deleg/deleg_svc.go:Delegate()
      1. Verify caller's token
      2. Check delegation depth (max 5 hops)
      3. Enforce scope attenuation: ScopeIsSubset(requested, caller's scope)
      4. Build DelegRecord: {agent, scope, delegated_at, signature}
         Signed with broker's Ed25519 key
      5. Append to delegation_chain
      6. Refuse if the new token would be revoked at once: the receiver, its task or the
         access being handed on is revoked (internal/token/tkn_svc.go:WouldBeRevoked)
      7. Compute chain_hash: SHA-256 of JSON-serialized chain
      8. Refuse scope above the app's limit as it is now, and shorten the lifetime to its
         token_ttl (internal/app/current_limit.go:CurrentLimit)
      9. Issue new token with narrowed scope + updated chain + chain_hash,
         and cnf.jkt = thumbprint of the receiving agent's registered key
      ← Returns {access_token, expires_in, delegation_chain}
```

### Key Files

| File | What it does |
|------|-------------|
| `internal/deleg/deleg_svc.go:207` | `Delegate()` — scope attenuation + chain building |
| `internal/token/tkn_claims.go:47` | `DelegRecord` struct — chain entry |
| `internal/handler/deleg_hdl.go` | `POST /v1/delegate` — HTTP handler; checks the key proof before the body |
| `internal/authz/key_proof.go` | `KeyProofChecker` — checks the `DPoP` key proof on renew, release, delegate and validate |
| `internal/handler/key_proof_hdl.go` | `requireKeyProof()` — runs the check and writes the 401 `invalid_key_proof` refusal |

### Security Properties

- Delegation needs a key proof signed with the giver's registered key; the new token names the receiver's key
- Scope can never expand (same or narrower, never wider)
- Max delegation depth: 5 hops
- Each chain entry is signed with the broker's Ed25519 key; nothing checks that signature later
- The chain and its hash are inside the JWT, so the token's own signature protects them; the broker does not compare the hash
- Chain-level revocation (`POST /v1/revoke level=chain`) invalidates the root agent's own token and every token handed down from it

---

## Component 8: Operational Observability

**Pattern requirement:** The credential system's operational state must be visible to monitoring systems.

### Code Path

```
Health check:
  GET /v1/health
  → internal/handler/health_hdl.go:ServeHTTP()
    ← Returns {status:"ok", version:"2.0.0", uptime:N, db_connected:bool, audit_events_count:N, audit_unsaved_events:N, audit_integrity_problems:N}

Prometheus metrics:
  GET /v1/metrics
  → internal/handler/metrics_hdl.go (promhttp.Handler)

Structured logging:
  → internal/obs/obs.go
    Ok(module, component, message, ...fields)
    Warn(module, component, message, ...fields)
    Fail(module, component, message, ...fields)
    Trace(module, component, message, ...fields)

Error responses:
  → internal/problemdetails/problemdetails.go
    RFC 7807 application/problem+json on errors; an unknown path (404) and a wrong method (405) answer in plain text
    Includes request_id for correlation with broker logs
```

### Prometheus Metrics

| Metric | Type | Labels | What it measures |
|--------|------|--------|-----------------|
| `agentwrit_tokens_issued_total` | Counter | `scope` | Token issuance rate by primary scope |
| `agentwrit_tokens_revoked_total` | Counter | `level` | Revocation rate by level |
| `agentwrit_registrations_total` | Counter | `status` | Agent registration success/failure |
| `agentwrit_admin_auth_total` | Counter | `status` | Admin login success/failure |
| `agentwrit_launch_tokens_created_total` | Counter | — | Launch token creation rate |
| `agentwrit_launch_token_reuse_attempts_total` | Counter | — | Every refused attempt to use a launch token that was already used |
| `agentwrit_active_agents` | Gauge | — | Registrations since the broker started; never goes down |
| `agentwrit_audit_events_total` | Counter | — | Audit trail growth |
| `agentwrit_audit_write_duration_seconds` | Histogram | — | Audit write latency |
| `agentwrit_db_errors_total` | Counter | — | Database error rate |
| `agentwrit_audit_events_loaded` | Gauge | — | Events loaded from SQLite on startup |
| `agentwrit_audit_unsaved_events` | Gauge | — | Audit events that could not be saved yet |
| `agentwrit_audit_integrity_problems` | Gauge | — | Problems found in the saved audit log at startup |

### Key Files

| File | What it does |
|------|-------------|
| `internal/obs/obs.go` | Structured logging + all Prometheus metric definitions |
| `internal/handler/health_hdl.go` | `GET /v1/health` — broker health with DB and audit status |
| `internal/handler/metrics_hdl.go` | `GET /v1/metrics` — Prometheus scrape endpoint |
| `internal/problemdetails/problemdetails.go` | RFC 7807 errors with request IDs |

---

## End-to-End: One Request Through the Broker

Here's what happens when an agent makes an authenticated API call, showing every component that fires:

```
Agent → POST /v1/delegate (with a DPoP-scheme token and key proof, requesting scope narrowing)

Component 8: LoggingMiddleware records request start (obs)
Component 8: RequestIDMiddleware assigns X-Request-ID (problemdetails)
Component 3: SecurityHeaders sets security response headers (handler/security_hdl.go)
Component 3: MaxBytesBody enforces 1 MB body limit (problemdetails/problemdetails.go)
Component 3: ValMw.Wrap() extracts the token
Component 2: TknSvc.Verify() runs 6-step pipeline (format, alg, kid, sig, claims, revocation)
Component 4: Revoker.IsRevoked() checks 4 levels (inside Verify)
Component 3: ValMw checks audience
Component 3: Claims injected into context
Component 1: KeyProofChecker.Check() verifies the DPoP proof against cnf.jkt (before the body is read)
Component 7: DelegSvc.Delegate() checks depth, enforces scope attenuation, builds chain
Component 2: TknSvc.Issue() creates new token with narrowed scope, bound to the receiver's key
Component 5: AuditLog.Record("delegation_created", ...) with hash chain
Component 8: LoggingMiddleware records response (status, latency)
Component 8: Prometheus metrics updated (tokens_issued)

← 200 OK {access_token, expires_in, delegation_chain}
```

Component 6 is not in this flow, because the broker does not use it. The other seven work together: each authenticated request to the broker passes the checks of components 2 to 4, changes and most refusals are recorded by component 5, and some are counted by component 8.

---

## What's Next?

| If you want to... | Read this |
|-------------------|-----------|
| Understand the security pattern | [Concepts Deep Dive](concepts.md) |
| See the full API | [API Reference](api.md) |
| Return to the documentation home | [Documentation Home](README.md) |

---

*Previous: [Architecture](architecture.md) · Next: [Documentation Home](README.md)*
