# A8-S5 — The published Python SDK still works and raises no false alarm [ACCEPTANCE]

**Mode:** both (Container section first, VPS section second)

**Who:** A developer's application using our published `agentwrit` Python package (version 0.3.0, from PC1) in the normal way: software outside our control. The operator then counts reuse entries.

**What:** The program signs in as the app, creates an agent (the package makes and uses an invitation under the hood), and asks the broker to check the agent's token.

**Why:** The alarm must not fire on normal use. If the package's ordinary flow wrote a reuse entry, every customer's log would fill with false alarms and real ones would be missed. And the package must still work after the upgrade.

**How to run:** Source the environment file. Write the SDK program from the story to a file outside the repo and run it with `uv`, which installs the published package from the public index. Then the operator counts reuse entries with `awrit`.

**Expected:** The program prints "SDK agent created: yes" and "valid = True". The operator's count stays at 11, unchanged since S4.

## Test Output — Container mode

### container: the published SDK creates an agent; operator counts
```
$ cat > "$A8_WORK/sdk_consumer.py" << 'PY'   # the program exactly as written in the story (A8-S5 step 1), not repeated here
$ env A8_APP_JSON="$A8_WORK/app.json" uv run --no-project --with agentwrit python "$A8_WORK/sdk_consumer.py"
SDK agent created: yes
validate after create, valid = True
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 11
[command exit status: 0]
```

### container verdict

PASS (Container) — The published `agentwrit` 0.3.0 package signed in, created an agent (making and using an invitation inside the package) and the broker confirmed the agent's token is valid ("valid = True"). The operator's reuse count stayed at 11, unchanged since S4: normal use raises no false alarm.

## Test Output — VPS mode

### vps: the published SDK creates an agent; operator counts
```
$ cat > "$A8_WORK/sdk_consumer.py" << 'PY'   # the program exactly as written in the story (A8-S5 step 1), not repeated here
$ env A8_APP_JSON="$A8_WORK/app.json" uv run --no-project --with agentwrit python "$A8_WORK/sdk_consumer.py"
SDK agent created: yes
validate after create, valid = True
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 11
[command exit status: 0]
```

### vps verdict

PASS (VPS) — The published `agentwrit` 0.3.0 package created an agent and the broker confirmed its token is valid ("valid = True"). The reuse count stayed at 11, unchanged since S4: no false alarm.

---

# Run on f244dba

The banner at the top of this file applies, with one change: the count must stay at **3** (unchanged since S4), not 11, because f244dba writes one entry per invitation per minute.

## Test Output — Container mode (f244dba)

### container (f244dba): the published SDK creates an agent; operator counts
```
$ sed -n "/^     cat > \"\$A8_WORK\/sdk_consumer.py\"/,/^     PY\$/p" .plans/security-tests/bp-a8-launch-token-reuse-audit/user-stories.md | sed "1d;\$d" | sed "s/^     //" > "$A8_WORK/sdk_story.py"; diff "$A8_WORK/sdk_story.py" "$A8_WORK/sdk_consumer.py" && echo "program identical to the story text"
program identical to the story text
[command exit status: 0]
$ env A8_APP_JSON="$A8_WORK/app.json" uv run --no-project --with agentwrit python "$A8_WORK/sdk_consumer.py"
SDK agent created: yes
validate after create, valid = True
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
```

### container (f244dba) verdict

PASS (Container, f244dba) — The published `agentwrit` 0.3.0 package created an agent and the broker confirmed its token valid ("valid = True"). The count stayed at 3: no false alarm.

## Test Output — VPS mode (f244dba)

### vps (f244dba): the published SDK creates an agent; operator counts
```
$ sed -n "/^     cat > \"\$A8_WORK\/sdk_consumer.py\"/,/^     PY\$/p" .plans/security-tests/bp-a8-launch-token-reuse-audit/user-stories.md | sed "1d;\$d" | sed "s/^     //" > "$A8_WORK/sdk_story.py"; diff "$A8_WORK/sdk_story.py" "$A8_WORK/sdk_consumer.py" && echo "program identical to the story text"
program identical to the story text
[command exit status: 0]
$ env A8_APP_JSON="$A8_WORK/app.json" uv run --no-project --with agentwrit python "$A8_WORK/sdk_consumer.py"
SDK agent created: yes
validate after create, valid = True
[command exit status: 0]
$ a8_reuse_count
launch_token_reused entries: 3
[command exit status: 0]
```

### vps (f244dba) verdict

PASS (VPS, f244dba) — The published `agentwrit` 0.3.0 package created an agent, token valid ("valid = True"). The count stayed at 3: no false alarm.
