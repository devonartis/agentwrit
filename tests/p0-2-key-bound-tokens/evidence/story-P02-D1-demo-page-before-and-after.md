# P02-D1: The demo page shows the hole before the fix and the refusals after it [ACCEPTANCE]

- **Who:** A security reviewer (the lead, in Chrome via claude-in-chrome), standing in for the owner.
- **What:** Two brokers run side by side on this computer: the previous version (b3dee2f, port 18083) and this branch (dd5c9e0, port 18082). The P0-2 test program serves one web page on 127.0.0.1:8099. The reviewer runs the same walk-through against each broker.
- **Why:** This page is how the owner and others will see the fix. If it broke, showed a secret, or showed the fix holding when it does not, the demo would mislead the people deciding whether to ship.
- **How to run:** start both brokers and the page (story steps 1-4, done by p02-live-tester, bare-binary mode); open http://127.0.0.1:8099/; pick "Before the fix", press "Run the walk-through", read the result; pick "After the fix", press it again, read the result.
- **Expected:** before the fix the thief's renew, cancel and hand-on all get through and real agents are locked out; after the fix every thief try and every old-style call gets 401 `invalid_key_proof`, every real agent keeps working, and every handed-on token names its receiver's key. No full token, key or proof on screen.

Run on 2026-12-16 (~22:10 UTC), host devonm5max, commit dd5c9e0.

## Before the fix (http://127.0.0.1:18083, previous version)

Banner: `Before the fix (previous version): RESULT: all 72 checks matched` (the program's checks expect the hole here).

- A → B → C hand-off works, but no token names a key ("token names this key: no").
- Thief, all six tries "thief got through": renew with no proof → 200 new token; renew with its own key → 200; release with no proof → 204; release with its own key → 204; delegate with no proof → 200; delegate with its own key → 200.
- Real agents afterwards: the four renew/release victims "its token is cancelled: locked out"; the two delegate victims' access "now also sits with the thief's agent" (valid: yes, thief's SPIFFE id).
- Old-style caller (token only): delegate 200, renew 200, release 204.

## After the fix (http://127.0.0.1:18082, this branch)

Banner: `After the fix (this branch): RESULT: all 128 checks matched`.

- A → B → C: each hand-off 200 with a proof made by the sender's key; every token "names this key: yes"; the outside service reads B's and C's tokens as valid.
- Thief, all six tries: `HTTP 401 invalid_key_proof "proof of the agent's key is missing or invalid"`.
- Real agents afterwards: renew 200 (×4 including the delegate victims), release 204 (×2) — nobody locked out.
- Old-style caller (token only): delegate, renew and release all `401 invalid_key_proof`.

## Secrets on screen

Only the first 10 characters of each token/key plus its length are shown (e.g. `eyJhbGciOi…(680 chars)`, `key ojJQdBCTGj…`). Page text read in full for both runs: no full token, private key, proof or client secret.

Screenshots (local, not committed): the empty page, and the after-the-fix result header.

## Verdict

**PASS.** The page loads, both brokers answer, the before run shows the hole exactly as T3 recorded it, the after run shows every refusal and every honest action working, and nothing secret is shown.

The demo stays running for the owner to see (pids 76559, 76703, 76713; teardown in environment-and-cleanup.md / the tester's report).
