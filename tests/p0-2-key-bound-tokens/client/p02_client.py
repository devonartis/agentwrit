# /// script
# requires-python = ">=3.10"
# dependencies = ["httpx>=0.27,<1", "cryptography>=42"]
# ///
"""P0-2 test-and-demo program: an agent that keeps its key and proves it.

What this is
    A small local program that behaves like the AgentWrit SDK would after the P0-2 fix: an
    agent makes an Ed25519 key, registers with it, KEEPS it, and signs a fresh "proof"
    (RFC 9449 DPoP format, Ed25519) on every renew, release and delegate. It also plays the
    app that invites agents, a thief holding a copied token, an old-style caller that only
    sends the token (what today's published SDK does), and an outside service that accepts
    agent tokens. The acceptance stories in ../user-stories.md drive it, one command per step.

What this is not
    Not the published SDK (that fix comes later, owner 16 Dec: "I'll hold the SDK"). It proves
    the broker behaves; it does not prove the SDK will. It does not check proofs itself: the
    broker does (plan section 1b). The outside service here trusts validate and does not ask
    for proofs (that is P2-1, out of scope).

Secrets (owner rules)
    - App credentials come only from the environment (P02_CLIENT_ID / P02_CLIENT_SECRET, and
      P02_PREV_* for the demo's "before" broker). They are never written to any file.
    - Tokens, proofs and keys are printed only as their first 10 characters and length. Keys are
      otherwise shown only as their public fingerprint (RFC 7638 thumbprint).
    - The work folder (P02_CLIENT_WORK or --work, required: there is no default, so nothing can
      land in the repo folder by accident) holds keys, tokens and saved proofs, every file
      mode 600, so the stories can run one command per shell. It is outside the repo.
    - Every secret value the program ever holds is also appended to secrets-seen.jsonl in the
      work folder, so `scan` can look for exact values in evidence, logs and audit exports and
      report counts only.

Output
    One block per step: what was done, what was sent, the answer, each check with MATCH or
    MISMATCH. Last line: "RESULT: all N checks matched" or "RESULT: K of N checks did not
    match". Exit 0 when everything matched, 1 otherwise, 2 for a usage error.

Stories: ../user-stories.md. Proof format: RFC 9449 with Ed25519 (docs/api.md, renew / release /
delegate). Start the demo: README.md in this folder.
"""

from __future__ import annotations

import argparse
import base64
import hashlib
import json
import os
import platform
import re
import secrets
import sys
import threading
import time
from dataclasses import asdict, dataclass, field
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any, Callable
from urllib.parse import urlsplit

import cryptography
import httpx
from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey

# ------------------------------------------------------------------------------------ constants

# The three routes P0-2 protects, and the path each proof must name (contract 1b, check 8:
# the broker compares the path only, so host and port in htu do not matter, D7).
ROUTES: dict[str, str] = {
    "renew": "/v1/token/renew",
    "release": "/v1/token/release",
    "delegate": "/v1/delegate",
}

# The fixed refusal every proof failure gets (contract 1d). The program checks it exactly so a
# drift in wording shows up as MISMATCH in the evidence.
KEY_PROOF_CODE = "invalid_key_proof"
KEY_PROOF_DETAIL = "proof of the agent's key is missing or invalid"
KEY_PROOF_CHALLENGE = 'DPoP error="invalid_dpop_proof"'
# Renewing an agent token issued before the upgrade (no cnf) is refused this way (1c step 3, D4).
UNBOUND_RENEW_DETAIL = "token renewal failed"

# RFC 8037 appendix A: the standard Ed25519 test key and its RFC 7638 thumbprint (A.3). The
# plan's test vector (1a); check --offline proves our fingerprint code matches the broker's.
RFC8037_D = "nWGxne_9WmC6hEr0kuwsxERJxWl7MmkZcDusAxyuf2A"
RFC8037_X = "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo"
RFC8037_THUMBPRINT = "kPrK_qmxVWaYVA9wwBF6Iuo3vVzz7TxHCTwXBygrS4k"

PROOF_FAULTS = ("typ", "alg-none", "no-ath", "method-get", "other-content", "registration-signature")
ORCH_ID = "p02-test"
HTTP_TIMEOUT = 15.0


class UsageError(Exception):
    """A mistake in how the program was called, or state it needs is missing (exit 2)."""


# ------------------------------------------------------------------------------------ helpers


def b64url(data: bytes) -> str:
    """base64url without padding, as JOSE (JWS, JWK) uses it."""
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode("ascii")


def b64url_decode(text: str) -> bytes:
    return base64.urlsafe_b64decode(text + "=" * (-len(text) % 4))


def short(value: str | None) -> str:
    """The only way a token, proof or key is ever shown: 10 characters and the length."""
    if not value:
        return "(none)"
    return f"{value[:10]}…({len(value)} chars)"


def compact_json(obj: Any) -> bytes:
    return json.dumps(obj, separators=(",", ":")).encode("utf-8")


def thumbprint(x: str) -> str:
    """RFC 7638 thumbprint of an Ed25519 public key given as its base64url x.

    Members in lexicographic order, no whitespace: the same bytes the broker hashes in
    token.Thumbprint (plan 1a). This is the "fingerprint" the token's cnf.jkt must equal."""
    canonical = '{"crv":"Ed25519","kty":"OKP","x":"' + x + '"}'
    return b64url(hashlib.sha256(canonical.encode("ascii")).digest())


def jwt_claims(token: str) -> dict[str, Any]:
    """Reads a JWT's payload WITHOUT checking its signature.

    Only for comparing what the broker put in tokens we already hold (old vs new on renew, cnf
    right after registration). Anything that decides trust goes through validate instead."""
    try:
        return json.loads(b64url_decode(token.split(".")[1]))
    except (IndexError, ValueError):
        return {}


def cnf_jkt(claims: dict[str, Any] | None) -> str | None:
    if not claims:
        return None
    cnf = claims.get("cnf")
    if isinstance(cnf, dict) and isinstance(cnf.get("jkt"), str):
        return cnf["jkt"]
    return None


def scope_covers(granted: list[str], required: str) -> bool:
    """action:resource:identifier, "*" in a granted part matches anything (docs/api.md scopes)."""
    req = required.split(":")
    for g in granted:
        parts = g.split(":")
        if len(parts) == len(req) and all(p == "*" or p == r for p, r in zip(parts, req)):
            return True
    return False


def safe_segment(name: str) -> str:
    """SPIFFE path segments allow letters, digits, '.', '-' and '_' only."""
    return re.sub(r"[^A-Za-z0-9._-]", "-", name) or "agent"


def write_private(path: Path, text: str) -> None:
    """Writes a file only its owner can read (keys and tokens live in these)."""
    path.parent.mkdir(parents=True, exist_ok=True, mode=0o700)
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        f.write(text)
    os.chmod(path, 0o600)


# ------------------------------------------------------------------------------------ keys and proofs


@dataclass
class AgentKey:
    """An Ed25519 key the program keeps, as the fixed SDK must (today's SDK throws it away)."""

    name: str
    private: Ed25519PrivateKey
    registration_signature: str | None = None  # std base64, kept for the fault:registration-signature test

    @classmethod
    def generate(cls, name: str) -> AgentKey:
        return cls(name, Ed25519PrivateKey.generate())

    @property
    def raw_public(self) -> bytes:
        return self.private.public_key().public_bytes(
            serialization.Encoding.Raw, serialization.PublicFormat.Raw
        )

    @property
    def seed(self) -> bytes:
        return self.private.private_bytes(
            serialization.Encoding.Raw, serialization.PrivateFormat.Raw, serialization.NoEncryption()
        )

    @property
    def x(self) -> str:
        return b64url(self.raw_public)

    @property
    def fingerprint(self) -> str:
        return thumbprint(self.x)

    def to_json(self) -> str:
        return json.dumps(
            {"name": self.name, "seed": b64url(self.seed), "x": self.x,
             "registration_signature": self.registration_signature},
            indent=1,
        )

    @classmethod
    def from_json(cls, text: str) -> AgentKey:
        data = json.loads(text)
        priv = Ed25519PrivateKey.from_private_bytes(b64url_decode(data["seed"]))
        return cls(data["name"], priv, data.get("registration_signature"))


def make_proof(
    key: AgentKey,
    method: str,
    htu: str,
    token: str,
    *,
    fault: str | None = None,
    iat: int | None = None,
) -> str:
    """Builds the proof the broker asks for (plan 1b): a compact JWS signed by the agent's key.

    header  {"typ":"dpop+jwt","alg":"EdDSA","jwk":{"kty":"OKP","crv":"Ed25519","x":…}}
    payload {"jti","htm","htu","iat","ath"}, ath = base64url SHA-256 of the exact token string.
    A new random jti each time: the broker refuses a jti it has seen (check 11), so a proof is
    good for one request only.

    `fault` bends exactly one thing, for the Security Reviewer's story P02-S13; everything else
    stays correct and signed with the agent's own key, so a refusal can only come from that one
    fault. registration-signature is handled by the caller (it is not a JWS at all)."""
    header: dict[str, Any] = {
        "typ": "dpop+jwt",
        "alg": "EdDSA",
        "jwk": {"kty": "OKP", "crv": "Ed25519", "x": key.x},
    }
    payload: dict[str, Any] = {
        "jti": secrets.token_urlsafe(24),
        "htm": method,
        "htu": htu,
        "iat": int(time.time()) if iat is None else iat,
        "ath": b64url(hashlib.sha256(token.encode("ascii")).digest()),
    }
    if fault == "typ":
        header["typ"] = "JWT"
    elif fault == "alg-none":
        header["alg"] = "none"
    elif fault == "no-ath":
        del payload["ath"]
    elif fault == "method-get":
        payload["htm"] = "GET"
    signing_input = f"{b64url(compact_json(header))}.{b64url(compact_json(payload))}"
    if fault == "alg-none":
        return signing_input + "."  # "alg none": no signature at all
    if fault == "other-content":
        # A real signature by the right key, but over different content (another jti), then
        # attached to this payload: only a broker that really verifies the signature notices.
        other = dict(payload, jti=secrets.token_urlsafe(24))
        other_input = f"{b64url(compact_json(header))}.{b64url(compact_json(other))}"
        return signing_input + "." + b64url(key.private.sign(other_input.encode("ascii")))
    return signing_input + "." + b64url(key.private.sign(signing_input.encode("ascii")))


# ------------------------------------------------------------------------------------ work folder


@dataclass
class Holding:
    """A token the program holds, and the name of the key that goes with it.

    For a registered agent the key is its own. For a delegated token it is the RECEIVING agent's
    key (D5): the broker names the receiver's key in cnf, so only the receiver can act on it.
    A thief's copied token has a key name but no key file in the thief's folder."""

    name: str
    token: str
    key_name: str
    agent_id: str = ""
    delegated_from: str | None = None
    history: list[str] = field(default_factory=list)  # every earlier token, oldest first
    released: bool = False


class Workspace:
    """Files under the work folder, so state survives between one-command-per-shell steps."""

    def __init__(self, root: Path, app_cache: Path | None = None) -> None:
        self.root = root
        self.app_cache = app_cache or root
        root.mkdir(parents=True, exist_ok=True, mode=0o700)

    # keys
    def save_key(self, key: AgentKey) -> None:
        write_private(self.root / "keys" / f"{key.name}.json", key.to_json())
        self.remember("key", key.seed)

    def key(self, name: str) -> AgentKey | None:
        path = self.root / "keys" / f"{name}.json"
        return AgentKey.from_json(path.read_text()) if path.exists() else None

    # holdings
    def save_holding(self, h: Holding) -> None:
        write_private(self.root / "holdings" / f"{h.name}.json", json.dumps(asdict(h), indent=1))
        self.remember("token", h.token)

    def holding(self, name: str) -> Holding | None:
        path = self.root / "holdings" / f"{name}.json"
        return Holding(**json.loads(path.read_text())) if path.exists() else None

    def need_holding(self, name: str) -> Holding:
        h = self.holding(name)
        if h is None:
            raise UsageError(f"no holding named {name!r} in this work folder (run `agent {name}` first)")
        return h

    def holdings(self) -> list[Holding]:
        folder = self.root / "holdings"
        if not folder.exists():
            return []
        return [Holding(**json.loads(p.read_text())) for p in sorted(folder.glob("*.json"))]

    # saved proofs (as if captured off the wire, for the replay stories)
    def save_proof(self, label: str, route: str, proof: str, holding: str) -> None:
        write_private(
            self.root / "proofs" / f"{label}.json",
            json.dumps({"label": label, "route": route, "proof": proof, "holding": holding}),
        )

    def proof(self, label: str) -> dict[str, str]:
        path = self.root / "proofs" / f"{label}.json"
        if not path.exists():
            raise UsageError(f"no saved proof labelled {label!r}")
        return json.loads(path.read_text())

    # secrets ledger, read by `scan`
    def remember(self, kind: str, value: str | bytes) -> None:
        """Appends a secret value to secrets-seen.jsonl (mode 600). Keys are stored as their raw
        seed and searched for in every common encoding by scan."""
        if isinstance(value, bytes):
            value = b64url(value)
        if not value:
            return
        path = self.root / "secrets-seen.jsonl"
        fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_APPEND, 0o600)
        with os.fdopen(fd, "a", encoding="utf-8") as f:
            f.write(json.dumps({"kind": kind, "value": value}) + "\n")

    def link(self, other: Path) -> None:
        """Records another work folder (a thief's, a demo run's) so scan reads its ledger too."""
        path = self.root / "linked-works.json"
        links = json.loads(path.read_text()) if path.exists() else []
        if str(other) not in links:
            links.append(str(other))
            write_private(path, json.dumps(links))

    def ledgers(self) -> list[Path]:
        roots = [self.root]
        path = self.root / "linked-works.json"
        if path.exists():
            roots += [Path(p) for p in json.loads(path.read_text())]
        return [r / "secrets-seen.jsonl" for r in roots if (r / "secrets-seen.jsonl").exists()]


# ------------------------------------------------------------------------------------ report


@dataclass
class Check:
    label: str
    expected: str
    got: str
    ok: bool


@dataclass
class Row:
    """One step: one request (or a small group) and what came back. The command line prints it;
    the demo page draws it. `tone` is how the page colours it:
      good    an honest agent did what it needed (green)
      refused a thief or old-style call was refused (red)
      hole    a thief got through: the broker before the fix (orange)
      locked  an honest agent was blocked or locked out
      info    setup or a reading"""

    section: str
    title: str
    actor: str
    tone: str = "info"
    sent: list[str] = field(default_factory=list)
    answer: str = ""
    notes: list[str] = field(default_factory=list)
    checks: list[Check] = field(default_factory=list)

    @property
    def ok(self) -> bool:
        return all(c.ok for c in self.checks)


class Reporter:
    def __init__(self, echo: bool = True) -> None:
        self.echo = echo
        self.rows: list[Row] = []
        self.section = ""

    def start(self, title: str, actor: str) -> Row:
        row = Row(self.section, title, actor)
        self.rows.append(row)
        return row

    def check(self, row: Row, label: str, expected: Any, got: Any, ok: bool | None = None) -> bool:
        exp, gt = str(expected), str(got)
        result = (exp == gt) if ok is None else ok
        row.checks.append(Check(label, exp, gt, result))
        return result

    def done(self, row: Row) -> None:
        if not self.echo:
            return
        print(f"== {row.title}  [{row.actor}]")
        for s in row.sent:
            print(f"   sent:    {s}")
        if row.answer:
            print(f"   answer:  {row.answer}")
        for n in row.notes:
            print(f"   note:    {n}")
        for c in row.checks:
            print(f"   check:   {c.label}: expected {c.expected}, got {c.got}: {'MATCH' if c.ok else 'MISMATCH'}")
        print()

    @property
    def totals(self) -> tuple[int, int]:
        checks = [c for r in self.rows for c in r.checks]
        return len(checks), sum(1 for c in checks if not c.ok)

    def result_line(self) -> str:
        total, failed = self.totals
        if failed == 0:
            return f"RESULT: all {total} checks matched"
        return f"RESULT: {failed} of {total} checks did not match"


# ------------------------------------------------------------------------------------ broker client


@dataclass
class Answer:
    status: int
    body: Any = None
    www_authenticate: str = ""

    @property
    def error_code(self) -> str:
        return self.body.get("error_code", "") if isinstance(self.body, dict) else ""

    @property
    def detail(self) -> str:
        return self.body.get("detail", "") if isinstance(self.body, dict) else ""

    @property
    def access_token(self) -> str | None:
        if isinstance(self.body, dict) and isinstance(self.body.get("access_token"), str):
            return self.body["access_token"]
        return None

    def describe(self) -> str:
        if self.status == 0:
            return "no answer (could not connect to the broker)"
        text = f"HTTP {self.status}"
        if self.error_code:
            text += f" {self.error_code}"
        if self.detail:
            text += f' "{self.detail}"'
        if self.access_token:
            text += f", new token {short(self.access_token)}"
        return text


class Broker:
    """The few broker calls the stories need (shapes as in docs/api.md). Like the Feb 2026
    demo's BrokerClient, much smaller, synchronous, and it never logs a token."""

    def __init__(self, url: str, client_id: str | None, client_secret: str | None, ws: Workspace | None) -> None:
        # ws is None only for calls that keep nothing (health, the demo's status probe).
        self.url = url.rstrip("/")
        self.client_id = client_id
        self.client_secret = client_secret
        self.ws = ws
        self.http = httpx.Client(timeout=HTTP_TIMEOUT)
        self._app_token: str | None = None

    def request(
        self,
        method: str,
        path: str,
        *,
        bearer: str | None = None,
        proof: str | None = None,
        body: Any = None,
    ) -> Answer:
        headers: dict[str, str] = {}
        if bearer is not None:
            # key-bound (agent) tokens travel as DPoP, app tokens as Bearer (P2-1)
            scheme = "DPoP" if cnf_jkt(jwt_claims(bearer)) else "Bearer"
            headers["Authorization"] = f"{scheme} {bearer}"
        if proof is not None:
            headers["DPoP"] = proof
        try:
            resp = self.http.request(method, self.url + path, headers=headers, json=body)
        except httpx.HTTPError:
            return Answer(0)
        try:
            data = resp.json() if resp.content else None
        except ValueError:
            data = None
        return Answer(resp.status_code, data, resp.headers.get("www-authenticate", ""))

    # -- app (plays the app that invites agents)

    def _cache_path(self) -> Path:
        if self.ws is None:
            raise UsageError("this call needs a work folder (--work or P02_CLIENT_WORK)")
        tag = hashlib.sha256(f"{self.url}|{self.client_id}".encode()).hexdigest()[:12]
        return self.ws.app_cache / f"app-token-{tag}.json"

    def app_token(self, force: bool = False) -> str:
        """The app's own token, reused while it lasts: app sign-in is limited to 10 a minute per
        app (docs/api.md), and each story step is a fresh process. Cached in the work folder
        (mode 600); the client secret itself is never written."""
        if not force and self._app_token:
            return self._app_token
        cache = self._cache_path()
        if not force and cache.exists():
            data = json.loads(cache.read_text())
            if data.get("exp", 0) - time.time() > 60:
                self._app_token = data["token"]
                return data["token"]
        if not self.client_id or not self.client_secret:
            raise UsageError("app credentials missing: set P02_CLIENT_ID and P02_CLIENT_SECRET (p02_app_register)")
        deadline = time.time() + 70
        while True:
            ans = self.request("POST", "/v1/app/auth",
                               body={"client_id": self.client_id, "client_secret": self.client_secret})
            if ans.status == 429 and time.time() < deadline:
                time.sleep(7)  # the limit refills about one sign-in every 6 seconds
                continue
            break
        if ans.status != 200 or not ans.access_token:
            raise RuntimeError(f"app sign-in failed: {ans.describe()}")
        token = ans.access_token
        self.ws.remember("token", token)
        write_private(cache, json.dumps({"token": token, "exp": time.time() + int(ans.body.get("expires_in", 0))}))
        self._app_token = token
        return token

    def launch_token(self, agent_name: str, scope: list[str], max_ttl: int) -> Answer:
        body = {"agent_name": agent_name, "orch_id": ORCH_ID, "task_id": safe_segment(agent_name),
                "allowed_scope": scope, "max_ttl": max_ttl}
        ans = self.request("POST", "/v1/app/launch-tokens", bearer=self.app_token(), body=body)
        if ans.status == 401:  # cached app token no longer accepted (broker swapped): sign in again
            ans = self.request("POST", "/v1/app/launch-tokens", bearer=self.app_token(force=True), body=body)
        return ans

    # -- agent and outside-service calls

    def validate(self, token: str) -> Answer:
        """As an outside service: the token, plus the agent's proof when this work folder
        holds the key the token names (P2-1). A thief's folder has no key, so no proof."""
        body = {"token": token}
        jkt = cnf_jkt(jwt_claims(token))
        if jkt and self.ws:
            for h in self.ws.holdings():
                key = self.ws.key(h.key_name)
                if key and key.fingerprint == jkt:
                    url = "https://service.test/data"
                    body |= {"proof": make_proof(key, "GET", url, token), "method": "GET", "url": url}
                    break
        return self.request("POST", "/v1/token/validate", body=body)

    def health(self) -> Answer:
        return self.request("GET", "/v1/health")

    def htu(self, route: str) -> str:
        return self.url + ROUTES[route]


# ------------------------------------------------------------------------------------ the actors


class Actions:
    """Every story step, written once and used by both the command line and the demo page, so
    what the owner sees on the page is exactly what the stories tested."""

    def __init__(self, broker: Broker, ws: Workspace, rep: Reporter) -> None:
        self.broker = broker
        self.ws = ws
        self.rep = rep

    # ---- small shared pieces

    def _valid(self, token: str) -> tuple[bool, dict[str, Any]]:
        ans = self.broker.validate(token)
        if ans.status == 200 and isinstance(ans.body, dict) and ans.body.get("valid") is True:
            return True, ans.body.get("claims") or {}
        return False, {}

    def _names_by_agent_id(self) -> dict[str, str]:
        return {h.agent_id: h.name for h in self.ws.holdings() if h.agent_id and not h.delegated_from}

    def _proof_for(self, spec: str, h: Holding, route: str) -> tuple[str | None, str]:
        """Turns a --proof value into the DPoP header to send (None = no header) and a plain
        description of it for the output."""
        method, htu = "POST", self.broker.htu(route)
        if spec == "none":
            return None, "no proof (token only)"
        if spec == "own":
            key = self.ws.key(h.key_name)
            if key is None:
                raise UsageError(f"the key that goes with {h.name!r} ({h.key_name}) is not in this work folder")
            proof = make_proof(key, method, htu, h.token)
            self.ws.remember("proof", proof)
            return proof, f"proof signed by {h.key_name}'s own key ({short(proof)})"
        if spec.startswith("key:"):
            other = spec[4:]
            key = self.ws.key(other)
            if key is None:
                raise UsageError(f"no key named {other!r} in this work folder (agent or keygen first)")
            proof = make_proof(key, method, htu, h.token)
            self.ws.remember("proof", proof)
            return proof, f"proof signed by {other}'s key, not {h.key_name}'s ({short(proof)})"
        if spec.startswith("fault:"):
            fault = spec[6:]
            if fault not in PROOF_FAULTS:
                raise UsageError(f"unknown fault {fault!r}; one of: {', '.join(PROOF_FAULTS)}")
            key = self.ws.key(h.key_name)
            if key is None:
                raise UsageError(f"the key that goes with {h.name!r} is not in this work folder")
            if fault == "registration-signature":
                if not key.registration_signature:
                    raise UsageError(f"{h.key_name} has no registration signature saved")
                proof = key.registration_signature
                self.ws.remember("proof", proof)
                return proof, f"the agent's registration signature sent as the proof ({short(proof)})"
            proof = make_proof(key, method, htu, h.token, fault=fault)
            self.ws.remember("proof", proof)
            return proof, f"proof with one fault ({fault}), signed by the agent's own key ({short(proof)})"
        raise UsageError(f"unknown --proof value {spec!r}")

    def _expect(self, spec_is_own: bool, route: str, expect: int | None, code: str | None) -> tuple[int, str | None]:
        """Defaults from the stories file: own proof → 200 (204 for release); anything else →
        401 invalid_key_proof. An explicit 401 with no --code also means invalid_key_proof."""
        ok_status = 204 if route == "release" else 200
        status = expect if expect is not None else (ok_status if spec_is_own else 401)
        if code is None and status == 401:
            code = KEY_PROOF_CODE
        return status, code

    def _judge_refusal(self, row: Row, ans: Answer, route: str, code: str | None, h: Holding) -> None:
        """The checks every refused call gets: the right code, the fixed detail and challenge
        header for key-proof refusals, no token in the answer, and the agent's token still valid
        afterwards (a refusal must never cancel or change it, 1c)."""
        if code:
            self.rep.check(row, "error_code", code, ans.error_code or "(none)")
        if code == KEY_PROOF_CODE:
            self.rep.check(row, "detail", KEY_PROOF_DETAIL, ans.detail or "(none)")
            self.rep.check(row, "WWW-Authenticate", KEY_PROOF_CHALLENGE, ans.www_authenticate or "(none)")
        elif code == "unauthorized" and route == "renew":
            self.rep.check(row, "detail", UNBOUND_RENEW_DETAIL, ans.detail or "(none)")
        self.rep.check(row, "no token in the answer", "(none)", short(ans.access_token))
        still, _ = self._valid(h.token)
        self.rep.check(row, f"{h.name}'s token still valid afterwards", "yes", "yes" if still else "no")

    # ---- agent (and app)

    def register(self, name: str, scope: str = "read:data:*", max_ttl: int = 300,
                 expect_cnf: str = "yes", title: str | None = None, actor: str = "app, then agent") -> Holding | None:
        """App makes a launch token; the agent makes a key, signs the challenge, registers, and
        keeps both key and token (the step today's SDK gets wrong by discarding the key)."""
        row = self.rep.start(title or f"Agent {name} joins", actor)
        scopes = [s for s in scope.split(",") if s]
        lt = self.broker.launch_token(name, scopes, max_ttl)
        row.sent.append(f"POST /v1/app/launch-tokens  agent_name={name} scope={scopes} max_ttl={max_ttl}")
        if lt.status not in (200, 201) or not isinstance(lt.body, dict) or "launch_token" not in lt.body:
            row.answer = f"launch token: {lt.describe()}"
            row.tone = "locked"
            self.rep.check(row, "launch token created", "HTTP 201", f"HTTP {lt.status}")
            self.rep.done(row)
            return None
        launch = lt.body["launch_token"]
        self.ws.remember("token", launch)
        ch = self.broker.request("GET", "/v1/challenge")
        nonce = ch.body.get("nonce", "") if isinstance(ch.body, dict) else ""
        key = AgentKey.generate(name)
        sig = key.private.sign(bytes.fromhex(nonce)) if nonce else b""
        key.registration_signature = base64.b64encode(sig).decode("ascii")
        body = {
            "launch_token": launch,
            "nonce": nonce,
            "public_key": base64.b64encode(key.raw_public).decode("ascii"),
            "signature": key.registration_signature,
            "orch_id": ORCH_ID,
            "task_id": safe_segment(name),
            "requested_scope": scopes,
        }
        ans = self.broker.request("POST", "/v1/register", body=body)
        row.sent.append(f"POST /v1/register  public key fingerprint {key.fingerprint}, signed challenge")
        row.answer = ans.describe()
        self.rep.check(row, "HTTP status", 200, ans.status)
        if ans.status != 200 or not ans.access_token:
            row.tone = "locked"
            self.rep.done(row)
            return None
        self.ws.save_key(key)
        h = Holding(name=name, token=ans.access_token, key_name=name, agent_id=ans.body.get("agent_id", ""))
        self.ws.save_holding(h)
        claims = jwt_claims(h.token)
        jkt = cnf_jkt(claims)
        row.notes.append(f"agent id {h.agent_id}")
        row.notes.append(f"expires_in {ans.body.get('expires_in')}; key fingerprint {key.fingerprint}")
        row.notes.append(f"token cnf.jkt: {jkt or '(none: this token names no key)'}")
        matches = "yes" if jkt == key.fingerprint else "no"
        row.notes.append(f"cnf.jkt matches this agent's key: {matches}")
        self.rep.check(row, "cnf.jkt matches this agent's key", expect_cnf, matches)
        row.tone = "good" if row.ok else "locked"
        self.rep.done(row)
        return h

    def show(self, name: str, expect_valid: str = "yes", expect_cnf: str = "yes",
             title: str | None = None) -> None:
        """Outside service's view: what validate says about NAME's current token."""
        h = self.ws.need_holding(name)
        row = self.rep.start(title or f"Check {name}'s token with validate", "outside service")
        ans = self.broker.validate(h.token)
        row.sent.append(f"POST /v1/token/validate  token {short(h.token)}")
        valid = isinstance(ans.body, dict) and ans.body.get("valid") is True
        row.answer = f"HTTP {ans.status}, valid: {'yes' if valid else 'no'}"
        self.rep.check(row, "valid", expect_valid, "yes" if valid else "no")
        if valid:
            claims = ans.body.get("claims") or {}
            names = self._names_by_agent_id()
            chain = claims.get("delegation_chain") or []
            row.notes.append(f"agent {claims.get('sub')}")
            row.notes.append(f"scope {claims.get('scope')}; lifetime {claims.get('exp', 0) - claims.get('iat', 0)} s")
            row.notes.append(f"sid {claims.get('sid', '(none)')}; session_exp {claims.get('session_exp', '(none)')}")
            row.notes.append(
                f"delegation chain: {len(chain)} step(s)"
                + (": " + ", then ".join(names.get(c.get("agent", ""), c.get("agent", "?")) for c in chain) if chain else "")
            )
            jkt = cnf_jkt(claims)
            row.notes.append(f"cnf.jkt {jkt or '(none)'}")
            self.rep.check(row, "cnf present", expect_cnf, "yes" if jkt else "no")
            if jkt:
                key = self.ws.key(h.key_name)
                if key is None:
                    row.notes.append(f"the key that goes with {name} ({h.key_name}) is not here; cannot compare")
                else:
                    self.rep.check(row, f"cnf.jkt equals {h.key_name}'s key fingerprint", key.fingerprint, jkt)
        row.tone = ("good" if valid else "info") if row.ok else "locked"
        self.rep.done(row)

    def renew(self, name: str, proof: str = "own", expect: int | None = None, code: str | None = None,
              title: str | None = None, actor: str = "agent") -> Answer:
        h = self.ws.need_holding(name)
        status, code = self._expect(proof == "own", "renew", expect, code)
        row = self.rep.start(title or f"{name} renews, sending {proof} proof", actor)
        header, what = self._proof_for(proof, h, "renew")
        ans = self.broker.request("POST", ROUTES["renew"], bearer=h.token, proof=header)
        row.sent.append(f"POST /v1/token/renew  token {short(h.token)}; {what}")
        row.answer = ans.describe()
        self.rep.check(row, "HTTP status", status, ans.status)
        old = h.token
        if ans.status == 200 and ans.access_token:
            # Whatever was expected, the broker DID issue a new token: keep it, so the folder
            # matches reality (on the broker before the fix the old token is now cancelled).
            h.history.append(old)
            h.token = ans.access_token
            self.ws.save_holding(h)
            if status == 200:
                before = jwt_claims(old)
                now_valid, after = self._valid(h.token)
                self.rep.check(row, "new token valid", "yes", "yes" if now_valid else "no")
                for label, key_ in (("agent", "sub"), ("sid", "sid"), ("session_exp", "session_exp")):
                    self.rep.check(row, f"same {label}", before.get(key_), after.get(key_))
                self.rep.check(row, "same scope", sorted(before.get("scope") or []), sorted(after.get("scope") or []))
                self.rep.check(row, "same lifetime (s)", before.get("exp", 0) - before.get("iat", 0),
                               after.get("exp", 0) - after.get("iat", 0))
                self.rep.check(row, "same cnf.jkt", cnf_jkt(before) or "(none)", cnf_jkt(after) or "(none)")
                old_valid, _ = self._valid(old)
                self.rep.check(row, "old token no longer valid", "no", "yes" if old_valid else "no")
        elif status != 200:
            self._judge_refusal(row, ans, "renew", code, h)
        row.tone = self._tone(actor, ans.status)
        self.rep.done(row)
        return ans

    def release(self, name: str, proof: str = "own", expect: int | None = None, code: str | None = None,
                title: str | None = None, actor: str = "agent") -> Answer:
        h = self.ws.need_holding(name)
        status, code = self._expect(proof == "own", "release", expect, code)
        row = self.rep.start(title or f"{name} releases its token, sending {proof} proof", actor)
        header, what = self._proof_for(proof, h, "release")
        ans = self.broker.request("POST", ROUTES["release"], bearer=h.token, proof=header)
        row.sent.append(f"POST /v1/token/release  token {short(h.token)}; {what}")
        row.answer = ans.describe()
        self.rep.check(row, "HTTP status", status, ans.status)
        if ans.status == 204:
            h.released = True
            self.ws.save_holding(h)
            if status == 204:
                still, _ = self._valid(h.token)
                self.rep.check(row, "token no longer valid", "no", "yes" if still else "no")
        elif status != 204:
            self._judge_refusal(row, ans, "release", code, h)
        row.tone = self._tone(actor, ans.status)
        self.rep.done(row)
        return ans

    def delegate(self, name: str, to: str, scope: str, as_name: str | None = None, proof: str = "own",
                 save_proof: str | None = None, expect: int | None = None, code: str | None = None,
                 title: str | None = None, actor: str = "agent", replay_label: str | None = None) -> Answer:
        h = self.ws.need_holding(name)
        other = self.ws.need_holding(to)
        status, code = self._expect(proof == "own" and replay_label is None, "delegate", expect, code)
        scopes = [s for s in scope.split(",") if s]
        if replay_label:
            saved = self.ws.proof(replay_label)
            header, what = saved["proof"], f"saved proof {replay_label!r} sent again ({short(saved['proof'])})"
        else:
            header, what = self._proof_for(proof, h, "delegate")
            if save_proof and header:
                self.ws.save_proof(save_proof, "delegate", header, name)
        row = self.rep.start(title or f"{name} hands {scopes} to {to}" + (f" (replay of {replay_label})" if replay_label else ""), actor)
        body = {"delegate_to": other.agent_id, "scope": scopes, "ttl": 300}
        ans = self.broker.request("POST", ROUTES["delegate"], bearer=h.token, proof=header, body=body)
        row.sent.append(f"POST /v1/delegate  token {short(h.token)}; {what}; to {to}, scope {scopes}")
        row.answer = ans.describe()
        self.rep.check(row, "HTTP status", status, ans.status)
        if ans.status == 200 and ans.access_token:
            new_name = as_name or f"{name}-to-{to}"
            d = Holding(name=new_name, token=ans.access_token, key_name=other.key_name,
                        agent_id=other.agent_id, delegated_from=name)
            self.ws.save_holding(d)
            claims = jwt_claims(d.token)
            jkt = cnf_jkt(claims)
            row.notes.append(f"delegated token kept as {new_name!r} (goes with {other.key_name}'s key); "
                             f"expires_in {ans.body.get('expires_in')}; chain of {len(ans.body.get('delegation_chain') or [])}")
            okey = self.ws.key(other.key_name)
            if jkt and okey:
                self.rep.check(row, f"delegated token names {other.key_name}'s key", okey.fingerprint, jkt)
            elif not jkt:
                row.notes.append("delegated token names no key (broker before the fix)")
        elif status != 200:
            self._judge_refusal(row, ans, "delegate", code, h)
        row.tone = self._tone(actor, ans.status)
        self.rep.done(row)
        return ans

    def make_proof_saved(self, name: str, route: str, label: str) -> None:
        """A correct proof for NAME's current token and ROUTE, saved and NOT sent: it stands for
        a proof someone captured, for the replay stories (S10, S11, S12)."""
        h = self.ws.need_holding(name)
        key = self.ws.key(h.key_name)
        if key is None:
            raise UsageError(f"the key that goes with {name!r} is not in this work folder")
        proof = make_proof(key, "POST", self.broker.htu(route), h.token)
        self.ws.remember("proof", proof)
        self.ws.save_proof(label, route, proof, name)
        row = self.rep.start(f"{name} makes a {route} proof and saves it as {label!r} (not sent)", "agent")
        row.notes.append(f"proof {short(proof)} for token {short(h.token)}, path {ROUTES[route]}")
        self.rep.done(row)

    def replay(self, name: str, route: str, label: str, to: str | None, scope: str | None,
               expect: int | None, code: str | None) -> None:
        h = self.ws.need_holding(name)
        saved = self.ws.proof(label)
        if route == "delegate":
            if not to or not scope:
                raise UsageError("replay … delegate needs --to OTHER and --scope S")
            self.delegate(name, to, scope, proof="replayed", expect=expect if expect is not None else 401,
                          code=code, replay_label=label, actor="security reviewer")
            return
        status = expect if expect is not None else 401
        if code is None and status == 401:
            code = KEY_PROOF_CODE
        row = self.rep.start(f"Reviewer sends saved proof {label!r} (made for {saved['route']}) to {route} with {name}'s current token",
                             "security reviewer")
        ans = self.broker.request("POST", ROUTES[route], bearer=h.token, proof=saved["proof"])
        row.sent.append(f"POST {ROUTES[route]}  token {short(h.token)}; saved proof {short(saved['proof'])}")
        row.answer = ans.describe()
        self.rep.check(row, "HTTP status", status, ans.status)
        if ans.status == 200 and ans.access_token:
            h.history.append(h.token)
            h.token = ans.access_token
            self.ws.save_holding(h)
        if status >= 400:
            self._judge_refusal(row, ans, route, code, h)
        row.tone = self._tone("thief", ans.status)
        self.rep.done(row)

    def keygen(self, name: str) -> None:
        key = AgentKey.generate(name)
        self.ws.save_key(key)
        row = self.rep.start(f"{name} makes a key of its own (no token)", "thief")
        row.notes.append(f"key fingerprint {key.fingerprint}")
        self.rep.done(row)

    def copy_token(self, name: str, to_work: Path) -> None:
        """Copies ONLY the current token into another folder: no key, no proofs, nothing else.
        That folder is what a thief who found the token in a log would have (P02-S18)."""
        h = self.ws.need_holding(name)
        other = Workspace(to_work, app_cache=to_work)
        other.save_holding(Holding(name=name, token=h.token, key_name=h.key_name))
        self.ws.link(to_work)
        row = self.rep.start(f"Copy only {name}'s token into a separate folder", "thief")
        row.notes.append(f"copied token {short(h.token)}; no key, no proofs")
        self.rep.done(row)

    def service(self, name: str, which: str = "current", expect: str | None = None) -> None:
        """A separate service that trusts AgentWrit: accepts a token only if validate says valid
        and its scope covers read:data:*. It passes validate the agent's proof (P2-1)."""
        h = self.ws.need_holding(name)
        if which == "previous":
            if not h.history:
                raise UsageError(f"{name} has no previous token (renew it first)")
            token = h.history[-1]
        else:
            token = h.token
        expect = expect or ("accepted" if which == "current" else "refused")
        row = self.rep.start(f"Outside service receives {name}'s {which} token", "outside service")
        ok, claims = self._valid(token)
        accepted = ok and scope_covers(claims.get("scope") or [], "read:data:*")
        row.sent.append(f"POST /v1/token/validate  token {short(token)}")
        row.answer = "accepted" if accepted else ("refused (validate says not valid)" if not ok else "refused (scope does not cover read:data:*)")
        if ok:
            row.notes.append(f"cnf.jkt the service saw: {cnf_jkt(claims) or '(none)'}")
            key = self.ws.key(h.key_name)
            if key and cnf_jkt(claims):
                self.rep.check(row, f"cnf.jkt equals {h.key_name}'s key fingerprint", key.fingerprint, cnf_jkt(claims))
        self.rep.check(row, "service decision", expect, "accepted" if accepted else "refused")
        row.tone = "good" if row.ok else "locked"
        self.rep.done(row)

    def oldstyle(self, name: str, to: str, expect_works: bool = False) -> None:
        """What today's published SDK sends: the token alone. After the fix each call is refused
        401 invalid_key_proof and the token keeps working; on the broker before the fix they work."""
        if expect_works:
            self.delegate(name, to, "read:data:*", proof="none", expect=200, actor="old-style caller",
                          title=f"Old-style caller {name} delegates with the token only")
            self.renew(name, proof="none", expect=200, actor="old-style caller",
                       title=f"Old-style caller {name} renews with the token only")
            self.release(name, proof="none", expect=204, actor="old-style caller",
                         title=f"Old-style caller {name} releases with the token only")
        else:
            self.delegate(name, to, "read:data:*", proof="none", actor="old-style caller",
                          title=f"Old-style caller {name} delegates with the token only")
            self.renew(name, proof="none", actor="old-style caller",
                       title=f"Old-style caller {name} renews with the token only")
            self.release(name, proof="none", actor="old-style caller",
                         title=f"Old-style caller {name} releases with the token only")

    def _setup_tone(self) -> None:
        """A setup step that worked is drawn grey on the demo page, so green there always means
        an honest agent doing its work and red always means a refusal."""
        last = self.rep.rows[-1]
        if last.ok:
            last.tone = "info"

    @staticmethod
    def _tone(actor: str, status: int) -> str:
        if actor in ("thief", "security reviewer"):
            return "hole" if 200 <= status < 300 else "refused"
        if actor == "old-style caller":
            return "good" if 200 <= status < 300 else "refused"
        return "good" if 200 <= status < 300 else "locked"

    # ---- the thief suite (P02-T3) and the walk-through (demo page)

    def thief_suite(self, expect_hole: bool, victim_section: str | None = None) -> None:
        """Six thefts, each on a fresh victim: renew, release, delegate, each with no proof and
        with the thief's own key. The thief holds only the victim's token (it never reads the
        victim's key) plus its own registered agent and key, which is the most a real thief
        could add. Then each victim tries to carry on with its own key.

        After the fix: every thief try 401 invalid_key_proof; every victim carries on.
        --expect-hole (the broker before the fix): every thief try succeeds; renew and release
        lock the victim out, delegate hands its access to the thief's agent."""
        run = secrets.token_hex(2)
        thief = f"ts{run}-thief"
        main_section = self.rep.section
        cnf = "no" if expect_hole else "yes"  # the broker before the fix names no key
        self.register(thief, expect_cnf=cnf, actor="thief",
                      title="The thief registers an agent of its own (for its key and as a delegation target)")
        self._setup_tone()
        attempts = [(route, proof) for route in ("renew", "release", "delegate") for proof in ("none", f"key:{thief}")]
        victims: list[tuple[str, str, str]] = []
        for route, proof in attempts:
            how = "no proof" if proof == "none" else "a proof signed with its own key"
            victim = f"ts{run}-{route}-{'none' if proof == 'none' else 'thiefkey'}"
            if self.register(victim, expect_cnf=cnf, title=f"Victim {victim} joins") is None:
                continue
            self._setup_tone()
            title = f"Thief tries to {route} {victim}'s copied token with {how}"
            if expect_hole:
                ok_status = 204 if route == "release" else 200
                if route == "delegate":
                    self.delegate(victim, thief, "read:data:*", as_name=f"{victim}-stolen", proof=proof,
                                  expect=ok_status, title=title, actor="thief")
                elif route == "renew":
                    self.renew(victim, proof=proof, expect=ok_status, title=title, actor="thief")
                else:
                    self.release(victim, proof=proof, expect=ok_status, title=title, actor="thief")
            else:
                if route == "delegate":
                    self.delegate(victim, thief, "read:data:*", as_name=f"{victim}-stolen", proof=proof,
                                  title=title, actor="thief")
                elif route == "renew":
                    # The thief's renew must not replace the victim's holding on success: on the
                    # broker before the fix the token it gets is the thief's, not the victim's.
                    self.renew(victim, proof=proof, title=title, actor="thief")
                else:
                    self.release(victim, proof=proof, title=title, actor="thief")
            victims.append((victim, route, proof))
        if victim_section:
            self.rep.section = victim_section
        for victim, route, _proof in victims:
            h = self.ws.need_holding(victim)
            original = h.history[0] if h.history else h.token
            if expect_hole and route in ("renew", "release"):
                # The real agent comes back with the token it was given and its own key.
                h.token = original
                h.history = []
                self.ws.save_holding(h)
                still, _ = self._valid(original)
                row = self.rep.start(f"Real agent {victim} comes back after the thief's {route}", "agent")
                row.sent.append(f"POST /v1/token/validate  its own token {short(original)}")
                row.answer = "its token is cancelled: locked out" if not still else "its token still works"
                self.rep.check(row, f"{victim} locked out (token cancelled by the thief)", "yes", "no" if still else "yes")
                row.tone = "locked"
                self.rep.done(row)
            elif expect_hole and route == "delegate":
                stolen = self.ws.holding(f"{victim}-stolen")
                row = self.rep.start(f"Victim {victim}'s access now also sits with the thief's agent", "security reviewer")
                if stolen is None:
                    self.rep.check(row, "thief holds a delegated token", "yes", "no")
                else:
                    ok, claims = self._valid(stolen.token)
                    thief_id = self.ws.need_holding(thief).agent_id
                    row.sent.append(f"POST /v1/token/validate  the thief's delegated token {short(stolen.token)}")
                    row.answer = f"valid: {'yes' if ok else 'no'}, agent {claims.get('sub', '?')}"
                    self.rep.check(row, "handed-on token valid, held by the thief's agent", "yes",
                                   "yes" if ok and claims.get("sub") == thief_id else "no")
                row.tone = "hole"
                self.rep.done(row)
            elif route == "release":
                self.release(victim, title=f"Real agent {victim} releases its own token with its own key")
            else:
                self.renew(victim, title=f"Real agent {victim} renews with its own key")
        self.rep.section = main_section


def walkthrough(act: Actions, expect_hole: bool) -> list[dict[str, str]]:
    """The demo page's run, made of the same Actions the stories use (P02-T1, T2, T3)."""
    rep = act.rep
    run = secrets.token_hex(2)
    a, b, c = f"A-{run}", f"B-{run}", f"C-{run}"
    cnf = "no" if expect_hole else "yes"
    rep.section = "chain"
    for n in (a, b, c):
        act.register(n, expect_cnf=cnf, title=f"Agent {n[0]} joins and keeps its key")
    act.delegate(a, b, "read:data:*", as_name=f"{b}-work", title="A hands \"read data\" to B, with a proof made by A's key")
    act.delegate(f"{b}-work", c, "read:data:reports", as_name=f"{c}-work",
                 title="B hands the narrower \"read reports\" on to C, with a proof made by B's key")
    act.show(f"{b}-work", expect_cnf=cnf, title="B's token: whose key does it name?")
    act.show(f"{c}-work", expect_cnf=cnf, title="C's token: whose key does it name?")
    chain = []
    for n, h in ((a, a), (b, f"{b}-work"), (c, f"{c}-work")):
        key = act.ws.key(n)
        hold = act.ws.holding(h)
        chain.append({
            "agent": n[0],
            "fingerprint": key.fingerprint[:10] + "…" if key else "",
            "names_key": "yes" if hold and key and cnf_jkt(jwt_claims(hold.token)) == key.fingerprint else "no",
        })
    rep.section = "thief"
    act.thief_suite(expect_hole=expect_hole, victim_section="victims")
    rep.section = "oldstyle"
    x, y = f"old-{run}", f"old-{run}-peer"
    act.register(x, expect_cnf=cnf, title="An agent built with today's SDK joins (it throws its key away)")
    act.register(y, expect_cnf=cnf, title="A second agent joins, to receive work")
    act.oldstyle(x, y, expect_works=expect_hole)
    return chain


# ------------------------------------------------------------------------------------ check and scan


def check_command(rep: Reporter, broker_url: str, offline: bool) -> None:
    row = rep.start("Program and packages", "developer")
    py_ok = sys.version_info >= (3, 10)
    row.notes.append(f"Python {platform.python_version()}, httpx {httpx.__version__}, cryptography {cryptography.__version__}")
    rep.check(row, "Python 3.10 or newer", "yes", "yes" if py_ok else "no")
    rep.done(row)
    row = rep.start("Standard test-key fingerprint (RFC 8037 A.3, RFC 7638)", "developer")
    key = AgentKey("rfc8037", Ed25519PrivateKey.from_private_bytes(b64url_decode(RFC8037_D)))
    rep.check(row, "public key x from the RFC's private key", RFC8037_X, key.x)
    rep.check(row, "fingerprint", RFC8037_THUMBPRINT, thumbprint(RFC8037_X))
    rep.done(row)
    proof_self_check(rep)
    if not offline:
        # Health needs no work folder: nothing is written, so check runs anywhere.
        broker = Broker(broker_url, None, None, None)
        row = rep.start("Broker health", "developer")
        ans = broker.health()
        row.sent.append(f"GET /v1/health")
        row.answer = ans.describe()
        rep.check(row, "HTTP status", 200, ans.status)
        rep.done(row)


def proof_self_check(rep: Reporter) -> None:
    """Offline unit test of the proof builder against every field of contract 1b, verified with
    `cryptography` the way the broker verifies it with Go's stdlib."""
    key = AgentKey.generate("selftest")
    token = "eyJhbGciOiJFZERTQSJ9." + b64url(b'{"sub":"x"}') + "." + b64url(b"s" * 64)
    htu = "http://127.0.0.1:18082/v1/token/renew"
    proof = make_proof(key, "POST", htu, token)
    row = rep.start("Proof builder self-check (plan 1b, offline)", "developer")
    parts = proof.split(".")
    rep.check(row, "three parts", 3, len(parts))
    rep.check(row, "no base64 padding", "no", "yes" if "=" in proof else "no")
    rep.check(row, "at most 8192 bytes", "yes", "yes" if len(proof.encode()) <= 8192 else "no")
    header = json.loads(b64url_decode(parts[0]))
    payload = json.loads(b64url_decode(parts[1]))
    sig = b64url_decode(parts[2])
    rep.check(row, "typ", "dpop+jwt", header.get("typ"))
    rep.check(row, "alg", "EdDSA", header.get("alg"))
    jwk = header.get("jwk") or {}
    rep.check(row, "jwk members", "['crv', 'kty', 'x']", sorted(jwk))
    rep.check(row, "jwk kty/crv", "OKP/Ed25519", f"{jwk.get('kty')}/{jwk.get('crv')}")
    rep.check(row, "jwk x is 32 bytes", 32, len(b64url_decode(jwk.get("x", ""))))
    rep.check(row, "thumbprint(jwk) = key fingerprint", key.fingerprint, thumbprint(jwk.get("x", "")))
    rep.check(row, "payload members", "['ath', 'htm', 'htu', 'iat', 'jti']", sorted(payload))
    rep.check(row, "jti length 16-128", "yes", "yes" if 16 <= len(payload.get("jti", "")) <= 128 else "no")
    rep.check(row, "htm", "POST", payload.get("htm"))
    rep.check(row, "htu absolute http(s), path", "http /v1/token/renew",
              f"{urlsplit(payload.get('htu', '')).scheme} {urlsplit(payload.get('htu', '')).path}")
    rep.check(row, "iat is an integer within 5 s of now", "yes",
              "yes" if isinstance(payload.get("iat"), int) and abs(payload["iat"] - time.time()) <= 5 else "no")
    rep.check(row, "ath = base64url SHA-256 of the token", b64url(hashlib.sha256(token.encode()).digest()), payload.get("ath"))
    rep.check(row, "signature 64 bytes", 64, len(sig))
    rep.check(row, "signature verifies with the jwk key", "yes", "yes" if _verifies(jwk, parts) else "no")
    rep.check(row, "two proofs differ (fresh jti)", "yes",
              "yes" if make_proof(key, "POST", htu, token) != proof else "no")
    rep.done(row)
    row = rep.start("Each fault bends exactly what it says (P02-S13)", "developer")
    def parse(p: str) -> tuple[dict, dict, list[str]]:
        ps = p.split(".")
        return json.loads(b64url_decode(ps[0])), json.loads(b64url_decode(ps[1])), ps
    h, _, _ = parse(make_proof(key, "POST", htu, token, fault="typ"))
    rep.check(row, "fault:typ → typ", "JWT", h.get("typ"))
    h, _, ps = parse(make_proof(key, "POST", htu, token, fault="alg-none"))
    rep.check(row, "fault:alg-none → alg, signature", "none, empty", f"{h.get('alg')}, {'empty' if ps[2] == '' else 'present'}")
    _, p, ps = parse(make_proof(key, "POST", htu, token, fault="no-ath"))
    rep.check(row, "fault:no-ath → ath present", "no", "yes" if "ath" in p else "no")
    rep.check(row, "fault:no-ath → still signed correctly", "yes", "yes" if _verifies({"x": key.x}, ps) else "no")
    _, p, ps = parse(make_proof(key, "POST", htu, token, fault="method-get"))
    rep.check(row, "fault:method-get → htm", "GET", p.get("htm"))
    _, _, ps = parse(make_proof(key, "POST", htu, token, fault="other-content"))
    rep.check(row, "fault:other-content → signature verifies", "no", "yes" if _verifies({"x": key.x}, ps) else "no")
    reg = base64.b64encode(key.private.sign(os.urandom(32))).decode()
    rep.check(row, "registration signature is not a JWS (no dots)", "yes", "yes" if "." not in reg else "no")
    rep.done(row)


def _verifies(jwk: dict, parts: list[str]) -> bool:
    try:
        pub = Ed25519PublicKey.from_public_bytes(b64url_decode(jwk.get("x", "")))
        pub.verify(b64url_decode(parts[2]), f"{parts[0]}.{parts[1]}".encode("ascii"))
        return True
    except (InvalidSignature, ValueError):
        return False


def scan_command(rep: Reporter, ws: Workspace, paths: list[str]) -> None:
    """Looks for exact secret values (every token, proof and private key this program ever held
    or made, in this work folder and the folders linked to it) in the given files and folders.
    Prints counts and file names only, never a value."""
    values: dict[str, set[str]] = {"token": set(), "proof": set(), "key": set()}
    for ledger in ws.ledgers():
        for line in ledger.read_text().splitlines():
            try:
                rec = json.loads(line)
            except ValueError:
                continue
            values.setdefault(rec["kind"], set()).add(rec["value"])
    needles: dict[str, set[str]] = {"token": set(values["token"]), "proof": set(values["proof"]), "key": set()}
    for seed_b64url in values["key"]:
        raw = b64url_decode(seed_b64url)
        needles["key"] |= {seed_b64url, base64.b64encode(raw).decode(), base64.b64encode(raw).decode().rstrip("="), raw.hex()}
    app_secrets = {v for v in (os.environ.get("P02_CLIENT_SECRET"), os.environ.get("P02_PREV_CLIENT_SECRET")) if v}

    files: list[Path] = []
    for p in paths:
        path = Path(p)
        if path.is_dir():
            files += sorted(f for f in path.rglob("*") if f.is_file())
        elif path.is_file():
            files.append(path)
        else:
            raise UsageError(f"not a file or folder: {p}")
    counts = {"token": 0, "proof": 0, "key": 0, "app": 0}
    hit_files: list[str] = []
    for f in files:
        text = f.read_bytes().decode("utf-8", errors="ignore")
        found = False
        for kind, vals in needles.items():
            n = sum(1 for v in vals if v and v in text)
            counts[kind] += n
            found = found or n > 0
        n = sum(1 for v in app_secrets if v in text)
        counts["app"] += n
        if found or n:
            hit_files.append(str(f))
    row = rep.start("Scan for secrets", "security reviewer")
    row.notes.append(f"known values: {len(values['token'])} tokens, {len(values['proof'])} proofs, "
                     f"{len(values['key'])} private keys (from {len(ws.ledgers())} ledger(s))")
    row.notes.append(f"files scanned: {len(files)}")
    row.answer = (f"full tokens found: {counts['token']}, proofs found: {counts['proof']}, "
                  f"private keys found: {counts['key']}")
    if app_secrets:
        row.notes.append(f"app client secret found: {counts['app']}")
    for name in hit_files:
        row.notes.append(f"file with a hit (values not shown): {name}")
    rep.check(row, "full tokens found", 0, counts["token"])
    rep.check(row, "proofs found", 0, counts["proof"])
    rep.check(row, "private keys found", 0, counts["key"])
    if app_secrets:
        rep.check(row, "app client secret found", 0, counts["app"])
    rep.check(row, "files scanned more than 0", "yes", "yes" if files else "no")
    rep.done(row)


# ------------------------------------------------------------------------------------ demo page


DEMO_HTML = r"""<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>AgentWrit: a copied token is not enough</title>
<style>
:root{--ink:#1a1d23;--ink2:#454d5a;--mute:#767f8c;--line:#e7e3da;--paper:#fbfaf7;--card:#fff;--soft:#f3f1ec;
--good:#15803d;--good-bg:#ecfdf3;--bad:#b42318;--bad-bg:#fef0ee;--hole:#b45309;--hole-bg:#fff6e5;--info:#4b5563;--info-bg:#f3f4f6}
*{box-sizing:border-box}body{margin:0;background:var(--paper);color:var(--ink);font:16px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif}
.w{max-width:960px;margin:0 auto;padding:32px 20px 80px}
h1{font-size:30px;line-height:1.2;margin:0 0 6px}.lede{color:var(--ink2);font-size:18px;margin:0 0 22px;max-width:720px}
.panel{background:var(--card);border:1px solid var(--line);border-radius:14px;padding:18px 20px;margin:0 0 18px}
.switch{display:flex;gap:10px;flex-wrap:wrap}
.opt{flex:1 1 260px;border:2px solid var(--line);border-radius:12px;padding:12px 14px;cursor:pointer;background:var(--paper)}
.opt.on{border-color:var(--ink);background:#fff}.opt b{display:block;font-size:17px}.opt span{color:var(--mute);font-size:14px}
.dot{display:inline-block;width:9px;height:9px;border-radius:50%;margin-right:6px;background:var(--mute)}.dot.up{background:var(--good)}.dot.down{background:var(--bad)}
button.run{margin-top:14px;font:600 16px inherit;font-family:inherit;padding:11px 22px;border-radius:10px;border:0;background:var(--ink);color:#fff;cursor:pointer}
button.run:disabled{opacity:.5;cursor:wait}
.legend{display:flex;gap:16px;flex-wrap:wrap;font-size:14px;color:var(--ink2);margin-top:12px}
.sw{display:inline-block;width:12px;height:12px;border-radius:3px;margin-right:6px;vertical-align:-1px}
.summary{font-size:18px;font-weight:600;padding:14px 18px;border-radius:12px;margin:0 0 18px}
.summary.ok{background:var(--good-bg);color:var(--good)}.summary.bad{background:var(--bad-bg);color:var(--bad)}
h2{font-size:21px;margin:30px 0 4px}.why{color:var(--ink2);margin:0 0 12px}
.chain{display:flex;align-items:center;gap:10px;flex-wrap:wrap;margin:6px 0 14px}
.node{background:#fff;border:1px solid var(--line);border-radius:12px;padding:10px 14px;min-width:150px}
.node b{font-size:20px}.node small{display:block;color:var(--mute);font:12px ui-monospace,Menlo,monospace}
.arrow{font-size:22px;color:var(--mute)}
.row{background:var(--card);border:1px solid var(--line);border-left:6px solid var(--info);border-radius:10px;padding:10px 14px;margin:8px 0}
.row.good{border-left-color:var(--good)}.row.refused{border-left-color:var(--bad);background:var(--bad-bg)}
.row.hole{border-left-color:var(--hole);background:var(--hole-bg)}.row.locked{border-left-color:var(--bad)}
.top{display:flex;justify-content:space-between;gap:12px;align-items:baseline}
.title{font-weight:600}.who{font-size:12px;font-weight:700;letter-spacing:.06em;text-transform:uppercase;color:var(--mute);white-space:nowrap}
.badge{display:inline-block;font-size:12px;font-weight:700;padding:2px 8px;border-radius:999px;margin-left:8px;color:#fff;vertical-align:1px}
.b-good{background:var(--good)}.b-refused{background:var(--bad)}.b-hole{background:var(--hole)}.b-locked{background:var(--bad)}.b-info{background:var(--info)}.b-mis{background:#111}
.ans{font:13.5px ui-monospace,Menlo,monospace;color:var(--ink2);margin-top:4px;word-break:break-word}
details{margin-top:4px}summary{cursor:pointer;color:var(--mute);font-size:13.5px}
details div{font:12.5px ui-monospace,Menlo,monospace;color:var(--ink2);margin:3px 0;word-break:break-word}
.mis{color:var(--bad);font-weight:700}.foot{color:var(--mute);font-size:13.5px;margin-top:30px}
.empty{color:var(--mute);font-style:italic}
</style></head><body><div class="w">
<h1>A copied token is not enough</h1>
<p class="lede">An AI agent's token used to be all anyone needed to renew it, cancel it or hand its
permissions on. Now the token names the agent's key, and each of those actions needs a fresh note
signed with that key. Pick a broker and run the same steps against it.</p>

<div class="panel">
 <div class="switch">
  <div class="opt" id="opt-before" onclick="pick('before')"><b>Before the fix</b><span><i class="dot" id="dot-before"></i><span id="st-before">checking…</span></span></div>
  <div class="opt on" id="opt-after" onclick="pick('after')"><b>After the fix</b><span><i class="dot" id="dot-after"></i><span id="st-after">checking…</span></span></div>
 </div>
 <button class="run" id="run" onclick="run()">Run the walk-through</button>
 <div class="legend">
  <span><i class="sw" style="background:var(--good)"></i>honest agent works</span>
  <span><i class="sw" style="background:var(--bad)"></i>thief or old-style call refused, or agent locked out</span>
  <span><i class="sw" style="background:var(--hole)"></i>the hole: the thief got through</span>
  <span><i class="sw" style="background:var(--info)"></i>a reading</span>
 </div>
</div>

<div id="out"><p class="empty">Nothing run yet. Tokens, keys and proofs are only ever shown as their first 10 characters and their length.</p></div>
<p class="foot">Served by the P0-2 test program on this computer only (127.0.0.1). It talks to the brokers named above and nothing else.</p>
</div>
<script>
let choice = "after";
const SECTIONS = [
 ["chain", "1. Agents A → B → C hand work along", "Each agent proves its own key. Each handed-on token should name the key of the agent that received it."],
 ["thief", "2. A thief with a copied token", "The thief has the agent's token (from a log, a chat, a screen) and a key of its own, but not the agent's key. It tries to renew, cancel and hand on the token."],
 ["victims", "3. The real agents carry on", "After the thief's tries, each real agent uses its own token and key."],
 ["oldstyle", "4. An app still on today's SDK", "Today's published SDK throws the key away and sends the token alone. After the fix it gets a clear refusal until it is updated."]];
const BADGE = {good:"works", refused:"refused", hole:"thief got through", locked:"blocked", info:"reading"};
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]))}
function pick(c){choice=c;for(const k of ["before","after"])document.getElementById("opt-"+k).classList.toggle("on",k===c)}
async function status(){
 try{const r=await fetch("/status");const s=await r.json();
  for(const k of ["before","after"]){const b=s[k];const d=document.getElementById("dot-"+k);
   d.className="dot "+(b.answers?"up":"down");
   document.getElementById("st-"+k).textContent=(b.label)+" · "+b.url+" · "+(b.answers?"answers":(b.configured?"does not answer":"not set up"));}
 }catch(e){}
}
function rowHtml(r){
 const mis = r.checks.some(c=>!c.ok);
 let h = `<div class="row ${esc(r.tone)}"><div class="top"><div class="title">${esc(r.title)}<span class="badge b-${esc(r.tone)}">${esc(BADGE[r.tone]||r.tone)}</span>${mis?'<span class="badge b-mis">MISMATCH</span>':''}</div><div class="who">${esc(r.actor)}</div></div>`;
 if(r.answer) h += `<div class="ans">→ ${esc(r.answer)}</div>`;
 const det = r.sent.map(s=>"sent: "+s).concat(r.notes.map(n=>"note: "+n)).concat(r.checks.map(c=>`check: ${c.label}: expected ${c.expected}, got ${c.got}: ${c.ok?"MATCH":"MISMATCH"}`));
 if(det.length) h += `<details><summary>details (${r.checks.length} checks)</summary>${det.map(d=>`<div class="${d.endsWith("MISMATCH")?"mis":""}">${esc(d)}</div>`).join("")}</details>`;
 return h + "</div>";
}
async function run(){
 const btn=document.getElementById("run");btn.disabled=true;btn.textContent="Running… (about ten seconds)";
 const out=document.getElementById("out");
 try{
  const r=await fetch("/run",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({broker:choice})});
  const d=await r.json();
  if(!r.ok){out.innerHTML=`<div class="summary bad">${esc(d.error||("HTTP "+r.status))}</div>`;return}
  let h=`<div class="summary ${d.failed?"bad":"ok"}">${esc(d.label)}: ${esc(d.result)}</div>`;
  for(const [key,title,why] of SECTIONS){
   const rows=d.rows.filter(x=>x.section===key);if(!rows.length)continue;
   h+=`<h2>${esc(title)}</h2><p class="why">${esc(why)}</p>`;
   if(key==="chain"&&d.chain){h+='<div class="chain">'+d.chain.map((n,i)=>(i?'<span class="arrow">→</span>':'')+`<div class="node"><b>${esc(n.agent)}</b><small>key ${esc(n.fingerprint)}</small><small>token names this key: ${esc(n.names_key)}</small></div>`).join("")+"</div>"}
   h+=rows.map(rowHtml).join("");
  }
  out.innerHTML=h;
 }catch(e){out.innerHTML=`<div class="summary bad">The run did not finish: ${esc(e)}</div>`}
 finally{btn.disabled=false;btn.textContent="Run the walk-through";status()}
}
status();
</script></body></html>
"""


def demo_command(port: int, root: Path) -> int:
    """Serves the owner's demo page on 127.0.0.1:PORT (plan T10, story P02-D1).

    Standard library only (http.server): one page, three routes, no framework to audit.
    Guards, because a local web server is still reachable from any page in the browser:
      - bound to 127.0.0.1 only;
      - the Host header must be 127.0.0.1:PORT or localhost:PORT (stops DNS-rebinding pages);
      - POST /run needs Content-Type application/json, which a cross-site page cannot send
        without a CORS preflight this server never approves;
      - one run at a time; each run uses a fresh folder under the work folder, linked so
        `scan` knows its secrets; nothing secret is ever put in a response (prefixes only)."""
    brokers = {
        "after": {"label": "After the fix (this branch)", "url": os.environ.get("BROKER_URL", "http://127.0.0.1:18082"),
                  "id": os.environ.get("P02_CLIENT_ID"), "secret": os.environ.get("P02_CLIENT_SECRET")},
        "before": {"label": "Before the fix (previous version)", "url": os.environ.get("P02_PREV_URL", "http://127.0.0.1:18083"),
                   "id": os.environ.get("P02_PREV_CLIENT_ID"), "secret": os.environ.get("P02_PREV_CLIENT_SECRET")},
    }
    main_ws = Workspace(root)
    run_lock = threading.Lock()
    allowed_hosts = {f"127.0.0.1:{port}", f"localhost:{port}"}

    def status() -> dict[str, Any]:
        out = {}
        for k, b in brokers.items():
            ans = Broker(b["url"], None, None, main_ws).health()
            out[k] = {"label": b["label"], "url": b["url"], "answers": ans.status == 200,
                      "configured": bool(b["id"] and b["secret"])}
        return out

    def run(which: str) -> tuple[int, dict[str, Any]]:
        b = brokers[which]
        if not (b["id"] and b["secret"]):
            return 400, {"error": f"{b['label']}: app credentials are not set (register the app first)"}
        ws = Workspace(root / "demo-runs" / f"{which}-{time.strftime('%H%M%S')}-{secrets.token_hex(2)}", app_cache=root)
        main_ws.link(ws.root)
        rep = Reporter(echo=False)
        act = Actions(Broker(b["url"], b["id"], b["secret"], ws), ws, rep)
        try:
            chain = walkthrough(act, expect_hole=(which == "before"))
        except (RuntimeError, UsageError) as exc:
            return 502, {"error": f"{b['label']}: {exc}"}
        total, failed = rep.totals
        print(f"demo run against {which}: {rep.result_line()}", flush=True)
        return 200, {"broker": which, "label": b["label"], "rows": [asdict(r) for r in rep.rows],
                     "chain": chain, "checks": total, "failed": failed, "result": rep.result_line()}

    class Handler(BaseHTTPRequestHandler):
        server_version = "p02-demo"

        def log_message(self, fmt: str, *args: Any) -> None:  # request lines only; no bodies
            sys.stderr.write("demo: " + (fmt % args) + "\n")

        def _send(self, code: int, body: bytes, ctype: str) -> None:
            self.send_response(code)
            self.send_header("Content-Type", ctype)
            self.send_header("Content-Length", str(len(body)))
            self.send_header("Cache-Control", "no-store")
            self.send_header("X-Content-Type-Options", "nosniff")
            self.send_header("Referrer-Policy", "no-referrer")
            self.send_header("Content-Security-Policy",
                             "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; "
                             "connect-src 'self'; frame-ancestors 'none'")
            self.end_headers()
            self.wfile.write(body)

        def _json(self, code: int, obj: Any) -> None:
            self._send(code, json.dumps(obj).encode(), "application/json")

        def _host_ok(self) -> bool:
            if self.headers.get("Host", "") in allowed_hosts:
                return True
            self._json(403, {"error": "this page answers on 127.0.0.1 only"})
            return False

        def do_GET(self) -> None:
            if not self._host_ok():
                return
            if self.path == "/":
                self._send(200, DEMO_HTML.encode(), "text/html; charset=utf-8")
            elif self.path == "/status":
                self._json(200, status())
            else:
                self._json(404, {"error": "not found"})

        def do_POST(self) -> None:
            if not self._host_ok():
                return
            if self.path != "/run":
                self._json(404, {"error": "not found"})
                return
            if self.headers.get("Content-Type", "").split(";")[0].strip() != "application/json":
                self._json(415, {"error": "JSON only"})
                return
            try:
                length = int(self.headers.get("Content-Length", "0") or 0)
            except ValueError:  # review N3: a bad header gets 400, not a dead handler thread
                length = -1
            if not 0 <= length <= 1024:
                self._json(400, {"error": "bad Content-Length"})
                return
            try:
                which = json.loads(self.rfile.read(length) or b"{}").get("broker")
            except (ValueError, AttributeError):
                which = None
            if which not in brokers:
                self._json(400, {"error": 'broker must be "before" or "after"'})
                return
            if not run_lock.acquire(blocking=False):
                self._json(409, {"error": "a run is already going"})
                return
            try:
                code, obj = run(which)
            finally:
                run_lock.release()
            self._json(code, obj)

    server = ThreadingHTTPServer(("127.0.0.1", port), Handler)
    print(f"demo page: http://127.0.0.1:{port}/  (after: {brokers['after']['url']}, before: {brokers['before']['url']}); Ctrl-C stops it",
          flush=True)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()
    return 0


# ------------------------------------------------------------------------------------ command line


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(prog="p02", description="P0-2 test-and-demo program (agent tokens bound to the agent's key)")
    p.add_argument("--work", help="work folder (default: $P02_CLIENT_WORK)")
    sub = p.add_subparsers(dest="cmd", required=True)

    s = sub.add_parser("check", help="versions, fingerprint vector, proof self-check, broker health")
    s.add_argument("--offline", action="store_true")

    s = sub.add_parser("agent", help="app invites, agent registers and keeps its key")
    s.add_argument("name")
    s.add_argument("--max-ttl", type=int, default=300)
    s.add_argument("--scope", default="read:data:*")
    s.add_argument("--expect-cnf", choices=["yes", "no"], default="yes")

    s = sub.add_parser("show", help="outside service: what validate says about NAME's token")
    s.add_argument("name")
    s.add_argument("--expect-valid", choices=["yes", "no"], default="yes")
    s.add_argument("--expect-cnf", choices=["yes", "no"], default="yes")

    s = sub.add_parser("id", help="NAME's agent id only")
    s.add_argument("name")

    for route in ("renew", "release"):
        s = sub.add_parser(route)
        s.add_argument("name")
        s.add_argument("--proof", default="own")
        s.add_argument("--expect", type=int)
        s.add_argument("--code")

    s = sub.add_parser("delegate")
    s.add_argument("name")
    s.add_argument("--to", required=True)
    s.add_argument("--scope", required=True)
    s.add_argument("--as", dest="as_name")
    s.add_argument("--proof", default="own")
    s.add_argument("--save-proof")
    s.add_argument("--expect", type=int)
    s.add_argument("--code")

    s = sub.add_parser("make-proof", help="make a correct proof, save it, do not send it")
    s.add_argument("name")
    s.add_argument("--route", choices=list(ROUTES), required=True)
    s.add_argument("--save", required=True)

    s = sub.add_parser("replay", help="send a saved proof with NAME's current token")
    s.add_argument("name")
    s.add_argument("route", choices=list(ROUTES))
    s.add_argument("--proof-label", required=True)
    s.add_argument("--to")
    s.add_argument("--scope")
    s.add_argument("--expect", type=int)
    s.add_argument("--code")

    s = sub.add_parser("keygen", help="a key of the thief's own, no token")
    s.add_argument("name")

    s = sub.add_parser("copy-token", help="copy only NAME's current token into another work folder")
    s.add_argument("name")
    s.add_argument("--to-work", required=True)

    s = sub.add_parser("oldstyle", help="delegate, renew, release with the token only")
    s.add_argument("name")
    s.add_argument("--to", required=True)
    s.add_argument("--expect-works", action="store_true", help="the broker before the fix: every call works")

    s = sub.add_parser("thief-suite")
    s.add_argument("--expect-hole", action="store_true")

    s = sub.add_parser("service", help="separate outside service that trusts validate")
    s.add_argument("name")
    s.add_argument("--token", choices=["current", "previous"], default="current")
    s.add_argument("--expect", choices=["accepted", "refused"])

    s = sub.add_parser("scan", help="count secrets in files and folders (values never shown)")
    s.add_argument("paths", nargs="+")

    s = sub.add_parser("demo", help="serve the demo page on 127.0.0.1")
    s.add_argument("--port", type=int, default=8099)
    return p


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)  # argparse exits 2 on a usage error
    # No default work folder (review S3): a default in the current folder put live keys and
    # tokens in the repo folder whenever env.sh was not sourced. Every command that keeps state
    # needs --work or P02_CLIENT_WORK (env.sh sets it under $TMPDIR); only check runs without.
    work = args.work or os.environ.get("P02_CLIENT_WORK")
    if not work and args.cmd != "check":
        print("usage error: no work folder. Pass --work DIR or set P02_CLIENT_WORK (source env.sh); "
              "it holds keys and tokens, so keep it outside the repo.", file=sys.stderr)
        return 2
    root = Path(work) if work else Path()
    broker_url = os.environ.get("BROKER_URL", "http://127.0.0.1:18082")
    rep = Reporter(echo=True)
    try:
        if args.cmd == "demo":
            return demo_command(args.port, root)
        if args.cmd == "check":
            check_command(rep, broker_url, args.offline)
        else:
            ws = Workspace(root)
            if args.cmd == "id":
                print(ws.need_holding(args.name).agent_id)
                return 0
            if args.cmd == "scan":
                scan_command(rep, ws, args.paths)
            else:
                broker = Broker(broker_url, os.environ.get("P02_CLIENT_ID"), os.environ.get("P02_CLIENT_SECRET"), ws)
                act = Actions(broker, ws, rep)
                run_command(act, args)
    except UsageError as exc:
        print(f"usage error: {exc}", file=sys.stderr)
        return 2
    except RuntimeError as exc:
        row = rep.start("Could not continue", "program")
        rep.check(row, "step completed", "yes", f"no: {exc}", ok=False)
        rep.done(row)
    print(rep.result_line())
    return 0 if rep.totals[1] == 0 else 1


def run_command(act: Actions, a: argparse.Namespace) -> None:
    if a.cmd == "agent":
        act.register(a.name, scope=a.scope, max_ttl=a.max_ttl, expect_cnf=a.expect_cnf)
    elif a.cmd == "show":
        act.show(a.name, expect_valid=a.expect_valid, expect_cnf=a.expect_cnf)
    elif a.cmd == "renew":
        act.renew(a.name, proof=a.proof, expect=a.expect, code=a.code, actor=_actor(a.proof))
    elif a.cmd == "release":
        act.release(a.name, proof=a.proof, expect=a.expect, code=a.code, actor=_actor(a.proof))
    elif a.cmd == "delegate":
        act.delegate(a.name, a.to, a.scope, as_name=a.as_name, proof=a.proof, save_proof=a.save_proof,
                     expect=a.expect, code=a.code, actor=_actor(a.proof))
    elif a.cmd == "make-proof":
        act.make_proof_saved(a.name, a.route, a.save)
    elif a.cmd == "replay":
        act.replay(a.name, a.route, a.proof_label, a.to, a.scope, a.expect, a.code)
    elif a.cmd == "keygen":
        act.keygen(a.name)
    elif a.cmd == "copy-token":
        act.copy_token(a.name, Path(a.to_work))
    elif a.cmd == "oldstyle":
        act.oldstyle(a.name, a.to, expect_works=a.expect_works)
    elif a.cmd == "thief-suite":
        act.thief_suite(expect_hole=a.expect_hole)
    elif a.cmd == "service":
        act.service(a.name, which=a.token, expect=a.expect)


def _actor(proof: str) -> str:
    if proof == "own":
        return "agent"
    if proof.startswith("fault:"):
        return "security reviewer"
    return "thief"


if __name__ == "__main__":
    sys.exit(main())
