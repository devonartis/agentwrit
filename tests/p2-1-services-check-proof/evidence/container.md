# P2-1 live test, container mode

**What:** outside services now refuse a copied agent token.  
**Why:** before this change anyone holding a copy was accepted until it expired or was cancelled.  
**How to run:** `uv run --no-project tests/p2-1-services-check-proof/live.py container`  
**Expected:** every row PASS.  
Run 2026-12-23 02:51 at commit 68e91a6.

## S1 and S2: the owner is let in, a thief is not

**Who:** Developer's agent and a thief, at an outside service  
**Why it matters:** If the thief row says accepted, a token copied from a log still works at every service.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agent calls the service with token and proof | accepted | accepted | PASS |
| thief: copied token only | refused | refused | PASS |
| thief: copied token as Bearer, the old way | refused | refused | PASS |
| thief: copied token, proof made with the thief's key | refused | refused | PASS |

## S3: a captured token and proof

**Who:** Thief who recorded one whole request  
**Why it matters:** Replaying recorded traffic must not work.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the same proof a second time | refused | refused | PASS |
| proof made for another service | refused | refused | PASS |
| proof made for another path | refused | refused | PASS |
| proof made for another method | refused | refused | PASS |

## S4: a dishonest service turns on the broker

**Who:** A service that received a real token and a proof made for it  
**Why it matters:** It must not be able to cancel or take over the agent.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| sends it to the broker's release route | 401 invalid_key_proof | 401 invalid_key_proof | PASS |
| the agent still works | accepted | accepted | PASS |
| a service on this machine, another port, tries the same | 401 invalid_key_proof | 401 invalid_key_proof | PASS |

## S5: app and operator tokens

**Who:** App  
**Why it matters:** Callers that never had a key must not break.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| app token validates with no proof | True | True | PASS |

## S6: the agent's own work

**Who:** Agent  
**Why it matters:** The fix must not stop honest agents.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| renew with the token sent as Bearer | 401 | 401 | PASS |
| hand on, as DPoP | 200 | 200 | PASS |
| the helper uses the handed-on token with its own proof | accepted | accepted | PASS |
| the helper's token with the giver's proof | refused | refused | PASS |
| renew, as DPoP | 200 | 200 | PASS |
| renewed token at the service | accepted | accepted | PASS |
| release, as DPoP | 204 | 204 | PASS |

## S8: a cancelled token

**Who:** Operator, then the agent  
**Why it matters:** Cancelling must still win over a good proof.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| cancelled agent, good proof | refused | refused | PASS |

## S7: the audit trail

**Who:** Operator  
**Why it matters:** The operator must see the attempts, without any secret in the record.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| refused proofs recorded for the agent | True | True | PASS |
| reasons recorded | True | True | PASS |
| no token or proof in the entries | True | True | PASS |

## Impact: AA_PUBLIC_URL unset

**Who:** Agents reaching the broker by different names  
**Why it matters:** Shows which deployments keep working and which must set the address.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agent renews, calling the broker `http://127.0.0.1:8080` | 200 | 200 | PASS |
| agent renews, calling the broker `http://localhost:8080` | 200 | 200 | PASS |
| agent renews, calling the broker `http://127.0.0.1:18085` | 401 | 401 | PASS |
| agent renews, calling the broker `http://127.0.0.1:9999` | 401 | 401 | PASS |
| agent renews, calling the broker `http://broker:8080` | 401 | 401 | PASS |
| agent renews, calling the broker `https://broker.example.com` | 401 | 401 | PASS |
| app token releases itself (no proof involved) | 204 | 204 | PASS |
| startup warns that the address is not set | True | True | PASS |

## Impact: AA_PUBLIC_URL http://broker:8080

**Who:** Agents reaching the broker by different names  
**Why it matters:** Shows which deployments keep working and which must set the address.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| agent renews, calling the broker `http://127.0.0.1:8080` | 401 | 401 | PASS |
| agent renews, calling the broker `http://localhost:8080` | 401 | 401 | PASS |
| agent renews, calling the broker `http://127.0.0.1:18085` | 401 | 401 | PASS |
| agent renews, calling the broker `http://127.0.0.1:9999` | 401 | 401 | PASS |
| agent renews, calling the broker `http://broker:8080` | 200 | 200 | PASS |
| agent renews, calling the broker `https://broker.example.com` | 401 | 401 | PASS |
| app token releases itself (no proof involved) | 204 | 204 | PASS |

**Result: 38 of 38 passed.**
