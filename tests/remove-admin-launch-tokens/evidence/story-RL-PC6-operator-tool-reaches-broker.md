# RL-PC6 — The operator tool reaches the broker [PRECONDITION]

**Mode:** both (Container section first, VPS section second)

**Who:** The operator.

**What:** The operator lists the registered apps with the command-line tool `awrit`, which signs in with the admin secret behind the scenes.

**Why:** Every operator step below depends on this. If sign-in fails, nothing after it can be trusted.

**How to run:** Source the environment file (it sets the broker address and the admin secret without showing it), then run `./bin/awrit app list`.

**Expected:** An empty table and "Total: 0" on a fresh broker; no error.

## Test Output — Container mode

### Container: operator lists apps
```
$ ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
[command exit status: 0]
```

## Verdict (container)

PASS — `awrit` signed in and listed apps: empty table, "Total: 0", no error.

## Test Output — VPS mode

### VPS: operator lists apps
```
$ ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
[command exit status: 0]
```

## Verdict (VPS)

PASS — `awrit` signed in to the bare broker and listed apps: empty table, "Total: 0", no error.
