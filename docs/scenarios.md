# Real-World Scenarios — The 8 Components in Production

These scenarios show how the Ephemeral Agent Credentialing components work together in production deployments with real API calls.

**Demos are on hold.** Two demo applications built on the [Python SDK](python-sdk.md) implement these patterns; they return when the SDK is reworked:
- [MedAssist AI](demos.md) — healthcare multi-agent pipeline with scope isolation, delegation, and LLM tool-calling
- [Support Ticket Zero-Trust](demos.md) — three LLM-driven agents with streaming execution and natural token expiry

**Key proof in these examples:** every agent token names the key the agent registered with. Renew, release and delegate send, beside `Authorization: DPoP <token>`, a `DPoP` header built by `dpop_proof(private_key, method, url, token)` (Python helper in [Common Tasks: Build a Key Proof](common-tasks.md#build-a-key-proof); Go helper in [Getting Started: Developer](getting-started-developer.md#key-proof-keep-your-key)). Each agent keeps its private key for as long as it runs. A copied token cannot be renewed, released or handed on ([limits](api.md#key-proof-limits)).

---

## Scenario 1: Financial Services — Loan Document Processing Pipeline

A bank runs an AI pipeline that reads loan applications, extracts data, scores risk, and writes decisions. Three agents, each with different permissions, process documents in sequence. No agent should be able to access more than its specific task requires.

### The Agents

| Agent | Job | Required Scope | Why Limited |
|-------|-----|---------------|-------------|
| Document Reader | Extract text from uploaded PDFs | `read:documents:loans` | Should never write or delete documents |
| Risk Scorer | Run credit model against extracted data | `read:data:credit`, `read:documents:loans` | Needs both data sources but should never write |
| Decision Writer | Write the final approval/denial | `write:decisions:loans` | Should never read raw credit data |

### How the 8 Components Protect This Pipeline

**Setup (one-time):**

```bash
# Operator registers the loan-processing app
awrit app register \
  --name loan-pipeline \
  --scopes "read:documents:loans,read:data:credit,write:decisions:loans"

# Returns: client_id=lp-a1b2c3, client_secret=... (save this)
```

**Runtime (every pipeline run):**

```python
import base64, binascii, requests
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

BROKER = "https://broker.internal:8080"

class LoanPipeline:
    def __init__(self, client_id, client_secret):
        self.broker = BROKER
        self.client_id = client_id
        self.client_secret = client_secret

    def run(self, loan_application_id):
        # ━━━ Component 2: Short-Lived Token ━━━
        # App authenticates and gets a token (default 1800s TTL)
        app_token = self._app_auth()

        # ━━━ Component 1: Ephemeral Identity ━━━
        # Each agent gets its own SPIFFE identity and scoped token
        # _spawn_agent returns the token and the key it is bound to
        reader_token, reader_key = self._spawn_agent(
            app_token, "doc-reader",
            scope=["read:documents:loans"],
            task_id=f"loan-{loan_application_id}",
        )

        scorer_token, scorer_key = self._spawn_agent(
            app_token, "risk-scorer",
            scope=["read:data:credit", "read:documents:loans"],
            task_id=f"loan-{loan_application_id}",
        )

        writer_token, writer_key = self._spawn_agent(
            app_token, "decision-writer",
            scope=["write:decisions:loans"],
            task_id=f"loan-{loan_application_id}",
        )

        # ━━━ Component 3: Zero-Trust Enforcement ━━━
        # Each agent uses ONLY its token. The service it calls checks the token with the broker.
        # If the reader tries to write, the broker returns 403.
        doc_text = self._read_document(reader_token, loan_application_id)
        risk_score = self._score_risk(scorer_token, doc_text)
        self._write_decision(writer_token, loan_application_id, risk_score)

        # ━━━ Component 4: Automatic Expiration ━━━
        # Agents release their tokens when done (task completion signal),
        # each with a key proof signed by its own key
        url = f"{self.broker}/v1/token/release"
        for token, key in [(reader_token, reader_key), (scorer_token, scorer_key),
                           (writer_token, writer_key)]:
            requests.post(url,
                headers={"Authorization": f"DPoP {token}",
                         "DPoP": dpop_proof(key, "POST", url, token)})

        # ━━━ Component 5: Tamper-Evident Audit ━━━
        # Recorded for this pipeline:
        # - 3x agent_registered (one per agent)
        # - 3x token_issued
        # - 3x token_released
        # - All with task_id=loan-{id} for correlation

    def _app_auth(self):
        resp = requests.post(f"{self.broker}/v1/app/auth", json={
            "client_id": self.client_id,
            "client_secret": self.client_secret,
        })
        return resp.json()["access_token"]

    def _spawn_agent(self, app_token, agent_name, scope, task_id):
        """Create launch token (Component 2) + register agent (Component 1)."""
        # App creates a launch token via the app route
        lt_resp = requests.post(f"{self.broker}/v1/app/launch-tokens",
            headers={"Authorization": f"Bearer {app_token}"},
            json={
                "agent_name": agent_name,
                "orch_id": "loan-pipeline",   # the app names the orchestrator
                "task_id": task_id,           # and the task
                "allowed_scope": scope,
                "max_ttl": 300,  # 5 minutes max
                "ttl": 30,       # launch token expires in 30s
                "single_use": True,
            })
        launch_token = lt_resp.json()["launch_token"]

        # Agent generates Ed25519 keypair and registers
        private_key = Ed25519PrivateKey.generate()
        pub_b64 = base64.b64encode(
            private_key.public_key().public_bytes_raw()
        ).decode()

        challenge = requests.get(f"{self.broker}/v1/challenge")
        nonce = challenge.json()["nonce"]

        sig_b64 = base64.b64encode(
            private_key.sign(binascii.unhexlify(nonce))
        ).decode()

        reg = requests.post(f"{self.broker}/v1/register", json={
            "launch_token": launch_token,
            "nonce": nonce,
            "public_key": pub_b64,
            "signature": sig_b64,
            "requested_scope": scope,
        })
        # Keep the key: the token names it (cnf.jkt)
        return reg.json()["access_token"], private_key
```

**What each component did:**

| Component | What happened | Where in code |
|-----------|--------------|---------------|
| 1. Ephemeral Identity | Each agent got `spiffe://agentwrit.local/agent/loan-pipeline/loan-12345/{unique}` | `identity/id_svc.go:Register()` |
| 2. Short-Lived Tokens | App token: 1800s. Agent tokens: 300s max. Launch tokens: 30s. | `token/tkn_svc.go:Issue()` |
| 3. Zero-Trust | `ValMw` checks the token on the broker's protected routes. The document and credit services check each token with validate and compare its scope. Reader can't write. Writer can't read credit data. | `authz/val_mw.go:Wrap()` |
| 4. Expiration & Revocation | Agents released tokens on completion. If the pipeline crashes, tokens expire in 5 min. | `handler/release_hdl.go`, `token/tkn_claims.go:Validate()` |
| 5. Audit Trail | 9+ events recorded with `task_id=loan-12345` — full pipeline trace. | `audit/audit_log.go:Record()` |
| 6. Mutual Auth | Not used here (single pipeline, agents don't talk to each other). | — |
| 7. Delegation | Not used here (no agent-to-agent delegation needed). | — |
| 8. Observability | `agentwrit_tokens_issued_total{scope="read:documents:loans"}` incremented. Health check shows all events recorded. | `obs/obs.go` metrics |

---

## Scenario 2: DevOps — Production Deployment with Delegation

A deployment orchestrator spawns agents to deploy code. The lead agent has broad access but delegates narrow scopes to worker agents. If something goes wrong, the operator revokes the delegation chain at its root.

### The Agents

| Agent | Job | Scope | Created By |
|-------|-----|-------|-----------|
| Deploy Orchestrator | Coordinates the deployment | `write:deploy:*`, `read:config:*` | App via launch token |
| Config Reader | Reads environment config | `read:config:production` | Delegated by Orchestrator |
| Deployer | Pushes code to production | `write:deploy:web-service` | Delegated by Orchestrator |

### How It Works

```python
# ━━━ Component 7: Delegation Chain ━━━
# The orchestrator delegates narrowed scope to workers

# Orchestrator has: write:deploy:*, read:config:*
# It delegates ONLY what each worker needs

# Each call carries a key proof signed with the orchestrator's registered key.
# Each delegated token names the receiving worker's own registered key.
DELEGATE = f"{BROKER}/v1/delegate"

# Config reader gets narrowed scope
config_reader = requests.post(DELEGATE,
    headers={"Authorization": f"DPoP {orchestrator_token}",
             "DPoP": dpop_proof(orchestrator_key, "POST", DELEGATE, orchestrator_token)},
    json={
        "delegate_to": "spiffe://agentwrit.local/agent/deploy/task-42/config-reader",
        "scope": ["read:config:production"],  # narrowed from read:config:*
        "ttl": 120,
    })
config_reader_token = config_reader.json()["access_token"]
# delegation_chain now has 1 entry: the orchestrator

# Deployer gets narrowed scope
deployer = requests.post(DELEGATE,
    headers={"Authorization": f"DPoP {orchestrator_token}",
             "DPoP": dpop_proof(orchestrator_key, "POST", DELEGATE, orchestrator_token)},
    json={
        "delegate_to": "spiffe://agentwrit.local/agent/deploy/task-42/deployer",
        "scope": ["write:deploy:web-service"],  # narrowed from write:deploy:*
        "ttl": 120,
    })
deployer_token = deployer.json()["access_token"]

# ━━━ Component 3: Zero-Trust ━━━
# Config reader can ONLY read production config.
# It cannot deploy. It cannot read staging config.
# Deployer can ONLY deploy web-service.
# It cannot read config. It cannot deploy other services.
```

**Emergency revocation (Component 4):**

```bash
# Something goes wrong — operator revokes the delegation chain at its root
# This invalidates the orchestrator's own token AND every token handed down from it

curl -X POST https://broker.internal:8080/v1/revoke \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "level": "chain",
    "target": "spiffe://agentwrit.local/agent/deploy/task-42/orchestrator"
  }'

# The orchestrator's token and the two tokens it handed out are now revoked.
# Their next API call returns 401 immediately. The workers' own registration
# tokens are not part of the chain and keep working.
```

**What each component did:**

| Component | What happened |
|-----------|--------------|
| 1. Ephemeral Identity | Orchestrator and workers each registered via challenge-response. The workers then received delegated tokens. |
| 2. Short-Lived Tokens | Delegated tokens: 120s TTL. Orchestrator: 300s. |
| 3. Zero-Trust | The broker checks the token on its protected routes. The deployment services must check the scope of theirs. Config reader can't deploy. |
| 4. Revocation | One chain-level call killed the orchestrator's token and both delegated tokens. |
| 5. Audit Trail | `delegation_created` events trace the full chain. `token_revoked` records the emergency. |
| 6. Mutual Auth | Not used (workers trust the broker, not each other). |
| 7. Delegation | Orchestrator → Config Reader (narrowed). Orchestrator → Deployer (narrowed). Max depth 5. |
| 8. Observability | `agentwrit_tokens_revoked_total{level="chain"}` incremented. An alert rule you write on it can fire. |

---

## Scenario 3: Healthcare — Patient Record Access with Full Audit

A hospital runs AI agents that assist clinicians. Each agent accesses a specific patient's records for a specific consultation. The compliance team needs to know which agent was given access and which records it read, and agents must be individually revocable if compromised.

### How the 8 Components Apply

```python
# ━━━ Component 1: Ephemeral Identity ━━━
# Each consultation gets its own agent with a unique SPIFFE ID
# spiffe://hospital.health/agent/ehr-system/consultation-789/agent-abc123

# spawn_agent puts task_id and orch_id in the launch token it creates
agent_token, agent_key = spawn_agent(  # token + the key it is bound to
    app_token,
    agent_name="clinical-assistant",
    scope=["read:patient:patient-456"],  # THIS patient only
    task_id="consultation-789",
    orch_id="ehr-system",
)

# ━━━ Component 3: Zero-Trust ━━━
# The agent can read patient-456's records.
# It CANNOT read patient-457. The scope is patient-specific.
# read:patient:patient-456 does NOT cover read:patient:patient-457

# ━━━ Component 2: Short-Lived Token ━━━
# Token expires in 300 seconds (5 minutes).
# A consultation that runs long must renew:
RENEW = f"{BROKER}/v1/token/renew"
renewed = requests.post(RENEW,
    headers={"Authorization": f"DPoP {agent_token}",
             "DPoP": dpop_proof(agent_key, "POST", RENEW, agent_token)})
agent_token = renewed.json()["access_token"]
# New token preserves the original 300s TTL (clamped by MaxTTL) and the key
# Old token is immediately revoked (Component 4)
# A copied token cannot be renewed: the proof needs agent_key

# ━━━ Component 4: Revocation ━━━
# Consultation ends — agent releases its token
RELEASE = f"{BROKER}/v1/token/release"
requests.post(RELEASE,
    headers={"Authorization": f"DPoP {agent_token}",
             "DPoP": dpop_proof(agent_key, "POST", RELEASE, agent_token)})

# If the agent is compromised mid-consultation:
# Operator can revoke just THIS agent without affecting others
requests.post(f"{BROKER}/v1/revoke",
    headers={"Authorization": f"Bearer {admin_token}"},
    json={"level": "agent", "target": agent_spiffe_id})
# Or revoke all agents for this consultation:
requests.post(f"{BROKER}/v1/revoke",
    headers={"Authorization": f"Bearer {admin_token}"},
    json={"level": "task", "app_id": EHR_APP_ID,   # the hospital app's ID: awrit app list
          "target": "consultation-789"})

# ━━━ Component 5: Audit Trail ━━━
# Compliance query: "which agents were given access for this consultation?"
events = requests.get(f"{BROKER}/v1/audit/events",
    headers={"Authorization": f"Bearer {admin_token}"},
    params={"task_id": "consultation-789"})
# Sign-up, tokens issued, renewed and released, with timestamp, agent_id, task_id, detail
#
# The broker does not see the reads themselves. The records service must log each one
# with the agent ID and task ID it gets back from POST /v1/token/validate.

# ━━━ Component 8: Observability ━━━
# Prometheus dashboard shows:
# - agentwrit_registrations_total: agents that signed up
# - agentwrit_tokens_issued_total{scope="read:patient:patient-456"}: 1
# - agentwrit_audit_events_total: growing
```

### Compliance Summary

| Requirement | How AgentWrit Delivers |
|------------|----------------------|
| Patient-specific access control | Scope: `read:patient:patient-456` (Component 3) |
| Time-limited access | 300s token TTL, auto-expiry (Component 2) |
| Individual agent accountability | Unique SPIFFE ID per consultation (Component 1) |
| Revocability | Agent, task, or chain-level revocation (Component 4) |
| Complete audit trail | Broker events by task_id (Component 5), plus the records service's own log of each read |
| Tamper evidence | SHA-256 hash chain: a changed or removed event no longer fits, and the broker reports it at its next start. Also keep the last event's `id` and `hash` outside the broker's server, to find a log that was cut or recomputed (Component 5) |
| Monitoring | Prometheus metrics + health endpoint (Component 8) |

---

## Scenario 4: Fintech — AI-Powered Payment Fraud Detection

A fintech company processes thousands of payment transactions per minute. AI agents analyze transactions in real time, flag suspicious activity, and in some cases freeze accounts. The stakes are high — a compromised agent with broad access could approve fraudulent transactions or freeze legitimate accounts.

### The Agents

| Agent | Job | Scope | Risk If Compromised |
|-------|-----|-------|-------------------|
| Transaction Analyzer | Read transaction stream, score risk | `read:transactions:stream` | Could leak transaction data |
| Fraud Flagger | Flag suspicious transactions for review | `write:flags:fraud`, `read:transactions:stream` | Could flag legitimate transactions |
| Account Freezer | Freeze accounts with confirmed fraud | `write:accounts:freeze` | Could freeze innocent accounts |
| Audit Reporter | Generate compliance reports | `read:audit:*`, `read:flags:fraud` | Could leak internal fraud patterns |

### Why AgentWrit Matters Here

Without AgentWrit, a typical fintech setup uses a shared API key for all agents:

```
# THE DANGEROUS PATH — shared credential
PAYMENT_API_KEY=sk_live_abc123...  # All agents share this
# Any compromised agent can: read ALL transactions, freeze ANY account,
# flag ANY transaction, read ALL audit data
# Blast radius: TOTAL
```

With AgentWrit, each agent gets exactly what it needs, for exactly as long as it needs it:

```python
import base64, binascii, requests
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

BROKER = "https://broker.payments.internal:8080"

class FraudDetectionPipeline:
    """Process a batch of transactions through the fraud detection pipeline."""

    def __init__(self, client_id, client_secret):
        self.broker = BROKER
        self.client_id = client_id
        self.client_secret = client_secret

    def process_batch(self, batch_id):
        # ━━━ Component 2: App gets a short-lived token (1800s) ━━━
        app_token = self._app_auth()

        # ━━━ Component 1: Each agent gets a unique identity ━━━
        # SPIFFE IDs encode the batch context:
        # spiffe://payments.internal/agent/fraud-pipeline/batch-7291/analyzer-x9f2

        # _spawn_agent returns (token, key the token is bound to)
        analyzer, analyzer_key = self._spawn_agent(app_token,
            name="tx-analyzer",
            scope=["read:transactions:stream"],
            task_id=f"batch-{batch_id}",
            ttl=120,  # 2 minutes — enough to scan the batch
        )

        flagger, flagger_key = self._spawn_agent(app_token,
            name="fraud-flagger",
            scope=["write:flags:fraud", "read:transactions:stream"],
            task_id=f"batch-{batch_id}",
            ttl=120,
        )

        # ━━━ Component 3: Zero-Trust — every call validated ━━━
        # Analyzer reads transactions
        suspicious = self._analyze(analyzer, batch_id)

        # Flagger flags suspicious ones
        # Even though flagger has read:transactions:stream, it CANNOT
        # freeze accounts — it doesn't have write:accounts:freeze
        flagged = self._flag_suspicious(flagger, suspicious)

        # Only spawn the freezer if there are confirmed fraud cases
        if flagged:
            freezer, freezer_key = self._spawn_agent(app_token,
                name="account-freezer",
                scope=["write:accounts:freeze"],
                task_id=f"batch-{batch_id}",
                ttl=60,  # 1 minute — freeze is fast
            )
            self._freeze_accounts(freezer, flagged)

            # ━━━ Component 4: Freezer releases immediately ━━━
            # The account-freeze agent should not persist longer than needed
            self._release(freezer, freezer_key)

        # ━━━ Component 4: All agents release on completion ━━━
        for token, key in [(analyzer, analyzer_key), (flagger, flagger_key)]:
            self._release(token, key)

        # ━━━ Component 5: Audit trail for compliance ━━━
        # The broker shows which agents had freeze rights for a batch, and when:
        # GET /v1/audit/events?task_id=batch-7291
        # Which account was frozen, and why, is for the account service to log.

    def _app_auth(self):
        resp = requests.post(f"{self.broker}/v1/app/auth", json={
            "client_id": self.client_id,
            "client_secret": self.client_secret,
        })
        return resp.json()["access_token"]

    def _release(self, token, key):
        # Release needs a key proof signed with the agent's own key
        url = f"{self.broker}/v1/token/release"
        requests.post(url,
            headers={"Authorization": f"DPoP {token}",
                     "DPoP": dpop_proof(key, "POST", url, token)})

    def _spawn_agent(self, app_token, name, scope, task_id, ttl=300):
        # App creates launch token via the app route (Component 2)
        lt = requests.post(f"{self.broker}/v1/app/launch-tokens",
            headers={"Authorization": f"Bearer {app_token}"},
            json={
                "agent_name": name,
                "orch_id": "fraud-pipeline",
                "task_id": task_id,
                "allowed_scope": scope,
                "max_ttl": ttl,  # at most the app's token_ttl
                "ttl": 30,
                "single_use": True,
            })
        launch_token = lt.json()["launch_token"]

        # Agent registers with Ed25519 challenge-response (Component 1)
        private_key = Ed25519PrivateKey.generate()
        pub_b64 = base64.b64encode(
            private_key.public_key().public_bytes_raw()
        ).decode()
        nonce = requests.get(f"{self.broker}/v1/challenge").json()["nonce"]
        sig_b64 = base64.b64encode(
            private_key.sign(binascii.unhexlify(nonce))
        ).decode()

        reg = requests.post(f"{self.broker}/v1/register", json={
            "launch_token": launch_token,
            "nonce": nonce,
            "public_key": pub_b64,
            "signature": sig_b64,
            "requested_scope": scope,
        })
        # Keep the key: the token names it (cnf.jkt)
        return reg.json()["access_token"], private_key
```

**What the regulator sees in the audit trail:**

```bash
# "Show me what the agents of batch 7291 were given, and when they gave it back"
# (a cancel is not filed under the task: search for event_type=token_revoked)
curl -s "https://broker.payments.internal:8080/v1/audit/events?task_id=batch-7291" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool

# Returns (each event also has its hash and the hash of the event before it):
# evt-001: agent_registered  | tx-analyzer     | batch-7291 | success
# evt-002: token_issued      | tx-analyzer     | batch-7291 | success | ttl=120
# evt-003: agent_registered  | fraud-flagger   | batch-7291 | success
# evt-004: token_issued      | fraud-flagger   | batch-7291 | success | ttl=120
# evt-005: agent_registered  | account-freezer | batch-7291 | success
# evt-006: token_issued      | account-freezer | batch-7291 | success | ttl=60
# evt-007: token_released    | account-freezer | batch-7291 | success  ← freezer done first
# evt-008: token_released    | tx-analyzer     | batch-7291 | success
# evt-009: token_released    | fraud-flagger   | batch-7291 | success
```

### The Security Story in One Table

| Without AgentWrit | With AgentWrit |
|-------------------|---------------|
| Shared API key across all agents | Each agent has unique SPIFFE identity |
| Key lives forever until manually rotated | Tokens expire in 60-120 seconds |
| Compromised agent can freeze any account | Account freezer can ONLY freeze, and only until its session ends or it is revoked |
| No audit trail of which agent did what | Hash-chained audit with task_id, agent_id, timestamps |
| Revoking the shared key kills ALL agents | Revoke one agent, one task, or one chain — granular |
| Blast radius: total | Blast radius: one agent's scope, until its session ends or it is revoked |

---

## Scenario 5: Bank — Multi-Branch Agent Coordination with Delegation

A bank operates AI agents across multiple branches. A central compliance agent oversees regional agents. Regional agents delegate to local branch agents. The delegation chain inside each signed token shows who authorized what.

### The Delegation Hierarchy

```mermaid
flowchart TB
    HQ["🏛️ Central Compliance Agent (HQ)<br/><i>scope: read:compliance:*, write:reports:*</i>"]

    NE["📍 Regional Agent (Northeast)<br/><i>scope: read:compliance:boston, read:compliance:nyc, write:reports:northeast</i>"]
    SE["📍 Regional Agent (Southeast)<br/><i>scope: read:compliance:miami, write:reports:southeast</i>"]

    BOS["🏢 Branch Agent (Boston)<br/><i>scope: read:compliance:boston</i>"]
    NYC["🏢 Branch Agent (NYC)<br/><i>scope: read:compliance:nyc</i>"]

    HQ -->|"delegates"| NE
    HQ -->|"delegates"| SE
    NE -->|"delegates"| BOS
    NE -->|"delegates"| NYC

    classDef hq fill:#1a1a2e,stroke:#e94560,color:#fff,stroke-width:2px
    classDef regional fill:#16213e,stroke:#0f3460,color:#fff
    classDef branch fill:#0f3460,stroke:#53a8b6,color:#fff

    class HQ hq
    class NE,SE regional
    class BOS,NYC branch
```

### How Delegation Chains Work

```python
# ━━━ Step 1: All agents register, each with a launch token from the bank's app ━━━
# Central has broad scope: read:compliance:*, write:reports:*

# ━━━ Step 2: Central delegates to Regional (Component 7) ━━━
# Key proof signed with central's registered key
DELEGATE = f"{BROKER}/v1/delegate"
northeast = requests.post(DELEGATE,
    headers={"Authorization": f"DPoP {central_token}",
             "DPoP": dpop_proof(central_key, "POST", DELEGATE, central_token)},
    json={
        "delegate_to": regional_northeast_id,
        "scope": ["read:compliance:boston", "read:compliance:nyc", "write:reports:northeast"],
        # Narrowed from read:compliance:* to the two Northeast branches. An identifier has
        # no levels: read:compliance:northeast would not cover northeast:boston
        "ttl": 600,
    })
northeast_token = northeast.json()["access_token"]
northeast_chain = northeast.json()["delegation_chain"]
# Chain: [{"agent": central_id, "scope": [...], "signature": "..."}]

# ━━━ Step 3: Regional delegates to Branch (Component 7) ━━━
# northeast_token names the Northeast agent's own registered key, so only
# that agent can hand it on: the proof is signed with northeast_key.
boston = requests.post(DELEGATE,
    headers={"Authorization": f"DPoP {northeast_token}",
             "DPoP": dpop_proof(northeast_key, "POST", DELEGATE, northeast_token)},
    json={
        "delegate_to": branch_boston_id,
        "scope": ["read:compliance:boston"],
        # Further narrowed to one branch
        "ttl": 300,  # shortened if northeast_token ends sooner
    })
boston_token = boston.json()["access_token"]
boston_chain = boston.json()["delegation_chain"]
# Chain: [
#   {"agent": central_id, "scope": [...], "signature": "..."},
#   {"agent": regional_ne_id, "scope": [...], "signature": "..."}
# ]

# ━━━ The Boston agent can ONLY read Boston compliance data ━━━
# It cannot read NYC data, cannot read Southeast data, cannot write reports
# Each delegation narrowed the scope. The chain shows the authorization lineage.

# ━━━ Component 4: If central is compromised, revoke the chain ━━━
requests.post(f"{BROKER}/v1/revoke",
    headers={"Authorization": f"Bearer {admin_token}"},
    json={
        "level": "chain",
        "target": central_agent_id,
    })
# This revokes central's own token and every token handed down from it,
# at any depth. One API call. Immediate effect.
# The other agents' own registration tokens keep working.

# ━━━ Component 5: The authorization path ━━━
# Auditor can trace: Boston agent → authorized by Northeast → authorized by Central
# The path is in the delegation_chain claim of the token, and each hop is in the audit log
# The token's signature protects the chain: a changed chain makes the token invalid
```

### What Each Component Delivers for the Bank

| Component | Bank Value |
|-----------|-----------|
| 1. Ephemeral Identity | Every branch agent has a unique SPIFFE ID: `spiffe://bank.internal/agent/compliance/q4-audit/boston-abc` |
| 2. Short-Lived Tokens | Branch tokens: 300s. Regional: 600s. If a branch laptop is stolen, a handed-on token still ends in minutes. A thief who also has the agent's key can renew the agent's own token until its session ends, so revoke the agent. |
| 3. Zero-Trust | The Boston agent's token does not cover NYC data. The compliance service has to check that on every request, by asking the broker and comparing the scope. |
| 4. Revocation | Revoke one branch, one region (`agent` level), or everything handed down from central (`chain` level). Granular incident response. |
| 5. Audit Trail | Regulator asks "who authorized the Boston agent to access compliance data?" — the chain in the signed token shows Central → Northeast → Boston. |
| 6. Mutual Auth | Not available: the broker has no agent-to-agent handshake. Branch agents that call each other must check each other's tokens with `POST /v1/token/validate`. |
| 7. Delegation | Scope narrows at every level. Central: `read:compliance:*` → Regional: `read:compliance:boston`, `read:compliance:nyc` → Branch: `read:compliance:boston`. Attenuation is enforced — no scope expansion possible. |
| 8. Observability | `agentwrit_registrations_total` counts sign-ups. The depth of each delegation is in the audit log (`deleg_depth`); no metric shows it, and the broker refuses more than 5 hops. |

---

## Component Coverage Across Scenarios

| Component | Scenario 1 (Loans) | Scenario 2 (DevOps) | Scenario 3 (Healthcare) | Scenario 4 (Fintech) | Scenario 5 (Bank) |
|-----------|-------------------|--------------------|-----------------------|---------------------|-------------------|
| 1. Ephemeral Identity | 3 agents, unique SPIFFE IDs | 3 registered, 2 of them with delegated tokens | 1 per consultation | 3-4 per batch | Hierarchical IDs |
| 2. Short-Lived Tokens | 300s agent, 30s launch | 120s delegated | 300s with renewal | 60-120s per agent | 300-600s tiered |
| 3. Zero-Trust | Reader can't write | Config reader can't deploy | Patient-specific scope | Freezer can't read | Branch can't read other branches |
| 4. Revocation | Token release | Chain-level emergency | Agent + task-level | Immediate release | Chain revokes entire tree |
| 5. Audit Trail | 9+ events/pipeline | Delegation + revocation | Compliance with task_id | Regulator-ready trail | Authorization lineage |
| 6. Mutual Auth | — | — | — | — | Not available in the broker |
| 7. Delegation | — | Scope narrowing | — | — | 3-level: central→regional→branch |
| 8. Observability | Metrics per scope | Revocation alerts | Sign-ups and tokens counted | Batch completion metrics | Sign-up count |

Component 6 (Mutual Auth) exists as a Go package with unit tests. The broker does not use it, so none of these scenarios has it. Agents that call each other directly must check each other's tokens.

---

## Scenario 6: Go-Native Agent — Minimal Dependencies, Minimal Attack Surface

AgentWrit's core security path — Ed25519 signing, JWT creation/verification, SHA-256 hash chains, challenge-response, scope enforcement — is built entirely on the **Go standard library**. No JWT library. No auth framework. No middleware library.

This means a Go agent integrating with AgentWrit has **zero additional dependencies** for the security-critical path. Everything needed is in `crypto/ed25519`, `crypto/sha256`, `encoding/base64`, `encoding/json`, and `net/http`.

### Why This Matters

| Risk | Typical AI Agent Stack | AgentWrit Go Agent |
|------|----------------------|-------------------|
| Supply chain attack via compromised dependency | PyJWT, python-jose, requests, cryptography — each with transitive deps | Go stdlib only. No third-party code in the auth path. |
| CVE in JWT library | Common — CVE-2022-29217 (PyJWT), CVE-2024-33663 (python-jose) | No JWT library to patch. JWT is 50 lines of `base64` + `ed25519`. |
| Dependency confusion attack | pip/npm packages can be typosquatted | Zero `go get` needed for agent auth code |
| Binary size | Python: 50MB+ with dependencies | Go: single static binary, ~15MB total |
| Audit scope | Must audit every transitive dependency | Audit scope: Go stdlib (maintained by the Go team) |

### AgentWrit Broker Dependencies

Only 5 direct dependencies, and none are in the token signing/verification path:

| Dependency | Purpose | In Security Path? |
|-----------|---------|------------------|
| `golang.org/x/crypto` | bcrypt for the operator and app secrets | Operator and app sign-in — not token path |
| `modernc.org/sqlite` | Pure-Go SQLite (no CGO, no C) | Persistence only |
| `github.com/spiffe/go-spiffe/v2` | SPIFFE ID format validation | Identity format only |
| `github.com/prometheus/client_golang` | Metrics exposition | Observability only |
| `github.com/spf13/cobra` | CLI framework (awrit) | CLI only — not broker |

**The Ed25519 signing, JWT encoding, signature verification, scope checking, revocation checking, and hash-chain audit trail use zero third-party code.**

### Go Agent Example — Complete Registration with Stdlib Only

```go
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// No third-party imports. Every package above ships with Go.

const broker = "http://localhost:8080"

func main() {
	// The app named the orchestrator and task when it created this launch token.
	launchToken := os.Getenv("LAUNCH_TOKEN")
	if launchToken == "" {
		fmt.Fprintln(os.Stderr, "LAUNCH_TOKEN not set")
		os.Exit(1)
	}

	// ━━━ Component 1: Generate Ed25519 keypair (Go stdlib) ━━━
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pubKey)

	// ━━━ Component 1: Get challenge nonce ━━━
	nonce := mustGet(broker + "/v1/challenge")["nonce"].(string)

	// ━━━ Component 1: Sign nonce with Ed25519 (Go stdlib) ━━━
	nonceBytes, _ := hex.DecodeString(nonce)
	signature := ed25519.Sign(privKey, nonceBytes)
	sigB64 := base64.StdEncoding.EncodeToString(signature)

	// ━━━ Component 1+2: Register and get scoped token ━━━
	regResp := mustPost(broker+"/v1/register", map[string]interface{}{
		"launch_token":   launchToken,
		"nonce":          nonce,
		"public_key":     pubB64,
		"signature":      sigB64,
		"requested_scope": []string{"read:data:*"},
	})

	token := regResp["access_token"].(string)
	agentID := regResp["agent_id"].(string)
	expiresIn := regResp["expires_in"].(float64)

	fmt.Printf("Registered: %s\n", agentID)
	fmt.Printf("Token expires in: %.0fs\n", expiresIn)
	fmt.Printf("Token: %s...\n", token[:40])

	// ━━━ Component 3: What a resource server does with the agent's request ━━━
	// The agent sends "Authorization: DPoP <token>" and a DPoP proof; the server
	// passes both to the broker with the method and URL it served. The broker
	// checks signature, claims, revocation and the proof.
	const serviceURL = "https://reports.example.com/data"
	req, _ := http.NewRequest("POST", broker+"/v1/token/validate",
		jsonBody(map[string]string{
			"token": token, "method": "GET", "url": serviceURL,
			"proof": keyProof(privKey, "GET", serviceURL, token),
		}))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	fmt.Printf("Token valid: %d\n", resp.StatusCode)

	// ━━━ Component 2: Renew before expiry ━━━
	// The token names privKey (cnf.jkt): renewal needs a proof signed with it.
	renewReq, _ := http.NewRequest("POST", broker+"/v1/token/renew", nil)
	renewReq.Header.Set("Authorization", "DPoP "+token)
	renewReq.Header.Set("DPoP", keyProof(privKey, "POST", broker+"/v1/token/renew", token))
	renewResp, _ := http.DefaultClient.Do(renewReq)
	defer renewResp.Body.Close()
	if renewResp.StatusCode == 200 {
		var rr map[string]interface{}
		json.NewDecoder(renewResp.Body).Decode(&rr)
		token = rr["access_token"].(string)
		fmt.Println("Token renewed — old token is now revoked (Component 4)")
	}

	// ━━━ Component 4: Release token when done ━━━
	releaseReq, _ := http.NewRequest("POST", broker+"/v1/token/release", nil)
	releaseReq.Header.Set("Authorization", "DPoP "+token)
	releaseReq.Header.Set("DPoP", keyProof(privKey, "POST", broker+"/v1/token/release", token))
	http.DefaultClient.Do(releaseReq)
	fmt.Println("Token released — task complete (Component 5: audit event recorded)")
}

// Helpers — also stdlib only

// keyProof builds the DPoP key proof for one call, signed with the agent's key.
func keyProof(priv ed25519.PrivateKey, method, url, token string) string {
	enc := base64.RawURLEncoding
	header, _ := json.Marshal(map[string]interface{}{
		"typ": "dpop+jwt", "alg": "EdDSA",
		"jwk": map[string]string{"kty": "OKP", "crv": "Ed25519",
			"x": enc.EncodeToString(priv.Public().(ed25519.PublicKey))},
	})
	jti := make([]byte, 16)
	rand.Read(jti)
	ath := sha256.Sum256([]byte(token))
	payload, _ := json.Marshal(map[string]interface{}{
		"jti": hex.EncodeToString(jti), "htm": method, "htu": url,
		"iat": time.Now().Unix(), "ath": enc.EncodeToString(ath[:]),
	})
	input := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	return input + "." + enc.EncodeToString(ed25519.Sign(priv, []byte(input)))
}

func mustGet(url string) map[string]interface{} {
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

func mustPost(url string, body interface{}) map[string]interface{} {
	resp, err := http.Post(url, "application/json", jsonBody(body))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

func jsonBody(v interface{}) io.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}
```

**What this demonstrates:**

- The entire agent auth flow — keygen, challenge, sign, register, use, renew and release with key proof — uses **zero `go get` dependencies**
- Every `import` is a Go stdlib package
- A security auditor reviewing this agent needs to audit exactly one thing: the Go standard library
- Compare to a Python agent that needs `pip install requests cryptography PyJWT` — each with its own CVE history and transitive dependency tree

### Components in the Go Agent

| Line | Component | Go Stdlib Used |
|------|-----------|---------------|
| `ed25519.GenerateKey(rand.Reader)` | 1. Ephemeral Identity | `crypto/ed25519`, `crypto/rand` |
| `hex.DecodeString(nonce)` | 1. Challenge-Response | `encoding/hex` |
| `ed25519.Sign(privKey, nonceBytes)` | 1. Cryptographic Proof | `crypto/ed25519` |
| `POST /v1/register` | 1+2. Identity + Token | `net/http`, `encoding/json` |
| `Authorization: DPoP` + `DPoP` proof | 3. Zero-Trust | `net/http` |
| `POST /v1/token/renew` (with key proof) | 2+4. Renewal + Revocation | `net/http`, `crypto/sha256` |
| `POST /v1/token/release` (with key proof) | 4+5. Release + Audit | `net/http` |

**No JWT library needed.** The broker handles JWT creation and verification. The agent just sends HTTP requests and uses the token as an opaque bearer string.

---

## What's Next?

| If you want to... | Read this |
|-------------------|-----------|
| Debug common issues | [Troubleshooting](troubleshooting.md) |
| Look up endpoints | [API Reference](api.md) |
| See the internal architecture | [Architecture](architecture.md) |

---

*Previous: [Integration Patterns](integration-patterns.md) · Next: [Troubleshooting](troubleshooting.md)*
