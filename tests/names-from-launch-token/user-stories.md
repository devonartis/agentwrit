# Stories: task names come from the launch token (security list row 6)

Written before the code, from the five "done means" rows of the design. Container first, then the bare binary.

| Id | Tag | Who | Story | Pass when |
|----|-----|-----|-------|-----------|
| PC1 | PRECONDITION | Operator | Start the broker and register an app | Broker healthy, app credentials issued |
| S1 | ACCEPTANCE | App, agent | The app names the task; the agent signs up sending no names | Token and audit entries carry the app's names |
| S2 | ACCEPTANCE | Agent | The agent claims another task or orchestrator | 403 `name_mismatch`, no token, refusal logged under the app's task; the same launch token then works |
| S3 | ACCEPTANCE | App | Create a launch token with a missing or unusable name | 400, no launch token returned |
| S4 | ACCEPTANCE | Operator | Cancel task B while agents run on A and B | A still works, B is refused |
| S5 | ACCEPTANCE | Outside service | Check an agent's token at a separate service program | The service sees the app's task name |
| S6 | ACCEPTANCE | Agent | Sends matching names (old client style) | Token issued |

Renew and hand-off are not changed; S4 and S5 use tokens whose names came from the launch token.
