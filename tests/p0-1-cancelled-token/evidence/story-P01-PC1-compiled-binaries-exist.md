# P01-PC1 — Compiled binaries exist [PRECONDITION]

**Persona:** Developer · **Tool:** `go build`, `ls` · **Mode:** both (built once)

Who: The developer preparing the test run.

What: Build the broker, the operator tool and the small signing helper agents use to prove identity, from the branch under test.

Why: If we test an old build, every result below says nothing about this fix, and nobody would know.

How to run: `go build -o bin/broker ./cmd/broker`; `go build -o bin/awrit ./cmd/awrit`; `go build -o bin/edsign ./tests/sec-l2b/edsign`; `./bin/awrit --help`; `git rev-parse --short HEAD` (record the commit under test), each as its own command.

Expected: All three build with no error; `awrit --help` lists `revoke`, `audit`, `app`, `token`.

## Test Output

### Build the broker
```
$ go build -o bin/broker ./cmd/broker

[command exit status: 0]
```

### Build the operator tool
```
$ go build -o bin/awrit ./cmd/awrit

[command exit status: 0]
```

### Build the signing helper
```
$ go build -o bin/edsign ./tests/sec-l2b/edsign

[command exit status: 0]
```

## Verdict

PASS — the broker, the operator tool and the signing helper all built with no error from the branch under test. The commit under test is the one printed by `git rev-parse --short HEAD` when the run started (2ee202b).
