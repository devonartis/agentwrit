# RL-S14 — Docs and the changelog tell the truth about the removal [ACCEPTANCE]

**Mode:** CLI-only (no broker; reading files, run once)

**Who:** The security reviewer, reading the public record as a customer would, and checking that it matches the code.

**What:** Search the public docs for the removed operator address, and read the changelog entry, the design decision record (Decision 10), the page on who creates launch tokens (`docs/roles.md`), and the code comments that used to call the operator's unlimited route an open design question (TD-013).

**Why:** Customers act on the docs. A page that still teaches an address that now answers "not found" loses trust; a changelog that does not call the change breaking lets customers upgrade blind; and a changelog that claims more than the change does makes people think the escalation problem is fully solved.

**How to run:** From the repo root: search `README.md` and `docs/` for `admin/launch-tokens` and count it in the API description file; read each remaining match; read the top "Unreleased" entry of `CHANGELOG.md`; read Decision 10 and the roles page section; search the code for `TD-013`.

**Expected:** The API description file (`docs/api/openapi.yaml`) has 0 matches. Every other remaining mention is clearly history (says the route was removed), never an instruction. `CHANGELOG.md` has a "Removed (breaking)" entry under Unreleased that names the route, says to use `POST /v1/app/launch-tokens` through a registered app, and says plainly what it does not fix (apps with broad limits, delegation). Decision 10 says removed, when and why. `roles.md` explains why only apps create launch tokens. No code comment calls the operator bypass an open design question.

## Test Output

### Steps 1-2: every remaining mention of the removed address
```
$ grep -rn "admin/launch-tokens" README.md docs; grep -c "/v1/admin/launch-tokens" docs/api/openapi.yaml
docs/api.md:55:Launch tokens come only from a registered app. The operator registers the app once, the app signs in, and the app creates launch tokens for its agents within its scope ceiling. The operator route `POST /v1/admin/launch-tokens` was removed in December 2026 and now answers 404.
docs/api.md:533:> **Note:** Admin tokens cannot call this endpoint (403). The operator registers an app (`POST /v1/admin/apps`) and the app creates launch tokens. `POST /v1/admin/launch-tokens` was removed and answers 404.
docs/troubleshooting.md:140:**Fix:** Create a new launch token from your app. Only a registered app can create one; the operator route `POST /v1/admin/launch-tokens` was removed and answers 404. If you do not have an app yet, the operator registers one first:
docs/concepts.md:577:**Apps create launch tokens for their own agents** via `POST /v1/app/launch-tokens` — the operator only registers the app once. The operator has no route of its own for launch tokens (`POST /v1/admin/launch-tokens` was removed in December 2026). See the [API Reference](api.md#end-to-end-authentication-flows) for the full flow.
docs/common-tasks.md:1179:**Who does this:** Only a registered app creates launch tokens, with `POST /v1/app/launch-tokens`. The operator registers the app (see [Register and Manage Apps](#register-and-manage-apps)); the operator route `POST /v1/admin/launch-tokens` was removed and answers 404. The app can only create launch tokens inside its scope ceiling.
docs/scope-model.md:202:**What happens if the caller is admin, not an app?** The admin cannot create launch tokens at all. The operator route `POST /v1/admin/launch-tokens` used to skip this check; it was removed in December 2026 (TD-013, closed) and now answers 404. An admin token calling the app route gets 403.
docs/scope-model.md:332:Until December 2026 the operator could also call `POST /v1/admin/launch-tokens`:
docs/scope-model.md:367:| **A. Remove admin launch token creation** (chosen, done December 2026) | Delete `POST /v1/admin/launch-tokens` | Clean. The operator registers a dev app first, even for basic testing; the seed no longer prints a launch token |
docs/design-decisions.md:257:Admin could create launch tokens via `POST /v1/admin/launch-tokens`. When admin created a launch token, there was no scope ceiling check — admin could put any scopes in the launch token. The agent registered with this token had no `app_id`, no app traceability, and no ceiling enforcement at the first enforcement point.
docs/design-decisions.md:269:The route `POST /v1/admin/launch-tokens` was removed and now answers 404. Launch tokens come only from `POST /v1/app/launch-tokens`, created by a registered app inside its scope ceiling. To test the system, the operator registers a dev app (`awrit app register --name NAME --scopes SCOPES`), the app signs in, and the app creates the launch token. The dev seed (`AA_SEED_TOKENS=true`) no longer prints a launch token.
docs/roles.md:41:- Create launch tokens — `POST /v1/app/launch-tokens` returns 403 for an admin token, and the old operator route `POST /v1/admin/launch-tokens` was removed (404)
docs/roles.md:105:Only `POST /v1/app/launch-tokens` creates launch tokens. The operator route `POST /v1/admin/launch-tokens` existed until December 2026 and was removed (it now answers 404). Both routes used to call the same handler, and one check made the difference:
docs/api/openapi.yaml:353:        Only app tokens may call it (the operator's own route, POST /v1/admin/launch-tokens,
docs/credential-model.md:156:> **TD-013 — Closed (December 2026):** `admin:launch-tokens:*` used to let the admin create launch tokens with ANY scopes and no ceiling. Option A was chosen and done: the operator route `POST /v1/admin/launch-tokens` was removed, so the operator can no longer create launch tokens at all. The scope keeps its name but now guards only the app-management routes.
docs/credential-model.md:226:- An authenticated app via `POST /v1/app/launch-tokens` — scope ceiling enforced. This is the only way: the operator route `POST /v1/admin/launch-tokens` was removed in December 2026 (TD-013).
1
[command exit status: 0]
```

### Step 2: read the matches in context (OpenAPI line 353; scope-model.md 330-340; design-decisions.md Decision 10)
```
$ sed -n 345,358p docs/api/openapi.yaml; echo "-----"; grep -n "admin/launch-tokens:" docs/api/openapi.yaml | wc -l; echo "----- scope-model.md"; sed -n 328,340p docs/scope-model.md; echo "----- design-decisions.md"; grep -n "^## \|^### " docs/design-decisions.md | grep -n "10" | head -3
    post:
      tags: [App]
      summary: Create a launch token (app path)
      description: >
        Issues a single-use launch token that the app's agents can present during
        registration. Requires Bearer token with app:launch-tokens:* scope (obtained
        via POST /v1/app/auth). The requested scopes must be a subset of the app's
        scope ceiling — attempts to exceed the ceiling are rejected with 403.
        Only app tokens may call it (the operator's own route, POST /v1/admin/launch-tokens,
        was removed in December 2026 and answers 404), and admin: or app: scopes can never
        be put in a launch token (403 forbidden), even if a stored ceiling holds one.
      operationId: createLaunchTokenApp
      security:
        - bearerAuth: ["app:launch-tokens:*"]
-----
       0
----- scope-model.md
Every scope in the chain is audited, constrained, and traceable back to the app (via `app_id` on the launch token) and ultimately to the operator (who set the ceiling).

### The Admin Path (removed)

Until December 2026 the operator could also call `POST /v1/admin/launch-tokens`:

```
Operator → authenticates, gets Admin JWT with admin:launch-tokens:*
Operator → creates launch token with [read:data:*, write:data:*, admin:revoke:*]
           EP1 did NOT fire — caller is admin, not app
           Launch token had NO scope ceiling check
           Launch token had NO app_id (empty)
Agent    → registers with launch token
----- design-decisions.md
15:102:### Why Not Just Expire and Re-Register?
16:108:## Decision 5: Why Launch Tokens? (The Bootstrap Problem)
17:110:### The Problem
[command exit status: 0]
```

### Steps 3-4: the changelog's top Unreleased entry; Decision 10; the roles page section on who creates launch tokens
```
$ grep -n "Removed" CHANGELOG.md | head -5; echo "----- CHANGELOG top"; sed -n 1,30p CHANGELOG.md; echo "----- Decision 10"; sed -n "/^## Decision 10/,/^## Decision 11/p" docs/design-decisions.md; echo "----- roles.md"; sed -n 100,125p docs/roles.md
10:### Removed (breaking) — the operator can no longer create launch tokens; only apps do (2026-12-16)
92:- Replaced the Python `cryptography` invocations in `tests/sec-l2b/integration.sh` AND `scripts/smoke/core-contract.sh` with a pure Go helper at `tests/sec-l2b/edsign/main.go` (Go stdlib `crypto/ed25519`, ~50 lines). Removed the `pip install --user cryptography` step from CI; added `actions/setup-go` to `smoke-l25` since the job now builds the helper. **The repo is now Python-free across `.github/`, `tests/sec-l2b/`, and `scripts/smoke/`.** Acceptance verified locally against live broker: `core-contract.sh` 10/10 PASS, `integration.sh` 9 PASS / 1 SKIP (HSTS-TLS) / 0 FAIL.
137:- Removed Prometheus branding from `obs` package descriptions — implementation detail, not a feature.
263:### Removed hardcoded identity literals from cfg + token packages (TD-TOKEN-001, TD-TOKEN-002, TD-CFG-001, TD-CFG-002)
----- CHANGELOG top
# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Removed (breaking) — the operator can no longer create launch tokens; only apps do (2026-12-16)

- `POST /v1/admin/launch-tokens` is removed and now answers `404` for every caller and method. It created launch tokens that no app's scope ceiling checked, and agents registered with them belonged to no app. Launch tokens are now created only through `POST /v1/app/launch-tokens`, by a registered app, always inside the ceiling the operator set for that app.
- The developer seed (`AA_SEED_TOKENS=true`) no longer prints `SEED_LAUNCH_TOKEN`; it prints `SEED_ADMIN_TOKEN` only.
- Unchanged: the operator token keeps its three scopes (`admin:launch-tokens:*` now guards only app registration and management, despite its name), the app route's answers, and every app-management, cancel, audit, registration, renewal and delegation route. Launch tokens created by the operator before the upgrade live only in memory and are gone after the restart.
- A token that holds `app:launch-tokens:*` but does not belong to an app is refused on `POST /v1/app/launch-tokens` (`403`). The route's permission check already refused it; the handler now also answers `403` (`forbidden`, "launch tokens can only be created by an app") and records `launch_token_denied`, outcome `denied`, if it is ever reached that way.
- **Breaking:** to invite an agent, register an app (`awrit app register --name … --scopes …`), sign in as the app (`POST /v1/app/auth`), and create the launch token with `POST /v1/app/launch-tokens`. The published Python SDK already does this. This change only removes the operator's route; launch-token rules for apps are unchanged.

### Security — a delegated token never outlives its source (2026-12-16)

- `POST /v1/delegate` now gives a delegated token no more than the delegating token has left. A longer `ttl` (or the 60-second default) is shortened, and `expires_in` states the real lifetime. Before, a delegation could ask for up to 24 hours regardless of the delegating token, so a short-lived agent could create long-lived access.
- Delegating to oneself, or back to an agent already in the delegation chain, is refused: `403` (`forbidden`, "an agent cannot delegate to itself or back along its chain"), audited as `scope_violation`/`denied`.
- `POST /v1/token/renew` refuses delegated tokens: `403` (`forbidden`, "delegated tokens cannot be renewed"). The token is not revoked and works until its own end. An agent's own token renews as before.
- **Breaking:** if you renewed delegated tokens, delegate again from the delegating agent's (renewed) token instead. If you relied on long `ttl` values in delegation, read `expires_in`. The published Python SDK does not renew delegated tokens and is unaffected. Delegated tokens issued before this upgrade keep the lifetime they were given until they expire; they can no longer be renewed, and tokens handed on from them end no later than they do. To end them sooner, cancel them (`POST /v1/revoke`).

### Security — only agents delegate; agents never hold operator or app permissions (2026-12-16)

- `POST /v1/delegate` now refuses operator and app tokens: `403` (`forbidden`, "only agents can delegate"), audited as `scope_violation`, outcome `denied`. Before, an app could hand its own `app:launch-tokens:*` to one of its agents and step outside the limit the operator set, and a stolen operator token could hand `admin:` scopes to an agent whose token then renewed forever.
- Scopes whose action is exactly `admin` or `app` are reserved for operator and app tokens. They are refused in an app's scope ceiling (`POST`/`PUT /v1/admin/apps`: `400`, "admin and app permissions cannot be in an app's limit"), in launch tokens on both paths (`403`, "admin and app permissions cannot be given to agents"), at agent registration (`403 scope_violation`; the launch token is not used up) and in delegation (`403 scope_violation`). An app stored before this change with such a scope in its ceiling is not rewritten; it is refused when it tries to use it.
- Routes that need an `admin:` scope now also require the caller to be the operator, and routes that need an `app:` scope require an app (`403 insufficient_scope` otherwise), so a token issued before this change that still carries such a scope opens none of them, and `POST /v1/token/renew` refuses to renew it (`403`, "admin and app permissions cannot be renewed"), so it expires on schedule.
- **Breaking:** delegate only with agent tokens. If you named your own scopes `admin:…` or `app:…` (for example `app:orders:read`), rename them (for example `orders:app:read`) before upgrading; `application:…` and similar names are not affected. Agent-to-agent delegation is unchanged.
----- Decision 10
## Decision 10: The Admin Launch Token Question (TD-013) — Closed

### What It Was

Admin could create launch tokens via `POST /v1/admin/launch-tokens`. When admin created a launch token, there was no scope ceiling check — admin could put any scopes in the launch token. The agent registered with this token had no `app_id`, no app traceability, and no ceiling enforcement at the first enforcement point.

### Why It Existed

**Bootstrapping.** Before any apps are registered, the operator needs to test the system. The flow was: authenticate → create launch token → register test agent → verify the flow works.

### Why It Was a Problem

Every agent should trace back to an app, every launch token should be ceiling-constrained, and the audit trail should show the full chain. The admin path broke all three.

### Decision: Option A — Removed (December 2026)

The route `POST /v1/admin/launch-tokens` was removed and now answers 404. Launch tokens come only from `POST /v1/app/launch-tokens`, created by a registered app inside its scope ceiling. To test the system, the operator registers a dev app (`awrit app register --name NAME --scopes SCOPES`), the app signs in, and the app creates the launch token. The dev seed (`AA_SEED_TOKENS=true`) no longer prints a launch token.

The other options (B: dev mode only, C: require an `app_id`, D: split the scope) were not taken. The scope `admin:launch-tokens:*` keeps its name but now guards only app registration and management (TD-009).

---

## Decision 11: Why Four Revocation Levels?
----- roles.md

## The Central Question: Why Can't the Admin Token Create Agents?

This is the architectural question the system actually raises. Here is what the code does and why.

Only `POST /v1/app/launch-tokens` creates launch tokens. The operator route `POST /v1/admin/launch-tokens` existed until December 2026 and was removed (it now answers 404). Both routes used to call the same handler, and one check made the difference:

```go
// If caller is an app, enforce scope ceiling.
if strings.HasPrefix(claims.Sub, "app:") {
    // denied — 403 when the request exceeds the app's ceiling
}
// Admin callers: no ceiling check. Pass straight through.   <-- removed
```

Admin callers had no scope ceiling check, so a launch token made by the operator was never checked against any ceiling, and the agent registered with it belonged to no app. That was a hole in the model, not a feature, so it was closed: **every agent now belongs to an app, and every launch token passes the app's ceiling check.**

The admin is still the authority that defines ceilings. The admin secret is the root of trust: every app ceiling traces back to a decision the admin made. But the admin sets the ceiling by registering the app. It does not hand out agent credentials itself.

To credential the first agent, the operator registers an app (`awrit app register --name NAME --scopes SCOPES`), the app signs in (`POST /v1/app/auth`), and the app creates the launch token. Development and testing use the same path; the dev seed (`AA_SEED_TOKENS=true`) prints only an admin token.

The app creating launch tokens has these properties:
- The app holds its own credential — the admin secret is not embedded in production software
- The ceiling is enforced mechanically by the broker — not by developer convention or code review
- The app's blast radius is contained — if the app credential is compromised, it can only affect agents within its ceiling, not the broker itself

[command exit status: 0]
```

### Step 5: code comments that mention TD-013
```
$ grep -rn "TD-013" internal cmd
internal/admin/admin_hdl_test.go:163:// got 201 and a launch token that no app limit had checked (TD-013).
internal/admin/admin_svc.go:8:// TD-013).
internal/admin/admin_hdl.go:28:// own launch-token route had no ceiling and was removed (RM-ADMIN-LT, TD-013).
internal/admin/admin_hdl.go:63:	// app's scope ceiling (TD-013). The operator token keeps
internal/admin/admin_hdl.go:151:// settles TD-013): the operator registers an app and the app invites agents.
[command exit status: 0]
```

### Step 5: those comments in context
```
$ sed -n 160,164p internal/admin/admin_hdl_test.go; echo -----; sed -n 1,10p internal/admin/admin_svc.go; echo -----; sed -n 24,30p internal/admin/admin_hdl.go; echo -----; sed -n 60,68p internal/admin/admin_hdl.go; echo -----; grep -rn -i "open question\|design question\|bootstrapping/dev convenience" internal cmd | wc -l
// TestOperatorLaunchTokenRoute_Removed pins RM-ADMIN-LT spec §3 rows 1-2:
// the operator's route is gone, so every caller and every method gets the
// router's own 404 and nothing is created. Before the change an operator token
// got 201 and a launch token that no app limit had checked (TD-013).
func TestOperatorLaunchTokenRoute_Removed(t *testing.T) {
-----
// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package admin handles operator sign-in with the admin secret and the
// launch-token store. The operator is the human or automation that
// bootstraps the system: they register apps (package app) and have oversight
// over revocation and audit. The operator does not create launch tokens; that
// route was removed because it skipped every app's ceiling (RM-ADMIN-LT,
// TD-013).
//
// Launch tokens are how agents get their first credential. A registered app
-----
// creation (POST /v1/app/launch-tokens). Only apps create launch tokens, each
// held to the scope ceiling the operator set when registering the app,
// enforced in the handler via authz.ScopeIsSubset. That ceiling is the key
// security boundary between an app and the agents it invites. The operator's
// own launch-token route had no ceiling and was removed (RM-ADMIN-LT, TD-013).
type AdminHdl struct {
	adminSvc    *AdminSvc
-----
		h.rateLimiter.Wrap(http.HandlerFunc(h.handleAuth)))
	// Only apps create launch tokens. There is deliberately no operator route
	// (POST /v1/admin/launch-tokens was removed, RM-ADMIN-LT): it skipped every
	// app's scope ceiling (TD-013). The operator token keeps
	// admin:launch-tokens:* (spec D3): despite its name it now guards only the
	// app-management routes (see app.AppHdl, TD-009).
	mux.Handle("POST /v1/app/launch-tokens",
		h.valMw.Wrap(h.valMw.RequireScope("app:launch-tokens:*",
			http.HandlerFunc(h.handleCreateLaunchToken))))
-----
       0
[command exit status: 0]
```

## Verdict

**FAIL (against the docs, on one written criterion), everything else as expected.**
- FAIL: the story requires `grep -c "/v1/admin/launch-tokens" docs/api/openapi.yaml` to print **0**; it prints **1**. The match is line 353, inside the description of `POST /v1/app/launch-tokens`: "Only app tokens may call it (the operator's own route, POST /v1/admin/launch-tokens, was removed in December 2026 and answers 404)". It is a history line, not an instruction, and the OpenAPI file defines no `/v1/admin/launch-tokens` path (0 path entries). The story's rule for the OpenAPI file is stricter (0 matches) than for the other docs (history allowed); either the sentence is reworded without the path or the owner relaxes the criterion.
- PASS: every other remaining mention in `README.md` and `docs/` (14 lines in api.md, troubleshooting.md, concepts.md, common-tasks.md, scope-model.md, design-decisions.md, roles.md, credential-model.md) says the route was removed / answers 404 / existed until December 2026; none instructs the reader to use it. `README.md` has none.
- PASS: `CHANGELOG.md` Unreleased opens with "Removed (breaking) — the operator can no longer create launch tokens; only apps do (2026-12-16)", names `POST /v1/admin/launch-tokens` (404 for every caller and method), says to use `POST /v1/app/launch-tokens` through a registered app, marks it **Breaking**, and limits its claim ("This change only removes the operator's route; launch-token rules for apps are unchanged."). Reviewer note: it does not say in so many words that an operator can still give an app a broad limit; delegation is not mentioned as unfixed because P0-6 (the entry below it) fixed it. Whether "launch-token rules for apps are unchanged" meets "says plainly what it does not fix" is the owner's call; recorded, not failed.
- PASS: Decision 10 is titled "Closed", says "Option A — Removed (December 2026)", why it existed (bootstrapping), why it was a problem (no ceiling, no app, broken audit chain) and what to do instead.
- PASS: `roles.md` "Why Can't the Admin Token Create Agents?" explains that only apps create launch tokens and why (every agent belongs to an app, every launch token passes the app's ceiling).
- PASS: the five code comments that mention TD-013 all describe the route as removed or settled; none calls the operator bypass an open design question (0 matches for "open question", "design question" or the old "bootstrapping/dev convenience" wording in `internal` and `cmd`).

## Re-check after the docs fix (implementer, 16 Dec 2026)

The OpenAPI description was reworded so it no longer names the removed path ("the operator's own launch-token route was removed in December 2026 and answers 404"). The story's own check, run again:

```
$ grep -c "/v1/admin/launch-tokens" docs/api/openapi.yaml
0
$ ruby -ryaml -e "YAML.load_file(ARGV[0]); puts 'openapi.yaml parses'" docs/api/openapi.yaml
openapi.yaml parses
```

**Verdict after re-check: PASS.** The one failed criterion now holds; the other criteria were unchanged by the fix. On the reviewer note about the CHANGELOG: an operator giving an app a broad limit is the intended design (spec section 2, out of scope), not an unfixed weakness, so the entry keeps to what this change does (security rule of 16 Dec: no unfixed weakness in public text).
