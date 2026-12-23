"""Row 10 live test: delegation stays inside one app.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/delegation-same-app/live.py container|binary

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
PORT = 18089
BROKER = f"http://127.0.0.1:{PORT}"
LOCAL = f"http://127.0.0.1:{8080 if MODE == 'container' else PORT}"  # the port the broker listens on
WORK = Path(tempfile.mkdtemp(prefix="deleg-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own tasks
OLD, NEW, BY = f"victim-used-{RUN}", f"victim-unused-{RUN}", f"bystander-{RUN}"
SECRET = secrets.token_urlsafe(32)
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER}  # the container port differs inside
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


def delegate(token, key, to):
    url = BROKER + "/v1/delegate"
    f = WORK / "token"
    f.write_text(token)
    proof = subprocess.check_output(["./bin/edsign", "-key", str(key), "-proof", "POST", url, str(f)], text=True).strip()
    return call("/v1/delegate", {"delegate_to": to, "scope": ["read:data:x"]},
                {"Authorization": f"DPoP {token}", "DPoP": proof})


def agent(app_token, task):
    _, lt = launch(app_token, task)
    status, body, key = register(lt["launch_token"], "read:data:x")
    check(f"an agent registers on task {task.rsplit('-', 1)[0]}", 200, status)
    return body["agent_id"], body["access_token"], key


def stories():
    table("S1: two apps, three agents in one and one in the other", "Operator, then apps",
          "Nothing below means anything without it.")
    _, app_a = app("customer-a")
    _, app_b = app("customer-b")
    _, a1_token, a1_key = agent(app_a, OLD)
    a2, _, a2_key = agent(app_a, OLD)
    a3, _, _ = agent(app_a, OLD)
    b1, _, _ = agent(app_b, BY)

    table("S2: access handed on inside one app", "Agent of customer A, then an outside service",
          "Agents of one app must keep working together.")
    status, handed = delegate(a1_token, a1_key, a2)
    check("hand read access to a colleague", 200, status)
    check("outside service accepts it", ["read:data:x"], scopes_at_service(handed.get("access_token", ""), a2_key))

    table("S3: the same hand-off to another customer's agent", "Agent of customer A",
          "If this works, one customer's access lands with another customer.")
    status, body = delegate(a1_token, a1_key, b1)
    _, unknown = delegate(a1_token, a1_key, "spiffe://agentwrit.local/agent/ops/none/none")
    check("refused", "404 not_found", f"{status} {body.get('error_code')}")
    check("gets no token", False, "access_token" in body)
    check("same answer as for an agent that does not exist", unknown.get("detail"), body.get("detail"))

    table("S4: the operator looks", "Operator", "The attempt has to be visible.")
    seen = [e for e in events(OLD) if e.get("outcome") == "denied" and "not in the same app" in e.get("detail", "")]
    check("refusal is on the record with its reason", 1, len(seen))

    table("S5: a handed-on token obeys the same rule", "Second agent of customer A",
          "A chain of hand-offs must not be the way out.")
    status, _ = delegate(handed.get("access_token", ""), a2_key, a3)
    check("hands it on inside the app", 200, status)
    status, body = delegate(handed.get("access_token", ""), a2_key, b1)
    check("cannot hand it outside the app", "404 False", f"{status} {'access_token' in body}")


def start():
    global PROC
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "row10deleg", "up", "-d", "--build", "--force-recreate", "broker"],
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
        subprocess.run(["docker", "compose", "-p", "row10deleg", "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def events(task):
    return json.loads(awrit("audit", "events", "--task-id", task)).get("events") or []


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Delegation stays inside one app: live test, {MODE} mode\n")
    say("**What:** an agent can hand its access only to agents of its own app.  ")
    say("**Why:** each app is one customer; its access must not reach another customer.  ")
    say(f"**How to run:** `uv run --no-project tests/delegation-same-app/live.py {MODE}`  ")
    say("**Expected:** every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start()
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("DELEG_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
