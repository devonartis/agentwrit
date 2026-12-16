# P0-3 — Every Agent Session Has a Hard End: Live Test Evidence

## Re-run on 87d2735 (current)

**Date:** 2026-12-16, 14:20–14:45 UTC
**Commit under test:** `87d2735` (recorded in P03-PC1 and PC2; no uncommitted changes under `cmd`, `internal`, `go.mod`, `go.sum`; three `docs/` files were edited but not committed during the run, not by the tester)
**Previous version for P03-S13:** `22fcc67`
**Status: COMPLETE. Every story passed in both modes.**
**Order run:** PC1; bare binary PC2, S1–S8; container PC2, S1–S13; bare binary (new work folder) PC2, S9–S13. Container mode was brought forward on the owner's instruction.
**Run by:** a separate live-test agent (Claude Code, Sonnet 5.5).
**Final commit:** `202417e` differs from `87d2735` only in three `docs/` files and one code comment. It was rebuilt and checked again in a container (see `regression.md`).

| Story | Description | Container | Bare binary (VPS) |
|-------|-------------|-----------|-------------------|
| P03-PC1 | Programs and tools are ready | PASS (once, both modes) | PASS (once, both modes) |
| P03-PC2 | Broker up with a 120-second session limit, app registered | PASS | PASS (both work folders) |
| P03-S1 | An agent that keeps renewing is stopped at the limit | PASS | PASS |
| P03-S2 | The last renewal is shortened | PASS | PASS |
| P03-S3 | A renewal that can add no time is refused | PASS | PASS |
| P03-S4 | A long first token is shortened | PASS | PASS |
| P03-S5 | Session id stable through renewals, differs between registrations | PASS | PASS |
| P03-S6 | A refused renewal is recorded (extra: detail carries a2's sid) | PASS | PASS |
| P03-S7 | A new launch token starts a new session | PASS | PASS |
| P03-S8 | A Python service refuses a Python agent after its session end | PASS | PASS |
| P03-S9 | A restart does not reset the session | PASS | PASS |
| P03-S10 | Raising the limit does not extend existing sessions | PASS | PASS |
| P03-S11 | The default limit applies when nothing is set | PASS | PASS |
| P03-S12 | A bad limit stops the broker (extra: 2592001 and 9223372036854775807 refused, 2592000 starts) | PASS | PASS |
| P03-S13 | A pre-upgrade token cannot be renewed and works until it ends | PASS | PASS |

**Deviations (what is checked unchanged):**

- No `docker compose down -v` (owner rule); project `p03test` had no container or volume before the run.
- P03-S13 step 1 used `git archive 22fcc67` instead of the `git worktree add` in `p03_build_prev`; the bare-binary section reuses the binary built in the container section.
- Each story's commands ran through a small script that records output and exit status and replaces local paths; redacted tokens come from `env.sh`.
- Image build, compose, broker start/stop and the Python runs were run outside the command sandbox.
- P03-S8 again has the supplemental `max_ttl=60` run: the published SDK asks for 300 s by default, so under a 120 s session its first `renew()` is already refused.
- Volume `p03test_broker-data` and the two test images are left in place.

## Previous run on 49e90c2

Kept as history. The stories it did not run, and all others, were run in both modes on `87d2735` above.

**Date:** 2026-12-16 (Container 13:46–14:00 UTC, VPS 14:00–14:10 UTC)
**Branch:** `fix/p0-3-session-end`
**Commit under test:** `49e90c2` (recorded in P03-PC1; no uncommitted changes under `cmd`, `internal`, `go.mod`, `go.sum`)
**Previous version for P03-S13:** `22fcc67` (develop, the merge-base; recorded in P03-S13 step 1)
**Stack:** broker only. Container mode first (image built from this checkout by `scripts/stack_up.sh`, compose project `p03test`, host port 18080, new volume), then VPS mode (`./bin/broker` on 127.0.0.1:18080, new work folder and database). `AA_MAX_SESSION_TTL=120` unless the story says otherwise.
**Python SDK version:** `agentwrit` 0.3.0 from the public package index (recorded in P03-PC1)
**Run by:** a separate live-test agent (Claude Code, Opus 5.5); one story at a time; output straight into each file, verdict written after reading it.
**Status: PARTIAL.** The owner closed the session during VPS mode. Container mode is complete; VPS mode ran PC2 and S1–S8; VPS S9–S13 were not run.

## Story Results

| Story | Description | Spec | Persona | Tool | Container | VPS |
|-------|-------------|------|---------|------|-----------|-----|
| P03-PC1 | Programs and tools are ready | — | Developer | go build, shell, uv | PASS (once, both modes) | PASS (once, both modes) |
| P03-PC2 | Broker up with a 120-second session limit, app registered | PC-01 | Operator / Developer | awrit, curl | PASS | PASS |
| P03-S1 | An agent that keeps renewing is stopped at the limit | AC-01 | Developer | curl | PASS | PASS |
| P03-S2 | The last renewal is shortened, not extended past the end | AC-02 | Developer | curl | PASS | PASS |
| P03-S3 | A renewal that can add no time is refused and leaves the token alone | AC-03 | Developer | curl | PASS | PASS |
| P03-S4 | A first token longer than the session is shortened | AC-04 | App / Developer | curl | PASS | PASS |
| P03-S5 | Same session id through renewals, different between registrations | AC-07 | Security Reviewer | curl | PASS | PASS |
| P03-S6 | A refused renewal is recorded against the agent | AC-10 | Operator | awrit | PASS | PASS |
| P03-S7 | A new launch token starts a new session | AC-11 | App / Developer | curl | PASS | PASS |
| P03-S8 | A Python service refuses a Python agent after its session end | AC-12 | Developer (outside software) | Python via uv | PASS | PASS |
| P03-S9 | A broker restart does not reset the session | AC-05 | Security Reviewer / Operator | curl | PASS | not run |
| P03-S10 | Raising the limit does not extend existing sessions | AC-06 | Security Reviewer / Operator | curl | PASS | not run |
| P03-S11 | The default limit applies when nothing is set | AC-08 | Operator / Developer | curl | PASS | not run |
| P03-S12 | A bad session limit stops the broker | AC-09 | Operator | shell | PASS | not run |
| P03-S13 | A pre-upgrade token cannot be renewed and still works until it ends | spec §5 (plan D-F) | Developer / Operator | curl, awrit | PASS | not run |

Cleanup and Docker before/after snapshots are kept with the run records, not published.

## Deviations from the story text (recorded, what is checked unchanged)

- **Container start, "start clean with `docker compose down -v`":** not run. Project `p03test` did not exist before the run (see the "before" snapshot), so there was nothing to clean, and the owner's rule forbids `down -v` on anything the run did not start.
- **Image build ran outside the command sandbox.** The first `stack_up.sh` attempt inside the sandbox failed (Docker's builder could not write its activity file under the user's Docker folder); it was re-run outside the sandbox, which is the run recorded in P03-PC2. Likewise the VPS broker and the P03-S13 build ran outside the sandbox (a sandboxed command cannot leave a server running).
- **P03-S13 step 1:** `p03_build_prev` (which uses `git worktree add`) was replaced by an equivalent script that exports commit 22fcc67 with `git archive` into the tester's scratch folder and builds the same two outputs (`./bin/broker-prev`, image `agentwrit-broker:p03prev`). Reason: the coordinator's brief forbids touching this checkout's worktrees.
- **P03-S8 steps 1-2:** the two Python programs were written by the tester from the story text word for word, copied into the work folder and shown with `cat` in the evidence, instead of being typed as heredoc commands. No change to the programs.
- **Tester extras (added, nothing removed):** `jq` views of full audit details (P03-S6, P03-S13), container image and env checks (P03-PC2, S9, S10, S11, S13), and a **supplemental P03-S8 run with `max_ttl=60`** — see Open Issues.

## Open Issues

- **VPS S9–S13 not run** (session closed by the owner). They need a fresh VPS run: `p03_mode vps`, `p03_broker new 120`, then S9–S13 in order.
- **Published SDK behaviour (answers the question left open while planning):** `agentwrit` 0.3.0 `create_agent` asks for `max_ttl=300` by default, so under a 120 s session the very first token already ends at the session end and the first `renew()` is refused; the story's "renewals succeed until one ends at reg+120 s" was therefore only exercised by the supplemental `max_ttl=60` run (3 renewals, then refusal). On the 403 the package raises `AuthorizationError` with message `Forbidden: session limit reached; register again`; it does not retry or re-register. Not a product failure; worth a line in the SDK docs (catch `AuthorizationError`, ask the app for a new launch token).
- **Not listed against the agent:** the HTTP 401 for a renewal attempted after the token ended (P03-S3 step 5) produces no `token_renewal_failed` entry carrying a2's agent id. The story allows this ("may also be listed"); noted for the owner.
- Images `p03test-broker:latest` and `agentwrit-broker:p03prev` and `./bin/broker-prev` were left in place (see the cleanup record).
