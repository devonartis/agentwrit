# Cancelling a chain stops the agent at its root: stories

Chain under test: A hands read access to B, B to C. B also hands its own access to D. E is unrelated. E hands access to A.

- S1 [PRECONDITION] An app registers five agents and the access is handed on.
- S2 [PRECONDITION] An outside service accepts every one of these tokens before any cancel.
- S3 [ACCEPTANCE] Operator cancels the chain of the middle agent B. The outside service rejects B's own token and what B handed to D from it. It still accepts A's token, what A handed to B, and what B passed to C from that.
- S4 [ACCEPTANCE] Operator cancels the chain of agent A. The outside service rejects A's own token, the token A handed to B and the one passed to C. A cannot renew or hand anything on.
- S5 [ACCEPTANCE] The outside service still accepts C's own registration token, unrelated agent E's token and the token E handed to A.
- S6 [ACCEPTANCE] After a broker restart the same tokens are still rejected and the same tokens still accepted.
