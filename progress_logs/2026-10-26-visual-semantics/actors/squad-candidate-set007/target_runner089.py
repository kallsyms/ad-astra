"""Run the finite offline controls and module imports in the retained target image."""
import unittest

import check_candidate089

suite = unittest.defaultTestLoader.loadTestsFromModule(check_candidate089)
result = unittest.TextTestRunner(verbosity=1).run(suite)
if not result.wasSuccessful():
    raise SystemExit(1)
import read_candidate004
import sample_candidate004
print('reader_sampler_import_PASS')
