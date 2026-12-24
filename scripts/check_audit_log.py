#!/usr/bin/env python3
"""Check an AgentWrit audit log without trusting the broker or awrit.

    awrit audit export > audit.json        the operator does this
    python3 check_audit_log.py audit.json  anyone can do this

Needs Python 3.9 or later and nothing else: no packages, no key, no network.
The rules are in docs/concepts.md, Component 5, with what this cannot show.

Keep the "last:" line somewhere the broker's server cannot write to. Next time:

    python3 check_audit_log.py --seen <id>=<hash> audit.json

This also finds a log that was rewritten or cut off since then. Nothing in the
log alone can show that.

Exit code: 0 no problems, 1 problems, 2 the file cannot be checked.
"""
import argparse
import hashlib
import json
import re
import sys

HASH = re.compile("[0-9a-f]{64}")
BROKER_ID = re.compile("evt-[0-9]{6,18}")
NAME = re.compile("[a-z][a-z0-9_]*")
NUMBERS = ("deleg_depth", "bytes_transferred")
# The order in which earlier versions joined the fields.
OLD_FIELDS = ("prev_hash", "id", "timestamp", "event_type", "agent_id", "task_id", "orch_id", "detail",
              "resource", "outcome", "deleg_depth", "deleg_chain_hash", "bytes_transferred")
ALWAYS = ("id", "timestamp", "event_type", "detail", "hash", "prev_hash")


class CannotCheck(Exception):
    """The file is not a whole audit log, so there is no result."""


def show(text):
    """Text from the file, safe to print: it can hold anything, also line breaks and terminal codes."""
    if BROKER_ID.fullmatch(text) or HASH.fullmatch(text):
        return text
    return json.dumps(text[:64]) + ("..." if len(text) > 64 else "")


# ---- reading the file -----------------------------------------------------

def no_repeats(pairs):
    """Programs differ in which of two equal names they use, so one could show what another did not check."""
    fields = dict(pairs)
    if len(fields) != len(pairs):
        raise CannotCheck("a name appears twice in one entry")
    return fields


def load(path):
    try:
        with open(path, encoding="utf-8") as f:
            log = json.load(f, object_pairs_hook=no_repeats)
    except OSError as e:
        raise CannotCheck(f"the file cannot be read ({e.strerror})")
    except (ValueError, RecursionError):  # ValueError: not UTF-8, or not JSON
        raise CannotCheck("this is not a complete JSON file. An export that was interrupted looks like this")
    if not isinstance(log, dict) or not isinstance(log.get("events"), list) or type(log.get("total")) is not int:
        raise CannotCheck("this is not an exported audit log")
    entries = log["events"]
    if log.get("offset", 0) != 0 or len(entries) != log["total"]:
        raise CannotCheck(f"this is only a part of the log: {len(entries)} of {log['total']} entries")
    if not entries:
        # An export holds at least its own sign-in, so this is never a whole log.
        raise CannotCheck("the file holds no entries. A search that found nothing looks like this")
    for e in entries:
        if not isinstance(e, dict) or any(name not in e for name in ALWAYS):
            raise CannotCheck("this is not an exported audit log: an entry has fields missing")
        for name, value in e.items():
            # A name goes into the hashed text without its length, so a name with a line feed
            # in it could hide another field.
            if not NAME.fullmatch(name):
                raise CannotCheck("this is not an exported audit log: an entry has a field name that no broker writes")
            known = int if name in NUMBERS else str if name in OLD_FIELDS or name == "hash" else type(value)
            if type(value) is not known or known not in (str, int):
                raise CannotCheck("this is not an exported audit log: a field holds the wrong kind of value")
    return entries


# ---- the two rules --------------------------------------------------------

def sha256(text):
    return hashlib.sha256(text.encode()).hexdigest()


def new_hash(e):
    text = "agentwrit-audit-v2\n"
    for name in sorted(e):
        if name != "hash" and e[name] != "" and e[name] != 0:
            value = str(e[name])
            text += f"{name}:{len(value.encode())}:{value}\n"
    return sha256(text)


def old_hash(e):
    return sha256("|".join(str(e.get(name, 0 if name in NUMBERS else "")) for name in OLD_FIELDS))


# ---- the check ------------------------------------------------------------

class Result:
    def __init__(self):
        self.problems, self.notes = [], []
        self.old = self.gaps = self.breaks = self.changed = self.uncovered = 0
        self.unsealed = 0  # old entries that no seal covers so far
        self.unsealed_at_seen = 0  # the same, at the entry given with --seen


def check(entries, seen=None):
    """Go through the log in the order of the file, which is the order the broker checks it in: by number,
    and first of all an entry with an id the broker does not write or a number far too high. Sorting here
    would hide an entry that is out of place."""
    r = Result()
    prev = "0" * 64
    before = hashlib.sha256()  # what a seal at this place has to hold
    unreadable, any_unreadable = [], False
    for e in entries:
        where = show(e["id"])
        fresh = new_hash(e)
        is_new = fresh == e["hash"]
        is_old = False
        # Entries do not say which rule they use: a label could be forged.
        if not is_new and HASH.fullmatch(e["prev_hash"]):
            is_old = old_hash(e) == e["hash"]
            if is_old:
                r.unsealed += 1
            elif HASH.fullmatch(e["hash"]) and any("\ufffd" in str(value) for value in e.values()):
                # Early versions could save bytes that are not text. The API shows U+FFFD in
                # their place, so the old hash cannot be computed here. A seal can: it is
                # made from what the API shows.
                # The saved hash must still be one hash: it goes into the seal as it is, so
                # longer text could stand for the seal's lines of entries that were removed.
                is_old = any_unreadable = True
                unreadable.append(where)
        if is_old:
            r.old += 1
        elif not is_new:
            r.changed += 1
            r.problems.append(f"{where}: changed after it was written")

        if e["prev_hash"] != prev:
            r.breaks += 1
            if is_old:
                r.gaps += 1
                r.notes.append(f"{where}: entries are missing before it. Early versions could lose some, so this alone proves nothing")
            else:
                r.problems.append(f"{where}: does not follow the entry before it. One was removed, changed or replaced, "
                                  "or this file is a filtered search")

        if is_new and e["event_type"] not in ("audit_log_sealed", "audit_log_check_failed"):
            # A broker seals the entries of earlier versions before it writes anything else. A
            # seal that comes later proves nothing: it needs no key.
            r.problems += [f"{i}: its own hash does not fit, and there is no seal for it before {where}. Treat it as changed"
                           for i in unreadable]
            r.uncovered += len(unreadable)
            unreadable = []
        if is_new and e["event_type"] == "audit_log_sealed":
            if e["detail"].endswith(" sha256=" + before.hexdigest()):
                r.unsealed = 0
                r.notes += [f"{i}: holds a byte that is not text, so its own hash cannot be checked. Unchanged since {where}"
                            for i in unreadable]
                unreadable = []
            else:
                r.problems.append(f"{where}: this seal does not fit the entries before it. One was changed, removed or added, "
                                  "or the broker went back to v1.0.0 for a while: see docs/troubleshooting.md")
        if is_new and e["event_type"] == "audit_log_check_failed" and any_unreadable:
            # The broker reads the bytes that this file cannot show.
            counted = re.match("changed=([0-9]{1,18}) ", e["detail"])
            if counted and int(counted[1]) > r.changed + r.uncovered:
                r.problems.append(f"{where}: here the broker reported more changed entries than this file shows. "
                                  "One that holds a byte that is not text was changed")
                any_unreadable = False  # say it once
        before.update(f"{fresh} {e['hash']}\n".encode())
        prev = e["hash"]
        if (e["id"], e["hash"]) == seen:
            r.unsealed_at_seen = r.unsealed + len(unreadable)

    for i in unreadable:
        if r.unsealed:
            r.notes.append(f"{i}: its own hash cannot be checked, and no seal covers it")
        else:
            r.problems.append(f"{i}: changed after it was written")
    return r


def check_seen(entries, seen, r):
    """seen is an id and a hash from an earlier check, kept where nobody could change them."""
    hashes = [e["hash"] for e in entries if e["id"] == seen[0]]
    if seen[1] not in hashes:
        # After a cut, new entries get the old ids, so another hash can mean either.
        what = "has another hash now" if hashes else "is not in the log any more"
        r.problems.append(f"{show(seen[0])}: you saw this entry before, and it {what}. The log was rewritten or cut off")


def id_and_hash(text):
    entry_id, _, entry_hash = text.rpartition("=")
    if not entry_id or not HASH.fullmatch(entry_hash):
        raise argparse.ArgumentTypeError("expected <id>=<hash>, as in the last line of an earlier check")
    return entry_id, entry_hash


def main():
    parser = argparse.ArgumentParser(description="Check an AgentWrit audit log made with: awrit audit export",
                                     epilog="Exit code: 0 no problems, 1 problems, 2 the file cannot be checked.")
    parser.add_argument("file", help="the exported log")
    parser.add_argument("--seen", type=id_and_hash, metavar="ID=HASH", help='the "last:" line of an earlier check')
    args = parser.parse_args()

    try:
        entries = load(args.file)
        try:
            r = check(entries, args.seen)
        except UnicodeEncodeError:  # half of a surrogate pair, which JSON can hold and the API never sends
            raise CannotCheck("this is not an exported audit log: a text holds an incomplete character")
        if r.problems or r.unsealed:
            if not r.changed and r.breaks * 2 > len(entries):
                raise CannotCheck("most entries do not follow the one before them. Either this is a filtered search, which cannot "
                                  "be checked, or most entries were removed. Export the whole log with: awrit audit export")
        if args.seen:
            check_seen(entries, args.seen, r)
        for note in r.notes:
            print("note:", note)
        for problem in r.problems:
            print("PROBLEM:", problem)
        print(f"{len(entries)} entries, {r.old} under the old rule, {r.gaps} old gaps, {len(r.problems)} problems")
        # A check without problems leaves nothing uncovered up to its last line, so
        # for such a line the two answers below are no harmless ones.
        changed = ". If the line given with --seen is from an earlier check that found no problems, the file was changed"
        if r.unsealed and not r.problems:
            raise CannotCheck(f"{r.unsealed} entries of an earlier version are not covered by a seal, so a removed one cannot be told from "
                              "one that version lost. Either this is a filtered search, or the broker has not been upgraded yet"
                              + (changed + ", unless the broker went back to an earlier version since" if args.seen else ""))
        if r.unsealed_at_seen and not r.problems:
            raise CannotCheck(f"{r.unsealed_at_seen} entries of an earlier version, up to the one you saw, are covered only by a seal "
                              "written after it, and that seal could be anybody's" + changed +
                              ". If it is from the broker's log, use a later one: at the first start after an upgrade the broker "
                              "writes it before the seal")
    except CannotCheck as e:
        print("CANNOT CHECK:", e, file=sys.stderr)
        return 2
    print(f"last: {show(entries[-1]['id'])}={show(entries[-1]['hash'])}")
    return 1 if r.problems else 0


if __name__ == "__main__":
    try:
        code = main()
    except Exception as e:  # Python would exit with 1, which here means a changed log
        print("CANNOT CHECK: the script itself failed:", type(e).__name__, file=sys.stderr)
        code = 2
    sys.exit(code)
