"""Preview or prune reproducible source copies from one inactive NEXT replay (Linux)."""
import argparse
from contextlib import contextmanager
import hashlib
import io
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import sys
import tarfile
import time


ROOT = Path(__file__).resolve().parents[1]
RUN = re.compile(r'(dispatch|workloads|java-fixture-timing)-[a-z0-9_]{8}')
JAVA = 'build-n4-module-kit/toolbelt/java'
EXPORT = ('go', 'build-n4-module-kit/toolbelt/n4kit.sh', 'build-n4-module-kit/EXIT-CODES.md')
DIRECTORY = os.O_DIRECTORY | os.O_RDONLY | os.O_NOFOLLOW


def require(ok):
    if not ok:
        raise ValueError('unverified')


def git(*args):
    env = {k: v for k, v in os.environ.items() if not k.startswith('GIT_')}
    env.update(GIT_CONFIG_GLOBAL='/dev/null', GIT_CONFIG_NOSYSTEM='1', GIT_NO_LAZY_FETCH='1',
               GIT_NO_REPLACE_OBJECTS='1', GIT_OPTIONAL_LOCKS='0')
    return subprocess.check_output(['git', '-C', ROOT, *args], env=env, stderr=subprocess.DEVNULL)


@contextmanager
def directory(parent, parts):
    """Open each component without traversing links, including the lab and run roots."""
    fd = os.dup(parent)
    try:
        for part in parts:
            require(part not in ('', '.', '..') and '/' not in part)
            child = os.open(part, DIRECTORY, dir_fd=fd)
            os.close(fd)
            fd = child
            try:
                os.stat('.git', dir_fd=fd, follow_symlinks=False)
            except FileNotFoundError:
                continue
            raise ValueError('nested repository')
        yield fd
    finally:
        os.close(fd)


def regular(parent, name):
    info = os.stat(name, dir_fd=parent, follow_symlinks=False)
    require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1)
    return info


def contents(parent, name, info):
    fd = os.open(name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=parent)
    with os.fdopen(fd, 'rb') as src:
        require(os.path.samestat(info, os.fstat(fd)))
        return src.read(info.st_size + 1)


def exports(run, timing, cutoff):
    info = regular(run, 'record.json')
    require(info.st_size <= 16 * 1024 * 1024 and info.st_mtime <= cutoff)
    record = json.loads(contents(run, 'record.json', info))
    require(isinstance(record, dict) and record.get('verdict') == 'PASS')
    sides = record['sides'] if timing else record
    for side in ('baseline', 'candidate'):
        facts = sides[side]
        commit = facts['commit']
        require(re.fullmatch('[0-9a-f]{40}', commit))
        git('merge-base', '--is-ancestor', commit, 'HEAD')
        paths = ('go', JAVA) if timing else EXPORT
        data = git('archive', '--format=tar', commit, '--', *paths)
        require(hashlib.sha256(data).hexdigest() == facts['archive_sha256'])
        # Never extract a tarball. Only compare tracked application source bytes.
        with tarfile.open(fileobj=io.BytesIO(data), mode='r:') as archive:
            for item in archive:
                path = item.name
                if (item.isfile() and path.startswith(('go/cmd/', 'go/internal/', JAVA + '/'))
                        and path.endswith(('.go', '.java')) and '/testdata/' not in path):
                    yield (side, 'src', *path.split('/')), archive.extractfile(item).read()


def matches(parent, name, expected, cutoff):
    info = regular(parent, name)
    if (info.st_mtime <= cutoff and info.st_size == len(expected)
            and contents(parent, name, info) == expected):
        return info
    return None


def prune(run, timing, apply):
    cutoff = time.time() - 7 * 86400
    plan = []
    for parts, expected in exports(run, timing, cutoff):
        try:
            with directory(run, parts[:-1]) as parent:
                info = matches(parent, parts[-1], expected, cutoff)
                if info:
                    plan.append((parts, expected, info))
        except FileNotFoundError:
            continue  # A previous pass may have removed this source.
    if apply:
        for parts, expected, original in plan:
            with directory(run, parts[:-1]) as parent:
                info = matches(parent, parts[-1], expected, cutoff)
                require(info and os.path.samestat(info, original))
                os.unlink(parts[-1], dir_fd=parent)
    return len(plan), sum(info.st_size for _, _, info in plan)


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument('run', help='one completed dispatch-, workloads- or java-fixture-timing- run name, not a path')
    parser.add_argument('--apply', action='store_true', help='remove only matching source copies at least seven days old (default: preview)')
    args = parser.parse_args()
    try:
        kind = RUN.fullmatch(args.run)
        require(kind and Path(git('rev-parse', '--show-toplevel').decode().strip()) == ROOT)
        rel = 'n4-platform/.lab/' + args.run
        git('check-ignore', '-q', '--', rel + '/')
        require(not git('ls-files', '-z', '--', rel))
        root = os.open(ROOT, DIRECTORY)
        try:
            with directory(root, rel.split('/')) as run:
                count, size = prune(run, kind[1] == 'java-fixture-timing', args.apply)
        finally:
            os.close(root)
    except (KeyError, TypeError, ValueError, RecursionError, OSError, subprocess.CalledProcessError, tarfile.TarError):
        print('BLOCKED: unsafe or unverifiable lab run', file=sys.stderr)
        return 3
    print(f'{"removed" if args.apply else "preview"}: {count} files, {size} bytes')
    return 0


if __name__ == '__main__':
    sys.exit(main())
