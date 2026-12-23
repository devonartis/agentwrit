#!/usr/bin/env bash
# regression.sh — what must NOT change when the operator's launch-token route is removed.
#
# Run it against a broker that is already up (this script never starts or stops one), in both
# Container and VPS mode, after the acceptance stories. It is a regression guard, not live-test
# evidence: the evidence is the story files. Written by the test-author from the spec
# (.plans/specs/2026-11-11-remove-admin-launch-tokens-spec.html, section 3) and requirements
# R1 to R4 only.
#
# Covers: the app route (inside the limit, outside the limit, wrong caller), the operator's
# other work (apps, cancel, audit), agent registration, and the old route staying gone.
# It does NOT touch the old route to create anything; every launch token comes from an app.
#
# Needs: ./bin/awrit, ./bin/edsign (build with: go build -o bin/edsign ./tests/sec-l2b/edsign),
#        curl, jq. The admin secret comes from AA_ADMIN_SECRET if set, otherwise from env.sh.
# Usage (repo root):  ./tests/remove-admin-launch-tokens/regression.sh
set -uo pipefail

PRESET_SECRET="${AA_ADMIN_SECRET:-}"
# shellcheck source=/dev/null
source "$(dirname "${BASH_SOURCE[0]}")/env.sh"
if [ -n "$PRESET_SECRET" ]; then
  export AA_ADMIN_SECRET="$PRESET_SECRET"
  export AACTL_ADMIN_SECRET="$PRESET_SECRET"
fi

AWRIT="${AWRIT:-./bin/awrit}"
RUN="rlreg$(date +%s)"
W="$RL_WORK/regression"
mkdir -p "$W"

PASS=0
FAIL=0
ok()  { PASS=$((PASS+1)); echo "  PASS: $1"; }
bad() { FAIL=$((FAIL+1)); echo "  FAIL: $1"; }
check() { # check "description" expected actual
  if [ "$2" = "$3" ]; then ok "$1"; else bad "$1 (expected '$2', got '$3')"; fi
}
code_of() { # code_of METHOD PATH TOKEN_FILE|none [BODY]  -> prints status, body in $W/body
  local method="$1" path="$2" tokfile="$3" body="${4:-}"
  local args=(-s -o "$W/body" -w "%{http_code}" -X "$method" "$BROKER_URL$path")
  [ "$tokfile" != "none" ] && args+=(-H "Authorization: Bearer $(cat "$tokfile")")
  [ -n "$body" ] && args+=(-H "Content-Type: application/json" -d "$body")
  curl "${args[@]}"
}

for dep in curl jq; do
  command -v "$dep" >/dev/null 2>&1 || { echo "FAIL: missing dependency: $dep"; exit 1; }
done
[ -x "$AWRIT" ] || { echo "FAIL: $AWRIT not built (go build -o bin/awrit ./cmd/awrit)"; exit 1; }
[ -x "$EDSIGN_BIN" ] || { echo "FAIL: $EDSIGN_BIN not built (go build -o bin/edsign ./tests/sec-l2b/edsign)"; exit 1; }

echo "=== remove-admin-launch-tokens regression ==="
echo "Broker: $BROKER_URL   run id: $RUN"

echo "-- broker and operator sign-in"
check "health answers 200" "200" "$(code_of GET /v1/health none)"
rl_admin_login >/dev/null
[ -s "$RL_WORK/admin.token" ] && ok "operator signs in with the admin secret" || { bad "operator sign-in gave no token"; exit 1; }

echo "-- R4 operator registers and manages apps (awrit)"
"$AWRIT" --json app register --name "$RUN" --scopes "read:data:*,write:logs:*" > "$RL_WORK/app.json" 2>/dev/null
APP_ID="$(jq -r '.app_id // empty' "$RL_WORK/app.json")"
[ -n "$APP_ID" ] && [ -n "$(jq -r '.client_secret // empty' "$RL_WORK/app.json")" ] \
  && ok "awrit app register returns app id and credentials" || { bad "awrit app register failed"; exit 1; }
"$AWRIT" --json app list > "$W/list.json" 2>/dev/null
check "awrit app list shows the new app" "1" "$(jq --arg n "$RUN" '[.apps[] | select(.name==$n)] | length' "$W/list.json")"
"$AWRIT" --json app get "$APP_ID" > "$W/get.json" 2>/dev/null
check "awrit app get returns the app" "$RUN" "$(jq -r '.name // empty' "$W/get.json")"

echo "-- R2 app route, inside the limit"
rl_app_login >/dev/null
[ -s "$RL_WORK/app.token" ] && ok "app signs in" || { bad "app sign-in gave no token"; exit 1; }
check "app token carries app:launch-tokens:*" "true" "$(jq -r '.scopes | index("app:launch-tokens:*") != null' "$RL_WORK/last.body" 2>/dev/null || echo false)"
LT_REQ='{"agent_name":"rl-reg-agent","orch_id":"rl-orch","task_id":"'"$RUN"'","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":30}'
check "app creates a launch token inside its limit: 201" "201" "$(code_of POST /v1/app/launch-tokens "$RL_WORK/app.token" "$LT_REQ")"
LT="$(jq -r '.launch_token // empty' "$W/body")"
[ -n "$LT" ] && ok "response carries a launch_token" || bad "no launch_token in the 201 response"

echo "-- agent registration with that launch token"
rl_register_agent "$LT" '["read:data:*"]' "$RUN" >/dev/null
AGENT_ID="$(jq -r '.agent_id // empty' "$RL_WORK/agent.json")"
[ -s "$RL_WORK/agent.token" ] && ok "agent registers and receives its own token" || bad "agent registration failed"
# validate as an outside service would: the token plus the agent's proof (P2-1)
svc_body() {
  local proof
  tr -d '\n' < "$RL_WORK/agent.token" > "$W/agent.token"
  proof="$("$EDSIGN_BIN" -key "$RL_WORK/agent.key" -proof GET https://service.test/data "$W/agent.token")"
  jq -nc --rawfile t "$W/agent.token" --arg p "$proof" '{token:$t, proof:$p, method:"GET", url:"https://service.test/data"}'
}
VAL="$(code_of POST /v1/token/validate none "$(svc_body)")"
check "token validate answers 200" "200" "$VAL"
check "agent token is valid" "true" "$(jq -r '.valid' "$W/body")"

echo "-- R2 app route, outside the limit"
OUT_REQ='{"agent_name":"rl-reg-greedy","orch_id":"rl-orch","task_id":"rl-task","allowed_scope":["delete:data:*"],"max_ttl":300,"ttl":30}'
check "launch token outside the app's limit is refused: 403" "403" "$(code_of POST /v1/app/launch-tokens "$RL_WORK/app.token" "$OUT_REQ")"
check "refusal says forbidden" "forbidden" "$(jq -r '.error_code // empty' "$W/body")"
"$AWRIT" --json audit events --event-type scope_ceiling_exceeded > "$W/audit-ceiling.json" 2>/dev/null
check "audit holds scope_ceiling_exceeded for this app (outcome denied)" "true" \
  "$(jq --arg a "app:$APP_ID" '[.events[] | select(.agent_id==$a and .outcome=="denied")] | length >= 1' "$W/audit-ceiling.json")"

echo "-- R3 operator token on the app route is still refused"
check "operator token on /v1/app/launch-tokens: 403" "403" "$(code_of POST /v1/app/launch-tokens "$RL_WORK/admin.token" "$LT_REQ")"
check "refusal is insufficient_scope" "insufficient_scope" "$(jq -r '.error_code // empty' "$W/body")"

echo "-- R1 the old operator route is gone (404 for every caller and method)"
check "operator token, POST: 404" "404" "$(code_of POST /v1/admin/launch-tokens "$RL_WORK/admin.token" "$LT_REQ")"
check "no launch_token was handed back" "" "$(jq -r '.launch_token // empty' "$W/body" 2>/dev/null)"
check "app token, POST: 404" "404" "$(code_of POST /v1/admin/launch-tokens "$RL_WORK/app.token" "$LT_REQ")"
check "no token at all, POST: 404" "404" "$(code_of POST /v1/admin/launch-tokens none "$LT_REQ")"
check "operator token, GET: 404" "404" "$(code_of GET /v1/admin/launch-tokens "$RL_WORK/admin.token")"
check "operator token, DELETE: 404" "404" "$(code_of DELETE /v1/admin/launch-tokens "$RL_WORK/admin.token")"

echo "-- spec section 3: a caller that is not an app is refused on the app route"
# Since P0-6 (16 Dec) only agents delegate and no agent can hold an app: permission,
# so the 11 Nov setup (the app delegates app:launch-tokens:* to its agent) is refused
# first. The handler's own "only an app" check is proven by the unit test
# TestHandleCreateLaunchToken_GuardWithoutMiddleware.
DEL_BODY="$(jq -nc --arg to "$AGENT_ID" '{delegate_to:$to, scope:["app:launch-tokens:*"]}')"
check "app cannot delegate app:launch-tokens:* to its agent: 403" "403" "$(code_of POST /v1/delegate "$RL_WORK/app.token" "$DEL_BODY")"
check "the agent's own token is refused on the app route: 403" "403" "$(curl -s -o "$W/body" -w "%{http_code}" -X POST "$BROKER_URL/v1/app/launch-tokens" -H "Authorization: DPoP $(cat "$RL_WORK/agent.token")" -H "Content-Type: application/json" -d "$LT_REQ")"
check "no launch_token was handed to the agent" "" "$(jq -r '.launch_token // empty' "$W/body" 2>/dev/null)"

echo "-- R4 operator cancels the agent and reads the audit trail (awrit)"
"$AWRIT" --json revoke --level agent --target "$AGENT_ID" > "$W/revoke.json" 2>/dev/null
check "awrit revoke --level agent reports revoked" "true" "$(jq -r '.revoked' "$W/revoke.json")"
code_of POST /v1/token/validate none "$(svc_body)" >/dev/null
check "cancelled agent token is no longer valid" "false" "$(jq -r '.valid' "$W/body")"
"$AWRIT" --json audit events --event-type launch_token_issued > "$W/audit-issued.json" 2>/dev/null
check "audit holds launch_token_issued events" "true" "$(jq '(.events | length) >= 1' "$W/audit-issued.json")"

echo "-- R4 operator updates and removes the app (awrit)"
"$AWRIT" --json app update --id "$APP_ID" --scopes "read:data:*" > "$W/update.json" 2>/dev/null
check "awrit app update changes the limit" "read:data:*" "$(jq -r '.scopes | join(",")' "$W/update.json")"
"$AWRIT" --json app remove --id "$APP_ID" > "$W/remove.json" 2>/dev/null
check "awrit app remove reports inactive" "inactive" "$(jq -r '.status // empty' "$W/remove.json")"
APP_AUTH="$(code_of POST /v1/app/auth none "$(jq -nc --slurpfile a "$RL_WORK/app.json" '{client_id:$a[0].client_id, client_secret:$a[0].client_secret}')")"
check "removed app can no longer sign in: 401" "401" "$APP_AUTH"

echo ""
echo "Passed: $PASS   Failed: $FAIL"
if [ "$FAIL" -eq 0 ]; then echo "REGRESSION: PASS"; exit 0; else echo "REGRESSION: FAIL"; exit 1; fi
