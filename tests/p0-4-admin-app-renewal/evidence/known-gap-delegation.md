# Known gap (not a P0-4 story) — operator power can still be renewed through delegation

**Who:** The security reviewer, checking a finding from the independent code review of P0-4.

**What:** P0-4 stops the renew door from swapping operator and app tokens. But a different door, delegation (`POST /v1/delegate`), lets the holder of *any* valid token hand some of its permissions to a registered agent. The new token belongs to the agent, so the renew door accepts it. The reviewer takes a live operator token, delegates the operator's "read the audit trail" permission to an existing agent, renews the resulting token, and uses the renewed token on the operator's audit route.

**Why:** If this works, a thief with a stolen operator token can still turn it into a token that carries operator power and can be renewed forever, which is what P0-4 set out to stop. The fix belongs to P0-6 ("Only an agent may delegate", scenario AC-02), which is already specified and in the P0 order. This file records the gap so nobody reads the P0-4 evidence as closing it.

**How to run:** Source the environment file (bare-binary broker from the P0-4 run). Get a live operator token. Delegate `admin:audit:*` to the agent created in story S8. Show who owns the delegated token and what it may do. Renew it. Use the renewed token on the audit route.

**Expected (today, before P0-6):** the delegation succeeds, the delegated token is owned by the agent and carries `admin:audit:*`, renewal succeeds, and the renewed token opens the audit route. After P0-6 the delegation step must be refused with 403.

## Test Output

### Bare-binary mode: operator token -> delegate to an agent -> renew -> audit route
```
$ p4_admin_token gapop; AG="$(p4_valid s8new >/dev/null; jq -r -R "split(\".\")[1] | gsub(\"-\";\"+\") | gsub(\"_\";\"/\") | @base64d | fromjson | .sub" < "$P4_WORK/tokens/s8new.token")"; p4_call POST /v1/delegate gapop "{\"delegate_to\":\"$AG\",\"scope\":[\"admin:audit:*\"],\"ttl\":60}" >/dev/null; echo "POST /v1/delegate with the operator token -> HTTP $(cat "$P4_WORK/last.code")"; jq -r ".access_token // empty" "$P4_WORK/last.body" > "$P4_WORK/tokens/gapdel.token"; p4_claims gapdel; p4_renew gapdel | grep -E "HTTP|new token"; p4_audit_route gapdel.new
POST /v1/admin/auth -> HTTP 200 (operator token saved as gapop, expires_in=300)
POST /v1/delegate with the operator token -> HTTP 200
owner (sub): spiffe://agentwrit.local/agent/p04-orch/p04-s8/3f0ce3ebc91ddac7
scope: ["admin:audit:*"]
lifetime (exp - iat): 60 seconds
POST /v1/token/renew -> HTTP 200
new token in the answer: YES (saved as gapdel.new)
GET /v1/audit/events with gapdel.new -> HTTP 200
[command exit status: 0]
```

## Result (bare-binary mode)

GAP CONFIRMED, as the reviewer said — not a P0-4 story, recorded for P0-6. The operator token delegated admin:audit:* to the agent from S8 (HTTP 200). The delegated token is owned by the agent, so the P0-4 check let it renew (HTTP 200, new token), and the renewed token opened the operator's audit route (HTTP 200). P0-4 closes direct renewal of operator and app tokens; it does not close this path. P0-6 AC-02 ('Only an agent may delegate') is the fix.
