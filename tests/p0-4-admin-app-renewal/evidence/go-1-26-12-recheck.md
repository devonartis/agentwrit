# Go 1.26.12 re-check (added to PR #103 by owner decision, 16 Dec 2026)

**Who:** The developer.

**What:** The owner decided to put the Go toolchain bump 1.26.11 → 1.26.12 into the P0-4 pull request, because the merge check for `develop` stays red until it is in (issue #102: three Go standard-library vulnerabilities, fixed in 1.26.12). The bump changes how the broker image is built, so the container is rebuilt from scratch and checked again: the vulnerability scan, the core contract, and the main P0-4 story.

**Why:** A toolchain change can break the build or quietly change behaviour. If the rebuilt image does not start, or P0-4's refusal stops working, the merged result would not be what the evidence above proves.

**How to run:** Run the task gates with Go 1.26.12. Rebuild the container stack from scratch. Run the core-contract smoke test, then story S1 (operator and app tokens at the renew door) and the SDK agent from S8.

**Expected:** All gates pass and `govulncheck` reports no vulnerabilities. The image is built from `golang:1.26.12-alpine`. The core contract passes. S1: both tokens get 403 "only agent tokens can be renewed". The SDK agent still renews.

## Test Output

### Task gates on Go 1.26.12 (summary of `./scripts/gates.sh task`)
```
build PASS · vet PASS · lint PASS · format PASS · contamination PASS · unit-tests PASS · gosec PASS
govulncheck PASS — "No vulnerabilities found. Your code is affected by 0 vulnerabilities."
go-mod-verify PASS
GATE SUMMARY (task mode): PASS 9, FAIL 0, SKIP 0 — RESULT: PASSED
```

### Container mode: fresh rebuild on golang:1.26.12-alpine, health, Go version inside the build
```
$ docker compose down -v >/dev/null 2>&1; ./scripts/stack_up.sh > "$P4_WORK/stack_up.log" 2>&1; echo "stack_up exit: $?"; grep -m1 -o "golang:1.26.12-alpine[^ ]*" "$P4_WORK/stack_up.log"; p4_mode container; p4_wait_health; go version ./bin/broker 2>/dev/null | head -0; docker run --rm --entrypoint "" golang:1.26.12-alpine go version
stack_up exit: 0
golang:1.26.12-alpine@sha256:b82b693a5d1505a9addd21e8ffdd78df3911b2d2189f355418aa5cd13f3a7031
mode: container
broker healthy (HTTP 200)
head: illegal line count -- 0
go version go1.26.12 linux/arm64
[command exit status: 0]
```

### Container mode on 1.26.12: core contract, S1, SDK agent renewal
```
$ env GOTOOLCHAIN=go1.26.12 scripts/smoke/core-contract.sh | tail -2; ./bin/awrit --json app register --name p04-app --scopes "read:data:*" > "$P4_WORK/apps/p04.json"; echo "app register exit: $?"; p4_admin_token op1; p4_renew op1 | grep -E "HTTP|detail|new token"; p4_app_token p04 app1; p4_renew app1 | grep -E "HTTP|detail|new token"; "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_agent.py"; env P4_TOKEN_FILE="$P4_WORK/tokens/s8new.token" "$P4_WORK/venv/bin/python" "$P4_WORK/sdk_service.py"

L2.5 SMOKE: PASS
app register exit: 0
POST /v1/admin/auth -> HTTP 200 (operator token saved as op1, expires_in=300)
POST /v1/token/renew -> HTTP 403
  "detail": "only agent tokens can be renewed",
new token in the answer: no
POST /v1/app/auth -> HTTP 200 (app token saved as app1, expires_in=1800, scopes=["app:launch-tokens:*","app:agents:*","app:audit:read"])
POST /v1/token/renew -> HTTP 403
  "detail": "only agent tokens can be renewed",
new token in the answer: no
agent created: spiffe://agentwrit.local/agent/p04-orch/p04-s8/0fb3582bfe897dfc
renewed: yes
token changed: True
new token lifetime: 300 seconds
service decision: valid = True
[command exit status: 0]
```

## Verdict

PASS — on Go 1.26.12 all 9 task gates pass and govulncheck finds no vulnerabilities (GO-2026-7049/7051/7052 cleared). The container image rebuilt from golang:1.26.12-alpine (pinned digest) and is healthy. Core contract PASS. S1 re-check: operator and app tokens both refused with 403 'only agent tokens can be renewed', no new token. The SDK agent still renews and the SDK service accepts the new token. (The 'head: illegal line count' line is a harmless mistake in the test command, not a broker error.)
