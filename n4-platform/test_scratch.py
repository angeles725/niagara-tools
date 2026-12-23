"""Regression checks for NEXT scratch allocation. Run with python3 -I -B."""
import io
import os
from contextlib import redirect_stderr, redirect_stdout
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

HERE = Path(__file__).resolve().parent
LAB = HERE / '.lab'
sys.path.insert(0, str(HERE))
import test_dispatch as dispatch_tests  # noqa: E402
import test_workloads as workload_tests  # noqa: E402


class ScratchIsolation(unittest.TestCase):
    def test_fixture_cli_refuses_low_space_before_preparing_inputs(self):
        import java_fixture

        out, err = io.StringIO(), io.StringIO()
        guard = mock.Mock()
        guard.require_space.side_effect = OSError('less than 60 GB free on /mnt/c')
        with tempfile.TemporaryDirectory(dir=LAB, prefix='java-fixture-guard-') as run:
            dest = Path(run) / 'fixture'
            with mock.patch.dict(sys.modules, lab_space=guard), redirect_stdout(out), redirect_stderr(err):
                status = java_fixture.main(['--gradle-files', str(Path(run) / 'missing'), str(dest)])
            self.assertEqual(3, status)
            self.assertEqual('', out.getvalue())
            self.assertEqual('java_fixture: less than 60 GB free on /mnt/c\n', err.getvalue())
            self.assertEqual([], list(Path(run).iterdir()))

    def test_cached_tempdir_does_not_override_the_lab_run(self):
        self.assertTrue(LAB.is_dir() and not LAB.is_symlink())
        with tempfile.TemporaryDirectory(dir=LAB, prefix='workloads-isolation-') as run:
            root = Path(run)
            scratch, decoy = root / 'tmp', root / 'cached'
            scratch.mkdir()
            decoy.mkdir()
            # Model an interpreter that selected its default before the lab environment was set.
            with mock.patch.dict(os.environ, TMPDIR=str(scratch)), mock.patch.object(tempfile, 'tempdir', str(decoy)):
                for case in (dispatch_tests.Scratch, dispatch_tests.IsolationTest, workload_tests.Scratch):
                    with self.subTest(case=case):
                        fixture = case()
                        fixture.setUp()
                        try:
                            self.assertEqual(scratch, fixture.root.parent)
                            self.assertEqual([], list(decoy.iterdir()))
                        finally:
                            fixture.tearDown()
                        self.assertEqual([], list(scratch.iterdir()))

    def test_thermostat_recipe_pins_compiler_and_runtime_scratch(self):
        readme = HERE / 'fixtures/NextThermostat/README.md'
        recipe = readme.read_text(encoding='utf-8').split('```sh\n', 1)[1].split('```', 1)[0]
        self.assertIn('mktemp -d "$lab/thermostat-test-XXXXXX"', recipe)
        self.assertIn('export TMPDIR="$classes"', recipe)
        for tool, prefix in (('javac', '-J'), ('java', '')):
            commands = [line for line in recipe.splitlines() if line.startswith(tool + ' ')]
            self.assertEqual(1, len(commands), tool)
            self.assertIn(prefix + '-XX:-UsePerfData', commands[0].split())
            self.assertIn(prefix + '-Djava.io.tmpdir="$classes"', commands[0].split())


if __name__ == '__main__':
    unittest.main()
