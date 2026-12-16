# P0-4 — Only Agent Tokens Can Be Renewed: Live Test Evidence

**Branch:** `fix/p0-4-admin-app-renewal`
**Stories:** `../user-stories.md`
**Modes:** container first (`./scripts/stack_up.sh`), bare binary second (`./bin/broker`).

## Story Results

| Story | Description | Persona | Tool | Container | Bare binary |
|---|---|---|---|---|---|
| P04-PC1 | Compiled binaries and host tools | Developer | go build, shell | NOT RUN | NOT RUN |
| P04-PC2 | Container broker up, fresh state | Developer | docker compose | NOT RUN | n/a |
| P04-PC3 | Bare broker up, fresh state | Developer | ./bin/broker | n/a | NOT RUN |
| P04-PC4 | Published Python package installs | Developer | pip | NOT RUN | NOT RUN |
| P04-PC5 | awrit reaches broker, app registered | Operator | awrit | NOT RUN | NOT RUN |
| P04-S1 | Operator and app tokens refused at renewal | Security Reviewer | curl | NOT RUN | NOT RUN |
| P04-S2 | Refused renewal does not cancel the token | Security Reviewer | curl | NOT RUN | NOT RUN |
| P04-S3 | Stolen operator token dies on time | Security Reviewer | curl | NOT RUN | NOT RUN |
| P04-S4 | Seed operator token refused | Security Reviewer | curl | NOT RUN | NOT RUN |
| P04-S5 | Refusal in the audit log with its owner | Operator | awrit | NOT RUN | NOT RUN |
| P04-S6 | Operator keeps working across lifetimes | Operator | awrit | NOT RUN | NOT RUN |
| P04-S7 | App signs in again after expiry | App | curl | NOT RUN | NOT RUN |
| P04-S8 | SDK agent renews; outside service accepts | Developer | Python SDK | NOT RUN | NOT RUN |

## Open Issues

None yet.
