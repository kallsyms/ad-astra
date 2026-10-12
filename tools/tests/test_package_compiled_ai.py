import copy
import json
from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_compiled_ai as ai


class CompiledAIContractTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.fixture = json.loads((Path(__file__).parent /
                                  "fixtures/echo-compiled-ai-slice.json").read_text())

    def graph_fixture(self):
        descriptor = ai.decode_graph(bytes.fromhex(self.fixture["graph"]["raw"]))
        nodes = {row["index"]: ai.decode_node(bytes.fromhex(row["raw"]))
                 for row in self.fixture["nodes"]}
        return descriptor, nodes

    def test_echo_runtime_slots_follow_children_and_preserve_repeated_nodes(self):
        descriptor, nodes = self.graph_fixture()
        slots = ai.graph_slots(descriptor, nodes)
        expected = self.fixture["expected"]
        self.assertEqual(len(slots), expected["expanded_count"])
        self.assertEqual(len({row["node"] for row in slots}), expected["unique_authored_count"])
        for slot, node in expected["node_by_slot"].items():
            self.assertEqual(slots[int(slot)]["node"], node)
        repeated = [row for row in slots if row["node"] == expected["repeated_authored_node"]]
        self.assertEqual([row["local_slot"] for row in repeated], expected["repeated_local_slots"])
        self.assertNotEqual(repeated[0]["parent"], repeated[1]["parent"])
        # The root is followed by a child in an unrelated authored row, so
        # root+slot is demonstrably not the native reference interpretation.
        self.assertEqual(slots[5]["node"], 149)

    def test_node_active_uses_one_word_without_adjacent_storage_contamination(self):
        for row in self.fixture["leaves"]:
            if bytes.fromhex(row["raw"])[2] != 0x0d:
                continue
            start = row["arg_start"]
            arguments = [0] * (start + 3)
            types = [0] * len(arguments)
            arguments[start:] = [int(word, 16) for word in row["storage_words"]]
            types[start:] = row["storage_types"]
            leaf = ai.decode_leaf(bytes.fromhex(row["raw"]), arguments, types)
            self.assertEqual(leaf["arity"], 1)
            self.assertEqual(leaf["operands"], [dict(word=row["storage_words"][0],
                                                   type=row["storage_types"][0])])
            arguments[start + 1:] = [0x7f800000, 0xffffffff]
            self.assertEqual(ai.decode_leaf(bytes.fromhex(row["raw"]), arguments, types), leaf)
        # Independent Echo storage beside leaf456 includes floats35/40,
        # which must never be described as that node-active predicate's timer.
        leaf456 = next(row for row in self.fixture["leaves"] if row["index"] == 456)
        self.assertEqual(leaf456["storage_words"], ["00000034", "420c0000", "42200000"])

    def test_verified_three_operand_consumers_and_unknown_arity(self):
        checked_opcodes = set()
        for row in self.fixture["leaves"]:
            opcode = bytes.fromhex(row["raw"])[2]
            if opcode not in (0x0b, 0x0f, 0x10, 0x3e):
                continue
            start = row["arg_start"]
            arguments = [0] * start + [int(word, 16) for word in row["storage_words"]]
            types = [0] * start + row["storage_types"]
            leaf = ai.decode_leaf(bytes.fromhex(row["raw"]), arguments, types)
            self.assertEqual(len(leaf["operands"]), 3)
            self.assertEqual([row["word"] for row in leaf["operands"]],
                             row["storage_words"])
            checked_opcodes.add(opcode)
        self.assertEqual(checked_opcodes, {0x0b, 0x0f, 0x10, 0x3e})
        unknown = ai.decode_leaf(bytes.fromhex("00007700"), [5, 6, 7], [1, 1, 1])
        self.assertIsNone(unknown["arity"])
        self.assertTrue(unknown["unresolved"])
        self.assertNotIn("operands", unknown)
        self.assertEqual(len(unknown["storage_preview"]), 3)
        for opcode in (0, 1):
            self.assertEqual(ai.decode_leaf(struct.pack(">HBB", 65535, opcode, 0),
                                            [], [])["operands"], [])

    def test_actor_command_predicate_consumes_only_the_expected_key(self):
        row = next(row for row in self.fixture["leaves"] if row["index"] == 306)
        start = row["arg_start"]
        arguments = [0] * start + [int(word, 16) for word in row["storage_words"]]
        types = [0] * start + row["storage_types"]
        leaf = ai.decode_leaf(bytes.fromhex(row["raw"]), arguments, types)
        self.assertEqual(leaf["predicate"], "actor_command_key_matches")
        self.assertEqual(leaf["operands"], [dict(word="00000001", type=1)])
        arguments[start + 1:] = [0xffffffff, 0x7f800000]
        self.assertEqual(ai.decode_leaf(bytes.fromhex(row["raw"]), arguments, types), leaf)

    def test_action_parameter_uses_signed_relative_bank_pointer(self):
        row = self.fixture["action_parameter_4d27"]
        # Original offsets and bytes are retained; unrelated resource regions
        # are zeroed rather than copying the full compiled AI resource.
        blob = bytearray(row["typed_payload_offset"] + 12)
        struct.pack_into(">I", blob, 0, len(blob))
        for name in ("bank_field", "bank_header", "pointer", "typed_payload"):
            offset = row[name + "_offset"]
            raw = bytes.fromhex(row[name + "_raw"])
            blob[offset:offset + len(raw)] = raw
        compiled = ai.CompiledAI(blob)
        result = compiled.action_parameter(0x4d, 27)
        self.assertEqual(result["schema"], row["expected_schema"])
        self.assertEqual(result["payload_prefix"], row["expected_prefix"])
        self.assertEqual(result["payload_offset"], row["typed_payload_offset"] + 4)
        self.assertIsNone(compiled.action_parameter(0x4d, 26))
        with self.assertRaisesRegex(ValueError, "outside bank"):
            compiled.action_parameter(0x4d, 48)
        # A valid backward pointer must remain signed rather than becoming a
        # large unsigned offset. Keep the copied payload clear of table fields.
        raw = bytes.fromhex(row["typed_payload_raw"])
        blob[0x84:0x84 + len(raw)] = raw
        struct.pack_into(">i", blob, row["pointer_offset"], 0x88 - row["pointer_offset"])
        backward = ai.CompiledAI(blob).action_parameter(0x4d, 27)
        self.assertEqual(backward["payload_offset"], 0x88)
        self.assertEqual(backward["payload_prefix"], row["expected_prefix"])
        struct.pack_into(">i", blob, row["pointer_offset"], -row["pointer_offset"])
        with self.assertRaisesRegex(ValueError, "pointer outside"):
            ai.CompiledAI(blob).action_parameter(0x4d, 27)

    def test_graph_rejects_cycles_missing_nodes_and_descriptor_count_mismatch(self):
        descriptor, nodes = self.graph_fixture()
        cyclic = copy.deepcopy(nodes)
        cyclic[descriptor["root_node"]]["child"] = descriptor["root_node"]
        with self.assertRaisesRegex(ValueError, "cycle"):
            ai.graph_slots(descriptor, cyclic)
        missing = dict(nodes)
        del missing[149]
        with self.assertRaisesRegex(ValueError, "outside node table"):
            ai.graph_slots(descriptor, missing)
        for count in (63, 65):
            wrong = dict(descriptor, node_count=count)
            with self.assertRaisesRegex(ValueError, "descriptor node count"):
                ai.graph_slots(wrong, nodes)
        with self.assertRaisesRegex(ValueError, "byte bound"):
            ai.graph_slots(dict(descriptor, node_count=256), nodes)

    def test_operand_and_serialized_table_bounds_are_checked(self):
        with self.assertRaisesRegex(ValueError, "operands outside"):
            ai.decode_leaf(bytes.fromhex("00000b00"), [1, 2], [2, 2])
        with self.assertRaisesRegex(ValueError, "counts differ"):
            ai.decode_leaf(bytes.fromhex("00000d00"), [1], [])
        blob = bytearray(128)
        struct.pack_into(">I", blob, 0, len(blob))
        compiled = ai.CompiledAI(blob)
        with self.assertRaisesRegex(ValueError, "outside table"):
            compiled.graph(0)
        struct.pack_into(">II", blob, 4, 1, 0x7fffffff)
        with self.assertRaises(ValueError):
            ai.CompiledAI(blob)


if __name__ == "__main__":
    unittest.main()
