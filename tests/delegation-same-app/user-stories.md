# Delegation stays inside one app: stories

- S1 [PRECONDITION] Operator registers two apps; each has agents.
- S2 [ACCEPTANCE] Agent of app A hands read access to another agent of app A; an outside service accepts it.
- S3 [ACCEPTANCE] Agent of app A tries to hand access to an agent of app B: refused like an unknown agent, no token.
- S4 [ACCEPTANCE] The operator sees the refusal and its real reason in the audit log.
- S5 [ACCEPTANCE] A handed-on token can still be handed on inside the same app, and not outside it.
