# P03-PC1 — Programs and tools are ready [PRECONDITION]

**Mode:** both (done once; the same programs serve Container and VPS mode)

**Who:** The developer preparing the test run.

**What:** Build the broker, the operator tool and the small signing helper from this branch, record which commit they came from, check that each command-line tool the stories use is installed, and check that the published `agentwrit` Python package (0.3.0) installs from the public package index.

**Why:** If we test an old build, every result in this folder says nothing about the fix. If the Python package does not install, the outside-consumer proof (P03-S8) cannot be made, and the owner must hear that instead of seeing it skipped.

**How to run:** From the repo root, build the three programs into `./bin` with `go build` (never `go run`), print the commit, ask each tool for its version, and ask `uv` to run a one-line Python check against the published package.

**Expected:** All three programs build with no error. Each tool prints a version. The last command prints `agentwrit 0.3.0`.

## Test Output — done once (serves both modes)

### once: build the programs, check the tools and the published SDK
```
$ go build -o bin/broker ./cmd/broker
go: writing stat cache: open <go module cache>/cache/download/<this module>/@v/v0.0.0-20261216134220-49e90c2ae161.info382402749.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
go: writing stat cache: open <go module cache>/cache/download/<this module>/@v/v0.0.0-20261216134220-49e90c2ae161.info575665323.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/edsign ./tests/sec-l2b/edsign
go: writing stat cache: open <go module cache>/cache/download/<this module>/@v/v0.0.0-20261216134220-49e90c2ae161.info880815846.tmp: operation not permitted
[command exit status: 0]
$ git rev-parse --short HEAD
49e90c2
[command exit status: 0]
$ git status --short -- cmd internal go.mod go.sum
[command exit status: 0]
$ ls -l bin/broker bin/awrit bin/edsign | awk "{print \$6, \$7, \$8, \$9}"
Dec 16 08:44 bin/awrit
Dec 16 08:44 bin/broker
Dec 16 08:44 bin/edsign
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
$ uv run --no-project --with agentwrit==0.3.0 python -c "import agentwrit, importlib.metadata as m; print(\"agentwrit\", m.version(\"agentwrit\"))"
agentwrit 0.3.0
[command exit status: 0]
```

### verdict

PASS — All three programs built from commit 49e90c2 with exit status 0 (the "writing stat cache ... operation not permitted" lines are the command sandbox refusing a cache write in the user's Go module folder; the build itself succeeded and the binaries carry this session's timestamp). There are no uncommitted changes under `cmd`, `internal`, `go.mod` or `go.sum`, so the binaries are exactly the commit. curl, jq 1.8.2, openssl, uv each printed a version, and the published package installed from the public index and reported `agentwrit 0.3.0`.

## Re-run on 87d2735 — once, both mode

### once, both (87d2735): build the programs, check the tools and the published SDK
```
$ go build -o bin/broker ./cmd/broker
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
[command exit status: 0]
$ go build -o bin/edsign ./tests/sec-l2b/edsign
[command exit status: 0]
$ git rev-parse --short HEAD
87d2735
[command exit status: 0]
$ git status --short -- cmd internal go.mod go.sum
[command exit status: 0]
$ ls -l bin/broker bin/awrit bin/edsign | awk "{print \$6, \$7, \$8, \$9}"
Dec 16 09:20 bin/awrit
Dec 16 09:20 bin/broker
Dec 16 09:20 bin/edsign
[command exit status: 0]
$ date +"%b %d %H:%M"
Dec 16 09:20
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
$ uv run --no-project --with agentwrit==0.3.0 python -c "import agentwrit, importlib.metadata as m; print('agentwrit', m.version('agentwrit'))"
Downloading cryptography (7.6MiB)
 Downloaded cryptography
Installed 11 packages in 7ms
agentwrit 0.3.0
[command exit status: 0]
```

### once verdict (87d2735)

PASS — All three programs were rebuilt from commit 87d2735 with exit status 0, with no uncommitted change under `cmd`, `internal`, `go.mod` or `go.sum`; the binaries carry this run's timestamp. Each tool printed a version and the published package reported `agentwrit 0.3.0`.

### note (87d2735, added at the end of the run)

The checkout gained uncommitted edits to `docs/common-tasks.md`, `docs/design-decisions.md` and `docs/troubleshooting.md` (not made by the tester). Nothing under `cmd`, `internal`, `go.mod` or `go.sum` changed, and HEAD was still 87d2735 at the end of the run.
