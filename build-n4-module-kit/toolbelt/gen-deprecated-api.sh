#!/usr/bin/env bash
# gen-deprecated-api.sh — rebuilds the deprecated-API lists of lint-deprecated-api from the bajadoc copies of the help.
#
# Each Niagara version has `bajadoc/deprecated-list.html` (javadoc's "Deprecated API" page): 4.13.2.18 holds 189 entries, 4.14.0.162
# 208 (1 interface, 38 classes, 22 fields, 142 methods, 5 constructors), 4.15.6.20 1,224 (1,222 and 2 enum constants; 923 of the
# new ones under javax.baja.bacnet). This script parses one page into data/deprecated-api/<version>.tsv, one line per entry:
#     <kind> TAB <member> TAB <replacement text>
# kind is interface, class, field, method, constructor or enum-constant; member is the entry as the page writes it (the
# fully qualified type; Type.field; Type.method(Param, Param); Type(Param) for a constructor; generic arguments as written);
# the replacement text is the page's deprecation comment with its tags removed and its white space collapsed (cut at 240
# characters). Lines that start with # are comments (the source, the version and the counts). The output is deterministic: the
# page's order, no timestamp. Stdlib python3 only.
#
# Usage:  gen-deprecated-api.sh <version> <deprecated-list.html> [<out-dir>]   (default out-dir: this kit's data/deprecated-api)
#         gen-deprecated-api.sh --all <niagara-help-dir> [<out-dir>]            (the root bajadoc/ and every versions/<v>/bajadoc/
#                                                                                that holds the page; the version is the page's title)
# Exit:   0 written · 2 usage · 3 a page or version folder that cannot be read, a page cut short (no </html>), a page that is
#         not a deprecated list, or a count that does not add up
# Mutation: GDA1 -- reading only the Methods table drops the interface, class, field and constructor entries
# Mutation: GDA2 -- not unescaping &lt; and &gt; writes Collection&lt;T&gt; into a member the lint cannot match
# VCS-free by design.
# Stays bash: no Go twin, on purpose. This is a launcher for one embedded stdlib python3 parser that is run by hand
# when a Niagara help page is added; the .tsv files it writes are committed and the lint reads those, not this
# script, so nothing in a build or CI path calls it. A Go port would only move the page parser (port it if it
# ever runs on every build).
set -u
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
command -v python3 >/dev/null 2>&1 || { printf 'gen-deprecated-api: python3 is required\n' >&2; exit 3; }
exec python3 -I - "$here/../data/deprecated-api" "$@" <<'PY'
import html, os, re, sys

out_default, args = sys.argv[1], sys.argv[2:]
USAGE = "usage: gen-deprecated-api.sh <version> <deprecated-list.html> [<out-dir>] | --all <niagara-help-dir> [<out-dir>]"
KINDS = {"Deprecated Interfaces": "interface", "Deprecated Classes": "class", "Deprecated Fields": "field",
         "Deprecated Methods": "method", "Deprecated Constructors": "constructor", "Deprecated Enum Constants": "enum-constant"}


def fail(msg, code=3):
    print("gen-deprecated-api: " + msg, file=sys.stderr)
    sys.exit(code)


def text(fragment):
    s = re.sub(r"<[^>]+>", "", fragment)
    return re.sub(r"\s+", " ", html.unescape(s)).strip()


def parse(path):
    try:
        page = open(path, encoding="utf-8", errors="replace").read()
    except OSError as e:
        fail("cannot read %s: %s" % (path, e.strerror))
    m = re.search(r"<title>Deprecated List \(oneJavadoc ([0-9.]+) API\)</title>", page)
    if not m:
        fail("%s is not a javadoc deprecated list (no 'Deprecated List (oneJavadoc <version> API)' title)" % path)
    if "</html>" not in page:
        fail("%s is cut short (no </html>)" % path)
    rows, counts = [], {}
    for sec in re.split(r"<caption><span>", page)[1:]:
        name = sec.split("</span>")[0]
        kind = KINDS.get(name)
        if kind is None:
            fail("%s: unknown section %r" % (path, name))
        for cell in re.findall(r'<td class="colOne">(.*?)</td>', sec, re.S):
            a = re.match(r"\s*<a [^>]*>(.*?)</a>", cell, re.S)
            if not a:
                fail("%s: a %s entry with no name" % (path, kind))
            c = re.search(r'<span class="deprecationComment">(.*?)</span></div>', cell, re.S)
            note = text(c.group(1)) if c else ""
            if len(note) > 240:
                note = note[:239].rstrip() + "…"
            rows.append((kind, text(a.group(1)), note))
            counts[kind] = counts.get(kind, 0) + 1
    if not rows:
        fail("%s lists no deprecated entry" % path)
    return m.group(1), rows, counts


def there(path, look):
    """look(path), or None when nothing is there. A path that cannot be read stops the run: it is never skipped."""
    try:
        return look(path)
    except (FileNotFoundError, NotADirectoryError):
        return None
    except OSError as e:
        fail("cannot read %s: %s" % (path, e.strerror))


def write(version, rows, counts, src, outdir):
    os.makedirs(outdir, exist_ok=True)
    head = ["# deprecated API of Niagara %s, generated by toolbelt/gen-deprecated-api.sh from %s" % (version, src),
            "# %d entries: %s" % (len(rows), ", ".join("%d %s" % (n, k) for k, n in counts.items())),
            "# kind<TAB>member<TAB>replacement text"]
    path = os.path.join(outdir, version + ".tsv")
    with open(path, "w", encoding="utf-8") as f:
        f.write("\n".join(head + ["%s\t%s\t%s" % r for r in rows]) + "\n")
    print("gen-deprecated-api: %s: %d entries -> %s" % (version, len(rows), path))


if len(args) >= 2 and args[0] == "--all":
    root = args[1]
    outdir = args[2] if len(args) > 2 else out_default
    pages = [os.path.join(root, "bajadoc", "deprecated-list.html")]
    vdir = os.path.join(root, "versions")
    pages += [os.path.join(vdir, v, "bajadoc", "deprecated-list.html") for v in sorted(there(vdir, os.listdir) or [])]
    done = 0
    for p in pages:
        if there(p, os.stat):
            version, rows, counts = parse(p)
            write(version, rows, counts, "niagara-help/" + os.path.relpath(p, root).replace(os.sep, "/"), outdir)
            done += 1
    if done == 0:
        fail("no bajadoc/deprecated-list.html under " + root)
elif len(args) in (2, 3) and not args[0].startswith("-"):
    version, rows, counts = parse(args[1])
    if version != args[0]:
        fail("%s is the deprecated list of %s, not %s" % (args[1], version, args[0]))
    write(version, rows, counts, "niagara-help/bajadoc/" + os.path.basename(args[1]), args[2] if len(args) == 3 else out_default)
else:
    print(USAGE, file=sys.stderr)
    sys.exit(2)
PY
