# FIX-1 (#97) evidence

Run 23 Dec 2026 at commit 1870b8e, container first, then the bare binary. RT-PC1 (binaries built) is shown by every story running them.

| Story | Evidence | Container | Bare binary |
|---|---|---|---|
| RT-PC2 | [story-RT-PC2-sign-in.md](story-RT-PC2-sign-in.md) | PASS | PASS |
| RT-S1 | [story-RT-S1-app-refused.md](story-RT-S1-app-refused.md) | PASS | PASS |
| RT-S2 | [story-RT-S2-thief-learns-nothing.md](story-RT-S2-thief-learns-nothing.md) | PASS | PASS |
| RT-S3 | [story-RT-S3-names-the-owner.md](story-RT-S3-names-the-owner.md) | PASS | PASS |
| RT-S4 | [story-RT-S4-every-door.md](story-RT-S4-every-door.md) | PASS | PASS |
| RT-S5 | [story-RT-S5-bad-is-not-cancelled.md](story-RT-S5-bad-is-not-cancelled.md) | PASS | PASS |
| RT-S6 | [story-RT-S6-good-still-work.md](story-RT-S6-good-still-work.md) | PASS | PASS |
| RT-S7 | [story-RT-S7-operator-needs-key.md](story-RT-S7-operator-needs-key.md) | PASS | PASS |
| RT-S8 | [story-RT-S8-release-again.md](story-RT-S8-release-again.md) | PASS | PASS |
| RT-S9 | [story-RT-S9-other-refusal-is-error.md](story-RT-S9-other-refusal-is-error.md) | PASS | PASS |
| RT-S10 | [story-RT-S10-no-secrets.md](story-RT-S10-no-secrets.md) | PASS | PASS |

## Run again on 23 Dec 2026, after the repair

S1, S7 and S9 were repaired: since commit 33deac8 a live agent pass is accepted only with a proof of the
agent's key, which these stories did not send. Each file ends with
the new runs and their verdicts; the table above is the first run.

| Mode | Stories | Commit | Result |
|---|---|---|---|
| Container | RT-PC2, S1 to S10 | a2be1d3 | all PASS |
| Bare binary | RT-PC2, S1, S7, S9 | 8e6b8f9 | all PASS |

The bare run used the `up` and `down` steps added in the commit that records it. S2 to S6, S8 and S10
were not run again on the bare binary; their first bare run is in the table above.

The three repaired stories were also run once against a throwaway build with the cancelled-pass check
switched off. All three failed, as they should.
