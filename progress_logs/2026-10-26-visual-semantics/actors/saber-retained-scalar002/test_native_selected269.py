import sys
import types
import unittest
from unittest.mock import patch

from native_selected_profile201 import current_content_target
from read_scalar002 import IncoherentRead


class ClassificationTests(unittest.TestCase):
    def test_success_preserves_exact_target(self):
        row = {"owner": 1, "unit_handle": 2}
        module = types.SimpleNamespace(current_target=lambda *args: row)
        with patch.dict(sys.modules, {"rpcs3_mission_target": module}):
            self.assertIs(current_content_target(None, 1, 2), row)

    def test_only_exact_failed_final_coherence_bracket_becomes_incoherent(self):
        def fail(*args):
            raise RuntimeError("target moved during observation")

        module = types.SimpleNamespace(current_target=fail)
        with patch.dict(sys.modules, {"rpcs3_mission_target": module}):
            with self.assertRaises(IncoherentRead):
                current_content_target(None, 1, 2)

    def test_identity_generation_and_transport_failures_still_stop(self):
        failures = [
            "target entity lifetime changed",
            "target definition or unit ownership changed",
            "socket closed",
            "target moved during observation: different error",
        ]
        for text in failures:
            with self.subTest(text=text):
                def fail(*args):
                    raise RuntimeError(text)

                module = types.SimpleNamespace(current_target=fail)
                with patch.dict(sys.modules, {"rpcs3_mission_target": module}):
                    with self.assertRaises(RuntimeError) as error:
                        current_content_target(None, 1, 2)
                    self.assertNotIsInstance(error.exception, IncoherentRead)


if __name__ == "__main__":
    unittest.main()
