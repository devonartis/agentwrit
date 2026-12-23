# Removed app is cut off — stories

- R1 [PRECONDITION] The broker is healthy; the operator registers apps "victim" and "bystander"; both sign in.
- R2 [ACCEPTANCE] Before removal, victim creates a launch token and an agent registers with it.
- R3 [ACCEPTANCE] Operator runs `awrit app remove` on victim. Victim's old token can no longer create a launch token (401).
- R4 [ACCEPTANCE] A launch token victim made before removal registers no agent (401).
- R5 [ACCEPTANCE] An outside service asking the broker to validate victim's old token is told it is not valid.
- R6 [ACCEPTANCE] After a broker restart, victim's old token is still refused.
- R7 [ACCEPTANCE] Bystander still creates launch tokens and registers agents; victim's already registered agent can still renew.
- R8 [ACCEPTANCE] The audit log shows the refused invitation use, naming the app.
