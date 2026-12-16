# P04-PC1 — Compiled binaries and host tools [PRECONDITION]

**Who:** The developer preparing the test run.

**What:** Build the broker, the operator command-line tool and the small signing helper that agents use to prove who they are, from the exact code on this branch. Then check that the small tools the test helpers rely on (curl, jq, openssl) are installed.

**Why:** If we test an old build, every result below says nothing about this fix and nobody would notice. A missing tool shows up later as a confusing result instead of a clear error.

**How to run:** From the repo root, run each build command, record the commit under test, then ask each tool for its version.

**Expected:** All three programs build with no error, the commit is recorded, and every tool prints a version (jq 1.6 or newer).

## Test Output

### Build and tool versions (once, both modes)
```
$ export GOTOOLCHAIN=go1.26.11; go build -o bin/broker ./cmd/broker && echo "broker built" && go build -o bin/awrit ./cmd/awrit && echo "awrit built" && go build -o bin/edsign ./tests/sec-l2b/edsign && echo "edsign built" && echo "commit under test: $(git rev-parse --short HEAD)" && go version && curl --version | head -1 && jq --version && openssl version
broker built
awrit built
edsign built
commit under test: 651e7c8
go version go1.26.11 darwin/arm64
curl 8.14.1 (x86_64-apple-darwin26.0) libcurl/8.14.1 LibreSSL/3.3.6 (SecureTransport) zlib/1.2.12 nghttp2/1.69.0
jq-1.7.1-apple
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
[command exit status: 0]
```

## Verdict

PASS — broker, awrit and edsign built from commit 651e7c8 with the pinned Go 1.26.11; curl, jq 1.7.1 and openssl present.
