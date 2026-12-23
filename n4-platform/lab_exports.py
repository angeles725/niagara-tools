"""Private immutable Git inputs for NEXT replays. No binary or run state lives here."""
import fcntl
import hashlib
import os
from pathlib import Path
import re
import stat
import tempfile

KIT_JAVA = 'build-n4-module-kit/toolbelt/java'
DOCS = ('n4-platform/docs/CONTEXT.md', 'n4-platform/docs/PLAN-JSON.md')


def require(ok, path):
    if not ok:
        raise OSError(f'unsafe or inconsistent lab export: {path}')


def inventory(repo, commit, paths, git):
    """Git itself is the authority on every hit, not a digest stored beside writable data."""
    files = {}
    raw = git(repo, 'ls-tree', '-rz', commit, '--', *paths, *DOCS)
    for entry in raw.split(b'\0')[:-1]:
        meta, raw_name = entry.split(b'\t', 1)
        mode, kind, oid = meta.split()
        name = os.fsdecode(raw_name)
        require(kind == b'blob' and mode in (b'100644', b'100755') and not name.startswith('go/bin/'), name)
        files[name] = (0o500 if mode == b'100755' else 0o400, oid.decode())
    return files, (*paths, *(p for p in DOCS if p in files))


def verify(root, files, seal):
    """Only private directories and regular single-link files. Check Git blob IDs and executable bits."""
    expected = dict(files)
    for name in files:
        for directory in Path(name).parents:
            expected[str(directory)] = (0o500, None)

    def visit(path):
        name = str(path.relative_to(root))
        require(name in expected, path)
        mode, oid = expected.pop(name)
        info = path.lstat()
        require(info.st_uid == os.getuid(), path)
        if oid is None:
            require(stat.S_ISDIR(info.st_mode), path)
            for child in path.iterdir():
                visit(child)
        else:
            require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and (info.st_mode & 0o100) == mode & 0o100, path)
            with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), 'rb') as f:
                require(os.path.samestat(info, os.fstat(f.fileno())), path)
                blob = hashlib.sha1(b'blob %d\0' % info.st_size)
                blob.update(f.read())
                require(blob.hexdigest() == oid, path)
        if seal:
            path.chmod(mode)
        else:
            require(stat.S_IMODE(info.st_mode) == mode, path)

    visit(root)
    require(not expected, root)


def pair(repo, baseline, candidate, paths, git, export):
    """Serialize cold fills; publish both verified sides in one rename. Equal commits need one archive."""
    commits = (baseline, candidate)
    require(all(re.fullmatch('[0-9a-f]{40}', c) for c in commits), 'commit pair')
    lab = repo / 'n4-platform/.lab'
    require(os.path.realpath(lab) == str(lab), lab)
    cache = lab / 'exports-v1'
    cache.mkdir(mode=0o700, exist_ok=True)
    info = cache.lstat()
    require(info.st_uid == os.getuid() and info.st_mode == stat.S_IFDIR | 0o700, cache)
    dest = cache / '-'.join(commits)
    inputs = {c: inventory(repo, c, paths, git) for c in dict.fromkeys(commits)}
    fd = os.open(cache, os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX)
        if not os.path.lexists(dest):
            with tempfile.TemporaryDirectory(dir=cache) as tmp:
                # Same parent: publishing a sealed directory must not require rewriting its '..'.
                stage = Path(tmp)
                for commit, (files, selected) in inputs.items():
                    src = stage / commit
                    src.mkdir(mode=0o700)
                    digest = export(repo, commit, src, selected)
                    verify(src, files, seal=True)
                    src.rename(stage / f'{commit}-{digest}')
                stage.chmod(0o500)
                stage.rename(dest)
            fresh = True
        else:
            fresh = False
    finally:
        os.close(fd)
    info = dest.lstat()
    require(info.st_uid == os.getuid() and info.st_mode == stat.S_IFDIR | 0o500, dest)
    exports = {}
    for src in dest.iterdir():
        commit, _, digest = src.name.partition('-')
        require(commit in inputs and commit not in exports and re.fullmatch('[0-9a-f]{64}', digest), src)
        files, selected = inputs[commit]
        if not fresh:
            verify(src, files, seal=False)
        exports[commit] = (src, {'commit': commit, 'archive_sha256': digest, 'exported_paths': selected})
    require(exports.keys() == inputs.keys(), dest)
    return {name: (exports[c][0], dict(exports[c][1])) for name, c in zip(('baseline', 'candidate'), commits)}
