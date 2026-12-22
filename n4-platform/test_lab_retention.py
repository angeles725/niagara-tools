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
        self.note = self.put(self.repo / 'notes.md', 'dispatch-head0001/record.json')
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

    def fixture(self, kind='dispatch', suffix='abcdefgh'):
        run = self.lab / (kind + '-' + suffix)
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

    def usage(self, *args):
        result = subprocess.run([sys.executable, '-I', '-B', self.cli, *args], env=self.env,
                                cwd=self.repo, capture_output=True, text=True)
        self.assertEqual((result.returncode, result.stdout), (2, ''))
        self.assertIn('error: ', result.stderr)
        self.assertNotIn('BLOCKED', result.stderr)

    def test_invalid_argument_combinations_are_usage_errors_and_change_nothing(self):
        run = self.old()
        before = self.snapshot()
        for args in ((), ('--all', '--apply'), ('--all', '--plan', 'a' * 64), ('--all', run.name),
                     (run.name, '--plan', 'a' * 64), (run.name, '--first-cleanup-preview'),
                     ('--all', '--first-cleanup-preview', '--apply', '--plan', 'a' * 64)):
            with self.subTest(args=args):
                self.usage(*args)
        self.assertEqual(before, self.snapshot())

    def check(self, *args, expected=(3, '', 'BLOCKED: unsafe or unverifiable lab run\n')):
        result = subprocess.run([sys.executable, '-I', '-B', self.cli, *args], env=self.env,
                                cwd=self.repo, capture_output=True, text=True)
        self.assertEqual((result.returncode, result.stdout, result.stderr), expected)

    def age(self, run, stamp=10):
        for p in [*run.rglob('*'), run]:
            os.utime(p, (stamp, stamp), follow_symlinks=False)
        return run

    def old(self, kind='dispatch'):
        for i in (1, 2):
            self.age(self.fixture(kind, f'newest0{i}'), 100 + i)
        return self.age(self.fixture(kind))

    def report(self, plan=None):
        args = ['--all'] + (['--apply', '--plan', plan] if plan else [])
        result = subprocess.run([sys.executable, '-I', '-B', self.cli, *args], env=self.env,
                                cwd=self.repo, capture_output=True, text=True)
        self.assertEqual((result.returncode, result.stderr), (0, ''))
        data = json.loads(result.stdout)
        self.assertEqual(data['mode'], 'removed' if plan else 'preview')
        self.assertRegex(data['plan_id'], '^[a-f0-9]{64}$')
        self.assertEqual(data['allocated_bytes'], sum(f['allocated_bytes'] for f in data['files']))
        self.assertEqual(len(data['runs']), len(list(self.lab.iterdir())))
        return data

    def reason(self, data, run):
        return next(r['reason'] for r in data['runs'] if r['path'] == str(run.relative_to(self.repo)))

    def cache(self, run, timing):
        return self.archive(run / 'candidate' / ('gocache' if timing else 'cache/go-build'))

    def archive(self, root):
        data = '!<arch>\n' + 'x' * 9000
        digest = hashlib.sha256(data.encode()).hexdigest()
        action = 'a' * 64
        self.put(root / 'aa' / (action + '-a'), f'v1 {action} {digest} {len(data):20d} {123:20d}\n')
        self.put(root / 'ff' / ('f' * 64 + '-d'), data)  # not a verified output
        self.put(root / 'notes.log', 'unique')
        return self.put(root / digest[:2] / (digest + '-d'), data)

    def series(self, kind, paths=('gocache',)):
        runs = []
        for i in range(4):
            run = self.lab / f'{kind}-grp0000{i}'
            for path in paths:
                self.archive(run / path)
            self.put(run / 'out/test.log', 'retain')
            runs.append(self.age(run, i + 10))
        return runs

    def test_standalone_and_environment_caches_keep_citations_and_latest_two(self):
        self.put(self.platform / 'docs/LOCAL.md', 'keep grp00001')
        expected = []
        kinds = ['java-fixture', 'next-ci', 'real-java-run', 'verify', 'java-fixture-locality',
                 'java-fixture-env', 'java-fixture-timing-env', 'java-fixture-locality-env', 'real-java-env']
        for kind in kinds:
            old = self.series(kind)[0]
            if kind == 'real-java-run':
                for i in range(4):
                    run = self.lab / f'{kind}-grp0000{i}'
                    self.put(run / 'record.json', '{"verdict":"PASS"}')
                    self.age(run, 10 + i)
            self.archive(old / 'other/gocache')
            expected.append(self.archive(old / 'gocache'))
            self.age(old)
        for kind in ('pair', 'custom', 'private', 'workloads', 'dispatch', 'java-fixture-private'):
            self.series(kind)
        before = self.snapshot()
        data = self.report()
        self.assertEqual([f['path'] for f in data['files']], [str(p.relative_to(self.repo)) for p in sorted(expected)])
        for kind in kinds:
            self.assertEqual(self.reason(data, self.lab / f'{kind}-grp00001'), 'cited')
            for i in (2, 3):
                self.assertEqual(self.reason(data, self.lab / f'{kind}-grp0000{i}'), 'latest-two')
        self.assertEqual(self.snapshot(), before)
        self.report(data['plan_id'])
        for p in expected:
            del before[p.relative_to(self.lab)]
        self.assertEqual(self.snapshot(), before)

    def test_emphasized_full_and_bare_run_ids_survive_apply(self):
        full, bare, *_ = self.series('verify')
        extra = self.age(self.fixture(suffix='_ending_'))
        other = self.old()
        self.put(self.note, '__verify-grp00000__ and __grp00001__ and ___ending___')
        before = self.snapshot()
        data = self.report()
        for run in (full, bare, extra):
            self.assertEqual(self.reason(data, run), 'cited')
        expected = [other / side / 'src' / self.java for side in ('baseline', 'candidate')]
        self.assertEqual([f['path'] for f in data['files']], [str(p.relative_to(self.repo)) for p in expected])
        self.assertEqual(self.snapshot(), before)
        self.assertEqual(self.report(data['plan_id']), dict(data, mode='removed'))
        for path in expected:
            del before[path.relative_to(self.lab)]
        self.assertEqual(self.snapshot(), before)

    def test_recordless_timing_both_sides_and_optional_single_probe_only(self):
        paths = [f'{s}/gocache' for s in ('baseline', 'candidate')]
        old, second, *_ = self.series('java-fixture-timing', paths)
        expected = [self.archive(run / p) for run in (old, second) for p in paths]
        expected.extend(self.archive(old / 'single' / p) for p in paths)
        self.archive(old / 'single-copy/candidate/gocache')
        self.put(old / 'baseline/src' / self.java, 'tracked')
        self.age(old)
        self.age(second)
        before = self.snapshot()
        data = self.report()
        self.assertEqual([f['path'] for f in data['files']], [str(p.relative_to(self.repo)) for p in sorted(expected)])
        self.put(second / 'record.json', '{"verdict":"FAIL"}')
        self.age(second)
        before[Path(second.name) / 'record.json'] = b'{"verdict":"FAIL"}'
        self.check('--all', '--apply', '--plan', data['plan_id'])
        self.assertEqual(self.snapshot(), before)
        new = self.report()
        self.assertEqual(len(new['files']), 4)
        self.report(new['plan_id'])
        for p in expected:
            if old in p.parents:
                del before[p.relative_to(self.lab)]
        self.assertEqual(self.snapshot(), before)

    def test_recent_verified_cache_is_deferred_not_authorized(self):
        run, invalid, *_ = self.series('next-ci')
        archive = self.archive(run / 'gocache')
        self.age(run)
        os.utime(run / 'out/test.log', None)
        self.put(invalid / 'record.json', '{"verdict":"PASS","status":"failed"}')
        self.age(invalid)
        before = self.snapshot()
        data = self.report()
        self.assertEqual(self.reason(data, run), 'recent')
        self.assertEqual(data['files'], [])
        self.assertEqual(data['deferred_allocated_bytes'], archive.stat().st_blocks * 512)
        self.report(data['plan_id'])
        self.age(run)
        self.check('--all', '--apply', '--plan', data['plan_id'])
        self.assertEqual(self.snapshot(), before)

    def test_no_record_fallback_for_unsafe_or_protected_caches(self):
        self.series('verify')
        for i, marker in enumerate(('record.json', 'FAILED', '.active', '.git/config', 'tmp/credentials', 'FAIL')):
            run = self.lab / f'verify-skip000{i}'
            self.archive(run / 'gocache')
            self.put(run / marker, 'invalid')
            self.age(run)
        (self.lab / 'verify-grp00000/other').symlink_to(self.repo)
        self.age(self.lab / 'verify-grp00000')
        self.env['GOCACHE'] = str(self.lab / 'verify-grp00001/gocache')
        before = self.snapshot()
        data = self.report()
        self.assertEqual(data['files'], [])
        self.assertEqual(data['deferred_allocated_bytes'], 0)
        self.assertEqual(self.snapshot(), before)

    def test_legacy_cannot_bypass_latest_two(self):
        old = self.old()
        before = self.snapshot()
        for i in (1, 2):
            self.check(f'dispatch-newest0{i}', '--apply')
            self.assertEqual(self.snapshot(), before)
        self.check(old.name, '--apply', expected=(0, 'removed: 2 files, 14 bytes\n', ''))

    def test_one_named_run_with_an_active_or_lock_mark_is_never_removed(self):
        run = self.old()
        for marker in ('RUNNING', '.lock', 'baseline/out/running'):
            with self.subTest(marker=marker):
                path = self.put(run / marker, '1')
                self.age(run)
                before = self.snapshot()
                self.check(run.name)
                self.check(run.name, '--apply')
                self.assertEqual(self.snapshot(), before)
                path.unlink()
        self.age(run)
        self.check(run.name, '--apply', expected=(0, 'removed: 2 files, 14 bytes\n', ''))

    def test_a_long_run_of_name_characters_does_not_stall_the_citation_scan(self):
        self.old()
        self.put(self.platform / 'docs/blob.md', 'a' * 400_000 + ' x-BqlLexHelper.java. end')
        result = subprocess.run([sys.executable, '-I', '-B', self.cli, '--all'], env=self.env,
                                cwd=self.repo, capture_output=True, text=True, timeout=30)
        self.assertEqual((result.returncode, result.stderr), (0, ''))
        self.assertEqual(len(json.loads(result.stdout)['files']), 2)

    def test_all_exact_reviewed_files_allocations_and_two_per_type(self):
        files = []
        for kind in ('dispatch', 'workloads', 'java-fixture-timing'):
            run = self.old(kind)
            files.extend(run / s / 'src' / self.java for s in ('baseline', 'candidate'))
            files.append(self.cache(run, kind == 'java-fixture-timing'))
            self.age(run)
        before = self.snapshot()
        preview = self.report()
        self.assertEqual(preview['files'], [{'path': str(p.relative_to(self.repo)),
                                            'allocated_bytes': p.stat().st_blocks * 512} for p in sorted(files)])
        for p in self.lab.glob('*-newest0?'):
            self.assertEqual(self.reason(preview, p), 'latest-two')
        self.assertEqual(self.snapshot(), before)
        self.assertEqual(self.report(preview['plan_id']), dict(preview, mode='removed'))
        for p in files:
            del before[p.relative_to(self.lab)]
        self.assertEqual(self.snapshot(), before)
        self.assertEqual(self.report()['files'], [])

    def test_first_cleanup_preview_does_not_change_the_seven_day_policy(self):
        import time
        now = time.time()
        for i, hours in enumerate((2, 8, 23, 30, 42)):
            run = self.fixture(suffix=f'daytest{i}')
            self.cache(run, False)
            self.age(run, now - hours * 3600)
        self.put(self.note, 'keep dispatch-daytest4')
        before = self.snapshot()
        normal = self.report()
        self.assertEqual([], normal['files'])
        cmd = [sys.executable, '-I', '-B', self.cli, '--all', '--first-cleanup-preview']
        result = subprocess.run(cmd, env=self.env, cwd=self.repo, capture_output=True, text=True)
        self.assertEqual((result.returncode, result.stderr), (0, ''))
        data = json.loads(result.stdout)
        self.assertEqual((data['mode'], data['age_days']), ('preview', 1))
        self.assertEqual({'dispatch-daytest3'}, {p['path'].split('/')[2] for p in data['files']})
        self.assertEqual(3, len(data['files']))
        self.assertEqual(data['allocated_bytes'], sum(p['allocated_bytes'] for p in data['files']))
        self.usage('--all', '--first-cleanup-preview', '--apply', '--plan', data['plan_id'])
        self.check('--all', '--apply', '--plan', data['plan_id'])
        self.assertEqual(self.report(), normal)
        self.assertEqual(self.snapshot(), before)

    def test_public_package_names_do_not_hide_unrelated_private_go_cache(self):
        run = self.old()
        output = self.cache(run, False)
        for name in ('mcpn4/token/types.go', 'platread/env.go'):
            self.put(run / 'baseline/src/go/internal' / name, 'protected source')
        self.age(run)
        before = self.snapshot()
        preview = self.report()
        self.assertIn(str(output.relative_to(self.repo)), [f['path'] for f in preview['files']])
        self.assertEqual(before, self.snapshot())
        (run / 'baseline/src/go/internal/mcpn4/token').rename(run / 'token')
        self.age(run)
        self.assertEqual([], self.report()['files'])

    def test_shared_export_record_only_reclaims_private_go_objects(self):
        run = self.old('workloads')
        shared = self.lab / 'exports-v1' / self.rev
        self.put(shared / self.java, 'tracked')
        for side in ('baseline', 'candidate'):
            (run / side / 'src').rename(shared.parent / side)
        selection = [*self.paths, 'build-n4-module-kit/toolbelt/java']
        archive = self.git('archive', '--format=tar', self.rev, '--', *selection)
        facts = dict(commit=self.rev, exported_paths=selection, archive_sha256=hashlib.sha256(archive).hexdigest())
        self.put(run / 'record.json', json.dumps(dict(verdict='PASS', baseline=facts, candidate=facts)))
        cache = self.cache(run, False)
        self.age(run)
        before = self.snapshot()
        data = self.report()
        self.assertEqual([f['path'] for f in data['files']], [str(cache.relative_to(self.repo))])
        self.report(data['plan_id'])
        del before[cache.relative_to(self.lab)]
        self.assertEqual(self.snapshot(), before)

    def test_both_directory_and_completion_order_protect_latest_including_ties(self):
        old = self.old()
        for i in range(3):
            run = self.age(self.fixture(suffix=f'finish0{i}'), 15)
            os.utime(run / 'record.json', (200, 200))
        before = self.snapshot()
        preview = self.report()
        self.assertEqual([f['path'] for f in preview['files']],
                         [str((old / s / 'src' / self.java).relative_to(self.repo)) for s in ('baseline', 'candidate')])
        self.assertEqual(self.snapshot(), before)

    def test_inventory_includes_opaque_and_environment_runs_without_reading_them(self):
        types = ['java-fixture', 'java-fixture-locality', 'java-fixture-timing-env', 'java-fixture-locality-env',
                 'verify', 'next-ci', 'real-java-run', 'pair', 'custom-study']
        for kind in types:
            for i in range(3):
                run = self.lab / (kind + ('.' if kind == 'pair' else '-') + f'Vg9fxE0{i}')
                run.mkdir()
                os.mkfifo(run / 'record.json')
                self.age(run, 10 + i)
        data = self.report()
        self.assertEqual(data['files'], [])
        for kind in types:
            self.assertCountEqual([r['reason'] for r in data['runs'] if r['type'] == kind],
                                  ['latest-two', 'latest-two', 'unverified-layout'])

    def test_citations_include_head_index_current_docs_tasks_short_ids_and_files(self):
        self.old()
        self.put(self.note, 'index002')
        self.git('add', 'notes.md')
        self.put(self.note, 'dispatch-edit0003/log')
        self.put(self.platform / 'docs/NEW.md', 'record `short004`')
        self.put(self.repo / 'odd/tasks/open.md', 'see dispatch-task0005')
        runs = [self.age(self.fixture(suffix=s)) for s in ('head0001', 'index002', 'edit0003', 'short004', 'task0005')]
        preview = self.report()
        for run in runs:
            self.assertEqual(self.reason(preview, run), 'cited')
        self.assertEqual(len(preview['files']), 2)
        self.put(self.platform / 'docs/files.md', 'keep `BqlLexHelper.java`')
        before = self.snapshot()
        self.check('--all', '--apply', '--plan', preview['plan_id'])
        self.assertEqual(self.report()['files'], [])
        self.assertEqual(self.snapshot(), before)

    def test_all_refuses_missing_wrong_or_stale_plan_before_any_removal(self):
        run = self.old()
        plan = self.report()['plan_id']
        self.age(self.fixture(suffix='added001'))
        before = self.snapshot()
        self.usage('--all', '--apply')
        for wrong in ('0'*64, plan):
            self.check('--all', '--apply', '--plan', wrong)
            self.assertEqual(self.snapshot(), before)
        plan = self.report()['plan_id']
        self.age(self.put(run / 'candidate/src' / self.java, 'tracked'))  # same path, bytes and mtime
        self.check('--all', '--apply', '--plan', plan)
        self.assertEqual(self.snapshot(), before)

    def test_contradictory_records_are_never_completion_proof(self):
        self.old()
        run = self.lab / 'dispatch-abcdefgh'
        record = run / 'record.json'
        original = record.read_text()
        for prefix in ('"verdict":"FAIL"', '"status":"running"', '"blocked":"interrupted"',
                       '"checks":{"ok":false}'):
            self.put(record, '{' + prefix + ',' + original[1:])
            self.age(run)
            before = self.snapshot()
            self.assertEqual(self.report()['files'], [])
            self.check(run.name, '--apply')
            self.assertEqual(self.snapshot(), before)

    def test_all_keeps_recent_active_ambiguous_linked_and_indexed_state(self):
        self.old()
        runs = [self.fixture(suffix=f'unsafe0{i}') for i in range(9)]
        self.put(runs[0] / 'old/.git/config', 'nested')
        (runs[1] / 'other').symlink_to(self.repo)
        os.mkfifo(runs[2] / 'pipe')
        os.link(runs[3] / 'baseline/src' / self.java, runs[3] / 'link')
        self.put(runs[4] / 'RUNNING', 'active')
        self.git('add', '-f', str(runs[5] / 'baseline/src' / self.java))
        self.put(runs[6] / 'record.json', '{}')
        self.env['GOCACHE'] = str(runs[7] / 'candidate/cache/go-build')
        for run in runs:
            self.age(run)
        os.utime(runs[8] / 'baseline/out/test.stdout', None)
        before = self.snapshot()
        data = self.report()
        self.assertEqual(len(data['files']), 2)
        self.report(data['plan_id'])
        for side in ('baseline', 'candidate'):
            del before[Path('dispatch-abcdefgh') / side / 'src' / self.java]
        self.assertEqual(self.snapshot(), before)

    def test_preview_then_apply_only_old_reproducible_sources(self):
        for kind in ('dispatch', 'workloads', 'java-fixture-timing'):
            run = self.old(kind)  # Only the historical run may exercise the single-run removal path.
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
        run = self.old()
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
        run = self.old()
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
        run = self.old()
        self.git('add', '-f', str(run / 'candidate/src' / self.java))
        before = self.snapshot()
        self.check(run.name, '--apply')
        self.assertEqual(self.snapshot(), before)


if __name__ == '__main__':
    unittest.main()
