# P04-PC4 — The published Python package installs [PRECONDITION]

**Who:** The developer who will play the outside Python agent and the outside Python service in story P04-S8.

**What:** Make a fresh Python virtual environment and install the `agentwrit` package from the public package index, exactly as a customer would. Record the version installed.

**Why:** Story P04-S8 is our proof that software we do not control still works after this fix. If the package will not install, that proof cannot be made and the owner must hear it, not see the story quietly skipped.

**How to run:** Check the Python version, create the virtual environment in the work folder, install the package, and show its version.

**Expected:** Python 3.10 or newer; the install succeeds; a version is printed.

## Test Output

### Fresh virtual environment, install from the public index
```
$ python3 --version; python3 -m venv "$P4_WORK/venv"; "$P4_WORK/venv/bin/pip" install -q agentwrit 2>&1 | grep -v "notice"; "$P4_WORK/venv/bin/pip" show agentwrit | head -3
Python 3.13.5

Name: agentwrit
Version: 0.3.0
Summary: Python SDK for the AgentWrit broker -- ephemeral scoped credentials for AI agents via Ed25519 challenge-response
ERROR: Pipe to stdout was broken
Exception ignored on flushing sys.stdout:
BrokenPipeError: [Errno 32] Broken pipe
[command exit status: 0]
```

## Verdict

PASS — Python 3.13.5; agentwrit 0.3.0 installed from the public package index into a fresh virtual environment. (The 'broken pipe' lines are from cutting pip's output to three lines with head; they are not an install error.)
