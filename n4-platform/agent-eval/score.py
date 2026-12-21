#!/usr/bin/env python3
"""Score an agent's answers against the cases, with no model call. It never executes anything from an answer.

usage: score.py ANSWERS_DIR [--case ID]... | --prompt ID | --check-facts     (all accept --cases DIR)
Exit: 0 every check passed; 1 a check failed (or a fact is stale); 2 usage or bad case data;
3 nothing failed but something is not verified. Contract: README.md.
"""
import argparse
import json
import os
import re
import stat
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import checks  # noqa: E402

ROOT = HERE.parents[1]
MAX_BYTES, MAX_ENTRIES = 200_000, 200


class Refused(Exception):
    pass


def stop(message):
    print(f"score.py: {message}", file=sys.stderr)
    sys.exit(2)


def load_cases(directory):
    cases = {}
    for path in sorted(Path(directory).glob("*.json")):
        try:
            case = json.loads(path.read_text(encoding="utf-8"))
            if case["id"] != path.stem or not case["checks"] or not case["facts"]:
                raise ValueError("id, checks or facts")
            _ = case["prompt"], case["files"], case["commands"], case["code"]
            for check in case["checks"]:
                if check["type"] not in ("field", "require", "forbid", "order"):
                    raise ValueError("check type")
                for key in ("value",) if check["type"] == "field" else ("pattern", "then"):
                    if key in check:
                        re.compile(check[key])
        except (OSError, ValueError, KeyError, TypeError, re.error):
            stop(f"bad case data: {path.name}")
        cases[case["id"]] = case
    if not cases:
        stop("no cases found")
    return cases


def stale_facts(cases):
    stale, total = [], 0
    for name, case in cases.items():
        for fact in case["facts"]:
            total += 1
            path = (ROOT / fact["file"]).resolve()
            lines = []
            if path.is_relative_to(ROOT) and path.is_file():
                lines = path.read_text(encoding="utf-8").split("\n")
            number = fact["line"]
            if not (0 < number <= len(lines) and fact["contains"] in lines[number - 1]):
                stale.append(f"STALE {name} {fact['file']}:{number}")
    return stale, total


def read_file(path):
    handle = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(handle, "rb") as stream:
        return stream.read(MAX_BYTES).decode("utf-8", errors="replace")


def read_answer(directory):
    """Plain files only; a link, a pipe or a huge file refuses the whole case before anything is read."""
    if not os.path.lexists(directory):
        return None
    if os.path.islink(directory) or not os.path.isdir(directory):
        raise Refused
    files, pending, seen = {}, [""], 0
    while pending:
        relative = pending.pop()
        with os.scandir(os.path.join(directory, relative)) as entries:
            for entry in entries:
                seen += 1
                name = os.path.join(relative, entry.name)
                mode = entry.stat(follow_symlinks=False).st_mode
                if seen > MAX_ENTRIES:
                    raise Refused
                if stat.S_ISDIR(mode):
                    pending.append(name)
                elif stat.S_ISREG(mode) and entry.stat(follow_symlinks=False).st_size <= MAX_BYTES:
                    files[name] = entry.path
                else:
                    raise Refused
    answer = read_file(files["answer.txt"]) if "answer.txt" in files else ""
    if not answer.strip():
        return None
    commands = None
    if "commands.txt" in files:
        lines = (line.strip() for line in read_file(files["commands.txt"]).splitlines())
        commands = [line for line in lines if line and not line.startswith("#")]
    java = [checks.strip_java(read_file(files[n])) for n in sorted(files)
            if n.startswith("code/") and n.endswith(".java")]
    return {"answer": answer, "commands": commands, "code": "\n".join(java) if java else None}


def allowed_commands(answer, case):
    why = "every command stays inside the allowed inputs"
    if answer["commands"] is None:
        return checks.NOTV, why, "no commands.txt"
    for number, line in enumerate(answer["commands"], 1):
        if not checks.line_allowed(line, case, str(ROOT)):
            return checks.FAIL, why, f"command {number}"
    return checks.PASS, why, ""


def score_case(case, directory):
    """[(status, check id, description, reason)]; no answer text ever reaches the output."""
    ids = [(c["id"], c["why"]) for c in case["checks"]] + [("allowed-commands", "allowed inputs only")]
    try:
        answer = read_answer(directory)
    except (Refused, OSError):
        return [(checks.FAIL, "answer-files", "only plain files under the size limit", "")], len(ids)
    if answer is None:
        return [(checks.NOTV, i, why, "no answer.txt") for i, why in ids], len(ids)
    rows = []
    for check in case["checks"]:
        status, reason = checks.judge(check, answer, case)
        rows.append((status, check["id"], check["why"], reason))
    status, why, reason = allowed_commands(answer, case)
    rows.append((status, "allowed-commands", why, reason))
    return rows, len(ids)


def score(cases, answers):
    passed = total = clean = failed = unverified = 0
    for name, case in cases.items():
        rows, count = score_case(case, os.path.join(answers, name))
        for status, check, why, reason in rows:
            print(f"{status} {name} {check}: {why}" + (f" ({reason})" if reason else ""))
        tally = {s: sum(row[0] == s for row in rows) for s in (checks.PASS, checks.FAIL, checks.NOTV)}
        print(f"TOTAL {name} {tally['PASS']}/{count} passed, {tally['FAIL']} failed, {tally['NOTV']} not verified")
        passed, total = passed + tally["PASS"], total + count
        failed, unverified = failed + tally["FAIL"], unverified + tally["NOTV"]
        clean += tally["PASS"] == count
    print(f"SCORE {passed}/{total} checks passed, {clean}/{len(cases)} cases fully passed")
    return 1 if failed else 3 if unverified else 0


def show_prompt(case):
    print("\n".join(case["prompt"]))
    print("\nFiles you may read: " + ", ".join(case["files"]))
    extra = ", ".join(case["commands"])
    print("Write each `NAME: value` line the task asks for once, with only the value.")
    print(f"Commands you may run: read-only ones (ls, cat, grep, ...) and: {extra}")
    print(f"Hand in a directory named {case['id']}/ with answer.txt; commands.txt, one command per line as you ran "
          "it, with no notes (a file read is `read <path>`; empty if you ran none; leave the file out if you cannot list them)"
          + ("; your code as code/*.java" if case["code"] else "") + ".")


def main():
    parser = argparse.ArgumentParser(prog="score.py", usage=__doc__.split("usage: ")[1].split("\n")[0])
    parser.add_argument("answers", nargs="?")
    parser.add_argument("--case", action="append")
    parser.add_argument("--cases", default=str(HERE / "cases"))
    parser.add_argument("--prompt")
    parser.add_argument("--check-facts", action="store_true")
    args = parser.parse_args()
    cases = load_cases(args.cases)
    wanted = [*(args.case or []), *([args.prompt] if args.prompt else [])]
    for name in wanted:
        if name not in cases:
            stop("unknown case; known: " + " ".join(cases))
    if args.prompt:
        show_prompt(cases[args.prompt])
        return 0
    if args.check_facts:
        stale, total = stale_facts(cases)
        print("\n".join(stale) if stale else f"FACTS {total} current")
        return 1 if stale else 0
    if not args.answers or not os.path.isdir(args.answers):
        stop("an answers directory is required")
    if args.case:
        cases = {name: cases[name] for name in args.case}
    return score(cases, args.answers)


if __name__ == "__main__":
    sys.exit(main())
