# P3-2 — An Invitation Lasts at Most 30 Seconds and Works Once: Live Test Evidence

**Date:** 16 Dec 2026
**Branch:** `fix/p3-2-launch-token-limits`
**Commit under test:** `24d7607` (recorded in P32-PC1)
**Stack:** broker only. Container mode first (image built from this checkout by `scripts/stack_up.sh`, own compose project `p32test`, host port 18080, new volume), then VPS mode (`./bin/broker` on 127.0.0.1:18080, new empty database).
**Python SDK version:** `agentwrit` 0.3.0 from the public package index (recorded in P32-PC1)
**Run by:** a separate live-test agent (Claude Code, Opus 5.5), one story at a time; output piped straight into each file, verdict written after reading it.

## Story Results

| Story | Description | Persona | Tool | Container | VPS |
|-------|-------------|---------|------|-----------|-----|
| P32-PC1 | Programs and tools are ready | Developer | go build, shell, uv | PASS (done once) | PASS (done once) |
| P32-PC2 | Broker up on a fresh state, app registered | Operator / Developer | awrit, curl | PASS | PASS |
| P32-S1 | A year-long invitation is refused | App | curl | PASS | PASS |
| P32-S2 | Any lifetime outside 1 to 30 seconds is refused | App | curl | PASS | PASS |
| P32-S3 | A reusable invitation is refused | App | curl | PASS | PASS |
| P32-S4 | A normal invitation still works, and only once | App | curl | PASS | PASS |
| P32-S5 | An invitation not used in time stops working | App | curl | PASS | PASS |
| P32-S6 | Python SDK still works; a plain Python app is refused the old way | App (outside software) | Python via uv, awrit | PASS | PASS |
| P32-S7 | The operator can see every refused invitation | Operator | awrit | PASS | PASS |

## Deviations from the story text (recorded, what is checked unchanged)

- **Isolation (owner rule for this run).** The stories say `docker compose down -v` and port 8080. The owner's rule is a fresh broker of our own and never touching an existing container or volume. So `BROKER_URL=http://127.0.0.1:18080`, Container mode ran as `COMPOSE_PROJECT_NAME=p32test AA_HOST_PORT=18080 ./scripts/stack_up.sh`, `down -v` ran only on `-p p32test`, and VPS mode added `AA_PORT=18080`. Docker state before and after the run is identical (P32-PC2 records the before list).
- **Sandbox.** Docker image build and the VPS broker had to run outside the command sandbox (the builder writes to `~/.docker`; a sandboxed command cannot leave a server running). Two early harness attempts failed for these reasons before any story produced a verdict; P32-PC2 and P32-S1 were re-run from scratch, as noted in P32-PC2.
- **P32-S7** also shows the story's query with `awrit --json` piped to `jq` and a count, because the table cuts the detail column short; the story's own command is shown first.

## Open Issues

- None from this run. The earlier open question (what the published SDK sends) is answered: `agentwrit` 0.3.0 sends `single_use: true` and `max_ttl`, and no `ttl` (installed `agentwrit/orchestrator.py`, lines 90-95), so it gets the 30-second default and works unchanged (P32-S6, both modes).
- Not tested live, by design (see `user-stories.md`): a reusable invitation stored before the upgrade (unit test only), the agent token lifetime (`max_ttl`, separate fix), and auditing of a second use of a consumed invitation (separate fix).
