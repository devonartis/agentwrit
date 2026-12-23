# Cancelling an agent stops what it handed on: stories

Chain under test: A hands read access to B, B to C, C to D. E is unrelated.

- S1 [PRECONDITION] Operator registers an app; five agents register; the access is handed on A to B to C to D.
- S2 [PRECONDITION] An outside service accepts every one of these tokens before any cancel.
- S3 [ACCEPTANCE] Operator cancels agent B. The outside service rejects B's token and the tokens B's hand-off reached (C and D).
- S4 [ACCEPTANCE] The outside service still accepts A's token, C's own registration token and unrelated agent E's token. A can still hand access to E.
- S5 [ACCEPTANCE] C cannot use the cancelled access to hand anything on.
- S6 [ACCEPTANCE] After a broker restart the same tokens are still rejected and the same tokens still accepted.
