"""Write a synthetic .dist for tests/dist-manifest-report.bats: mkdist.py OUT [--xml FILE] [--entry NAME]...
--xml FILE is stored as META-INF/dist.xml last (the order BBackupService writes it, BBackupService.java:732);
each --entry NAME is a one-line file of that exact name, so a name such as ../evil can be written."""
import sys
import zipfile

out, xml, entries = sys.argv[1], None, []
args = sys.argv[2:]
while args:
    flag, value = args[0], args[1]
    args = args[2:]
    if flag == "--xml":
        xml = value
    elif flag == "--entry":
        entries.append(value)
    else:
        raise SystemExit("mkdist.py: unknown flag " + flag)
with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
    for name in entries:
        z.writestr(name, "synthetic\n")
    if xml:
        with open(xml, "rb") as f:
            z.writestr("META-INF/dist.xml", f.read())
