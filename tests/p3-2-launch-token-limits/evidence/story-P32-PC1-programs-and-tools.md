# P32-PC1 — Programs and tools are ready [PRECONDITION]

**Mode:** both (done once; the same compiled programs serve Container and VPS runs, and the Container image is built from the same checkout in P32-PC2)

**Who:** The developer preparing the test run.

**What:** Build the broker, the operator tool and the small signing helper from this branch, confirm the command-line tools exist, and confirm the published Python package installs from the public package index.

**Why:** If we test an old build, every result below says nothing about this fix. If the Python package does not install, the outside-consumer proof in P32-S6 cannot be made, and the owner must hear that rather than see it skipped.

**How to run:** From the repo root: build the three programs with `go build` into `./bin/`, record the commit, print each tool's version, then ask `uv` to install the published `agentwrit` package into a throwaway environment and print its version.

**Expected:** All three programs build with no error. Each tool prints a version. The last command prints `agentwrit` and its installed version.

## Test Output

### Build and versions
```
$ go build -o bin/broker ./cmd/broker
go: writing stat cache: open <GOMODCACHE>/cache/download/github.com/devonartis/agentwrit/@v/v0.0.0-20261216122658-24d7607ca81b.info342400205.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
go: writing stat cache: open <GOMODCACHE>/cache/download/github.com/devonartis/agentwrit/@v/v0.0.0-20261216122658-24d7607ca81b.info533689486.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/edsign ./tests/sec-l2b/edsign
go: writing stat cache: open <GOMODCACHE>/cache/download/github.com/devonartis/agentwrit/@v/v0.0.0-20261216122658-24d7607ca81b.info113807102.tmp: operation not permitted
[command exit status: 0]
$ ls -l bin/broker bin/awrit bin/edsign | awk '{print $1, $5, $NF}'
-rwxr-xr-x@ 15158546 bin/awrit
-rwxr-xr-x@ 21261586 bin/broker
-rwxr-xr-x@ 3208258 bin/edsign
[command exit status: 0]
$ git rev-parse --short HEAD
24d7607
[command exit status: 0]
$ git branch --show-current
fix/p3-2-launch-token-limits
[command exit status: 0]
$ curl --version | head -1
curl 8.7.1 (x86_64-apple-darwin26.0) libcurl/8.7.1 (SecureTransport) LibreSSL/3.3.6 zlib/1.2.12 nghttp2/1.69.0
[command exit status: 0]
$ jq --version
jq-1.8.2
[command exit status: 0]
$ openssl version
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
[command exit status: 0]
$ uv --version
uv 0.13.5 (46776a95d 2026-10-21 aarch64-apple-darwin)
[command exit status: 0]
$ uv run --no-project --with agentwrit python -c "import agentwrit, importlib.metadata as m; print('agentwrit', m.version('agentwrit'))"
Downloading cryptography (7.6MiB)
 Downloaded cryptography
Installed 11 packages in 6ms
agentwrit 0.3.0
[command exit status: 0]
```

## Verdict

PASS — The broker, operator tool and signing helper all built from commit 24d7607 on branch fix/p3-2-launch-token-limits (exit 0 each; the "writing stat cache" lines are the sandbox refusing a write to the shared Go download cache, a warning, not a build error). curl, jq, openssl and uv all print versions. The published Python package installed from the public index: agentwrit 0.3.0.
