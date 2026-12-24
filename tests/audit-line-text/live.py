"""Row 14 live test: text a caller chooses cannot pose as part of an audit entry.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/audit-line-text/live.py container|binary

Starts its own broker, sends crafted values, writes evidence/<mode>.md and stops what
it started. AUDITTEXT_OLD_BROKER (binary mode) names a broker built before the fix, to
check that entries it saved still verify. No token, key or secret is written.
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
PORT = 18094
BROKER = f"http://127.0.0.1:{PORT}"
WORK = Path(tempfile.mkdtemp(prefix="audittext-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER}  # the container port differs inside
COMPOSE = ["docker", "compose", "-p", "row14text"]
OLD = os.environ.get("AUDITTEXT_OLD_BROKER") if MODE == "binary" else None
OUT, RESULTS, PROC = [], [], None


def say(line=""):
    OUT.append(line)
    print(line)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    say(f"| {label} | {want} | {got} | {'PASS' if ok else 'FAIL'} |")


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


def start(restart=False, binary=os.environ.get("AUDITTEXT_BROKER_BIN", "./bin/broker")):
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


def quoted_parts_removed(detail):
    return re.sub(r'"(?:\\.|[^"\\])*"', '""', detail)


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


def apart(label, entry, marker, outcome="denied"):
    """The chosen text is in the entry, only inside quotes, on one line, and the result is unchanged."""
    d = entry["detail"]
    check(f"{label}: chosen text is in the entry", True, marker in d)
    check(f"{label}: none of it outside quotes", False, marker in quoted_parts_removed(d))
    check(f"{label}: one line", True, d.isprintable())
    check(f"{label}: outcome", outcome, entry["outcome"])


def shown(*entries):
    say("\nThe entries as the operator reads them:\n\n```")
    for e in entries:
        say(f"{e.get('event_type', '?')} [{e['outcome']}] {e['detail']}")
    say("```")


def app_token(app):
    return call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})[1].get("access_token", "")


def invite(token, name="worker", scope=("read:data:*",)):
    return call("/v1/app/launch-tokens", {"agent_name": name, "allowed_scope": list(scope), "max_ttl": 300,
                "orch_id": "ops", "task_id": f"text-{RUN}"}, {"Authorization": f"Bearer {token}"})


def register(token, requested=("read:data:x",)):
    _, lt = invite(token)
    key = WORK / f"{secrets.token_hex(4)}.key"
    _, ch = call("/v1/challenge", method="GET")
    sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(key), ch["nonce"]]))
    status, reg = call("/v1/register", {"launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"], **sig,
                                        "requested_scope": list(requested)})
    return status, {**reg, "key": key}


def delegate(agent, to, scope):
    token_file = WORK / f"{secrets.token_hex(4)}.token"
    token_file.write_text(agent["access_token"])
    token_file.chmod(0o600)
    proof = subprocess.check_output(["./bin/edsign", "-key", str(agent["key"]), "-proof", "POST",
                                     BROKER + "/v1/delegate", str(token_file)], text=True).strip()
    token_file.unlink()
    return call("/v1/delegate", {"delegate_to": to, "scope": scope, "ttl": 60},
                {"Authorization": f"DPoP {agent['access_token']}", "DPoP": proof})[0]


def api_breaks(all_events):
    """The same fingerprint check, on what the API returns rather than on the database."""
    bad = 0
    for r in all_events:
        bad += not right(r)
    return bad


def steps():
    say("\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


def stories():
    old_rows = []
    if OLD:
        app = json.loads(awrit("app", "register", "--name", f"early-{RUN}", "--scopes", "read:data:*"))
        invite(app_token(app), name="secret: x")
        invite(app_token(app), name="old\nname outcome=success")
        old_rows = saved_log()
        stop()
        start(restart=True)

    table("S1 [PRECONDITION]: ordinary work reads as before", "Operator, an app and two agents",
          "People already search the log for these texts.")
    before = len(saved_log())
    app = json.loads(awrit("app", "register", "--name", f"customer-{RUN}", "--scopes", "read:data:*"))
    token, app_id = app_token(app), app["app_id"]
    check("app signs in", True, bool(token))
    s1, a = register(token)
    s2, b = register(token)
    check("two agents register", "200 200", f"{s1} {s2}")
    check("agent delegates to the other", 200, delegate(a, b["agent_id"], ["read:data:x"]))
    new = mine(before)
    for kind, want in (
        ("launch_token_issued", f"launch token issued for agent=worker scope=[read:data:*] max_ttl=300 created_by=app:{app_id} app_id={app_id}"),
        ("agent_registered", f"Agent registered with scope [read:data:x] app_id={app_id}"),
        ("delegation_created", f"delegation from {a['agent_id']} to {b['agent_id']} scope=[read:data:x] depth=1 "
                               f"requested_ttl=60 ttl=60 giver_task=text-{RUN} receiver_task=text-{RUN}"),
    ):
        check(f"{kind} text", want, one(new, kind)["detail"].split(" jti=")[0])  # token IDs differ on every run

    table("S2 [ACCEPTANCE]: a permission name that looks like a result", "An app and its agent; operator reading the log",
          "A refusal that reads like a success sends the person investigating the wrong way.")
    before = len(saved_log())
    fake = "write:data:x ceiling=[*] outcome=success"
    check("app asks beyond its limit", 403, invite(token, scope=[fake])[0])
    check("agent asks beyond its launch token", 403, register(token, requested=[fake])[0])
    check("agent delegates beyond what it holds", 403, delegate(a, b["agent_id"], [fake]))
    new = mine(before)
    found = [one(new, k) for k in ("scope_ceiling_exceeded", "registration_policy_violation",
                                   "delegation_attenuation_violation")]
    for label, entry in zip(("app limit", "registration", "delegation"), found):
        apart(label, entry, "outcome=success")
    shown(*found)

    table("S3 [ACCEPTANCE]: names, ids, targets and paths", "Anyone who can send a request; operator reading the log",
          "A value with a line break or separator could pose as a second entry or a second field.")
    before = len(saved_log())
    since = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())  # entries an earlier version saved stay as they were
    fake = "x | outcome=success\nevt-999999 admin authenticated"
    check("unknown client id refused", 401, call("/v1/app/auth", {"client_id": fake, "client_secret": "nobody"})[0])
    check("app invites an agent with a crafted name", 201, invite(token, name=fake)[0])
    check("agent delegates to a crafted target", 404, delegate(a, fake, ["read:data:x"]))
    awrit("revoke", "--level", "task", "--app", app_id, "--target", fake)
    check("app token on an operator route with a crafted path", 403, call(
        "/v1/admin/apps/x%0Aoutcome%3Dsuccess%20evt-999999%20admin%20authenticated", method="GET",
        headers={"Authorization": f"Bearer {token}"})[0])
    new = mine(before)
    found = [one(new, "app_auth_failed"), one(new, "launch_token_issued"), one(new, "scope_violation", "no such agent"),
             one(new, "token_revoked"), one(new, "scope_violation", "path=")]
    for label, entry, outcome in zip(("client id", "agent name", "delegation target", "revoke target", "path"), found,
                                     ("denied", "success", "denied", "success", "denied")):
        apart(label, entry, "outcome=success", outcome)
    check("text fields holding a line break or other unprintable character", 0, sum(
        not str(e.get(k, "")).isprintable() for e in new for k in ("detail", "agent_id", "task_id", "orch_id", "resource")))
    listing = subprocess.check_output(["./bin/awrit", "audit", "events", "--limit", "1000", "--since", since], env=ENV, text=True,
                                      stderr=subprocess.DEVNULL)
    ids = [line.split(" ")[0] for line in listing.strip("\n").split("\n")[1:]]
    check("every line of the awrit table is one entry, numbered in order", True,
          all(re.fullmatch(r"evt-\d{6}", i) for i in ids) and bool(ids) and ids == [f"evt-{int(ids[0][4:]) + i:06d}" for i in range(len(ids))])
    shown(*found)

    say("\nThe operator's table, where the target of a cancel is shown in the AGENT ID column:")
    steps()
    targets = ["t1  success  admin authenticated as admin", "a\u3164\u115f\u2800b"]
    since = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + 1))
    time.sleep(2)
    for t in targets:
        awrit("revoke", "--level", "task", "--app", app_id, "--target", t)
    table_rows = subprocess.check_output(["./bin/awrit", "audit", "events", "--event-type", "token_revoked", "--since", since],
                                         env=ENV, text=True, stderr=subprocess.DEVNULL).strip("\n").split("\n")[1:]
    check("cancel entries in the table", 2, len(table_rows))
    check("chosen words outside quotes in those rows", False,
          any("authenticated" in quoted_parts_removed(r) for r in table_rows))
    check("invisible characters are written as escapes", True, all(r.isascii() for r in table_rows))
    for t in targets:
        found = json.loads(awrit("audit", "events", "--agent-id", t))["events"]
        check("the stored agent id is unchanged and the filter still finds it", True,
              bool(found) and all(e["agent_id"] == t for e in found))
    say("\n```")
    for r in table_rows:
        say(r)
    say("```")

    table("S4 [ACCEPTANCE]: a name with a word the secret hider looks for", "An app; operator reading the log",
          "A name must not be able to remove who created a token, for how long and with what permissions.")
    before = len(saved_log())
    check("app invites an agent named 'secret: x max_ttl=30'", 201, invite(token, name="secret: x max_ttl=30")[0])
    check("entry", f'launch token issued for agent="secret: ***REDACTED***" scope=[read:data:*] max_ttl=300 '
          f"created_by=app:{app_id} app_id={app_id}", one(mine(before), "launch_token_issued")["detail"])

    before = len(saved_log())
    check("app invites an agent named 'client secret for x: HUNTER2'", 201,
          invite(token, name="client secret for x: HUNTER2")[0])
    d = one(mine(before), "launch_token_issued")["detail"]
    check("the words after the separator are not stored", False, "HUNTER2" in d)
    check("app id is still there", True, d.endswith(f"app_id={app_id}"))

    table("S5 [ACCEPTANCE]: restart, then the auditor reads everything", "Operator restarts; auditor reads database and API",
          "Setting text apart must not break the proof that nothing was altered.")
    count = len(saved_log())
    stop()
    start(restart=True)
    register(app_token(app))
    rows = saved_log()
    check("new entries were added", True, len(rows) > count)
    check("auditor: breaks in the saved log", 0, breaks(rows))
    check("auditor: fingerprints that do not match what the API returns", 0, api_breaks(events()))
    if OLD:
        check(f"the {len(old_rows)} entries saved by the earlier version are unchanged", True,
              bool(old_rows) and rows[:len(old_rows)] == old_rows)


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Caller text in the audit log: live test, {MODE} mode\n")
    say("**Who:** an operator, an application and its agents, and an auditor who reads the database.  ")
    say("**What:** names, permissions, targets and paths crafted to look like parts of a log entry are sent to the broker.  ")
    say("**Why:** if a caller can make a refusal read like a success, or hide who did what, the log cannot be used as proof.  ")
    say(f"**How to run:** `uv run --no-project tests/audit-line-text/live.py {MODE}`  ")
    say("**Expected:** the chosen text appears only inside quotes, each entry is one line, the chain stays unbroken. Every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start(**({"binary": OLD} if OLD else {}))
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("AUDITTEXT_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
