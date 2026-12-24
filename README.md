<p align="center">
  <img src="docs/diagrams/agentwrit-logo.png" alt="AgentWrit" width="400">
</p>

<h1 align="center">AgentWrit</h1>

[![CI](https://github.com/devonartis/agentwrit/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/devonartis/agentwrit/actions/workflows/ci.yml)
[![CodeQL](https://github.com/devonartis/agentwrit/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/devonartis/agentwrit/actions/workflows/codeql.yml)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/devonartis/agentwrit/badge)](https://securityscorecards.dev/viewer/?uri=github.com/devonartis/agentwrit)
[![Go Reference](https://pkg.go.dev/badge/github.com/devonartis/agentwrit.svg)](https://pkg.go.dev/github.com/devonartis/agentwrit)
[![Go Report Card](https://goreportcard.com/badge/github.com/devonartis/agentwrit)](https://goreportcard.com/report/github.com/devonartis/agentwrit)
[![License](https://img.shields.io/badge/License-PolyForm%20Internal%20Use%201.0.0-blue.svg)](https://polyformproject.org/licenses/internal-use/1.0.0)
[![Go Version](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)
[![Security Policy](https://img.shields.io/badge/Security-Policy-green?logo=shield)](SECURITY.md)
[![EdDSA](https://img.shields.io/badge/Signing-Ed25519%20EdDSA-8B5CF6)](https://ed25519.cr.yp.to/)
[![SPIFFE](https://img.shields.io/badge/Identity-SPIFFE-0F9D58)](https://spiffe.io/)

> [!IMPORTANT]
> **Building in public.** The broker is under active development and its security is still being hardened, so behaviour can change between releases. The Python SDK and its demos are on hold while they are reworked for these changes ([why](#sdks-and-demos)); use the [REST API](docs/api.md) in the meantime. For anything non-lab, pin to a versioned tag like `v2.0.0` or a commit-pinned digest like `main-899e4ca3` — `:latest` moves with every `main` commit and will change without notice. Issues are welcome; external PRs are paused until the contribution workflow is ready. See [CHANGELOG.md](CHANGELOG.md) for what shipped recently.

---

## What is AgentWrit?

**AgentWrit gives AI agents temporary, narrowly scoped credentials instead of long-lived API keys.**

When an AI agent needs to do something — read a customer record, call a vendor API, run a query — it asks the AgentWrit broker for a token. The token carries only the permissions it was given for that job, expires in minutes, and can be yanked at four different levels the moment anything feels wrong. The agent never touches your long-lived credentials at all.

Think of it as an issuer of legal **writs** for software: narrow authority, time-limited, revocable at the source.

### Why this matters

Traditional IAM was built for humans and long-running services — not for AI agents that spin up, do one task, and disappear. Agents are ephemeral, work task by task, and delegate to other agents. They need credentials that match that lifecycle. AgentWrit was purpose-built for it.

| Traditional IAM for agents | AgentWrit |
|---|---|
| Agents get static API keys or service account credentials designed for long-running services | Each agent gets its own short-lived token, limited to the permissions it was given |
| Credentials are over-permissioned because scoping per-task is manual and fragile | Scope attenuation is automatic — permissions cannot widen, only equal or narrower |
| Leaked credential exposes everything the service account can access | A copied agent token is refused by the broker, and by services that check it with the broker, unless the thief also has the agent's key. Where it is accepted, it opens only what its permissions allow, until it expires or, for a thief with the key, until the agent's session ends ([details](docs/concepts.md#what-limits-a-token)) |
| Revoking a static key means rotating it everywhere it's used | Revocation is instant at 4 levels — token, agent, task, or delegation chain |
| No visibility into which agent used which credential for which task | Issuing, renewing, handing on, releasing and revoking a credential is recorded per agent and task, in a hash chain that the broker checks at every start ([what it does not show](docs/concepts.md#what-the-chain-does-not-show)) |
| No native concept of agent-to-agent delegation | Delegation is built in — Agent A can delegate scope-attenuated tokens to Agent B (equal or narrower) with full chain tracking |

> **What the audit trail covers:** The broker logs credential lifecycle events — issue, renew, revoke, delegate, release, auth failures, and scope violations. It does not see what the agent does with the token at the resource server.

**Want the full security model?** → [Concepts & threat model](docs/concepts.md)

---

## Quick Start

**Prerequisites:** [Docker](https://docs.docker.com/get-docker/). Five minutes to your first agent token.

```bash
# 1. Set a strong admin secret (broker exits without it)
export AA_ADMIN_SECRET="$(openssl rand -base64 32)"

# 2. Start the broker
docker run -d --name agentwrit \
  -p 8080:8080 \
  -e AA_ADMIN_SECRET \
  -e AA_BIND_ADDRESS=0.0.0.0 \
  -e AA_DB_PATH=/data/data.db \
  -e AA_SIGNING_KEY_PATH=/data/signing.key \
  -v agentwrit-data:/data \
  devonartis/agentwrit:latest

# 3. Confirm it's up
curl -s http://localhost:8080/v1/health | jq .

# 4. Authenticate as admin
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/v1/admin/auth \
  -H "Content-Type: application/json" \
  -d "{\"secret\":\"$AA_ADMIN_SECRET\"}" | jq -r '.access_token')

# 5. Register an app (the operator sets its scope ceiling once)
APP=$(curl -s -X POST http://localhost:8080/v1/admin/apps \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "demo-app", "scopes": ["read:data:*"]}')
CLIENT_ID=$(echo "$APP" | jq -r '.client_id')
CLIENT_SECRET=$(echo "$APP" | jq -r '.client_secret')

# 6. The app signs in
APP_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/auth \
  -H "Content-Type: application/json" \
  -d "{\"client_id\":\"$CLIENT_ID\",\"client_secret\":\"$CLIENT_SECRET\"}" | jq -r '.access_token')

# 7. The app creates a launch token (one-time agent registration credential)
LAUNCH_TOKEN=$(curl -s -X POST http://localhost:8080/v1/app/launch-tokens \
  -H "Authorization: Bearer $APP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_name": "demo-agent",
    "orch_id": "my-orchestrator",
    "task_id": "task-001",
    "allowed_scope": ["read:data:*"],
    "ttl": 30
  }' | jq -r '.launch_token')

echo "Launch token: ${LAUNCH_TOKEN:0:20}..."
```

You now have a launch token. It expires 30 seconds after it is created and works once, so create it right before the agent registers. Only a registered app can create one, and only inside the scope ceiling the operator gave that app. The agent presents the launch token once to register and get its own scoped JWT.

**Next steps from here:**

| I want to... | Go to |
|---|---|
| Register an agent with this launch token (curl + openssl) | [Getting Started walkthrough →](docs/getting-started-user.md) |
| Build from source or use Docker Compose instead | [Other install options →](#other-install-options) |
| Understand what just happened (auth model, SPIFFE IDs, scopes) | [Concepts →](docs/concepts.md) |

---

## How it works

AgentWrit implements the [Ephemeral Agent Credentialing v1.4](https://github.com/devonartis/AI-Security-Blueprints/blob/main/patterns/ephemeral-agent-credentialing/versions/v1.4-technical.md) security pattern (Technical Edition; a plain-language [Executive Edition](https://github.com/devonartis/AI-Security-Blueprints/blob/main/patterns/ephemeral-agent-credentialing/versions/v1.4.md) covers the same pattern for leaders) — an 8-component architecture purpose-built for autonomous AI agents. The pattern was developed as part of the [AI Security Blueprints](https://github.com/devonartis/AI-Security-Blueprints) project and AgentWrit is its reference implementation. The broker runs seven of the eight components; agent-to-agent mutual authentication exists only as a Go package that the broker does not use.

<p align="center">
  <img src="docs/diagrams/architecture-overview.svg" alt="AgentWrit Architecture Overview" width="100%">
</p>

> **Detailed diagrams:** [Token Lifecycle](docs/diagrams/token-lifecycle.svg) · [Security Topology](docs/diagrams/security-topology.svg)

1. **Operator** registers an app with a scope ceiling
2. **App** signs in, creates a launch token inside that ceiling, and hands it to the agent for a specific task
3. **Agent** registers with the broker (Ed25519 challenge-response), gets a short-lived JWT
4. **Agent** sends the JWT (`Authorization: DPoP`) with a key proof to resource servers, which check both with the broker
5. **Agent** releases the token when done — or the broker revokes it at any of 4 levels

**10 components, one binary.** The broker handles identity, tokens, scopes, revocation, delegation, audit, app management, admin auth, observability, and persistence — all in a single Go binary with 5 direct dependencies.

| Component | What it does | Package |
|-----------|-------------|---------|
| Identity | Challenge-response registration, SPIFFE IDs | [`internal/identity`](internal/identity) |
| Token | EdDSA JWT issue / verify / renew, MaxTTL ceiling | [`internal/token`](internal/token) |
| Authz | Token checks on every protected route, scope checks on operator and app routes | [`internal/authz`](internal/authz) |
| Revocation | 4-level revoke: token, agent, task, chain | [`internal/revoke`](internal/revoke) |
| Audit | Tamper-evident hash-chain event log | [`internal/audit`](internal/audit) |
| Delegation | Scope-attenuated child tokens | [`internal/deleg`](internal/deleg) |
| App | App registration and client credentials | [`internal/app`](internal/app) |
| Admin | Admin auth (bcrypt), app management | [`internal/admin`](internal/admin) |
| Observability | Structured logging, Prometheus `/v1/metrics` | [`internal/obs`](internal/obs) |
| Store | SQLite persistence | [`internal/store`](internal/store) |

**Deep dive:** [Architecture diagrams & data flows →](docs/architecture.md)

---

## SDKs and demos

> [!NOTE]
> **The Python SDK and its demos (including MedAssist AI) are on hold while we rework them.** The broker now asks agents to prove they hold their own key before a token can be renewed, released or handed to another agent, so whoever copies a token cannot stretch its life or pass it on. The last published SDK (`agentwrit` 0.3.0 on PyPI) was built for an older broker and does not work with this one. It cannot register an agent: it does not send the orchestrator and task names (`orch_id`, `task_id`) that a launch token now needs, so the broker answers 400. The broker also refuses its renew, release and delegate calls. Rather than point you at something that does not work, we no longer link to the SDK or its demos until they are rebuilt for the current broker. They will come back once the broker's security work settles.

**What to use now:** the broker's [REST API](docs/api.md). The [Getting Started walkthrough](docs/getting-started-user.md) registers an agent and uses its token with curl and openssl; [Common Tasks](docs/common-tasks.md#build-a-key-proof) shows how to build the key proof, and the [API reference](docs/api.md#key-proof-dpop-header) explains what renew, release and delegate now require. For a working Python example of signing that proof, see the [key-proof test client](tests/p0-2-key-bound-tokens/client/README.md).

| Language | Status |
|----------|--------|
| **Python** | Being reworked for key proofs; not available for now |
| **TypeScript** | Planned |

---

## API at a glance

18 endpoints. Full schemas and examples in the [API Reference →](docs/api.md).

| | Method | Path | Who uses it |
|---|---|---|---|
| **Public** | `GET` | `/v1/health` | Anyone — health check |
| | `GET` | `/v1/metrics` | Monitoring — Prometheus |
| | `GET` | `/v1/challenge` | Agent — get registration nonce |
| | `POST` | `/v1/token/validate` | Resource server — verify a token and the agent's key proof |
| **Auth** | `POST` | `/v1/admin/auth` | Operator — get admin JWT |
| | `POST` | `/v1/app/auth` | App — client credential exchange |
| | `POST` | `/v1/app/launch-tokens` | App — create agent launch tokens within its ceiling |
| | `POST` | `/v1/register` | Agent — register with launch token |
| **Token** | `POST` | `/v1/token/renew` | Agent — renew before expiry (with key proof) |
| | `POST` | `/v1/token/release` | Agent — signal task completion (with key proof) |
| | `POST` | `/v1/delegate` | Agent — scope-attenuated child token (with key proof) |
| **Admin** | `POST` | `/v1/admin/apps` | Operator — register an app |
| | `GET` | `/v1/admin/apps` | Operator — list apps |
| | `GET` | `/v1/admin/apps/{id}` | Operator — get app details |
| | `PUT` | `/v1/admin/apps/{id}` | Operator — update app scopes/TTL |
| | `DELETE` | `/v1/admin/apps/{id}` | Operator — deregister app |
| | `POST` | `/v1/revoke` | Operator — revoke at 4 levels |
| | `GET` | `/v1/audit/events` | Operator — query audit trail |

Errors return [RFC 7807](https://tools.ietf.org/html/rfc7807) `application/problem+json`, except for an unknown path or a wrong method, which answer in plain text.

---

## Other install options

### Docker Compose (clone + build locally)

```bash
git clone https://github.com/devonartis/agentwrit.git && cd agentwrit
export AA_ADMIN_SECRET="$(openssl rand -base64 32)"
./scripts/stack_up.sh
curl -s http://localhost:8080/v1/health | jq .
```

Tear down: `./scripts/stack_down.sh`

### Build from source (Go 1.25+)

```bash
go build -o bin/broker ./cmd/broker/
go build -o bin/awrit  ./cmd/awrit/
./bin/awrit init --config-path /tmp/agentwrit/config
AA_CONFIG_PATH=/tmp/agentwrit/config ./bin/broker
```

### Pre-built Docker image tags

| Tag | Moves? | Use for |
|---|---|---|
| `v2.0.0` | No | **Production** — pinned semver |
| `main-<sha>` | No | Reproducible deploys — pinned to a commit |
| `latest` | Every `main` push | Lab and evaluation only |

**Verify the image** (optional, recommended):

```bash
cosign verify devonartis/agentwrit:latest \
  --certificate-identity-regexp='^https://github.com/devonartis/agentwrit/\.github/workflows/release\.yml@' \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com
```

---

## Configuration

All env vars use the `AA_` prefix. Only `AA_ADMIN_SECRET` is required — the broker exits without it.

| Variable | Default | What it does |
|----------|---------|-------------|
| `AA_ADMIN_SECRET` | *(required)* | Root credential — treat like a root password |
| `AA_PORT` | `8080` | HTTP listen port |
| `AA_BIND_ADDRESS` | `127.0.0.1` | Bind address (`0.0.0.0` for Docker) |
| `AA_DEFAULT_TTL` | `300` | Token lifetime in seconds (5 min) |
| `AA_MAX_TTL` | `86400` | Maximum token lifetime ceiling (24h) |
| `AA_MAX_SESSION_TTL` | `3600` | Hard end of an agent session, seconds after registration (1h); renewals stop there. Must be a whole number from 1 to 2592000 (30 days) or the broker does not start |
| `AA_DB_PATH` | `./data.db` | SQLite database path |
| `AA_SIGNING_KEY_PATH` | `./signing.key` | Ed25519 key path (auto-generated) |
| `AA_TLS_MODE` | `none` | `none`, `tls`, or `mtls` |
| `AA_LOG_LEVEL` | `verbose` | `quiet`, `standard`, `verbose`, `trace` |

**Full config reference** (all env vars, TLS/mTLS setup, config files, operator CLI): [Operator guide →](docs/getting-started-operator.md)

---

## Operator CLI (`awrit`)

```bash
go build -o bin/awrit ./cmd/awrit/
export AACTL_BROKER_URL=http://localhost:8080
export AACTL_ADMIN_SECRET="your-secret"

awrit init                                         # Generate broker config
awrit app register --name my-pipeline --scopes "read:data:*"  # Register an app
awrit revoke --level agent --target <agent-id>     # Revoke an agent, and what it handed on
awrit audit events --outcome denied --limit 20     # Query audit trail
awrit audit export > audit.json                    # Whole log, to be checked by somebody else
```

**Full CLI reference:** [awrit commands & flags →](docs/awrit-reference.md)

---

## Running tests

```bash
go test ./...              # All tests
go test ./... -short       # Unit tests only
./scripts/gates.sh task    # Build + lint + unit + security scan
./scripts/gates.sh module  # Full gates including Docker E2E
```

---

## Documentation

| I want to... | Go to |
|---|---|
| Get started from zero | [Getting Started →](docs/getting-started-user.md) |
| Integrate my app with the broker | [Developer guide →](docs/getting-started-developer.md) |
| Deploy and operate the broker | [Operator guide →](docs/getting-started-operator.md) |
| See all API endpoints and schemas | [API Reference →](docs/api.md) |
| Understand the security model | [Concepts & threat model →](docs/concepts.md) |
| See architecture diagrams | [Architecture →](docs/architecture.md) |
| Follow common workflows | [Common Tasks →](docs/common-tasks.md) |
| Debug an issue | [Troubleshooting →](docs/troubleshooting.md) |
| See real-world integration patterns | [Integration Patterns →](docs/integration-patterns.md) |
| Read the FAQ | [FAQ →](docs/faq.md) |
| Report a security vulnerability | [Security Policy →](SECURITY.md) |
| Read the changelog | [CHANGELOG →](CHANGELOG.md) |

---

## License

AgentWrit is licensed under the **[PolyForm Internal Use License 1.0.0](https://polyformproject.org/licenses/internal-use/1.0.0)** — a source-available license designed for internal business use.

**Free for internal use by anyone, including for-profit companies.** Any individual, business, or organization may use and modify AgentWrit for their own internal operations at no cost and without contacting the licensor. This includes modification by contractors acting on behalf of a permitted user. Internal business use by a for-profit company is explicitly permitted and free.

**Requires a commercial license:**

- Hosted or managed-service offerings (SaaS) to third parties — paid or free
- Embedding AgentWrit in a product you sell or sublicense
- Resale or redistribution of AgentWrit or modified versions
- Any third-party access to a running AgentWrit instance, including shared installs across unrelated organizations

**Dual-license contact:** Non-commercial and research use (nonprofits, education, mentorship programs, open-source projects, trade groups) is typically free on request. Commercial embedding, resale, and hosted-service offerings require a paid commercial license. Email **licensing@agentwrit.com** with your use case.

See [LICENSE](LICENSE) for the full license text.

---

## Built With

Built with help from [Claude](https://claude.ai) by [Anthropic](https://anthropic.com).
