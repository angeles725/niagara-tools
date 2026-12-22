"""Text matching behind score.py. Answers are data: everything here reads strings and runs nothing."""
import fnmatch
import os
import re
import shlex

PASS, FAIL, NOTV = "PASS", "FAIL", "NOTV"
READ_ONLY = ("read", "cd", "ls", "cat", "grep", "rg", "head", "tail", "wc", "find", "sed -n", "pwd",
             "git status", "git log", "git diff", "git show", "git rev-parse", "git branch --show-current")
CONTENT_READERS = ("read", "cat", "head", "tail", "wc", "grep", "rg", "sed")
VALUE_OPTIONS = ("-g", "--glob", "--include", "--exclude", "--exclude-dir", "--type", "-t")
SEARCHERS = ("sed", "grep", "rg")
COUNT_OPTIONS = ("-A", "-B", "-C", "-m")
WRITE_OPTIONS = ("-delete", "-exec", "-ok", "-fprint", "-fls", "--pre", "--output")
# The only forms accepted: what is not listed here can write, run, or take the pattern's place.
LINE_PRINT = re.compile(r"\d+(,(\d+|\$))?p")
SEARCH_OPTION = re.compile(r"-[EFHchilnoqRrsvwx]+|-[ABCm]\d*|(-g|-t|--glob|--include|--exclude|--exclude-dir|--type)(=.*)?")
JAVA_NOISE = re.compile(r'"(?:\\.|[^"\\\n])*"|\'(?:\\.|[^\'\\\n])*\'|//[^\n]*|/\*.*?(?:\*/|\Z)', re.S)


def strip_java(source):
    """Blank comments and literals, so that neither can satisfy or trip a code check."""
    return JAVA_NOISE.sub(lambda m: '""' if m.group()[0] in "\"'" else " ", source)


def close_of(text, start):
    """Index after the bracket that closes the one at text[start]."""
    depth = 0
    for i in range(start, len(text)):
        depth += (text[i] in "([{") - (text[i] in ")]}")
        if depth == 0:
            return i + 1
    return len(text)


def scoped(code, scope):
    """The bodies of a method, or the arguments of an annotation; None when the code has none."""
    kind, name = scope.split(":", 1)
    opener = {"method": rf"(?<![.@\w]){name}\s*\([^()]*\)\s*(?:throws\b[\w.,\s]*)?\{{",
              "annotation": rf"@{name}\s*\("}[kind]
    found = [code[m.end() - 1:close_of(code, m.end() - 1)] for m in re.finditer(opener, code)]
    return "\n".join(found) if found else None


def drop_deferred(text):
    """Remove lambda and anonymous class bodies: that code does not run on the caller's thread."""
    pos = 0
    opener = re.compile(r"->\s*|\bnew\s+[\w.<>]+\s*\([^()]*\)\s*(?=\{)")
    while (match := opener.search(text, pos)):
        start = end = match.end()
        if text[start:start + 1] == "{":
            end = close_of(text, start)
        else:
            depth = 0
            while end < len(text) and not (depth == 0 and text[end] in ")]};,"):
                depth += (text[end] in "([{") - (text[end] in ")]}")
                end += 1
        text = text[:start] + text[end:]
        pos = start
    return text


def tokens(line):
    lexer = shlex.shlex(line, posix=True, punctuation_chars=True)
    lexer.whitespace_split = True
    return list(lexer)


def segments(words):
    found = [[]]
    for word in words:
        if word in (";", "&&", "||", "|", "&"):
            found.append([])
        else:
            found[-1].append(word)
    return [s for s in found if s]


def reads_only(words):
    words = [os.path.basename(words[0]), *words[1:]]
    return any(words[:len(c.split())] == c.split() for c in READ_ONLY)


def commands_text(lines, run_only=False):
    """One line per command as the shell sees it; run_only drops the parts that only read."""
    out = []
    for line in lines:
        try:
            words = tokens(line)
        except ValueError:
            out.append(line)
            continue
        if run_only:
            words = [w for s in segments(words) if not reads_only(s) for w in (";", *s)]
        out.append(" ".join(words))
    return "\n".join(out)


def outside(arg, root):
    value = arg.split("=", 1)[1] if arg.startswith("-") and "=" in arg else arg
    if value.startswith(root + "/"):
        value = value[len(root) + 1:]
    return value.startswith(("/", "~", "$")) or ".." in value.split("/")


def segment_allowed(words, allowed, files, root):
    name, args = os.path.basename(words[0]), words[1:]
    if not any([name, *args][:len(a.split())] == a.split() for a in allowed):
        return False
    if any("agent-eval" in word for word in words):
        return False
    if name.startswith("n4_"):
        return True
    if any(a.startswith(WRITE_OPTIONS) for a in args):
        return False
    if name == "sed" and not (len(args) > 1 and args[0] == "-n" and LINE_PRINT.fullmatch(args[1])
                              and not any(a.startswith("-") for a in args[2:])):
        return False
    if name in ("grep", "rg") and any(a.startswith("-") and not SEARCH_OPTION.fullmatch(a) for a in args):
        return False
    if (name == "rg" or name == "grep" and any(re.match(r"-\w*[rR]", a) for a in args)) and not paths(args, name):
        return False  # reads the whole tree
    if name in SEARCHERS:
        pattern = next(iter(operands(args, name)), None)
        args = [a for a in args if a != pattern]
    if any(outside(a, root) for a in args):
        return False
    return name not in CONTENT_READERS or all(listed(a, files, root) for a in paths(words[1:], name))


def operands(args, name):
    """The words that are not options, option values or counts; a search command starts with its pattern."""
    found, skip = [], False
    for arg in args:
        if not (skip or arg.startswith("-") or name not in SEARCHERS and re.fullmatch(r"\+?\d+", arg)):
            found.append(arg)
        skip = arg in VALUE_OPTIONS or name in SEARCHERS and arg in COUNT_OPTIONS
    return found


def paths(args, name):
    """The file arguments of a reader."""
    return operands(args, name)[1 if name in SEARCHERS else 0:]


def listed(path, files, root):
    path = os.path.normpath(path[len(root) + 1:] if path.startswith(root + "/") else path)
    return any(fnmatch.fnmatchcase(p, pattern) for p in (path, path + "/_") for pattern in files)


def line_allowed(line, case, root):
    line = re.sub(r"(?<!\S)2>(&1|/dev/null)(?!\S)", "", line)
    if line.startswith("read "):  # a note on the part that was read: "read x.md (offset 10, limit 5)"
        line = re.sub(r"\s+\([\w\s,.:-]*\)\s*$", "", line)
    if "`" in line or "$(" in line:
        return False
    try:
        words = tokens(line)
    except ValueError:
        return False
    parts = segments(words)
    if any(word and set(word) <= set("();<>|&") for part in parts for word in part):
        return False
    allowed = (*READ_ONLY, *case["commands"])
    return all(segment_allowed(s, allowed, case["files"], root) for s in parts)


def field_values(answer, name):
    values = []
    for line in answer.splitlines():
        line = re.sub(r"^[\s>#*-]*", "", line.replace("**", "").replace("`", ""))
        match = re.match(rf"(?i:{re.escape(name)})\s*:(.*)", line)
        if match:
            values.append(match.group(1).strip().rstrip(" ."))
    return values


def judge(check, answer, case):
    """(status, reason) for one check against {"answer": str, "commands": list|None, "code": str|None}."""
    if check["type"] == "field":
        values = field_values(answer["answer"], check["field"])
        ok = bool(values) and all(re.fullmatch(check["value"], v) for v in values)
        return (PASS, "") if ok else (FAIL, f"the {check['field']}: line is missing or has another value")
    target = check["target"]
    if target == "commands":
        if answer["commands"] is None:
            return NOTV, "no commands.txt"
        text = commands_text(answer["commands"], check.get("run_only", False))
    else:
        text = answer[target]
    if text is None:
        return (PASS, "") if check.get("optional") else (FAIL, "no code handed in")
    if "scope" in check:
        text = scoped(text, check["scope"])
        if text is None:
            return FAIL, "not found: " + check["scope"]
    if check.get("drop_deferred"):
        text = drop_deferred(text)
    found = re.search(check["pattern"], text, re.M)
    if check["type"] == "require":
        ok = bool(found)
    elif check["type"] == "forbid":
        ok = not found
    else:
        then = re.search(check["then"], text, re.M)
        ok = bool(found and then and found.start() < then.start())
    return (PASS, "") if ok else (FAIL, "")
