#!/usr/bin/env bash
# FIX-1 (#97) regression: a cancelled token gets the generic 401, the audit log names its owner,
# and `awrit token release` on it exits 0. Needs a running broker (BROKER_URL), AA_ADMIN_SECRET,
# and ./bin/awrit, ./bin/edsign. Leaves one test app and two agents behind.
set -u
url="${BROKER_URL:-http://localhost:8080}"
fail() { echo "FAIL: $*"; exit 1; }
[ -n "${AA_ADMIN_SECRET:-}" ] || fail "AA_ADMIN_SECRET is not set"
for tool in curl jq ./bin/awrit ./bin/edsign; do command -v "$tool" >/dev/null || fail "missing $tool"; done
curl -sf "$url/v1/health" >/dev/null || fail "no broker at $url"
export AACTL_BROKER_URL="$url" AACTL_ADMIN_SECRET="$AA_ADMIN_SECRET"

post() { curl -s -X POST "$url$1" -H 'Content-Type: application/json' "${@:2}"; }
app="$(./bin/awrit app register --name "rt-regression-$$-$RANDOM" --scopes 'read:data:*' --json)" || fail "app register"
app_token="$(post /v1/app/auth -d "$(jq -c '{client_id,client_secret}' <<<"$app")" | jq -r .access_token)"

keys="$(mktemp -d)"
trap 'rm -rf "$keys"' EXIT
svc="https://service.test/data"
agent() { # agent TASK - prints the register answer; keeps the agent's key in $keys/TASK
  local lt nonce sig
  lt="$(post /v1/app/launch-tokens -H "Authorization: Bearer $app_token" \
    -d "$(jq -nc --arg t "$1" '{agent_name:"rt-reg",orch_id:"rt-orch",task_id:$t,allowed_scope:["read:data:*"]}')" | jq -r .launch_token)"
  nonce="$(curl -s "$url/v1/challenge" | jq -r .nonce)"
  sig="$(./bin/edsign -key "$keys/$1" "$nonce")"
  post /v1/register -d "$(jq -nc --arg l "$lt" --arg n "$nonce" --arg t "$1" --argjson k "$sig" \
    '{launch_token:$l,nonce:$n,public_key:$k.public_key,signature:$k.signature,orch_id:"rt-orch",task_id:$t,requested_scope:["read:data:*"]}')"
}
good="$(agent rt-good | jq -r .access_token)"
gone_json="$(agent rt-gone)"
gone="$(jq -r .access_token <<<"$gone_json")"
gone_id="$(jq -r .agent_id <<<"$gone_json")"
[ -n "$gone_id" ] && [ "$gone_id" != null ] || fail "agent registration"

./bin/awrit revoke --level agent --target "$gone_id" >/dev/null || fail "revoke"
resp="$(post /v1/token/renew -H "Authorization: DPoP $gone" -w '\n%{http_code}')"
[ "${resp##*$'\n'}" = 401 ] || fail "cancelled token: status ${resp##*$'\n'}, want 401"
[ "$(jq -r '.detail' <<<"${resp%$'\n'*}")" = "token verification failed" ] || fail "cancelled token: wrong detail"
grep -qi revoked <<<"$resp" && fail "cancelled token: the answer says revoked"

events="$(./bin/awrit audit events --event-type token_revoked_access --agent-id "$gone_id" --json)"
[ "$(jq -r .total <<<"$events")" = 1 ] || fail "want exactly one token_revoked_access"
[ "$(jq -r '.events[0]|"\(.task_id) \(.orch_id) \(.outcome) \(.resource)"' <<<"$events")" = "rt-gone rt-orch denied /v1/token/renew" ] ||
  fail "the event does not name the owner and the path"

out="$(./bin/awrit token release --token "$gone" 2>&1)" || fail "release of a cancelled token exits non-zero: $out"
grep -q "nothing to release" <<<"$out" || fail "release message: $out"
(umask 077; printf '%s' "$good" > "$keys/good.token")
proof="$(./bin/edsign -key "$keys/rt-good" -proof GET "$svc" "$keys/good.token")"
[ "$(post /v1/token/validate -d "$(jq -nc --arg t "$good" --arg p "$proof" --arg u "$svc" '{token:$t,proof:$p,method:"GET",url:$u}')" | jq -r .valid)" = true ] || fail "a good token stopped working"
echo "FIX-1 regression: all checks passed"
