# AgentWrit Python SDK

The Python client for the broker: [`agentwrit`](https://pypi.org/project/agentwrit/) on PyPI (MIT, Python 3.10+), source at [`devonartis/agentwrit-python`](https://github.com/devonartis/agentwrit-python). It registers agents, builds their key proofs, hands on narrower access and checks tokens.

```bash
uv add "agentwrit>=0.4.0"   # or: pip install "agentwrit>=0.4.0"
```

Use 0.4.0 or later. Version 0.3.0 cannot register an agent with the current broker. To move an application over, follow [Upgrading to 0.4](https://github.com/devonartis/agentwrit-python/blob/main/docs/upgrading-to-0.4.md).

## In a few lines

`url` is the service your agent calls. The broker operator gives you `client_id` and `client_secret`.

```python
from agentwrit import AgentWritApp, scope_is_subset, validate

url = "https://api.example.com/customers/7291"
needed = ["read:data:customer-7291"]

app = AgentWritApp(broker_url, client_id, client_secret)
agent = app.create_agent("my-service", "task-1", needed)
headers = agent.auth_headers("GET", url)   # the token, and a proof for this one request

# The service that receives the request asks the broker:
result = validate(broker_url, agent.access_token, proof=headers.get("DPoP"), method="GET", url=url)
allowed = result.valid and result.claims and scope_is_subset(needed, result.claims.scope)

agent.release()                            # the token dies at the broker
```

A valid token is not yet a permitted one: check that its scope covers the request. The SDK is synchronous, so on FastAPI or another async framework wrap its calls in `asyncio.to_thread(...)`.

## The SDK's guides

- [README](https://github.com/devonartis/agentwrit-python#readme): quick start and core ideas
- [Getting started](https://github.com/devonartis/agentwrit-python/blob/main/docs/getting-started.md)
- [Developer guide](https://github.com/devonartis/agentwrit-python/blob/main/docs/developer-guide.md): delegation, errors, async use
- [Upgrading to 0.4](https://github.com/devonartis/agentwrit-python/blob/main/docs/upgrading-to-0.4.md)
- [Demos](demos.md)

## Without the SDK

You can use the broker's HTTP API from any language. See the [Getting Started walkthrough](getting-started-user.md) for the curl-based registration flow, or the [API reference](api.md).
