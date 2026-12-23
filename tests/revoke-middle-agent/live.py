"""Row 11 live test: cancelling an agent also stops what it handed on.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/revoke-middle-agent/live.py container|binary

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
PORT = 18091
BROKER = f"http://127.0.0.1:{PORT}"
LOCAL = f"http://127.0.0.1:{8080 if MODE == 'container' else PORT}"  # the port the broker listens on
WORK = Path(tempfile.mkdtemp(prefix="revmid-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own tasks
TASK = f"chain-{RUN}"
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


def agent(app_token, name):
    _, lt = launch(app_token, TASK)
    status, body, key = register(lt["launch_token"], "read:data:x")
    check(f"agent {name} registers", 200, status)
    return body["agent_id"], body["access_token"], key


def accepts(label, token, key, want=True):
    got = scopes_at_service(token, key)
    check(f"outside service {'accepts' if want else 'rejects'} {label}",
          ["read:data:x"] if want else "not valid", got)


def cancelled_and_working(held):
    table_rows = [("B's own token", "b", False), ("the token A handed to B", "ab", False),
                  ("the token B handed to C", "bc", False), ("the token C handed on to D", "cd", False),
                  ("A's own token", "a", True), ("C's own registration token", "c", True),
                  ("D's own registration token", "d", True), ("unrelated agent E's token", "e", True)]
    for label, name, want in table_rows:
        accepts(label, *held[name], want=want)


def stories():
    table("S1: one app, five agents, access handed A to B to C to D", "Operator, then the app and its agents",
          "Nothing below means anything without it.")
    _, app_token = app("customer-a")
    ids, held = {}, {}
    for n in "abcde":
        ids[n], token, key = agent(app_token, n.upper())
        held[n] = (token, key)
    for giver, have, receiver in (("a", "a", "b"), ("b", "ab", "c"), ("c", "bc", "d")):
        status, body = delegate(*held[have], ids[receiver])
        check(f"{giver.upper()} hands read access to {receiver.upper()}", 200, status)
        held[giver + receiver] = (body.get("access_token", ""), held[receiver][1])

    table("S2: before any cancel", "Outside service", "Shows the later refusals are caused by the cancel.")
    for label, name in (("A's own token", "a"), ("B's own token", "b"), ("the token A handed to B", "ab"),
                        ("the token B handed to C", "bc"), ("the token C handed on to D", "cd")):
        accepts(label, *held[name])

    table("S3 and S4: the operator cancels agent B", "Operator, then an outside service",
          "If B is compromised, nothing that came through B may keep working, and nobody else may be cut off.")
    res = json.loads(awrit("revoke", "--level", "agent", "--target", ids["b"]))
    check("cancel agent B", True, res.get("revoked"))
    cancelled_and_working(held)
    status, body = delegate(*held["a"], ids["e"])
    check("A can still hand access to E", 200, status)
    accepts("the token A handed to E", body.get("access_token", ""), held["e"][1])

    table("S5: the cancelled access cannot be passed on", "Agent C",
          "A cancelled token must not produce a new one.")
    status, body = delegate(*held["bc"], ids["e"])
    check("C tries to hand on what B gave it", "401 False", f"{status} {'access_token' in body}")

    table("S6: after a broker restart", "Operator restarts, then an outside service",
          "A cancel that disappears on restart is not a cancel.")
    stop()
    start(restart=True)
    check("broker is back", 200, call("/v1/health", method="GET")[0])
    cancelled_and_working(held)


def start(restart=False):
    global PROC
    if MODE == "container":
        how = ["start", "broker"] if restart else ["up", "-d", "--build", "--force-recreate", "broker"]
        subprocess.run(["docker", "compose", "-p", "row11revoke", *how],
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
        subprocess.run(["docker", "compose", "-p", "row11revoke", "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Cancelling an agent stops what it handed on: live test, {MODE} mode\n")
    say("**Who:** an operator, an application's agents, and an outside service that trusts the broker.  ")
    say("**What:** access is handed from agent A to B to C to D. The operator cancels B.  ")
    say("**Why:** if B is compromised and what it passed on keeps working, the cancel did not contain it.  ")
    say(f"**How to run:** `uv run --no-project tests/revoke-middle-agent/live.py {MODE}`  ")
    say("**Expected:** B, C and D lose the handed-on access, everyone else keeps theirs, also after a restart. Every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        start()
        stories()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("REVMID_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
