# RL-PC5 — Python SDK installs from the public package index [PRECONDITION]

**Mode:** both (installed once, used in both modes)

**Who:** The developer who will play the outside consumer in RL-S11.

**What:** Make a fresh, empty Python environment, install the published `agentwrit` package from the public package index (the same place any customer gets it), import it and record its version.

**Why:** RL-S11 is our proof that software we do not control still works after this change. If the package does not install, that proof cannot be made, and the owner must hear it rather than see the story quietly skipped.

**How to run:** Check the Python version, create a fresh virtual environment in the test work folder, install `agentwrit` with pip, show the installed version, and import it.

**Expected:** Python is 3.10 or newer, the install succeeds, and the import prints `agentwrit`. The installed version is recorded (the docs say v0.3.0).

## Test Output

### Fresh environment, install, import
```
$ python3 --version; python3 -m venv "$RL_WORK/venv"; "$RL_WORK/venv/bin/pip" install agentwrit 2>&1 | tail -2; "$RL_WORK/venv/bin/pip" show agentwrit | head -3; "$RL_WORK/venv/bin/python" -c "import agentwrit; print(agentwrit.__name__)"
Python 3.13.5
[notice] A new release of pip is available: 25.1.1 -> 26.3.1
[notice] To update, run: $RL_WORK/venv/bin/python3 -m pip install --upgrade pip
Name: agentwrit
Version: 0.3.0
Summary: Python SDK for the AgentWrit broker -- ephemeral scoped credentials for AI agents via Ed25519 challenge-response
ERROR: Pipe to stdout was broken
Exception ignored on flushing sys.stdout:
BrokenPipeError: [Errno 32] Broken pipe
agentwrit
[command exit status: 0]
```

## Verdict

PASS — Python 3.13.5; `agentwrit` 0.3.0 installed from the public package index into a fresh environment; the import printed `agentwrit`. (The "broken pipe" lines are from cutting `pip show` short with `head` in the test command, not from the package.)
