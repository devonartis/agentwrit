# P06-PC1 — Compiled binaries and host tools [PRECONDITION]

**Who:** The developer preparing the test run.

**What:** Build the broker, the operator command-line tool and the small signing helper that agents use to prove who they are, from the exact code on this branch, and record which commit that is. Check the host tools the test helpers need.

**Why:** If we test an old build, every result below says nothing about this fix and nobody would notice.

**How to run:** From the repo root, run each build, record the commit, then ask each tool for its version.

**Expected:** Everything builds with no error, the commit is recorded, and every tool prints a version.

## Test Output

### Build and tool versions (once, both modes)
```
$ export GOTOOLCHAIN=go1.26.12; go build -o bin/broker ./cmd/broker && echo "broker built" && go build -o bin/awrit ./cmd/awrit && echo "awrit built" && go build -o bin/edsign ./tests/sec-l2b/edsign && echo "edsign built" && echo "commit under test: $(git rev-parse --short HEAD)" && go version && curl --version | head -1 && jq --version && openssl version && git --version
broker built
awrit built
edsign built
commit under test: a51d42c
go version go1.26.12 darwin/arm64
curl 8.14.1 (x86_64-apple-darwin26.0) libcurl/8.14.1 LibreSSL/3.3.6 (SecureTransport) zlib/1.2.12 nghttp2/1.69.0
jq-1.7.1-apple
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
git version 2.55.0
[command exit status: 0]
```

## Verdict

PASS — broker, awrit and edsign built from commit a51d42c with Go 1.26.12; curl, jq 1.7.1, openssl and git present.
