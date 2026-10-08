import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_native_types as native


class NativeTypesTests(unittest.TestCase):
    def test_independent_native_types_resolve_across_index_banks(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/encounter-native-types.json").read_text())
        decoded = {}
        for case in fixture["cases"]:
            segments = {int(address): bytes.fromhex(value) for address, value in case["segments"].items()}

            def read(address, size):
                for start, data in segments.items():
                    if start <= address and address + size <= start + len(data):
                        return data[address - start:address - start + size]
                raise ValueError("read outside independent fixture")

            decoded.update(native.decode_index(read, case["index_address"], 1))
        # Native metadata independently disproves definition+8 as a parent:
        # the performance definition derives from the sensor definition,
        # while its runtime view derives from a different runtime class.
        self.assertEqual(decoded["80800386"]["parent"], "80800489")
        self.assertEqual(decoded["808003c0"]["parent"], "80800404")
        self.assertEqual(decoded["8080247d"]["guid"], "cf55bf0e")
        self.assertEqual(decoded["8080292c"]["size"], 88)

    def test_inheritance_cycle_does_not_produce_a_plausible_chain(self):
        with self.assertRaisesRegex(ValueError, "cyclic"):
            native.ancestry({"a": {"parent": "b"}, "b": {"parent": "a"}}, "a")


if __name__ == "__main__":
    unittest.main()
