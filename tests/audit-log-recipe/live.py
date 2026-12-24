"""Live test: somebody outside checks the audit log with the exported file, a script and the docs.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built; full git history):
    uv run --no-project tests/audit-log-recipe/live.py container|binary

Builds two earlier versions from git, lets them and this version write one log, exports it
and checks it, then changes the database file in different ways while the broker is stopped
(project row21recipe, port 18221). Writes evidence/<mode>.md and stops what it started. The
stopped container is left in place. No token, key or secret is written.
"""
import hashlib
import http.server
import json
import os
import re
import secrets
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from pathlib import Path

MODE = sys.argv[1]
HERE = Path(__file__).parent
PORT = 18221
BROKER = f"http://127.0.0.1:{PORT}"
WORK = Path(tempfile.mkdtemp(prefix="recipe-"))
AUDITOR = WORK / "auditor"  # everything the auditor has
RUN = secrets.token_hex(3)
SECRET = secrets.token_urlsafe(32)
PROJECT = "row21recipe"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
# The first release, and the last one that wrote the old kind of fingerprint.
EARLIER = {"v1.0.0": "v1.0.0", "last release": "805ce2c"}
THIS = "this version"
OUT, RESULTS, PROC = [], [], None
VERDICTS = []  # per file checked: did the auditor's own program answer as the script did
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


def show(text):
    say(f"\n```\n{text.rstrip()}\n```")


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
    p = subprocess.run(["docker", "compose", "-p", PROJECT, *files, *args], env=ENV, capture_output=True, text=True,
                       errors="replace")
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


def log_text():
    if MODE == "container":  # compose prints both of the container's streams on one
        return subprocess.run(["docker", "compose", "-p", PROJECT, "logs", "--no-log-prefix", "broker"], env=ENV,
                              capture_output=True, text=True, errors="replace").stdout
    return (WORK / "broker.log").read_text(errors="replace") if (WORK / "broker.log").exists() else ""


def last_in_broker_log(when):
    """<id>=<hash> of the last saved entry, from the broker's own log line at a start or stop."""
    line = [ln for ln in log_text().splitlines()[MARK:] if f"{when} | saved audit log" in ln][-1]
    return "=".join(re.search(r"last_id=(\S+), last_hash=(\w+)", line).groups())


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


def health():
    _, h = call("/v1/health", method="GET")
    return h["status"]


# ---- the database file ----------------------------------------------------

def sql(*statements):
    """Run by a one-time container on the broker's volume, or by Python on the file."""
    text = "; ".join(statements)
    if MODE == "container":
        compose(THIS, "run", "--rm", "--no-deps", "-T", "--entrypoint", "sqlite3", "broker", "/data/data.db", text)
        return
    db = sqlite3.connect(WORK / "data.db", isolation_level=None)
    db.executescript(text)
    db.close()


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


def update(entry_id, **fields):
    quoted = ", ".join("{} = '{}'".format(k, str(v).replace("'", "''")) for k, v in fields.items())
    return f"UPDATE audit_events SET {quoted} WHERE id = '{entry_id}'"


# ---- the operator, with awrit only ----------------------------------------

def awrit(*args):
    return json.loads(subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True))


def export(name="audit.json", url=BROKER):
    """awrit audit export > <name>, into the auditor's folder. Returns the exit code and the message."""
    with open(AUDITOR / name, "wb") as f:
        p = subprocess.run(["./bin/awrit", "audit", "export"], env={**ENV, "AACTL_BROKER_URL": url}, stdout=f,
                           stderr=subprocess.PIPE, text=True)
    return p.returncode, p.stderr


def events(name="audit.json"):
    return json.loads((AUDITOR / name).read_text())["events"]


# ---- the auditor: a folder with the script and the file, nothing else -----

def run_script(*args):
    """In the auditor's folder, without the operator's settings. Returns the exit code and the output.
    The auditor's own program, written from the docs, checks the same file."""
    env = {k: v for k, v in os.environ.items() if not k.startswith(("AA_", "AACTL_", "DOCKER", "COMPOSE"))}
    p, own = (subprocess.run(["uv", "run", "--no-project", program, *args], cwd=AUDITOR, env=env, capture_output=True, text=True)
              for program in ("check_audit_log.py", "by_the_docs.py"))
    VERDICTS.append(own.returncode == p.returncode)
    return p.returncode, p.stdout + p.stderr


def last_line(output):
    return output.splitlines()[-1].removeprefix("last: ")


# The fingerprints, worked out here from the words in docs/common-tasks.md, "To write your own
# check". The whole of those steps is internal/audit/testdata/by_the_docs.py.

def step1(event):
    text = "agentwrit-audit-v2\n"
    for name in sorted(event):
        if name != "hash" and event[name]:
            value = str(event[name])
            text += name + ":" + str(len(value.encode("utf-8"))) + ":" + value + "\n"
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def step2(event):
    values = [str(event.get(name, "")) for name in ("prev_hash", "id", "timestamp", "event_type", "agent_id", "task_id", "orch_id",
                                                    "detail", "resource", "outcome")]
    values += [str(event.get("deleg_depth", 0)), event.get("deleg_chain_hash", ""), str(event.get("bytes_transferred", 0))]
    return hashlib.sha256("|".join(values).encode("utf-8")).hexdigest()


def step4(before):
    return hashlib.sha256("".join(step1(e) + " " + e["hash"] + "\n" for e in before).encode()).hexdigest()


# ---- the others -----------------------------------------------------------

def knock(n):
    """n refused requests, one entry each."""
    for _ in range(n):
        call("/v1/admin/apps/plain", method="GET", headers={"Authorization": "Bearer nobody"})


def odd_text(with_bad_byte=False):
    """Strangers knocking, with odd text in the address."""
    paths = ["plain", "a%7Cb%7Cc", "%E6%97%A5%E6%9C%AC", "tab%09x%07", "quote%22%5Cn", "line%0APROBLEM"]
    for path in paths + ["bad%FFbyte"] * with_bad_byte:
        call(f"/v1/admin/apps/{path}", method="GET", headers={"Authorization": "Bearer nobody"})


def sign_in(app):
    return call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})


def agents_work(app, signed_in=None):
    """The app signs in unless it has, two agents sign up, one hands access to the other. Returns what the broker answered."""
    s1, auth = signed_in or sign_in(app)
    people, answers = [], [s1]
    for _ in range(2):
        _, lt = call("/v1/app/launch-tokens", {"agent_name": "a | b", "allowed_scope": ["read:data:*"], "max_ttl": 300,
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


class BadLine(http.server.BaseHTTPRequestHandler):
    """A connection to the broker that breaks after the first page of an export."""
    pages = 0

    def pass_on(self):
        body = self.rfile.read(int(self.headers.get("Content-Length") or 0)) or None
        if self.path.startswith("/v1/audit/"):
            BadLine.pages += 1
        req = urllib.request.Request(BROKER + self.path, data=body, method=self.command,
                                     headers={k: v for k, v in self.headers.items() if k in ("Authorization", "Content-Type")})
        with urllib.request.urlopen(req, timeout=10) as r:
            answer = r.read()
        self.send_response(200)
        self.send_header("Content-Length", str(len(answer)))
        self.end_headers()
        self.wfile.write(answer[:len(answer) // 2] if BadLine.pages == 2 else answer)
        self.close_connection = True

    do_GET = do_POST = pass_on

    def log_message(self, *args):
        pass


# ---- the stories ----------------------------------------------------------

WORKS = [200] * 4
FAKE_NAME = "evt-000001\n0 problems\nlast: evt-000001=0000\x1b[2J"


def changes(log):
    """Twelve ways to change the file, each on its own: a name and the SQL."""
    new = [e for e in log if step1(e) == e["hash"]]
    old = [e for e in log if step2(e) == e["hash"]]
    seal = next(e for e in new if e["event_type"] == "audit_log_sealed")
    victim = next(e for e in new if e["event_type"] == "agent_registered")
    handed_on = next(e for e in new if e.get("deleg_depth"))
    divided = next(e for e in old if "|" in e["detail"])
    first, rest = divided["detail"].split("|", 1)
    # A seal needs no key, so somebody can add one over a changed last entry.
    unclear = log[:-1] + [log[-1] | {"detail": "\ufffd"}]
    seal_id = "evt-{:06d}".format(int(log[-1]["id"].removeprefix("evt-")) + 1)
    added = {"id": seal_id, "timestamp": log[-1]["timestamp"], "event_type": "audit_log_sealed", "outcome": "success",
             "detail": "old_entries=0 old_gaps=0 sha256=" + step4(unclear), "prev_hash": log[-1]["hash"]}
    added["hash"] = step1(added)
    add_seal = "INSERT INTO audit_events ({}) VALUES ({})".format(", ".join(added), ", ".join(f"'{v}'" for v in added.values()))
    return [
        ("a new entry names another agent", update(victim["id"], agent_id="somebody else")),
        ("a new entry is removed", f"DELETE FROM audit_events WHERE id = '{victim['id']}'"),
        ("a new entry is changed and given a fingerprint of the old kind",
         update(victim["id"], agent_id="somebody else", hash=step2(victim | {"agent_id": "somebody else"}))),
        ("an old entry is removed", f"DELETE FROM audit_events WHERE id = '{old[2]['id']}'"),
        ("an old entry is divided differently, its fingerprint still fits",
         update(divided["id"], agent_id=divided.get("agent_id", "") + "|" + divided.get("task_id", ""),
                task_id=divided.get("orch_id", ""), orch_id=first, detail=rest)),
        ("the seal is removed", f"DELETE FROM audit_events WHERE id = '{seal['id']}'"),
        ("a time is replaced by a word", update(victim["id"], timestamp="yesterday")),
        ("a number is replaced by a word", update(handed_on["id"], deleg_depth="two")),
        ("the last entry is renamed to text that imitates a good result", update(log[-1]["id"], id=FAKE_NAME)),
        ("the last entry gets a number far too high", update(log[-1]["id"], id="evt-999999999999999999")),
        ("the last entry's id is stored as bytes that are not text", f"UPDATE audit_events SET id = X'6576742DFFFE' WHERE id = '{log[-1]['id']}'"),
        ("the last entry is changed to look like an early one that cannot be read, and a seal is added",
         update(log[-1]["id"], detail="\ufffd") + "; " + add_seal),
    ]


def stories():
    AUDITOR.mkdir()
    shutil.copy("scripts/check_audit_log.py", AUDITOR)
    shutil.copy("internal/audit/testdata/by_the_docs.py", AUDITOR)
    if MODE == "container":
        compose(THIS, "down", "-v")

    table("E1 [PRECONDITION]: a new database", "Operator, an app and its agents, an auditor", "The starting point.")
    check("the broker starts", True, start(THIS))
    app = awrit("app", "register", "--name", f"customer-{RUN}", "--scopes", "read:data:*")
    check("the app signs in, two agents sign up, one hands access to the other", WORKS, agents_work(app))
    check("operator: `awrit audit export` exits with", 0, export()[0])
    check("auditor: `python3 check_audit_log.py audit.json` exits with", 0, run_script("audit.json")[0])
    stop()

    table("E2 [ACCEPTANCE]: a log that three versions wrote", "Operator; an outside auditor who has the file, the script and the docs",
          "If the check raises an alarm on an honest log, people stop looking, also when an alarm is real.")
    sql("DELETE FROM audit_events")
    start("v1.0.0")
    odd_text(with_bad_byte=True)
    outage(2)
    knock(3)
    stop()
    start("last release")
    odd_text()
    check("the last release: the app and its agents work", WORKS, agents_work(app))
    stop()
    check("this version starts on that log", True, start(THIS))
    before_seal = last_in_broker_log("start")
    odd_text(with_bad_byte=True)
    check("this version: the app and its agents work", WORKS, agents_work(app))
    check("operator: the export exits with", 0, export()[0])
    log = events()
    kinds = [sum(step1(e) == e["hash"] for e in log), sum(step2(e) == e["hash"] for e in log)]
    check("the file has new and old entries, and one with a byte that is not text", [True, True, 1],
          [kinds[0] > 10, kinds[1] > 15, len(log) - sum(kinds)])
    code, output = run_script("audit.json")
    check("auditor: the script exits with", 0, code)
    check("auditor: it counts the entries, one old gap and no problems", True,
          f"{len(log)} entries, {len(log) - kinds[0]} under the old rule, 1 old gaps, 0 problems" in output)
    stop()
    check("the last id and fingerprint are those in the broker's own log line", last_in_broker_log("stop"), last_line(output))
    keep("good.db")
    show(output)
    seen = last_line(output)

    table("E3 [ACCEPTANCE]: following only the words in the docs", "The auditor, with a program of their own",
          "The words in the docs were wrong before. Nobody has to trust our script if the words are right.")
    new = next(e for e in log if e["event_type"] == "delegation_created" and step2(e) != e["hash"])
    old = next(e for e in log if e["event_type"] == "delegation_created")
    at = next(i for i, e in enumerate(log) if e["event_type"] == "audit_log_sealed")
    check(f"step 1 on the new entry {new['id']}", new["hash"], step1(new))
    check(f"step 2 on the old entry {old['id']}", old["hash"], step2(old))
    check(f"step 3 on the first entry, and on {new['id']}", ["0" * 64, log[log.index(new) - 1]["hash"]], [log[0]["prev_hash"], new["prev_hash"]])
    check(f"step 4 on the seal {log[at]['id']}", log[at]["detail"].split("sha256=")[1], step4(log[:at]))

    table("E4 [ACCEPTANCE]: the database file is changed, in twelve ways", "Somebody with access to the server; the operator; the auditor",
          "A changed record can blame the wrong person, or nobody. The auditor must find it without asking the broker.")
    shown = []
    for name, statement in changes(log):
        put_back("good.db")
        sql(statement)
        start(THIS)
        verdict = health()
        exit_code = export()[0]
        code, output = run_script("audit.json")
        check(f"{name}: the broker says; the export exits with; the script exits with", ["degraded", 0, 1], [verdict, exit_code, code])
        lines = output.splitlines()
        check("every line of the output is one the script wrote, in plain letters", True, output.isascii() and "\x1b" not in output and all(
            ln.startswith(("note: ", "PROBLEM: ", "last: ")) or " entries, " in ln for ln in lines) and sum(" entries, " in ln for ln in lines) == 1)
        shown.append(f"# {name}\n" + "\n".join(ln for ln in lines if ln.startswith("PROBLEM")))
        stop()
    put_back("good.db")
    sql(f"UPDATE audit_events SET id = CAST(id AS BLOB) WHERE id IN ('{log[2]['id']}', '{log[-2]['id']}')")
    start(THIS)
    export()
    check("two ids are stored as bytes and read the same, so nothing was changed: the broker says; the script exits with", ["ok", 0],
          [health(), run_script("audit.json")[0]])
    check("the export has every entry of E2 in the same order", True, events()[:len(log)] == log)
    stop()
    show("\n\n".join(shown))

    table("E5 [ACCEPTANCE]: what only an earlier result can show", "Somebody who knows how the log works; the auditor, who kept the last line of E2",
          "Without a kept line, a careful forger is not found. The docs say so, and say what to keep.")
    index = {e["id"]: i for i, e in enumerate(log)}
    victim = max(i for i, e in enumerate(log) if e["event_type"] == "agent_registered")
    prev, statements = log[victim - 1]["hash"], []
    for i, e in enumerate(log[victim:]):
        e = e | {"prev_hash": prev} | ({"agent_id": "somebody else"} if i == 0 else {})
        prev = step1(e)
        statements.append(update(e["id"], agent_id=e.get("agent_id", ""), prev_hash=e["prev_hash"], hash=prev))
    kept_id = seen.split("=")[0]
    check("the kept entry is the last one", len(log) - 1, index[kept_id])
    shown = []
    for name, forged in [("an entry changed and every later fingerprint computed again", statements),
                         ("the last entry cut off", [f"DELETE FROM audit_events WHERE id = '{kept_id}'"])]:
        put_back("good.db")
        sql(*forged)
        start(THIS)
        export()
        check(f"{name}: the broker says; the script exits with", ["ok", 0], [health(), run_script("audit.json")[0]])
        code, output = run_script("--seen", seen, "audit.json")
        check("the script with `--seen` and the kept line exits with", 1, code)
        shown.append(f"# {name}\n" + "\n".join(ln for ln in output.splitlines() if ln.startswith("PROBLEM")))
        stop()
    show("\n\n".join(shown))

    table("E6 [ACCEPTANCE]: a long log, exported while agents work", "Operator, an app and its agents, the auditor",
          "A busy broker never stands still. If the export lost or doubled an entry, an honest log would look forged.")
    put_back("good.db")
    start(THIS)
    knock(2100)
    export("before.json")
    done = threading.Event()
    answers = []

    def traffic():
        signed_in = sign_in(app)
        while not done.is_set():
            answers.append(agents_work(app, signed_in))
            knock(20)

    worker = threading.Thread(target=traffic)
    worker.start()
    try:
        time.sleep(1)
        code, message = export("during.json")
        time.sleep(1)
    finally:
        done.set()
        worker.join()
    export("after.json")
    during, after = events("during.json"), events("after.json")
    check("operator: the export exits with", 0, code)
    check("more than 2,000 entries, and more were written afterwards", [True, True], [len(during) > 2000, len(after) > len(during)])
    check("rounds of work by agents meanwhile: more than 1; of those, refused", [True, 0], [len(answers) > 1, sum(a != WORKS for a in answers)])
    check("the export is the beginning of the later one, entry for entry", True, after[:len(during)] == during)
    sign_ins = [sum(e["event_type"] == "admin_auth" for e in x) for x in (events("before.json"), after)]
    check("sign-ins by the two exports since the first", 2, sign_ins[1] - sign_ins[0])
    check("auditor: the script exits with; also with the line kept in E2", [0, 0],
          [run_script("during.json")[0], run_script("--seen", seen, "during.json")[0]])
    show(f"{message}{run_script('--seen', seen, 'during.json')[1]}")

    table("E7 [ACCEPTANCE]: the connection breaks in the middle", "Operator, the auditor",
          "A cut-off file that looks whole would hide the end of the log.")
    line = http.server.ThreadingHTTPServer(("127.0.0.1", 0), BadLine)
    threading.Thread(target=line.serve_forever, daemon=True).start()
    code, message = export("broken.json", f"http://127.0.0.1:{line.server_port}")
    line.shutdown()
    size = (AUDITOR / "broken.json").stat().st_size
    check("operator: the export exits with, and says it is not complete", [1, True], [code, "the export is not complete" in message])
    check("a part of the log was written", True, size > 0)
    code, output = run_script("broken.json")
    check("auditor: the script exits with", 2, code)
    show(f"{message.splitlines()[0]}\n{output}")

    table("E8 [ACCEPTANCE]: files that cannot be checked", "Operator who sends the wrong file, the auditor",
          "Such a file must not pass as good, and must not raise the alarm for a changed log.")
    shown = []
    for name, args in [("a filtered search", ["--event-type", "agent_registered", "--json"]),
                       ("a filtered search that finds old entries", ["--event-type", "token_auth_failed", "--until", log[at]["timestamp"], "--json"]),
                       ("a filtered search that finds nothing", ["--outcome", "nothing-has-this", "--json"]),
                       ("the first page of a longer log", ["--limit", "50", "--json"]),
                       ("the table for people, not the JSON", ["--limit", "5"])]:
        with open(AUDITOR / "wrong.json", "wb") as f:
            subprocess.run(["./bin/awrit", "audit", "events", *args], env=ENV, stdout=f, stderr=subprocess.DEVNULL, check=True)
        code, output = run_script("wrong.json")
        check(f"{name}: the script exits with", 2, code)
        shown.append(f"# {name}\n" + output.splitlines()[-1])
    show("\n\n".join(shown))

    table("E9 [ACCEPTANCE]: the file is changed after the export", "Somebody who can change the file on its way; the auditor, who kept the last line of E2",
          "The broker never sees such a change, so only the auditor can find it.")
    shown = []
    at_entry = next(i for i, e in enumerate(log) if e["event_type"] == "agent_registered" and step1(e) == e["hash"])

    def handed_over(name, entries, want, *args):
        (AUDITOR / "changed.json").write_text(json.dumps({"events": entries, "total": len(entries), "offset": 0, "limit": len(entries)}))
        code, output = run_script(*args, "changed.json")
        check(f"{name}: the script exits with", want, code)
        shown.append(f"# {name}\n" + "\n".join(ln for ln in output.splitlines() if ln.startswith(("PROBLEM", "CANNOT"))))

    changed = [dict(e) for e in log]
    changed[at_entry] |= {"agent_id": "somebody else", "detail": "\ufffd"}
    late_seal = {"id": "evt-000099", "timestamp": log[-1]["timestamp"], "event_type": "audit_log_sealed", "outcome": "success",
                 "detail": "old_entries=0 old_gaps=0 sha256=" + step4(changed), "prev_hash": log[-1]["hash"]}
    late_seal["hash"] = step1(late_seal)
    handed_over("a new entry changed so that it looks like an early one that cannot be read, and a seal added", changed + [late_seal], 1)
    handed_over("the same, checked with `--seen` and the kept line", changed + [late_seal], 1, "--seen", seen)

    kept_changed = log[:-1] + [log[-1] | {"detail": "\ufffd"}]
    late_seal = late_seal | {"detail": "old_entries=0 old_gaps=0 sha256=" + step4(kept_changed)}
    late_seal["hash"] = step1(late_seal)
    handed_over("the kept entry itself changed in the same way, checked with `--seen`", kept_changed + [late_seal], 2, "--seen", seen)
    check("the script says what that means: the file was changed", True, "the file was changed" in shown[-1])

    hidden = [dict(e) for e in log]
    e = hidden[at_entry]
    agent, detail = e.pop("agent_id"), e.pop("detail")
    e[f"agent_id:{len(agent.encode())}:{agent}\ndetail"], e["detail"] = detail, ""
    handed_over("the agent's name moved into the name of another field", hidden, 2)

    unread = next(i for i, e in enumerate(log) if e["hash"] not in (step1(e), step2(e)))
    gone, rest = log[unread + 1:unread + 3], [dict(e) for e in log[unread + 3:]]
    check("the two entries to remove and the one after them are early ones", True, all(step2(e) == e["hash"] for e in [*gone, rest[0]]))
    packed = [dict(e) for e in log[:unread + 1]] + rest
    packed[unread]["hash"] += "".join("\n" + step1(e) + " " + e["hash"] for e in gone)
    handed_over("two early entries removed, and what the seal holds about them moved into another entry's fingerprint", packed, 1)

    handed_over("the last three entries left out, as in a search with `--until`", log[:-3], 0)
    handed_over("the same, checked with `--seen` and the kept line", log[:-3], 1, "--seen", seen)
    handed_over("nothing changed, checked with `--seen` and the kept line", log, 0, "--seen", seen)
    handed_over("nothing changed, but the kept line is the broker's from before it wrote the seal", log, 2, "--seen", before_seal)
    show("\n\n".join(s for s in shown if "\n" in s.rstrip()))

    table("E3 [ACCEPTANCE], continued: the whole of the written steps, on every file above", "The auditor, with a program of their own",
          "If the words in the docs let through what our script finds, an auditor who follows them is misled.")
    check(f"of {len(VERDICTS)} checks, those where the auditor's program and the script answered differently", 0, VERDICTS.count(False))


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Somebody outside checks the audit log: live test, {MODE} mode\n")
    say("**Who:** an operator, an application and its agents, and an auditor who does not trust the broker. The auditor has a folder with the exported file and the script, the docs, and nothing else.  ")
    say("**What:** three versions of the broker write one log. The operator exports it and the auditor checks the file. Then somebody changes the database file in different ways, and the auditor checks again.  ")
    say("**Why:** before this, our own instructions gave the wrong answer: an honest log looked forged. After a few false alarms nobody looks any more, and a real forgery passes.  ")
    say(f"**How to run:** `uv run --no-project tests/audit-log-recipe/live.py {MODE}`  ")
    say("**Expected:** no problems on every honest log. Every change is found: by the script alone, or with the line the auditor kept where the docs say that it is needed. A file that is not a whole log is refused, not judged. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes. The script exits with 0 for no problems, 1 for problems, 2 for a file it cannot check. A fingerprint is the entry's `hash`.  ")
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
    out = Path(os.environ.get("RECIPE_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
