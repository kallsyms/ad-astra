#!/usr/bin/env python3
"""Actual main entry imports its real readers before refusing absent preparation."""
import importlib.util
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

BUNDLE = Path(__file__).resolve().parent
TOOLS = BUNDLE / 'tools'


class MainEntryTests(unittest.TestCase):
    def test_real_entry_reaches_read_only_preparation_gate_without_native_or_process_action(self):
        spec = importlib.util.spec_from_file_location('block026', BUNDLE / 'world-clock-block026.py')
        block = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(block)
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            runtime = SimpleNamespace(ROOT=root, BUNDLE=BUNDLE, TOOLS=TOOLS,
                                      apply=lambda: None, environment=lambda: {})
            with patch.dict('sys.modules', {'runtime020': runtime}), patch('subprocess.run') as child:
                with self.assertRaises(FileNotFoundError) as error:
                    block.main()
            self.assertEqual(Path(error.exception.filename), root / 'prepared-results-qualified023.json')
            child.assert_not_called()


if __name__ == '__main__':
    unittest.main()
