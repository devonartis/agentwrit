# Removed app is cut off — stories

- R1 [PRECONDITION] The broker is healthy; the operator registers apps "victim" and "bystander"; both sign in.
- R2 [ACCEPTANCE] Before removal, victim creates a launch token and an agent registers with it.
- R3 [ACCEPTANCE] Operator runs `awrit app remove` on victim. Victim's old token can no longer create a launch token (401).
- R4 [ACCEPTANCE] A launch token victim made before removal registers no agent (401).
- R5 [ACCEPTANCE] An outside service asking the broker to validate victim's old token is told it is not valid.
- R6 [ACCEPTANCE] After a broker restart, victim's old token is still refused.
- R7 [ACCEPTANCE] Bystander still creates launch tokens and registers agents. Victim's already registered agent can no longer renew (401).
- R8 [ACCEPTANCE] The audit log shows the refused invitation use, naming the app.

**R7 was reversed on 2026-12-23.** It first required victim's agent to keep renewing. The owner then decided that removing an app stops its agents too, which is tested in full in `tests/removed-app-stops-agents/`. The evidence files here are from the run before that decision and still show the old expectation (`unchanged by design`, 200).
