# P0-2: Only the Holder of the Agent's Key Can Renew, Release or Hand On Its Token — Acceptance Stories

**Branch:** `fix/p0-2-key-bound-tokens` (cut from `develop`)
**Requirements:** the owner-approved design (scenarios PC-01, PC-02, AC-01 to AC-18; decisions D1-D8 and D10) and broker-first plan (scenarios T-1 to T-4; decisions B1-B6), and the task plan that holds the technical contract (plan sections 1a-1k, task T10). These are kept in the maintainers' notes; the behaviour they require is described in `docs/api.md` and the CHANGELOG. One story per approved scenario; nothing added.
**Written by:** the implementer (Claude Code, Opus 5.5, as a subagent) on 16 Dec 2026, from those scenarios, before any code. The separate test-author is paused (owner rule, 12 Dec); a fix's stories need no approval (owner rule, 16 Dec). Whoever runs them never changes what a story requires.
**Published with the fix.** These stories, `env.sh`, the evidence and the test program were kept private while the fix was open (security rule, 16 Dec) and were published here when it merged, for regression and as the demo. Paths below name this folder.

## The change in plain words

When an AI agent joins AgentWrit it makes a private key, proves it holds it, and gets a token that lasts minutes. Until now the broker never asked about the key again. Anyone with a copy of the token (from a log, a chat, a screen) could renew it, cancel it ("release"), or hand its permissions to another agent ("delegate"); renewing or cancelling also locked the real agent out. After this fix the token carries a fingerprint of the agent's key, and on those three actions the broker also asks for a small note signed with that key and made fresh for that one request (a "proof"). A copy of the token without the key is refused with HTTP 401 and the error code `invalid_key_proof`, and the real agent's token keeps working. Each refusal is recorded in the audit trail as `key_proof_failed`.

**What this fix does not change** (so no story over-claims): a copied token still works at an outside service until it expires (that is P2-1); registration and token checking (validate) are unchanged; operator and app tokens are unchanged; someone who has taken over the agent's own process has the key too.

## Who plays whom — a written exception for this fix (B4)

| Persona | Tool | Plays |
|---|---|---|
| Operator | `./bin/awrit` only | Registers the app, reads the audit trail, starts and stops the broker |
| App, agents, thief, outside service | the Python test program (`p02 …`, see below) | The owner approved (B4, 16 Dec) that the test program plays the app, its agents and the thief, as an exception to "App and Developer use curl" for this fix only: curl cannot sign the proof. It also counts as the real consumer outside the broker. |
| Security Reviewer | whatever proves the property: the test program's replay and fault commands, `jq`, file scans | Sends broken or reused proofs on purpose and checks logs for secrets |

Each story's How section says when we emulate a real party. The program is not the published SDK: it proves the broker is right, not that the SDK will be (plan section 9).

## Infrastructure Prerequisites

| Prerequisite | Purpose | Smoke Test Story | Status |
|---|---|---|---|
| Go toolchain; compiled `./bin/broker`, `./bin/awrit` from this branch | Every story runs compiled programs, never `go run` | Setup step 2 | NOT VERIFIED |
| `curl`, `jq` (1.6+), `openssl`, `git`, `uv` | Health checks, reading JSON, a random admin secret, building the previous version, running the test program | Setup step 2 | NOT VERIFIED |
| Network access from `uv` to `pypi.org` and `files.pythonhosted.org` (first run only; then cached in `$P02_WORK/uv-cache`) | The test program's two packages, `httpx` and `cryptography` | P02-PC1 | NOT VERIFIED |
| The test program `tests/p0-2-key-bound-tokens/client/p02_client.py` (plan task T10) | App, agents, thief and outside service | P02-PC1 | NOT VERIFIED |
| Docker and Docker Compose; nothing named `p02test` exists yet; host port 18082 free | Container mode (runs first), a fresh test stack of our own | Setup step 1 | NOT VERIFIED |
| `./bin/broker` on 127.0.0.1:18082 with its own database and key in a fresh work folder | VPS mode (runs second) | Setup step 3 | NOT VERIFIED |
| The previous version (the `develop` commit this branch was cut from) built as `./bin/broker-p02prev` (a name of its own: an older `./bin/broker-prev` from an earlier run is left alone) and image `agentwrit-broker:p02prev` | "Before" run (P02-T3) and upgrade in place (P02-S16) | P02-T3 step 1 | NOT VERIFIED |

If any row cannot be verified, live testing stops and the owner is told.

## How to run, for every story

**Order of modes:** Container mode first (users run the image), then VPS mode (the bare binary), per `AGENTS.md` and `.claude/rules/testing.md`. (`tests/LIVE-TEST-TEMPLATE.md` still says VPS first; the rules win.)

**Isolation (owner rule, 16 Dec): never touch a broker that is already there.** Only compose project `p02test`, host port 18082, image tags `p02test-broker` and `agentwrit-broker:p02prev` are ours. If a container, volume or image with those names already exists, **stop and ask the owner**; do not remove it. Every run starts fresh: a new work folder, an empty database, a new signing key, a new admin secret. These are setup and teardown steps, recorded in `evidence/environment-and-cleanup.md`, not stories.

**Setup, once per mode, from the repo root:**

- Container mode: `export P02_WORK="$TMPDIR/p02-work-container"`, then `source tests/p0-2-key-bound-tokens/env.sh`, then `p02_mode container`.
- VPS mode: `export P02_WORK="$TMPDIR/p02-work-vps"`, then `source tests/p0-2-key-bound-tokens/env.sh`, then `p02_mode vps`.

`env.sh` makes a random admin secret on first use (mode 600, in the work folder, never in the repo), points every `docker compose` command at project `p02test` on port 18082, and defines helpers that only do plumbing. Sandbox notes: image builds, `docker compose`, `git worktree` and the bare broker run outside the command sandbox; `uv` needs `pypi.org` and `files.pythonhosted.org` on its first run.

**One shell command per call**: no `&&`, `;` or pipes in story steps. State lives in files under `$P02_WORK`. Evidence follows `tests/LIVE-TEST-TEMPLATE.md`: banner first (Who / What / Why / How to run / Expected, plain language), output straight into `$EVIDENCE_DIR/story-<ID>-<slug>.md`, verdict only after reading the output. Container and VPS results go in the same file as two sections.

**Secret scrub before commit:** no admin secret, client secret, full token, full proof, private key or local path in evidence. P02-T4 checks this with the program's `scan` command; also check by eye.

**Setup, per mode (into `evidence/environment-and-cleanup.md`):**

1. `p02_snapshot before`, then `p02_check_free`. Expected: "nothing named p02test, no agentwrit-broker:p02prev, port 18082 free". Otherwise STOP and ask the owner.
2. First mode only: `go build -o bin/broker ./cmd/broker`, `go build -o bin/awrit ./cmd/awrit`, `git rev-parse --short HEAD`, `curl --version`, `jq --version`, `uv --version`, `docker compose version`. Record versions and the commit.
3. Start the broker of this branch. Container: `p02_stack_up`. VPS: `p02_broker new`. Expected: "broker healthy (HTTP 200)".
4. Operator registers the app: `./bin/awrit app list` (no apps: fresh database), `p02_app_register` (secret shown as `<kept in the work folder>`), `./bin/awrit app list` (`p02-app`, `read:data:*`).

**Teardown, per mode, after the last story:** `p02_teardown`, `p02_snapshot after`, `diff "$P02_WORK/snapshot-before.txt" "$P02_WORK/snapshot-after.txt"`. Expected: container, network, volume, `p02test-broker` and `agentwrit-broker:p02prev` images removed, bare broker stopped, worktree removed, and the diff prints nothing.

**Order within a mode:** setup, PC1, PC2, S1, S3, S4, S5, S6, S7, S8, S9, S10, S11, S12, S13, S14, T1, T2, S15, S17, S18, S2, T3, S16, T4, then (VPS mode only) D1, teardown. Every story registers its own agents, so a failure in one does not spoil the next. S2, T3 and S16 restart or swap the broker and come last.

## The test program

`tests/p0-2-key-bound-tokens/client/p02_client.py`: one Python file, dependencies declared inline (PEP 723: `httpx`, `cryptography`, nothing else), run with `uv run`. In the stories it is called through the `p02` helper from `env.sh` (`p02 <command> …` runs `uv run --quiet <program> <command> …`). Shaped like the February 2026 demo client (`demo/agents/broker_client.py` and `agent_base.py` at commit `2820c3b`: an agent object that keeps its private key), written new against today's broker.

**What it keeps** (in `$P02_WORK/client/`, or `--work DIR`; files mode 600): each agent's private key and registration signature; each "holding" (a token plus the name of the agent whose key goes with it) and every token it ever held; proofs it made and saved for replay. **Where the app's credentials come from:** environment variables `P02_CLIENT_ID` and `P02_CLIENT_SECRET`, which `env.sh` exports from the operator's file (`p02_app_register`); the program never writes them anywhere. Also reads `BROKER_URL`.

**What it prints:** plain lines a person can read. Per step: what it did, what it sent, the answer, what was expected, and `MATCH` or `MISMATCH`. Tokens, proofs and keys appear only as their first 10 characters and length, e.g. `eyJhbGciOi…(612 chars)`; keys are shown only as their public fingerprint. Last line: `RESULT: all N checks matched` or `RESULT: K of N checks did not match`. **Exit code** 0 when every check matched its expectation, 1 otherwise, 2 for a usage error.

**Commands:**

| Command | Who it plays | What it does |
|---|---|---|
| `check [--offline]` | — | Prints Python, `httpx`, `cryptography` versions; without `--offline` also the broker's health status |
| `agent NAME [--max-ttl 300] [--scope read:data:*] [--expect-cnf yes\|no]` | App, then agent | App signs in and makes a launch token; the agent makes an Ed25519 key, signs the challenge, registers, keeps key and token as holding NAME. Prints agent id, `expires_in`, the key fingerprint, and whether the token's `cnf.jkt` matches it (expected yes; `no` on the previous broker) |
| `show NAME [--expect-valid yes\|no] [--expect-cnf yes\|no]` | Outside service | Asks `POST /v1/token/validate` about NAME's current token: valid, agent, scope, lifetime, `sid`, `session_exp`, delegation chain, `cnf.jkt`, and whether `cnf.jkt` equals the fingerprint of the key that goes with NAME |
| `id NAME` | — | Prints NAME's agent id only (for `awrit --agent-id`) |
| `renew NAME [--proof P] [--expect S] [--code C]` | Agent (or thief, with `--proof`) | `POST /v1/token/renew`. On 200: replaces the token and checks the new one has the same agent, scope, lifetime, `sid`, `session_exp` and `cnf`, and that the old one is no longer valid |
| `release NAME [--proof P] [--expect S] [--code C]` | Agent (or thief) | `POST /v1/token/release`. On 204: checks the token is no longer valid |
| `delegate NAME --to OTHER --scope S [--as NEW] [--proof P] [--save-proof LABEL] [--expect S] [--code C]` | Agent (or thief) | `POST /v1/delegate` to OTHER's agent id. On 200 the delegated token becomes holding NEW, which goes with OTHER's key (D5) |
| `make-proof NAME --route renew\|release\|delegate --save LABEL` | Agent | Makes a correct proof for NAME's current token and that route, saves it, does not send it (as if it were captured) |
| `replay NAME renew\|release\|delegate --proof-label LABEL [--to OTHER --scope S] [--expect 401]` | Security Reviewer | Sends a saved proof with NAME's current token |
| `keygen NAME` | Thief | Makes a key of the thief's own, with no token |
| `copy-token NAME --to-work DIR` | Thief | Copies only NAME's current token into another work folder; nothing else |
| `oldstyle NAME --to OTHER` | Old-style caller | Delegate, renew, release with the token only (what today's SDK sends) |
| `thief-suite [--expect-hole]` | Thief | Registers its own victims and a target, then tries renew, release and delegate with no proof and with its own key, each on a fresh victim; then each victim tries to work with its own key. Default: every thief try refused 401 `invalid_key_proof`, every victim works. `--expect-hole` (today's broker): every thief try succeeds and the victims are locked out |
| `service NAME [--token current\|previous]` | Outside service | A separate service that accepts a token only if validate says valid and its scope covers `read:data:*`; prints the `cnf.jkt` it saw. It does not check proofs (that is P2-1) |
| `scan PATH…` | Security Reviewer | Looks through files and folders for any full token, proof or private key the program ever held or made; prints counts only, never values |
| `demo [--port 8099]` | All of the above, on screen | The owner's demo (plan task T10): serves one local web page on `127.0.0.1` only, which runs the walk-through and shows each step: A → B → C hand work along with proofs (green), the thief's renew, release and delegate refused (red), the old-style caller refused, and a before/after switch that runs the same steps against the previous broker and this branch. Same output rules: prefixes only. Checked by P02-D1; shown to the owner after all testing |

`--proof` values: `own` (default; the key that goes with NAME), `none` (token only), `key:OTHER` (signed by another agent's or a `keygen` key), `fault:typ` (type not "dpop+jwt"), `fault:alg-none` (algorithm "none", no signature), `fault:no-ath` (token hash missing), `fault:method-get` (says GET), `fault:other-content` (signature made over different content), `fault:registration-signature` (the agent's registration signature sent as the proof). With `--proof own` the default `--expect` is 200 (204 for release); with any other value it is 401 and `--code invalid_key_proof`. After any refused call the program asks validate whether NAME's token is still valid and prints it (expected: yes).

---

## Preconditions

### P02-PC1: The test program that sends key proofs is ready [PRECONDITION] (PC-01, rewritten: the test program instead of the SDK, B2/B4)

**Persona:** Developer preparing the run · **Tool:** test program · **Mode:** both, after setup

- **Who:** The developer whose agent software must keep the key and send proofs; here, the local test program.
- **What:** Confirm the program starts, has its two packages, computes key fingerprints the standard way, and reaches the broker.
- **Why:** If the test program cannot run, every agent story below has no agent.
- **Steps:**
  1. `p02 check --offline`
  2. `p02 check`
- **Expected:** Step 1 prints Python 3.10 or newer and versions of `httpx` and `cryptography`, the standard test-key fingerprint check MATCH, and `RESULT: all … checks matched`. Step 2 also broker health 200.

### P02-PC2: The agent's token names the agent's key [PRECONDITION] (PC-02)

**Persona:** Security Reviewer · **Tool:** test program · **Mode:** both

- **Who:** The security reviewer, checking the foundation every other story relies on.
- **What:** An agent joins. The reviewer reads its token's contents through the broker's validate route, as any outside service would, and compares the key fingerprint in it with the fingerprint of the key the agent joined with.
- **Why:** If the token does not name the agent's key, the broker has nothing to check a proof against, and nothing below can work.
- **Steps:**
  1. `p02 agent pc2`
  2. `p02 show pc2`
- **Expected:** Step 1 HTTP 200, "cnf.jkt matches this agent's key: yes". Step 2 `valid: yes`, `cnf.jkt` present and equal to the agent's key fingerprint (MATCH). Operator and app tokens are not checked here (unchanged).

---

## Acceptance stories — the real agent works as before (US-1)

### P02-S1: The agent renews with proof of its key [ACCEPTANCE] (AC-01)

**Persona:** Agent (test program) · **Tool:** test program · **Mode:** both

- **Who:** An AI agent that keeps working past one token's lifetime, as agents do every few minutes.
- **What:** The agent joins with a 5-minute token, then renews it, sending a proof made with its own key.
- **Why:** The fix must not break honest agents. If renewal with a correct proof fails, or changes what the token allows, every long-running agent breaks on upgrade.
- **Steps:**
  1. `p02 agent s1`
  2. `p02 renew s1`
- **Expected:** Step 2 HTTP 200 with a new token; the new token has the same agent, scope, lifetime (300 s), session (`sid` and `session_exp`, P0-3) and key fingerprint (`cnf.jkt`) as the old one; the old token is no longer valid. All MATCH.

### P02-S2: The agent can still renew after a broker restart [ACCEPTANCE] (AC-02)

**Persona:** Agent (test program); Operator restarts the broker · **Tool:** test program, `p02_broker` · **Mode:** both

- **Who:** An agent that is running when the operator restarts or redeploys the broker.
- **What:** The agent joins; the broker is restarted with the same database and signing key; the agent renews with a proof.
- **Why:** Agent records are kept in memory only and vanish at restart. If the broker looked the key up there, every deploy would break every running agent. The key fingerprint travels inside the token, so it must still work.
- **Steps:**
  1. `p02 agent s2`
  2. `p02_broker new`
  3. `p02 renew s2`
- **Expected:** Step 2 healthy within 15 s. Step 3 HTTP 200, same `cnf.jkt`, MATCH.

### P02-S3: The agent releases its token with proof [ACCEPTANCE] (AC-03)

**Persona:** Agent (test program) · **Tool:** test program · **Mode:** both

- **Who:** An agent that has finished its task and hands its token back.
- **What:** The agent releases its token, with a proof made by its own key. Then a service checks the token.
- **Why:** Releasing is how an agent shrinks its exposure when done. If honest release breaks, tokens stay alive longer than needed.
- **Steps:**
  1. `p02 agent s3`
  2. `p02 release s3`
  3. `p02 show s3 --expect-valid no`
- **Expected:** Step 2 HTTP 204. Step 3 `valid: no`.

## Acceptance stories — a copy of the token is not enough (US-2)

### P02-S4: A thief with only the token text cannot renew it [ACCEPTANCE] (AC-04)

**Persona:** Thief (test program), checked by the Security Reviewer · **Tool:** test program · **Mode:** both

- **Who:** Someone who found a copy of an agent's token in a log and has nothing else.
- **What:** We emulate the thief by sending a renewal with the token only, no proof.
- **Why:** This is the hole. Before the fix the thief got a fresh token, and the real agent's token was cancelled, locking it out. A thief who keeps renewing keeps access.
- **Steps:**
  1. `p02 agent s4`
  2. `p02 renew s4 --proof none`
- **Expected:** Step 2 HTTP 401, `error_code` `invalid_key_proof`, detail "proof of the agent's key is missing or invalid", header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`; no new token in the answer; the agent's token still valid: yes. (Before the fix: HTTP 200 and a new token; see P02-T3.)

### P02-S5: A thief cannot renew with a key of their own [ACCEPTANCE] (AC-05)

**Persona:** Thief (test program) · **Tool:** test program · **Mode:** both

- **Who:** A thief who knows a proof is needed and signs one with a key they made.
- **What:** The thief makes its own key and renews the copied token with a proof signed by it.
- **Why:** If any well-formed proof were accepted, the fix would stop only careless thieves.
- **Steps:**
  1. `p02 agent s5`
  2. `p02 keygen thief5`
  3. `p02 renew s5 --proof key:thief5`
- **Expected:** Step 3 HTTP 401 `invalid_key_proof`; token still valid: yes.

### P02-S6: A thief cannot cancel the real agent's token [ACCEPTANCE] (AC-06)

**Persona:** Thief (test program) · **Tool:** test program · **Mode:** both

- **Who:** A thief who cannot gain access and settles for sabotage.
- **What:** The thief asks to release the copied token without a proof.
- **Why:** Before the fix this cancelled the real agent's token: its work stopped mid-task, and nothing pointed at the thief.
- **Steps:**
  1. `p02 agent s6`
  2. `p02 release s6 --proof none`
  3. `p02 show s6`
- **Expected:** Step 2 HTTP 401 `invalid_key_proof`. Step 3 `valid: yes`.

### P02-S7: A thief cannot hand the agent's permissions to an agent of their own [ACCEPTANCE] (AC-07)

**Persona:** Thief (test program) · **Tool:** test program · **Mode:** both

- **Who:** A thief with a copied token and a registered agent of their own.
- **What:** The thief asks the broker to delegate the copied token's permissions to the thief's agent, once with no proof and once with a proof signed by the thief's own agent's key. For the test, the thief's agent joins through the same app; in reality a thief would need an invitation, which only makes the attack harder.
- **Why:** Before the fix the access moved to an identity the operator was not watching, and lived on under that name.
- **Steps:**
  1. `p02 agent s7`
  2. `p02 agent s7t`
  3. `p02 delegate s7 --to s7t --scope read:data:* --proof none`
  4. `p02 delegate s7 --to s7t --scope read:data:* --proof key:s7t`
  5. `p02 show s7`
- **Expected:** Steps 3 and 4 HTTP 401 `invalid_key_proof`, no token in the answer. Step 5 `valid: yes`.

### P02-S8: The thief's attempts do not lock the real agent out [ACCEPTANCE] (AC-08)

**Persona:** Thief, then the real agent (test program) · **Tool:** test program · **Mode:** both

- **Who:** The real agent, after a thief has tried its token.
- **What:** A thief's renewal and release are refused; then the real agent renews with its own key.
- **Why:** If refused attempts damaged the token, a thief could still lock agents out just by trying.
- **Steps:**
  1. `p02 agent s8`
  2. `p02 renew s8 --proof none`
  3. `p02 release s8 --proof none`
  4. `p02 show s8`
  5. `p02 renew s8`
- **Expected:** Steps 2-3 HTTP 401 `invalid_key_proof`. Step 4 `valid: yes`. Step 5 HTTP 200, MATCH.

## Acceptance stories — a proof cannot be copied and used again (US-3)

### P02-S9: The same proof cannot be used twice [ACCEPTANCE] (AC-09)

**Persona:** Security Reviewer · **Tool:** test program (`--save-proof`, `replay`) · **Mode:** both

- **Who:** The security reviewer, playing someone who recorded a whole request (token and proof) off the wire or out of a log.
- **What:** The agent delegates to a second agent, with a proof. The reviewer sends the same token and the same proof again, naming a third agent.
- **Why:** If a recorded proof could be reused, recording one request would be as good as holding the key. Delegate is the route where the request body is not signed, so this is where reuse matters most.
- **Steps:**
  1. `p02 agent s9a`
  2. `p02 agent s9b`
  3. `p02 agent s9c`
  4. `p02 delegate s9a --to s9b --scope read:data:* --as s9d --save-proof d9`
  5. `p02 replay s9a delegate --proof-label d9 --to s9c --scope read:data:*`
- **Expected:** Step 4 HTTP 200 (delegated token for s9b). Step 5 HTTP 401 `invalid_key_proof`, no token.

### P02-S10: A proof made for one token does not work with another [ACCEPTANCE] (AC-10)

**Persona:** Security Reviewer · **Tool:** test program · **Mode:** both

- **Who:** The security reviewer with an unused proof captured from the agent.
- **What:** The agent makes a proof for its first token (not sent); renews to a second token; the reviewer sends the first token's proof with the second token.
- **Why:** If a proof were not tied to one token, a single captured proof would unlock every later token of the agent.
- **Steps:**
  1. `p02 agent s10`
  2. `p02 make-proof s10 --route renew --save p10`
  3. `p02 renew s10`
  4. `p02 replay s10 renew --proof-label p10`
  5. `p02 show s10`
- **Expected:** Step 3 HTTP 200. Step 4 HTTP 401 `invalid_key_proof`. Step 5 `valid: yes` (the second token).

### P02-S11: A proof made for release cannot renew [ACCEPTANCE] (AC-11)

**Persona:** Security Reviewer · **Tool:** test program · **Mode:** both

- **Who:** The security reviewer with a captured proof meant for release.
- **What:** The agent makes a proof for the release route (not sent); the reviewer sends it to the renew route with the agent's token.
- **Why:** If a proof worked on any route, a captured "release" proof would let a thief renew and take over.
- **Steps:**
  1. `p02 agent s11`
  2. `p02 make-proof s11 --route release --save r11`
  3. `p02 replay s11 renew --proof-label r11`
  4. `p02 show s11`
- **Expected:** Step 3 HTTP 401 `invalid_key_proof`. Step 4 `valid: yes`.

### P02-S12: An old proof is refused [ACCEPTANCE] (AC-12)

**Persona:** Security Reviewer · **Tool:** test program, `sleep` · **Mode:** both

- **Who:** The security reviewer with a proof captured more than 30 seconds ago.
- **What:** The agent makes a renewal proof (not sent); 35 seconds pass; the proof is sent.
- **Why:** If proofs never aged, a captured proof would wait in a log until someone used it.
- **Steps:**
  1. `p02 agent s12`
  2. `p02 make-proof s12 --route renew --save o12`
  3. `sleep 35`
  4. `p02 replay s12 renew --proof-label o12`
  5. `p02 show s12`
- **Expected:** Step 4 HTTP 401 `invalid_key_proof`. Step 5 `valid: yes`.

### P02-S13: A proof that breaks a rule is refused [ACCEPTANCE] (AC-13)

**Persona:** Security Reviewer · **Tool:** test program (`--proof fault:…`) · **Mode:** both

- **Who:** The security reviewer, trying the six known ways to bend a proof, each made with the agent's own key.
- **What:** Six renewals, each with one fault: the type is not "dpop+jwt"; the algorithm is "none"; the token hash is missing; the method says GET; the signature was made over different content; the proof is the agent's registration signature.
- **Why:** Each is a known trick against signed tokens. Accepting any one of them means the check can be bypassed without the key, or with the key's old output.
- **Steps:**
  1. `p02 agent s13`
  2. `p02 renew s13 --proof fault:typ`
  3. `p02 renew s13 --proof fault:alg-none`
  4. `p02 renew s13 --proof fault:no-ath`
  5. `p02 renew s13 --proof fault:method-get`
  6. `p02 renew s13 --proof fault:other-content`
  7. `p02 renew s13 --proof fault:registration-signature`
  8. `p02 show s13`
- **Expected:** Steps 2-7 each HTTP 401 `invalid_key_proof`, token still valid: yes. Step 8 `valid: yes`.

## Acceptance stories — a delegated token belongs to the agent that received it (US-4)

### P02-S14: The receiving agent can act on its delegated token and the giver cannot [ACCEPTANCE] (AC-14)

**Persona:** Agents (test program) · **Tool:** test program · **Mode:** both

- **Who:** Two agents: one hands part of its work to the other.
- **What:** Agent A delegates "read data" to agent B. The delegated token names B's key. A tries to release B's token with A's key; then B releases it with its own key.
- **Why:** If the giver could still act on what it gave away, or anyone could, the hand-over would be a copy, not a transfer.
- **Steps:**
  1. `p02 agent s14a`
  2. `p02 agent s14b`
  3. `p02 delegate s14a --to s14b --scope read:data:* --as s14d`
  4. `p02 show s14d`
  5. `p02 release s14d --proof key:s14a`
  6. `p02 release s14d`
  7. `p02 show s14d --expect-valid no`
- **Expected:** Step 3 HTTP 200. Step 4 `cnf.jkt` equals s14b's key fingerprint (MATCH), not s14a's. Step 5 HTTP 401 `invalid_key_proof`. Step 6 HTTP 204. Step 7 `valid: no`.

## Acceptance stories — the operator can see refused attempts (US-5)

### P02-S15: A refused proof names the agent whose token was used [ACCEPTANCE] (AC-15)

**Persona:** Operator · **Tool:** `./bin/awrit`, `jq`; the scan by the Security Reviewer (test program `scan`) · **Mode:** both · **Needs:** P02-S4 in this mode

- **Who:** The operator, watching for leaked tokens.
- **What:** The operator reads the audit trail for refused proofs on the agent from P02-S4, then the reviewer checks that no audit entry and no broker log line holds a token, proof or key.
- **Why:** A refused proof is a sign the agent's token has leaked. If it leaves no trace, or the trace itself leaks the token, the operator is blind or makes things worse.
- **Steps:**
  1. `./bin/awrit audit events --event-type key_proof_failed --agent-id "$(p02 id s4)"`
  2. `./bin/awrit --json audit events --event-type key_proof_failed --agent-id "$(p02 id s4)" --limit 1000 > "$P02_WORK/s15-audit.json"`
  3. `jq -r '.events[] | [.event_type, .outcome, .resource, .detail] | @tsv' "$P02_WORK/s15-audit.json"`
  4. `p02_broker_log > "$P02_WORK/s15-broker.log"`
  5. `p02 scan "$P02_WORK/s15-audit.json" "$P02_WORK/s15-broker.log"`
- **Expected:** Step 1 lists at least one `key_proof_failed`, outcome `denied`, for s4's agent id. Step 3 shows resource `/v1/token/renew` and detail `key proof refused | route=/v1/token/renew | reason=missing | jti=<token ID>`. Step 5: "full tokens found: 0, proofs found: 0, private keys found: 0".

## Acceptance stories — upgrading fails closed (US-6)

### P02-S16: A token issued before the upgrade works until it expires but cannot be renewed [ACCEPTANCE] (AC-16)

**Persona:** Operator (upgrades the broker in place); agent (test program) · **Tool:** `p02_build_prev`, `p02_broker`, test program · **Mode:** both

- **Who:** An agent that joined on the previous version and is still running when the operator upgrades.
- **What:** The operator runs the previous version (the `develop` commit this branch was cut from, built under a test name); an agent joins (its token names no key). The operator upgrades in place: same database, same signing key, our test stack only. The agent's token is checked, renewed and released.
- **Why:** An old token names no key, so no proof can be checked. If the new broker renewed it anyway, every agent running at upgrade time would keep the hole for as long as it kept renewing. If the upgrade cancelled it, running work would be cut off mid-task.
- **Steps:**
  1. `p02_build_prev`
  2. `p02_broker prev`
  3. `p02 agent s16 --expect-cnf no`
  4. `p02_broker new`
  5. `p02 show s16 --expect-cnf no`
  6. `p02 renew s16 --expect 401 --code unauthorized`
  7. `p02 renew s16 --proof none --expect 401 --code unauthorized`
  8. `p02 release s16 --proof none --expect 204`
  9. `p02 show s16 --expect-valid no --expect-cnf no`
- **Expected:** Step 1 records the previous commit. Step 3 HTTP 200, no `cnf` (MATCH with `--expect-cnf no`). Step 5 `valid: yes`, no `cnf`. Steps 6 and 7: HTTP 401, `error_code` `unauthorized`, detail "token renewal failed" (with or without a proof). Step 8 HTTP 204 without a proof. Step 9 `valid: no`. Steps 4-9 finish within the 300-second token.

## Acceptance stories — software outside the broker (US-7, rewritten for the test program, B2/B4)

### P02-S17: A Python agent renews and a separate Python service accepts the new token [ACCEPTANCE] (AC-17) — real outside consumer

**Persona:** Agent and outside service, both played by the test program as separate processes · **Tool:** test program (`agent`, `renew`, `service`) · **Mode:** both

- **Who:** A developer's Python agent, and the owner of a separate service that trusts AgentWrit tokens. Neither is the broker.
- **What:** The agent joins and calls the service; then it renews with its key and calls the service again with the new token, and once with the old one. The service checks each token with the broker's validate route and reads the key fingerprint in it.
- **Why:** The promise is made to the service owner: the fix must not break the services that accept agent tokens, and a renewed-away token must stop working there.
- **Steps:**
  1. `p02 agent s17`
  2. `p02 service s17`
  3. `p02 renew s17`
  4. `p02 service s17`
  5. `p02 service s17 --token previous`
- **Expected:** Step 2 "accepted", `cnf.jkt` equals s17's key fingerprint. Step 3 HTTP 200. Step 4 "accepted", same `cnf.jkt`. Step 5 "refused" (validate says not valid).

### P02-S18: A separate program holding a copied token cannot renew or cancel it [ACCEPTANCE] (AC-18) — real outside consumer

**Persona:** Thief (the test program in a second process, with its own folder holding only the copied token); the agent (test program) · **Tool:** test program · **Mode:** both

- **Who:** A thief's program on its own, holding a copy of the agent's token and the same request code as the agent, but not the agent's key.
- **What:** The token is copied into a separate folder that holds nothing else. From there the thief makes a key of its own and tries renew and release. Then the real agent renews. (A separate process and folder on the same computer, not another machine: what matters is that the thief's side never has the agent's key.)
- **Why:** This is the real-world leak: same software, copied token, no key. If it works, the fix does not hold outside the lab steps above.
- **Steps:**
  1. `p02 agent s18`
  2. `p02 copy-token s18 --to-work "$P02_WORK/thief18"`
  3. `p02 --work "$P02_WORK/thief18" keygen thief`
  4. `p02 --work "$P02_WORK/thief18" renew s18 --proof key:thief`
  5. `p02 --work "$P02_WORK/thief18" release s18 --proof key:thief`
  6. `p02 renew s18`
- **Expected:** Steps 4 and 5 HTTP 401 `invalid_key_proof`. Step 6 HTTP 200, MATCH.

## Acceptance stories — the test program's walk-through (plan section 6)

### P02-T1: Three agents hand work along and each proves its own key [ACCEPTANCE] (T-1) — real outside consumer

**Persona:** Agents A, B, C (test program) · **Tool:** test program · **Mode:** both

- **Who:** Three agents in a pipeline: A hands part of its work to B, and B hands a narrower part on to C.
- **What:** A delegates "read data" to B with A's key. B delegates "read reports" onward to C, using the token it received and B's own key (the second hop). The tokens are checked.
- **Why:** Pipelines of agents are the main use of delegation. If the second hop could not prove its key, honest pipelines would break; if a token named the wrong key, the wrong agent could act on it.
- **Steps:**
  1. `p02 agent t1a`
  2. `p02 agent t1b`
  3. `p02 agent t1c`
  4. `p02 delegate t1a --to t1b --scope read:data:* --as t1b1`
  5. `p02 delegate t1b1 --to t1c --scope read:data:reports --as t1c1`
  6. `p02 show t1b1`
  7. `p02 show t1c1`
- **Expected:** Steps 4 and 5 HTTP 200. Step 6: scope `read:data:*`, `cnf.jkt` = t1b's key, chain of 1. Step 7: scope `read:data:reports`, `cnf.jkt` = t1c's key, chain of 2 (t1a, then t1b). All MATCH.

### P02-T2: A caller that behaves like today's SDK gets a clear refusal [ACCEPTANCE] (T-2)

**Persona:** Old-style caller (test program `oldstyle`) · **Tool:** test program · **Mode:** both

- **Who:** A developer still on today's published SDK, which throws the key away after joining.
- **What:** The caller joins and checks its token (both still work), then sends delegate, renew and release with the token only.
- **Why:** The owner accepted (B3) that today's SDK breaks on these three calls until its update. The refusal must be clear enough that the developer knows to update, not wonder whether the token is dead.
- **Steps:**
  1. `p02 agent t2a`
  2. `p02 agent t2b`
  3. `p02 show t2a`
  4. `p02 oldstyle t2a --to t2b`
- **Expected:** Steps 1-3 work (sign-up HTTP 200, validate `valid: yes`). Step 4: each of the three calls HTTP 401, `error_code` `invalid_key_proof`, the same fixed detail; the token is still valid after each.

### P02-T3: Before and after [ACCEPTANCE] (T-3)

**Persona:** Thief (test program `thief-suite`); Operator swaps the broker version · **Tool:** `p02_build_prev`, `p02_broker`, test program · **Mode:** both

- **Who:** The security reviewer showing, side by side, the hole on today's broker and the fix on this branch.
- **What:** The same thief steps run first against the previous version, then against this branch.
- **Why:** Without the "before" run we cannot show the tests would have caught the hole; a test that passes on the broken broker proves nothing.
- **Steps:**
  1. `p02_build_prev`
  2. `p02_broker prev`
  3. `p02 thief-suite --expect-hole`
  4. `p02_broker new`
  5. `p02 thief-suite`
- **Expected:** Step 3: every thief try succeeds (renew 200, release 204, delegate 200, with no proof and with the thief's own key), and each victim is locked out or its access handed on; `RESULT: all … checks matched` (the hole, recorded). Step 5: every thief try HTTP 401 `invalid_key_proof`, and every victim then renews or releases with its own key; `RESULT: all … checks matched`. (The demo page's before/after switch and its A → B → C panel run the same code as this story and P02-T1; the owner sees it after all testing, plan T13.)

### P02-T4: No secret ends up in the output [ACCEPTANCE] (T-4)

**Persona:** Operator (pulls the audit trail with `awrit`); Security Reviewer (scans) · **Tool:** `awrit`, `p02_broker_log`, test program `scan` · **Mode:** both, last story of the mode

- **Who:** The operator and the security reviewer, after everything above.
- **What:** The operator exports the whole audit trail; the broker log is saved; the reviewer scans those and every evidence file for any full token, proof or private key the program ever held or made.
- **Why:** Evidence, audit and logs are read by many people and kept for a long time. A full token or proof in them would hand a thief exactly what this fix is meant to protect.
- **Steps:**
  1. `./bin/awrit --json audit events --limit 1000 > "$P02_WORK/all-audit.json"`
  2. `p02_broker_log > "$P02_WORK/all-broker.log"`
  3. `p02 scan "$P02_WORK/all-audit.json" "$P02_WORK/all-broker.log" "$EVIDENCE_DIR"`
- **Expected:** Step 3: "full tokens found: 0, proofs found: 0, private keys found: 0" over every file scanned, and the number of files scanned. Any non-zero count is a FAIL, and the file names are listed (values never).

## Acceptance story — the demo page (owner, 16 Dec: "a real demo like we always had... a nice little demo")

### P02-D1: The demo page shows the hole before the fix and the refusals after it [ACCEPTANCE] — real outside consumer

**Persona:** Security Reviewer, in a web browser (claude-in-chrome); Operator starts both brokers and registers the apps with `awrit` · **Tool:** browser, test program `demo`, `env.sh` helpers · **Mode:** bare binary only (the demo needs both versions running side by side); run after P02-T4 in VPS mode, before teardown

- **Who:** Someone who wants to see the fix work without reading logs: the reviewer, and later the owner.
- **What:** Two brokers run at once: the previous version and this branch. The test program serves a small page on this computer. The reviewer opens it and runs the same walk-through against each broker.
- **Why:** The demo is how the owner and others will see the fix. If it breaks, or shows a secret on screen, or shows the fix holding when it does not, the demo itself misleads.
- **Steps:**
  1. `p02_build_prev`
  2. `p02_prev_up`
  3. `p02_prev_app_register`
  4. `p02 demo --port 8099` (left running; outside the sandbox)
  5. In the browser: open `http://127.0.0.1:8099/`, screenshot.
  6. Choose "before", run, screenshot the result.
  7. Choose "after", run, screenshot the result.
  8. Read the page text and `p02 scan` the saved page text.
  9. Stop the demo (Ctrl-C, or by its process id), then `p02_prev_stop`.
- **Expected:** Step 5: the page loads and says both brokers answer. Step 6 ("before"): A → B → C rows green; the thief's renew, release and delegate rows show the broker accepting them (the hole); the old-style caller works. Step 7 ("after"): A → B → C rows green with each token naming its holder's key; every thief row red with 401 `invalid_key_proof`; the real agent works afterwards (green); the old-style caller refused with 401 `invalid_key_proof`. Step 8: tokens, keys and proofs appear only as short prefixes; scan counts all 0. Any other result is FAIL.

---

## Coverage

| Scenario | Source | Stories |
|---|---|---|
| PC-01 A Python SDK that sends key proofs is installed | design §9, rewritten: the test program runs | P02-PC1 |
| PC-02 The agent's token names the agent's key | design §9 | P02-PC2 |
| AC-01 The agent renews with proof (same session, P0-3) | design §9 | P02-S1 |
| AC-02 Renew after a broker restart | design §9 | P02-S2 |
| AC-03 The agent releases with proof | design §9 | P02-S3 |
| AC-04 Thief with only the token cannot renew | design §9 | P02-S4 |
| AC-05 Thief cannot renew with own key | design §9 | P02-S5 |
| AC-06 Thief cannot cancel the agent's token | design §9 | P02-S6 |
| AC-07 Thief cannot delegate to own agent | design §9 | P02-S7 |
| AC-08 Thief's attempts do not lock the agent out | design §9 | P02-S8 |
| AC-09 Same proof cannot be used twice | design §9 | P02-S9 |
| AC-10 Proof for one token does not work with another | design §9 | P02-S10 |
| AC-11 Proof for release cannot renew | design §9 | P02-S11 |
| AC-12 An old proof is refused | design §9 | P02-S12 |
| AC-13 Faulty proofs refused (six faults) | design §9 | P02-S13 |
| AC-14 Receiver acts on its delegated token, giver cannot | design §9 | P02-S14 |
| AC-15 Refused proof audited, nothing secret in audit or log | design §9 | P02-S15 |
| AC-16 Pre-upgrade token works but cannot renew, release accepted | design §9 | P02-S16 |
| AC-17 Agent renews, separate service accepts the new token (test program) | design §9, rewritten (B2/B4) | P02-S17 |
| AC-18 Separate program with a copied token cannot renew or cancel (test program) | design §9, rewritten (B2/B4) | P02-S18 |
| T-1 Three agents, second hop | plan §6 | P02-T1 |
| T-2 Old-style caller gets a clear refusal | plan §6 | P02-T2 |
| T-3 Before and after | plan §6 | P02-T3 |
| T-4 No secret in output | plan §6 | P02-T4 |
| Demo page, before and after (owner, 16 Dec) | lead's brief | P02-D1 |
Real consumers outside the broker: P02-S17 (a separate service accepting agent tokens), P02-S18 (a separate program with a copied token), P02-T1 (three agents), all through the Python test program (B4).
