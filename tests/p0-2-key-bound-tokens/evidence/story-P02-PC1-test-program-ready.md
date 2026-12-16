# P02-PC1 — The test program that sends key proofs is ready [PRECONDITION] (PC-01)

**Mode:** both (Container section first, VPS section second)

**Who:** The developer whose agent software must keep its private key and send proofs. For this fix that software is our local Python test program, which also plays the app, the agents, the thief and the outside service (owner-approved exception B4).

**What:** Before any agent story, we confirm the program starts, has its two packages, computes key fingerprints the standard way, and can reach the broker under test.

**Why:** If the test program cannot run, or computes fingerprints differently from the standard, every story below either has no agent or proves nothing.

**How to run:** Source the environment file, then run `p02 check --offline` (no broker needed) and `p02 check` (also asks the broker's health).

**Expected:** Python 3.10 or newer, versions of `httpx` and `cryptography`, the standard test-key fingerprint check shows MATCH, and the last line says `RESULT: all … checks matched`. The second run also shows broker health HTTP 200.

## Test Output — Container mode

Run at 2026-12-16T21:47:28Z, branch commit 2ebeeaf.

```
$ p02 check --offline
== Program and packages  [developer]
   note:    Python 3.12.13, httpx 0.29.0, cryptography 51.0.1
   check:   Python 3.10 or newer: expected yes, got yes: MATCH

== Standard test-key fingerprint (RFC 8037 A.3, RFC 7638)  [developer]
   check:   public key x from the RFC's private key: expected 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo, got 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo: MATCH
   check:   fingerprint: expected kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k, got kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k: MATCH

== Proof builder self-check (plan 1b, offline)  [developer]
   check:   three parts: expected 3, got 3: MATCH
   check:   no base64 padding: expected no, got no: MATCH
   check:   at most 8192 bytes: expected yes, got yes: MATCH
   check:   typ: expected dpop+jwt, got dpop+jwt: MATCH
   check:   alg: expected EdDSA, got EdDSA: MATCH
   check:   jwk members: expected ['crv', 'kty', 'x'], got ['crv', 'kty', 'x']: MATCH
   check:   jwk kty/crv: expected OKP/Ed25519, got OKP/Ed25519: MATCH
   check:   jwk x is 32 bytes: expected 32, got 32: MATCH
   check:   thumbprint(jwk) = key fingerprint: expected ZCiQywt3l61lh3X-qcuN3NKCNBziuCHanNOXfBL80A0, got ZCiQywt3l61lh3X-qcuN3NKCNBziuCHanNOXfBL80A0: MATCH
   check:   payload members: expected ['ath', 'htm', 'htu', 'iat', 'jti'], got ['ath', 'htm', 'htu', 'iat', 'jti']: MATCH
   check:   jti length 16-128: expected yes, got yes: MATCH
   check:   htm: expected POST, got POST: MATCH
   check:   htu absolute http(s), path: expected http /v1/token/renew, got http /v1/token/renew: MATCH
   check:   iat is an integer within 5 s of now: expected yes, got yes: MATCH
   check:   ath = base64url SHA-256 of the token: expected 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI, got 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI: MATCH
   check:   signature 64 bytes: expected 64, got 64: MATCH
   check:   signature verifies with the jwk key: expected yes, got yes: MATCH
   check:   two proofs differ (fresh jti): expected yes, got yes: MATCH

== Each fault bends exactly what it says (P02-S13)  [developer]
   check:   fault:typ → typ: expected JWT, got JWT: MATCH
   check:   fault:alg-none → alg, signature: expected none, empty, got none, empty: MATCH
   check:   fault:no-ath → ath present: expected no, got no: MATCH
   check:   fault:no-ath → still signed correctly: expected yes, got yes: MATCH
   check:   fault:method-get → htm: expected GET, got GET: MATCH
   check:   fault:other-content → signature verifies: expected no, got no: MATCH
   check:   registration signature is not a JWS (no dots): expected yes, got yes: MATCH

RESULT: all 28 checks matched
[command exit status: 0]
$ p02 check
== Program and packages  [developer]
   note:    Python 3.12.13, httpx 0.29.0, cryptography 51.0.1
   check:   Python 3.10 or newer: expected yes, got yes: MATCH

== Standard test-key fingerprint (RFC 8037 A.3, RFC 7638)  [developer]
   check:   public key x from the RFC's private key: expected 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo, got 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo: MATCH
   check:   fingerprint: expected kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k, got kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k: MATCH

== Proof builder self-check (plan 1b, offline)  [developer]
   check:   three parts: expected 3, got 3: MATCH
   check:   no base64 padding: expected no, got no: MATCH
   check:   at most 8192 bytes: expected yes, got yes: MATCH
   check:   typ: expected dpop+jwt, got dpop+jwt: MATCH
   check:   alg: expected EdDSA, got EdDSA: MATCH
   check:   jwk members: expected ['crv', 'kty', 'x'], got ['crv', 'kty', 'x']: MATCH
   check:   jwk kty/crv: expected OKP/Ed25519, got OKP/Ed25519: MATCH
   check:   jwk x is 32 bytes: expected 32, got 32: MATCH
   check:   thumbprint(jwk) = key fingerprint: expected kfLb11qJ0dSmTGtRviTzIHOxJbnvIHMtE_2b_sj9ce8, got kfLb11qJ0dSmTGtRviTzIHOxJbnvIHMtE_2b_sj9ce8: MATCH
   check:   payload members: expected ['ath', 'htm', 'htu', 'iat', 'jti'], got ['ath', 'htm', 'htu', 'iat', 'jti']: MATCH
   check:   jti length 16-128: expected yes, got yes: MATCH
   check:   htm: expected POST, got POST: MATCH
   check:   htu absolute http(s), path: expected http /v1/token/renew, got http /v1/token/renew: MATCH
   check:   iat is an integer within 5 s of now: expected yes, got yes: MATCH
   check:   ath = base64url SHA-256 of the token: expected 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI, got 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI: MATCH
   check:   signature 64 bytes: expected 64, got 64: MATCH
   check:   signature verifies with the jwk key: expected yes, got yes: MATCH
   check:   two proofs differ (fresh jti): expected yes, got yes: MATCH

== Each fault bends exactly what it says (P02-S13)  [developer]
   check:   fault:typ → typ: expected JWT, got JWT: MATCH
   check:   fault:alg-none → alg, signature: expected none, empty, got none, empty: MATCH
   check:   fault:no-ath → ath present: expected no, got no: MATCH
   check:   fault:no-ath → still signed correctly: expected yes, got yes: MATCH
   check:   fault:method-get → htm: expected GET, got GET: MATCH
   check:   fault:other-content → signature verifies: expected no, got no: MATCH
   check:   registration signature is not a JWS (no dots): expected yes, got yes: MATCH

== Broker health  [developer]
   sent:    GET /v1/health
   answer:  HTTP 200
   check:   HTTP status: expected 200, got 200: MATCH

RESULT: all 29 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container) — The program runs on Python 3.12.13 with httpx 0.29.0 and cryptography 51.0.1. The standard RFC test-key fingerprint matched exactly, the proof builder self-check and the six fault builders all matched, and the broker answered health with HTTP 200. RESULT: all 28 (offline) and all 29 (online) checks matched.

## Run 2 on dd5c9e0 — Test Output — Container mode

Run at 2026-12-16T21:55:06Z, branch commit dd5c9e0.

```
$ p02 check --offline
== Program and packages  [developer]
   note:    Python 3.12.13, httpx 0.29.0, cryptography 51.0.1
   check:   Python 3.10 or newer: expected yes, got yes: MATCH

== Standard test-key fingerprint (RFC 8037 A.3, RFC 7638)  [developer]
   check:   public key x from the RFC's private key: expected 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo, got 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo: MATCH
   check:   fingerprint: expected kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k, got kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k: MATCH

== Proof builder self-check (plan 1b, offline)  [developer]
   check:   three parts: expected 3, got 3: MATCH
   check:   no base64 padding: expected no, got no: MATCH
   check:   at most 8192 bytes: expected yes, got yes: MATCH
   check:   typ: expected dpop+jwt, got dpop+jwt: MATCH
   check:   alg: expected EdDSA, got EdDSA: MATCH
   check:   jwk members: expected ['crv', 'kty', 'x'], got ['crv', 'kty', 'x']: MATCH
   check:   jwk kty/crv: expected OKP/Ed25519, got OKP/Ed25519: MATCH
   check:   jwk x is 32 bytes: expected 32, got 32: MATCH
   check:   thumbprint(jwk) = key fingerprint: expected q_ePFMiNVnFYYE1qcToE_MpTYZM95B1NR17Olr5loFs, got q_ePFMiNVnFYYE1qcToE_MpTYZM95B1NR17Olr5loFs: MATCH
   check:   payload members: expected ['ath', 'htm', 'htu', 'iat', 'jti'], got ['ath', 'htm', 'htu', 'iat', 'jti']: MATCH
   check:   jti length 16-128: expected yes, got yes: MATCH
   check:   htm: expected POST, got POST: MATCH
   check:   htu absolute http(s), path: expected http /v1/token/renew, got http /v1/token/renew: MATCH
   check:   iat is an integer within 5 s of now: expected yes, got yes: MATCH
   check:   ath = base64url SHA-256 of the token: expected 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI, got 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI: MATCH
   check:   signature 64 bytes: expected 64, got 64: MATCH
   check:   signature verifies with the jwk key: expected yes, got yes: MATCH
   check:   two proofs differ (fresh jti): expected yes, got yes: MATCH

== Each fault bends exactly what it says (P02-S13)  [developer]
   check:   fault:typ → typ: expected JWT, got JWT: MATCH
   check:   fault:alg-none → alg, signature: expected none, empty, got none, empty: MATCH
   check:   fault:no-ath → ath present: expected no, got no: MATCH
   check:   fault:no-ath → still signed correctly: expected yes, got yes: MATCH
   check:   fault:method-get → htm: expected GET, got GET: MATCH
   check:   fault:other-content → signature verifies: expected no, got no: MATCH
   check:   registration signature is not a JWS (no dots): expected yes, got yes: MATCH

RESULT: all 28 checks matched
[command exit status: 0]
$ p02 check
== Program and packages  [developer]
   note:    Python 3.12.13, httpx 0.29.0, cryptography 51.0.1
   check:   Python 3.10 or newer: expected yes, got yes: MATCH

== Standard test-key fingerprint (RFC 8037 A.3, RFC 7638)  [developer]
   check:   public key x from the RFC's private key: expected 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo, got 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo: MATCH
   check:   fingerprint: expected kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k, got kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k: MATCH

== Proof builder self-check (plan 1b, offline)  [developer]
   check:   three parts: expected 3, got 3: MATCH
   check:   no base64 padding: expected no, got no: MATCH
   check:   at most 8192 bytes: expected yes, got yes: MATCH
   check:   typ: expected dpop+jwt, got dpop+jwt: MATCH
   check:   alg: expected EdDSA, got EdDSA: MATCH
   check:   jwk members: expected ['crv', 'kty', 'x'], got ['crv', 'kty', 'x']: MATCH
   check:   jwk kty/crv: expected OKP/Ed25519, got OKP/Ed25519: MATCH
   check:   jwk x is 32 bytes: expected 32, got 32: MATCH
   check:   thumbprint(jwk) = key fingerprint: expected MgKzgPBt4dsuFnEOnKzQfrQ6-GjEol5RuORM6S21hLc, got MgKzgPBt4dsuFnEOnKzQfrQ6-GjEol5RuORM6S21hLc: MATCH
   check:   payload members: expected ['ath', 'htm', 'htu', 'iat', 'jti'], got ['ath', 'htm', 'htu', 'iat', 'jti']: MATCH
   check:   jti length 16-128: expected yes, got yes: MATCH
   check:   htm: expected POST, got POST: MATCH
   check:   htu absolute http(s), path: expected http /v1/token/renew, got http /v1/token/renew: MATCH
   check:   iat is an integer within 5 s of now: expected yes, got yes: MATCH
   check:   ath = base64url SHA-256 of the token: expected 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI, got 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI: MATCH
   check:   signature 64 bytes: expected 64, got 64: MATCH
   check:   signature verifies with the jwk key: expected yes, got yes: MATCH
   check:   two proofs differ (fresh jti): expected yes, got yes: MATCH

== Each fault bends exactly what it says (P02-S13)  [developer]
   check:   fault:typ → typ: expected JWT, got JWT: MATCH
   check:   fault:alg-none → alg, signature: expected none, empty, got none, empty: MATCH
   check:   fault:no-ath → ath present: expected no, got no: MATCH
   check:   fault:no-ath → still signed correctly: expected yes, got yes: MATCH
   check:   fault:method-get → htm: expected GET, got GET: MATCH
   check:   fault:other-content → signature verifies: expected no, got no: MATCH
   check:   registration signature is not a JWS (no dots): expected yes, got yes: MATCH

== Broker health  [developer]
   sent:    GET /v1/health
   answer:  HTTP 200
   check:   HTTP status: expected 200, got 200: MATCH

RESULT: all 29 checks matched
[command exit status: 0]
```

### container verdict

PASS (Container, run 2) — Python 3.12.13, httpx 0.29.0, cryptography 51.0.1; the standard RFC test-key fingerprint matched; the proof builder and the six fault builders matched; broker health HTTP 200. RESULT: all 28 (offline) and all 29 (online) checks matched.

## Run 2 on dd5c9e0 — Test Output — VPS mode

Run at 2026-12-16T21:58:34Z, branch commit dd5c9e0.

```
$ p02 check --offline
== Program and packages  [developer]
   note:    Python 3.12.13, httpx 0.29.0, cryptography 51.0.1
   check:   Python 3.10 or newer: expected yes, got yes: MATCH

== Standard test-key fingerprint (RFC 8037 A.3, RFC 7638)  [developer]
   check:   public key x from the RFC's private key: expected 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo, got 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo: MATCH
   check:   fingerprint: expected kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k, got kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k: MATCH

== Proof builder self-check (plan 1b, offline)  [developer]
   check:   three parts: expected 3, got 3: MATCH
   check:   no base64 padding: expected no, got no: MATCH
   check:   at most 8192 bytes: expected yes, got yes: MATCH
   check:   typ: expected dpop+jwt, got dpop+jwt: MATCH
   check:   alg: expected EdDSA, got EdDSA: MATCH
   check:   jwk members: expected ['crv', 'kty', 'x'], got ['crv', 'kty', 'x']: MATCH
   check:   jwk kty/crv: expected OKP/Ed25519, got OKP/Ed25519: MATCH
   check:   jwk x is 32 bytes: expected 32, got 32: MATCH
   check:   thumbprint(jwk) = key fingerprint: expected t-ymobmLWMnts-e4nVihKa7cXzuSTIpEjhnKIVAbziM, got t-ymobmLWMnts-e4nVihKa7cXzuSTIpEjhnKIVAbziM: MATCH
   check:   payload members: expected ['ath', 'htm', 'htu', 'iat', 'jti'], got ['ath', 'htm', 'htu', 'iat', 'jti']: MATCH
   check:   jti length 16-128: expected yes, got yes: MATCH
   check:   htm: expected POST, got POST: MATCH
   check:   htu absolute http(s), path: expected http /v1/token/renew, got http /v1/token/renew: MATCH
   check:   iat is an integer within 5 s of now: expected yes, got yes: MATCH
   check:   ath = base64url SHA-256 of the token: expected 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI, got 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI: MATCH
   check:   signature 64 bytes: expected 64, got 64: MATCH
   check:   signature verifies with the jwk key: expected yes, got yes: MATCH
   check:   two proofs differ (fresh jti): expected yes, got yes: MATCH

== Each fault bends exactly what it says (P02-S13)  [developer]
   check:   fault:typ → typ: expected JWT, got JWT: MATCH
   check:   fault:alg-none → alg, signature: expected none, empty, got none, empty: MATCH
   check:   fault:no-ath → ath present: expected no, got no: MATCH
   check:   fault:no-ath → still signed correctly: expected yes, got yes: MATCH
   check:   fault:method-get → htm: expected GET, got GET: MATCH
   check:   fault:other-content → signature verifies: expected no, got no: MATCH
   check:   registration signature is not a JWS (no dots): expected yes, got yes: MATCH

RESULT: all 28 checks matched
[command exit status: 0]
$ p02 check
== Program and packages  [developer]
   note:    Python 3.12.13, httpx 0.29.0, cryptography 51.0.1
   check:   Python 3.10 or newer: expected yes, got yes: MATCH

== Standard test-key fingerprint (RFC 8037 A.3, RFC 7638)  [developer]
   check:   public key x from the RFC's private key: expected 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo, got 11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo: MATCH
   check:   fingerprint: expected kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k, got kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k: MATCH

== Proof builder self-check (plan 1b, offline)  [developer]
   check:   three parts: expected 3, got 3: MATCH
   check:   no base64 padding: expected no, got no: MATCH
   check:   at most 8192 bytes: expected yes, got yes: MATCH
   check:   typ: expected dpop+jwt, got dpop+jwt: MATCH
   check:   alg: expected EdDSA, got EdDSA: MATCH
   check:   jwk members: expected ['crv', 'kty', 'x'], got ['crv', 'kty', 'x']: MATCH
   check:   jwk kty/crv: expected OKP/Ed25519, got OKP/Ed25519: MATCH
   check:   jwk x is 32 bytes: expected 32, got 32: MATCH
   check:   thumbprint(jwk) = key fingerprint: expected wR1Iz_4ud2wjGV8SqqF1RGRac5LuYml8UNot3E-6a4M, got wR1Iz_4ud2wjGV8SqqF1RGRac5LuYml8UNot3E-6a4M: MATCH
   check:   payload members: expected ['ath', 'htm', 'htu', 'iat', 'jti'], got ['ath', 'htm', 'htu', 'iat', 'jti']: MATCH
   check:   jti length 16-128: expected yes, got yes: MATCH
   check:   htm: expected POST, got POST: MATCH
   check:   htu absolute http(s), path: expected http /v1/token/renew, got http /v1/token/renew: MATCH
   check:   iat is an integer within 5 s of now: expected yes, got yes: MATCH
   check:   ath = base64url SHA-256 of the token: expected 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI, got 1JoBIjVyC6TidB9lLYFEcXumPXpF_oxqzgFKWxb0QHI: MATCH
   check:   signature 64 bytes: expected 64, got 64: MATCH
   check:   signature verifies with the jwk key: expected yes, got yes: MATCH
   check:   two proofs differ (fresh jti): expected yes, got yes: MATCH

== Each fault bends exactly what it says (P02-S13)  [developer]
   check:   fault:typ → typ: expected JWT, got JWT: MATCH
   check:   fault:alg-none → alg, signature: expected none, empty, got none, empty: MATCH
   check:   fault:no-ath → ath present: expected no, got no: MATCH
   check:   fault:no-ath → still signed correctly: expected yes, got yes: MATCH
   check:   fault:method-get → htm: expected GET, got GET: MATCH
   check:   fault:other-content → signature verifies: expected no, got no: MATCH
   check:   registration signature is not a JWS (no dots): expected yes, got yes: MATCH

== Broker health  [developer]
   sent:    GET /v1/health
   answer:  HTTP 200
   check:   HTTP status: expected 200, got 200: MATCH

RESULT: all 29 checks matched
[command exit status: 0]
```

### vps verdict

PASS (VPS, run 2) — Python 3.12.13, httpx 0.29.0, cryptography 51.0.1; fingerprint, proof-builder and fault self-checks all matched (28 of 28 offline); with the bare broker, health HTTP 200 (29 of 29).
