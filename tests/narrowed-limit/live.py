"""Row 9 live test: a narrowed app limit reaches launch tokens already made.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/narrowed-limit/live.py container|binary

Starts its own broker, writes evidence/<mode>.md and stops what it started.
No token, key or secret is written to the evidence.
"""
import json
import os
import secrets
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

MODE = sys.argv[1]
HERE = Path(__file__).parent
PORT = 18087
BROKER = f"http://127.0.0.1:{PORT}"
LOCAL = f"http://127.0.0.1:{8080 if MODE == 'container' else PORT}"  # the port the broker listens on
WORK = Path(tempfile.mkdtemp(prefix="narrowed-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own tasks
OLD, NEW, BY = f"victim-used-{RUN}", f"victim-unused-{RUN}", f"bystander-{RUN}"
SECRET = secrets.token_urlsafe(32)
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": ""}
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


def launch(app, task):
    return call("/v1/app/launch-tokens", {"agent_name": "worker", "allowed_scope": ["read:data:*", "write:data:*"],
                "max_ttl": 300, "orch_id": "ops", "task_id": task}, {"Authorization": f"Bearer {app}"})


def register(launch_token, *scope):
    key = WORK / f"{secrets.token_hex(4)}.key"  # edsign never overwrites a key
    _, ch = call("/v1/challenge", method="GET")
    sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(key), ch["nonce"]]))
    status, body = call("/v1/register", {"launch_token": launch_token, "nonce": ch["nonce"], **sig,
                                         "requested_scope": list(scope)})
    return status, body, key


def scopes_at_service(token, key):
    url = "http://127.0.0.1:18088/reports"  # an outside service asking the broker who is calling
    f = WORK / "token"
    f.write_text(token)
    proof = subprocess.check_output(["./bin/edsign", "-key", str(key), "-proof", "GET", url, str(f)], text=True).strip()
    _, v = call("/v1/token/validate", {"token": token, "proof": proof, "method": "GET", "url": url})
    return (v.get("claims") or {}).get("scope") if v.get("valid") else "not valid"


def app(name):
    reg = json.loads(awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*,write:data:*"))
    status, auth = call("/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    check(f"{name} is registered and signs in", 200, status)
    return reg, auth["access_token"]


def stories():
    table("N1: two apps, both allowed to read and write", "Operator", "Nothing below means anything without it.")
    narrowed_reg, narrowed = app("narrowed")
    _, other = app("other")

    table("N2: invitations made, then the limit is cut", "App, then operator",
          "An operator cuts a limit because the app had too much.")
    status, first = launch(narrowed, OLD)
    check("app makes a launch token allowing read and write", 201, status)
    awrit("app", "update", "--id", narrowed_reg["app_id"], "--scopes", "read:data:*")

    table("N3: the old invitation asks for the old permission", "Agent holding an earlier launch token",
          "If this works, cutting the limit did not cut anything.")
    status, body, _ = register(first["launch_token"], "write:data:x")
    check("asks for write", "403 scope_violation", f"{status} {body.get('error_code')}")
    check("gets no token", False, "access_token" in body)
    check("refusal is on the record", 1, len([e for e in events(OLD) if e.get("outcome") == "denied"]))

    table("N4: the same invitation inside the new limit", "The same agent, then an outside service",
          "Honest agents must keep working.")
    status, body, key = register(first["launch_token"], "read:data:x")
    check("asks only for read", 200, status)
    check("outside service sees these permissions", ["read:data:x"], scopes_at_service(body.get("access_token", ""), key))

    table("N5: the operator shortens the app's token lifetime", "Operator, then an agent",
          "A shorter lifetime is a limit too.")
    status, second = call("/v1/app/launch-tokens", {"agent_name": "worker", "allowed_scope": ["read:data:*"],
                          "max_ttl": 300, "orch_id": "ops", "task_id": NEW}, {"Authorization": f"Bearer {narrowed}"})
    check("app makes a launch token allowing 300 seconds", 201, status)
    awrit("app", "update", "--id", narrowed_reg["app_id"], "--token-ttl", "60")
    status, body, _ = register(second["launch_token"], "read:data:x")
    check("the agent token lasts no longer than 60 seconds", "200 True", f"{status} {body.get('expires_in', 999) <= 60}")

    table("N6: the other app", "Other app", "Cutting one app's limit must not touch another.")
    _, lt = launch(other, BY)
    status, body, _ = register(lt["launch_token"], "write:data:x")
    check("registers an agent that writes, for 300 seconds", "200 300", f"{status} {body.get('expires_in')}")


def start():
    global PROC
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "row9narrowed", "up", "-d", "--build", "--force-recreate", "broker"],
                       env=ENV, check=True, capture_output=True)
    else:
        env = {**ENV, "AA_PORT": str(PORT), "AA_DB_PATH": str(WORK / "data.db"),
               "AA_SIGNING_KEY_PATH": str(WORK / "signing.key")}
        PROC = subprocess.Popen(["./bin/broker"], env=env, stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
    for _ in range(60):
        try:
            if call("/v1/health", method="GET")[0] == 200:
                return
        except OSError:
            pass
        time.sleep(0.5)
    raise SystemExit("broker did not start")


def stop():
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "row9narrowed", "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def events(task):
    return json.loads(awrit("audit", "events", "--task-id", task)).get("events") or []


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# A narrowed app limit reaches existing launch tokens: live test, {MODE} mode\n")
    say("**What:** when an operator cuts an app's limit, invitations it already made obey the new limit.  ")
    say("**Why:** the limit is cut because the app had too much; old invitations must not hand it out.  ")
    say(f"**How to run:** `uv run --no-project tests/narrowed-limit/live.py {MODE}`  ")
    say("**Expected:** every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start()
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("NARROWED_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
