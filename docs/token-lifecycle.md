# Token Lifecycle

How an AgentWrit token moves from issuance through renewal, delegation, revocation, release, and expiration.

<p align="center">
  <img src="diagrams/token-lifecycle.svg" alt="Token Lifecycle" width="100%">
</p>

## The five phases

| Phase | What happens | API |
|-------|-------------|-----|
| **Setup** | Operator registers an app with a scope ceiling. App authenticates with client credentials. | `awrit app register`, `POST /v1/app/auth` |
| **Launch Token** | A registered app creates a launch token bounded by its scope ceiling, naming the orchestrator and task (`orch_id`, `task_id`) the agent will carry. | `POST /v1/app/launch-tokens` |
| **Agent Registration** | Agent gets a challenge nonce, signs it with Ed25519, registers with the launch token. Receives a scoped JWT, bound to its key (`cnf.jkt`), and SPIFFE identity. Registration starts a session with a hard end (`session_exp`, registration + `AA_MAX_SESSION_TTL`, default 1 hour). | `GET /v1/challenge`, `POST /v1/register` |
| **Lifecycle** | Active token can be renewed until the session end (old revoked, new issued, never past `session_exp`; an agent's own token only, not a delegated one; after the end the app issues a new launch token and the agent registers again), delegated (equal or narrower scope, never longer than the delegating token has left), both within the app's limit as it is at that moment, released (voluntary teardown), or left to expire on TTL. Every use needs a key proof: a `DPoP` header signed with the agent's registered key, at the broker and at outside services (which pass it to validate), so a copied token is refused ([limits](api.md#key-proof-limits)). A delegated token is bound to the receiving agent's key. | `POST /v1/token/renew`, `POST /v1/delegate`, `POST /v1/token/release` (each with key proof) |
| **Revocation** | Operator or admin revokes at four levels: single token (JTI), all tokens for an agent, all tokens for one app's task (with the access handed to or by its agents), or a delegation chain at its root (the root's own token and every token handed down from it). Removing an app stops all its agents and what they handed on. | `POST /v1/revoke`, `DELETE /v1/admin/apps/{id}` |

## Token states

- **Active** — issued, within TTL, not revoked
- **Renewed** — new token issued, old token immediately revoked; same session, so it ends no later than `session_exp`
- **Revoked** — explicitly killed via `/v1/revoke` (4 levels)
- **Released** — agent voluntarily surrendered the token via `/v1/token/release` (with key proof)
- **Expired** — TTL elapsed, no longer valid

---

*Back to [Architecture](architecture.md) · [API Reference](api.md)*
