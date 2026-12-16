# AN1-PC1 — Programs and tools are ready [PRECONDITION]

Who: The developer preparing the test run.

What: Build the broker, the operator tool and the small signing helper from this branch, confirm the command line tools exist, and confirm the published Python package installs.

Why: If we test an old build, every result that follows says nothing about this fix. If the Python package does not install, the outside-software proof (AN1-S6) cannot be made.

How to run: From the repository folder, run each command below. This check is done once and serves both modes.

Expected: The three programs build with no error, each tool prints a version, and the last command prints "agentwrit 0.3.0".

## Test output (done once, for both modes)

```
$ go build -o bin/broker ./cmd/broker; echo "exit $?"
exit 0
```

```
$ go build -o bin/awrit ./cmd/awrit; echo "exit $?"
exit 0
```

```
$ go build -o bin/edsign ./tests/sec-l2b/edsign; echo "exit $?"
exit 0
```

```
$ git rev-parse --short HEAD
974f79c
```

```
$ git status --short --untracked-files=no
```

```
$ go version
go version go1.26.12 darwin/arm64
```

```
$ go version -m bin/broker | grep -E "^bin/broker|vcs.revision|vcs.modified"
bin/broker: go1.26.12
	build	vcs.revision=974f79cf0f1d48d98b102a78666c01a28ed72c0b
	build	vcs.modified=true
```

```
$ curl --version | head -1
curl 8.7.1 (x86_64-apple-darwin26.0) libcurl/8.7.1 (SecureTransport) LibreSSL/3.3.6 zlib/1.2.12 nghttp2/1.69.0
```

```
$ jq --version
jq-1.8.2
```

```
$ openssl version
OpenSSL 4.1.0 23 Oct 2026 (Library: OpenSSL 4.1.0 23 Oct 2026)
```

```
$ uv --version
uv 0.13.5 (46776a95d 2026-10-21 aarch64-apple-darwin)
```

```
$ uv run --no-project --with agentwrit==0.3.0 python -c "import agentwrit, importlib.metadata as m; print('agentwrit', m.version('agentwrit'))"
agentwrit 0.3.0
```

### Verdict

PASS - All three programs built from commit 974f79c (no tracked file modified; the build is marked modified only because of untracked files in the folder), every tool answered with a version, and the published package is agentwrit 0.3.0.
