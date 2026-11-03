#!/usr/bin/env python3
"""Sequential entry stops on refusal/partial status and checks its source bundle."""
import contextlib
import hashlib
import io
import json
import os
from pathlib import Path
import runpy
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

ENTRY = Path(__file__).with_name('in-world-entry028.py')


class EntryTests(unittest.TestCase):
    def execute(self, failed_step=None, partial=False, corrupt=False):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        root = Path(temporary.name)
        bundle = root / 'bundle'
        bundle.mkdir()
        (root / 'setup').mkdir()
        source = bundle / 'source.py'
        source.write_text('qualified source\n')
        digest = '0' * 64 if corrupt else hashlib.sha256(source.read_bytes()).hexdigest()
        (bundle / 'bundle-manifest028.json').write_text(json.dumps({'files': {'source.py': digest}}))
        calls = []

        def run(command, **kwargs):
            name = Path(command[1]).name
            calls.append(name)
            if name == 'world-ref-block028.py':
                (root / 'block-result028.json').write_text(json.dumps({
                    'status': 'refused_or_partial' if partial else 'complete',
                    'interval_restored': not partial, 'reference_restored': not partial}))
            return subprocess.CompletedProcess(command, 1 if name == failed_step else 0, 'serialized output', '')

        runtime = SimpleNamespace(ROOT=root, BUNDLE=bundle, environment=lambda: dict(os.environ))
        error = None
        try:
            with patch.dict('sys.modules', {'runtime020': runtime}), patch('subprocess.run', side_effect=run), contextlib.redirect_stdout(io.StringIO()):
                runpy.run_path(str(ENTRY), run_name='__main__')
        except (SystemExit, AssertionError) as caught:
            error = caught
        receipt = json.loads((root / 'entry-result028.json').read_text()) if (root / 'entry-result028.json').exists() else None
        return calls, receipt, error

    def test_success_runs_immediately_in_fixed_order(self):
        calls, result, error = self.execute()
        self.assertIsNone(error)
        self.assertEqual(calls, ['identity-preflight021.py', 'qualify-world023-before.py',
                                'prepare-results028.py', 'world-ref-block028.py', 'qualify-world023-after.py'])
        self.assertEqual(result['status'], 'complete')

    def test_preparation_refusal_never_starts_interval(self):
        calls, result, error = self.execute(failed_step='prepare-results028.py')
        self.assertIsInstance(error, SystemExit)
        self.assertNotIn('world-ref-block028.py', calls)
        self.assertEqual(result['status'], 'refused_or_partial')

    def test_zero_exit_partial_block_is_not_success(self):
        calls, result, error = self.execute(partial=True)
        self.assertIsInstance(error, SystemExit)
        self.assertNotIn('qualify-world023-after.py', calls)
        self.assertEqual(result['status'], 'refused_or_partial')

    def test_source_mismatch_refuses_before_any_subprocess(self):
        calls, result, error = self.execute(corrupt=True)
        self.assertIsInstance(error, AssertionError)
        self.assertEqual(calls, [])
        self.assertIsNone(result)


if __name__ == '__main__':
    unittest.main()
