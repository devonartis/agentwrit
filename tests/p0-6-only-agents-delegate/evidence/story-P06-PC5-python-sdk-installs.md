# P06-PC5 — The published Python package installs [PRECONDITION]

**Who:** The developer who will play the outside Python app and the outside Python service in story P06-S10.

**What:** Make a fresh Python virtual environment and install the `agentwrit` package from the public package index, exactly as a customer would, and record its version.

**Why:** P06-S10 is our proof that software we do not control still works after this fix and never receives operator or app power. If the package will not install, that proof cannot be made, and the owner must hear it rather than see the story quietly skipped.

**How to run:** Check the Python version, create the virtual environment in the work folder, install the package, and show its version.

**Expected:** Python 3.10 or newer; the install succeeds; a version is printed.

## Test Output

### Fresh virtual environment, install from the public index (once, both modes)
```
$ python3 --version; python3 -m venv "$P6_WORK/venv"; "$P6_WORK/venv/bin/pip" install -q agentwrit 2>&1 | grep -v notice; "$P6_WORK/venv/bin/pip" show agentwrit > "$P6_WORK/pipshow.txt"; head -2 "$P6_WORK/pipshow.txt"
Python 3.13.5

Name: agentwrit
Version: 0.3.0
[command exit status: 0]
```

## Verdict

PASS — Python 3.13.5; agentwrit 0.3.0 installed from the public package index into a fresh virtual environment.
