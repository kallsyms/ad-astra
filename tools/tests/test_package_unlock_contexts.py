"""Regression checks for research errors that would invent unlock semantics."""

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from package_unlock_contexts import ContextGraph, coverage, expression_tree


def steps(*instructions):
    return [dict(opcode=opcode, operand=f"{operand:08x}")
            for opcode, operand in instructions]


def boolean_value(tree, enabled):
    if tree[0] == "flag":
        return tree[1] in enabled
    if tree[0] == "not":
        return not boolean_value(tree[1], enabled)
    if tree[0] == "and":
        return all(boolean_value(child, enabled) for child in tree[1:])
    raise AssertionError(f"unexpected fixture operation: {tree[0]}")


class UnlockContextsTest(unittest.TestCase):
    def test_eris_offer_requires_first_flag_and_absence_of_second(self):
        # Installed Eris sale predicate: 0157 0158 NOT AND. Listing both
        # operands as positive requirements would reverse half its meaning.
        tree = expression_tree(steps((1, 0x157), (1, 0x158), (2, 0), (4, 0)))
        for enabled, expected in [(set(), False), ({0x157}, True),
                                  ({0x158}, False), ({0x157, 0x158}, False)]:
            with self.subTest(enabled=enabled):
                self.assertEqual(boolean_value(tree, enabled), expected)

    def test_equal_numbers_do_not_cross_namespaces(self):
        graph = ContextGraph({
            1991: dict(scope="character_history", slot=450),
            2: dict(scope="account_history", slot=450),
        }, {})
        graph.add(dict(id="action", kind="vendor_action_condition", unknown_0a=1991),
                  steps((10, 1991), (11, 200), (8, 0)))
        graph.add(dict(id="account", kind="vendor_event_condition"), steps((1, 2)))
        summary = coverage(graph, set())
        self.assertEqual(summary["contextual_slots"], 0)
        rows = {row["runtime_id"]: row for row in graph.export_flags()}
        self.assertEqual(rows[1991]["reads"], [])
        self.assertEqual(rows[2]["reads"], ["account"])
        self.assertEqual(graph.scalar_reads[1991], {"action"})

    def test_scalar_comparison_preserves_signed_constant_and_order(self):
        tree = expression_tree(steps((10, 702), (11, 1), (21, 0), (8, 0)))
        self.assertEqual(tree, ["equal", ["scalar", 702],
                                ["negate", ["constant_u32", 1]]])

    def test_malformed_expressions_fail_without_partial_claims(self):
        invalid = [steps((99, 0)), steps((4, 0)), steps((1, 2), (1, 3)),
                   steps(*[(11, 0)] * 65)]
        for instructions in invalid:
            with self.subTest(instructions=instructions):
                with self.assertRaises(ValueError):
                    expression_tree(instructions)
        self.assertEqual(expression_tree([]), ["empty"])


if __name__ == "__main__":
    unittest.main()
