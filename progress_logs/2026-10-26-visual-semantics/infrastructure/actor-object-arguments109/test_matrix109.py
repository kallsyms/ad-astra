import copy
import json
from pathlib import Path
import tempfile
import unittest

import matrix109


def baseline():
    values = [1, 0, 1.0, 0, 0, 0.0, 3, 0, 1.0]
    fields = {"field" + str(index): value for index, value in enumerate(values)}
    applied = [dict(revision=values[index], immediate_revision=values[index + 1],
                    target=values[index + 2], current=values[index + 2]) for index in (0, 3, 6)]
    return fields, applied


class Matrix109Tests(unittest.TestCase):
    def test_leaf_isolation_and_earlier_channel_hold(self):
        fields, applied = baseline()
        original = copy.deepcopy((fields, applied))
        result = matrix109.prepare(fields, applied)
        self.assertEqual((fields, applied), original)
        self.assertEqual(len(result["phases"]), 12)
        for channel in (0, 1):
            rows = [row for row in result["phases"] if row["channel"] == channel]
            keys = ["field" + str(channel * 3 + index) for index in range(3)]
            self.assertEqual(rows[0]["changed_fields"], [keys[0]])
            self.assertEqual(rows[1]["changed_fields"], [keys[2]])
            self.assertEqual(rows[2]["changed_fields"], [keys[0]])
            self.assertTrue(rows[2]["requires_intermediate_sample"])
            self.assertNotEqual(rows[4]["fields"][keys[0]], rows[4]["fields"][keys[1]])
            self.assertEqual(rows[-1]["fields"][keys[1]], fields[keys[1]])
            self.assertGreater(rows[-1]["expected_applied"][channel]["immediate_revision"], fields[keys[1]])
        channel1 = result["phases"][6:]
        for key in ("field0", "field1", "field2", "field6", "field7", "field8"):
            self.assertEqual(len({row["fields"][key] for row in channel1}), 1)
        for row in result["phases"]:
            self.assertEqual([row["fields"][key] for key in ("field6", "field7", "field8")],
                             [fields[key] for key in ("field6", "field7", "field8")])

    def test_partial_mismatched_or_exhausted_baselines_refuse(self):
        for variant in ("omitted", "unsettled", "stale-counter", "no-headroom", "nan", "bool-counter"):
            fields, applied = baseline()
            if variant == "omitted":
                del fields["field4"]
            elif variant == "unsettled":
                applied[0]["current"] = 0.5
            elif variant == "stale-counter":
                applied[0]["immediate_revision"] = 1
            elif variant == "no-headroom":
                fields["field0"] = matrix109.MAX_REVISION
            elif variant == "nan":
                fields["field2"] = float("nan")
            else:
                fields["field0"] = True
            with self.assertRaises(ValueError, msg=variant):
                matrix109.prepare(fields, applied)

    def test_actual_cli_exclusive_output(self):
        import sys
        from unittest.mock import patch
        fields, applied = baseline()
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            source, output = root / "baseline.json", root / "plan.json"
            source.write_text(json.dumps(dict(fields=fields, applied=applied)))
            argv = ["matrix109.py", "--baseline", str(source), "--output", str(output)]
            with patch.object(sys, "argv", argv):
                matrix109.main()
                self.assertEqual(len(json.loads(output.read_text())["phases"]), 12)
                original = output.read_bytes()
                with self.assertRaises(FileExistsError):
                    matrix109.main()
                self.assertEqual(output.read_bytes(), original)


if __name__ == "__main__":
    unittest.main()
