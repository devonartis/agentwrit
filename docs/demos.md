# AgentWrit Demos

> **On hold.** The two demo apps were built on the [Python SDK](python-sdk.md). They are on hold until the SDK is reworked for the broker's key-proof change, so their run steps are removed from this page. Once they are back, each one spawns real broker agents with per-task scoped credentials, so you can watch scope enforcement, delegation, and TTL expiry on real traffic.

## MedAssist AI

A FastAPI clinical assistant. You ask a plain-language question about a patient; a local LLM picks tools (records, labs, billing, prescriptions); the app spawns broker agents on demand, each scoped to *one patient and one category*.

| What you'll see | What it proves |
|---|---|
| Agents spawn on demand per LLM tool call | Dynamic agent creation |
| Each agent scoped to one patient ID + category | Per-resource scope isolation |
| LLM asks for the wrong patient's data | Scope enforcement catches cross-boundary access |
| Clinical agent delegates to prescription agent | Delegation with scope attenuation |
| Tokens renew and release at end of encounter | Full lifecycle management |
| Dedicated audit tab | Hash-chained broker events |

## Support Ticket Zero-Trust

Flask + HTMX + SSE. Three LLM-driven agents (triage → knowledge → response) process customer tickets with broker-issued scoped credentials, streaming execution via SSE.

| What you'll see | What it proves |
|---|---|
| Anonymous tickets halt at triage | Identity gates the pipeline |
| `delete_account` / `send_external_email` in the LLM's tool list but not the agent's scope | Dangerous tools never execute — scope, not prompt, is the boundary |
| One scenario skips `release()` | A 5-second TTL dies on its own |

## Build your first agent without the demos

You can also run the broker and issue your first agent token directly. Follow the [Quick Start](../README.md#quick-start) or the [Getting Started walkthrough](getting-started-user.md) for the full curl-based registration flow.
