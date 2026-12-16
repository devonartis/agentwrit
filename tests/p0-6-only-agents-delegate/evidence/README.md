# P0-6 — Only Agents Delegate: Live Test Evidence

**Branch:** `fix/p0-6-only-agents-delegate`
**Stories:** `../user-stories.md`
**Modes:** container first (`./scripts/stack_up.sh`), bare binary second (`./bin/broker`).

## Story Results

| Story | Description | Persona | Tool | Container | Bare binary |
|---|---|---|---|---|---|
| P06-PC1 | Compiled binaries and host tools | Developer | go build, shell | NOT RUN | NOT RUN |
| P06-PC2 | Previous broker version available | Developer | git, go, docker | NOT RUN | NOT RUN |
| P06-PC3 | Container broker up, fresh state | Developer | docker compose | NOT RUN | n/a |
| P06-PC4 | Bare broker up, fresh state | Developer | ./bin/broker | n/a | NOT RUN |
| P06-PC5 | Published Python package installs | Developer | pip | NOT RUN | NOT RUN |
| P06-PC6 | App registered; its agent has a live token | Operator, App | awrit, curl | NOT RUN | NOT RUN |
| P06-S1 | 11 Nov escape refused at delegation | Security Reviewer | curl | NOT RUN | NOT RUN |
| P06-S2 | Only an agent may delegate | Security Reviewer | curl | NOT RUN | NOT RUN |
| P06-S3 | App limit with reserved permissions refused | Operator | awrit | NOT RUN | NOT RUN |
| P06-S4 | App limit cannot be changed to include them | Operator | awrit | NOT RUN | NOT RUN |
| P06-S5 | Pre-upgrade app cannot use its reserved limit | Operator, App | awrit, curl | NOT RUN | NOT RUN |
| P06-S6 | Agent cannot register with a reserved permission | Security Reviewer | curl | NOT RUN | NOT RUN |
| P06-S7 | Pre-upgrade agent token refused at 4 doors | Security Reviewer | curl | NOT RUN | NOT RUN |
| P06-S8 | Refused delegation in the audit log | Operator | awrit | NOT RUN | NOT RUN |
| P06-S9 | Agent delegates narrower to agent | Developer | curl | NOT RUN | NOT RUN |
| P06-S10 | SDK app's agents delegate; service accepts | Developer | Python SDK | NOT RUN | NOT RUN |

## Open Issues

None yet.
