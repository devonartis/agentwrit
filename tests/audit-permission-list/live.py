"""Row 15 live test: every permission in an audit entry can be read.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/audit-permission-list/live.py container|binary

Starts its own broker (project row15perms, port 18115), writes evidence/<mode>.md and
stops what it started. AUDITPERMS_OLD_BROKER (binary mode) names a broker built before
the fix, to check that entries it saved still verify. No token, key or secret is written.
"""
import hashlib
import json
import os
import re
import secrets
import sqlite3
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

MODE = sys.argv[1]
HERE = Path(__file__).parent
PORT = 18115
BROKER = f"http://127.0.0.1:{PORT}"
WORK = Path(tempfile.mkdtemp(prefix="auditperms-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER}  # the container port differs inside
PROJECT = "row15perms"
ENV["COMPOSE_PROJECT_NAME"] = PROJECT
COMPOSE = ["docker", "compose", "-p", PROJECT]
OLD = os.environ.get("AUDITPERMS_OLD_BROKER") if MODE == "binary" else None
OUT, RESULTS, PROC = [], [], None


def say(line=""):
    OUT.append(line)
    print(line)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    cell = lambda v: str(v).replace("|", "\\|")  # details hold "|", which would split the cell
    say(f"| {label} | {cell(want)} | {cell(got)} | {'PASS' if ok else 'FAIL'} |")


def table(title, who, why):
    say(f"\n## {title}\n\n**Who:** {who}  \n**Why it matters:** {why}\n\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


def call(path, body=None, headers=None, method="POST", url=None):
    req = urllib.request.Request(url or BROKER + path, method=method,
                                 data=None if body is None else json.dumps(body).encode(),
                                 headers={"Content-Type": "application/json", **(headers or {})})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            status, raw = r.status, r.read()
    except urllib.error.HTTPError as e:
        status, raw = e.code, e.read()
    try:
        return status, json.loads(raw)
    except ValueError:
        return status, {}


def start(restart=False, binary="./bin/broker"):
    global PROC
    if MODE == "container":
        how = ["start", "broker"] if restart else ["up", "-d", "--build", "--force-recreate", "broker"]
        subprocess.run([*COMPOSE, *how], env=ENV, check=True, capture_output=True)
    else:
        env = {**ENV, "AA_PORT": str(PORT), "AA_DB_PATH": str(WORK / "data.db"),
               "AA_SIGNING_KEY_PATH": str(WORK / "signing.key")}
        PROC = subprocess.Popen([binary], env=env,
                                stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
    for _ in range(60):
        try:
            if health()["status"]:
                return
        except (OSError, KeyError):
            pass
        time.sleep(0.5)
    raise SystemExit("broker did not start")


def stop():
    if MODE == "container":
        subprocess.run([*COMPOSE, "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def container_id():
    return subprocess.check_output([*COMPOSE, "ps", "-q", "broker"], env=ENV, text=True).strip()


QUERY = "SELECT * FROM audit_events ORDER BY length(id), id"


def saved_log():
    """The auditor's copy: the rows as they are in the database, not as the broker tells them."""
    if MODE == "container":
        raw = subprocess.check_output(["docker", "exec", container_id(), "sqlite3", "-json",
                                       "/data/data.db", QUERY], text=True)
        return json.loads(raw or "[]")
    db = sqlite3.connect(f"file:{WORK / 'data.db'}?mode=ro", uri=True)
    db.row_factory = sqlite3.Row
    rows = [dict(r) for r in db.execute(QUERY)]
    db.close()
    return rows


def fingerprint(r):
    """The hash rule in docs/concepts.md, for a database row or an entry from the API."""
    text = "agentwrit-audit-v2\n"
    for name in sorted(r):
        value = str(r[name] or "")
        if name != "hash" and value:
            text += f"{name}:{len(value.encode())}:{value}\n"
    return hashlib.sha256(text.encode()).hexdigest()


def old_fingerprint(r):
    """The rule of earlier versions. Only entries saved by the earlier broker may use it."""
    text = "|".join(str(r.get(k) or "") for k in ("prev_hash", "id", "timestamp", "event_type", "agent_id",
                                                  "task_id", "orch_id", "detail", "resource", "outcome"))
    text += f"|{r.get('deleg_depth') or 0}|{r.get('deleg_chain_hash') or ''}|{r.get('bytes_transferred') or 0}"
    return hashlib.sha256(text.encode()).hexdigest()


def right(r):
    return r["hash"] == fingerprint(r) or bool(OLD) and r["hash"] == old_fingerprint(r)


def breaks(rows):
    """The auditor's own check: numbers in a row, each entry linked to the one before, fingerprints right."""
    bad, prev = 0, "0" * 64
    for i, r in enumerate(rows, 1):
        ok = r["id"] == f"evt-{i:06d}" and r["prev_hash"] == prev and right(r)
        bad += not ok
        prev = r["hash"]
    return bad


def health():
    return call("/v1/health", method="GET")[1]


def events():
    """Every entry as the operator reads it, past the 1000-per-request cap."""
    found, total = [], 1
    while len(found) < total:
        page = json.loads(awrit("audit", "events", "--limit", "1000", "--offset", str(len(found))))
        found, total = found + page["events"], page["total"]
    return found


def mine(before):
    """Entries written since the saved log held `before` rows."""
    return events()[before:]


def one(new, event_type, *words):
    found = [e for e in new if e["event_type"] == event_type and all(w in e["detail"] for w in words)]
    return found[0] if found else {"detail": "(no such entry)", "outcome": ""}


def shown(*entries):
    say("\nThe entries as the operator reads them:\n\n```")
    for e in entries:
        say(f"{e.get('event_type', '?')} [{e['outcome']}] {e['detail']}")
    say("```")


def app_token(app):
    return call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})[1].get("access_token", "")


def api_breaks(all_events):
    """The same fingerprint check, on what the API returns rather than on the database."""
    bad = 0
    for r in all_events:
        bad += not right(r)
    return bad


def app_token(app):
    return call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})[1].get("access_token", "")


# Names holding the words the secret hider looks for, in the forms that used to cut a list.
P1, P2, P3 = "read:data:secret=x", "read:data:password: y", "read:data:client secret for z: w"
LAST = "write:data:everything"
PERMS = [P1, P2, P3, LAST]


def listed(perms, sep=" "):
    """A permission list as the broker writes it."""
    out = sep.join(p if re.fullmatch(r"[A-Za-z0-9._:/*@-]+", p) else json.dumps(p) for p in perms)
    return out if sep == "," else f"[{out}]"


def invite(token, scope, name="worker"):
    return call("/v1/app/launch-tokens", {"agent_name": name, "allowed_scope": list(scope), "max_ttl": 300,
                "orch_id": "ops", "task_id": f"perms-{RUN}"}, {"Authorization": f"Bearer {token}"})


def register(launch_token, requested):
    key = WORK / f"{secrets.token_hex(4)}.key"
    _, ch = call("/v1/challenge", method="GET")
    sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(key), ch["nonce"]]))
    status, reg = call("/v1/register", {"launch_token": launch_token, "nonce": ch["nonce"], **sig,
                                        "requested_scope": list(requested)})
    return status, {**reg, "key": key}


def proof(agent, method, url):
    token_file = WORK / f"{secrets.token_hex(4)}.token"
    token_file.write_text(agent["access_token"])
    token_file.chmod(0o600)
    out = subprocess.check_output(["./bin/edsign", "-key", str(agent["key"]), "-proof", method, url,
                                   str(token_file)], text=True).strip()
    token_file.unlink()
    return out


def as_agent(agent, method, path, body=None):
    return call(path, body, {"Authorization": f"DPoP {agent['access_token']}",
                             "DPoP": proof(agent, method, BROKER + path)}, method=method)[0]


def delegate(agent, to, scope):
    return as_agent(agent, "POST", "/v1/delegate", {"delegate_to": to, "scope": scope, "ttl": 60})


def stories():
    old_rows = []
    if OLD:
        app = json.loads(awrit("app", "register", "--name", f"early-{RUN}", "--scopes", ",".join(PERMS)))
        invite(app_token(app), PERMS)
        old_rows = saved_log()
        say("\nSaved by the earlier version (kept as it was saved):\n\n```")
        for r in old_rows:
            if r["event_type"] in ("app_registered", "launch_token_issued"):
                say(f"{r['event_type']} {r['detail']}")
        say("```")
        stop()
        start(restart=True)

    table("S1 [PRECONDITION]: ordinary work reads as before", "Operator, an app and an agent",
          "People already search the log for these texts.")
    before = len(saved_log())
    plain = json.loads(awrit("app", "register", "--name", f"plain-{RUN}", "--scopes", "read:data:*"))
    ptoken = app_token(plain)
    check("app signs in", True, bool(ptoken))
    _, lt = invite(ptoken, ["read:data:*"])
    check("agent registers", 200, register(lt["launch_token"], ["read:data:x"])[0])
    new = mine(before)
    check("launch_token_issued text", f"launch token issued for agent=worker scope=[read:data:*] max_ttl=300 "
          f"created_by=app:{plain['app_id']} app_id={plain['app_id']}", one(new, "launch_token_issued")["detail"])
    check("agent_registered text", f"Agent registered with scope [read:data:x] app_id={plain['app_id']}",
          one(new, "agent_registered")["detail"])

    table("S2 [ACCEPTANCE]: the operator reads everything an agent was given", "Operator, an app, two agents, an outside service",
          "If a permission can hide the ones after it, nobody can tell from the log what an agent may do.")
    before = len(saved_log())
    app = json.loads(awrit("app", "register", "--name", f"customer-{RUN}", "--scopes", ",".join(PERMS)))
    app_id, token = app["app_id"], app_token(app)
    awrit("app", "update", "--id", app_id, "--scopes", ",".join(PERMS + ["read:data:extra"]))
    _, lt = invite(token, PERMS)
    s1, a = register(lt["launch_token"], PERMS)
    _, lt = invite(token, PERMS)
    s2, b = register(lt["launch_token"], PERMS)
    check("two agents register", "200 200", f"{s1} {s2}")
    service = "https://reports.example.com/data"
    seen = call("/v1/token/validate", {"token": a["access_token"], "method": "GET", "url": service,
                                       "proof": proof(a, "GET", service)})[1]
    given = seen.get("claims", {}).get("scope", [])
    check("outside service is told the token carries these", PERMS, given)
    check("agent delegates everything to the other", 200, delegate(a, b["agent_id"], PERMS))
    new = mine(before)
    signup = next(e for e in new if e["event_type"] == "agent_registered" and e["agent_id"] == a["agent_id"])
    check("sign-up entry", f"Agent registered with scope {listed(PERMS)} app_id={app_id}", signup["detail"])
    check("permissions the service sees that the sign-up entry does not show", [],
          [p for p in given if p not in signup["detail"]])
    entries = [signup]
    for kind, want in (
        ("app_registered", f"app=customer-{RUN} client_id={app['client_id']} scopes={listed(PERMS)} token_ttl="),
        ("app_updated", f"app_id={app_id} scopes={listed(PERMS + ['read:data:extra'])} updated_by=admin"),
        ("launch_token_issued", f"launch token issued for agent=worker scope={listed(PERMS)} max_ttl=300 created_by=app:{app_id} app_id={app_id}"),
        ("delegation_created", f"delegation from {a['agent_id']} to {b['agent_id']} scope={listed(PERMS)} depth=1"),
    ):
        e = one(new, kind)
        check(f"{kind} entry", True, e["detail"].startswith(want))
        entries.append(e)
    shown(*entries)

    table("S3 [ACCEPTANCE]: refusals show both lists", "An app and its agents; operator reading the log",
          "After a refusal the investigator needs to see what was asked for and what was allowed.")
    before = len(saved_log())
    over = PERMS + ["write:other:thing"]
    check("app asks beyond its limit", 403, invite(token, over)[0])
    _, lt = invite(token, PERMS)
    check("agent asks beyond its launch token", 403, register(lt["launch_token"], over)[0])
    check("agent delegates beyond what it holds", 403, delegate(a, b["agent_id"], over))
    check("agent calls an operator route", 403, as_agent(a, "GET", "/v1/audit/events"))
    narrowed = [P1, LAST]
    awrit("app", "update", "--id", app_id, "--scopes", ",".join(narrowed))
    check("agent registers after the app's limit was narrowed", 403, register(lt["launch_token"], PERMS)[0])
    new = mine(before)
    ceiling = PERMS + ["read:data:extra"]
    found = []
    for label, kind, words, want in (
        ("app limit", "scope_ceiling_exceeded", [], f"app={app_id} requested={listed(over)} ceiling={listed(ceiling)}"),
        ("launch token", "registration_policy_violation", ["exceeds allowed"],
         f"scope violation: requested {listed(over)} exceeds allowed {listed(PERMS)} app_id={app_id}"),
        ("delegation", "delegation_attenuation_violation", [],
         f"delegation_attenuation_violation | delegator={a['agent_id']} | target={b['agent_id']} | requested={listed(over)} | allowed={listed(PERMS)}"),
        ("operator route", "scope_violation", ["actual="],
         f"scope_violation | required=admin:audit:* | actual={listed(PERMS, ',')} | path=/v1/audit/events"),
        ("narrowed limit", "registration_policy_violation", ["current limit"],
         f"scope violation: requested {listed(PERMS)} exceeds the app's current limit {listed(narrowed)} app_id={app_id}"),
    ):
        e = one(new, kind, *words)
        check(f"{label}: entry", want, e["detail"])
        check(f"{label}: outcome", "denied", e["outcome"])
        found.append(e)
    shown(*found)

    table("S4 [ACCEPTANCE]: what is not a permission list is hidden as before", "An app and an agent; operator reading the log",
          "Showing permissions must not start storing real secrets sent in other places.")
    before = len(saved_log())
    check("app invites an agent with a password in its name", 201,
          invite(ptoken, ["read:data:*"], name="password: HUNTER2")[0])
    _, lt = invite(ptoken, ["read:data:*"])
    check("agent asks for something that is not a permission", 403,
          register(lt["launch_token"], ["secret=HUNTER3", "read:data:x"])[0])
    new = mine(before)
    check("secrets stored", 0, sum("HUNTER" in e["detail"] for e in new))
    named = one(new, "launch_token_issued", "REDACTED")
    check("name entry", f'launch token issued for agent="password: ***REDACTED***" scope=[read:data:*] max_ttl=300 '
          f"created_by=app:{plain['app_id']} app_id={plain['app_id']}", named["detail"])
    refused = one(new, "registration_policy_violation")
    check("refusal entry", f'scope violation: requested ["secret=***REDACTED***"] exceeds allowed [read:data:*] app_id={plain["app_id"]}', refused["detail"])
    shown(named, refused)

    table("S5 [ACCEPTANCE]: restart, then the auditor reads everything", "Operator restarts; auditor reads database and API",
          "Changing what is stored must not break the proof that nothing was altered.")
    count = len(saved_log())
    stop()
    start(restart=True)
    _, lt = invite(app_token(plain), ["read:data:*"])
    register(lt["launch_token"], ["read:data:x"])
    rows = saved_log()
    check("new entries were added", True, len(rows) > count)
    check("auditor: breaks in the saved log", 0, breaks(rows))
    check("auditor: fingerprints that do not match what the API returns", 0, api_breaks(events()))
    if OLD:
        check(f"the {len(old_rows)} entries saved by the earlier version are unchanged", True,
              bool(old_rows) and rows[:len(old_rows)] == old_rows)


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Every permission in the audit log can be read: live test, {MODE} mode\n")
    say("**Who:** an operator, an application and its agents, an outside service, and an auditor who reads the database.  ")
    say("**What:** permissions whose names hold words such as \"secret\" or \"password\" are granted and refused, then read back from the audit log.  ")
    say("**Why:** if a permission's name can cut a log entry short, an agent can hide what it was given from the people who check it.  ")
    say(f"**How to run:** `uv run --no-project tests/audit-permission-list/live.py {MODE}`  ")
    say("**Expected:** every list shows every permission, real secrets in other places stay hidden, the chain stays unbroken. Every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start(**({"binary": OLD} if OLD else {}))
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("AUDITPERMS_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
