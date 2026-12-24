# A renewal names the token it replaced: evidence

**Who:** an operator, an application with two agents, and an outside data service.
**What:** an agent swaps its token for a new one every few minutes. Every token has a serial number, which identifies it but does not work as one. The log now says which token each new one replaced, and which token was tried when a renewal is refused.
**Why:** without this, an operator who sees a refused renewal after a theft cannot tell which of an agent's many tokens was tried, and has to work out by hand which token came before which.
**How to run:** `uv run --no-project tests/renewal-names-old-token/live.py container` (or `binary`), after building `./bin/broker`, `./bin/awrit` and `./bin/edsign`.
**Expected:** using `awrit audit events` only, the operator gets from each agent's sign-up to the token it holds now, places every serial number the outside service noted, and sees which token each refused renewal used.

| Run | Result | File |
|---|---|---|
| Container | 58 of 58 passed | [container.md](container.md) |
| Bare binary | 58 of 58 passed | [binary.md](binary.md) |

| Story | What it shows | Persona | Verdict (both runs) |
|---|---|---|---|
| T1 | Two agents work on one task | Operator, app, agents, outside service | PASS |
| T2 | Agents renew and get the same answers as before | Agents, outside service | PASS |
| T3 | The operator gets from sign-up to the newest token, for each agent | Operator | PASS |
| T4 | Serial numbers noted by the outside service are traced to the right agent | Outside service, operator | PASS |
| T5 | Seven kinds of refused renewal each name the token that was tried, also when a name holds "secret" | Operator | PASS |
| T6 | A made-up serial number is not repeated in the log | Operator | PASS |
| T7 | The history is unbroken after a restart | Agent, operator | PASS |
| T8 | No token can be found in the log | Operator | PASS |

**Not shown live:** a renewal that cannot be saved, two copies of one renewal at the same moment, a token for the wrong audience, and tokens from older versions. Unit tests cover them. Renewals logged by an older version do not name the token they replaced.
