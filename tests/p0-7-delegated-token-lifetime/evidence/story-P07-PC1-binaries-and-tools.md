# P07-PC1 — Compiled binaries and host tools [PRECONDITION]

**Who:** The developer preparing the test run.

**What:** Build the broker, the operator tool and the agent signing helper from the exact code on this branch, record the commit, and check the host tools.

**Why:** Testing an old build proves nothing about this fix, and nobody would notice.

**How to run:** From the repo root, build each program, record the commit, ask each tool for its version.

**Expected:** Everything builds with no error; the commit is recorded; every tool prints a version.

## Test Output
### Build the binaries and record tool versions
```
$ env GOTOOLCHAIN=go1.26.12 go build -o bin/broker ./cmd/broker && env GOTOOLCHAIN=go1.26.12 go build -o bin/awrit ./cmd/awrit && env GOTOOLCHAIN=go1.26.12 go build -o bin/edsign ./tests/sec-l2b/edsign && echo "built: broker awrit edsign" && git rev-parse --short HEAD && curl --version | head -1 && jq --version && openssl version
built: broker awrit edsign
f2c4567
curl 8.14.1 (x86_64-apple-darwin26.0) libcurl/8.14.1 LibreSSL/3.3.6 (SecureTransport) zlib/1.2.12 nghttp2/1.69.0
jq-1.7.1-apple
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
[command exit status: 0]
```

## Verdict

PASS — the broker, the awrit tool and the signing helper all built from this branch (commit f2c4567); curl, jq 1.7.1 and OpenSSL are present.
