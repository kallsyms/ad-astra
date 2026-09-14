import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from client_error_catalog import CATALOG, coverage, decode_bank, decode_trace, error_name, load_conditions, table


class ClientErrorCatalogTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.catalog = json.loads(CATALOG.read_text())
        cls.entries = {row["code"]: row for row in cls.catalog["errors"]}

    def test_known_live_errors_and_state_mapping(self):
        for code, name in [(104, "baboon"), (67, "olive"), (188, "cockatoo"), (174, "weasel")]:
            self.assertEqual(self.entries[code]["name"], name)
        self.assertEqual(len(self.entries), 284)
        baboon = self.entries[104]["state_mappings"]
        self.assertEqual(len(baboon), 1)
        self.assertEqual((baboon[0]["state"], baboon[0]["domain"], baboon[0]["startup"]), (36, 0, False))
        self.assertEqual(self.entries[174]["default_predicates"], [17])
        self.assertEqual(self.entries[67]["default_predicates"], [21])

    def test_ambiguous_names_are_not_collapsed(self):
        self.assertEqual([row["code"] for row in self.catalog["errors"] if row["name"] == "oxen"], [42, 76])

    def test_checked_in_annotations_match_the_validated_family_sources(self):
        conditions = load_conditions()
        for entry in self.catalog["errors"]:
            self.assertEqual(entry["conditions"], conditions.get(entry["id"], []), entry["id"])

    def test_trace_ignores_unrelated_registers_and_normal_transitions(self):
        raw = (
            "reply=hit,00355d54,1,2,3,r3=0000000000000019,r4=0000000000000043,r7=deadbeef,r7m=cafebabe|"
            "hit,002715dc,1,2,3,r3=19,r4=68|"
            "hit,00355d54,1,2,3,r3=19,r4=ffffffffffffffff|"
            "hit,00355d54,1,2,3,r3=19,r4=0000000000000009\n"
            "hit,00535ee4,1,2,3,r3=01abffc8,r4=0000000000000068"
        )
        events = decode_trace(raw, self.catalog)
        self.assertEqual([e["name"] for e in events], ["olive", "baboon"])
        self.assertEqual(events[0]["target_stage"], 25)
        self.assertEqual(events[0]["lr"], "0x00000002")
        self.assertNotIn("target_stage", events[1])  # r3 is a latch pointer here.
        self.assertEqual(events[1]["line"], 2)
        self.assertNotIn("deadbeef", json.dumps(events))
        self.assertNotIn("cafebabe", json.dumps(events))

    def test_trace_keeps_unknown_codes_without_guessing(self):
        events = decode_trace("hit,00355d54,1,2,3,r3=19,r4=1234", self.catalog)
        self.assertEqual(events[0]["code"], 0x1234)
        self.assertIsNone(events[0]["name"])

    def test_localized_name_extraction(self):
        self.assertEqual(error_name("Visit help.bungie.net and search for error code:\nweasel"), "weasel")
        self.assertEqual(error_name("Find more info by searching for:\nbaboon"), "baboon")
        self.assertEqual(error_name("Visit help.bungie.net and search for:\ncattle"), "cattle")
        self.assertEqual(error_name("Visit help.bungie.net and search\noyster"), "oyster")
        self.assertIsNone(error_name("Visit help.bungie.net and search for: Storage Space"))
        self.assertIsNone(error_name("You have been returned to Orbit because you were inactive."))

    def test_family_annotations_keep_independent_causes_and_validate_evidence(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            families = root / "families"
            families.mkdir()
            for name, meaning in [("a", "timeout"), ("b", "public timeout")]:
                (families / f"{name}.json").write_text(json.dumps({"0x068": [
                    {"meaning": meaning, "evidence": "0x0033ab60", "confidence": "proven"}]}))
            result = load_conditions(families)
            self.assertEqual([c["meaning"] for c in result["0x068"]], ["timeout", "public timeout"])
            self.assertEqual(result["0x068"][1]["source"], "b.json")
            (families / "bad.json").write_text(json.dumps({"0x068": [{"meaning": "guess"}]}))
            with self.assertRaisesRegex(ValueError, "invalid condition"):
                load_conditions(families)

    def test_coverage_does_not_promote_unresolved_annotations(self):
        rows = [{"id": "0x001", "name": None, "conditions": []},
                {"id": "0x002", "name": "example", "conditions": [{"confidence": "unresolved"}]},
                {"id": "0x003", "name": None, "conditions": [{"confidence": "inferred"}]}]
        report = coverage({"errors": rows})
        self.assertEqual(report["counts"], {"proven": 0, "inferred": 1, "unresolved": 1, "unannotated": 1})
        self.assertEqual(report["codes"]["unresolved"], ["0x002"])

    def test_two_part_shifted_string_and_empty_string(self):
        container = bytearray(40)
        struct.pack_into(">III", container, 0, 40, 2, 8)  # hashes at 0x20
        struct.pack_into(">II", container, 32, 0x12345678, 0x87654321)
        english = bytearray(126)
        struct.pack_into(">II", english, 36, 2, 8)  # combinations at 0x40
        struct.pack_into(">iI", english, 64, 16, 2)  # parts at 0x50 and 0x64
        struct.pack_into(">iI", english, 72, 8, 0)
        struct.pack_into(">i", english, 84, 36)
        struct.pack_into(">HHH", english, 92, 2, 2, 1)
        struct.pack_into(">i", english, 104, 18)
        struct.pack_into(">HHH", english, 112, 4, 4, 1)
        english[120:] = bytes(c - 1 for c in b"baboon")
        self.assertEqual(decode_bank(bytes(container), bytes(english)), {0x12345678: "baboon", 0x87654321: ""})
        struct.pack_into(">I", english, 36, 1)
        with self.assertRaisesRegex(ValueError, "count mismatch"):
            decode_bank(bytes(container), bytes(english))

    def test_invalid_table_does_not_silently_truncate(self):
        with self.assertRaises(ValueError):
            table(struct.pack(">Ii", 2, -100), 0, 32)
        with self.assertRaises(ValueError):
            table(struct.pack(">II", 0xffffffff, 0), 0, 32)


if __name__ == "__main__":
    unittest.main()
