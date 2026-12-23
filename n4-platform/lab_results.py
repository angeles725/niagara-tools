"""Preview regenerable files of completed NEXT runs. No removal mode. GB are decimal allocated bytes."""
import argparse
from collections import Counter, defaultdict
from functools import lru_cache
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import sys
import time

sys.path.insert(0, str(Path(__file__).resolve().parent))
import lab_retention as lab

CACHE = re.compile(r'(?:cache/go-build|go-build|gocache|cache|go/pkg|gopath/pkg)/([0-9a-f]{2})/([0-9a-f]{64})-([ad])')
CODE = ('.go', '.java', '.sh', '.py', '.js', '.css', '.html', '.mod', '.sum')
TOOLS = {'dispatch': {'src/go/bin/n4kit'}, 'workloads': {'bin/n4lint', 'bin/build-module'},
         'java-fixture-timing': {'bin/run-pure-test'}, 'real-java-run': {'bin/run-pure-test'}}
ACTIVE = re.compile(r'\.?(?:running|active|in[-_ ]?progress|incomplete|(?:.*\.)?(?:pid|lock))', re.I)


@lru_cache(maxsize=64)
def blobs(commit):
    if not isinstance(commit, str) or not re.fullmatch('[a-f0-9]{40}', commit):
        return {}
    lab.git('merge-base', '--is-ancestor', commit, 'HEAD')
    result = {}
    for entry in lab.git('ls-tree', '-rz', commit, '--', 'go', 'build-n4-module-kit/toolbelt').split(b'\0')[:-1]:
        meta, name = entry.split(b'\t', 1)
        mode, kind, digest = meta.split()
        if kind == b'blob' and mode in (b'100644', b'100755'):
            result[os.fsdecode(name)] = digest.decode()
    return result


def category(kind, rel, facts, read):
    cache = CACHE.fullmatch(rel)
    if cache:
        prefix, key, suffix = cache.groups()
        if not key.startswith(prefix):
            return None
        data = read()
        if suffix == 'a':
            pattern = rb'v1 ' + key.encode() + rb' [a-f0-9]{64} +[0-9]+ +[0-9]+\n'
            if not re.fullmatch(pattern, data):
                return None
        elif hashlib.sha256(data).hexdigest() != key:
            return None
        return rel.rsplit('/', 2)[0]
    if rel in TOOLS.get(kind, ()):
        data = read()
        tool = rel.split('/')[-1].encode()
        if (data.startswith(b'\x7fELF') and b'\xff Go buildinf:' in data and b'/cmd/' + tool + b'\n' in data
                and (not facts.get('binary_sha256') or hashlib.sha256(data).hexdigest() == facts['binary_sha256'])):
            return 'bin'
    root, _, path = rel.partition('/')
    if root in ('tree', 'src') and path.endswith(CODE) and '/testdata/' not in '/' + path:
        expected = blobs(facts.get('commit')).get(path)
        if expected:
            data = read()
            if hashlib.sha1(b'blob %d\0' % len(data) + data).hexdigest() == expected:
                return root
    return None


def scan(run, kind, name, record):
    proof = hashlib.sha256()
    files, totals = [], Counter()
    newest = os.fstat(run).st_mtime
    sides = record.get('sides', record) if kind == 'java-fixture-timing' else record

    def visit(fd, parts):
        nonlocal newest
        for leaf in sorted(os.listdir(fd)):
            lab.require(not ACTIVE.fullmatch(leaf) and leaf != '.git')
            if lab.PROTECTED.fullmatch(leaf) or leaf.startswith('.'):
                continue
            info = os.stat(leaf, dir_fd=fd, follow_symlinks=False)
            newest = max(newest, info.st_mtime)
            full = (*parts, leaf)
            if not parts and leaf not in (*lab.SIDES, 'cache', 'go-build', 'gocache', 'bin', 'go', 'gopath', 'tree', 'src'):
                continue
            lab.require(not stat.S_ISLNK(info.st_mode))
            if stat.S_ISDIR(info.st_mode):
                with lab.directory(fd, [leaf]) as sub:
                    visit(sub, full)
                continue
            if not stat.S_ISREG(info.st_mode) or info.st_nlink != 1 or info.st_size > 128 * 1024**2:
                continue
            offset = int(full[0] in lab.SIDES)
            rel = '/'.join(full[offset:])
            facts = sides.get(full[0], {}) if offset else record
            if kind == 'real-java-run':
                if len(full) < 3 or full[1] not in ('stable', 'next'):
                    continue
                facts = record['sides'][full[1]]
                rel = '/'.join((full[0], *full[2:]))
            if not isinstance(facts, dict):
                continue
            bucket = category(kind, rel, facts, lambda: lab.contents(fd, leaf, info))
            if bucket:
                path = '/'.join((lab.LAB, name, *full))
                size = info.st_blocks * 512
                totals[bucket] += size
                proof.update(json.dumps([path, lab.stamp(info)]).encode())
                files.append(dict(path=path, allocated_bytes=size))

    lab.require(not {'status', 'status.json', 'failure.json'}.intersection(os.listdir(run)))
    visit(run, ())
    return files, totals, newest, proof.hexdigest()


def completion(run, kind):
    info = lab.regular(run, 'record.json')
    lab.require(info.st_size <= 16 * 1024**2)
    record = json.loads(lab.contents(run, 'record.json', info), object_pairs_hook=lab.unique_object)
    lab.require(isinstance(record, dict) and not any(record.get(k) for k in ('active', 'running', 'pid', 'incomplete')))
    verdict = record.get('verdict')
    if kind == 'real-java-run' and verdict is None and isinstance(record.get('finished'), str) and record['finished']:
        verdict = 'finished'
    lab.require(verdict in ('PASS', 'FAIL') or (kind == 'real-java-run' and verdict == 'finished'))
    return record, verdict, info


def preview(root, base):
    refs = lab.citations(root)
    groups, entries, skipped = defaultdict(list), [], Counter()
    for name in sorted(os.listdir(base)):
        if name.startswith('pair.'):
            continue  # No stat, open, traversal or output for pair workspaces.
        if not (lab.RUN.fullmatch(name) or lab.STANDALONE.fullmatch(name)):
            continue
        kind, short = name.rsplit('-', 1)
        try:
            lab.check_run(name)
            with lab.directory(base, (name,)) as run:
                modified = os.fstat(run).st_mtime_ns
                groups[kind].append((modified, 0))
                record, verdict, info = completion(run, kind)
                groups[kind][-1] = modified, info.st_mtime_ns
                entries.append((kind, name, short, modified, verdict, info, record))
        except lab.ERRORS:
            skipped['no-verified-completion'] += 1
    totals = defaultdict(Counter)
    now = time.time()
    proof = hashlib.sha256()
    print('{"mode":"results-only-preview","runs":[', end='')
    comma = ''
    for kind, name, short, modified, verdict, info, record in entries:
        try:
            with lab.directory(base, (name,)) as run:
                files, buckets, newest, stamp = scan(run, kind, name, record)
                lab.require(newest <= now and modified == os.fstat(run).st_mtime_ns)
                lab.require(lab.stamp(info) == lab.stamp(lab.regular(run, 'record.json')))
        except lab.ERRORS:
            skipped['unsafe-or-unverified'] += 1
            continue
        latest = any(value >= min(sorted((g[i] for g in groups[kind]), reverse=True)[:2])
                     for i, value in enumerate((modified, info.st_mtime_ns)))
        size = sum(buckets.values())
        totals[kind].update(runs=1, allocated_bytes=size, files=len(files))
        row = dict(name=name, type=kind, verdict=verdict, latest_two=latest, cited=short.lower() in refs,
                   under_seven_days=newest > now - lab.AGE, categories=buckets, allocated_bytes=size,
                   gb=size / 1e9, files=files, identity=stamp)
        encoded = json.dumps(row, separators=(',', ':'))
        proof.update(encoded.encode())
        print(comma + encoded, end='')
        comma = ','
    for t in totals.values():
        t['gb'] = t['allocated_bytes'] / 1e9
    summary = dict(types=totals, skipped=skipped, allocated_bytes=sum(t['allocated_bytes'] for t in totals.values()),
                   inventory_id=proof.hexdigest())
    print('],'+json.dumps(summary)[1:])


if __name__ == '__main__':
    argparse.ArgumentParser(description=__doc__, allow_abbrev=False).parse_args()
    with lab.directory(None, ()) as root, lab.directory(root, lab.LAB.split('/')) as base:
        preview(root, base)
