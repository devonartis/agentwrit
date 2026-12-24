"""An auditor's own program, written from docs/common-tasks.md, "To write your own check".

It shares no code with scripts/check_audit_log.py. The tests run both on the same files,
so that a verdict the written steps do not give fails a test. The numbers are the steps.

Usage: by_the_docs.py [--seen <id>=<hash>] <file>
Exit code: 0 no problems, 1 problems, 2 the file cannot be checked.
"""
import hashlib
import json
import re
import sys

HEX = re.compile("[0-9a-f]{64}")
OLD = ("prev_hash", "id", "timestamp", "event_type", "agent_id", "task_id", "orch_id", "detail", "resource",
       "outcome", "deleg_depth", "deleg_chain_hash", "bytes_transferred")
NUMBERS = ("deleg_depth", "bytes_transferred")


class Refused(Exception):
    """The file cannot be checked."""


def sha(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def once(pairs):
    fields = dict(pairs)
    if len(fields) != len(pairs):
        raise Refused
    return fields


def read(path):
    """Step 1."""
    with open(path, encoding="utf-8") as f:
        log = json.load(f, object_pairs_hook=once)
    if not isinstance(log, dict) or not isinstance(log.get("events"), list) or type(log.get("total")) is not int:
        raise Refused
    events = log["events"]
    if ("offset" in log and log["offset"] != 0) or len(events) != log["total"] or not events:
        raise Refused
    for event in events:
        if not isinstance(event, dict):
            raise Refused
        if not all(n in event for n in ("id", "timestamp", "event_type", "detail", "hash", "prev_hash")):
            raise Refused
        for name, value in event.items():
            if not re.fullmatch("[a-z][a-z0-9_]*", name):
                raise Refused
            if name in NUMBERS:
                kinds = (int,)
            elif name in OLD or name == "hash":
                kinds = (str,)
            else:
                kinds = (str, int)
            if type(value) not in kinds:
                raise Refused
            str(value).encode("utf-8")  # half of a surrogate pair fails here
    return events


def new_hash(event):
    text = "agentwrit-audit-v2\n"
    for name in sorted(event):
        if name != "hash" and event[name] != "" and event[name] != 0:
            value = str(event[name])
            text += name + ":" + str(len(value.encode("utf-8"))) + ":" + value + "\n"
    return sha(text)


def old_hash(event):
    return sha("|".join(str(event.get(n, 0 if n in NUMBERS else "")) for n in OLD))


def check(events, seen):
    problems = breaks = 0
    changed_by_hash = changed = 0  # in step 3, and in steps 3 and 5 together
    old = []  # events under the old rule that no seal covers yet, that fit their old hash
    unreadable = []  # the same, unreadable ones
    had_unreadable = False
    open_at_seen = False
    prev, before = "0" * 64, ""
    for event in events:
        fresh = new_hash(event)
        is_new = fresh == event["hash"]  # step 2
        under_old = False
        if not is_new:  # step 3
            linked = HEX.fullmatch(event["prev_hash"])
            if linked and old_hash(event) == event["hash"]:
                under_old = True
                old.append(event)
            elif linked and HEX.fullmatch(event["hash"]) and any("\ufffd" in str(v) for v in event.values()):
                under_old = had_unreadable = True
                unreadable.append(event)
            else:
                changed_by_hash += 1
                changed += 1
                problems += 1
        if event["prev_hash"] != prev:  # step 4
            breaks += 1
            if not under_old:
                problems += 1
        kind = event["event_type"]
        if is_new and kind not in ("audit_log_sealed", "audit_log_check_failed"):  # step 5
            problems += len(unreadable)
            changed += len(unreadable)
            unreadable = []
        if is_new and kind == "audit_log_sealed":  # step 6
            if event["detail"].endswith(" sha256=" + sha(before)):
                old, unreadable = [], []
            else:
                problems += 1
        if is_new and kind == "audit_log_check_failed" and had_unreadable:  # step 7
            count = re.match("changed=([0-9]{1,18}) ", event["detail"])
            if count and int(count.group(1)) > changed:
                problems += 1
        before += fresh + " " + event["hash"] + "\n"
        prev = event["hash"]
        if (event["id"], event["hash"]) == seen:
            open_at_seen = bool(old or unreadable)
    if unreadable and not old:  # step 8
        problems += len(unreadable)
    if (problems or old) and not changed_by_hash and breaks * 2 > len(events):  # step 9
        return 2
    if seen and not any((e["id"], e["hash"]) == seen for e in events):  # step 10
        problems += 1
    if problems:
        return 1
    return 2 if old or open_at_seen else 0


def main():
    args = sys.argv[1:]
    seen = None
    if args[0] == "--seen":
        entry_id, _, entry_hash = args[1].rpartition("=")
        if not entry_id or not HEX.fullmatch(entry_hash):
            return 2
        seen, args = (entry_id, entry_hash), args[2:]
    try:
        return check(read(args[0]), seen)
    except (Refused, ValueError, RecursionError):  # ValueError: not UTF-8, or not JSON
        return 2


if __name__ == "__main__":
    sys.exit(main())
