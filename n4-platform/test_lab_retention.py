"""Black-box retention checks: only a new synthetic repository ever receives --apply."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


class Retention(unittest.TestCase):
    def setUp(self):
        scratch = tempfile.TemporaryDirectory(dir=os.environ['TMPDIR'])
        self.addCleanup(scratch.cleanup)
        self.repo = Path(scratch.name).resolve()
        self.platform = self.repo / 'n4-platform'
        self.lab = self.platform / '.lab'
        self.lab.mkdir(parents=True)
        self.cli = self.platform / 'lab_retention.py'
        shutil.copyfile(Path(__file__).with_name(self.cli.name), self.cli)
        (self.platform / '.gitignore').write_text('/.lab/\n')
        self.env = dict(PATH=os.environ['PATH'], HOME=str(self.repo), GIT_CONFIG_NOSYSTEM='1',
                        GIT_CONFIG_GLOBAL='/dev/null', TMPDIR=str(self.repo))
        self.git('init', '-q')
        self.java = 'go/internal/bqllex/BqlLexHelper.java'
        self.paths = ['go', 'build-n4-module-kit/toolbelt/n4kit.sh', 'build-n4-module-kit/EXIT-CODES.md']
        for path in [self.java, 'go/cmd/test/main.go', *self.paths[1:], 'build-n4-module-kit/toolbelt/java/Kit.java']:
            self.put(self.repo / path, 'tracked')
        self.git('add', '.')
        self.git('-c', 'user.name=Fixture', '-c', 'user.email=test@example.invalid', 'commit', '-qm', 'sources')
        self.rev = self.git('rev-parse', 'HEAD').decode().strip()
        self.put(self.lab / 'recovered-logs-12345678/log', 'unique log')
        self.put(self.lab / 'review-12345678/evidence.md', 'unique review')

    def git(self, *args):
        return subprocess.check_output(['git', *args], env=self.env, cwd=self.repo)

    def put(self, path, text):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text)
        os.utime(path, (1, 1))
        return path

    def fixture(self, kind='dispatch'):
        run = self.lab / (kind + '-abcdefgh')
        timing = kind == 'java-fixture-timing'
        paths = ['go', 'build-n4-module-kit/toolbelt/java'] if timing else self.paths
        archive = self.git('archive', '--format=tar', self.rev, '--', *paths)
        sides = {}
        for name in ('baseline', 'candidate'):
            sides[name] = {'commit': self.rev, 'archive_sha256': hashlib.sha256(archive).hexdigest()}
            self.put(run / name / 'src' / self.java, 'tracked')
            self.put(run / name / 'src/go/cmd/test/main.go', 'modified')
            self.put(run / name / 'src/go/extra.go', 'unknown')
            self.put(run / name / 'out/test.stdout', 'keep')
        record = {'verdict': 'PASS', **({'sides': sides} if timing else sides)}
        self.put(run / 'record.json', json.dumps(record))
        return run

    def snapshot(self):
        return {p.relative_to(self.lab): (os.readlink(p) if p.is_symlink() else p.read_bytes())
                for p in self.lab.rglob('*') if p.is_symlink() or p.is_file()}

    def check(self, *args, expected=(3, '', 'BLOCKED: unsafe or unverifiable lab run\n')):
        result = subprocess.run([sys.executable, '-I', '-B', self.cli, *args], env=self.env,
                                cwd=self.repo, capture_output=True, text=True)
        self.assertEqual((result.returncode, result.stdout, result.stderr), expected)

    def test_preview_then_apply_only_old_reproducible_sources(self):
        for kind in ('dispatch', 'workloads', 'java-fixture-timing'):
            run = self.fixture(kind)
            if kind == 'java-fixture-timing':
                recent = self.put(run / 'candidate/src/build-n4-module-kit/toolbelt/java/Kit.java', 'tracked')
                os.utime(recent, None)
            before = self.snapshot()
            self.check(run.name, expected=(0, 'preview: 2 files, 14 bytes\n', ''))
            self.assertEqual(self.snapshot(), before)
            self.check(run.name, '--apply', expected=(0, 'removed: 2 files, 14 bytes\n', ''))
            for side in ('baseline', 'candidate'):
                del before[Path(run.name) / side / 'src' / self.java]
            self.assertEqual(self.snapshot(), before)
            self.check(run.name, '--apply', expected=(0, 'removed: 0 files, 0 bytes\n', ''))

    def test_refuse_recent_failed_incomplete_or_unreproducible_run_before_removal(self):
        run = self.fixture()
        record = run / 'record.json'
        data = json.loads(record.read_bytes())
        for bad in (None, {'verdict': 'FAIL'}, {'candidate': {}}, {'candidate': dict(data['candidate'], archive_sha256='0'*64)}):
            self.put(record, json.dumps({**data, **(bad or {})}))
            if bad is None:
                os.utime(record, None)
            before = self.snapshot()
            self.check(run.name, '--apply')
            self.assertEqual(self.snapshot(), before)

    def test_reject_escape_and_never_follow_links(self):
        run = self.fixture()
        outside = self.repo / 'copy'
        (run / 'candidate/src/go').rename(outside)
        (run / 'candidate/src/go').symlink_to(outside)
        (self.lab / 'dispatch-12345678').symlink_to(run)
        before = self.snapshot()
        for arg in ('dispatch-12345678', '../' + run.name, 'review-12345678', run.name):
            self.check(arg, '--apply')
            self.assertEqual(self.snapshot(), before)
            self.assertEqual((outside / 'internal/bqllex/BqlLexHelper.java').read_text(), 'tracked')

    def test_refuse_indexed_lab_files(self):
        run = self.fixture()
        self.git('add', '-f', str(run / 'candidate/src' / self.java))
        before = self.snapshot()
        self.check(run.name, '--apply')
        self.assertEqual(self.snapshot(), before)


if __name__ == '__main__':
    unittest.main()
