#!/usr/bin/env python3
"""Lightweight lab integration: synthetic Git objects and fake processes only."""
import contextlib
import hashlib
import io
import os
from pathlib import Path
import sys
import tarfile
import tempfile
import unittest
from types import SimpleNamespace
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parent))
import dispatch as d
import pure_timing as pt
import workloads as w
from test_dispatch import scratch_in_lab

LOW = 'less than 60 GB free on /mnt/c'
NEXT = 'a' * 40
DOCS = ('n4-platform/docs/CONTEXT.md', 'n4-platform/docs/PLAN-JSON.md')


class Guard(unittest.TestCase):
    def test_low_space_blocks_before_preflight(self):
        guard = mock.Mock()
        guard.require_space.side_effect = OSError(LOW)
        for module in (d, w, pt):
            out, err = io.StringIO(), io.StringIO()
            with self.subTest(module=module), mock.patch.dict(sys.modules, lab_space=guard), \
                    mock.patch.object(d, 'preflight', side_effect=AssertionError('started preflight')), \
                    contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
                self.assertEqual(3, module.main([]))
                self.assertEqual('', out.getvalue())
                self.assertEqual(f'{module.__name__}: BLOCKED: OSError: {LOW}\n', err.getvalue())

    def test_space_boundary_and_errors(self):
        import lab_space
        with mock.patch.object(os, 'stat') as stat, mock.patch.object(os.path, 'ismount', return_value=True), \
                mock.patch.object(os, 'statvfs') as space, mock.patch.object(os, 'uname') as uname:
            uname.return_value.release = 'microsoft-standard-WSL2'
            space.return_value = SimpleNamespace(f_bavail=60_000_000_000, f_frsize=1)
            lab_space.require_space()
            space.assert_called_with('/mnt/c')
            space.return_value.f_bavail -= 1
            with self.assertRaisesRegex(OSError, '^' + LOW + '$'):
                lab_space.require_space()
            stat.side_effect = FileNotFoundError()
            with self.assertRaises(OSError):
                lab_space.require_space()
            uname.return_value.release = 'Linux'
            lab_space.require_space()
            stat.side_effect = PermissionError()
            with self.assertRaises(PermissionError):
                lab_space.require_space()


class Storage(unittest.TestCase):
    def setUp(self):
        scratch = tempfile.TemporaryDirectory(dir=os.environ['TMPDIR'])
        self.addCleanup(scratch.cleanup)
        self.repo = Path(scratch.name)
        self.lab = self.repo / 'n4-platform/.lab'
        self.lab.mkdir(parents=True, mode=0o700)
        self.archives = []
        git = mock.patch.object(d, 'git', self.git)
        git.start()
        self.addCleanup(git.stop)

    def git(self, repo, command, *args):
        if command == 'rev-parse':
            return b'tree\n'
        index = args.index('--')
        commit, paths = args[index - 1], args[index + 1:]
        files = {'go/go.mod': b'module synthetic', 'go/go-tool.sh': b'helper', 'go/main.go': commit.encode(),
                 d.EXIT_TABLE: b'table', d.LAUNCHER: b'launcher', pt.KIT_JAVA + '/A.java': b'class A {}'}
        if commit != d.BASELINE:
            files.update(dict.fromkeys(DOCS, b'help'))
        if command == 'ls-tree':
            self.assertEqual({'go', d.LAUNCHER, d.EXIT_TABLE, pt.KIT_JAVA, *DOCS}, set(paths))

            def entry(path, data):
                oid = hashlib.sha1(b'blob %d\0' % len(data) + data).hexdigest()
                mode = '100755' if path == d.LAUNCHER else '100644'
                return f'{mode} blob {oid}\t{path}\0'.encode()
            return b''.join(entry(p, data) for p, data in files.items())
        self.assertEqual('archive', command)
        self.assertEqual({'go', d.LAUNCHER, d.EXIT_TABLE, pt.KIT_JAVA, *(set(files) & set(DOCS))}, set(paths))
        self.archives.append(commit)
        buf = io.BytesIO()
        with tarfile.open(fileobj=buf, mode='w') as tar:
            for p, data in files.items():
                m = tarfile.TarInfo(p)
                m.mode, m.size = (0o755 if p == d.LAUNCHER else 0o644), len(data)
                tar.addfile(m, io.BytesIO(data))
        return buf.getvalue()

    def test_all_runners_use_one_pair_and_private_outputs(self):
        builds = []
        go = '/fake/go'

        def run(argv, env, cwd, timeout):
            if argv[1] == 'build':
                builds.append(cwd)
                self.assertFalse(cwd.stat().st_mode & 0o222)
                self.assertFalse((cwd / 'bin').exists())
                for var in ('HOME', 'TMPDIR', 'XDG_CACHE_HOME', 'GOCACHE', 'GOPATH'):
                    self.assertTrue(Path(env[var]).is_relative_to(run_dir))
                out = Path(argv[argv.index('-o') + 1])
                self.assertTrue(out.is_relative_to(run_dir))
                if not out.is_dir():
                    out.parent.mkdir(parents=True, exist_ok=True)
                    out.write_bytes(b'binary')
            if argv[1] == 'test':
                self.assertEqual('1', env['N4KIT_CHECK'])
                return d.Result(0, b'--- PASS: TestCommittedTableIsCurrent\n', b'')
            if str(argv[0]).endswith(d.LAUNCHER):
                self.assertTrue(cwd.is_relative_to(run_dir))
                self.assertEqual(b'binary', (cwd / 'go/bin/n4kit').read_bytes())
                self.assertEqual(b'helper', (cwd / 'go/go-tool.sh').read_bytes())
            return d.Result(0, b'ok', b'')

        paths = {'go': go, 'java': d.JDK + '/bin/java', 'javac': d.JDK + '/bin/javac', 'bash': '/bin/bash'}
        with mock.patch.object(d, 'run', run), mock.patch.object(d.shutil, 'which', lambda t, path: paths[t]):
            for runner in (d.replay_side, w.prepare_side):
                run_dir = self.lab / runner.__name__
                for name, export in d.export_pair(self.repo, NEXT).items():
                    self.assertTrue(all(runner(name, export, run_dir, go)[3].values()))
            run_dir = self.lab / 'timing'
            pt.build_sides(self.repo, run_dir, go, NEXT)
        self.assertEqual([d.BASELINE, NEXT], self.archives)
        self.assertEqual(6, len(builds))
        self.assertEqual(builds[:2] * 3, builds)
        self.assertNotEqual(builds[0], builds[1])
        self.assertEqual(2, len(list(self.lab.rglob('main.go'))))
        d.export_pair(self.repo, d.BASELINE)
        self.assertEqual([d.BASELINE, NEXT, d.BASELINE], self.archives)

    def test_two_simultaneous_readers_share_one_cold_publication(self):
        from concurrent.futures import ThreadPoolExecutor
        from threading import Barrier

        start = Barrier(2, timeout=10)

        def request(_):
            start.wait()
            return d.export_pair(self.repo, NEXT)

        with ThreadPoolExecutor(max_workers=2) as pool:
            first, second = pool.map(request, range(2))
        self.assertEqual(first, second)
        self.assertEqual([d.BASELINE, NEXT], self.archives)

    def test_wrong_bytes_even_resealed_are_blocked_before_reuse(self):
        src, _ = d.export_pair(self.repo, NEXT)['candidate']
        path = src / 'go/main.go'
        path.chmod(0o600)
        path.write_bytes(b'x' * 40)
        path.chmod(0o400)
        with self.assertRaises(d.INFRA_ERRORS):
            d.export_pair(self.repo, NEXT)
        self.assertEqual([d.BASELINE, NEXT], self.archives)

    def test_writable_and_linked_inputs_are_not_reused(self):
        src, _ = d.export_pair(self.repo, NEXT)['candidate']
        path = src / 'go/main.go'
        path.chmod(0o600)
        with self.assertRaises(d.INFRA_ERRORS):
            d.export_pair(self.repo, NEXT)
        path.chmod(0o400)
        os.link(path, self.repo / 'alias')
        with self.assertRaises(d.INFRA_ERRORS):
            d.export_pair(self.repo, NEXT)
        self.assertEqual([d.BASELINE, NEXT], self.archives)

    def test_incomplete_pair_is_never_published(self):
        def broken(repo, commit, dest, paths):
            if commit == NEXT:
                raise OSError('interrupted')
            return export(repo, commit, dest, paths)
        export = d.export
        with mock.patch.object(d, 'export', broken), self.assertRaisesRegex(OSError, 'interrupted'):
            d.export_pair(self.repo, NEXT)
        d.export_pair(self.repo, NEXT)
        self.assertEqual([d.BASELINE, d.BASELINE, NEXT], self.archives)

    def measurement(self, contaminate=False):
        def prepare(root, variant):
            jvm = pt.jf.make_jvm(root, root / 'user')
            (root / 'jvm/calls.log').write_text('stub\n')
            return pt.jf.Fixture(root, root / 'module', root / 'home', root / 'user', jvm, {})

        def sample(binary, f, dest, home, kit, timeout, **kw):
            self.assertEqual([], pt.calls(f))
            dest.mkdir(parents=True)
            (f.root / 'jvm/calls.log').write_text('java\n')
            if contaminate:
                (f.user_home / 'unexpected').mkdir()
            view = dict(pt.expectation(home), home=home, failures=[], stages=[], children=[], cpu_s=1,
                        wall_s=1, junit_reported_s=1, residue=[])
            return view, b'OK (14 tests)', view['stderr']

        with mock.patch.object(pt.jf, 'prepare', side_effect=prepare) as prep, \
                mock.patch.object(d, 'run', return_value=d.Result(0, b'javac 1.8.0_111', b'')), \
                mock.patch.object(pt, 'run_sample', side_effect=sample):
            sides = {n: dict(build={'status': 0}, binary='b', binary_sha256='b', kit_java='k', kit_java_tree='j',
                             go_tree='g', src=str(self.lab / n / 'src'), src_manifest={}) for n in pt.SIDES}
            for side in sides.values():
                Path(side['src']).mkdir(parents=True)
            record = pt.measure(self.lab, sides, 2, 10)
            prep.assert_called_once()
            return record

    def test_one_preparation_and_no_sample_log_reuse(self):
        record = self.measurement()
        self.assertEqual('PASS', record['verdict'])
        self.assertEqual(8, len(record['samples']))
        self.assertTrue(all((self.lab / s['evidence'] / 'calls.log').read_text() == 'java\n'
                            for s in record['samples']))

    def test_a_contaminated_fixture_is_not_passed_to_the_next_sample(self):
        record = self.measurement(contaminate=True)
        self.assertEqual('FAIL', record['verdict'])
        self.assertEqual(1, len(record['samples']))
        self.assertFalse(record['checks']['fixture inputs identical across rounds'])


if __name__ == '__main__':
    if not scratch_in_lab():
        sys.exit(2)
    unittest.main()
