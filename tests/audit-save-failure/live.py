"""Row 13 live test: audit entries that cannot be saved are kept, and the operator is told.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/audit-save-failure/live.py container|binary

Starts its own broker, makes saving fail by holding the write lock of that broker's
own database, writes evidence/<mode>.md and stops what it started.
No token, key or secret is written to the evidence.
"""
import hashlib
import json
import os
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
PORT = 18093
BROKER = f"http://127.0.0.1:{PORT}"
WORK = Path(tempfile.mkdtemp(prefix="auditsave-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER}  # the container port differs inside
COMPOSE = ["docker", "compose", "-p", "row13audit"]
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


def start(restart=False):
    global PROC
    if MODE == "container":
        how = ["start", "broker"] if restart else ["up", "-d", "--build", "--force-recreate", "broker"]
        subprocess.run([*COMPOSE, *how], env=ENV, check=True, capture_output=True)
    else:
        env = {**ENV, "AA_PORT": str(PORT), "AA_DB_PATH": str(WORK / "data.db"),
               "AA_SIGNING_KEY_PATH": str(WORK / "signing.key")}
        PROC = subprocess.Popen([os.environ.get("AUDITSAVE_BROKER_BIN", "./bin/broker")], env=env,
                                stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
    for _ in range(60):
        try:
            if health()["status"]:
                return
        except (OSError, KeyError):
            pass
        time.sleep(0.5)
    raise SystemExit("broker did not start")


def stop(kill=False):
    if MODE == "container":
        subprocess.run([*COMPOSE, "kill" if kill else "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.kill() if kill else PROC.terminate()
        PROC.wait(timeout=20)


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def container_id():
    return subprocess.check_output([*COMPOSE, "ps", "-q", "broker"], env=ENV, text=True).strip()


class Lock:
    """A second database client holding the write lock: the broker can read but not save."""

    def __init__(self):
        if MODE == "container":
            self.p = subprocess.Popen(["docker", "exec", "-i", container_id(), "sqlite3", "/data/data.db"],
                                      stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
            self.p.stdin.write("BEGIN IMMEDIATE;\n.shell echo locked\n")
            self.p.stdin.flush()
            if self.p.stdout.readline().strip() != "locked":
                raise SystemExit("could not lock the database")
        else:
            self.db = sqlite3.connect(WORK / "data.db", isolation_level=None)
            self.db.execute("BEGIN IMMEDIATE")

    def release(self):
        if MODE == "container":
            if self.p.poll() is None:  # it ends by itself when the container stops
                self.p.communicate("ROLLBACK;\n.quit\n", timeout=20)
        else:
            self.db.execute("ROLLBACK")
            self.db.close()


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


def breaks(rows):
    """The auditor's own check: numbers in a row, each entry linked to the one before, fingerprints right."""
    bad, prev = 0, "0" * 64
    for i, r in enumerate(rows, 1):
        ok = r["id"] == f"evt-{i:06d}" and r["prev_hash"] == prev and r["hash"] == fingerprint(r)
        bad += not ok
        prev = r["hash"]
    return bad


def health():
    return call("/v1/health", method="GET")[1]


def gauge():
    with urllib.request.urlopen(BROKER + "/v1/metrics", timeout=10) as r:
        for line in r.read().decode().splitlines():
            if line.startswith("agentwrit_audit_unsaved_events "):
                return int(float(line.split()[1]))


def log_lines(*phrases):
    if MODE == "container":
        text = subprocess.run([*COMPOSE, "logs", "--no-log-prefix", "broker"], env=ENV,
                              capture_output=True, text=True).stdout
    else:
        text = (WORK / "broker.log").read_text()
    return [ln for ln in text.splitlines() if any(p in ln for p in phrases)]


def launch(app_token):
    return call("/v1/app/launch-tokens", {"agent_name": "worker", "allowed_scope": ["read:data:*"],
                "max_ttl": 300, "orch_id": "ops", "task_id": f"audit-{RUN}"}, {"Authorization": f"Bearer {app_token}"})


def work(app):
    """An app signs in, invites an agent and the agent registers. Returns the three outcomes."""
    status, auth = call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})
    _, lt = launch(auth.get("access_token", ""))
    key = WORK / f"{secrets.token_hex(4)}.key"  # edsign never overwrites a key
    _, ch = call("/v1/challenge", method="GET")
    sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(key), ch["nonce"]]))
    reg, _ = call("/v1/register", {"launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"], **sig,
                                   "requested_scope": ["read:data:x"]})
    check("the app signs in, invites an agent, the agent registers", "200 True 200",
          f"{status} {'launch_token' in lt} {reg}")


def healthy(label):
    h, rows = health(), saved_log()
    check(f"health {label}", "ok, 0 unsaved", f"{h['status']}, {h.get('audit_unsaved_events', 0)} unsaved")
    check("every entry the broker holds is in the saved log", h["audit_events_count"], len(rows))
    check("auditor: breaks in the saved log", 0, breaks(rows))


def failing_work(app):
    before = len(saved_log())
    lock = Lock()
    work(app)
    h = health()
    n = h.get("audit_unsaved_events", 0)
    check("health says so (HTTP 200)", "degraded, some unsaved", f"{h['status']}, {'some' if n else 'none'} unsaved")
    check("unsaved count is exactly what is missing from the saved log", h["audit_events_count"] - before, n)
    check("metric agentwrit_audit_unsaved_events agrees", n, gauge())
    check("nothing new reached the database", before, len(saved_log()))
    return lock, before, n


def wait_healthy():
    for _ in range(40):  # no requests that write entries: the broker has to retry by itself
        if health()["status"] == "ok":
            return
        time.sleep(0.25)


def stories():
    table("S1 [PRECONDITION]: saving works", "Operator, an app and its agent", "The starting point.")
    app = json.loads(awrit("app", "register", "--name", f"customer-{RUN}", "--scopes", "read:data:*"))
    work(app)
    healthy("is ok")

    table("S2 [ACCEPTANCE]: the database cannot be written", "App and agent working; operator watching",
          "If the record of what happened stops being written and nobody knows, it cannot be trusted afterwards.")
    lock, before, n = failing_work(app)
    check("the broker log says saving is failing", True, bool(log_lines("audit entries are not being saved")))

    table("S3 [ACCEPTANCE]: the database can be written again", "Operator, then an auditor reading the database",
          "Every held entry has to arrive, in order, with the chain unbroken.")
    lock.release()
    wait_healthy()
    healthy("is ok again, with no new requests")
    check("held entries are now in the saved log", True, len(saved_log()) >= before + n)
    check("the broker log says saving recovered", True, bool(log_lines("audit entries are saved again")))
    work(app)
    healthy("is ok after more work")

    table("S4 [ACCEPTANCE]: normal restart", "Operator restarts, app works, auditor reads",
          "New entries must continue the chain.")
    count = len(saved_log())
    stop()
    start(restart=True)
    work(app)
    check("new entries were added", True, len(saved_log()) > count)
    healthy("is ok after restart")

    table("S5 [ACCEPTANCE]: stopped while saving still fails", "Operator stops the broker, auditor reads",
          "What is lost must be said, and the saved log must not look tampered with.")
    lock, before, n = failing_work(app)
    stop()
    check("the broker log says how many entries are lost", True,
          bool(log_lines(f"could not be saved | count={n}")))
    lock.release()
    start(restart=True)
    check("saved log holds what it held before the failure", before, len(saved_log()))
    work(app)
    healthy("is ok after restart")

    table("S6 [ACCEPTANCE]: killed while saving still fails", "Broker dies without warning, auditor reads",
          "The worst case: held entries are gone, but the saved log must stay unbroken and keep working.")
    lock, before, n = failing_work(app)
    stop(kill=True)
    lock.release()
    start(restart=True)
    check("saved log holds what it held before the failure", before, len(saved_log()))
    work(app)
    healthy("is ok after restart")

    say("\n## Broker log lines about saving\n\n```")
    for ln in log_lines("audit entries")[:12]:
        say(ln)
    say("```")


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Audit entries that cannot be saved: live test, {MODE} mode\n")
    say("**Who:** an operator, an application and its agents, and an auditor who reads the database.  ")
    say("**What:** the test broker's database is locked so entries cannot be written, then unlocked, restarted and killed.  ")
    say("**Why:** an audit log with a silent hole cannot be told apart from one somebody altered.  ")
    say(f"**How to run:** `uv run --no-project tests/audit-save-failure/live.py {MODE}`  ")
    say("**Expected:** work goes on, the operator is told, held entries arrive in order, the saved log never has a break. "
        "Entries still held when the broker stops or dies are lost. Every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start()
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("AUDITSAVE_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
