#!/usr/bin/env bash
# Environment and small helpers for the P0-2 acceptance stories ("only the holder of the agent's
# key can renew, release or hand on its token": cnf.jkt in agent tokens, a DPoP-format proof on
# POST /v1/token/renew, /v1/token/release and /v1/delegate).
#
# Source it once per shell, from the repo root, after choosing a fresh work folder per mode:
#   export P02_WORK="$TMPDIR/p02-work-container"     # or "$TMPDIR/p02-work-vps"
#   source tests/p0-2-key-bound-tokens/env.sh
# Kept private while the fix was open, published here with it (regression and the demo).
#
# State that must survive between commands lives in files under $P02_WORK, never in shell
# variables only: agents run every command in a fresh shell.
#
# Secrets (owner rules): nothing secret is in this file or in the repo.
#   - The admin secret is generated on first use into $P02_WORK/admin-secret (mode 600).
#   - The app's client id and secret are written by p02_app_register into $P02_WORK/app.env
#     (mode 600) and exported as P02_CLIENT_ID / P02_CLIENT_SECRET each time this file is sourced.
#     A file is needed because each command runs in a fresh shell; the test program itself only
#     reads the two environment variables and never writes them anywhere.
#
# Isolation (owner rule, 16 Dec): our own test stack only. Container mode uses compose project
# "p02test" on host port 18082 (image p02test-broker, volume p02test_broker-data, network
# p02test_agentwrit-net) and the extra image agentwrit-broker:p02prev. VPS mode runs ./bin/broker
# on 127.0.0.1:18082 with its own database and key under $P02_WORK/vps. If anything with those
# names already exists, p02_check_free says so and the run stops: nothing is removed that this
# run did not create.
#
# Personas: these helpers only do plumbing (start or stop the test broker, run the test program,
# save a log). Each story says who acts. Operator steps run ./bin/awrit in the story text. The
# app, its agents, the thief and the outside service are the Python test program (owner-approved
# exception B4).

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:18082}"
export P02_WORK="${P02_WORK:-${TMPDIR:-/tmp}/p02-work}"
export P02_DIR="tests/p0-2-key-bound-tokens"
export EVIDENCE_DIR="${EVIDENCE_DIR:-$P02_DIR/evidence}"
export P02_CLIENT="$P02_DIR/client/p02_client.py"
# The test program's own state (keys, tokens, saved proofs), outside the repo.
export P02_CLIENT_WORK="${P02_CLIENT_WORK:-$P02_WORK/client}"
# uv's default cache is not writable inside the command sandbox; keep it in the work folder.
export UV_CACHE_DIR="${UV_CACHE_DIR:-$P02_WORK/uv-cache}"
export P02_VPS_DB="$P02_WORK/vps/agentwrit.db"
export P02_VPS_KEY="$P02_WORK/vps/signing.key"
# Container isolation: every `docker compose` in this shell talks to project p02test on 18082.
export COMPOSE_PROJECT_NAME=p02test
# Published on 127.0.0.1 only (security review M3): docker-compose.yml:17 reads
# "${AA_HOST_PORT}:8080", so this becomes "127.0.0.1:18082:8080". A bare port would publish on
# every interface, and the previous version (with the hole) runs here too. stack_up.sh only
# echoes this value in a hint line; p02_wait_health uses BROKER_URL.
export AA_HOST_PORT=127.0.0.1:18082
# The container listens on 8080 but is published on 18082, so proofs name this address (P2-1).
export AA_PUBLIC_URL="$BROKER_URL"
export P02_PREV_IMAGE="agentwrit-broker:p02prev"
# The previous version for P02-T3, P02-S16 and the demo's "before" broker: b3dee2f, the last
# develop commit before this fix (the one the evidence used). Pinned, not computed from the
# branch: once the fix is merged a computed merge-base would already contain the fix and the
# "before" run would show no hole. Override by exporting P02_PREV_COMMIT before sourcing.
export P02_PREV_COMMIT="${P02_PREV_COMMIT:-b3dee2f}"

( umask 077; mkdir -p "$P02_WORK/vps" "$P02_CLIENT_WORK" "$UV_CACHE_DIR" )
if [ ! -s "$P02_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$P02_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$P02_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"
# App credentials, once the operator has registered the app (p02_app_register).
if [ -s "$P02_WORK/app.env" ]; then
  # shellcheck disable=SC1091
  . "$P02_WORK/app.env"
fi

# ---------------------------------------------------------------- mode, snapshot, isolation

# p02_mode container|vps - remembers which broker the helpers start, in a file.
p02_mode() {
  case "$1" in
    container|vps) echo "$1" > "$P02_WORK/mode"; echo "mode: $1 (work folder: \$TMPDIR/$(basename "$P02_WORK"))" ;;
    *) echo "usage: p02_mode container|vps"; return 1 ;;
  esac
}

# p02_snapshot before|after - records containers, volumes and images (names only, no uptimes,
# so two snapshots differ only if something was added or removed).
p02_snapshot() {
  case "$1" in before|after) ;; *) echo "usage: p02_snapshot before|after"; return 1 ;; esac
  local f="$P02_WORK/snapshot-$1.txt"
  {
    echo "## containers (all)"; docker ps -a --format '{{.Names}} {{.Image}}' | sort
    echo "## volumes"; docker volume ls --format '{{.Name}}' | sort
    echo "## images"; docker images --format '{{.Repository}}:{{.Tag}} {{.ID}}' | sort
  } > "$f"
  cat "$f"
}

# p02_check_free - confirms nothing of this test exists yet and port 18082 is free. Returns 1 and
# says what was found otherwise; the run then STOPS and the owner is asked. Removes nothing.
p02_check_free() {
  local found=0 code
  if [ -n "$(docker ps -a -q --filter label=com.docker.compose.project=p02test)" ]; then echo "FOUND: containers of compose project p02test"; found=1; fi
  if [ -n "$(docker volume ls -q --filter name=p02test)" ]; then echo "FOUND: volume(s) named p02test*"; found=1; fi
  if [ -n "$(docker images -q p02test-broker)" ]; then echo "FOUND: image p02test-broker"; found=1; fi
  if [ -n "$(docker images -q "$P02_PREV_IMAGE")" ]; then echo "FOUND: image $P02_PREV_IMAGE"; found=1; fi
  code="$(curl -s -o /dev/null -w "%{http_code}" --max-time 3 "$BROKER_URL/v1/health")"
  if [ "$code" != "000" ]; then echo "FOUND: something answers on $BROKER_URL (HTTP $code)"; found=1; fi
  if [ "$found" = "0" ]; then echo "nothing named p02test, no $P02_PREV_IMAGE, port 18082 free"; fi
  return "$found"
}

# ---------------------------------------------------------------- broker

# p02_wait_health [SECONDS] - waits (default 30 s) for the broker to answer health.
p02_wait_health() {
  local i code limit="${1:-30}"
  for i in $(seq 1 "$limit"); do
    code="$(curl -s -o /dev/null -w "%{http_code}" --max-time 2 "$BROKER_URL/v1/health")"
    if [ "$code" = "200" ]; then echo "broker healthy (HTTP 200)"; return 0; fi
    sleep 1
  done
  echo "broker did NOT become healthy within $limit seconds (last HTTP $code)"
  return 1
}

# p02_stack_up - container mode only: builds the image from this checkout (p02test-broker) and
# starts it with ./scripts/stack_up.sh, which reads COMPOSE_PROJECT_NAME, AA_HOST_PORT and
# AA_ADMIN_SECRET from this shell. Run outside the command sandbox (the builder writes ~/.docker).
p02_stack_up() {
  if [ "$(cat "$P02_WORK/mode")" != "container" ]; then echo "p02_stack_up is for container mode"; return 1; fi
  ./scripts/stack_up.sh
  p02_wait_health 30
}

# p02_vps_stop - stops the compiled broker started by p02_broker (bare-binary mode only).
p02_vps_stop() {
  if [ -s "$P02_WORK/vps/broker.pid" ]; then
    kill "$(cat "$P02_WORK/vps/broker.pid")" 2>/dev/null
    sleep 1
    : > "$P02_WORK/vps/broker.pid"
    echo "bare broker stopped"
  fi
}

# p02_build_prev - builds the previous broker version ($P02_PREV_COMMIT) once: a git worktree at
# $P02_WORK/prev-src (the repo checkout is not touched), the binary ./bin/broker-p02prev and the
# image agentwrit-broker:p02prev. Outside the sandbox (git worktree, docker build).
p02_build_prev() {
  if [ -z "$P02_PREV_COMMIT" ]; then echo "P02_PREV_COMMIT is empty (no origin/develop?)"; return 1; fi
  if [ ! -d "$P02_WORK/prev-src" ]; then
    git worktree add --detach "$P02_WORK/prev-src" "$P02_PREV_COMMIT" >/dev/null 2>&1 || { echo "worktree add failed"; return 1; }
  fi
  echo "previous source at commit $(git -C "$P02_WORK/prev-src" rev-parse --short HEAD)"
  ( cd "$P02_WORK/prev-src" && go build -o "$OLDPWD/bin/broker-p02prev" ./cmd/broker ) || { echo "go build failed"; return 1; }
  echo "built ./bin/broker-p02prev"
  docker build -q -t "$P02_PREV_IMAGE" --target broker "$P02_WORK/prev-src" >/dev/null || { echo "docker build failed"; return 1; }
  echo "built image $P02_PREV_IMAGE"
}

# p02_broker new|prev - (re)starts the broker in the current mode on the SAME database, signing
# key and admin secret, then waits up to 15 s for health. Used for restart (P02-S2), for the
# previous version (P02-T3, P02-S16) and for the upgrade in place back to this branch.
#   container: `docker compose up -d --no-build --force-recreate broker` (project p02test, volume
#              kept); prev = an override file pointing at agentwrit-broker:p02prev.
#   vps:       ./bin/broker or ./bin/broker-p02prev on 127.0.0.1:18082, log in $P02_WORK/vps/broker.log.
#              Start outside the sandbox: a sandboxed command cannot leave a server running.
p02_broker() {
  local version="$1" bin
  case "$version" in
    new)  bin=./bin/broker ;;
    prev) bin=./bin/broker-p02prev ;;
    *) echo "usage: p02_broker new|prev"; return 1 ;;
  esac
  if [ "$(cat "$P02_WORK/mode")" = "container" ]; then
    if [ "$version" = "prev" ]; then
      printf 'services:\n  broker:\n    image: %s\n    pull_policy: never\n' "$P02_PREV_IMAGE" > "$P02_WORK/prev.override.yml"
      COMPOSE_FILE="docker-compose.yml:$P02_WORK/prev.override.yml" \
        docker compose up -d --no-build --force-recreate broker >/dev/null 2>&1
    else
      docker compose up -d --no-build --force-recreate broker >/dev/null 2>&1
    fi
  else
    p02_vps_stop >/dev/null
    : > "$P02_WORK/vps/broker.log"
    env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$P02_VPS_DB" AA_SIGNING_KEY_PATH="$P02_VPS_KEY" \
      AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18082 nohup "$bin" >> "$P02_WORK/vps/broker.log" 2>&1 &
    echo $! > "$P02_WORK/vps/broker.pid"
  fi
  echo "broker version: $version (mode: $(cat "$P02_WORK/mode"))"
  p02_wait_health 15
}

# p02_broker_state - is the broker running, and its last log lines.
p02_broker_state() {
  if [ "$(cat "$P02_WORK/mode")" = "container" ]; then
    docker compose ps -a broker --format '{{.Name}}: {{.State}} ({{.Status}})'
    docker compose logs --no-color --tail 8 broker
  else
    if kill -0 "$(cat "$P02_WORK/vps/broker.pid" 2>/dev/null)" 2>/dev/null; then echo "bare broker: running"; else echo "bare broker: not running"; fi
    tail -8 "$P02_WORK/vps/broker.log"
  fi
}

# p02_broker_log - the whole broker log of this mode, to stdout (redirect it into a file for
# p02 scan). The broker logs no secrets; P02-S15 and P02-T4 check that.
p02_broker_log() {
  if [ "$(cat "$P02_WORK/mode")" = "container" ]; then
    docker compose logs --no-color broker
  else
    cat "$P02_WORK/vps/broker.log"
  fi
}

# ---------------------------------------------------------------- operator and test program

# p02_app_register - Operator: registers the test app with awrit (read:data:* only), keeps the
# client id and secret in $P02_WORK/app.env (mode 600) for the test program, and prints the
# answer with the secret replaced.
p02_app_register() {
  local out
  out="$(./bin/awrit --json app register --name p02-app --scopes "read:data:*")" || { echo "awrit app register failed"; return 1; }
  ( umask 077; jq -r '"export P02_CLIENT_ID=\(.client_id|@sh)\nexport P02_CLIENT_SECRET=\(.client_secret|@sh)"' <<<"$out" > "$P02_WORK/app.env" )
  # shellcheck disable=SC1091
  . "$P02_WORK/app.env"
  jq '.client_secret = "<kept in the work folder>"' <<<"$out"
}

# p02 COMMAND ARGS... - runs the Python test program (it reads BROKER_URL, P02_CLIENT_WORK,
# P02_CLIENT_ID and P02_CLIENT_SECRET from this shell). First run needs pypi.org and
# files.pythonhosted.org for httpx and cryptography.
p02() {
  uv run --quiet "$P02_CLIENT" "$@"
}

# ---------------------------------------------------------------- the owner's demo (plan T13)
# The demo page's before/after switch needs both brokers at once: this branch on 18082 (started
# the usual way, VPS mode) and the previous version, bare, on 18083 with its own database and key
# in $P02_WORK/prev. Only used for the owner's demo stop, after all testing.
export P02_PREV_URL="http://127.0.0.1:18083"
if [ -s "$P02_WORK/app-prev.env" ]; then
  # shellcheck disable=SC1091
  . "$P02_WORK/app-prev.env"
fi

# p02_prev_up - starts ./bin/broker-p02prev (build it with p02_build_prev) on 127.0.0.1:18083.
# Outside the sandbox.
p02_prev_up() {
  ( umask 077; mkdir -p "$P02_WORK/prev" )
  env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$P02_WORK/prev/agentwrit.db" \
    AA_SIGNING_KEY_PATH="$P02_WORK/prev/signing.key" AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18083 \
    nohup ./bin/broker-p02prev >> "$P02_WORK/prev/broker.log" 2>&1 &
  echo $! > "$P02_WORK/prev/broker.pid"
  BROKER_URL="$P02_PREV_URL" p02_wait_health 15
}

# p02_prev_app_register - Operator: registers the demo app on the previous broker with awrit;
# keeps its credentials in $P02_WORK/app-prev.env (mode 600) as P02_PREV_CLIENT_ID/SECRET.
p02_prev_app_register() {
  local out
  out="$(env AACTL_BROKER_URL="$P02_PREV_URL" ./bin/awrit --json app register --name p02-app --scopes "read:data:*")" || { echo "awrit app register failed"; return 1; }
  ( umask 077; jq -r '"export P02_PREV_CLIENT_ID=\(.client_id|@sh)\nexport P02_PREV_CLIENT_SECRET=\(.client_secret|@sh)"' <<<"$out" > "$P02_WORK/app-prev.env" )
  # shellcheck disable=SC1091
  . "$P02_WORK/app-prev.env"
  jq '.client_secret = "<kept in the work folder>"' <<<"$out"
}

# p02_prev_stop - stops the previous-version broker started by p02_prev_up.
p02_prev_stop() {
  if [ -s "$P02_WORK/prev/broker.pid" ]; then
    kill "$(cat "$P02_WORK/prev/broker.pid")" 2>/dev/null
    : > "$P02_WORK/prev/broker.pid"
    echo "previous broker stopped"
  fi
}

# ---------------------------------------------------------------- teardown

# p02_teardown - removes everything this run created, and nothing else (owner rule, 16 Dec):
# the p02test container, network and volume and the image built for it (compose --rmi local),
# the agentwrit-broker:p02prev image, the bare broker, the previous-version worktree and its
# binary, and the test program's own files (p02_client_wipe). The rest of the work folder in
# $TMPDIR is left (admin secret, app.env, logs, snapshots: secrets of a broker that is gone).

# p02_client_wipe DIR - deletes only the files the test program writes in a work folder (review
# N4): private keys, tokens, saved proofs, the cached app token, the secrets ledger
# (secrets-seen.jsonl, every secret in plain text) and the demo runs. Named paths only, never the
# folder itself or anything else in it.
p02_client_wipe() {
  local d="$1" p
  if [ -z "$d" ] || [ ! -d "$d" ]; then return 0; fi
  for p in keys holdings proofs demo-runs secrets-seen.jsonl linked-works.json; do
    if [ -e "$d/$p" ]; then rm -rf "${d:?}/$p"; fi
  done
  for p in "$d"/app-token-*.json; do
    if [ -f "$p" ]; then rm -f "$p"; fi
  done
  echo "test program files removed from \$TMPDIR/.../$(basename "$d")"
}

p02_teardown() {
  if [ "$(cat "$P02_WORK/mode")" = "container" ]; then
    docker compose down -v --rmi local --remove-orphans
    if [ -n "$(docker images -q "$P02_PREV_IMAGE")" ]; then docker image rm "$P02_PREV_IMAGE"; fi
  else
    p02_vps_stop
  fi
  # The demo's previous-version broker (p02_prev_up) is a bare binary in either mode: stop it in
  # both (security review L3). It does nothing if none was started.
  p02_prev_stop
  if [ -d "$P02_WORK/prev-src" ]; then git worktree remove --force "$P02_WORK/prev-src" && echo "worktree removed"; fi
  if [ -f ./bin/broker-p02prev ]; then rm ./bin/broker-p02prev && echo "removed ./bin/broker-p02prev"; fi
  # The program's files: first the folders it linked (a thief's folder from copy-token, demo
  # runs), then its own work folder. Only folders the program itself recorded.
  local linked
  if [ -s "$P02_CLIENT_WORK/linked-works.json" ]; then
    while IFS= read -r linked; do p02_client_wipe "$linked"; done < <(jq -r '.[]' "$P02_CLIENT_WORK/linked-works.json")
  fi
  p02_client_wipe "$P02_CLIENT_WORK"
  echo "teardown done (mode: $(cat "$P02_WORK/mode"))"
}
