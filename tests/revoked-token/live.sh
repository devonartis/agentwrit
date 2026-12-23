#!/usr/bin/env bash
# FIX-1 live stories, one story per run:
#     bash tests/revoked-token/live.sh <container|bare> <story>
# where <story> is pc2, s1 ... s10. Output is appended to the story's evidence file.
# Needs a broker already running at $BROKER_URL (bare s9 starts its own). Tokens are never printed.
set -u
MODE="$1"; STORY="$2"
export BROKER_URL="${BROKER_URL:-http://127.0.0.1:8793}" RT_WORK="${TMPDIR}/fix1-live-$MODE"
source tests/revoked-token/env.sh >/dev/null
# The test stack has its own project and port, so a restart (S9) never touches the default stack.
export COMPOSE_PROJECT_NAME=fix1rt AA_HOST_PORT="${BROKER_URL##*:}"
EV="$RT_DIR/evidence"; mkdir -p "$EV"
NOTHING="Token is not active (already released, revoked or expired) — nothing to release."
if [ -s "$RT_WORK/app.json" ]; then
  export P02_CLIENT_ID="$(jq -r .client_id "$RT_WORK/app.json")" P02_CLIENT_SECRET="$(jq -r .client_secret "$RT_WORK/app.json")"
  APP_TOKEN="$(cat "$RT_WORK/app-token" 2>/dev/null)"
fi
keep() { ( umask 077; printf '%s\n' "$@" >> "$RT_WORK/secrets" ); }
show() { local a out=""; for a in "$@"; do [[ $a == eyJ* ]] && a="<token>"; out+=" $a"; done; echo "\$$out"; }
run() { show "$@"; "$@"; echo "[exit $?]"; }
jtiof() { rt_claim "$1" jti; }
valid() { echo "validate -> $(curl -s -X POST "$BROKER_URL/v1/token/validate" -d "$(jq -nc --arg t "$1" '{token:$t}')" | jq -c '{valid,error}')"; }
agent() { rt_agent "$@"; keep "$TOKEN"; }
held() { rt_held "$1"; keep "$TOKEN"; }
revoke() { run ./bin/awrit revoke --level "$1" --target "$2" "${@:3}"; }
totals() { echo "totals: token_revoked_access=$(rt_count token_revoked_access) token_auth_failed=$(rt_count token_auth_failed)"; }
door() { show POST "$1" "$2"; rt_call "$1" "$2" "${3:-}"; }
events() { rt_events token_revoked_access --agent-id "$1"; }

banner() { # title who what why expected
  [ -f "$EV/$FILE" ] && return
  printf '# %s\n\n**Who:** %s\n\n**What:** %s\n\n**Why:** %s\n\n**How to run:** `bash tests/revoked-token/live.sh <container|bare> %s` with a broker running (see `user-stories.md`).\n\n**Expected:** %s\n' \
    "$1" "$2" "$3" "$4" "$STORY" "$5" > "$EV/$FILE"
}

pc2() {
  FILE=story-RT-PC2-sign-in.md
  banner "RT-PC2: broker up, operator and app sign in [PRECONDITION]" "Operator and App" \
    "The broker starts, the operator registers a test app, the app signs in." \
    "Nothing else can be tested without this." "Healthy broker, app registered and signed in, test client agrees."
  body() { rt_wait; rt_app "rt-app-$MODE"; rt_login; ( umask 077; echo "$APP_TOKEN" > "$RT_WORK/app-token" ); keep "$APP_TOKEN" "$P02_CLIENT_SECRET" "$AA_ADMIN_SECRET"; rt_client check; }
}
s1() {
  FILE=story-RT-S1-app-refused.md
  banner "RT-S1: an app holding a cancelled pass is refused [ACCEPTANCE]" "App (outside consumer) and Operator" \
    "The operator cancels an agent's pass; the app then tries to use it." \
    "If a cancelled pass still works, cancelling does nothing." "Refused with 401, no new pass, validate says invalid without saying revoked."
  body() { agent s1 rt-orch rt-s1; valid "$TOKEN"; revoke token "$(jtiof "$TOKEN")"; door /v1/token/renew "$TOKEN"; valid "$TOKEN"; }
}
s2() {
  FILE=story-RT-S2-thief-learns-nothing.md
  banner "RT-S2: a thief learns nothing [ACCEPTANCE]" "Security reviewer" \
    "Compare the answer for a cancelled pass with the answer for junk." \
    "A different answer tells a thief the pass was real and has been noticed." "Same status and same body apart from the request id."
  body() {
    agent s2 rt-orch rt-s2; revoke token "$(jtiof "$TOKEN")"
    local t; for t in "$TOKEN" not-a-real-token; do
      show POST /v1/token/renew "$t"
      rt_call /v1/token/renew "$t" | head -1
      jq -cS 'del(.request_id)' "$RT_WORK/body" | tee "$RT_WORK/s2-$([ "$t" = "$TOKEN" ] && echo a || echo b)"
    done
    run diff "$RT_WORK/s2-a" "$RT_WORK/s2-b"
  }
}
s3() {
  FILE=story-RT-S3-names-the-owner.md
  banner "RT-S3: every level of cancelling names the owner [ACCEPTANCE]" "Operator and App" \
    "Cancel by pass, by agent, by task and by hand-over chain, then use each cancelled pass." \
    "If the log does not say whose pass was used, nobody can follow up." "Each use adds exactly one token_revoked_access naming agent, task and orchestrator, and no token_auth_failed."
  body() {
    use() { totals; door /v1/token/renew "$1"; events "$2"; totals; }
    echo "--- by token"; agent s3tok rt-orch rt-s3-tok; revoke token "$(jtiof "$TOKEN")"; use "$TOKEN" "$ID"
    echo "--- by agent"; agent s3ag rt-orch rt-s3-ag; revoke agent "$ID"; use "$TOKEN" "$ID"
    echo "--- by task, two agents"; agent s3t1 rt-orch rt-s3-task; local t1="$TOKEN" i1="$ID"; agent s3t2 rt-orch rt-s3-task
    revoke task rt-s3-task --app "$(jq -r .app_id "$RT_WORK/app.json")"; use "$t1" "$i1"; use "$TOKEN" "$ID"
    echo "--- by chain: A hands work to B"
    run rt_client agent "a-$MODE"; run rt_client agent "b-$MODE"
    run rt_client delegate "a-$MODE" --to "b-$MODE" --scope "read:data:*" --as "handed-$MODE"
    held "a-$MODE"; local a="$ID"; held "handed-$MODE"; local handed="$TOKEN"; held "b-$MODE"; local b="$ID"
    echo "A=$a"; echo "B=$b"; revoke chain "$a"; use "$handed" "$b"
  }
}
s4() {
  FILE=story-RT-S4-every-door.md
  banner "RT-S4: every protected door records itself [ACCEPTANCE]" "Security reviewer" \
    "One cancelled agent tries renew, hand-over and release." \
    "A door that does not record is a door an attacker can try unnoticed." "Three refusals, three events each naming its path, no token_released."
  body() {
    agent s4 rt-orch rt-s4; revoke agent "$ID"
    local p; for p in /v1/token/renew /v1/delegate /v1/token/release; do door "$p" "$TOKEN"; done
    events "$ID"; echo "token_released for this agent: $(rt_count token_released --agent-id "$ID")"
  }
}
s5() {
  FILE=story-RT-S5-bad-is-not-cancelled.md
  banner "RT-S5: bad passes are not reported as cancelled ones [ACCEPTANCE]" "Security reviewer and Operator" \
    "Send expired, altered and junk passes, including cancelled ones that are also altered or expired." \
    "A forged pass could otherwise put an innocent agent's name in the log." "All refused; each adds one token_auth_failed and no token_revoked_access."
  body() {
    agent s5x rt-orch rt-s5-x 2; local expired="$TOKEN"
    agent s5c rt-orch rt-s5-c; local live="$TOKEN"
    revoke token "$(jtiof "$TOKEN")"; local cancelled="$TOKEN"
    agent s5ce rt-orch rt-s5-ce 3; revoke token "$(jtiof "$TOKEN")"; local both="$TOKEN"
    sleep 6
    local n t; for n in expired altered junk altered-cancelled cancelled-and-expired; do
      case $n in
        expired) t="$expired";; altered) t="$(rt_tamper "$live")";; junk) t=not-a-real-token;;
        altered-cancelled) t="$(rt_tamper "$cancelled")";; *) t="$both";;
      esac
      echo "--- $n"; totals; door /v1/token/renew "$t"; totals
    done
  }
}
s6() {
  FILE=story-RT-S6-good-still-work.md
  banner "RT-S6: good passes still work [ACCEPTANCE]" "App (keeps the agent's key)" \
    "Hand over, renew, give the new pass to an outside service, release." \
    "A security fix that breaks honest agents is not shippable." "Every call succeeds, the service accepts, no refusal events."
  body() {
    totals
    run rt_client agent "g-$MODE"; run rt_client agent "h-$MODE"
    run rt_client delegate "g-$MODE" --to "h-$MODE" --scope "read:data:*"
    run rt_client renew "g-$MODE"; held "g-$MODE"
    run rt_client service "g-$MODE" --expect accepted
    run rt_client release "g-$MODE"
    totals
  }
}
s7() {
  FILE=story-RT-S7-operator-needs-key.md
  banner "RT-S7: the operator cannot release a live agent pass without its key [ACCEPTANCE]" "Operator" \
    "The operator runs awrit token release on a live pass." \
    "Saying \"nothing to release\" about a live pass would leave it in use." "An error naming invalid_key_proof; the pass stays valid."
  body() { run rt_client agent "k-$MODE"; held "k-$MODE"; run ./bin/awrit token release --token "$TOKEN"; valid "$TOKEN"; }
}
s8() {
  FILE=story-RT-S8-release-again.md
  banner "RT-S8: releasing again is quiet [ACCEPTANCE]" "Agent, then Operator" \
    "The agent releases its own pass; the operator then releases it twice more." \
    "An alarming error on a harmless retry sends people chasing nothing." "Both exit 0 with \"$NOTHING\"; two token_revoked_access events."
  body() {
    run rt_client agent "r-$MODE"; held "r-$MODE"; run rt_client release "r-$MODE"; valid "$TOKEN"
    run ./bin/awrit token release --token "$TOKEN"; run ./bin/awrit token release --token "$TOKEN"
    events "$ID"
  }
}
s9() {
  FILE=story-RT-S9-other-refusal-is-error.md
  banner "RT-S9: a refusal for another reason stays an error [ACCEPTANCE]" "Operator" \
    "The broker is restarted expecting a different audience; the operator releases a live pass." \
    "Calling that \"nothing to release\" would hide a live pass." "An error with token audience mismatch; after restoring the broker the pass is valid."
  body() {
    restart() {
      if [ "$MODE" = container ]; then AA_AUDIENCE="$1" docker compose up -d broker 2>&1 | tail -1; rt_wait
      else rt_vps_start AA_PORT="${BROKER_URL##*:}" AA_AUDIENCE="$1"; fi
    }
    if [ "$MODE" = bare ]; then restart ""; rt_app rt-app-s9; rt_login; fi
    agent s9 rt-orch rt-s9
    echo "--- broker restarted with AA_AUDIENCE=rt-aud-other"; restart rt-aud-other
    run ./bin/awrit token release --token "$TOKEN"
    echo "--- broker restored"; restart ""; valid "$TOKEN"
    [ "$MODE" = bare ] && rt_vps_stop
  }
}
s10() {
  FILE=story-RT-S10-no-secrets.md
  banner "RT-S10: the audit log holds no secrets [ACCEPTANCE]" "Security reviewer" \
    "Export the whole audit log and search it for every pass and secret used." \
    "An audit log with live passes in it is a second way in." "Zero matches."
  body() {
    ./bin/awrit audit events --limit 1000 --json > "$RT_WORK/audit.json"
    echo "events exported: $(jq '.events|length' "$RT_WORK/audit.json") of $(jq .total "$RT_WORK/audit.json")"
    echo "secrets searched for: $(sort -u "$RT_WORK/secrets" | grep -c .)"
    echo "matching lines: $(grep -c -F -f <(sort -u "$RT_WORK/secrets" | grep .) "$RT_WORK/audit.json")"
    run rt_client scan "$RT_WORK/audit.json"
  }
}

"$STORY"
{
  printf '\n## %s mode (%s, commit %s)\n\n```\n' "$MODE" "$(date -u +%FT%RZ)" "$(git rev-parse --short HEAD)"
  body 2>&1 | sed "s|$RT_WORK|\$RT_WORK|g"
  printf '```\n'
} | tee -a "$EV/$FILE"
