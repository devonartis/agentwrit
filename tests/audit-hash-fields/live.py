"""Live test: every audit entry has one meaning, and entries of earlier versions are sealed.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built; full git history):
    uv run --no-project tests/audit-hash-fields/live.py container|binary

Builds two earlier versions from git, runs them and this version one after the other on
one database (project row78hash, port 18278), writes evidence/<mode>.md and stops what it
started. The stopped container is left in place. No token, key or secret is written.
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
PORT = 18278
BROKER = f"http://127.0.0.1:{PORT}"
WORK = Path(tempfile.mkdtemp(prefix="hashfields-"))
RUN = secrets.token_hex(3)
SECRET = secrets.token_urlsafe(32)
PROJECT = "row78hash"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
# The first release, and what main held when this change was started.
EARLIER = {"v1.0.0": "v1.0.0", "last release": "739eae6"}
THIS = "this version"
OUT, RESULTS, PROC = [], [], None
RUNNING = None  # the version last started


# ---- evidence -------------------------------------------------------------

def say(line=""):
    OUT.append(line)
    print(line, flush=True)


def check(label, want, got):
    ok = want == got
    RESULTS.append(ok)
    say(f"| {label} | {want} | {got} | {'PASS' if ok else 'FAIL'} |")


def table(title, who, why):
    say(f"\n## {title}\n\n**Who:** {who}  \n**Why it matters:** {why}\n\n| Step | Expected | Got | Verdict |\n|---|---|---|---|")


# ---- the broker, in three versions ----------------------------------------

def image(version):
    return f"{PROJECT}-old:{EARLIER[version]}"


def fetch_earlier():
    """The source of each earlier version, from git. Binary mode compiles it here."""
    for version, ref in EARLIER.items():
        src = WORK / ref
        src.mkdir()
        tar = subprocess.run(["git", "archive", ref], check=True, capture_output=True).stdout
        subprocess.run(["tar", "-x", "-C", str(src)], input=tar, check=True)
        if MODE == "container":
            (src / "name.yml").write_text(f"services:\n  broker:\n    image: {image(version)}\n")
        else:
            subprocess.run(["go", "build", "-o", str(src / "broker"), "./cmd/broker"], cwd=src, check=True)


def compose(version, *args):
    files = []
    if version in EARLIER:
        src = WORK / EARLIER[version]
        files = ["--project-directory", str(src), "-f", str(src / "docker-compose.yml"), "-f", str(src / "name.yml")]
    return subprocess.run(["docker", "compose", "-p", PROJECT, *files, *args], env=ENV, check=True,
                          capture_output=True, text=True).stdout


def new_database():
    if MODE == "container":
        compose(THIS, "down", "-v")
    else:
        for f in WORK.glob("data.db*"):
            f.unlink()


def start(version):
    """Start a version on the current database. The same version again is a plain restart."""
    global PROC, RUNNING
    if MODE == "container":
        if version == RUNNING:
            compose(version, "start", "broker")
        else:
            compose(version, "up", "-d", "--build", "--force-recreate", "broker")
    else:
        binary = str(WORK / EARLIER[version] / "broker") if version in EARLIER else "./bin/broker"
        env = {**ENV, "AA_PORT": str(PORT), "AA_DB_PATH": str(WORK / "data.db"), "AA_SIGNING_KEY_PATH": str(WORK / "signing.key")}
        PROC = subprocess.Popen([binary], env=env, stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
    RUNNING = version
    for _ in range(60):
        try:
            if call("/v1/health", method="GET")[0] == 200:
                return True
        except OSError:
            pass
        time.sleep(0.5)
    raise SystemExit(f"{version} did not start")


def stop():
    if MODE == "container":
        compose(RUNNING or THIS, "stop", "broker")
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


def switch(version):
    stop()
    return start(version)


def call(path, body=None, headers=None, method="POST"):
    req = urllib.request.Request(BROKER + path, method=method, data=None if body is None else json.dumps(body).encode(),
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


# ---- the database file ----------------------------------------------------

QUERY = "SELECT * FROM audit_events ORDER BY length(id), id"


def in_container(sql, *flags):
    cid = compose(RUNNING, "ps", "-q", "broker").strip()
    return subprocess.run(["docker", "exec", cid, "sqlite3", *flags, "/data/data.db", sql], check=True,
                          capture_output=True).stdout.decode("utf-8", "surrogateescape")


def saved_log():
    """The rows as they are in the file, byte for byte, not as the broker tells them."""
    if MODE == "container":
        return json.loads(in_container(QUERY, "-json") or "[]")
    db = sqlite3.connect(f"file:{WORK / 'data.db'}?mode=ro", uri=True)
    db.row_factory = sqlite3.Row
    db.text_factory = lambda b: b.decode("utf-8", "surrogateescape")
    rows = [dict(r) for r in db.execute(QUERY)]
    db.close()
    return rows


def numbers():
    return [int(r["id"][4:]) for r in saved_log()]


def change_file(entry_id, fields):
    quoted = ", ".join("{} = '{}'".format(k, v.replace("'", "''")) for k, v in fields.items())
    run_sql(f"UPDATE audit_events SET {quoted} WHERE id = '{entry_id}'")


def run_sql(sql):
    if MODE == "container":
        in_container(sql)
    else:
        db = sqlite3.connect(WORK / "data.db")
        db.execute(sql)
        db.commit()
        db.close()


# ---- the auditor: shares no code with the broker --------------------------

OLD_ORDER = ("prev_hash", "id", "timestamp", "event_type", "agent_id", "task_id", "orch_id", "detail", "resource",
             "outcome", "deleg_depth", "deleg_chain_hash", "bytes_transferred")


def fingerprint(e):
    text = "agentwrit-audit-v2\n"
    for name in sorted(e):
        value = str(e[name] or "")
        if name != "hash" and value:
            text += f"{name}:{len(value.encode())}:{value}\n"
    return hashlib.sha256(text.encode()).hexdigest()


def old_fingerprint(e):
    numbers = ("deleg_depth", "bytes_transferred")
    return hashlib.sha256("|".join(str(e.get(k, 0 if k in numbers else "")) for k in OLD_ORDER).encode()).hexdigest()


def audit(entries):
    """Follows docs/concepts.md, Component 5, on what the API returned."""
    found = {"new": 0, "old": 0, "unreadable": 0, "seals": 0, "gaps": 0, "problems": []}
    before, prev = hashlib.sha256(), "0" * 64
    for e in entries:
        fresh = fingerprint(e)
        if fresh == e["hash"]:
            kind = "new"
        elif old_fingerprint(e) == e["hash"]:
            kind = "old"
        elif "\ufffd" in e["detail"]:
            kind = "unreadable"  # v1.0.0 saved bytes that are not text; the API cannot show them, the seal covers them
        else:
            kind = "problems"
        if kind == "problems":
            found["problems"].append(f"{e['id']} was changed")
        else:
            found[kind] += 1
        if e["prev_hash"] != prev and kind in ("old", "unreadable"):
            found["gaps"] += 1  # not proof by itself: early versions left entries out. The seal covers it
        elif e["prev_hash"] != prev:
            found["problems"].append(f"{e['id']} does not follow the entry before it")
        if e["event_type"] == "audit_log_sealed":
            found["seals"] += 1
            if not e["detail"].endswith(" sha256=" + before.hexdigest()):
                found["problems"].append(f"seal {found['seals']} does not fit")
        before.update(f"{fresh} {e['hash']}\n".encode())
        prev = e["hash"]
    return found


def read_differently(e):
    """The same letters, divided over the fields in another way."""
    first, rest = e["detail"].split("|", 1)
    return {"agent_id": e.get("agent_id", "") + "|" + e.get("task_id", ""), "task_id": e.get("orch_id", ""),
            "orch_id": first, "detail": rest}


# ---- the people -----------------------------------------------------------

def awrit(*args):
    return json.loads(subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True))


def events():
    """Every entry as the operator reads it. Each sign-in adds one, so stop at the first total."""
    found, total = [], None
    while total is None or len(found) < total:
        page = awrit("audit", "events", "--limit", "1000", "--offset", str(len(found)))
        total = total or page["total"]
        found += page["events"]
    return found[:total]


def knock(n):
    """n refused requests, one entry each."""
    for _ in range(n):
        call("/v1/admin/apps/plain", method="GET", headers={"Authorization": "Bearer nobody"})


def refused_requests():
    """Strangers knocking, with odd text in the address."""
    for path in ("plain", "a%7Cb%7Cc", "%E6%97%A5%E6%9C%AC", "tab%09x%07", "bad%FFbyte"):
        call(f"/v1/admin/apps/{path}", method="GET", headers={"Authorization": "Bearer nobody"})
    call("/v1/admin/auth", {"secret": "wrong"})


def agents_work(name):
    """An app, two agents and a delegation: entries with every kind of field. Returns what the broker answered."""
    app = awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*")
    s1, auth = call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})
    people, answers = [], [s1]
    for _ in range(2):
        _, lt = call("/v1/app/launch-tokens", {"agent_name": "a | b", "allowed_scope": ["read:data:*"], "max_ttl": 300,
                     "orch_id": "ops", "task_id": name},
                     {"Authorization": f"Bearer {auth.get('access_token', '')}"})
        key = WORK / f"{secrets.token_hex(4)}.key"
        _, ch = call("/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(key), ch["nonce"]]))
        status, reg = call("/v1/register", {"launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"], **sig,
                                            "requested_scope": ["read:data:x"]})
        answers.append(status)
        people.append((key, reg))
    (key, giver), (_, receiver) = people
    token_file = WORK / f"{secrets.token_hex(4)}.token"
    token_file.write_text(giver.get("access_token", ""))
    token_file.chmod(0o600)
    proof = subprocess.check_output(["./bin/edsign", "-key", str(key), "-proof", "POST", BROKER + "/v1/delegate",
                                     str(token_file)], text=True).strip()
    token_file.unlink()
    answers.append(call("/v1/delegate", {"delegate_to": receiver.get("agent_id", ""), "scope": ["read:data:x"], "ttl": 60},
                        {"Authorization": f"DPoP {giver.get('access_token', '')}", "DPoP": proof})[0])
    return answers


# ---- the stories ----------------------------------------------------------

def stories():
    new_database()
    table("H1 [PRECONDITION]: a new database", "Operator, an app and its agents, an auditor",
          "Nothing below means anything unless the broker works and the auditor's program is right.")
    check("the broker starts", True, start(THIS))
    check("nothing is written at the first start", 0, len(saved_log()))
    check("the app signs in, two agents sign up, one hands access to the other", [200] * 4, agents_work("first"))
    refused_requests()
    found = audit(events())
    check("auditor: problems", [], found["problems"])
    check("auditor: every entry fits the new rule, and there is no seal", [True, 0, 0],
          [found["new"] > 10, found["old"] + found["unreadable"], found["seals"]])

    stop()
    new_database()
    table("H2 [ACCEPTANCE]: upgrade of a log that two earlier versions wrote", "Operator, an auditor reading the database file",
          "The older record is evidence. An upgrade that rewrote it, or left it open to later changes, would make it worthless.")
    check("v1.0.0 starts", True, start("v1.0.0"))
    refused_requests()
    first = len(saved_log())
    check("the last release starts on that log", True, switch("last release"))
    refused_requests()
    check("its app and agents work", [200] * 4, agents_work("before"))
    older = saved_log()
    check("both versions wrote entries", True, 0 < first < len(older))
    check("this version starts on that log", True, switch(THIS))
    rows = saved_log()
    check(f"the {len(older)} older entries in the file are exactly as they were", True, rows[:len(older)] == older)
    check("entries added by the start", ["audit_log_sealed"], [r["event_type"] for r in rows[len(older):]])
    check("the seal counts the older entries, and none missing", f"old_entries={len(older)} old_gaps=0",
          rows[-1]["detail"].split(" sha256=")[0])
    check("this version starts again", True, switch(THIS))
    check("entries added by the second start", 0, len(saved_log()) - len(rows))
    found = audit(events())
    check("auditor: problems", [], found["problems"])
    check("auditor: older entries, of which one holds a byte that is not text", [len(older), 1],
          [found["old"] + found["unreadable"], found["unreadable"]])
    say(f"\nThe seal as it was saved:\n\n```\n{rows[-1]['id']} {rows[-1]['event_type']} [{rows[-1]['outcome']}] {rows[-1]['detail']}\n```")

    table("H3 [ACCEPTANCE]: work after the upgrade", "An app and its agents, strangers, an auditor",
          "If one entry can be read in two ways, nobody can say for certain what happened.")
    check("the app and its agents work", [200] * 4, agents_work("after"))
    refused_requests()
    log = events()
    found = audit(log)
    check("auditor: problems", [], found["problems"])
    check("auditor: new entries, more than 10", True, found["new"] > 10)
    newer = [e for e in log[len(older) + 1:] if "|" in e["detail"]]
    check("new entries with the separator in their text", True, len(newer) > 3)
    check("of those, how many could be read in another way", 0,
          sum(e["hash"] in (fingerprint(e | read_differently(e)), old_fingerprint(e | read_differently(e))) for e in newer))

    table("H4 [ACCEPTANCE]: back to the last release and forward again", "Operator, an auditor",
          "When an upgrade goes wrong people go back. That must not cost them the record, or raise a false alarm.")
    check("the last release starts on the log", True, switch("last release"))
    refused_requests()
    check("its app and agents work", [200] * 4, agents_work("back"))
    check("this version starts again", True, switch(THIS))
    check("seals in the file", 2, sum(r["event_type"] == "audit_log_sealed" for r in saved_log()))
    check("this version starts once more", True, switch(THIS))
    found = audit(events())
    check("auditor: problems", [], found["problems"])
    check("auditor: seals", 2, found["seals"])

    table("H5 [ACCEPTANCE]: an older entry is changed in the database file", "Somebody with access to the server, then an auditor",
          "Someone who wants to hide what an agent did would change the old entries, where the fingerprint alone does not show it.")
    victim = next(e for e in events()[:first] if "|" in e["detail"] and "\ufffd" not in e["detail"])
    if MODE == "binary":
        stop()
    change_file(victim["id"], read_differently(victim))
    if MODE == "container":
        stop()
    check("the broker starts", True, start(THIS))
    log = events()
    changed = next(e for e in log if e["id"] == victim["id"])
    check("the entry now reads differently", True, changed != victim)
    check("its own old fingerprint still fits", True, old_fingerprint(changed) == changed["hash"])
    found = audit(log)
    check("auditor: problems", ["seal 1 does not fit", "seal 2 does not fit"], found["problems"])
    check("the app and its agents still work", [200] * 4, agents_work("later"))
    check("a new seal was added, because the old entries had none that fits", 3,
          sum(r["event_type"] == "audit_log_sealed" for r in saved_log()))
    check("this version starts again", True, switch(THIS))
    found = audit(events())
    check("auditor: the new seal hides nothing, and no other is added", [["seal 1 does not fit", "seal 2 does not fit"], 3],
          [found["problems"], found["seals"]])

    stop()
    new_database()
    table("H6 [ACCEPTANCE]: back to v1.0.0 on a log with gaps", "Operator, an auditor",
          "v1.0.0 lost entries when a save failed, and numbers new ones by counting. That can put them in front of the seal, which then protects nothing.")
    check("v1.0.0 starts", True, start("v1.0.0"))
    knock(10)
    run_sql("CREATE TRIGGER outage BEFORE INSERT ON audit_events BEGIN SELECT RAISE(ABORT, 'outage'); END")
    knock(5)
    run_sql("DROP TRIGGER outage")
    knock(1)
    check("numbers in the file: five were lost in an outage", [*range(1, 11), 16], numbers())
    check("this version starts and seals", True, switch(THIS))
    check("v1.0.0 starts again", True, switch("v1.0.0"))
    knock(2)
    check("its two new entries, 13 and 14, stand in front of the seal, 17", [*range(1, 11), 13, 14, 16, 17], numbers())
    check("this version starts", True, switch(THIS))
    check("entries added by the start: the broker's own check reports the seal, then a new seal", ["audit_log_check_failed", "audit_log_sealed"],
          [r["event_type"] for r in saved_log()[14:]])
    check("this version starts once more", True, switch(THIS))
    check("entries added by that start: the report, and no seal", ["audit_log_check_failed"], [r["event_type"] for r in saved_log()[16:]])
    found = audit(events())
    check("auditor: the first seal does not fit, the second one does", [["seal 1 does not fit"], 2], [found["problems"], found["seals"]])


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# One meaning for every audit entry, and a seal over the older ones: live test, {MODE} mode\n")
    say("**Who:** an operator who upgrades, an application and its agents, and an auditor with a program of their own.  ")
    say("**What:** two earlier versions write a log, the operator upgrades, goes back and upgrades again. The auditor recomputes every entry's fingerprint from what the broker returns. Then an older entry is changed in the database file. At the end the operator goes back to v1.0.0 on a log with gaps.  ")
    say("**Why:** the log is what people rely on after an incident. If an entry could be made to read differently without anyone noticing, the wrong person could be blamed, or nobody.  ")
    say(f"**How to run:** `uv run --no-project tests/audit-hash-fields/live.py {MODE}`  ")
    say("**Expected:** the upgrade leaves the older entries as they are and adds one seal. The auditor finds no problem until the file is changed, and then finds it. A seal that no longer fits is replaced by a new one and stays visible. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes. A fingerprint is the entry's `hash`.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}. Earlier versions: " + ", ".join(
        k if k == v else f"{k} ({v})" for k, v in EARLIER.items()) + ".")
    try:
        fetch_earlier()
        stories()
    finally:
        stop()
        if MODE == "container":  # the earlier versions' images; the container now runs this version
            subprocess.run(["docker", "image", "rm", *map(image, EARLIER)], capture_output=True)
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("HASHFIELDS_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
