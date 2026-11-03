"""Run the frozen Candidate142 controls in the exact host target image."""
import unittest
import check_content245
import check_candidate251
import check_ready155
suite = unittest.TestSuite(unittest.defaultTestLoader.loadTestsFromModule(module)
    for module in [check_content245, check_candidate251, check_ready155])
result = unittest.TextTestRunner(verbosity=2).run(suite)
if not result.wasSuccessful():
    raise SystemExit(1)
import read_candidate246
import sample_candidate247
import prepare_candidate249
print("reader_sampler_prepare_import_PASS")
