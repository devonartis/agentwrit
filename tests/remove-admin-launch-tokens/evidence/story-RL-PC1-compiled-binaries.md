# RL-PC1 — Compiled binaries exist [PRECONDITION]

**Mode:** both (built once, used by both)

**Who:** The developer preparing the test run.

**What:** Build the two real programs (the broker and the operator's command-line tool `awrit`) and the small signing helper that agents use to prove who they are, all from the branch under test.

**Why:** If we test an old build, every result below says nothing about this change, and nobody would know.

**How to run:** From the repo root, build the three programs with the pinned Go version (1.26.12), ask the operator tool for its help page, and record the commit under test.

**Expected:** All three build with no error. The help page lists `app`, `audit`, `revoke` and `token`, and no launch-token command.

## Test Output

### Build the broker
```
$ env GOTOOLCHAIN=go1.26.12 go build -o bin/broker ./cmd/broker
[command exit status: 0]
```

### Build the operator tool and the signing helper
```
$ env GOTOOLCHAIN=go1.26.12 go build -o bin/awrit ./cmd/awrit; echo "awrit build exit $?"; env GOTOOLCHAIN=go1.26.12 go build -o bin/edsign ./tests/sec-l2b/edsign; echo "edsign build exit $?"; ls -l bin/broker bin/awrit bin/edsign | awk "{print \$6, \$7, \$8, \$9}"; env GOTOOLCHAIN=go1.26.12 go version
awrit build exit 0
edsign build exit 0
Dec 16 06:22 bin/awrit
Dec 16 06:22 bin/broker
Dec 16 06:22 bin/edsign
go version go1.26.12 darwin/arm64
[command exit status: 0]
```

### Operator tool help page, commit under test, time now
```
$ ./bin/awrit --help; git rev-parse --short HEAD; git status --short -- cmd internal scripts docs README.md; date
awrit is the operator CLI for managing the AgentWrit broker.

Usage:
  awrit [command]

Available Commands:
  app         Manage registered apps
  audit       Query audit trail
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  init        Generate admin secret and write config file
  revoke      Revoke tokens (token, agent, task, or chain level)
  token       Token operations (release)

Flags:
  -h, --help   help for awrit
      --json   output raw JSON

Use "awrit [command] --help" for more information about a command.
c18567b
Wed Dec 16 06:22:55 EST 2026
[command exit status: 0]
```

## Verdict

PASS — `./bin/broker`, `./bin/awrit` and `./bin/edsign` built with Go 1.26.12 with no error, at commit `c18567b` with no uncommitted changes to code, scripts or docs. The help page lists `app`, `audit`, `revoke` and `token`; there is no launch-token command.
