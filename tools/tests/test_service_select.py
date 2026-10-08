import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from decode_service_select import decode_service_select


class ServiceSelectCaptureTests(unittest.TestCase):
    def test_independent_native_and_hardware_prefixes(self):
        fixture = json.loads((Path(__file__).resolve().parents[2] / "v2/internal/bap/testdata/service_select_host_prefix.json").read_text())
        for source in (fixture, fixture["hardware_resume"]):
            prefix = bytes.fromhex(source["host_prefix_hex"])
            body = bytearray(4111)
            body[0] = 3
            body[0x203:0x205] = len(prefix).to_bytes(2, "big")
            body[0x205:0x205 + len(prefix)] = prefix
            decoded = decode_service_select(body)
            self.assertEqual(decoded["descriptor"]["resolved_activity_index"], source["requested_activity_index"])
            self.assertEqual(decoded["descriptor"]["checkpoint_ordinal"], source["checkpoint_ordinal"])
            body[0x203:0x205] = (52).to_bytes(2, "big")
            with self.assertRaises((ValueError, EOFError)):
                decode_service_select(body)


if __name__ == "__main__":
    unittest.main()
