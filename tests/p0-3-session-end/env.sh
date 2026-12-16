#!/usr/bin/env bash
# Environment and small helpers for the P0-3 acceptance stories ("every agent session has a
# hard end": AA_MAX_SESSION_TTL, sid + session_exp, renewal refused at the end).
#
# Source it once per shell, from the repo root. Usage:
#   source tests/p0-3-session-end/env.sh
# Everything that must survive between commands lives in files under $P03_WORK, never in shell
# variables (a fresh shell per command is normal for agents).
#
# Deliberately NOT here: any secret. A random admin secret is generated on first use into
# $P03_WORK/admin-secret (mode 600) and read back on every later source. Delete $P03_WORK to
# start clean.
#
# Isolation (owner rule): our own broker only. Container mode uses compose project "p03test" on
# host port 18080 and never touches another project or volume; VPS mode runs ./bin/broker on
# 127.0.0.1:18080 with its own database and key under $P03_WORK/vps.
#
# Why 120 seconds: the shipped default session is 3600 s. The stories start the broker with
# AA_MAX_SESSION_TTL=120 so a session ends in two minutes; only P03-S11 (the default) and
# P03-S10 (raising the limit) use other values.
#
# Personas: helpers only do plumbing (start a broker, send one request, decode a token for
# display). Each story says who acts. Operator steps run ./bin/awrit in the story text; App,
# Developer and Security Reviewer steps use curl through these helpers. Python appears only in
# P03-S8, as software outside the broker.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:18080}"
export P03_WORK="${P03_WORK:-${TMPDIR:-/tmp}/p0-3-session-end-work}"
export P03_VPS_DB="$P03_WORK/vps/agentwrit.db"
export P03_VPS_KEY="$P03_WORK/vps/signing.key"
export EVIDENCE_DIR="${EVIDENCE_DIR:-tests/p0-3-session-end/evidence}"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"
# Container isolation: every `docker compose` in this shell talks to project p03test on 18080.
export COMPOSE_PROJECT_NAME=p03test
export AA_HOST_PORT=18080
# The previous version for P03-S13: the develop commit this branch was cut from. Override by
# exporting P03_PREV_COMMIT before sourcing; P03-S13 records which commit was used.
export P03_PREV_COMMIT="${P03_PREV_COMMIT:-$(git merge-base HEAD origin/develop 2>/dev/null | cut -c1-7)}"

( umask 077; mkdir -p "$P03_WORK/vps" "$P03_WORK/tokens" "$P03_WORK/agents" "$P03_WORK/py" )
if [ ! -s "$P03_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$P03_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$P03_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# ---------------------------------------------------------------- mode and broker

# p03_mode container|vps - remembers which broker the helpers start, in a file.
p03_mode() {
  case "$1" in
    container|vps) echo "$1" > "$P03_WORK/mode"; echo "mode: $1" ;;
    *) echo "usage: p03_mode container|vps"; return 1 ;;
  esac
}

# p03_wait_health [SECONDS] - waits (default 30 s) for the broker to answer health.
p03_wait_health() {
  local i code limit="${1:-30}"
  for i in $(seq 1 "$limit"); do
    code="$(curl -s -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/health")"
    if [ "$code" = "200" ]; then echo "broker healthy (HTTP 200)"; return 0; fi
    sleep 1
  done
  echo "broker did NOT become healthy within $limit seconds (last HTTP $code)"
  return 1
}

# p03_vps_stop - stops the compiled broker started by p03_broker (bare-binary mode only).
p03_vps_stop() {
  if [ -s "$P03_WORK/vps/broker.pid" ]; then
    kill "$(cat "$P03_WORK/vps/broker.pid")" 2>/dev/null
    sleep 1
    : > "$P03_WORK/vps/broker.pid"
    echo "bare broker stopped"
  fi
}

# p03_build_prev - builds the previous broker version ($P03_PREV_COMMIT) once, for P03-S13:
# a git worktree at $P03_WORK/prev-src (the repo checkout is not touched), the binary
# ./bin/broker-prev and the image agentwrit-broker:p03prev.
p03_build_prev() {
  if [ ! -d "$P03_WORK/prev-src" ]; then
    git worktree add --detach "$P03_WORK/prev-src" "$P03_PREV_COMMIT" >/dev/null 2>&1 || { echo "worktree add failed"; return 1; }
  fi
  echo "previous source at commit $(git -C "$P03_WORK/prev-src" rev-parse --short HEAD)"
  ( cd "$P03_WORK/prev-src" && go build -o "$OLDPWD/bin/broker-prev" ./cmd/broker ) || { echo "go build failed"; return 1; }
  echo "built ./bin/broker-prev"
  docker build -q -t agentwrit-broker:p03prev --target broker "$P03_WORK/prev-src" >/dev/null || { echo "docker build failed"; return 1; }
  echo "built image agentwrit-broker:p03prev"
}

# p03_broker new|prev SESSION - (re)starts the broker in the current mode on the SAME database,
# signing key and admin secret, then waits up to 15 s for health.
#   SESSION = the value given to AA_MAX_SESSION_TTL, word for word (e.g. 120, 3600, 0, abc, 1h),
#             or "unset" to start with no such variable at all (container: compose then passes it
#             empty, which is what a user who never heard of the setting gets).
#   container: `docker compose up -d --no-build --force-recreate broker` on the image built by
#              ./scripts/stack_up.sh (project p03test); prev = an override file pointing at
#              agentwrit-broker:p03prev. The volume is kept, so the database and key survive.
#   vps:       ./bin/broker or ./bin/broker-prev on 127.0.0.1:18080, log in $P03_WORK/vps/broker.log.
p03_broker() {
  local version="$1" session="$2" bin envargs=()
  case "$version" in
    new)  bin=./bin/broker ;;
    prev) bin=./bin/broker-prev ;;
    *) echo "usage: p03_broker new|prev SESSION"; return 1 ;;
  esac
  if [ -z "$session" ]; then echo "usage: p03_broker new|prev SESSION (seconds, a bad value, or unset)"; return 1; fi
  if [ "$session" = "unset" ]; then envargs=(-u AA_MAX_SESSION_TTL); else envargs=("AA_MAX_SESSION_TTL=$session"); fi
  if [ "$(cat "$P03_WORK/mode")" = "container" ]; then
    if [ "$version" = "prev" ]; then
      printf 'services:\n  broker:\n    image: agentwrit-broker:p03prev\n    pull_policy: never\n' > "$P03_WORK/prev.override.yml"
      env "${envargs[@]}" COMPOSE_FILE="docker-compose.yml:$P03_WORK/prev.override.yml" \
        docker compose up -d --no-build --force-recreate broker >/dev/null 2>&1
    else
      env "${envargs[@]}" docker compose up -d --no-build --force-recreate broker >/dev/null 2>&1
    fi
  else
    p03_vps_stop >/dev/null
    : > "$P03_WORK/vps/broker.log"
    env "${envargs[@]}" AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$P03_VPS_DB" AA_SIGNING_KEY_PATH="$P03_VPS_KEY" \
      AA_BIND_ADDRESS=127.0.0.1 AA_PORT=18080 nohup "$bin" >> "$P03_WORK/vps/broker.log" 2>&1 &
    echo $! > "$P03_WORK/vps/broker.pid"
  fi
  echo "broker version: $version, AA_MAX_SESSION_TTL: $session (mode: $(cat "$P03_WORK/mode"))"
  p03_wait_health 15
}

# p03_broker_state - is the broker process still running, and its last log lines (no secrets
# are logged by the broker; checked again at the secret scrub).
p03_broker_state() {
  if [ "$(cat "$P03_WORK/mode")" = "container" ]; then
    docker compose ps -a broker --format '{{.Name}}: {{.State}} ({{.Status}})'
    docker compose logs --no-color --tail 8 broker
  else
    if kill -0 "$(cat "$P03_WORK/vps/broker.pid" 2>/dev/null)" 2>/dev/null; then echo "bare broker: running"; else echo "bare broker: not running"; fi
    tail -8 "$P03_WORK/vps/broker.log"
  fi
}

# ---------------------------------------------------------------- requests and tokens

# p03_show FILE - a JSON body with every credential replaced, so evidence never holds a secret.
p03_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token|secret)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# p03_payload FILE - the middle part of the token in FILE as JSON (display only, no signature check).
p03_payload() {
  jq -R 'split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson' < "$1"
}

# p03_reg NAME - the registration time of agent NAME: the iat of its first token (Unix seconds).
p03_reg() { cat "$P03_WORK/agents/$1.reg"; }

# p03_since NAME - seconds since agent NAME registered.
p03_since() { echo $(( $(date +%s) - $(p03_reg "$1") )); }

# p03_app_login - App: signs in with the credentials the operator saved in $P03_WORK/app.json.
p03_app_login() {
  local code
  code="$(curl -s --max-time 30 -o "$P03_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$P03_WORK/app.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$P03_WORK/last.body" > "$P03_WORK/tokens/app.token"
  echo "POST /v1/app/auth -> HTTP $code (app token kept, expires_in=$(jq -r '.expires_in // "?"' "$P03_WORK/last.body"))"
}

# p03_new_agent NAME MAX_TTL - App then agent, back to back (a launch token lives 30 s):
#   1. the app signs in and asks POST /v1/app/launch-tokens for one agent, scope read:data:*,
#      with max_ttl MAX_TTL (the agent token's requested lifetime);
#   2. the agent fetches a challenge, signs it with a fresh Ed25519 key (./bin/edsign) and
#      registers (POST /v1/register).
# Keeps the agent's answer in agents/NAME.json, its token in tokens/NAME.token, every token it
# ever holds in tokens/NAME.history (one per line), and its registration time in agents/NAME.reg.
p03_new_agent() {
  local name="$1" maxttl="$2" code nonce sig lt
  if [ -z "$maxttl" ]; then echo "usage: p03_new_agent NAME MAX_TTL"; return 1; fi
  p03_app_login > /dev/null
  code="$(curl -s --max-time 30 -o "$P03_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/launch-tokens" \
    -H "Authorization: Bearer $(cat "$P03_WORK/tokens/app.token")" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg n "p03-$name" --argjson m "$maxttl" '{agent_name:$n, allowed_scope:["read:data:*"], max_ttl:$m}')")"
  echo "App: POST /v1/app/launch-tokens (max_ttl=$maxttl) -> HTTP $code"
  lt="$(jq -r '.launch_token // empty' "$P03_WORK/last.body")"
  nonce="$(curl -s --max-time 30 "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s --max-time 30 -o "$P03_WORK/agents/$name.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "p03-task-$name" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"p03-orch", task_id:$t, requested_scope:["read:data:*"]}')")"
  jq -r '.access_token // empty' "$P03_WORK/agents/$name.json" > "$P03_WORK/tokens/$name.token"
  cp "$P03_WORK/tokens/$name.token" "$P03_WORK/tokens/$name.history"
  echo "Agent: POST /v1/register -> HTTP $code (agent $name, $(date -u +%H:%M:%SZ))"
  p03_show "$P03_WORK/agents/$name.json"
  if [ -s "$P03_WORK/tokens/$name.token" ]; then
    p03_payload "$P03_WORK/tokens/$name.token" | jq -r '.iat' > "$P03_WORK/agents/$name.reg"
    p03_claims "$name"
  fi
}

# p03_agent_id NAME - the agent id (SPIFFE id) of agent NAME.
p03_agent_id() { jq -r '.agent_id // empty' "$P03_WORK/agents/$1.json"; }

# p03_claims NAME - the session facts of agent NAME's current token, times relative to its
# registration: sid, iat, exp, session_exp, lifetime. Display only.
p03_claims() {
  local reg; reg="$(p03_reg "$1")"
  p03_payload "$P03_WORK/tokens/$1.token" | jq -r --argjson r "$reg" '
    "  sid=\(.sid // "(none)") | iat=reg+\(.iat - $r)s | exp=reg+\(.exp - $r)s | session_exp=" +
    (if .session_exp then "reg+\(.session_exp - $r)s" else "(none)" end) +
    " | lifetime=\(.exp - .iat)s | exp<=session_exp: " +
    (if .session_exp then (.exp <= .session_exp | tostring) else "n/a" end)'
}

# p03_renew NAME - Developer (the agent): POST /v1/token/renew with its current token. On 200
# the new token replaces the current one and is added to the history. Prints the time since
# registration, the status, expires_in or the refusal detail, and the new token's session facts.
p03_renew() {
  local name="$1" code t
  t="$(p03_since "$name")"
  code="$(curl -s --max-time 30 -o "$P03_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/token/renew" \
    -H "Authorization: Bearer $(cat "$P03_WORK/tokens/$name.token")")"
  if [ "$code" = "200" ]; then
    jq -r '.access_token' "$P03_WORK/last.body" > "$P03_WORK/tokens/$name.token"
    cat "$P03_WORK/tokens/$name.token" >> "$P03_WORK/tokens/$name.history"
    echo "reg+${t}s  POST /v1/token/renew -> HTTP 200, expires_in=$(jq -r '.expires_in' "$P03_WORK/last.body")"
    p03_claims "$name"
  else
    echo "reg+${t}s  POST /v1/token/renew -> HTTP $code, $(jq -c '{title, status, detail}' "$P03_WORK/last.body" 2>/dev/null || cat "$P03_WORK/last.body")"
  fi
}

# p03_renew_every NAME INTERVAL COUNT - the agent renews COUNT times, INTERVAL seconds apart
# (sleep first). A timed loop is used because separate commands cannot hold a 20-second beat.
p03_renew_every() {
  local i
  for i in $(seq 1 "$3"); do
    sleep "$2"
    p03_renew "$1"
  done
}

# p03_wait_until NAME SECONDS - sleeps until SECONDS after agent NAME registered.
p03_wait_until() {
  local left=$(( $(p03_reg "$1") + $2 - $(date +%s) ))
  if [ "$left" -gt 0 ]; then sleep "$left"; fi
  echo "now reg+$(p03_since "$1")s"
}

# p03_valid NAME - what a resource server is told about agent NAME's current token
# (POST /v1/token/validate), with the time since registration.
p03_valid() {
  local out
  out="$(curl -s --max-time 30 -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg t "$(cat "$P03_WORK/tokens/$1.token")" '{token:$t}')" | jq -r '.valid')"
  echo "reg+$(p03_since "$1")s  $1 current token: valid=$out"
}

# p03_history NAME - session facts of every token agent NAME ever held, one line each, plus
# whether all share one non-empty sid. Used by AC-01 and AC-07.
p03_history() {
  local reg; reg="$(p03_reg "$1")"
  jq -R -s --argjson r "$reg" '
    [split("\n")[] | select(length > 0) | split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson]
    | (to_entries[] | "  token \(.key + 1): sid=\(.value.sid // "(none)") exp=reg+\(.value.exp - $r)s session_exp=" +
         (if .value.session_exp then "reg+\(.value.session_exp - $r)s" else "(none)" end)),
      "  tokens: \(length) | distinct sids: \([.[].sid] | unique | length) | every sid non-empty: \(all(.[]; (.sid // "") != ""))" +
      " | latest exp: reg+\([.[].exp] | max - $r)s | every exp <= its session_exp: \(all(.[]; .session_exp != null and .exp <= .session_exp))"' \
    -r < "$P03_WORK/tokens/$1.history"
}

# p03_exit COMMAND... - runs a command, shows its output and then "exit code: N".
p03_exit() {
  "$@" > "$P03_WORK/last.out" 2>&1
  local rc=$?
  cat "$P03_WORK/last.out"
  echo "exit code: $rc"
}
