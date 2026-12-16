# P0-7: A Handed-On Token Never Outlives Its Source — Acceptance Stories

Kept private while the fix was open (owner rule, 16 Dec 2026); published with the fix for regression.
**Branch:** `fix/p0-7-delegated-token-lifetime` · **Tracker:** `PATCH-14` · **Private issue:** agentwrit-dev#13 (SEC-DELEG-2)
**Written by:** the implementer, from the approved Gherkin (`.plans/specs/P0/P0-7-agent-gives-itself-24-hours/acceptance.feature`, AC-01 to AC-10) and decisions D1 A, D2 A, D3 A, before any code. Fixes need no story approval (owner rule, 16 Dec 2026). No scenario's requirement was changed.

## The change in plain words

An agent can hand part of its access to another agent ("delegate"). Today it can ask for any lifetime up to 24 hours, nothing compares that with how long its own token has left, and it can even hand access to itself: on 11 Nov a 60-second agent gave itself a token lasting a day. A handed-on token can also be renewed, which starts its clock again.

After the fix:
1. **A handed-on token never ends later than the token that made it**, at any depth. A longer request (or the 60-second default) is shortened, and `expires_in` in the answer says the real lifetime (D1).
2. **An agent cannot hand access to itself or back to anyone already in its chain**: 403 `forbidden`, "an agent cannot delegate to itself or back along its chain", recorded in the audit log against the agent (D2).
3. **A handed-on token cannot be renewed**: 403 `forbidden`, "delegated tokens cannot be renewed"; the token is not cancelled and works until its own end. For longer work, the giver delegates again (D3).

**Not covered here:** who may delegate (P0-6, done); cancelling the first agent's own token with its chain (P3-9); agent-signed delegation records (P5-1).

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; `./bin/broker`, `./bin/awrit`, `./bin/edsign` built from this branch; `curl`, `jq` 1.6+, `openssl` | Compiled binaries only | P07-PC1 | NOT VERIFIED |
| Docker and Docker Compose; image from this branch | Container mode (first) | P07-PC2 | NOT VERIFIED |
| `./bin/broker` on the host | Bare-binary mode (second) | P07-PC3 | NOT VERIFIED |
| Python 3.10+ and the published `agentwrit` package | The outside consumer in P07-S10 | P07-PC4 | NOT VERIFIED |
| `awrit` reaches the broker; an app limited to `read:data:*` | Gherkin background | P07-PC5 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told.

## How to run, for every story

From the repo root: `source tests/p0-7-delegated-token-lifetime/env.sh`. Helpers print every credential as `<redacted>`:
- `p7_mode container|vps`, `p7_vps_start`.
- `p7_agent APP NAME MAX_TTL`: the app creates agent NAME the production way; its own token lives about MAX_TTL seconds.
- `p7_delegate FROM TO NEW SCOPE_JSON [TTL]`: ask the delegation route (no TTL = leave the field out).
- `p7_life NAME` (owner, lifetime, end time, seconds left, chain length), `p7_ends_by A B` (does B end no later than A?), `p7_valid NAME`, `p7_renew NAME`, `p7_count_text FILE NAME`.

Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first, output straight into `evidence/story-<ID>-<slug>.md` in this folder, verdict only after reading the output. Container first, bare binary second, both in the same file. **Never pipe a helper that saves a file into `head`** (the P0-6 lesson). **Secret scrub before the evidence goes public.**

**Order per mode:** PC1 and PC4 (once), PC2 or PC3, PC5, then S1 to S10. Fresh state: container `docker compose down -v`, `./scripts/stack_up.sh`, `p7_mode container`; bare binary `docker compose down`, `p7_mode vps`, `rm -f "$P7_VPS_DB" "$P7_VPS_KEY"`, `p7_vps_start`.

---

## Preconditions

### P07-PC1: Compiled binaries and host tools [PRECONDITION]
**Persona:** Developer · **Mode:** both (once)
- **Steps:** `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `git rev-parse --short HEAD`; `curl --version`; `jq --version`; `openssl version`.
- **Expected:** everything builds; versions printed; commit recorded.

### P07-PC2: Container mode broker up, fresh state [PRECONDITION]
**Persona:** Developer · **Mode:** Container
- **Steps:** `docker compose down -v`; `./scripts/stack_up.sh`; `p7_mode container`; `p7_wait_health`.
- **Expected:** `broker healthy (HTTP 200)`.

### P07-PC3: Bare-binary mode broker up, fresh state [PRECONDITION]
**Persona:** Developer · **Mode:** Bare binary
- **Steps:** `docker compose down`; `p7_mode vps`; `rm -f "$P7_VPS_DB" "$P7_VPS_KEY"`; `p7_vps_start`.
- **Expected:** `broker healthy (HTTP 200)`.

### P07-PC4: The published Python package installs [PRECONDITION]
**Persona:** Developer · **Mode:** both (once)
- **Steps:** `python3 --version`; `python3 -m venv "$P7_WORK/venv"`; `"$P7_WORK/venv/bin/pip" install -q agentwrit`; `"$P7_WORK/venv/bin/pip" show agentwrit > "$P7_WORK/pipshow.txt"`; `cat "$P7_WORK/pipshow.txt"`.
- **Expected:** Python 3.10+; installs; version recorded.

### P07-PC5: The operator registers the app [PRECONDITION]
**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** Background
- **Steps:** `./bin/awrit app list`; `./bin/awrit --json app register --name p07-app --scopes "read:data:*" > "$P7_WORK/apps/p07.json"`; `jq 'del(.client_secret)' "$P7_WORK/apps/p07.json"`.
- **Expected:** app registered with limit `read:data:*`, no secret shown.

---

## Acceptance stories

### P07-S1: A request for 24 hours is cut to the time the giver has left [ACCEPTANCE]
**Persona:** Security Reviewer (curl) · **Mode:** both · **Gherkin:** AC-01 · **Decision:** D1
- **Who / What:** The reviewer, playing an agent trying to outlive itself. Agent `a1` has a 60-second token. It hands access to agent `b1` and asks for 86400 seconds (a day).
- **Why:** If a 60-second agent can hand out a day-long token, "tokens expire in minutes" is false: whoever holds the handed-on copy keeps access long after the original is gone.
- **Steps:** `p7_agent p07 a1 60`; `p7_agent p07 b1 300`; `p7_life a1`; `p7_delegate a1 b1 d1 '["read:data:*"]' 86400`; `p7_life d1`; `p7_ends_by a1 d1`.
- **Expected:** `a1` lives 60 s. Delegation `HTTP 200` with `expires_in` of 60 or less (not 86400). `d1 ends no later than a1: yes`.

### P07-S2: A shorter lifetime is given as asked [ACCEPTANCE]
**Persona:** Developer (curl) · **Mode:** both · **Gherkin:** AC-02
- **Who / What:** A developer whose agent hands a 30-second piece of work to a helper. Agent `a2` has 300 seconds; it delegates to `b1` and asks for 30.
- **Why:** The fix must not shorten requests that are already inside the giver's time.
- **Steps:** `p7_agent p07 a2 300`; `p7_delegate a2 b1 d2 '["read:data:*"]' 30`; `p7_life d2`.
- **Expected:** `HTTP 200`, `expires_in` 30; `d2` lifetime 30 s.

### P07-S3: The default lifetime is also cut to what is left [ACCEPTANCE]
**Persona:** Developer (curl) · **Mode:** both · **Gherkin:** AC-03
- **Who / What:** Agent `a3` has a 60-second token and waits until about 20 seconds are left, then delegates to `b1` without asking for a lifetime (the default is 60 seconds).
- **Why:** The default would otherwise give the helper 40 seconds more than the giver has.
- **Steps:** `p7_agent p07 a3 60`; `sleep 40`; `p7_life a3`; `p7_delegate a3 b1 d3 '["read:data:*"]'`; `p7_life d3`; `p7_ends_by a3 d3`.
- **Expected:** `a3` has about 20 s left; delegation `HTTP 200` with `expires_in` about 20 (not 60); `d3 ends no later than a3: yes`.

### P07-S4: A chain of three ends with the first token [ACCEPTANCE]
**Persona:** Security Reviewer (curl) · **Mode:** both · **Gherkin:** AC-04
- **Who / What:** `a4` (60 s) hands access to `b4`; `b4`, using that handed-on token, hands it to `c4` and asks for a day.
- **Why:** If the limit held only one step deep, a second hop would restore the day-long token.
- **Steps:** `p7_agent p07 a4 60`; `p7_agent p07 b4 300`; `p7_agent p07 c4 300`; `p7_delegate a4 b4 d4 '["read:data:*"]' 86400`; `p7_delegate d4 c4 d4c '["read:data:*"]' 86400`; `p7_life d4c`; `p7_ends_by a4 d4c`.
- **Expected:** both delegations `HTTP 200`; `d4c` chain length 2; `d4c ends no later than a4: yes`.

### P07-S5: An agent cannot delegate to itself [ACCEPTANCE]
**Persona:** Security Reviewer (curl) · **Mode:** both · **Gherkin:** AC-05 · **Decision:** D2
- **Who / What:** Agent `a5` hands access to itself.
- **Why:** A copy of its own access is a spare key: cancelling the agent's token would leave the copy alive.
- **Steps:** `p7_agent p07 a5 60`; `p7_delegate a5 a5 d5 '["read:data:*"]' 30`.
- **Expected:** `HTTP 403`, type `forbidden`, detail "an agent cannot delegate to itself or back along its chain"; `token in the answer: no`.

### P07-S6: Access cannot be passed in a circle [ACCEPTANCE]
**Persona:** Security Reviewer (curl) · **Mode:** both · **Gherkin:** AC-06 · **Decision:** D2
- **Who / What:** `a6` hands access to `b6`; `b6`, with that handed-on token, tries to hand it back to `a6`.
- **Why:** A → B → A makes the same spare copy as delegating to oneself.
- **Steps:** `p7_agent p07 a6 300`; `p7_agent p07 b6 300`; `p7_delegate a6 b6 d6 '["read:data:*"]' 60`; `p7_delegate d6 a6 d6back '["read:data:*"]' 30`.
- **Expected:** first `HTTP 200`; second `HTTP 403` with the same detail as S5; no token.

### P07-S7: A delegated token cannot be renewed [ACCEPTANCE]
**Persona:** Security Reviewer (curl) · **Mode:** both · **Gherkin:** AC-07 · **Decision:** D3
- **Who / What:** `a7` hands access to `b7`; the holder of the handed-on token asks to renew it.
- **Why:** Renewal starts the clock again; a handed-on token that could be renewed would outlive its source after all.
- **Steps:** `p7_agent p07 a7 300`; `p7_agent p07 b7 300`; `p7_delegate a7 b7 d7 '["read:data:*"]' 60`; `p7_renew d7`; `p7_valid d7`.
- **Expected:** renewal `HTTP 403`, type `forbidden`, detail "delegated tokens cannot be renewed"; `new token in the answer: no`; `d7: valid=true` (not cancelled).

### P07-S8: Long work continues by delegating again [ACCEPTANCE]
**Persona:** Developer (curl) · **Mode:** both · **Gherkin:** AC-08
- **Who / What:** `a8` hands `b8` a 20-second token. It expires. `a8` renews its own (not handed-on) token and hands `b8` a new one.
- **Why:** The fix must leave long work possible: the giver delegates again rather than the helper renewing.
- **Steps:** `p7_agent p07 a8 300`; `p7_agent p07 b8 300`; `p7_delegate a8 b8 d8 '["read:data:*"]' 20`; `sleep 22`; `p7_valid d8`; `p7_renew a8`; `p7_life a8.new`; `p7_delegate a8.new b8 d8b '["read:data:*"]' 60`; `p7_valid d8b`.
- **Expected:** `d8: valid=false` (expired); `a8` renewal `HTTP 200`; new delegation `HTTP 200`; `d8b: valid=true`.

### P07-S9: A refused self-delegation is in the audit log [ACCEPTANCE]
**Persona:** Operator · **Tool:** `awrit` · **Mode:** both · **Gherkin:** AC-09
- **Who / What:** After S5, the operator reads refused permission events.
- **Why:** An agent trying to copy or stretch its own access is worth knowing about; if it is not recorded against the agent, the operator never learns.
- **Steps:** `./bin/awrit audit events --event-type scope_violation --outcome denied > "$P7_WORK/audit9.txt"`; `cat "$P7_WORK/audit9.txt"`; `./bin/awrit --json audit events --event-type scope_violation --outcome denied > "$P7_WORK/audit9.json"`; `jq -c --arg a "$(p7_agent_id a5)" '.events[] | select(.agent_id == $a) | {id, agent_id, outcome, detail}' "$P7_WORK/audit9.json"`; `p7_count_text "$P7_WORK/audit9.txt" a5`.
- **Expected:** a `scope_violation` row, outcome `denied`, for `a5`'s agent id, saying it cannot delegate to itself or back along its chain; `0` lines hold the token.

### P07-S10: A service refuses a delegated token once the source has expired [ACCEPTANCE]
**Persona:** Developer (Python); the outside service is a real consumer · **Tool:** published `agentwrit` package · **Mode:** both · **Gherkin:** AC-10 · **Needs:** PC4
- **Who / What:** A Python agent made with the SDK has a 60-second token. It delegates to a second SDK agent and asks for 86400 seconds. A separate Python service checks the handed-on token with the SDK immediately and again after 65 seconds.
- **Why:** This is the proof from outside the broker: a customer's service must see handed-on access end when its source does, not a day later.
- **Steps:**
  1. Write `$P7_WORK/sdk_agent.py`: `AgentWritApp(BROKER_URL, client_id, client_secret)` from `$P7_WORK/apps/p07.json`; first agent `create_agent(orch_id="p07-orch", task_id="p07-s10a", requested_scope=["read:data:*"], max_ttl=60)`, second with task `p07-s10b`; `first.delegate(second.agent_id, ["read:data:*"], ttl=86400)`; save the delegated token to `$P7_WORK/tokens/s10.token`; print the delegated token's `expires_in` and `delegated: yes` (never a token).
  2. Write `$P7_WORK/sdk_service.py`: `agentwrit.validate(BROKER_URL, token)` on the file named by `P7_TOKEN_FILE`; print `service decision: valid = <bool>`.
  3. `"$P7_WORK/venv/bin/python" "$P7_WORK/sdk_agent.py"`; the service now; `sleep 65`; the service again.
- **Expected:** `expires_in` 60 or less; `delegated: yes`; the service says `valid = True` at first and `valid = False` after 65 seconds.

---

## Coverage

| Gherkin | Story |
|---|---|
| Background | PC2, PC3, PC5 (agents created per story) |
| AC-01 24 h cut to giver's time; answer states it | S1 |
| AC-02 shorter lifetime as asked | S2 |
| AC-03 default also cut | S3 |
| AC-04 chain of three ends with the first | S4 |
| AC-05 not to itself | S5 |
| AC-06 not in a circle | S6 |
| AC-07 delegated token not renewed; still valid | S7 |
| AC-08 long work: delegate again | S8 |
| AC-09 refusal in the audit log | S9 |
| AC-10 outside service refuses after the source expired | S10 |

Regression after the fix (not P0-7 stories): core contract, sec-l2b, P0-4 S1/S8, P0-6 S1/S9, a chain-level cancel reaching a shortened delegated token.

## Not confirmed before the run

1. **Agent token lifetimes.** The launch token's `max_ttl` sets the agent token's lifetime (P0-6 used 900 and got 900); this assumes 60 and 300 behave the same. `p7_life` prints the real value.
2. **S3 timing:** "about 20 seconds left" depends on the wait; the check is `d3 ends no later than a3`, not an exact number.
3. **The SDK's `create_agent(max_ttl=...)` and `delegate(..., ttl=...)`** exist in agentwrit 0.3.0 (checked 16 Dec); the stories record what they actually return.
