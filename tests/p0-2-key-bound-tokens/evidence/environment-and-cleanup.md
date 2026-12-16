# P0-2 live run — what was started, and the cleanup record

**Who:** The live tester (an agent acting as the operator who starts and stops the test broker).

**What:** Every run of the P0-2 stories needs a brand-new broker: an empty database, a new signing key and a new admin secret, so no earlier test can leak into this one. This file records the Docker containers, volumes and images on the test computer before each mode, what this run built and started, and the cleanup afterwards.

**Why:** The owner's rule is that a test run never touches anything it did not start. Other brokers, demos and unrelated containers live on this computer; stopping or wiping one of them by mistake would destroy someone else's work. This file is the proof that only our own test stack came and went.

**How to run:** From the repo root, pick a fresh work folder for the mode, source `tests/p0-2-key-bound-tokens/env.sh`, then run the setup steps (snapshot, check nothing of ours exists, build, start the broker, register the app) and, at the end of the mode, the teardown steps (teardown, snapshot, compare).

**Expected:** Before each mode: "nothing named p02test, no agentwrit-broker:p02prev, port 18082 free". The broker answers healthy. The operator sees no apps on the fresh broker, registers `p02-app` (secret never shown), then sees it listed. After teardown, the before and after snapshots are identical: everything this run created (compose project `p02test`, image `p02test-broker`, image `agentwrit-broker:p02prev`, the bare broker, the previous-version worktree and `./bin/broker-p02prev`) is gone, and every other container, volume and image is untouched.

Work folders: `$TMPDIR/p02-work-container` and `$TMPDIR/p02-work-vps` (the tester's scratch folder; shown below by name only).

## Container mode — setup

Run at 2026-12-16T21:46:53Z, branch commit 2ebeeaf.

```
$ p02_mode container
mode: container (work folder: $TMPDIR/p02-work-container)
[command exit status: 0]
$ p02_snapshot before
(snapshot before: 8 containers, 5 volumes, 39 images, none of them this run's; includes 8 aa-f00-reg-* images from earlier runs, not ours, left alone. Full listing in the private record.)
[command exit status: 0]
$ p02_check_free
nothing named p02test, no agentwrit-broker:p02prev, port 18082 free
[command exit status: 0]
$ go build -o bin/broker ./cmd/broker
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
[command exit status: 0]
$ git rev-parse --short HEAD
2ebeeaf
[command exit status: 0]
$ echo "previous version (merge-base with develop): $P02_PREV_COMMIT"
previous version (merge-base with develop): b3dee2f
[command exit status: 0]
$ go version
go version go1.26.12 darwin/arm64
[command exit status: 0]
$ curl --version | head -1
curl 8.7.1 (x86_64-apple-darwin26.0) libcurl/8.7.1 (SecureTransport) LibreSSL/3.3.6 zlib/1.2.12 nghttp2/1.69.0
[command exit status: 0]
$ jq --version
jq-1.8.2
[command exit status: 0]
$ uv --version
uv 0.13.5 (46776a95d 2026-10-21 aarch64-apple-darwin)
[command exit status: 0]
$ docker compose version
Docker Compose version v5.7.1
[command exit status: 0]
$ p02_stack_up
 Image p02test-broker Building 
#1 [internal] load local bake definitions
#1 reading from stdin 556B done
#1 DONE 0.0s

#2 [internal] load build definition from Dockerfile
#2 transferring dockerfile: 2.54kB done
#2 DONE 0.0s

#3 [internal] load metadata for docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#3 DONE 0.1s

#4 [internal] load metadata for docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#4 ...

#5 [auth] library/golang:pull token for registry-1.docker.io
#5 DONE 0.0s

#4 [internal] load metadata for docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#4 DONE 0.7s

#6 [internal] load .dockerignore
#6 transferring context: 2B done
#6 DONE 0.0s

#7 [builder 1/6] FROM docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#7 resolve docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031 done
#7 DONE 0.0s

#8 [broker 1/4] FROM docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#8 resolve docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507 done
#8 CACHED

#9 [builder 2/6] WORKDIR /app
#9 CACHED

#10 [internal] load build context
#10 transferring context: 44.62MB 0.3s done
#10 DONE 0.3s

#11 [builder 3/6] COPY go.mod go.sum ./
#11 DONE 0.0s

#12 [builder 4/6] RUN go mod download
#12 ...

#13 [broker 2/4] RUN apk --no-cache upgrade && apk --no-cache add ca-certificates sqlite curl
#13 0.088 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/main/aarch64/APKINDEX.tar.gz
#13 0.473 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/community/aarch64/APKINDEX.tar.gz
#13 0.789 Upgrading critical system libraries and apk-tools:
#13 0.789 (1/1) Upgrading apk-tools (2.14.6-r3 -> 2.14.14-r0)
#13 0.821 Executing busybox-1.37.0-r14.trigger
#13 0.842 Continuing the upgrade transaction with new apk-tools:
#13 0.844 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/main/aarch64/APKINDEX.tar.gz
#13 1.067 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/community/aarch64/APKINDEX.tar.gz
#13 1.244 (1/10) Upgrading musl (1.2.5-r11 -> 1.2.5-r12)
#13 1.288 (2/10) Upgrading busybox (1.37.0-r14 -> 1.37.0-r15)
#13 1.344 Executing busybox-1.37.0-r15.post-upgrade
#13 1.355 (3/10) Upgrading busybox-binsh (1.37.0-r14 -> 1.37.0-r15)
#13 1.443 (4/10) Upgrading alpine-release (3.21.8-r0 -> 3.21.10-r0)
#13 1.467 (5/10) Upgrading ca-certificates-bundle (20260909-r0 -> 20261020-r0)
#13 1.599 (6/10) Upgrading libcrypto3 (3.3.7-r1 -> 3.3.7-r2)
#13 1.740 (7/10) Upgrading libssl3 (3.3.7-r1 -> 3.3.7-r2)
#13 1.802 (8/10) Upgrading ssl_client (1.37.0-r14 -> 1.37.0-r15)
#13 1.832 (9/10) Upgrading zlib (1.3.2-r0 -> 1.4-r0)
#13 1.865 (10/10) Upgrading musl-utils (1.2.5-r11 -> 1.2.5-r12)
#13 1.961 Executing busybox-1.37.0-r15.trigger
#13 1.965 OK: 7 MiB in 15 packages
#13 2.017 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/main/aarch64/APKINDEX.tar.gz
#13 2.173 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/community/aarch64/APKINDEX.tar.gz
#13 2.369 (1/14) Installing ca-certificates (20261020-r0)
#13 2.405 (2/14) Installing brotli-libs (1.1.1-r0)
#13 2.519 (3/14) Installing c-ares (1.34.9-r0)
#13 2.552 (4/14) Installing libunistring (1.2-r0)
#13 2.606 (5/14) Installing libidn2 (2.3.7-r0)
#13 2.637 (6/14) Installing nghttp2-libs (1.69.0-r0)
#13 2.666 (7/14) Installing libpsl (0.21.5-r3)
#13 2.693 (8/14) Installing zstd-libs (1.6.0-r1)
#13 2.737 (9/14) Installing libcurl (8.14.1-r3)
#13 2.776 (10/14) Installing curl (8.14.1-r3)
#13 2.820 (11/14) Installing ncurses-terminfo-base (6.5_p20241006-r3)
#13 2.855 (12/14) Installing libncursesw (6.5_p20241006-r3)
#13 2.893 (13/14) Installing readline (8.2.13-r0)
#13 3.004 (14/14) Installing sqlite (3.48.0-r4)
#13 3.115 Executing busybox-1.37.0-r15.trigger
#13 3.116 Executing ca-certificates-20261020-r0.trigger
#13 3.146 OK: 15 MiB in 29 packages
#13 DONE 3.2s

#14 [broker 3/4] WORKDIR /root/
#14 DONE 0.0s

#12 [builder 4/6] RUN go mod download
#12 DONE 8.4s

#15 [builder 5/6] COPY . .
#15 DONE 0.3s

#16 [builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o broker ./cmd/broker
#16 DONE 4.7s

#17 [broker 4/4] COPY --from=builder /app/broker .
#17 DONE 0.0s

#18 exporting to image
#18 exporting layers
#18 exporting layers 0.3s done
#18 exporting manifest sha256:79db991ce82baec587574daef455fc4cd888c02520e34e4dd697e19eecdb60d0 done
#18 exporting config sha256:848e6cb1e1153fea8dee862824408a997e084babb220690cd0a72808152ddc7f done
#18 exporting attestation manifest sha256:935144fe50a06a27a84464c11263a7c01ebd96470b6692820c43e31b6678cdde done
#18 exporting manifest list sha256:55b70d6bbf7c7225200ac0e69d6ae38468440d07778123c71ecf995dbe2e1ede done
#18 naming to docker.io/library/p02test-broker:latest done
#18 unpacking to docker.io/library/p02test-broker:latest 0.1s done
#18 DONE 0.5s

#19 resolving provenance for metadata file
#19 DONE 0.0s
 Image p02test-broker Built 
 Network p02test_agentwrit-net Creating 
 Volume p02test_broker-data Creating 
 Volume p02test_broker-data Created 
 Network p02test_agentwrit-net Created 
 Container p02test-broker-1 Creating 
 Container p02test-broker-1 Created 
 Container p02test-broker-1 Starting 
 Container p02test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:18082/v1/health
broker healthy (HTTP 200)
[command exit status: 0]
$ ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
[command exit status: 0]
$ p02_app_register
{
  "app_id": "app-p02-app-148e62",
  "name": "",
  "client_id": "pa-093d5e86c401",
  "client_secret": "<kept in the work folder>",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p02-app  app-p02-app-148e62  pa-093d5e86c401  active  read:data:*  1800s      2026-12-16T21:47:13Z
Total: 1
[command exit status: 0]
```

### container verdict

Setup OK (container) — Nothing of ours existed before (check printed 'nothing named p02test, no agentwrit-broker:p02prev, port 18082 free'). Broker and awrit built from 2ebeeaf; previous version is b3dee2f. Image p02test-broker built, broker healthy (HTTP 200). Fresh database: 0 apps; operator registered p02-app with read:data:* (secret not shown) and it is listed.

## Note — test program defect found at P02-S4 (container mode)

The test program had a one-line defect: its check "no token in the answer" (p02_client.py line 665) expected the text "none" while the program prints "(none)" when there is no token. Found at P02-S4, the first story with a refusal step; the broker's answer was correct. The lead fixed the line before any story was recorded as failed. P02-S1 to P02-S3 are unaffected (no refusal steps). After that the lead paused the run (security review finding M1 means the broker code will change), so P02-S4 was not re-run on 2ebeeaf; every story will be run again from the start on the new commit.

## Container mode — teardown (run paused by the lead after P02-S4)

Run at 2026-12-16T21:50:27Z, branch commit 2ebeeaf.

```
$ p02_teardown
 Container p02test-broker-1 Stopping 
 Container p02test-broker-1 Stopped 
 Container p02test-broker-1 Removing 
 Container p02test-broker-1 Removed 
 Volume p02test_broker-data Removing 
 Network p02test_agentwrit-net Removing 
 Volume p02test_broker-data Removed 
 Image p02test-broker:latest Removing 
 Image p02test-broker:latest Removed 
 Network p02test_agentwrit-net Removed 
test program files removed from $TMPDIR/.../client
teardown done (mode: container)
[command exit status: 0]
$ p02_snapshot after
(snapshot after: 8 containers, 5 volumes, 39 images, none of them this run's; includes 8 aa-f00-reg-* images from earlier runs, not ours, left alone. Full listing in the private record.)
[command exit status: 0]
$ diff "$P02_WORK/snapshot-before.txt" "$P02_WORK/snapshot-after.txt"
[command exit status: 0]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" --max-time 3 "$BROKER_URL/v1/health"
HTTP 000
[command exit status: 7]
$ docker network ls --filter name=p02test --format "{{.Name}}"
[command exit status: 0]
$ git worktree list
<repo>                                                                 2ebeeaf [fix/p0-2-key-bound-tokens]
<other-tool-worktree-1> eb7e5f7 (detached HEAD)
<other-tool-worktree-2>                                6e9d48f [spec-graph-agentwrit-import]
[command exit status: 0]
```

### container verdict

Teardown OK (container) — The p02test container, network, volume and p02test-broker image were removed, and the test program's keys, tokens and proofs were wiped. The before and after snapshots are identical (diff printed nothing), port 18082 answers nothing (HTTP 000), and no p02test network remains. No previous-version worktree, image or ./bin/broker-p02prev was created (P02-T3/S16 were never reached); the other worktrees listed belong to other tools and were untouched. VPS mode was not started. Left in the tester's scratch folder: the admin secret, app.env, snapshots (secrets of a broker that no longer exists). ./bin/broker and ./bin/awrit were rebuilt from 2ebeeaf; they are git-ignored and will be rebuilt for the new commit.

# Run 2 on dd5c9e0

Run 1 (above) is superseded. Run 2 uses fresh work folders `$TMPDIR/p02-work-container-r2` and `$TMPDIR/p02-work-vps-r2` (new admin secret, empty database, new signing key) and the updated env.sh (container broker published on 127.0.0.1 only; teardown also stops the previous-version broker).

## Run 2 on dd5c9e0 — Container mode — setup

Run at 2026-12-16T21:54:33Z, branch commit dd5c9e0.

```
$ p02_mode container
mode: container (work folder: $TMPDIR/p02-work-container-r2)
[command exit status: 0]
$ p02_snapshot before
(snapshot before: 8 containers, 5 volumes, 39 images, none of them this run's; includes 8 aa-f00-reg-* images from earlier runs, not ours, left alone. Full listing in the private record.)
[command exit status: 0]
$ p02_check_free
nothing named p02test, no agentwrit-broker:p02prev, port 18082 free
[command exit status: 0]
$ go build -o bin/broker ./cmd/broker
[command exit status: 0]
$ go build -o bin/awrit ./cmd/awrit
[command exit status: 0]
$ git rev-parse --short HEAD
dd5c9e0
[command exit status: 0]
$ echo "previous version (merge-base with develop): $P02_PREV_COMMIT"
previous version (merge-base with develop): b3dee2f
[command exit status: 0]
$ go version
go version go1.26.12 darwin/arm64
[command exit status: 0]
$ curl --version | head -1
curl 8.7.1 (x86_64-apple-darwin26.0) libcurl/8.7.1 (SecureTransport) LibreSSL/3.3.6 zlib/1.2.12 nghttp2/1.69.0
[command exit status: 0]
$ jq --version
jq-1.8.2
[command exit status: 0]
$ uv --version
uv 0.13.5 (46776a95d 2026-10-21 aarch64-apple-darwin)
[command exit status: 0]
$ docker compose version
Docker Compose version v5.7.1
[command exit status: 0]
$ p02_stack_up
 Image p02test-broker Building 
#1 [internal] load local bake definitions
#1 reading from stdin 556B done
#1 DONE 0.0s

#2 [internal] load build definition from Dockerfile
#2 transferring dockerfile: 2.54kB done
#2 DONE 0.0s

#3 [internal] load metadata for docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#3 DONE 0.0s

#4 [internal] load metadata for docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#4 DONE 0.1s

#5 [internal] load .dockerignore
#5 transferring context: 2B done
#5 DONE 0.0s

#6 [builder 1/6] FROM docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
#6 resolve docker.io/library/golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031 done
#6 DONE 0.0s

#7 [broker 1/4] FROM docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507
#7 resolve docker.io/library/alpine:3.21@sha256:ce64758a109eb420d874a118f87920e625e12d3634e03b4a5573fd9f6e5d3507 done
#7 CACHED

#8 [builder 2/6] WORKDIR /app
#8 CACHED

#9 [internal] load build context
#9 transferring context: 38.97MB 0.3s done
#9 DONE 0.3s

#10 [builder 3/6] COPY go.mod go.sum ./
#10 DONE 0.0s

#11 [builder 4/6] RUN go mod download
#11 ...

#12 [broker 2/4] RUN apk --no-cache upgrade && apk --no-cache add ca-certificates sqlite curl
#12 0.103 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/main/aarch64/APKINDEX.tar.gz
#12 0.393 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/community/aarch64/APKINDEX.tar.gz
#12 0.703 Upgrading critical system libraries and apk-tools:
#12 0.703 (1/1) Upgrading apk-tools (2.14.6-r3 -> 2.14.14-r0)
#12 0.805 Executing busybox-1.37.0-r14.trigger
#12 0.835 Continuing the upgrade transaction with new apk-tools:
#12 0.837 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/main/aarch64/APKINDEX.tar.gz
#12 0.996 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/community/aarch64/APKINDEX.tar.gz
#12 1.240 (1/10) Upgrading musl (1.2.5-r11 -> 1.2.5-r12)
#12 1.346 (2/10) Upgrading busybox (1.37.0-r14 -> 1.37.0-r15)
#12 1.401 Executing busybox-1.37.0-r15.post-upgrade
#12 1.418 (3/10) Upgrading busybox-binsh (1.37.0-r14 -> 1.37.0-r15)
#12 1.440 (4/10) Upgrading alpine-release (3.21.8-r0 -> 3.21.10-r0)
#12 1.463 (5/10) Upgrading ca-certificates-bundle (20260909-r0 -> 20261020-r0)
#12 1.494 (6/10) Upgrading libcrypto3 (3.3.7-r1 -> 3.3.7-r2)
#12 1.652 (7/10) Upgrading libssl3 (3.3.7-r1 -> 3.3.7-r2)
#12 1.692 (8/10) Upgrading ssl_client (1.37.0-r14 -> 1.37.0-r15)
#12 1.719 (9/10) Upgrading zlib (1.3.2-r0 -> 1.4-r0)
#12 1.747 (10/10) Upgrading musl-utils (1.2.5-r11 -> 1.2.5-r12)
#12 1.850 Executing busybox-1.37.0-r15.trigger
#12 1.855 OK: 7 MiB in 15 packages
#12 1.907 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/main/aarch64/APKINDEX.tar.gz
#12 2.061 fetch https://dl-cdn.alpinelinux.org/alpine/v3.21/community/aarch64/APKINDEX.tar.gz
#12 2.318 (1/14) Installing ca-certificates (20261020-r0)
#12 2.400 (2/14) Installing brotli-libs (1.1.1-r0)
#12 2.443 (3/14) Installing c-ares (1.34.9-r0)
#12 2.472 (4/14) Installing libunistring (1.2-r0)
#12 2.521 (5/14) Installing libidn2 (2.3.7-r0)
#12 2.551 (6/14) Installing nghttp2-libs (1.69.0-r0)
#12 2.578 (7/14) Installing libpsl (0.21.5-r3)
#12 2.605 (8/14) Installing zstd-libs (1.6.0-r1)
#12 2.729 (9/14) Installing libcurl (8.14.1-r3)
#12 2.769 (10/14) Installing curl (8.14.1-r3)
#12 2.806 (11/14) Installing ncurses-terminfo-base (6.5_p20241006-r3)
#12 2.904 (12/14) Installing libncursesw (6.5_p20241006-r3)
#12 2.946 (13/14) Installing readline (8.2.13-r0)
#12 3.004 (14/14) Installing sqlite (3.48.0-r4)
#12 3.242 Executing busybox-1.37.0-r15.trigger
#12 3.243 Executing ca-certificates-20261020-r0.trigger
#12 3.270 OK: 15 MiB in 29 packages
#12 DONE 3.3s

#13 [broker 3/4] WORKDIR /root/
#13 DONE 0.0s

#11 [builder 4/6] RUN go mod download
#11 DONE 8.6s

#14 [builder 5/6] COPY . .
#14 DONE 0.2s

#15 [builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o broker ./cmd/broker
#15 DONE 4.8s

#16 [broker 4/4] COPY --from=builder /app/broker .
#16 DONE 0.0s

#17 exporting to image
#17 exporting layers
#17 exporting layers 0.3s done
#17 exporting manifest sha256:23f0d25aedb1fa55fcf8b1580642b772fb3c415ac79cf8456d16b28a394190eb done
#17 exporting config sha256:5c7f0c951cda99241bed089979edc61973bbdf26af0f0f87fc41193fb8e5be98 done
#17 exporting attestation manifest sha256:22b59c34e77f681f2353c913afcbd05fd0531bbd780e48f397e8b7648d2b75cc done
#17 exporting manifest list sha256:8bb1efd54c375a42d7b2de05005cdef1cbbe35912ee3a7691658b9a525b703fb done
#17 naming to docker.io/library/p02test-broker:latest done
#17 unpacking to docker.io/library/p02test-broker:latest 0.1s done
#17 DONE 0.5s

#18 resolving provenance for metadata file
#18 DONE 0.0s
 Image p02test-broker Built 
 Network p02test_agentwrit-net Creating 
 Volume p02test_broker-data Creating 
 Volume p02test_broker-data Created 
 Network p02test_agentwrit-net Created 
 Container p02test-broker-1 Creating 
 Container p02test-broker-1 Created 
 Container p02test-broker-1 Starting 
 Container p02test-broker-1 Started 
Stack is up.
Broker health: curl http://127.0.0.1:127.0.0.1:18082/v1/health
broker healthy (HTTP 200)
[command exit status: 0]
$ ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
[command exit status: 0]
$ p02_app_register
{
  "app_id": "app-p02-app-feb07b",
  "name": "",
  "client_id": "pa-32f15bc08324",
  "client_secret": "<kept in the work folder>",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p02-app  app-p02-app-feb07b  pa-32f15bc08324  active  read:data:*  1800s      2026-12-16T21:54:52Z
Total: 1
[command exit status: 0]
```

### container verdict

Setup OK (container, run 2) — Nothing of ours existed before. Broker and awrit built from dd5c9e0; previous version b3dee2f. Image p02test-broker built and broker healthy (HTTP 200). 'docker port p02test-broker-1' shows 8080/tcp -> 127.0.0.1:18082 (published on this computer only). Fresh database: 0 apps; operator registered p02-app with read:data:* (secret not shown), listed. Cosmetic: stack_up.sh's closing hint prints 'http://127.0.0.1:127.0.0.1:18082' because AA_HOST_PORT now carries the address; the message only, not the binding.

## Run 2 on dd5c9e0 — Container mode — teardown

Run at 2026-12-16T21:58:15Z, branch commit dd5c9e0.

```
$ p02_teardown
 Container p02test-broker-1 Stopping 
 Container p02test-broker-1 Stopped 
 Container p02test-broker-1 Removing 
 Container p02test-broker-1 Removed 
 Volume p02test_broker-data Removing 
 Network p02test_agentwrit-net Removing 
 Volume p02test_broker-data Removed 
 Image p02test-broker:latest Removing 
 Image p02test-broker:latest Removed 
 Network p02test_agentwrit-net Removed 
Untagged: agentwrit-broker:p02prev
Deleted: sha256:3aba9105d89a89cee58d0055c5b2596615e6305a7618c0c820590c78b8179521
worktree removed
removed ./bin/broker-p02prev
test program files removed from $TMPDIR/.../thief18
test program files removed from $TMPDIR/.../client
teardown done (mode: container)
[command exit status: 0]
$ p02_snapshot after
(snapshot after: 8 containers, 5 volumes, 39 images, none of them this run's; includes 8 aa-f00-reg-* images from earlier runs, not ours, left alone. Full listing in the private record.)
[command exit status: 0]
$ diff "$P02_WORK/snapshot-before.txt" "$P02_WORK/snapshot-after.txt"
[command exit status: 0]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" --max-time 3 "$BROKER_URL/v1/health"
HTTP 000
[command exit status: 7]
$ docker network ls --filter name=p02test --format "{{.Name}}"
[command exit status: 0]
$ git worktree list
<repo>                                                                 dd5c9e0 [fix/p0-2-key-bound-tokens]
<other-tool-worktree-1> eb7e5f7 (detached HEAD)
<other-tool-worktree-2>                                6e9d48f [spec-graph-agentwrit-import]
[command exit status: 0]
```

### container verdict

Teardown OK (container, run 2) — Removed: p02test container, network and volume, image p02test-broker, image agentwrit-broker:p02prev, the previous-version worktree, ./bin/broker-p02prev, and the test program's keys/tokens/proofs (its own folder and the thief's). Snapshots before and after identical (diff printed nothing); port 18082 answers nothing; no p02test network; only the two pre-existing worktrees of other tools remain.

## Run 2 on dd5c9e0 — VPS (bare binary) mode — setup

Run at 2026-12-16T21:58:26Z, branch commit dd5c9e0.

```
$ p02_mode vps
mode: vps (work folder: $TMPDIR/p02-work-vps-r2)
[command exit status: 0]
$ p02_snapshot before
(snapshot before: 8 containers, 5 volumes, 39 images, none of them this run's; includes 8 aa-f00-reg-* images from earlier runs, not ours, left alone. Full listing in the private record.)
[command exit status: 0]
$ p02_check_free
nothing named p02test, no agentwrit-broker:p02prev, port 18082 free
[command exit status: 0]
$ git rev-parse --short HEAD
dd5c9e0
[command exit status: 0]
$ ls -l bin/broker bin/awrit
(bin/awrit present, built Dec 16 16:54; owner column removed in the public copy)
(bin/broker present, built Dec 16 16:54; owner column removed in the public copy)
[command exit status: 0]
$ p02_broker new
broker version: new (mode: vps)
broker healthy (HTTP 200)
[command exit status: 0]
$ ./bin/awrit app list
NAME  APP_ID  CLIENT_ID  STATUS  SCOPES  TOKEN_TTL  CREATED
Total: 0
[command exit status: 0]
$ p02_app_register
{
  "app_id": "app-p02-app-4b3543",
  "name": "",
  "client_id": "pa-f3f0c73e2225",
  "client_secret": "<kept in the work folder>",
  "scopes": [
    "read:data:*"
  ],
  "token_ttl": 1800,
  "status": ""
}
[command exit status: 0]
$ ./bin/awrit app list
NAME     APP_ID              CLIENT_ID        STATUS  SCOPES       TOKEN_TTL  CREATED
p02-app  app-p02-app-4b3543  pa-f3f0c73e2225  active  read:data:*  1800s      2026-12-16T21:58:28Z
Total: 1
[command exit status: 0]
```

### vps verdict

Setup OK (VPS, run 2) — Nothing of ours existed; port 18082 free. ./bin/broker and ./bin/awrit are the ones built from dd5c9e0 at the start of run 2 (16:54 local = 21:54Z). Bare broker started on 127.0.0.1:18082 with a new database and signing key in the fresh work folder; healthy (HTTP 200). Fresh database: 0 apps; operator registered p02-app with read:data:* (secret not shown), listed.

## Run 2 on dd5c9e0 — VPS mode — teardown

Run at 2026-12-16T22:01:31Z, branch commit dd5c9e0.

```
$ p02_teardown
bare broker stopped
worktree removed
removed ./bin/broker-p02prev
test program files removed from $TMPDIR/.../thief18
test program files removed from $TMPDIR/.../client
teardown done (mode: vps)
[command exit status: 0]
```

### env.sh gap: in VPS mode p02_teardown does not remove the agentwrit-broker:p02prev image that p02_build_prev built in this mode (it did not exist at setup: see p02_check_free). Removed here by name.
```
$ docker image rm "$P02_PREV_IMAGE"
Untagged: agentwrit-broker:p02prev
Deleted: sha256:94499c6038fc8cd2169667822638b78c51485aa7cec879caf278af5a12172ee8
[command exit status: 0]
$ p02_snapshot after
(snapshot after: 8 containers, 5 volumes, 39 images, none of them this run's; includes 8 aa-f00-reg-* images from earlier runs, not ours, left alone. Full listing in the private record.)
[command exit status: 0]
$ diff "$P02_WORK/snapshot-before.txt" "$P02_WORK/snapshot-after.txt"
[command exit status: 0]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" --max-time 3 "$BROKER_URL/v1/health"
HTTP 000
[command exit status: 7]
$ curl -s -o /dev/null -w "HTTP %{http_code}\n" --max-time 3 "$P02_PREV_URL/v1/health"
HTTP 000
[command exit status: 7]
$ git worktree list
<repo>                                                                 dd5c9e0 [fix/p0-2-key-bound-tokens]
<other-tool-worktree-1> eb7e5f7 (detached HEAD)
<other-tool-worktree-2>                                6e9d48f [spec-graph-agentwrit-import]
[command exit status: 0]
$ ls bin/
awrit
broker
broker-prev
edsign
[command exit status: 0]
```

### vps verdict

Teardown OK (VPS, run 2) — Bare broker stopped (18082 answers nothing); no previous-version broker on 18083 (never started by this tester; HTTP 000). Worktree and ./bin/broker-p02prev removed; test program files wiped (own and thief folders). The agentwrit-broker:p02prev image built in this mode was removed by name (env.sh's VPS teardown does not remove it: a gap to fix in env.sh). Snapshots before and after identical; only the two pre-existing worktrees of other tools remain. bin/ holds awrit and broker (dd5c9e0, git-ignored) plus broker-prev and edsign, which were there before and were not touched.
