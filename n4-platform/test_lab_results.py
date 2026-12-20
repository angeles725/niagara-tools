"""Public read-only proposal checks. Only synthetic test data, never historical runs."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent))
import test_lab_retention as fixtures


class Results(unittest.TestCase):
    def setUp(self):
        self.fx = fixtures.Retention()
        self.fx.setUp()
        self.addCleanup(self.fx.doCleanups)
        self.cmd = [sys.executable, '-I', '-B', 'n4-platform/lab_results.py']
        src = Path(__file__).with_name('lab_results.py')
        if src.exists():
            shutil.copyfile(src, self.fx.platform / src.name)

    def preview(self):
        before = self.fx.snapshot()
        p = subprocess.run(self.cmd, env=self.fx.env, cwd=self.fx.repo, text=True, capture_output=True)
        self.assertEqual((p.returncode, p.stderr), (0, ''))
        self.assertEqual(before, self.fx.snapshot())
        data = json.loads(p.stdout)
        self.assertEqual(data['mode'], 'results-only-preview')
        self.assertEqual(data['allocated_bytes'], sum(t['allocated_bytes'] for t in data['types'].values()))
        self.assertEqual(data['allocated_bytes'], sum(r['allocated_bytes'] for r in data['runs']))
        return data

    def test_completed_runs_include_regenerable_copies_but_keep_cited_results(self):
        fx = self.fx
        cited = fx.fixture(suffix='head0001')
        failed = fx.fixture('workloads')
        rec = failed / 'record.json'
        rec.write_text(rec.read_text().replace('PASS', 'FAIL'))
        archive = fx.cache(cited, False)
        for p in ('cache/trace.jsonl', 'bin/report.txt', 'go/pkg/manifest', 'tree/out.log', 'src/only.go',
                  'cache/raw.bin', 'gocache/record.json', 'bin/unknown', 'tree/manifest.json'):
            fx.put(cited / 'baseline' / p, 'unique')
        tree = fx.put(failed / 'candidate/tree' / fx.java, 'tracked')
        expected = [run / side / 'src' / fx.java for run in (cited, failed) for side in ('baseline', 'candidate')]
        expected += [archive, archive.parents[1] / 'aa' / ('a' * 64 + '-a'), tree]
        data = self.preview()
        self.assertEqual(set(data['types']), {'dispatch', 'workloads'})
        self.assertEqual(data['allocated_bytes'], sum(p.stat().st_blocks * 512 for p in expected))
        self.assertEqual({f['path'] for r in data['runs'] for f in r['files']},
                         {str(p.relative_to(fx.repo)) for p in expected})
        self.assertTrue(all(r['latest_two'] for r in data['runs']))
        self.assertTrue(next(r for r in data['runs'] if r['name']==cited.name)['cited'])
        self.assertEqual(data['types']['dispatch']['gb'], data['types']['dispatch']['allocated_bytes'] / 1e9)

    def test_real_java_nested_outputs_are_verified_on_both_sides(self):
        fx = self.fx
        run = fx.lab / 'real-java-run-abcdefgh'
        sides = {side: {'commit': fx.rev} for side in ('stable', 'next')}
        fx.put(run / 'record.json', json.dumps({'finished': '2026-01-01T00:00:00Z', 'sides': sides}))
        expected = []
        for side in sides:
            archive = fx.archive(run / 'gocache' / side)
            expected += [archive, archive.parents[1] / 'aa' / ('a' * 64 + '-a')]
            expected.append(fx.put(run / 'src' / side / self.fx.java, 'tracked'))
            fx.put(run / 'src' / side / 'go/changed.go', 'unique')
            fx.put(run / 'bin' / side / 'run-pure-test', 'not a binary')
        data = self.preview()
        self.assertEqual(len(data['runs']), 1)
        self.assertEqual({f['path'] for f in data['runs'][0]['files']},
                         {str(p.relative_to(fx.repo)) for p in expected})

    def test_active_pair_missing_or_active_records_and_links_are_not_candidates(self):
        fx = self.fx
        pair = fx.lab / 'pair.WFgEIKrV'
        fx.put(pair / 'record.json', '{"verdict":"PASS"}')
        fx.archive(pair / 'gocache')
        for suffix, marker in [('active01', 'active'), ('missing1', 'missing'), ('linked01', 'link')]:
            run = fx.fixture(suffix=suffix)
            if marker == 'active':
                fx.put(run / 'running', '1')
            if marker == 'missing':
                (run / 'record.json').rename(run / 'incomplete.json')
            if marker == 'link':
                (run / 'baseline/cache').symlink_to(pair)
        data = self.preview()
        self.assertEqual(data['allocated_bytes'], 0)
        self.assertNotIn(pair.name, json.dumps(data))
        before = fx.snapshot()
        p = subprocess.run(self.cmd + ['--apply'], cwd=fx.repo, env=fx.env, capture_output=True, text=True)
        self.assertEqual((p.returncode, p.stdout, p.stderr),
                         (2, '', 'usage: lab_results.py [-h]\nlab_results.py: error: unrecognized arguments: --apply\n'))
        self.assertEqual(fx.snapshot(), before)


if __name__ == '__main__':
    unittest.main()
