# RL-PC4 — Command-line tools are present [PRECONDITION]

**Mode:** both (same machine for both modes; checked once)

**Who:** The developer.

**What:** Confirm `curl` (sends web requests), `jq` (reads the broker's answers) and `openssl` (makes a random admin secret) are installed.

**Why:** Without them the stories fail for reasons unrelated to the broker, and a failure could be mistaken for a bug.

**How to run:** Ask each tool for its version.

**Expected:** Each prints a version.

## Test Output

### Tool versions
```
$ curl --version | head -1; jq --version; openssl version
curl 8.14.1 (x86_64-apple-darwin26.0) libcurl/8.14.1 LibreSSL/3.3.6 (SecureTransport) zlib/1.2.12 nghttp2/1.69.0
jq-1.7.1-apple
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
[command exit status: 0]
```

## Verdict

PASS — curl 8.14.1, jq 1.7.1 and OpenSSL 4.1.0 are installed. Both modes run on this same machine, so this check covers both.
