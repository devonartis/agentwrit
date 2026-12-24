# NEW-APP-N1 — An Agent's Token Never Outlasts Its App's Limit: Live Test Evidence

**Date:** 2026-12-16
**Branch:** `fix/app-n1-agent-ttl-under-app`
**Commit under test:** `974f79c` (built in AN1-PC1; no tracked file modified)
**Stack:** broker only. Container mode first (image built from this checkout by `scripts/stack_up.sh`, own compose project `an1test`, host port 18080, new volume), then VPS mode (`./bin/broker` on 127.0.0.1:18080, new empty database). `AA_MAX_SESSION_TTL` not set in either mode (the shipped one-hour default; AN1-S7 relies on it).
**Python SDK version:** `agentwrit` 0.3.0 from the public package index (recorded in AN1-PC1)
**Run by:** a separate live-test agent, one story at a time; output piped straight into each file, verdict written after reading it.

## Story Results

| Story | Description | Persona | Tool | Container | VPS |
|-------|-------------|---------|------|-----------|-----|
| AN1-PC1 | Programs and tools are ready | Developer | go build, shell, uv | PASS | PASS |
| AN1-PC2 | Broker up on a fresh state, three apps registered | Operator / Developer | awrit, curl | PASS | PASS |
| AN1-S1 | An app limited to 60-second tokens cannot get a day-long agent token | App | curl | PASS | PASS |
| AN1-S2 | Invitations within the app's limit still work, and the agent gets exactly that | App | curl | PASS | PASS |
| AN1-S3 | When the app does not say, the agent's token is cut to the app's limit | App | curl | PASS | PASS |
| AN1-S4 | A zero or negative agent-token lifetime is refused | App | curl | PASS | PASS |
| AN1-S5 | When the operator lowers an app's limit, it applies to the next invitation at once | Operator / App | awrit, curl | PASS | PASS |
| AN1-S6 | The published Python SDK, and a separate service that checks its tokens | Developer (outside software) | Python via uv | PASS | PASS |
| AN1-S7 | A long app limit still stops at the session end | App | curl | PASS | PASS |
| AN1-S8 | The operator can see every refused invitation, and the limit each one hit | Operator | awrit | PASS | PASS |

## Deviations from the story text (recorded, what is checked unchanged)

- AN1-S5, container mode: the last step (sign in again) first answered HTTP 429. The broker limits sign-ins per app (3 quick ones, then one every 6 seconds; existing behaviour, not this fix) and the stories ran at machine speed. The same step repeated after 61 seconds answered 200, `expires_in=120`. Both outputs are in the file.
- AN1-S5, VPS mode: a 61-second pause was added before the story for the same reason; it then ran as written.
- AN1-PC2: health was polled until ready before the health step; in container mode `docker compose ps` and the empty `AA_MAX_SESSION_TTL` were also recorded.
- AN1-S8: extra read-only checks added (entry count, outcome and app per entry, scan for token or secret text, full detail of accepted entries). The tool's field names match the story (`.events[].detail`).

## Open Issues

- Known before the run, by design (see `user-stories.md` and plan D-D, D-E, D-G): agents already running when an app's `token_ttl` is lowered keep their token length until the session end (true at the time of this run; since changed, see `tests/lowered-app-limit/`); a stored `token_ttl` of 0 or less is proven by a unit test only; how long an agent may keep renewing is the session end, not the app's `token_ttl`.
- AN1-S6 (a) is expected to show the published SDK 0.3.0 refused for an app whose `token_ttl` is below 300, because the SDK always sends `max_ttl` 300. That is the owner's chosen behaviour, recorded as a breaking change in `CHANGELOG.md`; an SDK follow-up is the owner's call (plan, "Outside this repo").
