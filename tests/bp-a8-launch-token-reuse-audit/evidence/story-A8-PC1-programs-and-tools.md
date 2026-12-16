# A8-PC1 — Programs and tools are ready [PRECONDITION]

**Mode:** both (done once; the same compiled programs serve Container and VPS mode)

**Who:** The developer preparing the test run.

**What:** Build the broker, the operator tool and the small signing helper from this branch, confirm the command-line tools exist, and confirm the two Python packages the outside consumers need install from the public package index.

**Why:** If we test an old build, every result below says nothing about this fix. If the Python packages do not install, the outside-consumer proofs in S4 and S5 cannot be made, and the owner must hear that rather than see them skipped.

**How to run:** From the repo root, build the three programs into `./bin` with `go build` (never `go run`), record the commit, print each tool's version, and ask `uv` to install and import `agentwrit` and `cryptography` from the public index.

**Expected:** All three programs build with no error. Each tool prints a version. The last two commands print `agentwrit` and `cryptography` with their installed versions (`agentwrit` 0.3.0 was the version on 16 Dec).

## Test Output — both modes (done once)

### Build and tool versions
```
$ git rev-parse --short HEAD
da065ad
[command exit status: 0]
$ git status --short -- cmd internal tests/sec-l2b/edsign go.mod go.sum
[command exit status: 0]
$ go version
go version go1.26.5 darwin/arm64
[command exit status: 0]
$ go build -o bin/broker ./cmd/broker
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216125307-da065ad7eabc.info789764219.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216125307-da065ad7eabc.info297478209.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/edsign ./tests/sec-l2b/edsign
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216125307-da065ad7eabc.info835685920.tmp: operation not permitted
[command exit status: 0]
$ ls -l bin/broker bin/awrit bin/edsign
-rwxr-xr-x@ 1 <USER>  wheel  15158546 Dec 16 07:54 bin/awrit
-rwxr-xr-x@ 1 <USER>  wheel  21262018 Dec 16 07:54 bin/broker
-rwxr-xr-x@ 1 <USER>  wheel   3208258 Dec 16 07:54 bin/edsign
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
$ uv run --no-project --with agentwrit python -c "import agentwrit, importlib.metadata as m; print(\"agentwrit\", m.version(\"agentwrit\"))"
Downloading cryptography (7.6MiB)
 Downloaded cryptography
Installed 11 packages in 6ms
agentwrit 0.3.0
[command exit status: 0]
$ uv run --no-project --with cryptography python -c "import importlib.metadata as m; print(\"cryptography\", m.version(\"cryptography\"))"
cryptography 48.0.0
[command exit status: 0]
```

### PC1 verdict

PASS (both modes, done once) — The broker, the operator tool and the signing helper were built from commit da065ad (no local changes to the code folders) with exit status 0; the three files carry the build time of this run. curl, jq, openssl and uv each printed a version. `agentwrit` 0.3.0 and `cryptography` 48.0.0 installed from the public package index and imported. Tester note: the "writing stat cache ... operation not permitted" lines are the command sandbox refusing Go a write into its shared download cache; the builds themselves succeeded (exit 0, new binaries).

---

# Run on f244dba

The banner at the top of this file applies unchanged. The programs are rebuilt from commit f244dba (which adds a per-invitation limit on reuse entries) so that every story below tests the new code. Tools and Python packages are checked again because they are cheap to check.

## Test Output — Container mode (f244dba)

### Rebuild from f244dba and tool versions
```
$ git rev-parse --short HEAD
f244dba
[command exit status: 0]
$ git status --short -- cmd internal tests/sec-l2b/edsign go.mod go.sum
[command exit status: 0]
$ go build -o bin/broker ./cmd/broker
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216130738-f244dba29168.info83274509.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216130738-f244dba29168.info924442172.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/edsign ./tests/sec-l2b/edsign
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216130738-f244dba29168.info815917048.tmp: operation not permitted
[command exit status: 0]
$ ls -l bin/broker bin/awrit bin/edsign
-rwxr-xr-x@ 1 <USER>  wheel  15158546 Dec 16 08:08 bin/awrit
-rwxr-xr-x@ 1 <USER>  wheel  21262114 Dec 16 08:08 bin/broker
-rwxr-xr-x@ 1 <USER>  wheel   3208258 Dec 16 08:08 bin/edsign
[command exit status: 0]
$ openssl version
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
[command exit status: 0]
$ uv run --no-project --with agentwrit python -c "import agentwrit, importlib.metadata as m; print(\"agentwrit\", m.version(\"agentwrit\"))"
agentwrit 0.3.0
[command exit status: 0]
$ uv run --no-project --with cryptography python -c "import importlib.metadata as m; print(\"cryptography\", m.version(\"cryptography\"))"
cryptography 48.0.0
[command exit status: 0]
```

### PC1 (f244dba) verdict

PASS (f244dba, both modes, done once) — HEAD is f244dba with no local changes to the code folders; the broker, the operator tool and the signing helper were rebuilt with exit status 0 (new build time 08:08; the broker's size changed, so it is a new build). OpenSSL, `agentwrit` 0.3.0 and `cryptography` 48.0.0 are unchanged. The "stat cache" lines are the sandbox refusing a write to Go's shared cache, as before.

---

# Run on c897d4f

The banner at the top of this file applies unchanged. The programs are rebuilt from commit c897d4f (which adds the counter `agentwrit_launch_token_reuse_attempts_total` on the broker's metrics page). Only PC2, S1 and S7 are re-run on this commit.

## Test Output — Container mode (c897d4f)

### Rebuild from c897d4f
```
$ git rev-parse --short HEAD
c897d4f
[command exit status: 0]
$ git status --short -- cmd internal tests/sec-l2b/edsign go.mod go.sum
[command exit status: 0]
$ go build -o bin/broker ./cmd/broker
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216131849-c897d4fcd45d.info254451880.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216131849-c897d4fcd45d.info88347455.tmp: operation not permitted
[command exit status: 0]
$ go build -o bin/edsign ./tests/sec-l2b/edsign
go: writing stat cache: open <HOME>/go/pkg/mod/cache/download/github.com/<USER>/agentwrit/@v/v0.0.0-20261216131849-c897d4fcd45d.info131037434.tmp: operation not permitted
[command exit status: 0]
$ ls -l bin/broker bin/awrit bin/edsign
-rwxr-xr-x@ 1 <USER>  wheel  15158642 Dec 16 08:19 bin/awrit
-rwxr-xr-x@ 1 <USER>  wheel  21262194 Dec 16 08:19 bin/broker
-rwxr-xr-x@ 1 <USER>  wheel   3208258 Dec 16 08:19 bin/edsign
[command exit status: 0]
$ strings bin/broker | grep -c agentwrit_launch_token_reuse_attempts_total
strings: error: couldn't create cache file '<SYSTEM_TMP> (errno=Operation not permitted)
1
[command exit status: 0]
```

### PC1 (c897d4f) verdict

PASS (c897d4f, both modes, done once) — HEAD is c897d4f with no local changes to the code folders; the three programs were rebuilt with exit status 0 (build time 08:19, new broker size), and the new broker contains the counter name `agentwrit_launch_token_reuse_attempts_total`. Python packages unchanged since the f244dba run (`agentwrit` 0.3.0, `cryptography` 48.0.0). Tester notes: the "stat cache" and `strings` cache-file lines are the sandbox refusing writes to shared caches; a temporary-folder path in the `strings` warning was replaced with <SYSTEM_TMP>.
