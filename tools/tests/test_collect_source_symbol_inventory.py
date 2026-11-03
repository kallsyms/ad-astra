import importlib.util
import json
from pathlib import Path
import unittest


SCRIPT = Path(__file__).resolve().parents[1] / "collect_source_symbol_inventory.py"
SPEC = importlib.util.spec_from_file_location("source_inventory", SCRIPT)
INVENTORY = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(INVENTORY)


class SourceInventoryTests(unittest.TestCase):
    def test_python_distinguishes_attribute_dictionary_and_computed_property(self):
        source = 'class Model:\n    def run(self):\n        self.visible = {"state": 2}\n        return self.visible["state"]\n'
        rows = list(INVENTORY.python_rows("tools/sample.py", source))
        kinds = {(row["kind"], row["name"]) for row in rows}
        self.assertIn(("attribute_reference", "visible"), kinds)
        self.assertIn(("dictionary_key", "state"), kinds)
        self.assertIn(("property_reference", "state"), kinds)
        self.assertTrue(all(row["location"]["line"] > 0 for row in rows))

    def test_javascript_retains_named_and_dynamic_tokens_without_reading_comments(self):
        source = '// ignoredField\nconst record = {visible: true}; record[name] = `value${suffix}`;'
        rows = list(INVENTORY.javascript_rows("scripts/sample.js", source))
        names = {row["name"] for row in rows}
        self.assertIn("visible", names)
        self.assertIn("name", names)
        self.assertIn("`value${suffix}`", names)
        self.assertNotIn("ignoredField", names)

    def test_json_collapses_array_shape_and_separates_content_identity_keys(self):
        source = '{"rows":[{"state":0},{"state":2}],"12345678":{"enabled":true}}'
        rows = list(INVENTORY.json_rows("content/sample.json", source))
        by_pointer = {row["json_pointer_pattern"]: row for row in rows}
        state = by_pointer["/rows/[*]/state"]
        self.assertEqual(state["occurrences"], 2)
        self.assertEqual(state["scalar_values"], [0, 2])
        self.assertEqual(by_pointer["/{content_id}"]["kind"], "content_identity_key")
        self.assertEqual(by_pointer["/{content_id}/enabled"]["scalar_values"], [True])

    def test_json_retains_full_domains_and_exact_repeated_content_locations(self):
        source = json.dumps({"rows": [{"state": value, "12345678": True} for value in range(70)]})
        identities, domains = [], []
        rows = list(INVENTORY.json_rows("content/sample.json", source, identities.append, domains.append))
        state = next(row for row in rows if row["json_pointer_pattern"] == "/rows/[*]/state")
        full = next(row for row in domains if row["source_id"] == state["id"])
        self.assertEqual(len(state["scalar_values"]), 64)
        self.assertTrue(state["scalar_values_truncated"])
        self.assertEqual(set(full["scalar_values"]), set(range(70)))
        self.assertEqual(len(identities), 70)
        self.assertEqual(len({row["id"] for row in identities}), 70)
        self.assertEqual(identities[0]["json_pointer"], "/rows/0/12345678")


if __name__ == "__main__":
    unittest.main()
