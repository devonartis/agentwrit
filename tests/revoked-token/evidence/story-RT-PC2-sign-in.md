# RT-PC2: broker up, operator and app sign in [PRECONDITION]

**Who:** Operator and App

**What:** The broker starts, the operator registers a test app, the app signs in.

**Why:** Nothing else can be tested without this.

**How to run:** `bash tests/revoked-token/live.sh <container|bare> pc2` with a broker running (see `user-stories.md`).

**Expected:** Healthy broker, app registered and signed in, test client agrees.

## container mode (2026-12-23T06:26Z, commit 1870b8e)

```
broker healthy
app registered: rac-6a6117ef3015
app signed in
Downloading cryptography (3.8MiB)
 Downloaded cryptography
Installed 10 packages in 11ms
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
   check:   thumbprint(jwk) = key fingerprint: expected io_NzWI7oLKUHQJVnq8L5AIChjR-PRV-po5zgR6AE7U, got io_NzWI7oLKUHQJVnq8L5AIChjR-PRV-po5zgR6AE7U: MATCH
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
```

## bare mode (2026-12-23T06:28Z, commit 1870b8e)

```
broker healthy
app registered: rab-c14c003b4d61
app signed in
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
   check:   thumbprint(jwk) = key fingerprint: expected Mqeoay26RNuWPlOdh9rqT1OaEdSNncAAbWFROD7Ayok, got Mqeoay26RNuWPlOdh9rqT1OaEdSNncAAbWFROD7Ayok: MATCH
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
```

## Verdict

PASS in both modes: healthy broker, app signed in, all 29 client checks matched.

## container mode (2026-12-24T00:44Z, commit a2be1d3)

```
broker healthy
app registered: rac-41625e676cee
app signed in
== Program and packages  [developer]
   note:    Python 3.13.13, httpx 0.29.0, cryptography 51.0.1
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
   check:   thumbprint(jwk) = key fingerprint: expected TxPW_mD-zb7QZQvUJkPUjjBMCY4gQPbhbTTzjASmfHU, got TxPW_mD-zb7QZQvUJkPUjjBMCY4gQPbhbTTzjASmfHU: MATCH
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
```

## Verdict, container run at a2be1d3

PASS: healthy broker, app signed in, all 29 client checks matched.

## bare mode (2026-12-24T00:52Z, commit 8e6b8f9)

```
broker healthy
app registered: rab-06fc846f7b5f
app signed in
== Program and packages  [developer]
   note:    Python 3.13.13, httpx 0.29.0, cryptography 51.0.1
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
   check:   thumbprint(jwk) = key fingerprint: expected cfaIKs5MXJ14U4HlL1hk-2eTCqERvvAfIJ0iUsNuV58, got cfaIKs5MXJ14U4HlL1hk-2eTCqERvvAfIJ0iUsNuV58: MATCH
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
```

## Verdict, bare run at 8e6b8f9

PASS: healthy broker, app signed in, all 29 client checks matched.
