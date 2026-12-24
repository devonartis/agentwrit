# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in AgentWrit, please report it responsibly through a private channel rather than using public issue trackers:

1. **Preferred — [GitHub Security Advisory](https://github.com/devonartis/agentwrit/security/advisories/new):** open a private advisory directly on the repository. This keeps the report private to maintainers and lets us coordinate a fix and disclosure in one place.
2. **Email:** **security@agentwrit.com** if you prefer not to use GitHub.

**We ask that you:**
- Provide detailed information about the vulnerability
- Include steps to reproduce (if applicable)
- Allow us 90 days to develop and release a fix
- Refrain from public disclosure during this period
- Contact us directly if you don't receive a response within 7 days

All vulnerability reports are taken seriously and will be investigated promptly.

## Supported Versions

| Version | Status | Security Updates |
|---------|--------|------------------|
| 2.0.x   | Current | Yes |

`2.0.0` is the only tagged release. Security patches land on the `2.0.x` line; run the latest `2.0.x` to receive them. Earlier version lines were never published.

## What Constitutes a Security Vulnerability

We consider the following as security vulnerabilities:

- **Authentication Bypass**: Mechanisms allowing unauthenticated access to protected operations
- **Token Forgery**: Ability to create valid tokens without proper authorization
- **Scope Escalation**: Obtaining permissions beyond those granted by a token
- **Audit Trail Tampering**: Changing or removing audit events without write access to the database file, or a change to the file that the startup check should find and does not
- **Signature Verification Bypass**: Circumventing Ed25519 signature validation
- **State Injection**: Injecting or manipulating broker state through API calls
- **Cryptographic Weaknesses**: Flaws in token generation, signing, or validation
- **Access Control Flaws**: Improper validation of token claims or scopes

## What Is NOT a Security Vulnerability

The following items are **not** considered security vulnerabilities:

- **Denial of Service against single-instance brokers**: The broker is designed to run as a single instance in trusted environments
- **Issues requiring physical access**: Attacking the host system or underlying infrastructure
- **Social engineering**: Techniques that manipulate users outside the system
- **Client-side vulnerabilities**: Issues in applications using AgentWrit that don't stem from AgentWrit itself
- **Configuration errors**: Improper deployment or configuration by operators
- **Third-party dependency vulnerabilities**: These should be reported to the maintainers of those dependencies

## Security Design Principles

AgentWrit is built on these core security principles:

1. **Short-Lived Tokens**: Authorization tokens have bounded lifetimes to limit exposure
2. **Ed25519 Signatures**: All tokens are cryptographically signed using Ed25519
3. **Scope Attenuation**: Token scopes are validated against requested operations
4. **Zero-Trust Validation**: Every request is validated independently; no trust is cached
5. **Tamper-Evident Audit Trail**: Issuing, handing on and revoking credentials, and most refusals, are recorded in a hash chain, and the broker checks the whole log at every start ([limits](docs/concepts.md#what-the-chain-does-not-show))
6. **Minimal State**: The broker maintains only essential state to reduce attack surface
7. **Defense in Depth**: Multiple validation layers protect against bypass attempts

## Known Limitations

Users should be aware of these limitations when deploying AgentWrit:

- **Audit Trail**: It is tamper-evident, not protected against change. Someone who can write to the database file can change it, and a change made while the broker is stopped is not found if every later hash is recomputed or if events are cut off the end. Send the broker log to another machine to detect both. See [what the chain does not show](docs/concepts.md#what-the-chain-does-not-show).
- **Single Broker Instance**: The broker is designed as a single instance within a secure network. It does not support clustering, horizontal scaling or a second broker running for failover: nonces, registered agents and revocations are held by each process. Plan for restarts.
- **Signing Key Persistence**: The broker loads or creates an Ed25519 key at `AA_SIGNING_KEY_PATH` (default `./signing.key`). Persist this file across restarts so previously issued tokens remain valid; losing or rotating the key invalidates outstanding JWTs.
- **Persistence Model**: Audit events, revocations and apps persist to SQLite via `AA_DB_PATH`. Registered agents, launch tokens, nonces and used key proofs are kept in memory only and are gone after a restart. Some operational details may still be reset on upgrade; see operator docs for your deployment.
- **X-Forwarded-For Trust**: The broker trusts `X-Forwarded-For` headers to tell callers apart when it limits the rate of operator sign-ins. The audit log does not record addresses. Put the broker behind a reverse proxy that sets this header itself.
- **Rate Limiting**: Selected endpoints (for example admin authentication) use built-in rate limiting. Additional throttling at the load balancer or reverse proxy is still recommended for production.

For tracked operational issues and tech debt, see the project issue tracker on GitHub (this repository does not ship a separate `KNOWN-ISSUES.md` on `main`).

## Threat Model

For detailed information about AgentWrit's threat model, security assumptions, and architectural security considerations, see [docs/concepts.md](docs/concepts.md).

## Encrypted Communications

For sensitive security correspondence, you may request a PGP key from **security@agentwrit.com** if you need end-to-end encrypted email.

## Security Updates

Security patches will be released on an as-needed basis. Users should monitor the GitHub releases page and upgrade promptly when patches are available.
