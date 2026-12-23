"""Live test: removing an app also stops its agents.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/removed-app-stops-agents/live.py container|binary

Starts its own broker (project row75agents, port 18175) and its own outside service
(port 18177), writes evidence/<mode>.md and stops what it started.
REMOVEDAGENTS_OLD_BROKER (binary mode) names a broker built before the fix, to check
agents that signed up before an upgrade. No token, key or secret is written.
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
PORT, SERVICE_PORT = 18175, 18177
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
WORK = Path(tempfile.mkdtemp(prefix="removedagents-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row75agents"
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT}
COMPOSE = ["docker", "compose", "-p", PROJECT]
OLD = os.environ.get("REMOVEDAGENTS_OLD_BROKER") if MODE == "binary" else None
OUT, RESULTS, PROC = [], [], None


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


# ---- the broker -----------------------------------------------------------

def call(url, body=None, headers=None, method="POST"):
    req = urllib.request.Request(url, method=method, data=None if body is None else json.dumps(body).encode(),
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
        PROC = subprocess.Popen([binary], env=env, stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
    for _ in range(60):
        try:
            if call(BROKER + "/v1/health", method="GET")[0] == 200:
                return
        except OSError:
            pass
        time.sleep(0.5)
    raise SystemExit("broker did not start")


def stop():
    if MODE == "container":
        subprocess.run([*COMPOSE, "stop", "broker"], env=ENV, capture_output=True)
    elif PROC:
        PROC.terminate()
        PROC.wait(timeout=20)


# ---- the outside service --------------------------------------------------

class Service(BaseHTTPRequestHandler):
    """A company's data service. It knows nothing about agents or apps: it asks the broker."""

    def do_GET(self):
        token = self.headers.get("Authorization", "").removeprefix("DPoP ")
        _, answer = call(BROKER + "/v1/token/validate", {"token": token, "proof": self.headers.get("DPoP", ""),
                                                         "method": "GET", "url": SERVICE + self.path})
        good = answer.get("valid") is True
        body = json.dumps({"app": answer["claims"].get("app_id", "(not named)")} if good else {}).encode()
        self.send_response(200 if good else 401)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


# ---- the people -----------------------------------------------------------

def awrit(*args, as_json=True):
    """The operator's tool. Returns what it wrote to stdout and to stderr."""
    done = subprocess.run(["./bin/awrit", *args, *(["--json"] if as_json else [])], env=ENV, text=True,
                          capture_output=True, check=True)
    return done.stdout, done.stderr


def app(name):
    reg = json.loads(awrit("app", "register", "--name", f"{name}-{RUN}", "--scopes", "read:data:*")[0])
    _, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    return {"id": reg["app_id"], "token": auth.get("access_token", "")}


class Agent:
    def __init__(self, owner, task):
        self.key = WORK / f"{secrets.token_hex(4)}.key"
        _, lt = call(BROKER + "/v1/app/launch-tokens",
                     {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": 300, "orch_id": "ops",
                      "task_id": f"{task}-{RUN}"}, {"Authorization": f"Bearer {owner['token']}"})
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        self.status, reg = call(BROKER + "/v1/register", {"launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"],
                                                          **sig, "requested_scope": ["read:data:*"]})
        self.id, self.token = reg.get("agent_id", ""), reg.get("access_token", "")

    def send(self, method, url, body=None, token=None):
        """Any call an agent makes carries its token and a fresh signature made with its own key."""
        token = token or self.token
        f = WORK / f"{secrets.token_hex(4)}.token"
        f.write_text(token)
        f.chmod(0o600)
        proof = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", method, url, str(f)], text=True).strip()
        f.unlink()
        return call(url, body, {"Authorization": f"DPoP {token}", "DPoP": proof}, method)

    def served(self, token=None):
        status, body = self.send("GET", SERVICE + "/data", token=token)
        return f"served, app {body['app']}" if status == 200 else "refused" if status == 401 else f"HTTP {status}"

    def renew(self, token=None):
        status, body = self.send("POST", BROKER + "/v1/token/renew", token=token)
        if status == 200:
            self.token = body["access_token"]
        return status

    def hand_on(self, to, token=None):
        status, body = self.send("POST", BROKER + "/v1/delegate", {"delegate_to": to.id, "scope": ["read:data:*"], "ttl": 280}, token)
        return status, body.get("access_token", "")


def jti(token):
    part = token.split(".")[1]
    return json.loads(base64.urlsafe_b64decode(part + "=" * (-len(part) % 4)))["jti"]


# ---- the stories ----------------------------------------------------------

def before_upgrade():
    table("A8 [ACCEPTANCE], first half: an agent signs up on the earlier version", "Operator, an app and its agent",
          "People upgrade a running system. They must know what the new version does not reach.")
    early = app("early")
    agent = Agent(early, "early")
    check("agent signs up on the earlier version", 200, agent.status)
    check("outside service serves it; the token names no app", "served, app (not named)", agent.served())
    stop()
    start(restart=True)
    return early, agent


def after_upgrade(early, agent):
    table("A8 [ACCEPTANCE], second half: after the upgrade", "Operator, then that agent",
          "This is the known limit. The operator needs the other way to stop such an agent.")
    awrit("app", "remove", "--id", early["id"])
    check("app removed; its early agent is still served (known limit)", "served, app (not named)", agent.served())
    awrit("revoke", "--level", "agent", "--target", agent.id)
    check("operator cancels the agent by its ID; it is refused", "refused", agent.served())


def stories():
    table("A1 [PRECONDITION]: three apps with agents", "Operator, three apps and their agents",
          "Nothing below means anything unless everyone really works first.")
    leaving, staying, later = app("leaving"), app("staying"), app("later")
    first, second, third = (Agent(leaving, f"leaving{i}") for i in (1, 2, 3))
    other, other_peer = Agent(staying, "staying1"), Agent(staying, "staying2")
    waiting = Agent(later, "later")
    check("the three apps sign in", True, all(a["token"] for a in (leaving, staying, later)))
    check("agents signed up, of six", 6, sum(a.status == 200 for a in (first, second, third, other, other_peer, waiting)))

    table("A2 [ACCEPTANCE]: before removal", "Agents of the app that will be removed, and an outside service",
          "If these were not working, refusing them later would prove nothing.")
    check("first agent renews", 200, first.renew())
    status, handed = first.hand_on(second)
    check("first agent hands access to the second", 200, status)
    status, handed_twice = second.hand_on(third, token=handed)
    check("second agent hands that access to the third", 200, status)
    holders = [("first agent, renewed token", first, None), ("second agent, handed-on token", second, handed),
               ("third agent, token handed on twice", third, handed_twice)]
    for label, agent, token in holders:
        check(f"outside service serves it and sees the app: {label}", f"served, app {leaving['id']}", agent.served(token))
    check("outside service serves the other app's agent", f"served, app {staying['id']}", other.served())

    table("A3 [ACCEPTANCE]: the operator removes the app", "Operator, then the app's agents",
          "An app is removed when it is no longer trusted. Agents that carry on would still be inside.")
    out, note = awrit("app", "remove", "--id", leaving["id"], as_json=False)
    check("awrit reports it inactive and says its agents are stopped", True, "inactive" in out and "agents are stopped" in note)

    def all_refused():
        for label, agent, token in holders:
            check(f"outside service refuses: {label}", "refused", agent.served(token))
            check(f"cannot renew: {label}", 401, agent.renew(token))
            check(f"cannot hand access on: {label}", 401, agent.hand_on(other, token)[0])
        check("outside service refuses: second agent, its own token", "refused", second.served())

    all_refused()

    table("A4 [ACCEPTANCE]: everyone else carries on", "The other app and its agents", "Removing one customer must not hurt another.")
    check("outside service serves the other app's agent", f"served, app {staying['id']}", other.served())
    check("it renews", 200, other.renew())
    status, other_handed = other.hand_on(other_peer)
    check("it hands access on", 200, status)
    check("outside service serves the agent it handed to", f"served, app {staying['id']}", other_peer.served(other_handed))

    stop()
    start(restart=True)
    table("A5 [ACCEPTANCE]: after a broker restart", "The removed app's agents; the other app's agent",
          "The broker forgets which agents it knew when it restarts. That must not let these back in.")
    all_refused()
    check("outside service serves the other app's agent", f"served, app {staying['id']}", other.served())
    check("it renews", 200, other.renew())

    table("A6 [ACCEPTANCE]: removed after the restart", "Operator; an agent that signed up before the restart",
          "The broker no longer has this agent on its list, and must stop it anyway.")
    check("outside service still serves it after the restart", f"served, app {later['id']}", waiting.served())
    awrit("app", "remove", "--id", later["id"])
    check("app removed; outside service refuses it", "refused", waiting.served())
    check("it cannot renew", 401, waiting.renew())

    table("A7 [ACCEPTANCE]: cancelling one token", "Operator; two agents of a working app",
          "Someone in a hurry may cancel one token and believe everything is stopped.")
    giver, taker = Agent(staying, "giver"), Agent(staying, "taker")
    _, passed_on = giver.hand_on(taker)
    out, note = awrit("revoke", "--level", "token", "--target", jti(giver.token), as_json=False)
    check("that token is refused", "refused", giver.served())
    check("the token handed on from it still works", f"served, app {staying['id']}", taker.served(passed_on))
    check("the reminder is printed", True, "Only this one token" in note)
    check("it is kept out of the result that scripts read", True, "Only this one token" not in out)
    machine, machine_note = awrit("revoke", "--level", "token", "--target", jti(giver.token))
    check("with --json: the output is only JSON, no reminder", True, json.loads(machine)["revoked"] and machine_note == "")
    _, agent_note = awrit("revoke", "--level", "agent", "--target", giver.id, as_json=False)
    check("--level agent prints no reminder", True, agent_note == "")
    check("and stops what was handed on", "refused", taker.served(passed_on))
    say(f"\nWhat the operator sees after a token cancel:\n\n```\n{note.strip()}\n```")

    table("A9 [ACCEPTANCE]: the record", "Operator", "After an incident someone will ask who was stopped and who kept trying.")
    log = lambda *a: json.loads(awrit("audit", "events", "--limit", "1000", *a)[0])["events"]
    removed = [e for e in log("--event-type", "token_revoked") if f"app:{leaving['id']}" in e["detail"]]
    check("the removal is recorded once, with the cancel it saved", "success", ", ".join(e["outcome"] for e in removed))
    tried = log("--event-type", "token_revoked_access", "--agent-id", first.id)
    check("the first agent's refused tries, all under its own name", "2 renew, 2 delegate",
          f"{sum(e['resource'] == '/v1/token/renew' for e in tried)} renew, {sum(e['resource'] == '/v1/delegate' for e in tried)} delegate")
    check("every one of them is recorded as denied", True, bool(tried) and all(e["outcome"] == "denied" for e in tried))
    say("\n```")
    for e in removed + tried[:1]:
        say(f"{e['event_type']} [{e['outcome']}] {e['detail']}")
    say("```")


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# Removing an app also stops its agents: live test, {MODE} mode\n")
    say("**Who:** an operator, three applications and their agents, and an outside data service.  ")
    say("**What:** the operator removes an application. Its agents, and any agent they passed access to, must be shut out at once.  ")
    say("**Why:** an application is removed when it is no longer trusted. If its agents carried on, someone we just shut out would still be reading data.  ")
    say(f"**How to run:** `uv run --no-project tests/removed-app-stops-agents/live.py {MODE}`  ")
    say("**Expected:** the removed app's agents are refused everywhere, also after a restart, and nobody else notices. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes and 401 its code for refused.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    service = ThreadingHTTPServer(("127.0.0.1", SERVICE_PORT), Service)
    threading.Thread(target=service.serve_forever, daemon=True).start()
    try:
        start(**({"binary": OLD} if OLD else {}))
        early = before_upgrade() if OLD else None
        stories()
        if early:
            after_upgrade(*early)
    finally:
        stop()
        service.shutdown()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("REMOVEDAGENTS_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
