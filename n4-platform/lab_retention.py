"""Inventory NEXT lab runs and preview verified disposable files (Linux)."""
import argparse
from contextlib import contextmanager, suppress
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
LAB = 'n4-platform/.lab'
AGE = 7 * 86400
ERRORS = (KeyError, TypeError, ValueError, RecursionError, OSError, subprocess.CalledProcessError, tarfile.TarError)
RUN = re.compile(r'(dispatch|workloads|java-fixture-timing)-[a-z0-9_]{8}')
STANDALONE = re.compile(r'(?:java-fixture(?:-env|-timing-env|-locality(?:-env)?)?|real-java-(?:run|env)|'
                        r'next-ci|verify)-[A-Za-z0-9_]{6}(?:[A-Za-z0-9_]{2})?')
PROTECTED = re.compile(r'\.?(in[-_ ]?progress|active|running|fail(?:ed|ure)?|blocked|incomplete|(?:.*\.)?(lock|pid)|'
                       r'ssh|gnupg|aws|env(?:\..*)?|private|secrets?|credentials?|tokens?|.*\.(pem|key|p12|jks))', re.I)
SIDES = ('baseline', 'candidate')
JAVA = 'build-n4-module-kit/toolbelt/java'
EXPORT = ('go', 'build-n4-module-kit/toolbelt/n4kit.sh', 'build-n4-module-kit/EXIT-CODES.md')
DIRECTORY = os.O_DIRECTORY | os.O_RDONLY | os.O_NOFOLLOW


def require(ok):
    if not ok:
        raise ValueError('unverified')


def git(*args, data=None):
    env = {k: v for k, v in os.environ.items() if not k.startswith('GIT_')}
    env.update(GIT_CONFIG_GLOBAL='/dev/null', GIT_CONFIG_NOSYSTEM='1', GIT_NO_LAZY_FETCH='1',
               GIT_NO_REPLACE_OBJECTS='1', GIT_OPTIONAL_LOCKS='0')
    return subprocess.check_output(['git', '-C', ROOT, *args], input=data, env=env, stderr=subprocess.DEVNULL)


@contextmanager
def directory(parent, parts):
    """Open each component without traversing links, including the lab and run roots."""
    fd = os.open(ROOT, DIRECTORY) if parent is None else os.dup(parent)
    try:
        for part in parts:
            require(part not in ('', '.', '..') and '/' not in part)
            child = os.open(part, DIRECTORY, dir_fd=fd)
            os.close(fd)
            fd = child
            try:
                os.stat('.git', dir_fd=fd, follow_symlinks=False)
            except FileNotFoundError:
                require(os.fstat(fd).st_dev == os.fstat(parent).st_dev)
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
        require(stamp(info) == stamp(os.fstat(fd)))
        data = src.read(info.st_size + 1)
        require(len(data) == info.st_size and stamp(info) == stamp(os.fstat(fd)))
        return data


def unique_object(pairs):
    obj = dict(pairs)
    require(len(obj) == len(pairs))
    return obj


def passing_record(run, cutoff):
    info = regular(run, 'record.json')
    require(info.st_size <= 16 * 1024 * 1024 and info.st_mtime <= cutoff)
    record = json.loads(contents(run, 'record.json', info), object_pairs_hook=unique_object)
    require(isinstance(record, dict) and record.get('verdict') == 'PASS')
    require(not {'blocked', 'status', 'active', 'running', 'pid'}.intersection(record))
    require(isinstance(record.get('state', {}), dict))
    checks = record.get('checks', {})
    require(isinstance(checks, dict) and all(value is True for value in checks.values()))
    require(not any(record.get(flag) for flag in ('failed', 'error', 'aborted', 'incomplete')))
    return record


def exports(run, timing, cutoff):
    record = passing_record(run, cutoff)
    sides = record['sides'] if timing else record
    for side in SIDES:
        facts = sides[side]
        commit = facts['commit']
        require(re.fullmatch('[0-9a-f]{40}', commit))
        git('merge-base', '--is-ancestor', commit, 'HEAD')
        paths = ('go', JAVA) if timing else EXPORT
        if 'exported_paths' in facts:
            # Never use arbitrary paths from the record or inspect the shared export itself.
            docs = ('n4-platform/docs/CONTEXT.md', 'n4-platform/docs/PLAN-JSON.md')
            present = git('ls-tree', '-rz', '--name-only', commit, '--', *docs).split(b'\0')
            paths = (*EXPORT, JAVA, *(p for p in docs if p.encode() in present))
            require(facts['exported_paths'] == list(paths))
        data = git('archive', '--format=tar', commit, '--', *paths)
        require(hashlib.sha256(data).hexdigest() == facts['archive_sha256'])
        if 'exported_paths' in facts:
            continue  # Shared layout: only the run-private build cache can qualify.
        # Never extract a tarball. Only compare tracked application source bytes.
        with tarfile.open(fileobj=io.BytesIO(data), mode='r:') as archive:
            for item in archive:
                path = item.name
                if (item.isfile() and path.startswith(('go/cmd/', 'go/internal/', JAVA + '/'))
                        and path.endswith(('.go', '.java')) and '/testdata/' not in path):
                    yield (side, 'src', *path.split('/')), archive.extractfile(item).read()


def sources(run, timing, cutoff, citations):
    plan = {}
    for parts, expected in exports(run, timing, cutoff):
        if parts[-1].lower() in citations or any(PROTECTED.fullmatch(part) for part in parts):
            continue
        # A previous pass may already have removed this copy.
        with suppress(FileNotFoundError), directory(run, parts[:-1]) as parent:
            info = regular(parent, parts[-1])
            if (info.st_mtime <= cutoff and info.st_size == len(expected)
                    and contents(parent, parts[-1], info) == expected):
                require(parts not in plan)
                plan[parts] = (info, hashlib.sha256(expected).hexdigest())
    return plan


def citations(root):
    """Read documentation only. An edit or staged deletion cannot hide an older citation."""
    blobs, current = set(), set()
    suffixes = ('.md', '.mdx', '.rst', '.adoc', '.txt')
    for command in [('ls-tree', '-rz', 'HEAD'), ('ls-files', '-sz')]:
        for line in git(*command).split(b'\0')[:-1]:
            meta, raw = line.split(b'\t', 1)
            name = os.fsdecode(raw)
            if name.startswith(LAB + '/') or not name.lower().endswith(suffixes):
                continue
            mode, second, third = meta.split()
            require(mode.startswith(b'100'))
            if command[0] == 'ls-files':
                require(third == b'0')  # no unresolved index stages
                current.add(name)
                blobs.add(second)
            else:
                blobs.add(third)
    docs = git('cat-file', '--batch', data=b''.join(b + b'\n' for b in blobs))
    require(not re.search(rb'(?m)^[0-9a-f]{40,64} missing$', docs))
    for raw in git('ls-files', '-oz', '--exclude-standard', '--', 'docs/', 'n4-platform/docs/',
                   'odd/tasks/', ':(glob)*.md', ':(glob)n4-platform/*.md').split(b'\0')[:-1]:
        name = os.fsdecode(raw)
        if name.lower().endswith(suffixes):
            current.add(name)
    tokens = set()

    def scan(data):
        text = data.decode('utf-8', 'replace').lower().replace('\\_', '_')
        for token in re.findall(r'[a-z0-9_]+', text):
            tokens.add(token)
            # Markdown emphasis may surround the ID or the entire hyphenated name.
            # Keep ambiguous readings: underscores can also belong to the ID itself.
            if token.startswith('_') or token.endswith('_'):
                for width in (6, 8):
                    for start in range(min(width, len(token) - len(token.lstrip('_'))) + 1):
                        end = start + width
                        if end <= len(token) and not token[end:].strip('_'):
                            tokens.add(token[start:end])
        # A file name is read from the start of its run only: retrying inside a long run is quadratic.
        tokens.update(re.findall(r'(?<![a-z0-9_.-])[a-z0-9_.-]+\.(?:java|go)|[0-9a-f]{64}-d', text))
        tokens.update(re.findall(r'(?:dispatch|workloads|java-fixture-timing)-([a-z0-9_]{8})', text))

    scan(docs)
    for name in current:
        *parents, leaf = name.split('/')
        # A removed document still counts via the index or HEAD.
        with suppress(FileNotFoundError), directory(root, parents) as folder:
            scan(contents(folder, leaf, regular(folder, leaf)))
    return tokens


def stamp(info):
    return (info.st_dev, info.st_ino, info.st_size, info.st_blocks, info.st_mtime_ns, info.st_ctime_ns)


def remove(parent, plan):
    for parts, (original, digest) in sorted(plan.items()):
        with directory(parent, parts[:-1]) as folder:
            info = regular(folder, parts[-1])
            require(stamp(info) == stamp(original))
            require(hashlib.sha256(contents(folder, parts[-1], info)).hexdigest() == digest)
            require(stamp(regular(folder, parts[-1])) == stamp(original))
            os.unlink(parts[-1], dir_fd=folder)


def inspect_tree(folder, proof, parents=()):
    """Check metadata, not contents, and return the most recent write anywhere in the run."""
    root = os.fstat(folder)
    newest = root.st_mtime
    for name in sorted(os.listdir(folder)):
        info = os.stat(name, dir_fd=folder, follow_symlinks=False)
        require(info.st_dev == root.st_dev)
        # Keep these public package names out of removal plans without disqualifying sibling caches.
        parts = (*parents, name)
        public_source = (parts[0] in SIDES and parts[1:4] == ('src', 'go', 'internal') and
                         parts[4:] in (('mcpn4', 'token'), ('platread', 'env.go')))
        require(public_source or not PROTECTED.fullmatch(name))
        require(not parents or name != 'record.json')
        newest = max(newest, info.st_mtime)
        proof.update(json.dumps([name, stamp(info)]).encode())
        if stat.S_ISDIR(info.st_mode):
            with directory(folder, [name]) as child:
                newest = max(newest, inspect_tree(child, proof, parts))
        else:
            require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1)
    return newest


def actions(cache):
    for shard in os.listdir(cache):
        if not re.fullmatch('[0-9a-f]{2}', shard):
            continue
        with directory(cache, [shard]) as bucket:
            for name in os.listdir(bucket):
                if not re.fullmatch(shard + '[0-9a-f]{62}-a', name):
                    continue
                info = regular(bucket, name)
                if info.st_size != 175:
                    continue
                fields = contents(bucket, name, info).split()
                if (len(fields) == 5 and fields[:2] == [b'v1', name[:-2].encode()]
                        and re.fullmatch(b'[0-9a-f]{64}', fields[2]) and fields[4].isdigit()):
                    yield fields[2].decode() + '-d', fields[3]


def go_archives(run, prefixes, refs):
    """Only an action-indexed, content-addressed package archive in a runner's private build cache."""
    result = {}
    for prefix in prefixes:
        with suppress(FileNotFoundError), directory(run, prefix) as cache:
            for leaf, size in actions(cache):
                parts = (*prefix, leaf[:2], leaf)
                if leaf in refs or parts in result:
                    continue
                # Go may have evicted an output and kept the corresponding action.
                with suppress(FileNotFoundError), directory(cache, [leaf[:2]]) as parent:
                    output = regular(parent, leaf)
                    if output.st_size > 128 * 1024**2 or str(output.st_size).encode() != size:
                        continue
                    data = contents(parent, leaf, output)
                    if data.startswith(b'!<arch>\n') and hashlib.sha256(data).hexdigest() == leaf[:-2]:
                        result[parts] = (output, leaf[:-2])
    return result


def check_run(name):
    rel = LAB + '/' + name
    git('check-ignore', '-q', '--', rel + '/')
    require(not git('ls-files', '-z', '--', rel))
    for key in ('HOME', 'TMPDIR', 'GOCACHE', 'GOPATH', 'XDG_CACHE_HOME', 'GRADLE_USER_HOME', 'GOMODCACHE'):
        if key in os.environ:
            for value in os.environ[key].split(os.pathsep):
                require(not Path(value).resolve().is_relative_to(ROOT / rel))
    require(not Path.cwd().is_relative_to(ROOT / rel))


def inventory(lab, refs):
    entries, groups, records = {}, {}, {}
    for name in sorted(os.listdir(lab)):
        info = os.stat(name, dir_fd=lab, follow_symlinks=False)
        match = re.fullmatch(r'(.+)[.-]([a-zA-Z0-9_]{6,})', name)
        kind, short = match.groups() if match else (name, name)
        known = bool(RUN.fullmatch(name) or STANDALONE.fullmatch(name)) and not PROTECTED.fullmatch(short)
        key = (kind, known)
        completed = None
        if stat.S_ISDIR(info.st_mode):
            groups.setdefault(key, []).append(info.st_mtime_ns)
            if known:
                try:
                    with directory(lab, [name]) as run:
                        completed = regular(run, 'record.json').st_mtime_ns
                        records.setdefault(kind, []).append(completed)
                except FileNotFoundError:
                    pass  # Only explicit cache-only layouts can proceed without a record.
                except ERRORS:
                    completed = -1
        entries[name] = (key, short, info, completed)
    for name, (key, short, info, completed) in entries.items():
        kind, known = key
        if not stat.S_ISDIR(info.st_mode):
            reason = 'not-directory'
        elif short.lower() in refs:
            reason = 'cited'
        elif (info.st_mtime_ns >= min(sorted(groups[key], reverse=True)[:2])
              or (completed not in (None, -1) and completed >= min(sorted(records[kind], reverse=True)[:2]))):
            reason = 'latest-two'
        elif not known or completed == -1:
            reason = 'unverified-layout'
        else:
            reason = None
        yield name, dict(path=LAB + '/' + name, type=kind, reason=reason)


def candidates(run, kind, refs, now, recent):
    entries = os.listdir(run)
    recorded = 'record.json' in entries
    timing = kind == 'java-fixture-timing'
    require(not {'status', 'status.json', 'results.json', 'failure.json'}.intersection(entries))
    if kind in ('dispatch', 'workloads') or (timing and recorded):
        # Never downgrade an invalid replay to a recordless test.
        files = sources(run, timing, now, refs)
        prefixes = [(s, 'gocache') if timing else (s, 'cache', 'go-build') for s in SIDES]
        return ({} if recent else files) | go_archives(run, prefixes, refs)
    elif timing:
        prefixes = [(s, 'gocache') for s in SIDES]
        if 'single' in entries:
            prefixes.extend(('single', s, 'gocache') for s in SIDES)
        for path in prefixes:
            with directory(run, path):  # Both sides must exist in each test pair.
                pass
    else:
        prefixes = [('gocache',)]
        if kind.endswith('-env'):
            prefixes.append(('cache', 'go-build'))
        require(any(p[0] in entries for p in prefixes))
        if recorded:
            passing_record(run, now)
    return go_archives(run, prefixes, refs)


def all_runs(lab, refs, apply, plan_id, first_preview=False):
    require(not (first_preview and apply))
    age = 86400 if first_preview else AGE
    now = time.time()
    rows, plan, proof = [], {}, hashlib.sha256()
    for name, row in inventory(lab, refs):
        rows.append(row)
        if row['reason']:
            continue
        try:
            check_run(name)
            with directory(lab, [name]) as run:
                state = hashlib.sha256(str(stamp(os.fstat(run))).encode())
                newest = inspect_tree(run, state)
                require(newest <= now)
                recent = newest > now - age
                files = candidates(run, row['type'], refs, now, recent)
        except ERRORS:
            row['reason'] = 'unsafe-or-unverified'
            continue
        if recent:
            row['reason'] = 'recent'
            row['deferred_allocated_bytes'] = sum(i.st_blocks * 512 for i, _ in files.values())
            continue
        row['reason'] = 'partial-evidence-retained' if files else 'no-reproducible-files'
        if files:
            proof.update(state.digest())
            plan.update({(name, *parts): info for parts, info in files.items()})
    files = []
    for parts, (info, digest) in sorted(plan.items()):
        proof.update(digest.encode())
        files.append(dict(path='/'.join((LAB, *parts)), allocated_bytes=info.st_blocks * 512))
    report = dict(age_days=age // 86400, runs=rows, files=files,
                  allocated_bytes=sum(f['allocated_bytes'] for f in files),
                  deferred_allocated_bytes=sum(r.get('deferred_allocated_bytes', 0) for r in rows))
    proof.update(json.dumps(report, sort_keys=True).encode())
    if apply:
        require(plan_id == proof.hexdigest())
        remove(lab, plan)
    print(json.dumps(dict(report, mode='removed' if apply else 'preview', plan_id=proof.hexdigest())))


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument('run', nargs='?', help='single completed replay name (legacy source-only mode)')
    parser.add_argument('--all', action='store_true', help='inventory every lab entry; print JSON with a plan ID')
    parser.add_argument('--first-cleanup-preview', action='store_true',
                        help='preview only: model a 24-hour age floor with --all; never enables --apply')
    parser.add_argument('--plan', help='exact reviewed preview ID; required with --all --apply')
    parser.add_argument('--apply', action='store_true', help='unlink verified files only (default: preview)')
    args = parser.parse_args()
    if args.all == (args.run is not None):
        parser.error('give one run name or --all')
    if args.first_cleanup_preview and (args.apply or not args.all):
        parser.error('--first-cleanup-preview needs --all and never --apply')
    if (args.plan is not None) != (args.all and args.apply):
        parser.error('--plan goes with --all --apply, and only there')
    try:
        require(Path(git('rev-parse', '--show-toplevel').decode().strip()) == ROOT)
        with directory(None, ()) as root, directory(root, LAB.split('/')) as lab:
            refs = citations(root)
            if args.all:
                all_runs(lab, refs, args.apply, args.plan, args.first_cleanup_preview)
                return 0
            kind = RUN.fullmatch(args.run)
            require(kind and dict(inventory(lab, refs))[args.run]['reason'] is None)
            check_run(args.run)
            with directory(lab, [args.run]) as run:
                inspect_tree(run, hashlib.sha256())  # Refuses the running and .lock marks, as --all does.
                plan = sources(run, kind[1] == 'java-fixture-timing', time.time() - AGE, refs)
                if args.apply:
                    remove(run, plan)
                count, size = len(plan), sum(i.st_size for i, _ in plan.values())
    except ERRORS:
        print('BLOCKED: unsafe or unverifiable lab run', file=sys.stderr)
        return 3
    print(f'{"removed" if args.apply else "preview"}: {count} files, {size} bytes')
    return 0


if __name__ == '__main__':
    sys.exit(main())
