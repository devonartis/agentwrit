# AgentWrit Python SDK

> **On hold.** The Python SDK is being reworked for the broker's key-proof change. The published package, `agentwrit` v0.3.0 on PyPI, can still register agents, but the broker refuses its renew, release and delegate calls. Until the SDK is rebuilt, use the [REST API](api.md) directly. The code on this page describes 0.3.0 as it was and is kept for reference.

The SDK wraps the broker's Ed25519 challenge-response registration flow into simple calls. It pulls in `httpx` and `cryptography` automatically.

## Five lines

```python
from agentwrit import AgentWritApp, validate

# App authenticates with its client_id/client_secret (issued by the broker operator).
app = AgentWritApp(broker_url, client_id, client_secret)

# Create an ephemeral agent with only the permissions its task needs.
agent = app.create_agent("my-service", "task-1", ["read:data:customer-7291"])

# Use the token at any resource server.
httpx.get("https://api/customers/7291", headers=agent.bearer_header)

# Any service can verify the token against the broker.
validate(app.broker_url, agent.access_token)

# Done — the token dies at the broker.
agent.release()
```

## API surface

**`AgentWritApp(broker_url, client_id, client_secret)`** — the developer's entry point. One app, many agents.

- `create_agent(orch_id, task_id, requested_scope, *, private_key=None, max_ttl=300, label=None)` → `Agent`. `max_ttl` must be at most the app's `token_ttl`: for an app set below 300 seconds, pass a smaller value or the broker answers 400

**`Agent`** — an ephemeral, per-task principal. Its authority can only narrow from the app's ceiling.

- `bearer_header` → `{"Authorization": "Bearer …"}` for resource-server calls
- `access_token` → the raw JWT
- `renew()` — a fresh token within the agent's session; the old one is immediately revoked. Refused at the session end (the broker answers 403 "session limit reached; register again", by default 1 hour after the agent was created): create the agent again with `create_agent(...)`, which uses a new launch token and starts a new session
- `release()` — revoke the token at the broker
- `delegate(...)` — derive a further-attenuated token for a sub-task

> **Key proof needed, not yet in v0.3.0.** The broker now binds each agent token to the agent's key (`cnf.jkt`). `renew()`, `release()` and `delegate()` must send a proof signed with that key (`DPoP` header, see [API: Key proof](api.md#key-proof-dpop-header)); v0.3.0 does not, so these three calls are refused with 401 `invalid_key_proof` until the SDK is updated. Registration still works, but the broker now refuses the agent token sent with `bearer_header` (agent tokens use the `DPoP` scheme) and `validate` without the agent's proof. Until then, build the proof yourself with the agent's private key (pass your own `private_key=` to `create_agent` so you keep it) and call the routes directly.

**Module helpers**

- `validate(broker_url, token)` → `ValidateResult` — any service can verify a token
- `scope_is_subset(requested, allowed)` → `bool` — check attenuation before asking

## Current status

- **v0.3.0** — 15 acceptance tests passing against a live broker
- Full agent lifecycle: register, renew, delegate, release (renew, delegate and release need the key-proof update above against a broker with key binding)
- Structured RFC 7807 error exceptions (`AuthorizationError`, `TransportError`, …)
- **Synchronous** — on FastAPI/Starlette/Sanic, wrap calls in `asyncio.to_thread(...)`

## Without the SDK

You can use the broker's HTTP API directly from any language. See the [Getting Started walkthrough](getting-started-user.md) for the full curl-based registration flow, or the [API Reference](api.md) for all endpoints.
