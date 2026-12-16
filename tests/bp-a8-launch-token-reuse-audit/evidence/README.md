# NEW-BP-A8 — A Reused Invitation Is Written to the Audit Log: Live Test Evidence

**Date:** 16 Dec 2026
**Branch:** `fix/bp-a8-launch-token-reuse-audit`
**Commits under test:** `da065ad` (first run), then `f244dba` (second run: at most one reuse entry per invitation per 60 s, detail ends `suppressed=<n>`), then `c897d4f` (third run: adds the counter `agentwrit_launch_token_reuse_attempts_total` on `/v1/metrics`; only PC2, S1 and S7 re-run, as asked). All recorded in A8-PC1. Each story file keeps its earlier sections and adds "Run on f244dba" and, where re-run, "Run on c897d4f" sections below them.
**Stack:** broker only. For each run, Container mode first (image built from this checkout by `scripts/stack_up.sh`, own compose project `a8test`, host port 18080, new volume), then VPS mode (`./bin/broker` on 127.0.0.1:18080, new empty database). A fresh broker for every mode in every run.
**Python packages:** `agentwrit` 0.3.0 and `cryptography` 48.0.0, from the public package index (recorded in A8-PC1)
**Run by:** a separate live-test agent (Claude Code, Opus 5.5), one story at a time; output piped straight into each file, verdict written after reading it.

## Story Results

| Story | Description | Persona | Tool | da065ad Container | da065ad VPS | f244dba Container | f244dba VPS | c897d4f Container | c897d4f VPS |
|-------|-------------|---------|------|-----------|-----|-----|-----|-----|-----|
| A8-PC1 | Programs and tools are ready | Developer | go build, shell, uv | PASS (once) | PASS (once) | PASS (rebuilt once) | PASS (rebuilt once) | PASS (rebuilt once) | PASS (rebuilt once) |
| A8-PC2 | Broker up on a fresh state, app registered, no reuse entries yet | Operator / Developer | awrit, curl | PASS | PASS | PASS | PASS | PASS | PASS |
| A8-S1 | A second use of an invitation is refused and written to the log | App / Operator | curl, awrit | PASS | PASS | PASS | PASS | PASS | PASS |
| A8-S2 | A late reuse, after the invitation ran out, is still logged as reuse | App / Operator | curl, awrit | PASS | PASS | PASS | PASS | not re-run | not re-run |
| A8-S3 | Refusals that are not reuse are not logged as reuse | App / Developer / Operator | curl, openssl, awrit | PASS (step 5 re-run) | PASS | PASS | PASS | not re-run | not re-run |
| A8-S4 | Ten agents race with one invitation: one gets in, nine are refused, the reuse is logged | App and agents (outside software) / Operator | Python via uv, awrit | PASS (11 entries) | PASS (11 entries) | PASS (3 entries) | PASS (3 entries) | not re-run | not re-run |
| A8-S5 | The published Python SDK still works and raises no false alarm | App (outside software) / Operator | Python via uv, awrit | PASS | PASS | PASS | PASS | not re-run | not re-run |
| A8-S6 | The operator sees every reuse, which app it was, and no secret | Operator | awrit | PASS (11) | PASS (11) | PASS (3) | PASS (3) | not re-run | not re-run |
| A8-S7 | One copied invitation sent over and over cannot fill the log | App / Operator | curl, awrit | not in this version | not in this version | PASS | PASS | PASS (counter +51) | PASS (counter +51) |

Counts per mode were exactly as each version's stories expect. da065ad: 0, 1, 2, 2, 11, 11, 11. f244dba: 0, 1, 2, 2, 3, 3, 3, then S7 4 and 5, with the S7 entries showing `suppressed=0` then `suppressed=49`, about 61 s apart, same `first_used_at`. In every mode of both runs no invitation value appears anywhere in the audit log (grep count 0, exit 1). In every run, what callers are told is unchanged.

c897d4f (PC2, S1, S7 only): the counter reads 0 on a fresh broker, 1 after S1, and **1 before / 52 after** the S7 burst in both modes. That is exactly +51, a single line with no labels in each page, and no invitation value in either metrics page. Audit counts were 0, 1, then 2 and 3 in S7, the story's 4 and 5 adjusted for S2 to S6 not running (recorded before the run in the S7 file). S7 entries: `suppressed=0`, then `suppressed=49`, same `first_used_at`.

## Deviations from the story text (recorded, what is checked unchanged)

- **A8-S3 step 5, openssl argument order (da065ad run).** OpenSSL 4.1 refuses `openssl rand -hex 32 -out FILE` ("Extra option"). In Container mode step 6 therefore re-sent the expired, never-used invitation (refused as expired, not logged). Steps 5 to 7 were re-run with `openssl rand -hex -out FILE 32`. VPS mode used the corrected order from the start. The story text was corrected before the f244dba run, which used it as written.
- **Extra checks and views.** The reuse entries are also shown with `jq`, because the `awrit` table cuts the detail column short. S6 also shows `agent_registered` as JSON. In the f244dba run S4 and S5 first check that the Python programs are word for word the story's. In Container S4 that check first failed only because the sandbox blocks `<(...)`; it was re-run with a temporary file and matched.
- **Work folder pinned.** `A8_WORK` was a fixed folder outside the repo, because the temporary folder differs inside and outside the command sandbox. Docker and the VPS broker ran outside it.
- **Sandbox.** Go printed "writing stat cache ... operation not permitted" during builds (the sandbox refusing a write to Go's shared cache); every build exited 0.
- **c897d4f run scope.** Only PC2, S1 and S7 were re-run, as the coordinator asked. S7's audit counts were adjusted to 2 and 3 for that reason; the metric check (+51) does not depend on it. A8-PC1 also checks that the new broker contains the counter name. A `strings` warning there printed a system temporary-folder path, which was replaced with `<SYSTEM_TMP>`.
- **S6 search list.** The private list of invitation values grows across modes and runs (4, 8, 12, 17). Each search covers that mode's own values plus earlier ones that cannot be in that log, so the check is unchanged.

## Cleanup

After each run our VPS broker was stopped (process gone, port 18080 silent). Containers and volumes are identical to the before-run lists (recorded in A8-PC2; `diff` empty). Project `a8test` has no container, volume or network left. Left in place: the image `a8test-broker:latest` (12df392b7792, built from c897d4f), not removed without the owner's go. Earlier runs' images no longer appear.

## Open Issues

- None that fails a story.
- Observation (da065ad, A8-S6 VPS): the first race loser's reuse entry was written about 0.5 ms before the winner's `agent_registered` entry. In the f244dba run the S4 entry came after the winner's registration in both modes (by 1 to 3 ms). The order looks timing-dependent; `first_used_at` names the right second either way.
- In all four modes every race loser got "launch token: launch token already consumed"; none took the inside-the-broker race path. That path, and "every loser is counted" in f244dba, are covered by unit tests only, as the stories say.
- Not tested live, by design (see `user-stories.md`): which internal path each race loser took, and reuse after a broker restart (invitations are kept only in memory).
