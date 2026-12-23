# Every permission in the audit log can be read: evidence

**Who:** an operator, an application and its agents, an outside service, and an auditor who reads the database.
**What:** permissions whose names hold words such as "secret" or "password" are granted and refused, then read back from the audit log.
**Why:** if a permission's name can cut a log entry short, an agent can hide what it was given from the people who check it.
**How to run:** `uv run --no-project tests/audit-permission-list/live.py container` (or `binary`, after building `./bin/broker`, `./bin/awrit`, `./bin/edsign`).
**Expected:** every list shows every permission, real secrets in other places stay hidden, the chain stays unbroken.

| Run | Result | File |
|---|---|---|
| Container | 36 of 36 passed | [container.md](container.md) |
| Bare binary, started on the earlier version to check its saved entries | 37 of 37 passed | [binary.md](binary.md) |
