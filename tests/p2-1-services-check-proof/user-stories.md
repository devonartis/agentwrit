# P2-1 acceptance stories — outside services check the agent's key proof

Container first, then bare binary. The consumer is a separate service program that only talks to the broker over HTTP.

- **P21-PC1 [PRECONDITION]** The broker starts; an app registers; an agent with its own key gets a token.
- **P21-S1 [ACCEPTANCE]** Developer: the agent calls the service with token and proof; the service accepts.
- **P21-S2 [ACCEPTANCE]** Thief: with only the copied token (no proof, or a proof from another key), the service refuses.
- **P21-S3 [ACCEPTANCE]** Thief: a captured token and proof used a second time, or at another service address, is refused.
- **P21-S4 [ACCEPTANCE]** Dishonest service: a proof the agent made for it, sent to the broker's release route, is refused and the agent keeps working.
- **P21-S5 [ACCEPTANCE]** App: an app token validates without a proof, as before.
- **P21-S6 [ACCEPTANCE]** Agent: renew, hand on and release work with `Authorization: DPoP`; the same token as `Bearer` is refused.
- **P21-S7 [ACCEPTANCE]** Operator: the audit trail shows each refused proof with the agent and reason, and no token, proof or key.
- **P21-S8 [ACCEPTANCE]** Operator: a cancelled token is refused by the service even with a good proof.
