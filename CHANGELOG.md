# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Releases — a docs-only change no longer publishes a container image (2026-12-24)

- A push to `main` that changes only `*.md` files and `docs/` publishes nothing to Docker Hub. Code changes and `v*` release tags publish as before.

### Docs — the Python SDK and demos are back (2026-12-24)

- The README and `docs/` point to the Python SDK again (`agentwrit` 0.4.0, built for key-bound tokens) and to its two demos, and no longer call them on hold.
- `docs/python-sdk.md` is now a short page: install, one example, and links to the SDK's own guides, in place of the 0.3.0 reference.

### Security — somebody outside can check the audit log (2026-12-24)

- **The recipe in the docs was wrong.** Anyone who followed it got a mismatch on a log nobody had changed, and the Python example stopped with an error at the first event. If you built a check from `docs/common-tasks.md`, replace it.
- New command `awrit audit export`: the whole audit log as one JSON document, with one sign-in. If it fails halfway, the exit code is 1 and the output is not a complete document.
- New script `scripts/check_audit_log.py`: checks an exported log without access to the broker. It needs only Python 3.9 or later. Exit code 0 means no problems, 1 problems, 2 that the file cannot be checked.
- Keep the last line the script prints, and give it to the next check with `--seen`. That finds a log that was rewritten or cut off, which nothing in the log alone can show. `docs/concepts.md` lists what cannot be found at all.
- `docs/common-tasks.md` also gives the rules in words, for a check of your own.
- The daily export example in `docs/awrit-reference.md` kept at most 1000 events of a day. It now uses `awrit audit export`.
- `GET /v1/audit/events` without filters no longer copies the whole log in memory for each page. Its answers are the same.

### Fixed — commits from a sandbox (2026-12-24)

- The commit hook that adds the co-author line made its temp file in a system folder that sandboxed tools cannot write to, so their commits failed. It now uses `TMPDIR`. This concerns contributors only; the broker is unchanged.

### Documentation — the docs promise only what the broker does (2026-12-23)

- **Checking tokens.** The docs no longer say that the broker publishes its public key or that it notifies other services of a revocation. A service checks a token with `POST /v1/token/validate` and compares the scopes itself, and `aud` with the value of `AA_AUDIENCE` if you set one.
- **Agent-to-agent mutual authentication** exists only as a Go package. The broker does not use it, and the docs now say so wherever it is mentioned.
- **Delegation chains** are protected by the signature on the token. The docs no longer say that the record signatures or `chain_hash` are checked on their own; the hash needs no key, so it proves nothing by itself.
- **Audit trail.** It does not cover calls to your own services, and an entry for a revocation does not hold your reason. Only values after four secret-like words are masked, not personal data in general.
- **What is recorded.** The docs no longer call the audit trail immutable or complete: it holds what the broker issues, hands on and revokes, changes to apps, and most refusals. Three event types that nothing records are gone from the lists: `resource_accessed`, `scopes_ceiling_updated` and `app_rate_limited`.
- **Hash chain.** The README, the diagram pages and the scenarios no longer promise more than the chain shows: keep the last event's `id` and `hash` outside the broker's server. A restart continues the chain, it does not rebuild it.
- **Searching the audit trail.** [The awrit reference](docs/awrit-reference.md) says what a search by task does not show, the cancel itself and access handed over from another task, and how to find both. `scope_narrowed`, `agent_denied` and `token_validated` are gone from the docs: no such events exist. The example that looks for tokens never released now follows renewals, and says that it does not cover handed-on tokens.
- **Scopes.** `*:*:*` does not mean everything, and an identifier has no levels. The multi-branch delegation example in [Scenarios](docs/scenarios.md) was refused by the broker and now works.
- **App tokens** open no data. The multi-service pattern in [Integration Patterns](docs/integration-patterns.md) used them as if they did; its example now creates launch tokens and shows the refusal over the ceiling.
- **Metrics and cleanup.** `agentwrit_active_agents` counts registrations since the start and never goes down. The metrics for request duration and clock skew are gone from the docs: they are not available yet. The broker does not mark agents that crashed.
- **The Python package `agentwrit` 0.3.0 cannot register an agent** with the current broker. The docs said it could.
- Corrected answers: creating an app answers 201; an unknown path or a wrong method answers in plain text; the startup and sign-in errors in [Troubleshooting](docs/troubleshooting.md) are the ones the broker really gives; `POST /v1/app/auth` has its own rate limit; operator and app tokens can be released too; `awrit` cannot reach a broker that asks for client certificates (`AA_TLS_MODE=mtls`).
- The docs no longer advise keeping the admin secret in a file next to your project. Fill the environment variable from your secret store.
- `awrit` signs in for each command and does not renew its token. The daily export example now covers the whole day before.
- After a 503, a call that needs a key proof needs a fresh one.
- **Restarts and failover.** The [FAQ](docs/faq.md) no longer says that agents keep working during a restart: nothing can validate a token while the broker is down, and access cannot be handed to or from an agent that registered before the restart. `SECURITY.md` no longer suggests failover behind a load balancer.
- Releasing a token twice answers 401. The docs called release idempotent.
- **With the audit check and the sign-up fixes below.** The README, the diagram page, architecture, scenarios and troubleshooting say that the broker checks the audit log at every start. The revocation table in [Concepts](docs/concepts.md) says that a cancelled task takes no new sign-ups.
- The Bash examples for single revocations stop when a call fails. The Python example finds the revocation entry again.
- The broker and `awrit` are unchanged.

### Security — no sign-up on a cancelled task (2026-12-23)

- **An agent can no longer register on a task the operator has revoked.** `POST /v1/register` answers 403 `forbidden` with `the launch token's task or the app that created it has been revoked`. Before this it answered 200, used the launch token up, and gave out a token that was refused at every use without saying why.
- The refusal does not use up the launch token, unless the revocation arrived while the registration was running. The refusal is in the audit log as `registration_policy_violation`, with the app and the revoked task, so `awrit audit events --task-id <task>` finds it.
- Only the revoked app's agents are refused. Another app's task of the same name still works. Task revocations saved before they named the app stop the name in every app, at registration too.
- The same answer is given when the operator revoked the whole app with `--level agent --target app:<app-id>`. A removed app keeps its own answer (401).
- If the revocation arrives while an agent is registering, the agent is either refused or counts as registered just before it. So a registration already in progress can still answer 200 just after the revocation has answered; its token is refused from its first use.
- **For apps:** treat this 403 as final. A revocation is not undone, so give new work a new `task_id`. `POST /v1/app/launch-tokens` is unchanged and still accepts a revoked task's name.

### Security — a refused sign-up leaves no success behind (2026-12-23)

- When an app was removed or narrowed while one of its agents was signing up, the agent was refused, but the audit log also said `agent_registered` and `token_issued` with outcome `success`. The broker also kept a record of the agent and counted the token in `agentwrit_tokens_issued_total`. No token was handed out.
- A refused sign-up now leaves one `registration_policy_violation` that names the app, and nothing that says it succeeded.
- A sign-up that the broker has already accepted when the change arrives counts as made just before it, and is logged as a success. Its `agent_registered` and `token_issued` events can then come shortly after `app_deregistered` or `app_updated` in the log. If the app was removed, the removal stops that agent like all its others. If the app was narrowed, the agent is held to the new limit at its next renewal or hand-off, like the app's other running agents; to stop it at once, revoke it by its ID.
- What callers send, the answers to refused sign-ups, and the events of a successful one are unchanged. Events saved before upgrading are not changed.

### Security — the broker checks its audit log at every start (2026-12-23)

- At every start, before it serves, the broker goes through the whole saved audit log and looks for events that were changed or removed. Before this, it showed whatever was in the database file as true.
- **If something is wrong, it keeps serving and says so** until the log is replaced: `GET /v1/health` answers `degraded` (HTTP 200) with the number in the new field `audit_integrity_problems`, the new gauge `agentwrit_audit_integrity_problems` has the same number, the broker log says what it found and where first, and each start adds one `audit_log_check_failed` event.
- **A monitor may alert after the upgrade** if the log was changed before. `docs/troubleshooting.md` says what to do, and how to recognize the one harmless cause: a seal that no longer fits after going back to v1.0.0 on a log with gaps.
- `degraded` now has two reasons. `audit_unsaved_events` above 0 still means that events cannot be saved.
- Gaps that early versions left when a save failed are logged as a warning and not counted. Health stays `ok`.
- The broker log now holds the number of saved events and the last one's `id` and `hash` at every start and clean stop. Send it to another machine: it shows changes that no check of the log alone can find.
- An event with a time, number or `id` that cannot be read no longer stops the broker from starting or from saving new events, and neither does a missing value or a number far too high. The broker reports the event if it no longer says what was written.
- An event the database accepts without adding it, for example because of a trigger, now counts in `audit_unsaved_events` and is tried again.
- The start takes about 0.6 seconds longer for a million events.
- SECURITY.md and the docs no longer call the audit log immutable or tamper-proof. It is tamper-evident, and `docs/concepts.md` lists what cannot be detected.

### Security — a lowered app limit also binds agents already running (2026-12-23)

- **When an agent renews its token or hands access on, the broker now checks the app's limit as it is at that moment.** Before this, only new agents were held to a limit lowered with `awrit app update`.
- **Permissions:** a token that holds more than the app's current scope ceiling is not renewed (403 `scope_violation`, "the token's scope exceeds the app's current limit; register again"). An agent can hand on only what is inside the ceiling (403 `scope_violation`, "delegated scope exceeds the app's current limit"). The agent registers again within the new limit.
- **Lifetime:** a renewed or handed-on token is shortened to the app's current `token_ttl`, not refused. It stays that short until the agent registers again. Plan renewals from `expires_in`.
- Tokens already issued are not revoked and work until their own end. To stop an agent at once, use `awrit revoke`. If the limit is raised again before a token ends, that token renews again.
- **New answer:** renew and delegate answer 503 "the app's current limit could not be checked; retry" when the broker cannot read the app's record. Nothing has changed then; send the request again with a fresh key proof. `POST /v1/delegate` did not answer 503 before.
- Each refusal leaves one audit entry with the app, the agent, the token's ID and the reason. A refused renewal is `token_renewal_failed`. A refused hand-off is `delegation_attenuation_violation` when the scope is above the limit, and `scope_violation` when the app was removed or its record could not be read. Only an entry for scope above the limit also has what was asked for (`requested=`) and the limit (`app_limit=`). `awrit audit events` finds each entry by the agent and by `--agent-id app:<app-id>`.
- Agent tokens issued before the `app_id` claim name no app, so their renewal is not checked. They end at their session end at the latest.

### Security — an audit event's hash covers each field separately, and older events are sealed (2026-12-23)

- **If you recompute audit hashes yourself, add the new rule.** New events are hashed as one `name:length:value` line for each field, sorted by name, so an event can be read in only one way. Before this, the fields were joined with `|`, a character that values may contain. The exact text, an example to test with and the old rule are in `docs/concepts.md`, Component 5.
- Events already saved are not changed and keep their old hash. Events do not say which rule they use: try the new one, then the old one.
- **One new event after upgrading.** At its first start on a log from an earlier version the broker writes `audit_log_sealed`, which holds a hash over everything before it. Check it along with the older events: their own hashes are not enough. A new database gets no such event, and a second start adds none.
- The seal says nothing about changes made before the upgrade. Upgrade soon, and keep a copy of the log from before it if you need one.
- Unprintable characters and invalid UTF-8 are now written as escapes in every text field of an event.
- **Not changed:** the fields the API returns, the database tables, and `awrit`.
- **Going back to an older broker works, except to v1.0.0 on a log with gaps.** The older broker writes events under the old rule again, and the next upgrade adds another `audit_log_sealed`.
- **v1.0.0 on a log with gaps:** it numbers new events by counting the saved ones. Some then get numbers in front of the seal, so the seal stops fitting on a log nobody touched, and events whose number is already taken are not saved. The next upgrade adds a new seal that fits, and the one that does not fit stays in the log. `docs/concepts.md` says how to tell this from a change.
- `docs/concepts.md` now also says what the hashes cannot show, and to keep the last event's `id` and `hash` somewhere else.

### Security — the audit log shows the whole hand-off (2026-12-23)

- A `delegation_created` event now also says how long access was asked for (`requested_ttl=`), how long was given (`ttl=`), and the task of the giver and of the receiver (`giver_task=`, `receiver_task=`). Before this, only the caller saw that a request had been shortened.
- It also has the ID of the new token (`jti=`) and of the token it was made from (`giver_jti=`), so a handed-on token can be traced and cancelled by its ID (`awrit revoke --level token`). The tokens themselves are never in the log.
- Searching the log by agent (`awrit audit events --agent-id`, `agent_id=`) now finds the hand-offs that agent gave as well as those it received. This also works for hand-offs already in the log.
- When a revoked token is used and a cancelled task covers it, the `token_revoked_access` event names every such task (`canceled_tasks=[…]`), and searching by that task (`--task-id`, `task_id=`) finds it. Before this, a try with handed-on access was found only under the task that started the chain. Tries already in the log do not have the list.
- A hand-off refused because the giver's token had run out is recorded as `token_auth_failed`, like any other expired token, no longer as `scope_violation`. The caller still gets the same 403.
- The new text is added at the end of `detail`. There is still one event per hand-off and per try, filed under the same agent and task as before, and callers of the broker see no change. A script that compares a whole `detail` text, or that counts events by agent or task, needs to expect the additions.

### Security — refusals are recorded, with a name (2026-12-23)

- **App registrations and changes that the broker refuses are now in the audit log.** `awrit app register` leaves `app_registration_denied` and `awrit app update` leaves `app_update_denied`, with the operator, the app and the reason. Before this, a refused try, such as giving an app an operator permission, left no trace.
- **A refused agent sign-up names the app that invited the agent.** `registration_policy_violation` now has `agent_id` `app:<app_id>`, and its detail always ends with `app_id=`. `agent_id` was empty before, and two of the refusals did not name the app anywhere.
- More sign-up refusals are recorded the same way when the launch token is good: a missing field, and a nonce, key or signature that is not accepted. A used launch token sent with a field missing is now recorded as `launch_token_reused`.
- `POST /v1/app/launch-tokens` now also records `launch_token_denied` for a malformed body and for an app that has no record or cannot be looked up.
- `awrit audit events --agent-id app:<app-id>` shows these refusals for one app.
- **Not recorded, on purpose:** sign-ups that are malformed JSON, or whose launch token the broker does not know or expired unused.
- What callers send and the answers they get are unchanged. **Alerts:** rules that match an empty `agent_id`, or the full text of `registration_policy_violation`, need updating. There are now 29 event types.

### Security — a renewal names the token it replaced (2026-12-23)

- The `token_renewed` audit event now ends with `old_jti=`, the ID of the token that was replaced. Together with `jti=` in `token_issued` and `new_jti=`, an operator can follow an agent from registration through every renewal with `awrit audit events` alone. Before this, the log showed which session a renewal belonged to but not which token it replaced.
- A refused renewal now names the token that was tried: `jti=` in `token_renewal_failed`, `key_proof_failed`, `token_revoked_access`, and `token_auth_failed` for a wrong authorization scheme or audience. The last three name it on every route, not only at renewal.
- A token that fails the signature or format check is still not named, because its ID is only what the caller says. An expired token is not named either.
- **Changed text:** `token_renewal_failed` now has ` | ` instead of `: ` between the owner and the reason (`token renewal failed for agent=<id> | <reason> jti=<token ID>`). Before this, the reason was masked when the app, task or orchestrator name held a word such as `secret` or `password`.
- The log holds token IDs, never tokens. Event names, the other existing text and the order of the existing fields are unchanged, and so are all answers to callers. Anything that matches a whole `detail` text exactly needs to expect the added IDs.
- Events already saved are not changed, so renewals made before upgrading do not name the old token.

### Tests — the revoked-token stories prove the revocation again (2026-12-23)

- Three stories in `tests/revoked-token/` (S1, S7, S9) still expected answers from before agent tokens needed a key proof. They now show the token working with a valid proof, revoke it, and check that the revocation is what stops it.
- `live.sh` has `up` and `down`, and `down` removes only what the test made. The broker and `awrit` are unchanged.

### Documentation — what limits a token, and what a cancel answers (2026-12-23)

- The README and guides no longer say that a token is limited to one task. A token is limited by its permissions and its lifetime. [Concepts](docs/concepts.md#what-limits-a-token) says what a stolen agent token opens, with and without the agent's key.
- The guides now warn that a revocation with a mistyped name also answers 200, because only the app of a task revocation is checked. [Common Tasks](docs/common-tasks.md#check-that-a-cancel-hit-the-right-agent) shows how to look the name up first and how to see that the agent was stopped.
- Corrected answers: `POST /v1/revoke` never answers 409, and its `count` is always 1. A handed-on token can never be renewed, not even by its receiver. The OpenAPI file lists the 404 of `POST /v1/delegate`.
- The incident example in Bash stops when a call fails, and limits the whole app only when `RESTRICT_APP="yes"` is set. The Python example no longer fails on audit events that name no agent.
- The broker and `awrit` are unchanged.

### Security — cancelling a task names the app (2026-12-23)

- **Breaking for operators: a `task` revocation must name the app.** Use `awrit revoke --level task --app <app-id> --target <task>`, or add `app_id` to `POST /v1/revoke`. Without it the answer is 400 and nothing is cancelled, so update scripts and runbooks before you need them. `awrit app list` shows the IDs.
- Only the named app's agents on that task stop, with what they were handed and what they handed on. Apps choose their own task names. Before this, a task revocation also stopped every other app's agents that used the same name.
- `app_id` is refused with 400 at the other levels, which are otherwise unchanged. An app the broker never had answers 404 and nothing is cancelled. A removed app is accepted.
- The answer, the audit event (`app_id=`) and the `awrit` table (APP column) name the app.
- **Task revocations made before upgrading** name no app and keep stopping that task name in every app.
- **Agent tokens issued before the `app_id` claim** do not say whose they are. Any app's revocation of their task name stops them. They end at their session end at the latest.
- **Going back to an older broker:** it ignores task revocations made after upgrading, so repeat them there. A new `awrit` with an older broker still revokes the task in every app; the APP column is then empty.

### Security — cancelling a task also stops access handed on to its agents (2026-12-23)

- A `task` revocation now also cancels every token whose access passed through an agent of that task, as giver or receiver, at any depth, at once and also after a restart. Before this, a token handed on by delegation followed only the task of the agent that started the chain.
- **A task can lose a helper.** If an agent of task A handed access to an agent of task B, revoking task B ends that help. Task A's own agents keep working and can hand the work to another agent.
- `POST /v1/delegate` refuses a receiving agent that is revoked, or whose task is, with 403 `forbidden` and `the receiving agent, its task or the access being handed on has been revoked`. The refusal is audited as `scope_violation`. Before this, handing access to a revoked agent answered 200 with a token that never worked.
- Task revocations saved, and tokens issued, before upgrading follow the same rule after it. Tokens, `awrit revoke` and `POST /v1/revoke` are unchanged.

### Security — removing an app or revoking works while the broker is busy (2026-12-23)

- `awrit app remove` and `awrit revoke` no longer fail with 500 or 503 because the broker is busy with other requests. Before this, removing an app whose agents were busy could take many tries, and nothing was stopped until one worked. Renewals, releases, sign-ins and registrations no longer fail for that reason either.
- The broker now uses one database connection, and its requests are served in the order they came instead of refusing each other. A request waits at most 2 seconds for its turn, then fails as before. That happens when a write hangs, or when more work is waiting than the disk can do in 2 seconds. A write that hangs once it has started still has no time limit, and a renewal or release queued behind such a write waits as long as it does, as before.
- Checking a token no longer waits while another token's revocation is being saved. A token whose own renewal or release is waiting to be saved is not accepted until the outcome is known.
- If several copies of one renewal arrive at the same moment, exactly one gets a new token. The others answer 401 like any revoked token, and each is recorded as `token_revoked_access`. The same goes for a renewal whose token the operator revokes while it is being saved.
- **Not changed:** what callers send, the status codes, and the database file. If another program holds the database file, a revocation still answers 503 at once; repeat it until it succeeds.
- `agentwrit_db_errors_total` has a new `operation` value, `wait_for_connection`, for requests that gave up waiting.

### Security — removing an app also stops its agents (2026-12-23)

- Removing an app now stops every agent it registered and everything those agents handed on by delegation, at once and also after a restart. Their tokens answer 401 and validate as not valid. Before this, they kept working until their session ended.
- **Work in progress stops** when its app is removed. Other apps' agents are not affected.
- Agent tokens carry a new `app_id` claim naming the app, kept through renewal and delegation. `POST /v1/token/validate` returns it, so services can see it. Callers send nothing new.
- An `agent` revocation with the target `app:<app_id>` now reaches that app's agents too, not only the app's own tokens.
- **Limit:** agent tokens issued before upgrading do not name their app, so removing the app does not stop them. They end at their session end at the latest (`AA_MAX_SESSION_TTL`, 1 hour by default). To stop one sooner, revoke the agent by its ID.
- `awrit revoke --level token` prints a reminder on stderr that only that one token was stopped, that tokens handed on from it keep working, and that `--level agent` stops an agent and everything it handed on. `--json` output is unchanged. What a `token` revocation does is unchanged.

### Security — every permission in an audit event can be read (2026-12-23)

- A list of permissions in an audit event's `detail` is now stored as written when every entry is a well-formed `action:resource:identifier`, whatever a permission is named. A name holding a word such as `secret` or `password` no longer hides the permissions that follow it.
- This also means such a permission is no longer masked itself. Do not put passwords or keys inside permissions.
- Lists holding anything else, single values and other text are masked as before. Events already saved are not changed.

### Security — text a caller chooses is set apart in audit events (2026-12-23)

- Names, permissions, client ids, revoke targets, delegation targets and request paths in an audit event's `detail` are now quoted unless they hold only letters, digits and `. _ - : / * @` (and do not end in `:`). Ordinary values read as before.
- Unprintable characters and invalid UTF-8 in an event's text fields are written as escapes.
- A word such as `secret` inside a caller's value is masked to the end of that value or list, and no longer removes the fields the broker writes after it. In other text the earlier rule is unchanged.
- `awrit audit events` quotes an agent id that is not plain and escapes unprintable characters in the table. `--json` output and filters are unchanged.
- Events already saved are not changed, and their hashes are unaffected. Anything that matches on the exact `detail` text of a value with spaces or other punctuation needs to expect the quotes.

### Security — audit events that cannot be saved are no longer dropped (2026-12-23)

- An audit event whose database write fails is now held in memory and retried, oldest first, so the saved trail no longer gets a gap. Requests are not refused.
- `GET /v1/health` has a new `audit_unsaved_events` field, and `status` is `degraded` (HTTP 200) while it is above 0. New gauge `agentwrit_audit_unsaved_events`.
- Events still unsaved when the broker stops are lost. A normal shutdown logs how many.
- On shutdown, requests in progress now get 6 seconds to finish (was 10), so the whole shutdown, including a last attempt to save held events, ends inside 8 seconds.
- After a restart, numbering continues from the last saved event, so a database that already has a gap stops refusing new events. The old gap stays.

### Security — a chain cancel also stops the agent at the root (2026-12-23)

- A `chain` revocation now also cancels the named agent's own token, not only the tokens handed down from it.
- If the named agent is in the middle of a delegation chain, this cancels its own registration token and what it handed on from it, not what it was handed or passed on from that. Use `agent` level for those.
- Chain revocations saved before upgrading apply the same way after it.

### Security — cancelling an agent also stops what it handed on (2026-12-23)

- An `agent` revocation now also cancels every token handed on through that agent by delegation, at any depth. Tokens held by agents above it in the chain keep working.
- Agent revocations saved before upgrading apply the same way after it.
- A `token` revocation still cancels that one token only.

### Security — delegation stays inside one app (2026-12-23)

- `POST /v1/delegate` refuses a receiver from another app with the same 404 as an unknown agent; the audit log records the reason.
- After a broker restart, an agent registered before it can no longer delegate. It registers again.

### Security — a narrowed app limit reaches launch tokens already made (2026-12-23)

- `/v1/register` checks the request against the creating app's current scope limit, and refuses with 403 `scope_violation` without using up the launch token.
- An app `token_ttl` lowered after a launch token was made also shortens that agent's token.
- Agents already registered are not affected by this change. A later one covers them: see "a lowered app limit also binds agents already running" above.

### Security — removing an app now cuts it off (2026-12-23)

- Removing an app revokes every token it holds, so they answer 401 and validate as not valid, also after a restart.
- Launch tokens the app created but no agent has used are refused at `/v1/register` (401), and the launch-token route refuses a removed app.
- `DELETE /v1/admin/apps/{id}` answers 503 `revocation_not_saved` if the cancel could not be saved; send it again.
- Agents the app already registered keep their sessions. (Changed the same day: see "removing an app also stops its agents" above.)
- Apps removed before upgrading are not revoked by the upgrade: their old token can create nothing, but still validates until it expires. Remove the app again to revoke it.

### Security (breaking) — the app names an agent's orchestrator and task, not the agent (2026-12-23)

- `POST /v1/app/launch-tokens` now requires `orch_id` and `task_id` (1 to 128 letters, digits, dot, dash or underscore), otherwise 400.
- `POST /v1/register` no longer needs them. The agent's ID, token and audit entries carry the launch token's names. A different value is refused with 403 `name_mismatch`, and the launch token stays usable.
- The `launch_token_issued` audit entry now records both names.
- **What to change:** send both names when creating a launch token; stop sending them at registration (or send the same ones).

### Security (breaking) — services must pass the agent's key proof to `validate`; agent tokens use `Authorization: DPoP`

- `POST /v1/token/validate` now reports an agent token (one with `cnf.jkt`) as valid only together with the agent's own proof. A service sends `token`, plus `proof` (the `DPoP` header it received), `method` and `url` (the request it served, `url` built from the service's own configured address). Without a passing proof the answer is `"valid": false` with `"error_code": "invalid_key_proof"`, and the audit trail records `key_proof_failed`. App and operator tokens validate as before.
- Agent tokens travel as `Authorization: DPoP <token>` on every route; app and operator tokens stay `Bearer`. The wrong scheme answers `401` "invalid authorization scheme" and is audited as `token_auth_failed`, not `key_proof_failed`. `awrit token release` on a key-bound agent token now gets this answer; keep using `awrit revoke --level token`.
- Proofs are now compared on the whole address (scheme, host, port, path), not the path alone. New setting `AA_PUBLIC_URL`: the address agents use to reach the broker. Unset, only a loopback host (`localhost`, `127.0.0.1`, `::1`) with the broker's own scheme (`https` when `AA_TLS_MODE` is `tls` or `mtls`, else `http`) and its listen port `AA_PORT` (default 8080) is accepted, and the broker warns at startup. **Set it if agents reach the broker by a service name, a domain, a remapped port (`AA_HOST_PORT` other than 8080) or through a proxy**, or their renew, release and delegate calls are refused. Once it is set, only that one address works: `localhost` is then refused. An unusable value stops the broker.
- A proof works once: if a gateway and a backend both validate the same request, the second is refused as a replay.
- There is no switch to turn the check off.
- **Breaking for services:** update the validate call to pass the proof. A service that only checks token signatures itself is not covered.
- **Breaking for agents:** send a proof to every service you call, not only to the broker. The SDKs that are on hold send no proofs.
- A service that receives a proof cannot use it on the broker, because it names the service's address. See `docs/api.md`, "Key proof limits".

### Fixed — a revoked token is refused the same way everywhere, and the audit log names whose it was (#97, ADR 023)

- A revoked token on any authenticated route now gets `401` `"token verification failed"`, the same answer as any bad token (some clients may expect the `403` the docs described).
- The audit log records `token_revoked_access` with the token's subject, task and orchestrator, instead of an unnamed `token_auth_failed`.
- `awrit token release` on a token that is no longer active prints "nothing to release" and exits 0. Every other error still exits non-zero.
- A retried release or renew also raises `token_revoked_access`, so check the path and timing before treating it as theft. `awrit` cannot tell an inactive token from one another broker issued.

### Docs — Python SDK and demos marked on hold; no links to the private SDK repo (2026-12-17)

- `docs/python-sdk.md` and `docs/demos.md` carry an "on hold" note: the SDK and its demos are being reworked for key proofs, and the published 0.3.0 cannot renew, release or delegate. The install command and demo run steps are removed from those pages.
- `docs/faq.md`, `docs/README.md`, `docs/scenarios.md`, `docs/agentwrit-explained.md` and `docs/getting-started-user.md` no longer call the SDK or demos "live" and no longer link `agentwrit-python`, which is private.

### Docs — blueprint links point at v1.4 (2026-12-17)

- `docs/concepts.md`, `docs/faq.md` and the title of `docs/implementation-map.md` now name Ephemeral Agent Credentialing v1.4 (Technical Edition, same 8 components) instead of v1.3.

### Dev guard — no commits on, or direct pushes to, develop and main (2026-12-17)

- `.githooks/pre-commit` refuses a commit while `develop` or `main` is checked out and says to move the work to a branch cut from `develop`.
- `.githooks/pre-push` refuses a push that would update or delete `develop` or `main` on any remote: they change only by pull request. Pushing and deleting ordinary branches is unchanged.
- Both run only where `core.hooksPath` is `.githooks`, and `--no-verify` skips them; GitHub's branch protection is the real lock. Stories: `tests/protect-develop-main/`.

### CI — docs-only changes skip the code checks; docs branches carry docs only (2026-12-17)

- A new first CI job, `changes`, looks at which files a PR or push changes. If every changed file is a `*.md` file or sits under `docs/`, the build, vet, lint, format, unit tests, race tests, gosec, govulncheck, go-mod-verify, Docker build, smoke test and SBOM jobs are skipped. Any other file (Go code, including a comment change; scripts; `.github/`; `Dockerfile`; `go.mod`) runs the full set. A brand-new branch push or a diff CI cannot read also runs the full set.
- The cheap guards still run on docs-only changes: contamination, no-tracked-ignored, gate-parity, changelog and dependency review. `gates-passed` treats skipped jobs as passed.
- A branch named `docs/*` that changes anything besides docs fails CI: docs work and code work never share a docs branch.

### Docs — README points at blueprint v1.4; Python SDK and demos on hold (2026-12-17)

- The README now links the Ephemeral Agent Credentialing v1.4 pattern (Technical Edition, same 8 components) and its v1.4 Executive Edition, instead of v1.3.
- The Python SDK and its demos (including MedAssist AI) are on hold while they are reworked for key proofs, and the README no longer links to them. The published SDK 0.3.0 can still register agents, but the broker refuses its renew, release and delegate calls (see the entry below). *(No longer true, 2026-12-23: a launch token now needs `orch_id` and `task_id`, which 0.3.0 does not send, so it cannot register an agent either.)* Use the REST API meanwhile; the README links the getting-started walkthrough, how to build a key proof, and a Python example that signs the proof.
- The README's top note no longer says the SDK is stable and in daily use.

### Security (breaking) — renewing, releasing or handing on an agent token needs the agent's own key (2026-12-16)

- Agent tokens now name the key the agent registered with: `cnf.jkt`, the RFC 7638 thumbprint of the agent's Ed25519 public key. `POST /v1/token/validate` shows it in the claims. A delegated token names the receiving agent's key, not the giver's. Operator and app tokens carry no `cnf`.
- `POST /v1/token/renew`, `POST /v1/token/release` and `POST /v1/delegate` now need, beside the unchanged `Authorization: Bearer` header, a proof signed with that key in a `DPoP` header (RFC 9449 format, Ed25519 only). Before, the token alone was enough, so a copy of an agent's token could renew it, release it or hand it on. Now a copied token cannot be renewed, released or handed on without the agent's key, except agent tokens issued before this change (see "Breaking on upgrade" below).
- A missing or invalid proof is refused with `401` (`error_code` `invalid_key_proof`, detail "proof of the agent's key is missing or invalid") and the header `WWW-Authenticate: DPoP error="invalid_dpop_proof"`. The token is not cancelled or changed.
- A proof works once, for one token, on one route (method and path), for 30 seconds (and at most 5 seconds ahead of the broker's clock). The path is compared, not the host, so a broker behind a proxy works.
- Limits: used proofs are remembered in memory, per broker process; the list is cleared at a restart and not shared between broker instances. The proof does not cover the request body (on delegate, the receiver and scope in the body are not signed). A proof obtained together with its token can be used once within its 30 seconds, so never log the `DPoP` header. See `docs/api.md`, "Key proof limits".
- Each refusal is recorded in the audit trail as the new event `key_proof_failed` (outcome `denied`), with the route and a one-word reason; it never holds the token, the proof or the key. The broker now has 27 audit event types (was 26).
- **Breaking for clients:** an agent must keep the private key it registered with and send a fresh proof on these three calls. The published Python SDK 0.3.0 does not send it yet, so its `renew()`, `release()` and `delegate()` are refused until the SDK is updated.
- **Breaking on upgrade:** agent tokens issued before this change name no key. They cannot be renewed (`401` "token renewal failed"; register again), but they can still be released or delegated without a proof until they expire.
- **Breaking for operators:** `awrit token release` cannot release a key-bound agent token (it holds no agent key). Use `awrit revoke --level token --target <jti>` instead.
- Clocks of agents and broker must agree within about 30 seconds.
- `POST /v1/register` now refuses a small set of degenerate Ed25519 public keys that cannot back a real key binding, with the same `401` "invalid Ed25519 public key" as any other bad key. Keys made by a normal Ed25519 key generator are never affected.

### Security (breaking) — a launch token cannot ask for an agent token longer than its app's `token_ttl` (2026-12-16)

- `POST /v1/app/launch-tokens` now refuses a `max_ttl` above the app's `token_ttl` with `400` (`invalid_request`, "max_ttl must be between 1 and T seconds (the app's token_ttl)"). Before, the two were never compared, so an app set to 60-second tokens could give its agents day-long ones. Nothing is shortened silently: the request is refused, nothing is created, and the refusal is recorded as `launch_token_denied`, outcome `denied`.
- An explicit `max_ttl` of `0` or less is now refused the same way instead of being treated as the default.
- An omitted `max_ttl` is still 300 seconds, cut to the app's `token_ttl` when that is lower.
- The limit is read on every request, so lowering an app's `token_ttl` applies to its next launch token. Agents already registered are covered by a later change: see "a lowered app limit also binds agents already running" above.
- `token_ttl` therefore now means two things: how long the app's own token lasts, and the longest agent token the app can create.
- An app whose stored `token_ttl` is `0` or less (only possible with an out-of-range `AA_APP_TOKEN_TTL`) is refused every launch token until the operator sets a value.
- **Breaking:** any `max_ttl` above the app's `token_ttl` is now refused, whatever the limit (an app on the default 1800 that asks for 3600 gets `400`), so send less or have the operator raise `token_ttl`. In particular an app with `token_ttl` below 300 that sends `max_ttl: 300` gets `400`. The Python SDK sends `max_ttl=300` by default, so such apps must pass a smaller `max_ttl`, or the operator must raise `token_ttl`.

### Security (breaking) — every agent session has a hard end, 1 hour by default (2026-12-16)

- Registration now starts a session. The agent's token carries a session ID (`sid`, the same on every renewal) and a signed session end (`session_exp`, Unix seconds): registration time + `AA_MAX_SESSION_TTL`. Before, renewal had no overall end.
- No agent token ends after its session end. A first token longer than the session is shortened (`POST /v1/register` returns the real `expires_in`), and a renewal near the end gets a shorter token. Once the token already ends at `session_exp`, `POST /v1/token/renew` answers `403` (`forbidden`, "session limit reached; register again"); the token is not cancelled and works until `session_exp`. To continue, the agent's app creates a new launch token and the agent registers again, which starts a new session.
- The end is written into the signed token and nothing is stored, so restarting the broker or changing the setting does not move the end of a session that already exists.
- New setting `AA_MAX_SESSION_TTL`: whole seconds from `1` to `2592000` (30 days), default `3600`. Unset or empty means `3600`. Any other value (`0`, `-1`, `abc`, `1h`, spaces, a sign, more than 30 days) stops the broker at start with `FATAL: AA_MAX_SESSION_TTL must be a whole number of seconds greater than 0 and at most 2592000 (got "…")`. `docker-compose.yml` passes it through.
- Audit: a refused renewal is recorded as `token_renewal_failed`, outcome `denied` ("session limit reached", or "token has no session (issued before the session limit)"). `token_issued` and `token_renewed` details now include `sid=…`, and the `token_issued` detail's `ttl=` is the token's real lifetime.
- `POST /v1/token/validate` returns `sid` and `session_exp` in the claims of agent tokens. Operator, app and delegated tokens carry neither and are unchanged.
- **Breaking:** an agent that keeps renewing must handle `403` at the session end by registering again with a new launch token. Launch tokens with `max_ttl` above the session limit give shorter tokens than before. Agent tokens issued before this upgrade have no session end and cannot be renewed: renewal answers `401` ("token renewal failed"); they are not cancelled and work until their own end, then the agent registers again.

### Security — a reused launch token is recorded in the audit trail (2026-12-16)

- When a launch token that was already used is presented again at `POST /v1/register`, the broker now records a new audit event, `launch_token_reused`, outcome `denied`. Before, the attempt was refused but left no trace, so a leaked launch token being tried went unseen. This covers a second use within the launch token's 30 seconds, a use after it expired, and every loser when several registrations race with one launch token.
- The entry's detail names the app the launch token belonged to and when it was first used (`launch token reuse refused app_id=… first_used_at=… suppressed=…`). It never holds the launch token or any text sent by the caller; agent, task and orchestration fields are empty.
- The first reuse of a launch token is always recorded. After that, at most one entry per launch token per 60 seconds; its `suppressed` value counts the reuses not recorded since the previous entry. So one copied launch token sent over and over cannot fill the audit trail, and it never hides the reuse of another launch token.
- Not recorded: a launch token that was never valid, or one that expired without being used. Launch tokens are kept in memory only, so after a broker restart an old launch token is unknown and its reuse is not recorded.
- New metric `agentwrit_launch_token_reuse_attempts_total` (no labels) rises on every attempt to use a launch token again, whether or not it was recorded in the audit trail. Alert on it. `agentwrit_audit_events_total{event_type="launch_token_reused"}` counts audit entries, so it rises on the first reuse of each launch token and then at most once a minute per launch token; reuses in the last minute appear in the audit trail only if another reuse of that launch token follows.
- Unchanged: the answer to the caller (same status and text). Event types: 25 → 26. Find the entries with `awrit audit events --event-type launch_token_reused`.

### Security (breaking) — a launch token lives at most 30 seconds and works once (2026-12-16)

- `POST /v1/app/launch-tokens` now refuses a `ttl` outside 1 to 30 seconds with `400` (`invalid_request`, "ttl must be between 1 and 30 seconds"), and `single_use: false` with `400` (`invalid_request`, "launch tokens are single use; single_use:false is not allowed"). Before, an app could create a launch token that lived for a year and registered any number of agents, so a leaked launch token let anyone keep adding agents to that app until it expired. Nothing is shortened silently: the request is refused and nothing is created. Each refusal is recorded as `launch_token_denied`, outcome `denied`.
- Omitting `ttl` still gives 30 seconds, and omitting `single_use` (or sending `true`) still gives a single-use token. An explicit `ttl` of `0` or less is now refused instead of being treated as the default.
- Agent registration (`POST /v1/register`) now consumes every launch token on success, whatever single-use flag it was stored with.
- Unchanged: `max_ttl` (the agent token's lifetime ceiling), the scope checks, and the response shape.
- **Breaking:** create one launch token per agent, right before that agent registers, with `ttl` of 30 or less. Clients that sent a longer `ttl` or `single_use: false` (earlier docs suggested it for orchestrators) get `400`. Launch tokens live only in memory, so any created before the upgrade are gone after the restart.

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

### Security — Go toolchain 1.26.11 → 1.26.12 clears GO-2026-7049, GO-2026-7051, GO-2026-7052 (2026-12-16)

- Bumped the `go.mod` toolchain `go1.26.11` → `go1.26.12` and the Dockerfile builder image `golang:1.26.11-alpine` → `golang:1.26.12-alpine` (digest-pinned). Clears three `net/http` standard-library vulnerabilities that `govulncheck` reports as reachable from the broker and `awrit`: excessive CPU on HTTP/2 trailers (GO-2026-7052), excessive CPU in IDNA processing (GO-2026-7051), and an HTTPS-proxy HTTP/2 connection pooled under the target authority (GO-2026-7049); all fixed in go1.26.12. The `go` language directive stays `1.25.0` (#102).

### Security — only agent tokens can be renewed (2026-12-15)

- `POST /v1/token/renew` now refuses every token whose owner is not an agent with `403` (`forbidden`, "only agent tokens can be renewed"). Before, operator (admin) and app tokens were renewed too, so a stolen operator or app token could be kept alive forever by renewing it before it expired.
- The refused token is not cancelled, and no new token is issued. The audit log records `token_renewal_failed`, outcome `denied`, naming the owner. Agent tokens, including delegated ones, renew as before.
- **Breaking for callers that renewed operator or app tokens:** sign in again (`POST /v1/admin/auth`, `POST /v1/app/auth`) when the token runs out. `awrit` and the Python SDK already do.

### Security — Go toolchain 1.26.10 → 1.26.11 clears GO-2026-6859 (2026-12-06)

- Bumped the `go.mod` toolchain `go1.26.10` → `go1.26.11` and the Dockerfile builder image `golang:1.26.10-alpine` → `golang:1.26.11-alpine` (digest-pinned). Clears GO-2026-6859 (an HTTP/1 server crash from a header race in `net/http`'s `MaxBytesReader`), which `govulncheck` reports as reachable from the broker; fixed in go1.26.11. The `go` language directive stays `1.25.0`.

### Security — a cancellation that cannot be saved is no longer reported as done (2026-12-03)

- `POST /v1/revoke`, `POST /v1/token/release` and `POST /v1/token/renew` now answer `503` (`service_unavailable`, "cancellation was not saved; retry") when the broker cannot write the cancellation to its database. Before, cancel answered 200 and release answered 204 while the cancellation existed only in memory, so a broker restart brought the token back; renew carried on and issued a new token.
- Cancel still blocks the token in memory until the next restart, and a retry makes it permanent. Release and renew save first: if the save fails the presented token stays valid so the caller can retry. When the save works, the answers are unchanged (200, 204, 200).
- **Breaking for callers that assumed these routes never fail:** handle 503 by retrying.
- Not changed here: a lost audit entry when the database is locked, two simultaneous renewals, and a renewal whose new token fails to issue after the cancel was saved.

### Fixed — pre-push refusal message gives steps that work (2026-11-04)

- When `.githooks/pre-push` refused a push, it advised `git reset HEAD <path>` to "remove from commit". That only unstages a file and leaves it in the commit, so following it got the push refused again. The message now says: untrack the file with `git rm --cached <path>`, then amend the latest commit, or `git reset --soft HEAD~1` if that commit held only private files. For an older commit, it says to rewrite that commit before pushing (#95). Live story S11 in `tests/pre-push-guard/` proves the steps work as printed.

### Fixed — pre-push hook now actually checks pushes (2026-11-04)

- `.githooks/pre-push` (added in #92) read git's push input split on tabs, but git separates the fields with spaces. The commit fields were empty, the comparison failed silently, and every push was allowed, including force-added private files. It now reads the fields with git's default whitespace split (#93).
- Added `tests/pre-push-guard/`: live stories and evidence for both git hooks. The run proves that private files are refused at commit (pre-commit) and at push (pre-push), and that `git add .` and `git commit -a` leave them out. It also documents two gaps that need follow-up: `--no-verify` skips both hooks, and a clone without `core.hooksPath = .githooks` has no protection.

### Security — Go toolchain 1.26.9 → 1.26.10 clears GO-2026-6809 (2026-10-27)

- Bumped `go.mod` toolchain `go1.26.9` → `go1.26.10` and the Dockerfile builder image `golang:1.26.9-alpine` → `golang:1.26.10-alpine` (digest-pinned). Clears GO-2026-6809 (`crypto/x509` did not distrust compromised intermediate certificates), reachable from the broker via `x509.Certificate.Verify`; fixed in go1.26.10. The `go` language directive stays `1.25.0`.

### Security — Go toolchain 1.25 → 1.26.9 clears 9 stdlib advisories (2026-10-13)

- Bumped `go.mod` toolchain `go1.25.11` → `go1.26.9`, the Dockerfile builder image `golang:1.25-alpine` → `golang:1.26.9-alpine` (digest-pinned). Clears 9 reachable Go stdlib advisories flagged by govulncheck in `net/http`, `net/textproto`, and `crypto/tls` (GO-2026-6603, -6605, -6607, -6608, -6610, -6611, -6612, -6613, -6617), all fixed in go1.26.9. Go 1.25 is out of upstream support (go1.25.14 was the last release), so there is no 1.25 patch. The `go` language directive stays `1.25.0`.
- Cleared 3 HIGH findings from the container image scan (trivy): runtime base `alpine:3.21` re-pinned to the 3.21.8 digest with `apk --no-cache upgrade` added, bringing `libssl3`/`libcrypto3` to `3.3.7-r2` (CVE-2026-45447, CVE-2026-84782); `golang.org/x/crypto` `v0.52.0` → `v0.55.0` (CVE-2026-56854, x/crypto/ssh auth bypass — not reachable per govulncheck, but fixable findings block), pulling `golang.org/x/sys` `v0.45.0` → `v0.47.0`.

### Security — x/crypto + builder-image Go bump clears 20 HIGH image CVEs (2026-07-04)

- Bumped `golang.org/x/crypto` `v0.48.0` → `v0.52.0` (pulls `golang.org/x/sys` `v0.41.0` → `v0.45.0`; `go.mod` `go` directive `1.24.0` → `1.25.0` per x/crypto's minimum), clearing 8 HIGH CVEs in `x/crypto/ssh` (CVE-2026-39827/-39828/-39829/-39830/-39832/-39835, CVE-2026-42508, CVE-2026-46595/-46597).
- Bumped the Dockerfile builder base image `golang:1.24-alpine` → `golang:1.25-alpine` (digest-pinned, ships Go 1.25.11), clearing 12 HIGH Go stdlib CVEs across net/url, crypto/x509, crypto/tls, net, HTTP/2, net/mail, and mime (CVE-2026-25679, -27145, -32280/-32281/-32283, -33811/-33814, -39820, -39836, -42499, -42504). Root cause: official golang images set `GOTOOLCHAIN=local`, so the `toolchain go1.25.11` directive in `go.mod` (bumped 2026-06-29) was silently ignored inside Docker builds — the shipped binary was still built against the image's Go 1.24.13 stdlib. The builder tag must track the toolchain directive; a Dockerfile comment now documents the trap.
- Surfaced by a trivy image scan in CI (this pipeline has no image-level CVE gate, so these accumulated unseen). All 20 findings had upstream fixes published. The public Docker Hub image refreshes on the next release merge.

### Documentation — accuracy audit fixes (2026-06-29)

- Corrected shipped docs against current code and the live Python SDK. The Python SDK ([`agentwrit`](https://pypi.org/project/agentwrit/) v0.3.0) and both demo apps (MedAssist, Support Tickets — published Docker images) are **live**; removed all "coming soon" banners and a fabricated SDK API from `docs/demos.md` and `docs/python-sdk.md`.
- Dropped stale "enterprise module / open-core" framing (Decision 022 — one product, license is the moat) from `docs/faq.md` and `docs/design-decisions.md`.
- Fixed user-facing accuracy bugs: sanitized token-validate error shape, config-driven `iss` claim (`AA_ISSUER`), `/v1/app/auth` rate limit (10/min, burst 3), audit event count (25), `KEY=VALUE` config-file format, `evt-NNNNNN` audit IDs, app deregister status (`inactive`), `go run` → `./bin/` per project rules, and OpenAPI schema fields. Added GitHub Security Advisory as the preferred disclosure channel in `SECURITY.md`.

### Security — Go toolchain bump (2026-06-29)

- Bumped `go.mod` toolchain `go1.25.10` → `go1.25.11`, clearing two Go stdlib advisories flagged by govulncheck: `GO-2026-5039` (net/textproto) and `GO-2026-5037` (crypto/x509). CI reads `go-version-file: go.mod`, so the bump applies across all jobs.

### Security — OSSF Scorecard Tier-1 hardening (2026-05-13)

- Moved top-level write permissions to job level in `.github/workflows/codeql.yml` (`security-events: write`, `actions: read`) and `.github/workflows/release.yml` (`packages: write`, `id-token: write`). Top level keeps `contents: read` only. OSSF Scorecard Token-Permissions check expected to lift from 0 → 10.
- Pinned Docker base images by SHA digest in `Dockerfile`: `golang:1.24-alpine@sha256:8bee1901…1b7191` and `alpine:3.21@sha256:48b0309c…b7abc07d`. Tag names preserved on preceding comment lines (Dockerfile `FROM` syntax rejects trailing inline comments after `AS stage`). Rotated weekly by Dependabot's existing docker ecosystem.
- Pinned `govulncheck` install in `.github/workflows/ci.yml` by commit SHA `d1f3801` (v1.1.4) instead of `@latest`.
- Replaced the Python `cryptography` invocations in `tests/sec-l2b/integration.sh` AND `scripts/smoke/core-contract.sh` with a pure Go helper at `tests/sec-l2b/edsign/main.go` (Go stdlib `crypto/ed25519`, ~50 lines). Removed the `pip install --user cryptography` step from CI; added `actions/setup-go` to `smoke-l25` since the job now builds the helper. **The repo is now Python-free across `.github/`, `tests/sec-l2b/`, and `scripts/smoke/`.** Acceptance verified locally against live broker: `core-contract.sh` 10/10 PASS, `integration.sh` 9 PASS / 1 SKIP (HSTS-TLS) / 0 FAIL.
- Net: OSSF Scorecard Pinned-Dependencies expected to lift from 8 → 10. Overall score expected to lift from 6.2 to ~7.3.

### Fixed — remaining current-surface AgentAuth references (2026-05-13)

- Replaced stale current-surface `AgentAuth` / `agentauth` references with `AgentWrit` / `agentwrit` in CLI text, broker startup output, Go comments, Python SDK examples, config headers, contribution-policy text, and SEC-L2b setup files.
- Aligned TLS and mTLS compose overlays with `scripts/gen_test_certs.sh` by changing cert mounts from `/tmp/agentauth-certs` to `/tmp/agentwrit-certs`.
- Refreshed SEC-L2b S2/S3 evidence so recorded current runtime output uses `spiffe://agentwrit.local/...` and `urn:agentwrit:error:unauthorized`.
- Bumped the pinned Go toolchain from `go1.25.9` to `go1.25.10` so `govulncheck` no longer reports fixed standard-library vulnerabilities in CI.
- Preserved older changelog history and the CI/gates watchdog regexes that intentionally mention legacy `agentauth` strings.

### Fixed — Delegation framing aligned with non-strict subset behavior (2026-04-15)

- Comments and docs in 9 places claimed delegation enforces strict narrowing ("strict subset", "only narrow", "narrower-scoped"). The actual `authz.ScopeIsSubset` is a non-strict containment check — equal scopes pass, and same-scope delegation is a deliberate pattern (e.g., fan-out to workers carrying the parent's full authority, verified by SDK acceptance Story 8). Wording corrected across `internal/deleg/deleg_svc.go`, `internal/authz/scope.go`, `README.md`, `docs/security-topology.md`, `docs/architecture.md`, `docs/roles.md`, `docs/common-tasks.md`, `docs/integration-patterns.md`, and the `docs/diagrams/security-topology.svg` callout label. Two source-file docstrings now carry a back-reference to issue #41 explaining why this is not a strict-subset check. Closes #41.

### Added — FAQ from community feedback (2026-04-13)

- New `docs/faq.md` — real questions from practitioners evaluating AgentWrit. Covers identity vs credential exchange, OIDC (enterprise), scope model, scope drift detection (roadmap), SDK status, restart/HA behavior, demo status, and licensing.
- FAQ added to README documentation table.

### Added — Diagram documentation pages + README fix (2026-04-13)

- Token lifecycle and security topology diagrams now have dedicated markdown pages (`docs/token-lifecycle.md`, `docs/security-topology.md`) with context tables and navigation. Architecture doc links updated.
- README: fixed "Key works for everything, forever" — IAM keys don't work like that. Changed to "Key is over-permissioned and long-lived."

### Added — AgentWrit logo (2026-04-13)

- README hero image added — centered logo at `docs/diagrams/agentwrit-logo.png`.

### Fixed — Architecture component mapping + signing key documentation (2026-04-13)

- Pattern component table now maps all 8 EAC v1.3 components with correct numbering. Component 6 (Mutual Authentication) documented as present but not wired. Component 7 (Delegation) and 8 (Observability) added.
- Package count corrected (14→15) and `mutauth` added to directory layout. Clarified distinction: `mutauth` package is agent-to-agent auth (Component 6, planned); server-side mTLS transport (`AA_TLS_MODE=mtls` in `cmd/broker/serve.go`) is separate and working.
- Security Assumptions: removed false claim that "all previously issued tokens become unverifiable after restart (new signing keys)." The signing key is persistent via `internal/keystore` — tokens survive restarts. Single-broker note corrected to describe the actual split-brain risk (in-memory state, not signing keys).

### Fixed — SPDX identifier + gate + middleware diagram (2026-04-13)

- SPDX identifier corrected from `PolyForm-Internal-Use-1.0.0` to `LicenseRef-PolyForm-Internal-Use-1.0.0` across LICENSE and all 77 Go files. PolyForm Internal Use is not on the SPDX License List — `LicenseRef-` prefix is required by spec for unlisted licenses.
- CI SPDX gate now checks the exact expected identifier, not just presence of `SPDX-License-Identifier:`.
- Middleware stack diagram in `docs/architecture.md` corrected to match actual wrapping order in `cmd/broker/main.go`: `RequestID → Logging → MaxBytesBody → SecurityHeaders → mux`.

### Fixed — Architecture doc accuracy (2026-04-13)

- Corrected SQLite version in External Dependencies table (v1.35.0 → v1.46.1).
- Added missing `cobra` CLI dependency to table.
- Removed Prometheus branding from `obs` package descriptions — implementation detail, not a feature.
- Fixed "Open Source" label in token-lifecycle SVG → "Free for internal use".

### Added — SPDX headers on all Go source files (2026-04-13)

- Every `.go` file in `cmd/` and `internal/` (77 files) now carries `// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0` as the first line.
- CI `contamination` gate extended with an SPDX header check — new Go files without the header will fail the gate.

### Changed — License: AGPL-3.0 → PolyForm Internal Use 1.0.0 (2026-04-13)

- **`LICENSE`** — replaced AGPL-3.0 text with PolyForm Internal Use License 1.0.0 (source-available, permanent, no sunset). SPDX identifier: `LicenseRef-PolyForm-Internal-Use-1.0.0`. Dual-license header added for commercial-use contact path.
- **`README.md`** — license badge updated; License section rewritten with the free / paid dual-license split and the `licensing@agentwrit.com` contact line.
- **`Dockerfile`** — `org.opencontainers.image.licenses` OCI label updated from `AGPL-3.0-only` to `LicenseRef-PolyForm-Internal-Use-1.0.0`.
- **`docs/api/openapi.yaml`** — OpenAPI `info.license` block updated to reference PolyForm Internal Use 1.0.0.
- **`docs/getting-started-operator.md`** — OCI labels reference updated to match the new Dockerfile label.
- **What this means for users:**
  - **Internal business use — including by for-profit companies — remains free and unchanged.** Any individual, business, or organization may use and modify AgentWrit for their own internal operations at no cost and without contacting the author. Contractors acting on behalf of a permitted user are covered for the duration of their engagement.
  - **New restriction:** Offering AgentWrit as a hosted or managed service to third parties (paid or free), redistributing original or modified versions, reselling, or embedding AgentWrit in a product you sell now requires a commercial license. Email `licensing@agentwrit.com` with your use case.
  - **SemVer note:** this is a license change, not a behavior change. No wire-format changes. No API changes. Deployed brokers continue to run unchanged. Anyone pinning the prior AGPL-3.0 versions (`v2.0.0` and earlier) should be aware subsequent releases ship under PolyForm Internal Use 1.0.0.

### Added — Architecture diagrams + splash pages (2026-04-13)

- **`docs/diagrams/`** — 3 SVG architecture diagrams (architecture overview, token lifecycle, security topology) replacing the inline mermaid block. Built from code review — only components that exist in the codebase. No HITL, no resource server, no monitoring boxes.
- **`docs/python-sdk.md`** — splash page for the Python SDK (private repo). Shows status, code sample, and links to raw HTTP alternative.
- **`docs/demos.md`** — splash page for MedAssist AI and Support Ticket demos (ship with Python SDK).
- **`README.md`** — added Ephemeral Agent Credentialing v1.3 pattern lineage in "How it works". All private-repo links now point to splash pages instead of 404s.
- **`docs/`** — 5 doc files updated: private `agentwrit-python` links replaced with splash page links.

### Changed — README overhaul for scannability and wayfinding (2026-04-13)

- **`README.md`** — full restructure for newcomers who scan, not read:
  - Quick Start collapsed to one path (Docker Hub), 5 commands, no inline explanations. "Next steps" decision table immediately after.
  - "Why this matters" side-by-side comparison table replaces prose bullet list.
  - "How it works" simplified mermaid flow with numbered steps. Component table links to source packages.
  - API table adds "Who uses it" column so each role finds their endpoints fast.
  - Documentation section reframed as "I want to..." intent-based navigation.
  - Configuration collapsed to one essential table + link to operator guide.
  - TLS/mTLS/nginx config, cosign verification, image tag details moved to docs (not README).
  - Audit trail wording clarified: broker logs credential lifecycle events, not agent activity at the resource server.
  - Net: 169 insertions, 469 deletions — README is now a landing page, not a manual.

### Fixed — stale agentauth brand refs missed in rebrand (2026-04-13)

- **`SECURITY.md`** — contact emails `security@agentauth.dev` → `security@agentwrit.com`; all "AgentAuth" brand references → "AgentWrit".
- **`CODE_OF_CONDUCT.md`** — contact email `conduct@agentauth.dev` → `conduct@agentwrit.com`.
- **`docs/scenarios.md`**, **`docs/agentwrit-explained.md`**, **`docs/README.md`**, **`docs/getting-started-developer.md`**, **`docs/getting-started-user.md`** — 11 Python SDK links still pointing to pre-rename `agentauth-python` → `agentwrit-python`.

### Changed — README rewrite for newcomers + build-in-public banner (2026-04-12)

- **`README.md`** — significant rewrite of the top section for people who are not already familiar with the product:
  - Added a GitHub `[!IMPORTANT]` **build-in-public status banner** right under the badges: broker is stable, SDK and demo still landing, pin to `v<semver>` or `main-<sha>` for anything non-lab, issues welcome / external PRs paused.
  - Replaced the jargon-heavy hero paragraph with a plain-English "What is AgentWrit?" section that leads with the writ metaphor — narrow authority, time-limited, revocable at the source.
  - Added a new **"The problem AgentWrit solves"** section that frames the pain (long-lived API keys + prompt-injected agents = full blast radius) before introducing the solution.
  - Rewrote the **Quick Start** as a 5-minute zero-to-first-agent-token walkthrough: Docker Hub pull → admin auth → launch token → Python SDK registration. Every step explains what the command does and why you're running it.
  - Fixed 5 remaining prose references to `AgentAuth` missed in the earlier brand sweep.
  - Updated Python SDK links from `github.com/devonartis/agentauth-python` → `github.com/devonartis/agentwrit-python` after the sister repo rename.

### Changed — CONTRIBUTING.md policy rewrite (Decision 014, 2026-04-12)

- **`CONTRIBUTING.md`** — restructured to match Decision 014 (build-in-public, external PRs paused):
  - New top section "Contribution Policy (READ FIRST)" with a table of what's accepted (issues, security reports, feature requests) and what's not (external PRs of any kind). Explains why PRs are paused and lists 5-item exit criteria for reopening.
  - Deleted the "Pull Request Process" section and PR checklist (misleading given the current policy).
  - New "Filing a good Issue" section with concrete templates for bug reports and feature requests.
  - New "If you're reading this to understand the code" section — preserves dev setup / code style / testing sections as valuable for readers who want to trace behavior without submitting code.
  - Fixed `agentauth/` project tree root → `agentwrit/` and remaining prose brand references.

### Added — Docker Hub image publishing + cosign signing (TD-CI-002, 2026-04-12)

- **`.github/workflows/release.yml`** — new workflow that publishes multi-arch (`linux/amd64` + `linux/arm64`) broker images to Docker Hub on every push to `main` and on `v*` release tags. Tags produced: `latest` (tracks main), `main-<sha>` (per-commit traceability), `v<major>.<minor>.<patch>` / `v<major>.<minor>` / `v<major>` (semver releases). Builds with buildx + QEMU emulation on the hosted x86 runner; cached via `type=gha` so repeat builds are fast.
- **Cosign keyless signing** — every published image is signed with Sigstore via GitHub Actions OIDC. No long-lived signing key to rotate. Verification command published in the README and `docs/getting-started-operator.md`.
- **SLSA provenance + SBOM attestation** — `docker/build-push-action` emits provenance (`mode=max`) and SBOM alongside the image.
- **`Dockerfile`** — added OCI image labels (`org.opencontainers.image.title/description/vendor/licenses/source/url/documentation`) as bake-time defaults, plus `-trimpath` on the Go build for reproducibility. The release workflow overrides `revision`, `version`, and `created` labels at publish time via `docker/metadata-action`.
- **`README.md`** — new "Option A: Pre-built image from Docker Hub" section in Quick Start, now the recommended onboarding path ahead of source builds. Includes signature verification command.
- **`docs/getting-started-operator.md`** — restructured "Quick Start" into three deployment options (pre-built image / Docker Compose local build / native binary). Pre-built image is the new default with full pull/run/verify walkthrough and OCI-image inventory.
- **`docker-compose.yml`** — added commented-out `image: devonartis/agentwrit:latest` as an alternative to `build: .` so operators can swap without editing the compose file structurally. Also fixed stale `AA_DB_PATH` default (`agentauth.db` → `data.db`) missed in the earlier brand sweep.
- **`TECH-DEBT.md`** — TD-CI-002 marked RESOLVED with link to this branch.

**Required manual setup before first release:**
1. Docker Hub repo `devonartis/agentwrit` must exist (public)
2. Docker Hub PAT with read/write scope to `agentwrit` only
3. GitHub repo secrets: `DOCKERHUB_USERNAME` + `DOCKERHUB_TOKEN`

### Added — `main-hygiene` CI gate (2026-04-12)

- **`.github/workflows/ci.yml`** — new `main-hygiene` job greps for strip-target paths on pushes to `main`. Runs only when `github.ref == 'refs/heads/main'` so PR runs against `develop` are untouched (develop legitimately carries these files). Fails the `gates-passed` aggregator if any dev-only file slips onto `main` via a missed `strip_for_main.sh` invocation — an automated safety net on top of the existing manual strip script.
- **`scripts/gates.sh`** — mirror of the new gate in `GATES_FULL` so `scripts/test-gate-parity.sh` passes. Local invocation skips with `skip_gate` unless the current branch is `main`, since a developer running `gates.sh full` on `develop` would otherwise get a spurious failure.
- **`TECH-DEBT.md`** — TD-CI-003 (automated develop→main PR workflow) added as follow-on work.

### Fixed — Runtime rebrand alignment (2026-04-12)

- **`internal/problemdetails/problemdetails.go`** — RFC 7807 problem `type` URNs now use `urn:agentwrit:error:{errType}` instead of the former `urn:agentauth:error:{errType}` namespace, matching the published API docs.
- **`internal/obs/obs.go`** — Prometheus metric names now use the `agentwrit_` namespace. Updated the metrics test and troubleshooting/common-tasks docs so runtime output and docs agree.
- **`cmd/awrit/init_cmd.go`** — `awrit init` now writes to the same default paths the broker auto-loads (`~/.broker/config`, fallback `/etc/broker/config`). Added a unit test for the default user config path.
- **`docs/common-tasks.md`** — JWT `iss` claim text now matches the actual `AA_ISSUER` behavior, and the alert table no longer lists non-existent broker/app-auth/expired-token metrics.

### Fixed — Docs audit P1/P2 corrections (2026-04-12)

- **`docs/getting-started-user.md`** — admin auth examples used the literal `"my-secret-key-change-in-production"` while the guide starts the broker with a randomly generated `$AA_ADMIN_SECRET`. Examples now reference `$AA_ADMIN_SECRET` so the first-run path works without 401s.
- **`docs/awrit-reference.md`** — `awrit init` sample output showed `~/.agentwrit/config`; corrected to `~/.broker/config`, matching the broker's read path and the CLI default after TD-CLI-002.
- **`docs/api.md`** — JWT claims table corrected: `iss` is driven by `AA_ISSUER` (empty by default, issuer validation skipped); app token subject is `app:{internal_app_id}` not `app:{client_id}`; `aud` is driven by `AA_AUDIENCE` (omitted if unset, audience validation skipped).
- **`docs/getting-started-operator.md`** — `AA_AUDIENCE` default corrected from `"agentwrit"` to *(empty)*. SQLite persistence note corrected: setting `AA_DB_PATH=""` does not enable memory-only mode — unset uses the `./data.db` default.
- **`docs/api/openapi.yaml`** — `info.license` corrected from `Apache-2.0` to `AGPL-3.0` with the correct license URL. Matches `LICENSE`, `README.md`, and `CLA.md`.
- **`docker-compose.yml`** — Docker bridge network renamed `agentauth-net` → `agentwrit-net` to match brand sweep and operator docs.
- **`docs/README.md`** — API reference entry corrected from "22 HTTP endpoints" to "19". Concepts entry corrected from "seven components" to "eight".
- **`docs/concepts.md`** — intro sentence corrected from "seven components" to "eight".
- **`TECH-DEBT.md`** — added TD-CLI-002 (HIGH: `awrit init` writes to `~/.agentauth/config`, broker reads `~/.broker/config` — broken first-run path introduced in commit `4e197a5`) and TD-CLI-003 (Low: docker-compose.yml network name lag). Bug report at `.plans/bugs/BUG-CLI-002-awrit-init-config-path.md`; TD-CLI-002 is resolved by the runtime rebrand alignment fix above.

### Renamed CLI binary `aactl` → `awrit` (TD-CLI-001)

- **`cmd/aactl/` → `cmd/awrit/`** — directory renamed. Cobra command name changed (`Use: "aactl"` → `Use: "awrit"`). All internal CLI output, help text, and error messages updated.
- **`docs/aactl-reference.md` → `docs/awrit-reference.md`** — reference doc renamed. All example commands in the doc rewritten to use `awrit`.
- **Docs, scripts, tests, README, CONTRIBUTING, docker-compose.yml, .github/workflows/ci.yml, .gitignore** — every `aactl` reference in ship-to-main files rewritten to `awrit`. Evidence files under `tests/*/evidence/*.md` intentionally preserved as-is because they are historical records of past test runs (rewriting history would misrepresent what happened at the time).
- **`cmd/broker/main.go`** — error message `"Run 'aactl init'..."` → `"Run 'awrit init'..."`.
- **`.gitignore`** — both `/awrit` and `/aactl` listed so accidentally-built binaries under either name stay untracked during the transition.
- **`internal/cfg/configfile.go`** — user-visible references in the env var comment block updated to `awrit`.

Scope: ~36 files touched plus directory + file renames. No production logic changes — pure mechanical rename. The `github.com/devonartis/agentauth` Go module path is NOT changed (that's gated on the GitHub repo rename, separate work).

### Promoted `adminTTL` const to configurable `cfg.AdminTokenTTL` (TD-010)

- **`internal/admin/admin_svc.go`** — deleted the magic-number const `adminTTL = 300`. Admin JWT TTL is now driven by `cfg.AdminTokenTTL` (seconds), wired through a new `tokenTTL` parameter on `NewAdminSvc`. Operators tune via `AA_ADMIN_TOKEN_TTL` (default 300 / 5 min).
- **`internal/cfg/cfg.go`** — added `AdminTokenTTL int` field and a named const `defaultAdminTokenTTL = 300` (seconds; matches existing int-seconds convention for DefaultTTL, MaxTTL, AppTokenTTL so the cfg package stays internally consistent). Env var `AA_ADMIN_TOKEN_TTL` added to the inline doc comment.
- **`cmd/broker/main.go`** — `NewAdminSvc` wiring updated to pass `c.AdminTokenTTL`.
- **Tests** — `newTestAdminSvc` helpers and direct `NewAdminSvc` calls across `admin_svc_test.go`, `admin_hdl_test.go`, `app_hdl_test.go`, `handler/handler_test.go` now pass an explicit `testAdminTokenTTL = 300` fixture. Assertions that checked `resp.ExpiresIn != adminTTL` now check against the fixture value — the test drives cfg-to-claim TTL flow end-to-end inside the admin package, which is the unit-level equivalent of a config-matrix behavioral test for this field.
- **Rationale for int seconds (not `time.Duration`)** — the existing TTL fields (`DefaultTTL`, `MaxTTL`, `AppTokenTTL`) all use int seconds. Adding one `time.Duration` field would create two conventions in the same cfg package and leak into every caller that passes the field through. A future cleanup can migrate all TTL fields to `time.Duration` together (proposed TD-CFG-003) — but mixing conventions in this PR would be worse than preserving the existing one.

### Removed hardcoded identity literals from cfg + token packages (TD-TOKEN-001, TD-TOKEN-002, TD-CFG-001, TD-CFG-002)

- **`internal/token/tkn_svc.go`** — JWT `iss` claim is now driven by `cfg.Issuer` instead of the hardcoded literal `"agentauth"`. Issuer enforcement moved from `TknClaims.Validate()` (pure structural check) into `TknSvc.Verify()` where config is available. Empty `cfg.Issuer` skips the issuer check (mirrors the Audience contract — operator opt-in).
- **`internal/cfg/cfg.go`** — added `Issuer string` field, env var `AA_ISSUER`. No default; empty value means "skip issuer enforcement at verify time," matching the documented Audience pattern.
- **`internal/cfg/cfg.go`** — `TrustDomain` default literal `"agentauth.local"` → `"agentwrit.local"` (no longer leaks the prior brand into source).
- **`internal/cfg/cfg.go`** — `DBPath` default literal `"./agentauth.db"` → `"./data.db"` (neutral, no brand in source).
- **`internal/cfg/cfg.go`** — `Audience` default override at line 96 deleted. The `cfg.go:22` doc comment said `"empty = skip"` but the code overrode unset → `"agentauth"`. Now `Audience` honors its documented contract: unset OR explicitly empty both skip audience validation. No brand-coupled default.
- **`internal/cfg/configfile.go`** — config search paths `/etc/agentauth/config` → `/etc/broker/config` and `~/.agentauth/config` → `~/.broker/config`. Filesystem layout no longer encodes the brand. Header comment in generated config files updated from `# AgentAuth Configuration` → `# Broker Configuration`.
- **`internal/token/tkn_claims.go`** — package doc comment updated to reflect that `iss` is operator-configured via `cfg.Issuer`, not "always 'agentauth'". `Validate()` is now a pure structural check (sub, jti, exp, nbf) — issuer enforcement is the service layer's job.
- **Test surface** — test fixtures across `cfg/`, `token/`, `authz/`, `deleg/`, `admin/`, `identity/`, `mutauth/` updated to use brand-neutral test values (`test-issuer`, `test.local`, `spiffe://test.local/...`) instead of leaked `"agentauth"` and `agentauth.local` literals. Tests now drive issuer/audience expectations from fixture cfg, not hardcoded constants.
- **Root cause:** `IssuerURL` was an OIDC-coupled config field stripped during the open-core split. The strip removed the field, the validation, AND the tests (tombstone preserved at `internal/token/tkn_svc_test.go:521`), but the validation was replaced with a hardcoded literal `"agentauth"` rather than left as configurable. The general JWT `iss` claim is independent of OIDC and core still needs it — this PR restores configurability without re-coupling to OIDC. Full audit at `.plans/reviews/2026-04-10-hardcoded-identity-audit.md`.
- **Standing rule added:** `~/.claude/CLAUDE.md` now contains "No Hardcoded Identity Values — Universal, Non-Negotiable" as a global rule. Identity-shaped string literals in source code (brand names, issuers, trust domains, search paths) are non-negotiable findings going forward.

### Added — M-sec README badges (Task 30)

- **`README.md`** — added three CI-health badges ahead of the existing
  language/license/tech row:
  - **CI** — `ci.yml` workflow status on `main`
  - **CodeQL** — `codeql.yml` SAST status on `main`
  - **OpenSSF Scorecard** — supply-chain posture score
  Badges will show as "not found" or broken while the repo is private
  (CI badge requires viewer auth; CodeQL and Scorecard require public
  repo access). They're added now so the moment the repo flips public
  they light up without a README update — fire-and-forget. CodeQL
  and Scorecard will ALSO need their workflow triggers re-enabled
  per TD-VUL-006 fix sequence. A comment in the README notes this.

### Fixed — `.vscode/` removed from tree and gitignored

- **`.vscode/settings.json`** — was tracked on develop but carries
  per-user editor settings (e.g. Snyk IDE prefs). Untracked via
  `git rm` and added to `.gitignore` so it stays out of every branch.
  This closes the loop on the leak that happened during the first
  develop → main strip merge attempt: VSCode recreated the file between
  `rm -rf` and `git commit`, so it landed in the merge commit. The
  commit was amended to remove it (see `a72a959`), but the root cause
  was that the file was tracked on develop at all. Now both the strip
  script and .gitignore cooperate to keep it out.

### Fixed — strip_for_main.sh mid-merge support + two drift fixes

- **`scripts/strip_for_main.sh`** — the documented `git merge develop
  --no-commit` → strip flow could never actually work because the
  script's dirty-tree guard refused to run mid-merge. Added merge-state
  detection (`$GIT_DIR/MERGE_HEAD` presence); when mid-merge the strip
  uses `git rm -rf --ignore-unmatch` so modify/delete conflicts get
  deleted AND staged as resolved in one step. The "absolute refusal to
  run on develop" guard is preserved regardless of merge state.
- **`scripts/strip_for_main.sh` + `.githooks/pre-commit`** — added
  `.vscode/` (editor settings, often carry per-user Snyk / IDE prefs)
  to both strip lists, and `adr/` to the pre-commit FORBIDDEN list
  (it was already in the strip script). The two defense layers now
  agree. A note in pre-commit tells future editors to keep both lists
  in sync.

### Added — CI/build/gates (M-sec v1)

- **`.gosec.yml`** — explicit gosec configuration with documented rule
  exclusions (G117, G304, G101) rationalized for a credential broker's API
  surface. Every excluded rule carries a reviewer-auditable rationale.
- **`.golangci.yml`** — security-aware `golangci-lint` config (errcheck,
  gosec, govet, ineffassign, staticcheck, unused, gosimple, bodyclose,
  misspell, gofmt, goimports) with tuned govet subchecks (fieldalignment
  and shadow disabled with rationale) and mirrored gosec excludes.
- **`scripts/smoke/core-contract.sh`** — L2.5 core contract smoke test.
  10-step verification (health, admin auth, launch token, challenge,
  Ed25519 challenge-response register, JWT structure, validate-accepted,
  revoke, validate-rejected, out-of-scope denied) against a running
  broker. Uses `python3 + cryptography` for the Ed25519 signing step.
- **`scripts/test-gate-parity.sh`** — enforces gate list alignment
  between `scripts/gates.sh --list-gates` and `.github/workflows/ci.yml`
  `GATE_LIST_START/END` block. Prevents silent drift.
- **`syft scan` baseline** — SBOM generation integrated into the local
  `gates.sh full` pipeline (SPDX-2.3, 27 packages at baseline).

### Changed — CI/build/gates (M-sec v1)

- **`scripts/gates.sh`** — extended from 4 gates to 13. New blocking
  gates: `contamination` (enterprise refs grep), `govulncheck` (stdlib
  and dependency vulnerabilities), `go-mod-verify` (module integrity +
  tidy drift), `vet`, `format`, plus `full`-mode-only: `unit-tests-race`,
  `docker-build`, `smoke-l2.5`, `sbom`. `gosec` flipped from warn-only
  to blocking. `module` renamed to `full` (deprecated alias retained).
  Dead references to `live_test.sh`/`live_test_docker.sh` removed.
  `golangci-lint` and `gosec` are now required (no fallback). Added
  `--list-gates` for parity enforcement. Honors `BROKER_URL` for
  smoke-l2.5 on non-default ports.
- **`TECH-DEBT.md`** — recorded TD-VUL-001..004 (four Go stdlib CVEs
  fixed by bumping `go.mod` toolchain from `go1.25.7` to `go1.25.9`,
  scheduled for landing at the first CI push).

### Fixed — CI/build/gates (M-sec v1)

- **gofmt drift** — 24 pre-existing gofmt-dirty files normalized in a
  single style commit. No behavior change. Surfaced by adding `format`
  as a blocking gate.
- **`internal/keystore/parseKey`** — defensive type-assertion on
  `priv.Public().(ed25519.PublicKey)` to satisfy `errcheck
  check-type-assertions`. Unreachable on the happy path.
- **`internal/mutauth/heartbeat.sweep`** — heartbeat auto-revoke
  failures are now logged via `obs.Warn` instead of being silently
  dropped. Previously `_, _ = h.revSvc.Revoke(...)` was followed by an
  unconditional "agent auto-revoked" log line, even when the revocation
  actually failed.
- **`cmd/aactl/client`** — `json.Marshal` and `io.ReadAll` errors are
  now propagated as wrapped errors instead of being discarded. Affects
  `authenticate()` (two sites) and `doPostWithToken()`.
- **`internal/store/sql_store.QueryAuditEvents`** — documented `#nosec
  G202` on the audit query SELECT, explaining why the fragment
  concatenation is safe (fixed template, parameterized values).
- **`internal/admin/admin_svc_test.TestLaunchTokenRecord_SpecCompliance`** —
  clarified the exhaustive-literal intent in a doc comment and silenced
  `govet unusedwrite` with `_ = rec`.

### Added

**Security hardening**

- **Token TTL enforcement** — `AA_MAX_TTL` configuration sets the maximum token lifetime ceiling (default 86400s, set to 0 to disable). The broker clamps any requested TTL to this ceiling.
- **TTL carry-forward on renewal** — Renewed tokens preserve the original token's TTL instead of falling back to the default. Closes a privilege escalation path where a short-lived token could be renewed to the broker default.
- **JWT algorithm validation** — The broker rejects tokens with `alg != EdDSA`, preventing the `alg:none` and HS256/RS256 algorithm confusion attacks.
- **JWT key ID validation** — The broker rejects tokens with a mismatched `kid`, preventing cross-broker token replay.
- **Revocation check in Verify()** — Every token verification path checks the revocation list. Defense in depth.
- **Transactional renewal** — Predecessor token is revoked before the new token is issued. If revocation fails, renewal fails.
- **Startup warning when DefaultTTL > MaxTTL** — Surfaces silent clamping at startup.
- **Token expiry required** — Tokens with `exp=0` or missing `exp` are rejected.

**HTTP hardening**

- **SecurityHeaders middleware** — All responses carry `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `X-Frame-Options: DENY`. HSTS added on TLS/mTLS deployments.
- **Request body size limit** — Global 1MB limit on all endpoints, enforced by eager buffering so streaming decoders can't bypass it. Returns 413 on oversized bodies.
- **Error sanitization** — Token validation, renewal, and auth middleware errors return generic messages to the client. Full errors are recorded in the audit trail with a correlation `request_id`.
- **Bind address safety** — Broker defaults to `127.0.0.1`; warns at startup when binding to `0.0.0.0` without TLS.
- **HTTP server timeouts** — Read, write, and idle timeouts prevent slowloris-style attacks.
- **TLS 1.2 minimum + AEAD-only ciphers** — Enforced when TLS is enabled.
- **Weak secret denylist** — The broker refuses to start with a known-weak admin secret (empty, `change-me-in-production`, etc.). Use `aactl init` or generate a strong value.

**Operator tooling**

- **`aactl init` command** — Generates a secure admin secret and config file in dev or prod mode. Atomic file creation with `O_EXCL`, rejects symlinks, enforces 0600 file / 0700 directory permissions.
- **Config file support** — KEY=VALUE format at `AA_CONFIG_PATH` > `/etc/agentauth/config` > `~/.agentauth/config`. Rejects insecure permissions like SSH/GPG does.
- **Bcrypt admin authentication** — Admin secret stored as a bcrypt hash; plaintext only shown once at init. Dev mode supports plaintext config for convenience, bcrypt is derived at startup.
- **`gates.sh` developer tool** — Build + lint + unit tests + gosec in one command (`./scripts/gates.sh task`). Module mode adds full tests and Docker E2E. Regression mode runs all phase regression suites.

**App credential lifecycle**

- **`POST /v1/app/launch-tokens`** — App-facing endpoint for creating launch tokens within the app's scope ceiling. Scope ceiling enforcement prevents apps from escalating beyond what the operator granted at registration.
- **`POST /v1/admin/launch-tokens`** — Admin-facing endpoint for bootstrapping and break-glass scenarios. No ceiling enforcement (admin is the root of trust).
- **App scope ceiling** — Operators set a scope ceiling when registering an app; the broker enforces it on every `POST /v1/app/launch-tokens` call.
- **App traceability** — `app_id`, `app_name`, and `original_principal` claims flow through launch tokens into agent JWTs, preserved through delegation.

**Production foundations**

- **Persistent signing key** — Ed25519 signing key loaded from disk at startup (`AA_SIGNING_KEY_PATH`), generated with 0600 permissions on first start. Agent tokens survive broker restart.
- **Graceful shutdown** — SIGINT/SIGTERM triggers clean shutdown: HTTP server drains, SQLite closed.
- **Corrupt key fails fast** — Broker refuses to start with a malformed signing key, surfacing the problem at deploy time.
- **Token predecessor revocation on renewal** — Prevents two valid tokens existing for the same agent.
- **JTI blocklist pruning** — Background goroutine removes expired revocation entries so memory doesn't grow unbounded.
- **Agent record expiry** — Agent records marked expired when their token TTL elapses.

**Audit and observability**

- **Structured audit fields** — Audit events carry `resource`, `outcome`, `deleg_depth`, `deleg_chain_hash`, and `bytes_transferred` via a backward-compatible options pattern. Hash chain tamper evidence covers all structured fields.
- **Outcome filtering** — Query the audit trail by outcome via `--outcome` on `aactl audit events` or `?outcome=` on `GET /v1/audit/events`.
- **Enforcement event coverage** — Audit events emitted for every denial path: missing auth, invalid scheme, token verification failure, revoked token access, scope violations, delegation attenuation violations, scope ceiling exceeded.
- **New Prometheus metrics** — `agentauth_audit_events_total`, `agentauth_audit_write_duration_seconds`, `agentauth_db_errors_total`, `agentauth_audit_events_loaded`, `agentauth_admin_auth_total`.

**Persistence**

- **SQLite audit persistence** — Audit events persist to SQLite via `modernc.org/sqlite` (pure Go, no CGo). Hash chain is rebuilt from disk on startup. Configurable via `AA_DB_PATH` (default `./agentauth.db`).
- **Revocation persistence** — Revocations stored in SQLite so tokens stay revoked across broker restarts.

### Changed

- **Documentation accuracy** — Corrected public documentation to match the current broker contract for agent registration, renewal, release, app authentication, launch token creation, and health responses. Fixed copy/paste examples with stale payload shapes and outdated event names.
- **Direct HTTP integration** — Go developers get explicit pre-SDK guidance with end-to-end examples for registration, renewal, and release in `docs/getting-started-developer.md`.
- **Authorization middleware** — `WithRequiredScope()` standalone function replaced by `ValMw.RequireScope()` method. Scope checking now emits `scope_violation` audit events on denial.

---

## [2.0.0] — 2026-02-09

Complete rewrite implementing the Ephemeral Agent Credentialing security pattern.

### Added

**Identity and authentication**

- Challenge-response agent registration with Ed25519 cryptographic verification
- SPIFFE-format agent IDs (`spiffe://{domain}/agent/{orch}/{task}/{instance}`)
- EdDSA-signed JWT tokens with configurable TTL (default 5 minutes)
- Token verification endpoint returning decoded claims
- Token renewal with fresh timestamps and new JTI

**Authorization**

- `ValMw` middleware enforcing Bearer token + scope on every request
- Scope format `action:resource:identifier` with wildcard support

**Revocation**

- 4-level token revocation (token/JTI, agent/SPIFFE ID, task, delegation chain)

**Audit**

- Hash-chain tamper-evident audit trail with SHA-256 linking
- Automatic PII sanitization (secrets, passwords, private keys, token values)
- 12 event types covering admin auth, registration, token lifecycle, delegation, resource access
- Query endpoint with filtering (agent, task, event type, time range) and pagination

**Delegation**

- Scope-attenuated token delegation with chain verification
- Maximum delegation depth of 5 hops
- Cryptographic delegation chain embedded in token claims

**Admin**

- Admin authentication via shared secret with constant-time comparison
- Launch token creation with policy (allowed scope, max TTL, single-use flag)
- Admin bootstrap flow for initial system setup

**Observability**

- Prometheus metrics (registrations, revocations, active agents)
- Structured logging via `obs` package
- RFC 7807 `application/problem+json` error responses on all endpoints
- Health check endpoint reporting status, version, and uptime
- Prometheus exposition format at `/v1/metrics`

**Configuration**

- `AA_*` environment variable configuration with sensible defaults
