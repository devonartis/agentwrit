"""P2-1 live test: a real broker, a separate outside service, an agent with its own key.

Usage (repo root, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/p2-1-services-check-proof/live.py container
    uv run --no-project tests/p2-1-services-check-proof/live.py binary

It starts the broker twice (AA_PUBLIC_URL unset, then set), runs the stories and the
"what else is affected" table, writes evidence/<mode>.md and stops what it started.
No token, key or secret is written to the evidence.
"""
import base64
import json
import os
import secrets
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

MODE = sys.argv[1]
HERE = Path(__file__).parent
PORT = 18085
BROKER = f"http://127.0.0.1:{PORT}"
# the port the broker itself listens on; a container publishes it on PORT
LISTEN = 8080 if MODE == "container" else PORT
LOCAL = f"http://127.0.0.1:{LISTEN}"
SERVICE = "http://127.0.0.1:18086/orders"  # the service's own configured address
WORK = Path(tempfile.mkdtemp(prefix="p21-"))
SECRET = secrets.token_urlsafe(32)
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT)}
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


class Service(BaseHTTPRequestHandler):
    """The outside consumer: it knows nothing about AgentWrit but the validate call."""

    def do_GET(self):
        auth = self.headers.get("Authorization", "")
        token = auth.split(" ", 1)[1] if " " in auth else ""
        _, v = call("/v1/token/validate", {"token": token, "proof": self.headers.get("DPoP", ""),
                                           "method": "GET", "url": SERVICE})
        self.send_response(200 if v.get("valid") else 401)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps({"accepted": bool(v.get("valid")), "why": v.get("error_code", "")}).encode())

    def log_message(self, *args):
        pass


class Agent:
    def __init__(self, app_token, name):
        self.key = WORK / f"{name}-{secrets.token_hex(4)}.key"
        _, lt = call("/v1/app/launch-tokens", {"agent_name": name, "orch_id": "p21-orch", "task_id": name, "allowed_scope": ["read:data:*"], "max_ttl": 300},
                     {"Authorization": f"Bearer {app_token}"})
        _, ch = call("/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        status, reg = call("/v1/register", {"launch_token": lt["launch_token"], "nonce": ch["nonce"], **sig,
                                            "orch_id": "p21-orch", "task_id": name, "requested_scope": ["read:data:*"]})
        assert status == 200, f"register {status} {reg}"
        self.token, self.id = reg["access_token"], reg["agent_id"]

    def proof(self, method, url, token=None):
        f = WORK / "token"
        f.write_text(token or self.token)
        return subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", method, url, str(f)],
                                       text=True).strip()

    def broker_call(self, path, at=LOCAL, body=None, scheme="DPoP"):
        """Call a broker route, with the proof naming the address the agent believes it is calling."""
        return call(path, body, {"Authorization": f"{scheme} {self.token}", "DPoP": self.proof("POST", at + path)})


def ask_service(token, proof=None, scheme="DPoP"):
    headers = {"Authorization": f"{scheme} {token}"}
    if proof:
        headers["DPoP"] = proof
    status, body = call("", method="GET", headers=headers, url=SERVICE)
    return "accepted" if status == 200 else "refused"


def start(public_url):
    global PROC
    env = {**ENV, "AA_PUBLIC_URL": public_url}
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "p21fix", "up", "-d", "--force-recreate", "broker"],
                       env=env, check=True, capture_output=True)
    else:
        env.update(AA_PORT=str(PORT), AA_DB_PATH=str(WORK / "data.db"), AA_SIGNING_KEY_PATH=str(WORK / "signing.key"))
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
    global PROC
    if MODE == "container":
        subprocess.run(["docker", "compose", "-p", "p21fix", "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)
        PROC = None


def logs():
    if MODE == "container":
        return subprocess.run(["docker", "compose", "-p", "p21fix", "logs", "broker"], env=ENV,
                              capture_output=True, text=True).stdout
    return (WORK / "broker.log").read_text()


def awrit(*args):
    return subprocess.check_output(["./bin/awrit", *args, "--json"], env=ENV, text=True)


def setup():
    app = json.loads(awrit("app", "register", "--name", f"p21-{secrets.token_hex(4)}", "--scopes", "read:data:*"))
    status, auth = call("/v1/app/auth", {"client_id": app["client_id"], "client_secret": app["client_secret"]})
    assert status == 200, f"app auth {status}"
    return auth["access_token"]


def stories():
    app = setup()
    a, other = Agent(app, "p21-worker"), Agent(app, "p21-thief")

    table("S1 and S2: the owner is let in, a thief is not", "Developer's agent and a thief, at an outside service",
          "If the thief row says accepted, a token copied from a log still works at every service.")
    good = a.proof("GET", SERVICE)
    check("agent calls the service with token and proof", "accepted", ask_service(a.token, good))
    check("thief: copied token only", "refused", ask_service(a.token))
    check("thief: copied token as Bearer, the old way", "refused", ask_service(a.token, scheme="Bearer"))
    check("thief: copied token, proof made with the thief's key", "refused", ask_service(a.token, other.proof("GET", SERVICE, a.token)))

    table("S3: a captured token and proof", "Thief who recorded one whole request", "Replaying recorded traffic must not work.")
    check("the same proof a second time", "refused", ask_service(a.token, good))
    check("proof made for another service", "refused", ask_service(a.token, a.proof("GET", "http://127.0.0.1:19999/orders")))
    check("proof made for another path", "refused", ask_service(a.token, a.proof("GET", SERVICE + "/refunds")))
    check("proof made for another method", "refused", ask_service(a.token, a.proof("POST", SERVICE)))

    table("S4: a dishonest service turns on the broker", "A service that received a real token and a proof made for it",
          "It must not be able to cancel or take over the agent.")
    stolen = a.proof("POST", "https://bad.example/v1/token/release")
    status, body = call("/v1/token/release", headers={"Authorization": f"DPoP {a.token}", "DPoP": stolen})
    check("sends it to the broker's release route", "401 invalid_key_proof", f"{status} {body.get('error_code')}")
    check("the agent still works", "accepted", ask_service(a.token, a.proof("GET", SERVICE)))
    stolen = a.proof("POST", "http://localhost:9999/v1/token/release")
    status, body = call("/v1/token/release", headers={"Authorization": f"DPoP {a.token}", "DPoP": stolen})
    check("a service on this machine, another port, tries the same", "401 invalid_key_proof", f"{status} {body.get('error_code')}")

    table("S5: app and operator tokens", "App", "Callers that never had a key must not break.")
    _, v = call("/v1/token/validate", {"token": app})
    check("app token validates with no proof", True, v.get("valid"))

    table("S6: the agent's own work", "Agent", "The fix must not stop honest agents.")
    status, body = a.broker_call("/v1/token/renew", scheme="Bearer")
    check("renew with the token sent as Bearer", 401, status)
    status, body = a.broker_call("/v1/delegate", body={"delegate_to": other.id, "scope": ["read:data:*"]})
    check("hand on, as DPoP", 200, status)
    helper_token = body.get("access_token", "")
    check("the helper uses the handed-on token with its own proof", "accepted",
          ask_service(helper_token, other.proof("GET", SERVICE, helper_token)))
    check("the helper's token with the giver's proof", "refused",
          ask_service(helper_token, a.proof("GET", SERVICE, helper_token)))
    status, body = a.broker_call("/v1/token/renew")
    check("renew, as DPoP", 200, status)
    a.token = body.get("access_token", a.token)
    check("renewed token at the service", "accepted", ask_service(a.token, a.proof("GET", SERVICE)))
    status, _ = a.broker_call("/v1/token/release")
    check("release, as DPoP", 204, status)

    table("S8: a cancelled token", "Operator, then the agent", "Cancelling must still win over a good proof.")
    b = Agent(app, "p21-cancel")
    awrit("revoke", "--level", "agent", "--target", b.id)
    check("cancelled agent, good proof", "refused", ask_service(b.token, b.proof("GET", SERVICE)))

    table("S7: the audit trail", "Operator", "The operator must see the attempts, without any secret in the record.")
    events = json.loads(awrit("audit", "events", "--event-type", "key_proof_failed", "--agent-id", a.id))["events"]
    check("refused proofs recorded for the agent", True, len(events) >= 6)
    check("reasons recorded", True, {"missing", "wrong_key", "replayed", "wrong_route"} <= {e["detail"].split("reason=")[1].split()[0] for e in events})
    dump = json.dumps(events)
    check("no token or proof in the entries", True, a.token not in dump and good not in dump and "eyJ" not in dump)


def affected(public_url):
    """What else the address rule touches: renew through each way of naming the broker."""
    app = setup()
    label = public_url or "unset"
    table(f"Impact: AA_PUBLIC_URL {label}", "Agents reaching the broker by different names",
          "Shows which deployments keep working and which must set the address.")
    calls = [LOCAL, f"http://localhost:{LISTEN}", "http://127.0.0.1:9999", "http://broker:8080",
             "https://broker.example.com"]
    if MODE == "container":
        calls.insert(2, BROKER)  # the remapped host port
    for at in dict.fromkeys(calls):
        agent = Agent(app, "p21-impact")
        status, _ = agent.broker_call("/v1/token/renew", at=at)
        if public_url:
            want = 200 if at == public_url else 401
        else:
            want = 200 if at in (LOCAL, f"http://localhost:{LISTEN}") else 401
        check(f"agent renews, calling the broker `{at}`", want, status)
    status, _ = call("/v1/token/release", headers={"Authorization": f"Bearer {app}"})
    check("app token releases itself (no proof involved)", 204, status)


def main():
    global MODE
    threading.Thread(target=ThreadingHTTPServer(("127.0.0.1", 18086), Service).serve_forever, daemon=True).start()
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# P2-1 live test, {MODE} mode\n")
    say("**What:** outside services now refuse a copied agent token.  ")
    say("**Why:** before this change anyone holding a copy was accepted until it expired or was cancelled.  ")
    say(f"**How to run:** `uv run --no-project tests/p2-1-services-check-proof/live.py {MODE}`  ")
    say("**Expected:** every row PASS.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    try:
        if MODE == "container":
            subprocess.run(["docker", "compose", "-p", "p21fix", "build", "broker"], env=ENV, check=True, capture_output=True)
        start("")
        stories()
        affected("")
        check("startup warns that the address is not set", True, "AA_PUBLIC_URL is not set" in logs())
        stop()
        start("http://broker:8080")
        affected("http://broker:8080")
        stop()
    finally:
        stop()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("P21_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
