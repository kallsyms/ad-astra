"""Run the frozen Candidate142 controls in the exact host target image."""
import unittest
import check_content138
import check_candidate160
import check_ready155
suite = unittest.TestSuite(unittest.defaultTestLoader.loadTestsFromModule(module)
    for module in [check_content138, check_candidate160, check_ready155])
result = unittest.TextTestRunner(verbosity=2).run(suite)
if not result.wasSuccessful():
    raise SystemExit(1)
import read_candidate137
import sample_candidate137
import prepare_candidate160
print("reader_sampler_prepare_import_PASS")
