#!/usr/bin/env python3
"""Public prepare() contract, with only fake tools and pinned synthetic jar bytes."""
from concurrent.futures import ThreadPoolExecutor
import hashlib
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
import fixture_cache  # noqa: E402
import java_fixture as jf  # noqa: E402


class Prepare(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory(dir=os.environ['TMPDIR'])
        self.addCleanup(tmp.cleanup)
        base = Path(tmp.name)
        self.lab, self.jdk, self.files = base / '.lab', base / 'jdk', base / 'files'
        self.lab.mkdir(mode=0o700)
        self.cache = self.lab / '.java-fixture-cache'
        self.jar = self.files / 'group/test/1/id/test.jar'
        self.jar.parent.mkdir(parents=True)
        self.jar.write_bytes(b'offline')
        self.bin = self.jdk / 'bin'
        self.bin.mkdir(parents=True)
        (self.jdk / 'release').write_text('version 1')
        (self.bin / 'java').write_text('#!/bin/sh\nprintf "%s\\n" "$@"\n')
        (self.bin / 'javac').write_text('''#!/bin/sh
set -eu
echo compile >> "$0.count"
test ! -e "$0.fail" || exit 1
while test "$1" != -d; do shift; done
mkdir -p "$2/synth/baja"
echo stub > "$2/synth/baja/BStub.class"
''')
        for tool in self.bin.iterdir():
            tool.chmod(0o700)
        override = patch.multiple(jf, LAB=self.lab, JDK=str(self.jdk), DEPENDENCIES=self.pins())
        override.start()
        self.addCleanup(override.stop)

    def pins(self):
        return (('group/test/1', self.jar.name, hashlib.sha256(self.jar.read_bytes()).hexdigest()),)

    def prepare(self, name, variant='pass'):
        return jf.prepare(self.lab / ('java-fixture-' + name), variant, self.files)

    def builds(self):
        return (self.bin / 'javac.count').read_text().splitlines().count('compile')

    def test_prepare_refuses_low_space_before_writing_a_template(self):
        with patch('lab_space.require_space', side_effect=OSError('low disk')):
            with self.assertRaisesRegex(OSError, '^low disk$'):
                self.prepare('blocked')
        self.assertEqual([], list(self.lab.iterdir()))
        self.assertFalse((self.bin / 'javac.count').exists())

    def test_one_build_across_destinations_with_private_outputs_and_wrappers(self):
        # The Debian JDK 8 layout has this one redirect, not an arbitrary launcher link.
        runtime = self.jdk / 'jre/bin'
        runtime.mkdir(parents=True)
        (self.bin / 'java').rename(runtime / 'java')
        (self.bin / 'java').symlink_to('../jre/bin/java')
        a = self.prepare('a')
        for path in (a.module / 'src' / jf.PKG / 'DeadbandCore.java', a.home / 'modules/synth-rt.jar',
                     next(a.user_home.rglob('*.jar')), a.root / 'jvm/calls.log',
                     a.root / 'build/classes/synth/baja/BStub.class'):
            path.write_bytes(b'run-only')
        (a.root / 'jvm/tmp/local').touch()
        dest = self.lab / 'java-fixture-b'
        dest.mkdir(mode=0o700)
        b = self.prepare('b')
        self.assertEqual(1, self.builds())
        self.assertEqual((dest, a.inputs), (b.root, b.inputs))
        self.assertEqual([], list((dest / 'jvm/tmp').iterdir()))
        self.assertEqual(b'offline', next(b.user_home.rglob('*.jar')).read_bytes())
        self.assertEqual(b'stub\n', (dest / 'build/classes/synth/baja/BStub.class').read_bytes())
        log = (dest / 'jvm/calls.log').read_text()
        self.assertTrue(log.startswith('javac -g:none '))
        self.assertNotIn(str(a.root), log)
        run = subprocess.run([b.jvm_bin / 'java'], env={}, capture_output=True, text=True)
        flags = f'-XX:-UsePerfData\n-Djava.io.tmpdir={dest}/jvm/tmp\n-Duser.home={dest}/user\n'
        self.assertEqual((0, flags, ''), (run.returncode, run.stdout, run.stderr))
        self.assertEqual(b'run-only', (a.root / 'jvm/calls.log').read_bytes())
        self.assertEqual(1, len(list(self.cache.iterdir())))

    def test_variant_generator_and_toolchain_invalidate_only_their_own_key(self):
        self.prepare('a')
        wrong = self.prepare('wrong', 'failing-assertion')
        self.assertIn('51.0', next(wrong.module.rglob('*StateTest.java')).read_text())
        dep = self.prepare('dep', 'missing-dependency')
        self.assertTrue((dep.module / 'src' / jf.PKG / 'BSynthPoint.java').exists())
        with patch.object(jf, 'GENERATOR_VERSION', 'new', create=True):
            self.prepare('new')
        self.prepare('again')
        self.assertEqual(4, self.builds())
        (self.jdk / 'release').write_text('version 2')
        self.prepare('upgrade')
        with (self.bin / 'javac').open('a') as tool:
            tool.write('# compiler patch\n')
        self.prepare('patch')
        self.assertEqual(6, self.builds())

    def test_a_change_of_the_cache_format_code_invalidates_the_key(self):
        self.prepare('a')
        real = jf.sha_file
        with patch.object(jf, 'sha_file', lambda p: 'edited' if str(p).endswith('fixture_cache.py') else real(p)):
            self.prepare('b')
        self.assertEqual(2, self.builds())

    def test_even_hits_require_verified_offline_inputs_and_changed_pins_rebuild(self):
        self.prepare('a')
        self.jar.write_bytes(b'changed')
        with self.assertRaisesRegex(jf.FixtureError, 'no regular cached copy'):
            self.prepare('bad')
        self.assertFalse((self.lab / 'java-fixture-bad').exists())
        with patch.object(jf, 'DEPENDENCIES', self.pins()):
            b = self.prepare('changed')
            self.prepare('repeat')
        self.assertEqual(b'changed', next(b.user_home.rglob('*.jar')).read_bytes())
        self.assertEqual(2, self.builds())

    def test_linked_gradle_directory_and_nonempty_destination_still_refused(self):
        first = self.prepare('a')
        with self.assertRaisesRegex(jf.FixtureError, 'not empty'):
            self.prepare('a')
        original = self.files.rename(self.files.with_name('original'))
        self.files.symlink_to(original)
        with self.assertRaisesRegex(jf.FixtureError, 'no regular cached copy'):
            self.prepare('b')
        self.assertFalse((self.lab / 'java-fixture-b').exists())
        self.assertTrue(first.module.exists())
        self.assertEqual(1, self.builds())

    def test_concurrent_prepares_publish_one_complete_template(self):
        with ThreadPoolExecutor(max_workers=2) as pool:
            a, b = pool.map(self.prepare, ('a', 'b'))
        self.assertEqual((1, a.inputs), (self.builds(), b.inputs))

    def test_failed_build_publishes_nothing(self):
        (self.bin / 'javac.fail').touch()
        with self.assertRaisesRegex(jf.FixtureError, 'javac of the synthetic stub failed'):
            self.prepare('failed')
        self.assertFalse(list(self.cache.glob('*')))
        (self.bin / 'javac.fail').rename(self.bin / 'retired')
        self.prepare('retry')
        self.prepare('hit')
        self.assertEqual(2, self.builds())

    def test_a_run_killed_right_after_publishing_leaves_a_usable_template(self):
        script = self.files / 'killed.py'
        script.write_text('''import os, sys
sys.path.insert(0, sys.argv[1])
import fixture_cache
def killed(publish):
    def run(*args, **kwargs):
        publish(*args, **kwargs)
        os._exit(9)
    return run
os.link, os.rename = killed(os.link), killed(os.rename)
fixture_cache.template(fixture_cache.Path(sys.argv[2]), 'identity', ['one'], lambda: [b'built'])
''')
        source = str(Path(__file__).resolve().parent)
        result = subprocess.run([sys.executable, '-I', '-B', script, source, self.lab])
        self.assertEqual(9, result.returncode)
        rebuilt = []
        found = fixture_cache.template(self.lab, 'identity', ['one'], lambda: rebuilt.append(1) or [b'again'])
        self.assertEqual(([b'built'], []), (found, rebuilt))

    def test_refuse_linked_namespace_before_staging(self):
        self.cache.symlink_to(self.files, target_is_directory=True)
        with self.assertRaises(jf.FixtureError):
            self.prepare('bad')
        self.assertFalse((self.lab / 'java-fixture-bad').exists())
        self.assertEqual(['group'], os.listdir(self.files))

    def test_refuse_corruption_or_link_even_to_a_valid_template(self):
        self.prepare('a')
        entries = list(self.cache.glob('*'))
        self.assertEqual(1, len(entries))
        entry, valid = entries[0], self.files / 'original'
        entry.rename(valid)
        entry.symlink_to(valid)
        with self.assertRaises(jf.FixtureError):
            self.prepare('link')
        entry.rename(self.files / 'old-link')
        entry.write_bytes(valid.read_bytes()[:-1])
        entry.chmod(0o400)
        with self.assertRaises(jf.FixtureError):
            self.prepare('corrupt')
        self.assertFalse((self.lab / 'java-fixture-link').exists())
        self.assertFalse((self.lab / 'java-fixture-corrupt').exists())
        self.assertEqual(1, self.builds())


if __name__ == '__main__':
    unittest.main(verbosity=2)
