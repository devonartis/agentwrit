# Somebody outside checks the audit log: live test, container mode

**Who:** an operator, an application and its agents, and an auditor who does not trust the broker. The auditor has a folder with the exported file and the script, the docs, and nothing else.  
**What:** three versions of the broker write one log. The operator exports it and the auditor checks the file. Then somebody changes the database file in different ways, and the auditor checks again.  
**Why:** before this, our own instructions gave the wrong answer: an honest log looked forged. After a few false alarms nobody looks any more, and a real forgery passes.  
**How to run:** `uv run --no-project tests/audit-log-recipe/live.py container`  
**Expected:** no problems on every honest log. Every change is found: eleven by the script alone, two more with the line the auditor kept. A file that is not a whole log is refused, not judged. Every row PASS.  
In the tables, 200 is the broker's code for yes. The script exits with 0 for no problems, 1 for problems, 2 for a file it cannot check. A fingerprint is the entry's `hash`.  
Run 2026-12-23 21:20 at commit 60c39c6. Earlier versions: v1.0.0, last release (805ce2c).

## E1 [PRECONDITION]: a new database

**Who:** Operator, an app and its agents, an auditor  
**Why it matters:** The starting point.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the broker starts | True | True | PASS |
| the app signs in, two agents sign up, one hands access to the other | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator: `awrit audit export` exits with | 0 | 0 | PASS |
| auditor: `python3 check_audit_log.py audit.json` exits with | 0 | 0 | PASS |

## E2 [ACCEPTANCE]: a log that three versions wrote

**Who:** Operator; an outside auditor who has the file, the script and the docs  
**Why it matters:** If the check raises an alarm on an honest log, people stop looking, also when an alarm is real.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the last release: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| this version starts on that log | True | True | PASS |
| this version: the app and its agents work | [200, 200, 200, 200] | [200, 200, 200, 200] | PASS |
| operator: the export exits with | 0 | 0 | PASS |
| the file has new and old entries, and one with a byte that is not text | [True, True, 1] | [True, True, 1] | PASS |
| auditor: the script exits with | 0 | 0 | PASS |
| auditor: it counts the entries, one old gap and no problems | True | True | PASS |
| the last id and fingerprint are those in the broker's own log line | evt-000043=a002b54306d21c9ef0e021514fecb805312c6b07105fa3fe342627d92e6d5d1a | evt-000043=a002b54306d21c9ef0e021514fecb805312c6b07105fa3fe342627d92e6d5d1a | PASS |

```
note: evt-000010: entries are missing before it. Early versions could lose some, so this alone proves nothing
note: evt-000007: holds a byte that is not text, so its own hash cannot be checked. Unchanged since evt-000027
41 entries, 24 under the old rule, 1 old gaps, 0 problems
last: evt-000043=a002b54306d21c9ef0e021514fecb805312c6b07105fa3fe342627d92e6d5d1a
```

## E3 [ACCEPTANCE]: following only the words in the docs

**Who:** The auditor, with a program of their own  
**Why it matters:** The words in the docs were wrong before. Nobody has to trust our script if the words are right.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| step 1 on the new entry evt-000042 | 957cbecf15697e0471883c3f33ae1817bfe1043274eb69fe01d1de37573895ef | 957cbecf15697e0471883c3f33ae1817bfe1043274eb69fe01d1de37573895ef | PASS |
| step 2 on the old entry evt-000026 | 47970b350ca870ccf375524ca7bf9ff39d8fe0a2d9d1f5f33fea844ca52b5bdb | 47970b350ca870ccf375524ca7bf9ff39d8fe0a2d9d1f5f33fea844ca52b5bdb | PASS |
| step 3 on the first entry, and on evt-000042 | ['0000000000000000000000000000000000000000000000000000000000000000', 'dfcd2d7ab7c5dd7746c4f3c941fff17e73e828bf94dbc49627a6ba24ca011fbf'] | ['0000000000000000000000000000000000000000000000000000000000000000', 'dfcd2d7ab7c5dd7746c4f3c941fff17e73e828bf94dbc49627a6ba24ca011fbf'] | PASS |
| step 4 on the seal evt-000027 | 7d33fa839709ce521262bccabfe2c283445b02dcce39e447ea404e4b622b5a92 | 7d33fa839709ce521262bccabfe2c283445b02dcce39e447ea404e4b622b5a92 | PASS |

## E4 [ACCEPTANCE]: the database file is changed, in eleven ways

**Who:** Somebody with access to the server; the operator; the auditor  
**Why it matters:** A changed record can blame the wrong person, or nobody. The auditor must find it without asking the broker.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| a new entry names another agent: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| a new entry is removed: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| a new entry is changed and given a fingerprint of the old kind: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| an old entry is removed: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| an old entry is divided differently, its fingerprint still fits: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| the seal is removed: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| a time is replaced by a word: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| a number is replaced by a word: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| the last entry is renamed to text that imitates a good result: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| the last entry gets a number far too high: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| the last entry's id is stored as bytes that are not text: the broker says; the export exits with; the script exits with | ['degraded', 0, 1] | ['degraded', 0, 1] | PASS |
| every line of the output is one the script wrote, in plain letters | True | True | PASS |
| two ids are stored as bytes and read the same, so nothing was changed: the broker says; the script exits with | ['ok', 0] | ['ok', 0] | PASS |
| the export has every entry of E2 in the same order | True | True | PASS |

```
# a new entry names another agent
PROBLEM: evt-000037: changed after it was written

# a new entry is removed
PROBLEM: evt-000038: does not follow the entry before it. One was removed, changed or replaced, or this file is a filtered search

# a new entry is changed and given a fingerprint of the old kind
PROBLEM: evt-000038: does not follow the entry before it. One was removed, changed or replaced, or this file is a filtered search

# an old entry is removed
PROBLEM: evt-000027: this seal does not fit the entries before it. One was changed, removed or added

# an old entry is divided differently, its fingerprint still fits
PROBLEM: evt-000027: this seal does not fit the entries before it. One was changed, removed or added

# the seal is removed
PROBLEM: evt-000028: does not follow the entry before it. One was removed, changed or replaced, or this file is a filtered search

# a time is replaced by a word
PROBLEM: evt-000037: changed after it was written

# a number is replaced by a word
PROBLEM: evt-000042: changed after it was written

# the last entry is renamed to text that imitates a good result
PROBLEM: "evt-000001\n0 problems\nlast: evt-000001=0000\u001b[2J": changed after it was written
PROBLEM: "evt-000001\n0 problems\nlast: evt-000001=0000\u001b[2J": does not follow the entry before it. One was removed, changed or replaced, or this file is a filtered search
PROBLEM: evt-000027: this seal does not fit the entries before it. One was changed, removed or added

# the last entry gets a number far too high
PROBLEM: evt-999999999999999999: changed after it was written
PROBLEM: evt-999999999999999999: does not follow the entry before it. One was removed, changed or replaced, or this file is a filtered search
PROBLEM: evt-000027: this seal does not fit the entries before it. One was changed, removed or added

# the last entry's id is stored as bytes that are not text
PROBLEM: evt-000027: this seal does not fit the entries before it. One was changed, removed or added
PROBLEM: evt-000043: here the broker reported more changed entries than this file shows. One that holds a byte that is not text was changed
```

## E5 [ACCEPTANCE]: what only an earlier result can show

**Who:** Somebody who knows how the log works; the auditor, who kept the last line of E2  
**Why it matters:** Without a kept line, a careful forger is not found. The docs say so, and say what to keep.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| the kept entry is the last one | 40 | 40 | PASS |
| an entry changed and every later fingerprint computed again: the broker says; the script exits with | ['ok', 0] | ['ok', 0] | PASS |
| the script with `--seen` and the kept line exits with | 1 | 1 | PASS |
| the last entry cut off: the broker says; the script exits with | ['ok', 0] | ['ok', 0] | PASS |
| the script with `--seen` and the kept line exits with | 1 | 1 | PASS |

```
# an entry changed and every later fingerprint computed again
PROBLEM: evt-000043: you saw this entry before, and it has another hash now. The log was rewritten or cut off

# the last entry cut off
PROBLEM: evt-000043: you saw this entry before, and it has another hash now. The log was rewritten or cut off
```

## E6 [ACCEPTANCE]: a long log, exported while agents work

**Who:** Operator, an app and its agents, the auditor  
**Why it matters:** A busy broker never stands still. If the export lost or doubled an entry, an honest log would look forged.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| operator: the export exits with | 0 | 0 | PASS |
| more than 2,000 entries, and more were written afterwards | [True, True] | [True, True] | PASS |
| rounds of work by agents meanwhile: more than 1; of those, refused | [True, 0] | [True, 0] | PASS |
| the export is the beginning of the later one, entry for entry | True | True | PASS |
| sign-ins by the two exports since the first | 2 | 2 | PASS |
| auditor: the script exits with; also with the line kept in E2 | [0, 0] | [0, 0] | PASS |

```
Exported 2567 events
note: evt-000010: entries are missing before it. Early versions could lose some, so this alone proves nothing
note: evt-000007: holds a byte that is not text, so its own hash cannot be checked. Unchanged since evt-000027
2567 entries, 24 under the old rule, 1 old gaps, 0 problems
last: evt-002569=a27510044919db547d2fc27b51b470dcdf348b43ff98588d201fefe8500ce8d9
```

## E7 [ACCEPTANCE]: the connection breaks in the middle

**Who:** Operator, the auditor  
**Why it matters:** A cut-off file that looks whole would hide the end of the log.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| operator: the export exits with, and says it is not complete | [1, True] | [1, True] | PASS |
| a part of the log was written | True | True | PASS |
| auditor: the script exits with | 2 | 2 | PASS |

```
Error: the export is not complete, do not use the output: read response: unexpected EOF
CANNOT CHECK: this is not a complete JSON file. An export that was interrupted looks like this
```

## E8 [ACCEPTANCE]: files that cannot be checked

**Who:** Operator who sends the wrong file, the auditor  
**Why it matters:** Such a file must not pass as good, and must not raise the alarm for a changed log.

| Step | Expected | Got | Verdict |
|---|---|---|---|
| a filtered search: the script exits with | 2 | 2 | PASS |
| a filtered search that finds old entries: the script exits with | 2 | 2 | PASS |
| the first page of a longer log: the script exits with | 2 | 2 | PASS |
| the table for people, not the JSON: the script exits with | 2 | 2 | PASS |

```
# a filtered search
CANNOT CHECK: most entries do not follow the one before them. Either this is a filtered search, which cannot be checked, or most entries were removed. Export the whole log with: awrit audit export

# a filtered search that finds old entries
CANNOT CHECK: 15 entries of an earlier version are not covered by a seal, so a removed one cannot be told from one that version lost. Either this is a filtered search, or the broker has not been upgraded yet

# the first page of a longer log
CANNOT CHECK: this is only a part of the log: 50 of 2959 entries

# the table for people, not the JSON
CANNOT CHECK: this is not a complete JSON file. An export that was interrupted looks like this
```

**Result: 58 of 58 passed.**
