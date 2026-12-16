# Evidence — fix/go-1.26.11 (Go toolchain 1.26.10 → 1.26.11)

| | |
|---|---|
| **Who** | The Operator (runs the broker and manages it with `awrit`) and a Developer (calls the broker over HTTP). |
| **What** | This branch moves the Go toolchain that AgentWrit is built with from 1.26.10 to 1.26.11, in `go.mod` and in the Docker builder image. Nothing about how AgentWrit behaves was meant to change. We built the real product and used it the way customers do. |
| **Why** | Go 1.26.10 has a flaw (GO-2026-6859) that can crash an HTTP/1 server through a race in request-size limiting, and the scanner shows the broker reaches it. A crashed broker means no agent can get or check a credential. If the update had broken anything, agents could not get credentials, cancelled credentials might keep working, or the operator could not manage apps. |
| **How to run** | 1. Check out `fix/go-1.26.11`. 2. `./scripts/gates.sh task` with the pinned tools. 3. Build `./bin/broker` and `./bin/awrit`, start the broker on the host, run `./scripts/smoke/core-contract.sh` against it. 4. With `awrit`: `app register`, `app list`, `audit events`, `app remove`. 5. Container mode: build the Docker image and run the same smoke test against it. |
| **Expected** | Every gate passes and `govulncheck` finds nothing; the binary reports `go1.26.11`; the 10-step customer flow passes; the operator can register, list, audit and remove an app. |

**Verdict: PASS in bare-binary mode. Container mode on this Mac: NOT RUN (blocked, see below); the PR's CI container jobs are the container proof, by the owner's decision of 2026-12-06.** Raw output: [`full-testing.log`](full-testing.log).

## What was tested

- **Branch:** `fix/go-1.26.11` at `fb52aa9`, cut from `develop` `399346a`.
- **Date:** 2026-12-07 UTC, on devon-mac-mini (Apple Silicon).

| # | Mode | Check | Result |
|---|---|---|---|
| 1 | — | `gates.sh task`: build, vet, lint, format, contamination, unit tests, gosec, govulncheck, go-mod-verify | PASS — 9 of 9; `govulncheck`: no vulnerabilities found (it reported GO-2026-6859 on 1.26.10) |
| 2 | Bare binary | `./bin/broker` reports its Go version | PASS — `go1.26.11` |
| 3 | Bare binary | Core-contract smoke against the bare binary | PASS — 10 of 10 |
| 4 | Bare binary | Operator: `awrit app register`, `app list`, `audit events`, `app remove` | PASS — all exit 0; app registered, listed active, audit shows `app_registered`, removed |

Tool versions match CI's pins: golangci-lint v1.64.8, gosec v2.25.0, govulncheck v1.1.4.

## What was not tested here, and why

- **Container mode on this Mac.** Docker Desktop's engine could not read the Mac keychain to pull the new `golang:1.26.11-alpine` builder image ("keychain cannot be accessed because the current session does not allow user interaction"), even after the owner unlocked the keychain and reopened Docker Desktop. It was not worked around. The image digest in the Dockerfile was read from Docker Hub's public registry API. The owner decided (2026-12-06) that the CI `docker-build` and `smoke-l25` jobs on this branch's PR, which build the image and run the same core-contract smoke inside a container, serve as the container proof.
- **`gates.sh full`** — the race tests, Docker build, sbom and smoke parts need Docker or tools not run here; CI runs them on the PR.

## Notes

- The admin secret was random, kept in a private scratch file and never printed. The log was scanned for secrets, tokens and local paths: none found.
- `awrit app register --json` returns empty `name` and `status` (already noted on 28 Oct, not caused by this branch).
