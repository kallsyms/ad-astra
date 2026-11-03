#!/usr/bin/env python3
"""Actual-image offline controls; no native/GPU/network or authority files."""
import unittest


def leaves(suite):
    for value in suite:
        if isinstance(value,unittest.TestSuite): yield from leaves(value)
        else: yield value


suite=unittest.TestSuite(test for test in leaves(unittest.defaultTestLoader.loadTestsFromNames(
    ['test_runtime110','test_read_channels110','test_input_context110','test_prepare_context110']))
    if test._testMethodName!='test_native_code_guards_match_original_elf')
result=unittest.TextTestRunner(verbosity=2).run(suite)
print('The canonical ELF byte-control runs locally; it is excluded here to avoid copying the full game binary.')
raise SystemExit(not result.wasSuccessful())
