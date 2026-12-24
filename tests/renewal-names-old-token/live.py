"""Live test: the audit log names the token each renewal replaced.

Usage (repo root; ./bin/broker, ./bin/awrit and ./bin/edsign built):
    uv run --no-project tests/renewal-names-old-token/live.py container|binary

Starts its own broker (project row19renew, port 18219) and its own outside service
(port 18220), writes evidence/<mode>.md and stops what it started. The stopped
container is left in place. Serial numbers are written, tokens and keys are not.
"""
import base64
import json
import os
import re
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
PORT, SERVICE_PORT = 18219, 18220
BROKER = f"http://127.0.0.1:{PORT}"
SERVICE = f"http://127.0.0.1:{SERVICE_PORT}"
RENEW = BROKER + "/v1/token/renew"
WORK = Path(tempfile.mkdtemp(prefix="renewnames-"))
RUN = secrets.token_hex(3)  # a container keeps its database, so each run needs its own names
SECRET = secrets.token_urlsafe(32)
PROJECT = "row19renew"
SESSION = 300  # seconds an agent may keep renewing after sign-up
ENV = {**os.environ, "AA_ADMIN_SECRET": SECRET, "AACTL_ADMIN_SECRET": SECRET, "AACTL_BROKER_URL": BROKER,
       "AA_HOST_PORT": str(PORT), "AA_PUBLIC_URL": BROKER, "COMPOSE_PROJECT_NAME": PROJECT,
       "AA_MAX_SESSION_TTL": str(SESSION)}
COMPOSE = ["docker", "compose", "-p", PROJECT]
OUT, RESULTS, TOKENS, PROC = [], [], [], None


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


def show(lines):
    say("\n```")
    for line in lines:
        say(line)
    say("```")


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
        answer = json.loads(raw)
    except ValueError:
        answer = {}
    if isinstance(answer, dict) and answer.get("access_token"):
        TOKENS.append(answer["access_token"])
    return status, answer


def start(restart=False):
    global PROC
    if MODE == "container":
        how = ["start", "broker"] if restart else ["up", "-d", "--build", "--force-recreate", "broker"]
        subprocess.run([*COMPOSE, *how], env=ENV, check=True, capture_output=True)
    else:
        env = {**ENV, "AA_PORT": str(PORT), "AA_DB_PATH": str(WORK / "data.db"),
               "AA_SIGNING_KEY_PATH": str(WORK / "signing.key")}
        PROC = subprocess.Popen(["./bin/broker"], env=env, stdout=open(WORK / "broker.log", "a"), stderr=subprocess.STDOUT)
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

NOTED = []  # serial numbers of the tokens the service served, in order


class Service(BaseHTTPRequestHandler):
    """A company's data service. It asks the broker about each token and notes its serial number."""

    def do_GET(self):
        token = self.headers.get("Authorization", "").removeprefix("DPoP ")
        _, answer = call(BROKER + "/v1/token/validate", {"token": token, "proof": self.headers.get("DPoP", ""),
                                                         "method": "GET", "url": SERVICE + self.path})
        good = answer.get("valid") is True
        if good:
            NOTED.append(answer["claims"]["jti"])
        self.send_response(200 if good else 401)
        self.send_header("Content-Length", "0")
        self.end_headers()

    def log_message(self, *args):
        pass


# ---- the people -----------------------------------------------------------

def awrit(*args):
    """The operator's tool, asked for output that a script can read."""
    done = subprocess.run(["./bin/awrit", *args, "--json"], env=ENV, text=True, capture_output=True, check=True)
    return json.loads(done.stdout)


def log(*args):
    return awrit("audit", "events", "--limit", "1000", *args)["events"]


def part(n, token):
    raw = token.split(".")[n]
    return json.loads(base64.urlsafe_b64decode(raw + "=" * (-len(raw) % 4)))


def serial(token):
    """The holder of a token can read its serial number; it is written inside."""
    return part(1, token)["jti"]


class Agent:
    def __init__(self, app_token, ttl=120):
        self.key = WORK / f"{secrets.token_hex(4)}.key"
        _, lt = call(BROKER + "/v1/app/launch-tokens",
                     {"agent_name": "worker", "allowed_scope": ["read:data:*"], "max_ttl": ttl, "orch_id": "reset-password",
                      "task_id": f"rotate-secrets-{RUN}"}, {"Authorization": f"Bearer {app_token}"})
        _, ch = call(BROKER + "/v1/challenge", method="GET")
        sig = json.loads(subprocess.check_output(["./bin/edsign", "-key", str(self.key), ch["nonce"]]))
        self.status, reg = call(BROKER + "/v1/register", {"launch_token": lt.get("launch_token", ""), "nonce": ch["nonce"],
                                                          **sig, "requested_scope": ["read:data:*"]})
        self.id, self.token = reg.get("agent_id", ""), reg.get("access_token", "")
        self.held = [serial(self.token)] if self.token else []

    def proof(self, method, url, token):
        """A fresh signature for this one call, made with the agent's own key."""
        f = WORK / f"{secrets.token_hex(4)}.token"
        f.write_text(token)
        f.chmod(0o600)
        made = subprocess.check_output(["./bin/edsign", "-key", str(self.key), "-proof", method, url, str(f)], text=True).strip()
        f.unlink()
        return made

    def send(self, method, url, body=None, token=None):
        token = token or self.token
        return call(url, body, {"Authorization": f"DPoP {token}", "DPoP": self.proof(method, url, token)}, method)

    def served(self):
        return {200: "served", 401: "refused"}.get(self.send("GET", SERVICE + "/data")[0])

    def renew(self):
        status, body = self.send("POST", RENEW)
        if status == 200:
            self.token = body["access_token"]
            self.held.append(serial(self.token))
        return status, body


def history(agent_id):
    """What the operator does: start at sign-up, then go from each token to the one that replaced it."""
    first, replaced_by = [], {}
    for e in log("--agent-id", agent_id):
        found = dict(re.findall(r"\b(jti|new_jti|old_jti)=([0-9a-f]+)", e["detail"]))
        if e["event_type"] == "token_issued":
            first.append(found["jti"])
        elif e["event_type"] == "token_renewed":
            replaced_by[found.get("old_jti", "not named")] = found["new_jti"]
    chain = first[:1]
    while chain and chain[-1] in replaced_by:
        chain.append(replaced_by.pop(chain[-1]))
    return chain, len(first), len(replaced_by)


# ---- the stories ----------------------------------------------------------

def follow(name, agent):
    chain, signups, left_over = history(agent.id)
    check(f"{name}: sign-ups found", 1, signups)
    check(f"{name}: tokens reached, from sign-up to now", len(agent.held), len(chain))
    check(f"{name}: they are the agent's tokens, in order", True, chain == agent.held)
    check(f"{name}: renewals that fit nowhere", 0, left_over)


def stories():
    table("T1 [PRECONDITION]: two agents at work on one task", "Operator, an app and its agents, an outside service",
          "Nothing below means anything unless everyone really works first.")
    check("the broker is healthy", 200, call(BROKER + "/v1/health", method="GET")[0])
    reg = awrit("app", "register", "--name", f"secret-reports-{RUN}", "--scopes", "read:data:*")
    status, auth = call(BROKER + "/v1/app/auth", {"client_id": reg["client_id"], "client_secret": reg["client_secret"]})
    check("the app signs in", 200, status)
    app_token = auth.get("access_token", "")
    ann, bob = Agent(app_token), Agent(app_token)
    check("both agents sign up", [200, 200], [ann.status, bob.status])
    check("the outside service serves both", ["served", "served"], [ann.served(), bob.served()])

    table("T2 [ACCEPTANCE]: the agents work and renew", "Two agents, an outside service",
          "Agents must not notice the change. Only the operator's log says more.")
    replaced = ann.token
    for name, agent in (("ann", ann), ("bob", bob), ("ann", ann), ("bob", bob), ("ann", ann)):
        status, body = agent.renew()
        check(f"{name} renews; the answer holds", [200, ["access_token", "expires_in"]], [status, sorted(body)])
        check(f"the outside service serves {name}'s new token", "served", agent.served())

    table("T3 [ACCEPTANCE]: from sign-up to the newest token", "Operator, with awrit only",
          "After an incident someone asks what one agent did. If its tokens cannot be linked, nobody can say.")
    follow("ann", ann)
    follow("bob", bob)
    show(f"{e['event_type']} [{e['outcome']}] {e['detail']}" for e in log("--agent-id", ann.id)
         if e["event_type"] in ("token_issued", "token_renewed"))

    table("T4 [ACCEPTANCE]: a serial number from someone else's log", "Outside service, then the operator",
          "The service knows only serial numbers. The operator must be able to say whose they were.")
    chains = {"ann": history(ann.id)[0], "bob": history(bob.id)[0]}
    owners = [[name for name, chain in chains.items() if jti in chain] for jti in NOTED]
    check("serial numbers the service noted", 7, len(NOTED))
    check("whose they were, in the order the service saw them",
          "ann, bob, ann, bob, ann, bob, ann", ", ".join("/".join(o) or "nobody" for o in owners))
    check("ann's are in the order of the log", chains["ann"], [j for j in NOTED if j in chains["ann"]])

    table("T5 [ACCEPTANCE]: refused renewals", "People who should not renew, then the operator",
          "A refused renewal can be the first sign of a copied token. The operator needs to know which token was copied.")
    _, lent = bob.send("POST", BROKER + "/v1/delegate", {"delegate_to": ann.id, "scope": ["read:data:*"], "ttl": 60})
    short = Agent(app_token, ttl=SESSION)  # its first token already lasts until the session ends
    now, stranger = ann.token, bob
    dpop = lambda token, signer: {"Authorization": f"DPoP {token}", "DPoP": signer.proof("POST", RENEW, token)}
    app_id = f"app:{reg['app_id']}"  # how the log names an app
    tries = [
        ("no signature", ann, now, {"Authorization": f"DPoP {now}"}, 401, "key_proof_failed"),
        ("a stranger's signature", ann, now, dpop(now, stranger), 401, "key_proof_failed"),
        ("a token that was already replaced", ann, replaced, dpop(replaced, ann), 401, "token_revoked_access"),
        ("presented the wrong way", ann, now, {"Authorization": f"Bearer {now}"}, 401, "token_auth_failed"),
        ("a token lent by another agent", ann, lent["access_token"], dpop(lent["access_token"], ann), 403, "token_renewal_failed"),
        ("the app's own token", app_id, app_token, {"Authorization": f"Bearer {app_token}"}, 403, "token_renewal_failed"),
        ("a session at its end", short, short.token, dpop(short.token, short), 403, "token_renewal_failed"),
    ]
    refusals = []
    for label, agent, token, headers, want_status, want_event in tries:
        owner = getattr(agent, "id", agent)
        before = {e["id"] for e in log("--agent-id", owner)}
        status, _ = call(RENEW, headers=headers)
        new = [e for e in log("--agent-id", owner) if e["id"] not in before]
        check(f"{label}: refused, and recorded once as", [want_status, [want_event]], [status, [e["event_type"] for e in new]])
        check(f"{label}: the log names the token that was tried", True,
              [re.findall(r"\bjti=(\S+)", e["detail"]) for e in new] == [[serial(token)]])
        check(f"{label}: parts of the entry that are hidden", 0, sum("REDACTED" in e["detail"] for e in new))
        refusals += new
    show(f"{e['event_type']} [{e['outcome']}] {e['detail']}" for e in refusals)

    table("T6 [ACCEPTANCE]: a made-up serial number", "Someone who altered a token, then the operator",
          "If the log repeated what a forger wrote, a forger could point the blame at another agent.")
    head, _, sig = now.split(".")
    altered = json.dumps({**part(1, now), "jti": bob.held[-1], "sub": bob.id}).encode()
    forged = f"{head}.{base64.urlsafe_b64encode(altered).decode().rstrip('=')}.{sig}"
    TOKENS.append(forged)
    before = {e["id"] for e in log()}
    check("the altered token is refused", 401, call(RENEW, headers=dpop(forged, bob))[0])
    new = [e for e in log() if e["id"] not in before and e["event_type"] != "admin_auth"]
    check("recorded once as", ["token_auth_failed"], [e["event_type"] for e in new])
    check("the made-up serial number is in the entry", False, any(bob.held[-1] in e["detail"] for e in new))
    check("bob is blamed for it", False, any(e.get("agent_id") == bob.id for e in new))

    stop()
    start(restart=True)
    table("T7 [ACCEPTANCE]: after a broker restart", "An agent, then the operator",
          "Brokers get restarted. The history must not break in two.")
    check("ann renews", 200, ann.renew()[0])
    check("the outside service serves the new token", "served", ann.served())
    follow("ann", ann)

    table("T8 [ACCEPTANCE]: no tokens in the log", "Operator",
          "The log is read by many people. A token in it would work for any of them.")
    text = json.dumps(log())
    # The app's, three from sign-ups, six from renewals, one lent, one altered.
    check("tokens used in this test", 12, len(TOKENS))
    check("tokens found in the log", 0, sum(t in text or t.split(".")[2] in text for t in TOKENS))


def main():
    commit = subprocess.check_output(["git", "rev-parse", "--short", "HEAD"], text=True).strip()
    say(f"# A renewal names the token it replaced: live test, {MODE} mode\n")
    say("**Who:** an operator, an application with two agents, and an outside data service.  ")
    say("**What:** an agent swaps its token for a new one every few minutes. Every token has a serial number, which identifies it but does not work as one. The log now says which token each new one replaced, and which token was tried when a renewal is refused.  ")
    say("The app, its task and the group it runs in have names such as `secret-reports` and `rotate-secrets`. The log hides text after such words, and must not hide a token's serial number because of a name.  ")
    say("**Why:** without this link, an operator who finds a token's serial number after a theft cannot tell which of an agent's many tokens it was, or what was done before and after with the others.  ")
    say(f"**How to run:** `uv run --no-project tests/renewal-names-old-token/live.py {MODE}`  ")
    say("**Expected:** using `awrit audit events` only, the operator gets from each agent's sign-up to the token it holds now, places every serial number the outside service noted, and sees which token each refused renewal used. Every row PASS.  ")
    say("In the tables, 200 is the broker's code for yes, 401 for refused and 403 for not allowed.  ")
    say(f"Run {time.strftime('%Y-%m-%d %H:%M')} at commit {commit}.")
    service = ThreadingHTTPServer(("127.0.0.1", SERVICE_PORT), Service)
    threading.Thread(target=service.serve_forever, daemon=True).start()
    try:
        start()
        stories()
    finally:
        stop()
        service.shutdown()
    say(f"\n**Result: {sum(RESULTS)} of {len(RESULTS)} passed.**")
    out = Path(os.environ.get("RENEWNAMES_EVIDENCE_DIR") or HERE / "evidence")
    out.mkdir(parents=True, exist_ok=True)
    (out / f"{MODE}.md").write_text("\n".join(OUT) + "\n")
    sys.exit(0 if all(RESULTS) else 1)


main()
