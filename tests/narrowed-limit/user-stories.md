# Narrowed app limit reaches existing launch tokens — stories

- N1 [PRECONDITION] Broker healthy; operator registers an app allowed to read and write, and a second app; both sign in.
- N2 [ACCEPTANCE] The app makes launch tokens allowing read and write; the operator then narrows the app to read with `awrit app update`.
- N3 [ACCEPTANCE] An agent using an earlier launch token to ask for write is refused (403) and gets no token; the refusal is on the audit record.
- N4 [ACCEPTANCE] The same launch token still registers an agent that asks only for read; an outside service validating it sees no write.
- N5 [ACCEPTANCE] The operator shortens the app's token lifetime; an earlier launch token now gives a token no longer than the new limit.
- N6 [ACCEPTANCE] The other app's launch tokens are unaffected.
