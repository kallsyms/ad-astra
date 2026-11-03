"""Run the frozen caller and readiness controls in the actual target image."""
import unittest

import check_candidate089
import check_ready091

suite = unittest.TestSuite([
    unittest.defaultTestLoader.loadTestsFromModule(check_candidate089),
    unittest.defaultTestLoader.loadTestsFromModule(check_ready091),
])
result = unittest.TextTestRunner(verbosity=1).run(suite)
if not result.wasSuccessful():
    raise SystemExit(1)
import read_candidate004
import sample_candidate004
print('reader_sampler_import_PASS')
