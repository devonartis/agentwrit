#!/usr/bin/env bash
# Environment and small helpers for the P0-7 acceptance stories:
# "a handed-on token never outlives its source, cannot go to oneself or back along its chain,
# and cannot be renewed".
#
# Kept private while the fix was open (owner rule, 16 Dec 2026). Source it once per shell, from
# the repo root:   source tests/p0-7-delegated-token-lifetime/env.sh
# (After the merge it is copied to tests/p0-7-delegated-token-lifetime/env.sh; the paths below
# use $P7_DIR so the same file works in both places.)
#
# Everything that must survive between commands lives in files under $P7_WORK, never in shell
# variables. No secret is in this file: a random admin secret is generated on first use into
# $P7_WORK/admin-secret (mode 600). Delete $P7_WORK to start clean.
#
# Personas: helpers only do plumbing. Operator steps run ./bin/awrit in the story itself; App,
# Developer and Security Reviewer steps use curl through these helpers.
#
# IMPORTANT (P0-6 lesson): never pipe a helper that saves a file into `head`; `head` can stop it
# before it saves. Helpers that need a short form write to a file first.

export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8080}"
export P7_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
export P7_WORK="${P7_WORK:-${TMPDIR:-/tmp}/p0-7-delegated-token-lifetime-work}"
export P7_VPS_DB="$P7_WORK/vps/agentwrit.db"
export P7_VPS_KEY="$P7_WORK/vps/signing.key"
export EVIDENCE_DIR="$P7_DIR/evidence"
export EDSIGN_BIN="${EDSIGN_BIN:-./bin/edsign}"

( umask 077; mkdir -p "$P7_WORK/vps" "$P7_WORK/tokens" "$P7_WORK/apps" "$P7_WORK/agents" "$P7_WORK/lt" )
if [ ! -s "$P7_WORK/admin-secret" ]; then
  ( umask 077; openssl rand -base64 32 > "$P7_WORK/admin-secret" )
fi
AA_ADMIN_SECRET="$(cat "$P7_WORK/admin-secret")"
export AA_ADMIN_SECRET
export AACTL_BROKER_URL="$BROKER_URL"
export AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

# ---------------------------------------------------------------- mode and broker

# p7_mode container|vps
p7_mode() {
  case "$1" in
    container|vps) echo "$1" > "$P7_WORK/mode"; rm -f "$P7_WORK"/tokens/*-app.token; echo "mode: $1" ;;
    *) echo "usage: p7_mode container|vps"; return 1 ;;
  esac
}

# p7_wait_health - waits up to 30 seconds for the broker to answer health.
p7_wait_health() {
  local i code
  for i in $(seq 1 30); do
    code="$(curl -s -o /dev/null -w "%{http_code}" "$BROKER_URL/v1/health")"
    if [ "$code" = "200" ]; then echo "broker healthy (HTTP 200)"; return 0; fi
    sleep 1
  done
  echo "broker did NOT become healthy within 30 seconds (last HTTP $code)"
  return 1
}

# p7_vps_stop / p7_vps_start - the compiled broker on the host (bare-binary mode).
p7_vps_stop() {
  if [ -s "$P7_WORK/vps/broker.pid" ]; then
    kill "$(cat "$P7_WORK/vps/broker.pid")" 2>/dev/null
    sleep 1
    : > "$P7_WORK/vps/broker.pid"
    echo "bare broker stopped"
  fi
}
p7_vps_start() {
  p7_vps_stop >/dev/null
  : > "$P7_WORK/vps/broker.log"
  env AA_ADMIN_SECRET="$AA_ADMIN_SECRET" AA_DB_PATH="$P7_VPS_DB" AA_SIGNING_KEY_PATH="$P7_VPS_KEY" \
    AA_BIND_ADDRESS=127.0.0.1 nohup ./bin/broker >> "$P7_WORK/vps/broker.log" 2>&1 &
  echo $! > "$P7_WORK/vps/broker.pid"
  p7_wait_health
}

# ---------------------------------------------------------------- requests

# p7_show FILE - a JSON body with every credential value replaced by <redacted>.
p7_show() {
  jq 'walk(if type=="object" then with_entries(if (.key|test("^(launch_token|access_token|client_secret|token|secret)$")) then .value="<redacted>" else . end) else . end)' "$1" 2>/dev/null || cat "$1"
  echo ""
}

# p7_call METHOD PATH [TOKEN_NAME|none] [JSON_BODY] - one request; prints status and redacted body.
p7_call() {
  local method="$1" path="$2" tok="${3:-none}" body="${4:-}"
  local args=(-s --max-time 30 -o "$P7_WORK/last.body" -w "%{http_code}" -X "$method" "$BROKER_URL$path")
  if [ "$tok" != "none" ]; then
    args+=(-H "Authorization: Bearer $(cat "$P7_WORK/tokens/$tok.token")")
  fi
  if [ -n "$body" ]; then
    args+=(-H "Content-Type: application/json" -d "$body")
  fi
  curl "${args[@]}" > "$P7_WORK/last.code"
  echo "$method $path -> HTTP $(cat "$P7_WORK/last.code")"
  p7_show "$P7_WORK/last.body"
}

# p7_life NAME - who owns token NAME, its lifetime, its end time, seconds left now, and the
# length of its delegation chain (display only, no signature check).
p7_life() {
  jq -r -R --argjson now "$(date +%s)" 'split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson
    | "\(.sub)\n  lifetime (exp - iat): \(.exp - .iat) s | ends at: \(.exp) | left now: \(.exp - $now) s | chain length: \((.delegation_chain // []) | length)"' \
    < "$P7_WORK/tokens/$1.token"
}

# p7_exp NAME - the token's end time (unix seconds) only.
p7_exp() {
  jq -r -R 'split(".")[1] | gsub("-";"+") | gsub("_";"/") | @base64d | fromjson | .exp' < "$P7_WORK/tokens/$1.token"
}

# p7_ends_by A B - compares two tokens' end times: "B ends <= A: yes|NO (A=…, B=…)".
p7_ends_by() {
  local a b
  a="$(p7_exp "$1")"; b="$(p7_exp "$2")"
  if [ "$b" -le "$a" ]; then echo "$2 ends no later than $1: yes ($1=$a, $2=$b)"; else echo "$2 ends no later than $1: NO ($1=$a, $2=$b)"; fi
}

# p7_app_token APP NAME - the app signs in with the credentials in $P7_WORK/apps/APP.json.
p7_app_token() {
  local code
  code="$(curl -s --max-time 30 -o "$P7_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/auth" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --slurpfile a "$P7_WORK/apps/$1.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
  jq -r '.access_token // empty' "$P7_WORK/last.body" > "$P7_WORK/tokens/$2.token"
  echo "POST /v1/app/auth -> HTTP $code (app token saved as $2)"
}

# p7_agent APP NAME MAX_TTL - the app creates agent NAME the production way, with a launch token
# whose max_ttl is MAX_TTL seconds, so the agent's own token lives about that long. Writes to
# files first (no pipe into head). Prints the two status lines and the agent's lifetime.
p7_agent() {
  local app="$1" name="$2" maxttl="$3" code nonce sig lt
  # The app signs in once and reuses its token (it lives 30 minutes): signing in for every
  # agent trips the broker's sign-in rate limit (HTTP 429), as the first container run showed.
  if [ ! -s "$P7_WORK/tokens/$app-app.token" ]; then
    p7_app_token "$app" "$app-app" > "$P7_WORK/last.out"
  fi
  code="$(curl -s --max-time 30 -o "$P7_WORK/last.body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/launch-tokens" \
    -H "Authorization: Bearer $(cat "$P7_WORK/tokens/$app-app.token")" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg n "p07-$name" --argjson m "$maxttl" '{agent_name:$n, allowed_scope:["read:data:*"], max_ttl:$m, ttl:30}')")"
  lt="$(jq -r '.launch_token // empty' "$P7_WORK/last.body")"
  echo "POST /v1/app/launch-tokens -> HTTP $code (max_ttl $maxttl)"
  nonce="$(curl -s --max-time 30 "$BROKER_URL/v1/challenge" | jq -r '.nonce // empty')"
  sig="$("$EDSIGN_BIN" "$nonce")"
  code="$(curl -s --max-time 30 -o "$P7_WORK/agents/$name.json" -w "%{http_code}" -X POST "$BROKER_URL/v1/register" \
    -H "Content-Type: application/json" \
    -d "$(jq -nc --arg lt "$lt" --arg n "$nonce" --arg pk "$(jq -r .public_key <<<"$sig")" \
          --arg s "$(jq -r .signature <<<"$sig")" --arg t "p07-task-$name" \
          '{launch_token:$lt, nonce:$n, public_key:$pk, signature:$s, orch_id:"p07-orch", task_id:$t, requested_scope:["read:data:*"]}')")"
  jq -r '.access_token // empty' "$P7_WORK/agents/$name.json" > "$P7_WORK/tokens/$name.token"
  echo "POST /v1/register -> HTTP $code (agent $name, expires_in $(jq -r '.expires_in // "?"' "$P7_WORK/agents/$name.json"))"
}

# p7_agent_id NAME - the agent id (SPIFFE id) of agent NAME.
p7_agent_id() {
  jq -r '.agent_id // empty' "$P7_WORK/agents/$1.json"
}

# p7_delegate FROM_TOKEN TO_AGENT NEW_NAME SCOPE_JSON [TTL] - the holder of FROM_TOKEN asks
# POST /v1/delegate; no TTL means the field is left out (the broker's default). A token, if any,
# is saved as NEW_NAME. Prints status, the redacted answer (expires_in shown) and "token: YES|no".
p7_delegate() {
  local body
  if [ -n "${5:-}" ]; then
    body="$(jq -nc --arg to "$(p7_agent_id "$2")" --argjson sc "$4" --argjson ttl "$5" '{delegate_to:$to, scope:$sc, ttl:$ttl}')"
  else
    body="$(jq -nc --arg to "$(p7_agent_id "$2")" --argjson sc "$4" '{delegate_to:$to, scope:$sc}')"
  fi
  p7_call POST /v1/delegate "$1" "$body"
  jq -r '.access_token // empty' "$P7_WORK/last.body" > "$P7_WORK/tokens/$3.token"
  if [ -s "$P7_WORK/tokens/$3.token" ]; then echo "token in the answer: YES (saved as $3)"; else echo "token in the answer: no"; fi
}

# p7_valid NAME - what a resource server would be told (POST /v1/token/validate).
p7_valid() {
  local out
  out="$(curl -s --max-time 30 -X POST "$BROKER_URL/v1/token/validate" -H "Content-Type: application/json" \
    -d "$(jq -nc --arg t "$(cat "$P7_WORK/tokens/$1.token")" '{token:$t}')" | jq -r '.valid')"
  echo "$1: valid=$out"
}

# p7_renew NAME - asks POST /v1/token/renew for token NAME; a new token, if any, is saved as
# NAME.new and replaces nothing else.
p7_renew() {
  p7_call POST /v1/token/renew "$1"
  jq -r '.access_token // empty' "$P7_WORK/last.body" > "$P7_WORK/tokens/$1.new.token"
  if [ -s "$P7_WORK/tokens/$1.new.token" ]; then echo "new token in the answer: YES (saved as $1.new)"; else echo "new token in the answer: no"; fi
}

# p7_count_text FILE TOKEN_NAME - lines of FILE holding token NAME's text.
p7_count_text() {
  grep -c -F -f "$P7_WORK/tokens/$2.token" "$1"
}
