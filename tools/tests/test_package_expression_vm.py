import json
from pathlib import Path
import sys
import struct
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_encounter_graph as graph
import package_expression_vm as vm


def walk(actions):
    for action in actions:
        yield action
        for key in ("actions", "on_true", "on_false"):
            yield from walk(action.get(key, []))
        for group in action.get("action_groups", []):
            yield from walk(group["actions"])


class ExpressionBehaviorTests(unittest.TestCase):
    def test_native_body_vitality_is_not_a_writable_actor_argument(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/taniks-expression-channels.json").read_text())
        blob = bytes.fromhex(fixture["hex"])
        decoded = vm.component(blob, fixture["component_root"])
        writable = {row["name_hash"]: row["channel_index"] for row in decoded["writable_names"]}
        native = {row["name_hash"]: row["channel_index"] for row in decoded["native_input_names"]}
        # Independent native named tables: body_vitality is getter-only;
        # shield_vitality can be written through retained vector slot7.
        self.assertEqual(native["be57ce2e"], 8)
        self.assertNotIn("be57ce2e", writable)
        self.assertEqual(writable["ddb0f48b"], 26)
        self.assertEqual(decoded["channels"][8]["writable_slot"], -1)
        self.assertEqual(decoded["channels"][26]["writable_slot"], 7)

        first = vm.package.array(blob, fixture["component_root"] + 0x88, 0x8080087b, 12)[0]
        for invalid_index in (8, len(decoded["channels"])):
            corrupted = bytearray(blob)
            struct.pack_into(">I", corrupted, first + 8, invalid_index)
            with self.assertRaises(ValueError):
                vm.component(corrupted, fixture["component_root"])

    def test_walker_expression_combines_absolute_components(self):
        # Untouched channel54 bytecode from809dcdfc. The native15 handler
        # clears sign bits; this expression adds the absolute XYZ of input1
        # to every absolute lane of input0.
        code = bytes.fromhex("3c00153c012200153c01225515013c0122aa150121013e00")
        store, = vm.symbolic(vm.decode(code), [])["stores"]
        self.assertEqual(vm.evaluate(store["value"], [[-2, 0, 5, -7], [-3, 4, -5, 100]]),
                         [14, 12, 17, 19])

    def test_authored_darkness_increments_and_decrements_are_bounded(self):
        fixture = json.loads((Path(__file__).parent / "fixtures/encounter-patterns.json").read_text())
        blob = bytes.fromhex(fixture["tags"]["8108e111"]["hex"])
        actions = list(walk(graph.parse_pattern(blob)))
        assignments = [action for action in actions if action.get("kind") == "assign_variable"]
        self.assertEqual(len(assignments), 2)
        # Expected behavior comes from the independently embedded authored
        # expressions, not from repeating the bytecode interpreter in the test.
        for action in assignments:
            store, = action["value"]["program"]["analysis"]["stores"]
            for value in (0, 1, 9, 10):
                expected = max(0, value - 1) if "max" in action["diagnostic_text"] else min(10, value + 1)
                actual = vm.evaluate(store["value"], [[value] * 4])
                self.assertEqual(actual[0], expected)
        predicates = [predicate for action in actions for predicate in action.get("predicates", [])]
        ten = [p for p in predicates if p.get("diagnostic_text") == "darkness_snare >= 10"]
        self.assertEqual(len(ten), 2)
        self.assertTrue(all(p["comparison"] == "greater_or_equal" for p in ten))

    def test_framing_and_unknown_math_cannot_silently_produce_a_value(self):
        for code in (b"\x3c", b"\xff"):
            with self.assertRaises(ValueError):
                vm.decode(code)
        with self.assertRaisesRegex(ValueError, "underflow"):
            vm.symbolic(vm.decode(bytes.fromhex("013e00")), [])
        result = vm.symbolic(vm.decode(bytes.fromhex("3c00283e00")), [])
        self.assertTrue(result["unresolved"])
        self.assertEqual(result["stores"], [])
        with self.assertRaisesRegex(ValueError, "constant index"):
            vm.symbolic(vm.decode(bytes.fromhex("34013e00")), [[0] * 4])

    def test_swizzle_keeps_lane_order_and_empty_program_does_not_write_zero(self):
        code = vm.decode(bytes.fromhex("3c00221b3e00"))
        store, = vm.symbolic(code, [])["stores"]
        self.assertEqual(vm.evaluate(store["value"], [[2, 3, 5, 7]]), [2, 3, 5, 7])
        self.assertEqual(vm.symbolic([], [])["stores"], [])


if __name__ == "__main__":
    unittest.main()
