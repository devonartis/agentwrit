# P01-PC6 — The operator tool reaches the broker [PRECONDITION]

**Persona:** Operator · **Tool:** `awrit` · **Mode:** both

Who: The operator.

What: The operator lists registered apps with the command-line tool, which signs in with the admin secret behind the scenes.

Why: Every operator step below depends on this. If sign-in fails, nothing after it can be trusted.

How to run: `source tests/p0-1-cancelled-token/env.sh`; `./bin/awrit app list`.

Expected: An empty table and no error on a fresh broker.

## Test Output

### Container mode: the operator lists apps
```
$ ct_exit ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
exit code: 0
[command exit status: 0]
```

## Verdict (container mode)

PASS — the operator listed apps with `awrit` and got an empty table and exit code 0 on a fresh broker.
### Bare-binary mode: the operator lists apps
```
$ ct_exit ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
exit code: 0
[command exit status: 0]
```

## Verdict (bare-binary mode)

PASS — an empty table and exit code 0 on the fresh bare-binary broker.
