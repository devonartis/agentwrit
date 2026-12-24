"""Live test: the broker checks its saved audit log at every start and reports what is wrong.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built; full git history):
    uv run --no-project tests/audit-check-at-start/live.py container|binary

Builds v1.0.0 from git, lets it and this version write one log, then changes the database
file in different ways while the broker is stopped (project row20start, port 18220). Writes
evidence/<mode>.md and stops what it started. The stopped container is left in place. No
token, key or secret is written.
"""
import hashlib
import json
import os
import re
import secrets
import shutil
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
PORT = 18220
BROKER = f"http://127.0.0.1:{PORT}"
WORK = Path(tempfile.mkdtemp(prefix="checkstart-"))
RUN = secrets.token_hex(3)
SECRET = secrets.token_urlsafe(32)
PROJECT = "row20start"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
FIRST, THIS = "v1.0.0", "this version"
OLD_IMAGE = f"{PROJECT}-old:v1.0.0"
OUT, RESULTS, PROC = [], [], None
RUNNING = None  # the version last started
MARK = 0  # lines in the broker log before that start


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


# ---- the broker, in two versions ------------------------------------------

def fetch_first():
    """The source of v1.0.0, from git. Binary mode compiles it here."""
    src = WORK / FIRST
    src.mkdir()
    tar = subprocess.run(["git", "archive", FIRST], check=True, capture_output=True).stdout
    subprocess.run(["tar", "-x", "-C", str(src)], input=tar, check=True)
    if MODE == "container":
        (src / "name.yml").write_text(f"services:\n  broker:\n    image: {OLD_IMAGE}\n")
    else:
        subprocess.run(["go", "build", "-o", str(src / "broker"), "./cmd/broker"], cwd=src, check=True)


def compose(version, *args):
    files = []
    if version == FIRST:
        src = WORK / FIRST
        files = ["--project-directory", str(src), "-f", str(src / "docker-compose.yml"), "-f", str(src / "name.yml")]
    p = subprocess.run(["docker", "compose", "-p", PROJECT, *files, *args], env=ENV, capture_output=True, text=True)
    if p.returncode:
        raise SystemExit(f"docker compose {args[0]} failed: {p.stderr[-400:]}")
    return p.stdout


def start(version):
    """Start a version on the current database. The same version again is a plain restart."""
    global PROC, RUNNING, MARK
    replaced = MODE == "container" and version != RUNNING  # a new container has a new log
    MARK = 0 if replaced else len(log_text().splitlines())
    if MODE == "container":
        if replaced:
            compose(version, "up", "-d", "--build", "--force-recreate", "broker")
        else:
            compose(version, "start", "broker")
    else:
        binary = str(WORK / FIRST / "broker") if version == FIRST else "./bin/broker"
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


def log_text():
    if MODE == "container":  # compose prints both of the container's streams on one
        return subprocess.run(["docker", "compose", "-p", PROJECT, "logs", "--no-log-prefix", "broker"], env=ENV,
                              capture_output=True, text=True).stdout
    return (WORK / "broker.log").read_text() if (WORK / "broker.log").exists() else ""


def lines(*phrases):
    """Broker log lines since the last start that hold one of the phrases."""
    return [ln for ln in log_text().splitlines()[MARK:] if any(p in ln for p in phrases)]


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

ORDER = " ORDER BY length(id), id"


def sql(statement):
    """Run by a one-time container on the broker's volume, or by Python on the file."""
    if MODE == "container":
        out = compose(THIS, "run", "--rm", "--no-deps", "-T", "--entrypoint", "sqlite3", "broker", "-json", "/data/data.db", statement)
        return json.loads(out) if out.strip() else []
    db = sqlite3.connect(WORK / "data.db", isolation_level=None)
    db.row_factory = sqlite3.Row
    rows = [dict(r) for r in db.execute(statement)]
    db.close()
    return rows


def rows():
    return sql("SELECT * FROM audit_events" + ORDER)


def keep(name):
    if MODE == "container":
        compose(THIS, "cp", "broker:/data/data.db", str(WORK / name))
    else:
        shutil.copy(WORK / "data.db", WORK / name)


def put_back(name):
    if MODE == "container":
        compose(THIS, "cp", str(WORK / name), "broker:/data/data.db")
    else:
        shutil.copy(WORK / name, WORK / "data.db")


def outage(n):
    """Saving fails while the broker works, for n entries. v1.0.0 loses them."""
    sql("CREATE TRIGGER outage BEFORE INSERT ON audit_events BEGIN SELECT RAISE(ABORT, 'outage'); END")
    knock(n)
    sql("DROP TRIGGER outage")


def numbers():
    return [int(r["id"][4:]) for r in rows()]


def update(entry_id, **fields):
    quoted = ", ".join("{} = '{}'".format(k, str(v).replace("'", "''")) for k, v in fields.items())
    return f"UPDATE audit_events SET {quoted} WHERE id = '{entry_id}'"


# ---- fingerprints, computed without the broker's code ---------------------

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
    counts = ("deleg_depth", "bytes_transferred")
    return hashlib.sha256("|".join(str(e[k] or (0 if k in counts else "")) for k in OLD_ORDER).encode()).hexdigest()


def seal_fits(log):
    """The check docs/troubleshooting.md describes: the first seal, without the late entries under the old rule."""
    at = next(i for i, r in enumerate(log) if r["event_type"] == "audit_log_sealed")
    late = [r["id"] for r in sql(WRITTEN_LATER)]
    text = "".join(f"{fingerprint(r)} {r['hash']}\n" for r in log[:at]
                   if not (r["id"] in late and old_fingerprint(r) == r["hash"]))
    return log[at]["detail"].endswith(" sha256=" + hashlib.sha256(text.encode()).hexdigest())


# ---- the people -----------------------------------------------------------

def awrit(*args):
    return json.loads(subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True))


def health():
    """What a monitoring program sees, without signing in."""
    status, h = call("/v1/health", method="GET")
    with urllib.request.urlopen(BROKER + "/v1/metrics", timeout=10) as r:
        metric = re.search(r"^agentwrit_audit_integrity_problems (\d+)$", r.read().decode(), re.M)
    return status, h["status"], h.get("audit_integrity_problems"), int(metric[1]) if metric else None


def knock(n):
    """n refused requests, one entry each."""
    for _ in range(n):
        call("/v1/admin/apps/plain", method="GET", headers={"Authorization": "Bearer nobody"})


def agents_work(app):
    """The app signs in, two agents sign up, one hands access to the other. Returns what the broker answered."""
    s1, auth = call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})
    people, answers = [], [s1]
    for _ in range(2):
        _, lt = call("/v1/app/launch-tokens", {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300,
                     "orch_id": "ops", "task_id": "report"}, {"Authorization": f"Bearer {auth.get('access_token', '')}"})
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


def last_named(lines):
    """The number of entries, last id and last hash of the newest such log line."""
    return re.search(r"entries=(\d+), last_id=(\S+), last_hash=(\w+)", lines[-1]).groups()


# ---- the stories ----------------------------------------------------------

WORKS = [200] * 4
FAILED = "does not check out"
OPERATOR = "Somebody with access to the server; then the operator, a monitoring program, an app and its agents"
SHOWN = []


def changes(log):
    """Every way the file is changed, each on its own: a name and the SQL statement."""
    new = [r for r in log if fingerprint(r) == r["hash"]]
    old = [r for r in log if fingerprint(r) != r["hash"]]
    seal = next(r for r in log if r["event_type"] == "audit_log_sealed")
    victim = next(r for r in new if r["event_type"] == "agent_registered")
    handed_on = next(r for r in new if r["deleg_depth"])
    recomputed = victim | {"agent_id": "somebody else"}
    return [
        ("a new entry names another agent", update(victim["id"], agent_id="somebody else")),
        ("a new entry is removed", f"DELETE FROM audit_events WHERE id = '{victim['id']}'"),
        ("a new entry is changed and given a fingerprint of the old kind",
         update(victim["id"], agent_id="somebody else", hash=old_fingerprint(recomputed))),
        ("an old entry is removed", f"DELETE FROM audit_events WHERE id = '{old[2]['id']}'"),
        ("the seal is removed", f"DELETE FROM audit_events WHERE id = '{seal['id']}'"),
        ("a time is replaced by a word", update(victim["id"], timestamp="yesterday")),
        ("a number is replaced by a word", update(handed_on["id"], deleg_depth="two")),
        ("the last entry gets another name", update(log[-1]["id"], id="the last entry")),
    ]


def changed_file(app, name, statement):
    table(f"K4 [ACCEPTANCE]: {name}", OPERATOR, "If the broker shows a changed record as true, the wrong person can be blamed, or nobody.")
    put_back("good.db")
    sql(statement)
    check("the broker starts", True, start(THIS))
    http, status, problems, metric = health()
    check("monitoring: health answers 200, says degraded, 1 or more problems", [200, "degraded", True], [http, status, problems > 0])
    check("monitoring: the metric agrees", problems, metric)
    found = lines(FAILED)
    check("lines about it in the broker log", 1, len(found))
    SHOWN.append(f"{name}: {found[0]}")
    check("the app and its agents work", WORKS, agents_work(app))
    reports = awrit("audit", "events", "--event-type", "audit_log_check_failed")["events"]
    check("operator, with awrit: entries about it", 1, len(reports))
    check("the entry and the log line say the same", True,
          reports[0]["detail"].split(" first=")[0].replace(" ", ", ") in found[0])
    check("entries waiting to be saved", 0, call("/v1/health", method="GET")[1]["audit_unsaved_events"])
    stop()
    before = rows()
    check("the broker starts again", True, start(THIS))
    check("monitoring: still degraded, same number of problems", ["degraded", problems], [*health()[1:3]])
    stop()
    check("entries added by the second start", ["audit_log_check_failed"], [r["event_type"] for r in rows() if r not in before])


def renumbered(app, name, statement, says):
    table(f"K7 [ACCEPTANCE]: {name}", OPERATOR,
          "If new entries get numbers that are taken, the broker can save none of them, and they are gone when it stops.")
    put_back("good.db")
    signed_up = sum(r["event_type"] == "agent_registered" for r in rows())
    sql(statement)
    for n in ("first", "second", "third"):
        start(THIS)
        check(f"{n} start: health", says, health()[1])
        check(f"{n} start: the app and its agents work", WORKS, agents_work(app))
        check(f"{n} start: entries waiting to be saved", 0, call("/v1/health", method="GET")[1]["audit_unsaved_events"])
        stop()
    log = rows()
    check("sign-ups in the file after three starts", signed_up + 6, sum(r["event_type"] == "agent_registered" for r in log))
    check("numbers used twice", 0, len(log) - len({r["id"] for r in log}))


# The statement docs/troubleshooting.md gives for the one harmless cause.
WRITTEN_LATER = """SELECT e.id, e.timestamp, s.id AS seal FROM audit_events s JOIN audit_events e
  ON (length(e.id), e.id) < (length(s.id), s.id) AND julianday(e.timestamp) > julianday(s.timestamp)
  WHERE s.event_type = 'audit_log_sealed' ORDER BY length(e.id), e.id"""


def stories():
    if MODE == "container":
        compose(THIS, "down", "-v")
    table("K1 [PRECONDITION]: a new database", "Operator, an app and its agents, a monitoring program", "The starting point.")
    check("the broker starts", True, start(THIS))
    app = awrit("app", "register", "--name", f"customer-{RUN}", "--scopes", "read:data:*")
    check("the app signs in, two agents sign up, one hands access to the other", WORKS, agents_work(app))
    check("monitoring: health, problems, metric", (200, "ok", 0, 0), health())

    table("K2 [ACCEPTANCE]: a restart, nobody touched the log", "Operator, an auditor reading the broker log",
          "A false alarm teaches people to ignore the real one.")
    stop()
    at_stop = last_named(lines("stop | saved audit log"))
    log = rows()
    check("the log line at the stop names the last entry in the file", (str(len(log)), log[-1]["id"], log[-1]["hash"]), at_stop)
    check("the broker starts", True, start(THIS))
    check("the log line at the start names the same", at_stop, last_named(lines("start | saved audit log")))
    check("monitoring: health, problems, metric", (200, "ok", 0, 0), health())
    check("log lines about a problem or a gap", 0, len(lines(FAILED, "has gaps")))
    stop()
    check("entries added by the start", 0, len(rows()) - len(log))

    table("K3 [ACCEPTANCE]: upgrade of a log with gaps that v1.0.0 left", "Operator, a monitoring program",
          "v1.0.0 lost entries when a save failed. Nobody did anything wrong, so nobody should be alarmed, but it must be said.")
    sql("DELETE FROM audit_events")
    check("v1.0.0 starts on an empty log", True, start(FIRST))
    knock(6)
    outage(2)
    knock(3)
    stop()
    start(FIRST)
    knock(3)
    check("numbers in the file: 7 and 8 were lost, then 10 and 11 were given out twice", [*range(1, 7), 9, 10, 11, 12], numbers())
    stop()
    old = rows()
    check("this version starts", True, start(THIS))
    check("monitoring: health, problems, metric", (200, "ok", 0, 0), health())
    gaps = lines("has gaps")
    check("the broker log explains the gaps, once", [1, True], [len(gaps), "old_gaps=2" in gaps[0]])
    SHOWN.append(f"old gaps: {gaps[0]}")
    check("the app and its agents work", WORKS, agents_work(app))
    stop()
    log = rows()
    check("the old entries in the file are as they were", True, log[:len(old)] == old)
    keep("good.db")

    for name, statement in changes(log):
        changed_file(app, name, statement)

    last = log[-1]["id"]
    renumbered(app, "the last entry's id is stored as bytes, and still says the same",
               f"UPDATE audit_events SET id = CAST(id AS BLOB) WHERE id = '{last}'", "ok")
    renumbered(app, "the last entry gets a number far too high", update(last, id="evt-999999999999999999"), "degraded")

    table("K5 [ACCEPTANCE]: back to v1.0.0 on a log with gaps, then forward", "Operator following docs/troubleshooting.md",
          "Nobody touched this log, yet its seal no longer fits. The operator needs to know that this can happen, and what to do.")
    put_back("good.db")
    sql("DELETE FROM audit_events")
    start(FIRST)
    knock(10)
    outage(5)
    knock(1)
    stop()
    start(THIS)
    stop()
    start(FIRST)  # numbers entries by counting rows, so it goes on in front of the seal
    knock(1)
    check("numbers in the file: 16 follows the outage, 17 is the seal, 13 was written last", [*range(1, 11), 13, 16, 17], numbers())
    stop()
    check("this version starts", True, start(THIS))
    check("monitoring: health, problems", ("degraded", 1), health()[1:3])
    found = lines(FAILED)
    check("the log line names a seal and v1.0.0", [1, True, True], [len(found), "bad_seals=1" in found[0], "v1.0.0" in found[0]])
    SHOWN.append(f"back to v1.0.0: {found[0]}")
    stop()
    check("the statement in the docs finds the entry v1.0.0 wrote after the seal", ["evt-000013"], [r["id"] for r in sql(WRITTEN_LATER)])
    log = rows()
    check("without that entry the seal fits: no sealed entry was changed or removed", True, seal_fits(log))
    check("the same check when a sealed entry was changed", False, seal_fits([log[0] | {"agent_id": "somebody else"}, *log[1:]]))
    check("the same check when a sealed entry was removed", False, seal_fits(log[1:]))
    keep("evidence.db")
    sql("DELETE FROM audit_events")  # the last step in the docs: a new log, after keeping the file
    check("after starting a new log as the docs say, the broker starts", True, start(THIS))
    check("monitoring: health, problems, metric", (200, "ok", 0, 0), health())
    check("the app is still registered, and its agents work", WORKS, agents_work(app))

    table("K6 [ACCEPTANCE]: what the broker cannot find", "Somebody who knows how the log works; then an auditor who kept the last line of the broker log",
          "Nobody should believe the check sees everything. The line kept on another machine closes this gap.")
    stop()
    _, kept_id, kept_hash = last_named(lines("stop | saved audit log"))
    keep("good.db")
    log = rows()

    prev, statements = log[1]["hash"], []
    for i, r in enumerate(log[2:]):
        r = r | {"prev_hash": prev} | ({"agent_id": "somebody else"} if i == 0 else {})
        prev = fingerprint(r)
        statements.append(update(r["id"], agent_id=r["agent_id"], prev_hash=r["prev_hash"], hash=prev))
    sql("; ".join(statements)) if MODE == "container" else [sql(s) for s in statements]
    start(THIS)
    check("an entry changed and every later fingerprint computed again: health", "ok", health()[1])
    stop()
    now = {r["id"]: r["hash"] for r in rows()}
    check("auditor: the kept entry still has the kept fingerprint", False, now.get(kept_id) == kept_hash)

    put_back("good.db")
    sql(f"DELETE FROM audit_events WHERE id = '{kept_id}'")
    start(THIS)
    check("the last entry cut off: health", "ok", health()[1])
    stop()
    now = {r["id"]: r["hash"] for r in rows()}
    check("auditor: the kept entry still has the kept fingerprint", False, now.get(kept_id) == kept_hash)

    put_back("good.db")
    added = log[-1] | {"id": f"evt-{int(kept_id[4:]) + 1:06d}", "agent_id": "somebody else", "prev_hash": kept_hash}
    added["hash"] = fingerprint(added)
    values = ", ".join("NULL" if v is None else "'{}'".format(str(v).replace("'", "''")) for v in added.values())
    sql(f"INSERT INTO audit_events ({', '.join(added)}) VALUES ({values})")
    start(THIS)
    check("an entry added at the end: health", "ok", health()[1])
    check("auditor: the line at this start names the entry the line at the last stop named", False,
          last_named(lines("start | saved audit log"))[1:] == (kept_id, kept_hash))

    say("\n## What the broker log said\n\n```")
    for line in SHOWN:
        say(line)
    say("```")


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# The broker checks its audit log at every start: live test, {MODE} mode\n")
    say("**Who:** an operator, an application and its agents, a monitoring program, and an auditor who keeps the broker's log lines.  ")
    say("**What:** the broker writes a log and is stopped. Somebody changes the database file, in eight ways, one at a time. The broker is started again.  ")
    say("**Why:** the log is what people rely on after an incident. If the broker showed a changed log as true, the wrong person could be blamed, or nobody.  ")
    say(f"**How to run:** `uv run --no-project tests/audit-check-at-start/live.py {MODE}`  ")
    say("**Expected:** the broker always starts and agents keep working. After a change it says so every time: in health, in a metric, in its log and in a new entry. "
        "On a log nobody touched it stays quiet. The last story shows what it cannot find, and how an auditor finds it. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes. A fingerprint is the entry's `hash`.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        fetch_first()
        stories()
    finally:
        stop()
        if MODE == "container":  # v1.0.0's image; the container now runs this version
            subprocess.run(["docker", "image", "rm", OLD_IMAGE], capture_output=True)
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("CHECKSTART_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
