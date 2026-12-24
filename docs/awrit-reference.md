# awrit CLI Reference

The operator command-line tool for managing tokens, apps, revocation, and audit trails.

---

## Overview

**awrit** is the operator CLI for the AgentWrit broker. It provides full control over token lifecycle, revocation, app management, and audit trail inspection via a set of commands backed by the broker's admin API.

awrit uses the Cobra command framework and outputs formatted tables by default, with optional JSON output for scripting.

### Installation

Build awrit from source:

```bash
cd /path/to/agentwrit
go build -o awrit ./cmd/awrit
```

Or use the pre-built binary if already available in your AgentWrit distribution.

### Quick Start

Set the required environment variables:

```bash
export AACTL_BROKER_URL="http://localhost:8080"
export AACTL_ADMIN_SECRET="your-admin-secret-here"
```

Run a command:

```bash
awrit audit events
```

Output defaults to formatted tables. Add `--json` to any command for raw JSON:

```bash
awrit audit events --json
```

---

## Environment Configuration

### Required Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `AACTL_BROKER_URL` | Broker base URL (scheme + host + optional port) | `http://localhost:8080` or `https://broker.example.com:9443` |
| `AACTL_ADMIN_SECRET` | Admin secret for authentication | See broker deployment docs for secret rotation |

### Authentication Flow

1. awrit reads `AACTL_ADMIN_SECRET` from the environment
2. Each command that needs the operator sends a POST to `/v1/admin/auth` with `{"secret": "..."}`
3. The broker returns a short-lived JWT (`access_token`)
4. The command uses that token as a Bearer token for its requests. The token is not saved: the next command signs in again

### Security Notes

- **Never commit secrets to version control.** Fill the environment variable from a secret manager or your CI/CD secret store.
- The admin secret grants full broker control. Restrict access to operators only.
- The token is kept in memory while one command runs, and is not written to disk.

---

## Global Flags

All commands support the following global flag:

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--json` | bool | false | Output raw JSON instead of formatted table. Useful for scripting and integration with other tools. |

Example:
```bash
awrit --json audit events
```

---

## Commands

### audit events

**Synopsis:**
```
awrit audit events [flags]
```

**Description:**

Query the broker's audit trail. It records issuing, renewing, handing on and revoking tokens, changes to apps, and most refusals. Use filters to narrow results for investigation, compliance, or monitoring.

**Flags:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--agent-id` | string | (empty) | Filter by agent SPIFFE ID. Shows all events for a specific agent, including access it handed to another agent. `app:<app-id>` shows an app's refused launch token requests, its agents' refused sign-ups, and their renewals and hand-offs refused because of the app's current limit. It does not show `launch_token_reused` or `app_auth_failed`, whose agent ID is empty: use `--event-type` for those. |
| `--task-id` | string | (empty) | Filter by task ID. Shows the events filed under that task; the cancel of the task, for example, is not (see the examples). If the task was cancelled, you also see later tries at the broker with access its agents had been handed or had handed on. |
| `--event-type` | string | (empty) | Filter by event type (e.g., `token_issued`, `token_revoked`, `delegation_created`, `scope_violation`). |
| `--since` | string | (empty) | Events after this time in RFC3339 format (e.g., `2026-02-27T10:30:00Z`). |
| `--until` | string | (empty) | Events before this time in RFC3339 format. |
| `--limit` | int | 100 | Maximum number of results to return. Use for pagination. |
| `--offset` | int | 0 | Pagination offset. Skip first N results. |
| `--outcome` | string | (empty) | Filter by outcome: `success` or `denied`. Useful for finding failed operations or abuse attempts. |

**Output (Table):**

| Column | Description |
|--------|-------------|
| ID | Unique event identifier (sequential, e.g. `evt-000001`) |
| TIMESTAMP | RFC3339 timestamp when the event occurred |
| EVENT TYPE | Type of event (token_issued, token_revoked, etc.) |
| AGENT ID | SPIFFE ID of the agent involved. For a refusal before an agent has one: `app:<app-id>`, or `admin` for the operator. Empty for broker operations, `launch_token_reused` and `app_auth_failed` |
| OUTCOME | success or denied |
| DETAIL | Additional context, truncated to 60 characters for readability |

**Output (JSON):**

```json
{
  "events": [
    {
      "id": "evt-000001",
      "timestamp": "2026-02-27T15:32:10Z",
      "event_type": "token_issued",
      "agent_id": "spiffe://example.com/agent/crawler",
      "outcome": "success",
      "detail": "Token issued for scope read:data:*"
    }
  ],
  "total": 42,
  "offset": 0,
  "limit": 100
}
```

**Examples:**

List events (the oldest 100; use `--since`, or `--limit` and `--offset`, for later ones):
```bash
awrit audit events
```

Find all token revocation events in the last hour:
```bash
awrit audit events --event-type token_revoked --since 2026-02-27T14:32:10Z
```

Show refused requests (the oldest 100):
```bash
awrit audit events --outcome denied
```

Show an app's refused launch token requests and its agents' refused sign-ups (app IDs are in `awrit app list`):
```bash
awrit audit events --agent-id app:<app-id> --outcome denied
```

Show app registrations and changes the broker refused:
```bash
awrit audit events --event-type app_registration_denied
awrit audit events --event-type app_update_denied
```

Audit a specific agent (with JSON output for parsing):
```bash
awrit audit events --agent-id spiffe://example.com/agent/crawler --json
```

See what an agent handed on, to whom and for how long (the full detail needs `--json`):
```bash
awrit audit events --event-type delegation_created --agent-id spiffe://example.com/agent/crawler --json
```

See who kept trying at the broker after a task was cancelled (tries an outside service refused are not in the log):
```bash
awrit audit events --event-type token_revoked_access --task-id task-001 --json
```

A search by task shows only what is filed under that task. For example, the cancel itself is not: use `--event-type token_revoked`. Access handed to one of its agents from another task is not either: use `--agent-id` with the agent that received it.

Paginate through 1000 events in batches of 100:
```bash
awrit audit events --limit 100 --offset 0
awrit audit events --limit 100 --offset 100
```

**API Endpoint:**

`GET /v1/audit/events?agent_id=...&task_id=...&event_type=...&since=...&until=...&limit=...&offset=...&outcome=...`

---

### audit export

**Synopsis:**
```
awrit audit export > audit.json
```

**Description:**

Write the whole audit log to standard output as one JSON document, so that somebody else can [check it](common-tasks.md#check-the-audit-log-from-outside) or keep it. It has the shape of the `audit events --json` output, with every event, one per line, and `total` and `limit` set to their number.

It signs in once and reads all pages. A very large export that takes longer than the operator token lasts signs in again. Events recorded after it started are left out, so the log can be exported while agents work. Its own sign-in is in it.

It takes no filters, because a filtered log cannot be checked. `--json` changes nothing.

**If it fails halfway,** it says so on standard error and exits with 1. What it wrote until then is not a complete JSON document. When a script replaces an older copy, write to another file first:

```bash
awrit audit export > audit.json.new && mv audit.json.new audit.json
```

**API Endpoint:**

`GET /v1/audit/events?limit=1000&offset=...`, once for every 1000 events

---

### token release

**Synopsis:**
```
awrit token release --token <jwt>
```

**Description:**

Release (self-revoke) an agent token. The token being released must be provided via the `--token` flag. This endpoint allows agents to revoke their own tokens or operators to test the release flow.

**Key-bound agent tokens cannot be released with this command.** Since key binding, every agent token names the agent's key (`cnf.jkt`), and releasing it needs a proof signed with that key (see [API: Key proof](api.md#key-proof-dpop-header)). `awrit` does not hold the agent's key and sends the token as `Bearer` without a proof, so the broker answers 401 (`invalid authorization scheme`) and the token stays valid. The agent releases its own token with a key proof; an operator who needs to cancel an agent token uses `awrit revoke --level token --target <jti>`. This command still releases tokens that name no key (agent tokens issued before key binding).

When a token is released, it is added to the revocation list. Subsequent requests with that token are rejected (HTTP 401). On authenticated endpoints they are recorded in the audit log as `token_revoked_access` until the token expires; `/v1/token/validate` records nothing.

Running the command again is safe: the broker refuses the token with 401 `"token verification failed"`, and `awrit` reports that there is nothing to release and exits 0. The broker gives that answer for any token it does not accept, so the message does not say which of released, revoked or expired applies. A token issued by a different broker, or a damaged one (truncated, quoted, or with `Bearer ` in front), gets the same answer: nothing was released. If you are releasing a leaked token, check that `AACTL_BROKER_URL` points at the broker that issued it. Any other error exits non-zero.

**Flags:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--token` | string | (required) | The agent JWT to release. Must be a valid JWT; invalid tokens are rejected. |

**Output (Success):**

```
Token released successfully.
```

Or if the token is no longer active:

```
Token is not active (already released, revoked or expired) — nothing to release.
```

**Output (JSON):**

JSON output mode is not applicable to this command. A fresh release (HTTP 204) and a token that is no longer active both exit with status 0.

**Examples:**

Release a token that names no key (one issued before key binding), stored in an environment variable:
```bash
awrit token release --token "$AGENT_TOKEN"
```

Cancel a key-bound agent token, which is every agent token issued today:
```bash
awrit revoke --level token --target <jti>
```

**API Endpoint:**

`POST /v1/token/release` (a key-bound agent token also needs a key proof, which `awrit` does not send)

**Authentication:**

This endpoint uses the token being released as its credential. `awrit` sends it as `Bearer`. Unlike other awrit commands, it does not use the admin secret. This allows agents to revoke their own tokens or operators to test revocation with an agent's token.

**Status Codes:**

- `204 No Content` — Token released successfully
- `400 Bad Request` — Invalid or malformed token
- `401 Unauthorized` (`invalid authorization scheme`) — The token names the agent's key, so it must be sent as `DPoP` with a key proof; the token is not released. Use `awrit revoke --level token --target <jti>`
- `401 Unauthorized` (`token verification failed`) — The token is already released, revoked, expired or otherwise not accepted

---

### revoke

**Synopsis:**
```
awrit revoke --level <level> --target <target>
awrit revoke --level task --app <app-id> --target <task-id>
```

**Description:**

Revoke tokens at various granularity levels. Supports four revocation scopes:

- **token** — Revoke a specific token by its JTI (JWT ID). Tokens handed on from it keep working
- **agent** — Revoke all tokens issued to an agent (by SPIFFE ID), and every token handed on through that agent by delegation, at any depth. A target of `app:<app-id>` stops an app's own tokens, its agents and what they handed on; to get rid of an app use `awrit app remove`, which does this too
- **task** — Revoke all tokens of one app's agents on a task (by app ID and task ID), and every token handed to one of them or on through one of them by delegation, at any depth. Afterwards nobody can hand access to an agent of that task, and no new agent of the app can register on it. Apps choose their own task names, so `--app` is required; another app's task of the same name keeps working. Agent tokens issued before tokens named their app are stopped by any app's cancel of their task name, and task cancels made before `--app` existed keep stopping that name in every app
- **chain** — Revoke a root agent's own token and every token handed down from it. Use **agent** to also stop what an agent in the middle of a chain was handed and passed on

Revocation is idempotent: revoking already-revoked tokens or targets returns success.

**A mistyped `--target` also returns success.** The broker saves the cancel for any target and checks only the app given with `--app`. The real agent then keeps working. Copy the name from the audit trail and [check that the cancel hit the right agent](common-tasks.md#check-that-a-cancel-hit-the-right-agent).

**Flags:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--level` | string | (required) | Revocation granularity: `token`, `agent`, `task`, or `chain`. |
| `--target` | string | (required) | Identifier based on level: JTI (token), SPIFFE ID (agent/chain), `app:<app-id>` (agent), or task ID (task). |
| `--app` | string | (required for `task`) | App ID whose task to revoke, as shown by `awrit app list`. A removed app is accepted. Only for `--level task`; refused with the other levels. |

After a successful `--level token`, a reminder is printed on stderr. It is not printed with `--json`, and stdout holds only the result:

```
Only this one token was stopped. Tokens handed on from it keep working. To stop an agent and everything it handed on, use --level agent.
```

**Output (Table):**

| Column | Description |
|--------|-------------|
| REVOKED | Always true: the cancel was saved. It does not say that the target exists |
| LEVEL | Revocation level used |
| TARGET | The target identifier that was revoked |
| APP | The app whose task was revoked, as the broker answered it. Only for `--level task`. Empty means that the broker is older than this `awrit`: it ignored `--app` and revoked the task in every app |
| COUNT | Always 1: one cancel was saved. It is not a number of tokens |

**Output (JSON):**

```json
{
  "revoked": true,
  "level": "agent",
  "target": "spiffe://example.com/agent/crawler",
  "count": 1
}
```

**Examples:**

Revoke a specific token by JTI:
```bash
awrit revoke --level token --target "jti-abc123"
```

Revoke all tokens issued to an agent (e.g., after compromise):
```bash
awrit revoke --level agent --target "spiffe://example.com/agent/crawler"
```

Revoke all tokens for one app's task, and all access handed to or by its agents:
```bash
awrit revoke --level task --app "app-my-pipeline-a1b2c3" --target "task-456"
```

Revoke a root agent's own token and every token handed down from it:
```bash
awrit revoke --level chain --target "spiffe://example.com/agent/root-agent"
```

Revoke and check the result in JSON:
```bash
awrit revoke --level agent --target "spiffe://example.com/agent/crawler" --json
```

**API Endpoint:**

`POST /v1/revoke`

**Request Body:**

```json
{
  "level": "agent",
  "target": "spiffe://example.com/agent/crawler"
}
```

For `--level task` the body also holds `"app_id"`.

**Status Codes:**

- `200 OK` — The cancel was saved, whether or not the target exists
- `400 Bad Request` — Invalid level
- `404 Not Found` — The broker never had the app given with `--app`; nothing was revoked
- `401 Unauthorized` — Admin secret missing or invalid

---

### app register

**Synopsis:**
```
awrit app register --name <name> --scopes <scope1>,<scope2>,... [--token-ttl N]
```

**Description:**

Register a new app and receive generated credentials (client_id and client_secret). The app can then authenticate via the `/v1/app/auth` endpoint to obtain access tokens for agents.

The scope ceiling defines the maximum set of scopes that app's agents can request. The client_secret is shown only once and cannot be retrieved later — save it immediately.

**Flags:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--name` | string | (required) | Human-readable app name for identification |
| `--scopes` | string | (required) | Comma-separated scope ceiling (e.g., `read:data:*,write:data:*`) |
| `--token-ttl` | int | (global AA_APP_TOKEN_TTL) | App token lifetime in seconds (overrides global default); also the longest agent token the app can create |

**Output (Table):**

| Column | Description |
|--------|-------------|
| APP_ID | Unique app identifier |
| CLIENT_ID | Client identifier for app authentication |
| CLIENT_SECRET | Secret credential (shown once only) |
| SCOPES | Scope ceiling |
| TOKEN_TTL | App JWT TTL in seconds |

**Output (JSON):**

```json
{
  "app_id": "app-12345",
  "client_id": "app_crawler",
  "client_secret": "secret_abc123def456...",
  "scopes": ["read:data:*", "write:data:*"],
  "token_ttl": 1800
}
```

**Examples:**

Register an app with read-only scopes:
```bash
awrit app register --name "crawler" --scopes read
```

Register an app with several scopes and a custom TTL:
```bash
awrit app register --name "data-tool" --scopes "read:data:*,write:data:*" --token-ttl 3600
```

Get the result as JSON:
```bash
awrit app register --name "webhook" --scopes "write" --json
```

**API Endpoint:**

`POST /v1/admin/apps`

**Request Body:**

```json
{
  "name": "crawler",
  "scopes": ["read:data:*", "write:data:*"],
  "token_ttl": 1800
}
```

---

### app list

**Synopsis:**
```
awrit app list
```

**Description:**

List all registered apps. Shows app name, ID, client ID, scope ceiling, TTL, status, and creation time.

**Flags:**

None specific to this command. Supports global `--json` flag.

**Output (Table):**

| Column | Description |
|--------|-------------|
| NAME | App name |
| APP_ID | Unique app identifier |
| CLIENT_ID | Client identifier |
| STATUS | Operational status (active, inactive) |
| SCOPES | Scope ceiling (comma-separated) |
| TOKEN_TTL | App JWT TTL in seconds |
| CREATED | RFC3339 timestamp of registration |

**Output (JSON):**

```json
{
  "apps": [
    {
      "app_id": "app-12345",
      "name": "crawler",
      "client_id": "app_crawler",
      "scopes": ["read:data:*", "write:data:*"],
      "token_ttl": 1800,
      "status": "active",
      "created_at": "2026-02-20T08:15:00Z"
    }
  ],
  "total": 1
}
```

**Examples:**

List all apps:
```bash
awrit app list
```

Count registered apps:
```bash
awrit app list --json | jq '.total'
```

**API Endpoint:**

`GET /v1/admin/apps`

---

### app get

**Synopsis:**
```
awrit app get <app-id>
```

**Description:**

Retrieve full details of a specific registered app, including scope ceiling, TTL, status, and timestamps.

**Arguments:**

| Argument | Description |
|----------|-------------|
| `app-id` | App identifier (required, positional) |

**Flags:**

None specific to this command. Supports global `--json` flag.

**Output (Table):**

| Column | Description |
|--------|-------------|
| APP_ID | App identifier |
| NAME | App name |
| CLIENT_ID | Client identifier |
| STATUS | Operational status |
| SCOPES | Scope ceiling (comma-separated) |
| TOKEN_TTL | App JWT TTL in seconds |
| CREATED | Creation timestamp |
| UPDATED | Last update timestamp |

**Output (JSON):**

```json
{
  "app_id": "app-12345",
  "name": "crawler",
  "client_id": "app_crawler",
  "scopes": ["read:data:*", "write:data:*"],
  "token_ttl": 1800,
  "status": "active",
  "created_at": "2026-02-20T08:15:00Z",
  "updated_at": "2026-02-27T15:32:10Z"
}
```

**Examples:**

Get app details:
```bash
awrit app get app-12345
```

**API Endpoint:**

`GET /v1/admin/apps/{app-id}`

---

### app update

**Synopsis:**
```
awrit app update --id <app-id> [--scopes <scope1>,<scope2>,...] [--token-ttl N]
```

**Description:**

Update an app's scope ceiling and/or token TTL. At least one of `--scopes` or `--token-ttl` is required.

Launch tokens already made are held to the new limits when an agent registers with them. Agents already running are held to them the next time they renew or hand access on: a token that holds more than the new ceiling cannot be renewed, only access inside the ceiling can be handed on, and a longer lifetime is shortened to the new TTL. An agent that is refused registers again within the new ceiling.

Tokens already issued are not revoked: each works until its own end. Use `awrit revoke` if an agent must stop at once. To see which agents were refused, run `awrit audit events --agent-id app:<app-id>`.

**Flags:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--id` | string | (required) | App ID to update |
| `--scopes` | string | (empty) | New comma-separated scope ceiling |
| `--token-ttl` | int | (none) | New app token lifetime in seconds; also the longest lifetime of its agents' tokens, including the next token of agents already running |

**Output (Table):**

| Column | Description |
|--------|-------------|
| APP_ID | App identifier |
| SCOPES | Updated scope ceiling |
| TOKEN_TTL | Updated TTL in seconds |
| UPDATED_AT | Update timestamp |

**Output (JSON):**

```json
{
  "app_id": "app-12345",
  "scopes": ["read"],
  "token_ttl": 3600,
  "updated_at": "2026-02-27T15:32:10Z"
}
```

**Examples:**

Widen scope ceiling:
```bash
awrit app update --id app-12345 --scopes "read:data:*,write:data:*"
```

Update TTL only:
```bash
awrit app update --id app-12345 --token-ttl 7200
```

Narrow both scopes and TTL:
```bash
awrit app update --id app-12345 --scopes "read" --token-ttl 1800
```

**API Endpoint:**

`PUT /v1/admin/apps/{app-id}`

**Request Body:**

```json
{
  "scopes": ["read"],
  "token_ttl": 3600
}
```

---

### app remove

**Synopsis:**
```
awrit app remove --id <app-id>
```

**Description:**

Deregister an app (soft delete). The app record is retained for audit purposes, but the app can no longer authenticate, its tokens are revoked and its unused launch tokens register no agent. Every agent it registered is stopped at once, with everything those agents handed on, so work in progress stops. Other apps are not affected.

Agent tokens issued before the broker version that added the `app_id` claim do not name their app and are not stopped by this. They end at their session end at the latest; use `awrit revoke --level agent` to stop such an agent sooner.

**Flags:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--id` | string | (required) | App ID to deregister |

**Output (Table):**

| Column | Description |
|--------|-------------|
| APP_ID | App identifier |
| STATUS | Status after deregistration (`inactive` — soft delete, record retained) |
| DEREGISTERED_AT | Deregistration timestamp |

**Output (JSON):**

```json
{
  "app_id": "app-12345",
  "status": "inactive",
  "deregistered_at": "2026-02-27T15:32:10Z"
}
```

**Examples:**

Deregister an app:
```bash
awrit app remove --id app-12345
```

**API Endpoint:**

`DELETE /v1/admin/apps/{app-id}`

---

### init

**Synopsis:**
```
awrit init [--mode {dev|prod}] [--config-path PATH] [--force]
```

**Description:**

Initialize AgentWrit by generating a cryptographically secure admin secret and writing a configuration file.

In **dev mode**, the plaintext secret is stored in the config file for easy retrieval during development. In **prod mode**, only the bcrypt hash is stored — the plaintext is shown once on stdout and never saved to disk.

Use the generated secret to set `AACTL_ADMIN_SECRET` for subsequent awrit commands.

**Flags:**

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--mode` | string | dev | Initialization mode: `dev` (plaintext stored) or `prod` (bcrypt hash only) |
| `--config-path` | string | (default) | Explicit path to write config file (default: `~/.broker/config`) |
| `--force` | bool | false | Overwrite existing config file without confirmation |

**Output:**

```
Config written to: /home/user/.broker/config

Admin secret: dGVzdC1zZWNyZXQtdmFsdWUtYmFzZTY0LWVuY29kZWQtdGV4dA...

Dev mode: secret is also stored in the config file.
```

Or in prod mode:

```
Config written to: /etc/broker/config

Admin secret: dGVzdC1zZWNyZXQtdmFsdWUtYmFzZTY0LWVuY29kZWQtdGV4dA...

WARNING: Save this secret now. It will not be shown again.
Store it in your secrets manager (Vault, AWS Secrets Manager, etc.).
```

**Examples:**

Initialize in dev mode (default):
```bash
awrit init
```

Initialize in prod mode with explicit path:
```bash
awrit init --mode prod --config-path /etc/broker/config
```

Reinitialize with force:
```bash
awrit init --force
```

**Output File Format:**

The config file is a plain `KEY=VALUE` file (not YAML) containing the admin secret (plaintext in dev, bcrypt hash in prod). Lines starting with `#` are comments; the parser reads `MODE` and `ADMIN_SECRET`:

```ini
# Broker Configuration
# Generated by: awrit init --mode=dev
MODE=development
ADMIN_SECRET=dGVzdC1zZWNyZXQtdmFsdWU=
```

or in prod:

```ini
MODE=production
ADMIN_SECRET=$2a$12$...bcrypt.hash.here...
```

---

## Common Workflows

### Incident Response: Audit, Revoke, and Verify

**Scenario:** An agent token may have been compromised. Investigate, revoke it, and confirm.

**Steps:**

1. **Audit the agent's recent activity:**
   ```bash
   awrit audit events --agent-id "spiffe://example.com/agent/crawler" --since 2026-02-27T10:00:00Z
   ```
   Review the event detail column for suspicious operations (e.g., unexpected scopes requested, denials).

2. **Revoke all tokens for the agent:**
   ```bash
   awrit revoke --level agent --target "spiffe://example.com/agent/crawler"
   ```
   This immediately invalidates the agent's tokens and forces re-authentication.

3. **Verify revocation by checking recent events:**
   ```bash
   awrit audit events --agent-id "spiffe://example.com/agent/crawler" --event-type token_revoked
   ```
   This shows that the cancel was recorded for the name you typed. A mistyped name is recorded too, so run `awrit audit events --event-type agent_registered --agent-id "spiffe://example.com/agent/crawler"` with exactly the same ID: it has to show one row. Without the `--agent-id` filter only the oldest 100 matches are listed. See [more checks](common-tasks.md#check-that-a-cancel-hit-the-right-agent).

4. **(Optional) Check if the agent can still authenticate:**
   Have the agent renew its current token. It should receive a 401 Unauthorized, and no `token_renewed` event for it may be dated after the cancel. A `token_revoked_access` event alone is no proof: a token the agent had already renewed or released gives the same event.

### Follow One Agent Through Its Renewals

**Scenario:** A token ID (`jti`) turned up in a service's log. Find out which agent it belonged to and what came before and after it.

An agent replaces its token with every renewal, so one piece of work uses many tokens. The audit log links them. A token ID is not the token and cannot be used as one.

**Steps:**

1. **Find the agent.** Put the token ID in place of `<jti>`:
   ```bash
   awrit audit events --limit 1000 --json | jq -r '.events[] | select(.event_type == "token_issued" or .event_type == "token_renewed") | select(.detail | contains("<jti>")) | [.timestamp, .event_type, .agent_id] | @tsv'
   ```
   Only these two events are searched, because in others the ID can be something a caller typed. One request returns the oldest 1000 matches, so on a busy broker add `--since` with a time before the token was issued. No result can also mean an operator or app token, whose sign-in does not record an ID, or a token handed on by another agent. A handed-on token starts at `delegation_created`, not at `token_issued`, and is never renewed. Its `delegation_created` event ends with `jti=`, its own ID, and `giver_jti=`, the ID of the token it was made from. To search by it, use the same command with `delegation_created` as the event type and `test(" jti=<jti> giver_jti=[0-9a-f]+$")` in place of `contains("<jti>")`. Hand-offs saved by earlier versions hold no token ID: find the agent by task and time.

2. **List that agent's tokens in order:**
   ```bash
   awrit audit events --agent-id "<agent-id>" --limit 1000 --json | jq -r '.events[] | select(.event_type == "token_issued" or .event_type == "token_renewed") | [.timestamp, .detail] | @tsv'
   ```
   `token_issued` gives the first token as `jti=`. Each `token_renewed` gives the replaced token as `old_jti=` and the new one as `new_jti=`.

3. **Look for refused attempts:**
   ```bash
   awrit audit events --agent-id "<agent-id>" --outcome denied --limit 1000 --json | jq -r '.events[] | [.timestamp, .event_type, .detail] | @tsv'
   ```
   In this list `token_renewal_failed`, `key_proof_failed`, `token_revoked_access` and `token_auth_failed` hold `jti=`, the token that was tried. Other refusals, such as `scope_violation`, need not name a token.

Use `--json`: the table cuts the detail at 60 characters. One request returns at most 1000 events, the oldest first; page through more with `--offset`, or narrow with `--since` and `--until`.

### Token Lifecycle Monitoring

**Scenario:** Understand token issuance and revocation patterns for compliance or troubleshooting.

**Steps:**

1. **Count all tokens issued today:**
   ```bash
   awrit audit events --event-type token_issued --since 2026-02-27T00:00:00Z --limit 1000 --json | jq '.total'
   ```

2. **Find revocation events by outcome:**
   ```bash
   awrit audit events --event-type token_revoked --outcome success --limit 100
   ```

3. **Identify refused requests:**
   ```bash
   awrit audit events --outcome denied --limit 100
   ```

4. **Export audit data for external analysis:**
   ```bash
   awrit audit export > audit_export.json
   ```
   Process the JSON with external tools (jq, Python, etc.) for further analysis. `awrit audit events` returns at most 1000 events.

---

## Exit Codes

| Code | Meaning | Example |
|------|---------|---------|
| 0 | Command succeeded | Token released successfully, events listed |
| 1 | Command failed | Missing required flag, invalid broker URL, network error, HTTP 4xx/5xx response |

On error, awrit prints a descriptive message to stderr and exits with code 1.

---

## Error Handling

### Common Errors

**AACTL_BROKER_URL is not set**
```
Error: AACTL_BROKER_URL is not set
```
Set the environment variable:
```bash
export AACTL_BROKER_URL="http://localhost:8080"
```

**AACTL_ADMIN_SECRET is not set**
```
Error: AACTL_ADMIN_SECRET is not set
```
Set the environment variable:
```bash
export AACTL_ADMIN_SECRET="your-secret"
```

**auth failed (HTTP 401)**
```
Error: auth failed (HTTP 401): invalid admin secret
```
Check that `AACTL_ADMIN_SECRET` matches the broker's configured secret. See broker deployment docs for secret rotation.

**HTTP 404: endpoint not found**
```
Error: HTTP 404: endpoint not found
```
Verify `AACTL_BROKER_URL` points to a running broker. Check that the broker port matches (default 8080).

**Invalid RFC3339 timestamp**
```
Error: invalid timestamp format
```
Ensure `--since` and `--until` use RFC3339 format: `2026-02-27T15:32:10Z` or `2026-02-27T15:32:10-05:00`.

**--limit or --offset is negative**
```
Error: limit must be > 0
```
Use positive integers only. Default limit is 100 if not specified.

---

## Output Modes

### Table Output (Default)

Human-readable formatted tables with tab-separated columns:

```bash
awrit audit events
```

Output:
```
ID                                    TIMESTAMP              EVENT TYPE      AGENT ID                                      OUTCOME  DETAIL
evt-000001                            2026-02-27T15:32:10Z  token_issued    spiffe://example.com/agent/crawler              success  Token issued for scope read
```

**Advantages:**
- Readable in terminal
- No parsing required for human inspection
- Progress and metadata printed to stderr

**Disadvantages:**
- Hard to parse programmatically
- Fixed column widths may truncate long values

### JSON Output

Structured JSON output suitable for scripting and automation:

```bash
awrit audit events --json
```

Output:
```json
{
  "events": [
    {
      "id": "evt-000001",
      "timestamp": "2026-02-27T15:32:10Z",
      "event_type": "token_issued",
      "agent_id": "spiffe://example.com/agent/crawler",
      "outcome": "success",
      "detail": "Token issued for scope read"
    }
  ],
  "total": 1,
  "offset": 0,
  "limit": 100
}
```

**Advantages:**
- Fully structured and parseable
- No truncation
- Suitable for piping to tools like jq, Python, or Go
- Machine-readable for automation

**Disadvantages:**
- Less human-readable
- Requires tools to parse and filter

### Combining with Unix Tools

**Count events:**
```bash
awrit audit events --json | jq '.total'
```

**Filter by outcome:**
```bash
awrit audit events --json | jq '.events[] | select(.outcome == "denied")'
```

**Extract agent IDs:**
```bash
awrit audit events --json | jq '.events[].agent_id' | sort | uniq
```

**Export to CSV (using jq):**
```bash
awrit audit events --json | jq -r '.events[] | [.id, .timestamp, .event_type, .agent_id, .outcome] | @csv' > audit.csv
```

---

## Security Best Practices

### Admin Secret Management

1. **Never hardcode secrets** in scripts, containers, or version control.
2. **Do not keep the secret in a file.** Fill the environment variable `AACTL_ADMIN_SECRET` from your secret store when you need it.
3. **Rotate secrets regularly** according to your security policy.
4. **Restrict access** to the environment where `AACTL_ADMIN_SECRET` is set (CI/CD runners, bastion hosts, operator workstations).
5. **Audit secret usage** by enabling verbose logging on the broker side.

### Token Handling

1. **Never log or display agent tokens** in full unless necessary for debugging.
2. **Let the agent release its own token** with a key proof. To cancel an agent's token as the operator, use its ID:
   ```bash
   awrit revoke --level token --target <jti>
   ```
3. **Revoke tokens immediately** if accidentally exposed.
4. **Test revocation** in staging before using in production.

### Audit Trail

1. **Review audit events regularly** for suspicious patterns (failed auth, unusual revocations).
2. **Export and archive audit logs** for compliance and forensic analysis, with [`awrit audit export`](#audit-export). Have somebody else [check the export](common-tasks.md#check-the-audit-log-from-outside) and keep the last line of the result.
3. **Set up alerts** for high-risk events (e.g., mass revocations, failed auth attempts).
4. **Correlate awrit operations** with application logs to understand impact.

---

## Advanced Usage

### Integration with Monitoring

Export the denied events of the last hour to a monitoring system. Without `--since` you get the oldest events. Run this as a script: `set -e` stops it when `date` fails. The `-d` form is for GNU date; other systems, such as Alpine, need their own:

```bash
#!/bin/bash
set -e
SINCE=$(date -u -d '1 hour ago' +%Y-%m-%dT%H:%M:%SZ)   # GNU date; macOS: date -u -v-1H +%Y-%m-%dT%H:%M:%SZ
awrit audit events --outcome denied --since "$SINCE" --limit 1000 --json | jq '.events' | \
  curl -X POST \
    -H "Content-Type: application/json" \
    -d @- \
    https://monitoring.example.com/api/events
```

### Batch Revocation

Revoke all tokens for multiple agents from a list:

```bash
cat agents.txt | while read agent_id; do
  awrit revoke --level agent --target "$agent_id"
done
```

---

## Troubleshooting

### Slow Audit Queries

**Problem:** `awrit audit events` takes a long time to return.

**Solutions:**
- Reduce the `--limit` (default 100, at most 1000 per call).
- Use `--since` and `--until` to narrow the time window.
- Use `--offset` and `--limit` to read further pages.

### Revocation Not Taking Effect

**Problem:** Agents still authenticate after revocation.

**Solutions:**
- Confirm the revocation succeeded: `awrit audit events --event-type token_revoked` should show a recent event.
- Check broker logs for errors during revocation.
- Check that the service the agent calls asks the broker about each token (`POST /v1/token/validate`). A service that only checks the signature, or keeps an earlier answer, does not see a revocation.
- Check that the target was typed correctly: [Check that a cancel hit the right agent](common-tasks.md#check-that-a-cancel-hit-the-right-agent).

---

## Related Documentation

- **[Concepts](concepts.md)** — Understand agents, tokens, scopes, and delegation.
- **[Getting Started: Operator](getting-started-operator.md)** — Initial broker setup and awrit configuration.
- **[Common Tasks](common-tasks.md)** — Step-by-step guides for operations.
- **[API Reference](api.md)** — Full HTTP API specification (what awrit uses under the hood).
- **[Troubleshooting](troubleshooting.md)** — Resolve broker issues.

---

## FAQ

**Q: Can awrit be used remotely?**

A: Yes. Set `AACTL_BROKER_URL` to any reachable broker URL (e.g., `https://broker.example.com:9443`). The broker must have network access from your machine.

**Q: Can I run awrit commands in a container or CI/CD pipeline?**

A: Yes. Pass `AACTL_BROKER_URL` and `AACTL_ADMIN_SECRET` as environment variables. Use JSON output (`--json`) for reliable parsing.

**Q: What happens if the broker is down?**

A: awrit will fail with a network error. Retry after the broker recovers.

**Q: Can I revoke all tokens at once?**

A: Use `awrit revoke --level agent --target <agent-id>` to revoke all tokens for an agent, or `--level chain` for a root agent's own token and everything handed down from it. There is no global "revoke all" command by design (safety).

**Q: How do I rotate the admin secret?**

A: See the broker deployment documentation. Once rotated, update `AACTL_ADMIN_SECRET` in your environment before running awrit again.

**Q: Can awrit run without the broker's admin secret?**

A: No. Admin operations (audit, revoke, app management) require authentication. Agent operations like `awrit token release` require the agent's own token, not the admin secret.

**Q: How do I automate daily audit exports?**

A: Put this in a script and run it once a day with cron or a systemd timer. It saves the whole log, so the file can be [checked](common-tasks.md#check-the-audit-log-from-outside):
   ```bash
   #!/bin/bash
   set -e
   f="/backups/audit-$(date -u +%Y-%m-%d).json"
   awrit audit export > "$f.new"
   mv "$f.new" "$f"
   ```
   A file that still ends in `.new` is from an export that failed. If you write the commands into the crontab line itself, put a backslash before each `%`.

   To read one day only, use `awrit audit events` with `--since` and `--until`. One call returns at most 1000 events, so get the rest with `--offset`. Such a part of the log cannot be checked.

---

## What's Next?

| If you want to... | Read this |
|-------------------|-----------|
| Look up HTTP endpoints | [API Reference](api.md) |
| See the internal architecture | [Architecture](architecture.md) |
| Find where features live in code | [Implementation Map](implementation-map.md) |

---

*Previous: [API Reference](api.md) · Next: [Architecture](architecture.md)*
