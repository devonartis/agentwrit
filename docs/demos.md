# AgentWrit Demos

Two demo applications come with the [Python SDK](https://github.com/devonartis/agentwrit-python) (`demo/` and `demo2/`). Both run against a broker with Docker Compose. Each spawns real broker agents with narrowly scoped credentials, so you can watch scope enforcement, delegation, and TTL expiry on real traffic.

## Run them

You need Docker and an OpenAI-compatible LLM endpoint whose model supports tool calls.

```bash
git clone https://github.com/devonartis/agentwrit-python.git
cd agentwrit-python

export AGENTWRIT_ADMIN_SECRET="$(openssl rand -hex 32)"
export LLM_BASE_URL="http://host.docker.internal:8000/v1"   # your endpoint, as reached from a container
export LLM_MODEL="your-model"

docker compose up -d broker medassist          # MedAssist → http://localhost:5000
docker compose up -d broker support-tickets    # Support Tickets → http://localhost:5001
```

Set `LLM_API_KEY` only if your endpoint checks one. If port 5000 is taken (on macOS, AirPlay Receiver uses it), set `AGENTWRIT_DEMO_PORT`.

The demos are for your own machine: they have no login, and Docker Compose publishes them on `127.0.0.1` only. Scenarios and code maps are in [`demo/README.md`](https://github.com/devonartis/agentwrit-python/blob/main/demo/README.md) and [`demo2/README.md`](https://github.com/devonartis/agentwrit-python/blob/main/demo2/README.md).

## MedAssist AI

A FastAPI clinical assistant. You ask a plain-language question about a patient; an LLM picks tools (records, labs, billing, prescriptions); the app spawns broker agents on demand, each scoped to *one patient and one category*.

| What you'll see | What it proves |
|---|---|
| Agents spawn on demand per LLM tool call | Dynamic agent creation |
| Each agent scoped to one patient ID + category | Per-resource scope isolation |
| LLM asks for the wrong patient's data | Scope enforcement catches cross-boundary access |
| Clinical agent delegates to prescription agent | Delegation with scope attenuation |
| Tokens renew and release at end of encounter | Full lifecycle management |
| Dedicated audit tab | Hash-chained broker events |

## Support Ticket Zero-Trust

Flask, server-sent events and plain JavaScript. Three LLM-driven agents (triage → knowledge → response) process customer tickets with broker-issued scoped credentials, streaming execution via SSE.

| What you'll see | What it proves |
|---|---|
| Anonymous tickets halt at triage | Identity gates the pipeline |
| `delete_account` / `send_external_email` in the LLM's tool list but not the agent's scope | Dangerous tools never execute — scope, not prompt, is the boundary |
| One scenario skips `release()` | A 5-second TTL dies on its own |

## Build your first agent without the demos

You can also run the broker and issue your first agent token directly. Follow the [Quick Start](../README.md#quick-start) or the [Getting Started walkthrough](getting-started-user.md) for the full curl-based registration flow.
