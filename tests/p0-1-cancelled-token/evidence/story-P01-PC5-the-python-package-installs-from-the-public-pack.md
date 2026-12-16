# P01-PC5 — The Python package installs from the public package index [PRECONDITION]

**Persona:** Developer · **Tool:** Python 3.10+, `pip` · **Mode:** both (installed once)

Who: The developer who will play the outside service in P01-S5.

What: Make a fresh virtual environment in `$CT_WORK/venv`, install `agentwrit` from the public package index, and import it. Record the installed version.

Why: P01-S5 is our proof that software we do not control relies on the fix correctly. If the package will not install, that proof cannot be made, and the owner must hear it rather than see the story quietly skipped.

How to run: `python3 --version`; `python3 -m venv "$CT_WORK/venv"`; `"$CT_WORK/venv/bin/pip" install agentwrit`; `"$CT_WORK/venv/bin/pip" show agentwrit`; `"$CT_WORK/venv/bin/python" -c "import agentwrit; print(agentwrit.__name__)"`.

Expected: Python 3.10 or newer; install succeeds; the import prints `agentwrit`. Record the version actually installed (the docs name v0.3.0).

## Test Output

### Python version
```
$ python3 --version
Python 3.13.5
[command exit status: 0]
```

### Make a fresh virtual environment
```
$ sh -c python3 -m venv "$CT_WORK/venv"

[command exit status: 0]
```

### Install the published agentwrit package
```
$ sh -c "$CT_WORK/venv/bin/pip" install agentwrit
Collecting agentwrit
  Downloading agentwrit-0.3.0-py3-none-any.whl.metadata (13 kB)
Collecting cryptography>=42.0 (from agentwrit)
  Downloading cryptography-51.0.0-cp311-abi3-macosx_11_0_arm64.whl.metadata (4.5 kB)
Collecting httpx>=0.27 (from agentwrit)
  Downloading httpx-0.29.0-py3-none-any.whl.metadata (7.1 kB)
Collecting cffi>=2.0.0 (from cryptography>=42.0->agentwrit)
  Using cached cffi-2.1.1-cp313-cp313-macosx_11_0_arm64.whl.metadata (2.5 kB)
Collecting pycparser (from cffi>=2.0.0->cryptography>=42.0->agentwrit)
  Using cached pycparser-3.12-py3-none-any.whl.metadata (9.7 kB)
Collecting anyio (from httpx>=0.27->agentwrit)
  Using cached anyio-4.16.0-py3-none-any.whl.metadata (4.7 kB)
Collecting certifi (from httpx>=0.27->agentwrit)
  Downloading certifi-2026.11.20-py3-none-any.whl.metadata (2.5 kB)
Collecting httpcore==1.* (from httpx>=0.27->agentwrit)
  Downloading httpcore-1.0.9-py3-none-any.whl.metadata (21 kB)
Collecting idna (from httpx>=0.27->agentwrit)
  Using cached idna-3.20-py3-none-any.whl.metadata (7.2 kB)
Collecting h11>=0.16 (from httpcore==1.*->httpx>=0.27->agentwrit)
  Using cached h11-0.16.0-py3-none-any.whl.metadata (8.3 kB)
Collecting typing_extensions>=4.16.0 (from anyio->httpx>=0.27->agentwrit)
  Using cached typing_extensions-4.16.0-py3-none-any.whl.metadata (3.3 kB)
Downloading agentwrit-0.3.0-py3-none-any.whl (21 kB)
Downloading cryptography-51.0.0-cp311-abi3-macosx_11_0_arm64.whl (4.0 MB)
   ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ 4.0/4.0 MB 12.8 MB/s eta 0:00:00
Using cached cffi-2.1.1-cp313-cp313-macosx_11_0_arm64.whl (184 kB)
Downloading httpx-0.29.0-py3-none-any.whl (73 kB)
Downloading httpcore-1.0.9-py3-none-any.whl (78 kB)
Using cached h11-0.16.0-py3-none-any.whl (37 kB)
Using cached anyio-4.16.0-py3-none-any.whl (134 kB)
Using cached idna-3.20-py3-none-any.whl (69 kB)
Using cached typing_extensions-4.16.0-py3-none-any.whl (45 kB)
Downloading certifi-2026.11.20-py3-none-any.whl (127 kB)
Using cached pycparser-3.12-py3-none-any.whl (62 kB)
Installing collected packages: typing_extensions, pycparser, idna, h11, certifi, httpcore, cffi, anyio, httpx, cryptography, agentwrit

Successfully installed agentwrit-0.3.0 anyio-4.16.0 certifi-2026.11.20 cffi-2.1.1 cryptography-51.0.0 h11-0.16.0 httpcore-1.0.9 httpx-0.29.0 idna-3.20 pycparser-3.12 typing_extensions-4.16.0

[notice] A new release of pip is available: 25.1.1 -> 26.3
[notice] To update, run: $CT_WORK/venv/bin/python3 -m pip install --upgrade pip
[command exit status: 0]
```

### Record the installed version
```
$ sh -c "$CT_WORK/venv/bin/pip" show agentwrit
Name: agentwrit
Version: 0.3.0
Summary: Python SDK for the AgentWrit broker -- ephemeral scoped credentials for AI agents via Ed25519 challenge-response
Home-page: 
Author: 
Author-email: 
License: MIT
Location: $CT_WORK/venv/lib/python3.13/site-packages
Requires: cryptography, httpx
Required-by: 
[command exit status: 0]
```

### Import the package
```
$ sh -c "$CT_WORK/venv/bin/python" -c "import agentwrit; print(agentwrit.__name__)"
agentwrit
[command exit status: 0]
```

## Verdict

PASS — Python 3.13.5; the published `agentwrit` package installed from the public index (version 0.3.0, the version the docs name) and imports.
