# P07-PC4 — The published Python package installs [PRECONDITION]

**Who:** The developer who will play the outside Python agent and service in P07-S10.

**What:** Make a fresh Python virtual environment and install the `agentwrit` package from the public package index, as a customer would, and record its version.

**Why:** P07-S10 is the proof from outside the broker that a customer's service sees handed-on access end with its source. Without the package that proof cannot be made, and the owner must hear it.

**How to run:** Check the Python version, create the virtual environment in the work folder, install the package, and show its version.

**Expected:** Python 3.10 or newer; the install succeeds; a version is printed.

## Test Output

### Fresh virtual environment, install from the public index (once, both modes)
```
$ python3 --version; python3 -m venv "$P7_WORK/venv"; "$P7_WORK/venv/bin/pip" install -q agentwrit 2>&1 | grep -v notice; "$P7_WORK/venv/bin/pip" show agentwrit > "$P7_WORK/pipshow.txt"; grep -E "^(Name|Version):" "$P7_WORK/pipshow.txt"
Python 3.13.5

Name: agentwrit
Version: 0.3.0
[command exit status: 0]
```

## Verdict

PASS — Python 3.13.5; agentwrit 0.3.0 installed from the public package index into a fresh virtual environment.
