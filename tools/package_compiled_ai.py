#!/usr/bin/env python3
"""Inspect PS3 1.24 compiled AI without treating nearby storage as operands.

Native 002346bc selects predicate consumers; their arities are independent of
the shared argument pool. Native 002332cc assigns graph-local slots by visiting
each authored node, then its child, then its sibling. Repeated authored nodes
therefore create distinct runtime instances. This module does not simulate AI.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

import package_sensor_catalog as package


ABSENT = 0xffff

# Only consumers whose argument reads have been checked are listed here.
# Other opcodes deliberately retain an unresolved arity.
PREDICATES = {
    0x00: ("true", 0, "002346bc case00"),
    0x01: ("false", 0, "002346bc case01"),
    0x05: ("clock_deadline_reached", 1, "002346bc case05"),
    0x06: ("named_input_admitted", 1, "002378a0 / 002331dc"),
    0x0b: ("random_deadline_reached", 3, "002346bc case0b / 00232ec8"),
    0x0d: ("node_active", 1, "002346bc case0d"),
    0x0f: ("active_elapsed_comparison", 3, "002346bc case0f / 0023d050 / 002373d8"),
    0x10: ("inactive_elapsed_comparison", 3, "002346bc case10 / 0023d148 / 00237480"),
    0x3e: ("value_input_comparison", 3, "002346bc case3e / 00239e7c"),
    0x61: ("actor_command_key_matches", 1,
           "002346bc case61 / 0023c200 / 002589f8 / 00288528"),
}

TABLES = {
    "graphs": (0x04, 0x808014db, 8),
    "references": (0x0c, 0x80801445, 4),
    "booleans": (0x14, 0x808013a5, 4),
    "leaves": (0x1c, 0x80801415, 4),
    "states": (0x24, 0x808012fb, 20),
    "transition_conditions": (0x34, 0x808013a2, 2),
    "names": (0x4c, 0x80800070, 4),
    "arguments": (0x5c, 0x80800007, 4),
    "argument_types": (0x64, 0x80804483, 1),
    "nodes": (0x6c, 0x80801364, 8),
    "actions": (0x74, 0x8080136c, 4),
}


def decode_graph(row):
    if len(row) != 8:
        raise ValueError("graph descriptor must contain eight bytes")
    return dict(raw=row.hex(), node_count=row[2],
                root_node=struct.unpack_from(">H", row, 4)[0])


def decode_node(row):
    if len(row) != 8:
        raise ValueError("node record must contain eight bytes")
    state, child, sibling, unknown = struct.unpack(">4H", row)
    return dict(state=state, child=child, sibling=sibling, unknown=unknown)


def graph_slots(descriptor, nodes):
    """Expand native traversal slots, preserving repeated authored instances.

    ``nodes`` may be a sequence or an index-keyed mapping of decoded rows.
    Cycles are checked on the current path, never by global deduplication.
    """
    count = descriptor["node_count"]
    root = descriptor["root_node"]
    if not 0 <= count <= 255:
        raise ValueError("graph node count outside native byte bound")
    if root == ABSENT:
        if count:
            raise ValueError("absent graph root with nonzero node count")
        return []
    result = []

    def visit(index, parent, path):
        if index == ABSENT:
            return
        if index in path:
            raise ValueError(f"graph node cycle at {index}")
        if len(result) >= count:
            raise ValueError("graph traversal exceeds descriptor node count")
        try:
            node = nodes[index]
        except (IndexError, KeyError):
            raise ValueError(f"graph node {index} outside node table") from None
        if index < 0:
            raise ValueError("negative graph node index")
        slot = len(result)
        result.append(dict(local_slot=slot, node=index, parent=parent, **node))
        visit(node["child"], slot, path + (index,))
        visit(node["sibling"], parent, path + (index,))

    visit(root, None, ())
    if len(result) != count:
        raise ValueError("graph traversal does not match descriptor node count")
    return result


def decode_leaf(row, arguments, argument_types):
    """Read exactly the operands justified by the native opcode consumer."""
    if len(row) != 4:
        raise ValueError("leaf record must contain four bytes")
    start, opcode, unknown = struct.unpack(">HBB", row)
    if len(arguments) != len(argument_types):
        raise ValueError("argument and type pool counts differ")
    result = dict(opcode=f"{opcode:02x}", arg_start=start, unknown=unknown)
    known = PREDICATES.get(opcode)
    if known is None:
        if start > len(arguments):
            raise ValueError("unknown leaf argument start outside pool")
        result.update(arity=None, unresolved=True,
                      storage_preview=[dict(word=f"{arguments[i]:08x}",
                                            type=argument_types[i])
                                       for i in range(start, min(start + 3, len(arguments)))])
        return result
    name, arity, consumer = known
    if arity and (start >= len(arguments) or start + arity > len(arguments)):
        raise ValueError("leaf operands outside argument pool")
    result.update(predicate=name, arity=arity, native_consumer=consumer,
                  operands=[dict(word=f"{arguments[i]:08x}", type=argument_types[i])
                            for i in range(start, start + arity)])
    return result


class CompiledAI:
    def __init__(self, blob):
        if package.word(blob, 0) != len(blob):
            raise ValueError("compiled AI resource size mismatch")
        self.blob = blob
        self.tables = {name: package.array(blob, field, schema, stride)
                       for name, (field, schema, stride) in TABLES.items()}
        self.arguments = [package.word(blob, p) for p in self.tables["arguments"]]
        self.argument_types = [blob[p] for p in self.tables["argument_types"]]
        if len(self.arguments) != len(self.argument_types):
            raise ValueError("argument and type pool counts differ")

    def _offset(self, table, index):
        rows = self.tables[table]
        if not 0 <= index < len(rows):
            raise ValueError(f"{table} index {index} outside table")
        return rows[index]

    def graph(self, index):
        p = self._offset("graphs", index)
        descriptor = decode_graph(self.blob[p:p + 8])
        nodes = [decode_node(self.blob[o:o + 8]) for o in self.tables["nodes"]]
        slots = graph_slots(descriptor, nodes)
        for slot in slots:
            self._offset("states", slot["state"])
        return dict(index=index, descriptor_offset=p, **descriptor, slots=slots)

    def leaf(self, index):
        p = self._offset("leaves", index)
        result = decode_leaf(self.blob[p:p + 4], self.arguments, self.argument_types)
        return dict(index=index, offset=p, **result)

    def condition(self, index, path=()):
        if index == -1:
            return None
        if index in path:
            raise ValueError(f"boolean condition cycle at {index}")
        p = self._offset("booleans", index)
        start, count, operation = struct.unpack_from(">HBB", self.blob, p)
        if operation in (0, 1) and count != 1:
            raise ValueError("unary boolean condition must contain one reference")
        children = []
        for i in range(start, start + count):
            ref = self._offset("references", i)
            target, kind, unknown = struct.unpack_from(">HBB", self.blob, ref)
            if kind == 0:
                child = self.leaf(target)
            elif kind == 1:
                child = self.condition(target, path + (index,))
            else:
                child = dict(unresolved=True, reference_kind=kind, index=target)
            children.append(dict(reference_index=i, unknown=unknown, condition=child))
        return dict(index=index, operation=operation,
                    operator={0: "identity", 1: "not", 2: "and", 3: "or"}.get(operation),
                    unresolved=operation not in (0, 1, 2, 3),
                    children=children)

    def state(self, index):
        p = self._offset("states", index)
        action_start, initial, transition_start = struct.unpack_from(">HhH", self.blob, p + 8)
        transition_count = self.blob[p + 14]
        counts = self.blob[p + 15:p + 18]
        actions = []
        first = action_start
        for bucket, count in zip(("sustained", "entry", "exit"), counts):
            for i in range(first, first + count):
                action = self._offset("actions", i)
                opcode, unknown, parameter = struct.unpack_from(">BBH", self.blob, action)
                actions.append(dict(index=i, bucket=bucket, opcode=f"{opcode:02x}",
                                    unknown=unknown, parameter=parameter))
            first += count
        transitions = [self.condition(struct.unpack_from(
            ">h", self.blob, self._offset("transition_conditions", i))[0])
                       for i in range(transition_start, transition_start + transition_count)]
        return dict(index=index, offset=p, raw=self.blob[p:p + 20].hex(),
                    flags=self.blob[p + 18], actions=actions,
                    initial=self.condition(initial), transitions=transitions)

    def action_parameter(self, opcode, index):
        if not 0 <= opcode < 0x100:
            raise ValueError("action opcode outside byte bound")
        rows = package.array(self.blob, 0x7c + opcode * 8, 0x80804567, 4)
        if not 0 <= index < len(rows):
            raise ValueError("action parameter index outside bank")
        pointer = rows[index]
        relative = struct.unpack_from(">i", self.blob, pointer)[0]
        if relative == 0:
            return None
        target = pointer + relative
        if target < 4 or target + 8 > len(self.blob):
            raise ValueError("action parameter pointer outside resource")
        return dict(opcode=f"{opcode:02x}", index=index, pointer_offset=pointer,
                    payload_offset=target, schema=f"{package.word(self.blob, target - 4):08x}",
                    payload_prefix=self.blob[target:target + 8].hex())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("resource", type=Path)
    parser.add_argument("--graph", type=int, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    blob = args.resource.read_bytes()
    compiled = CompiledAI(blob)
    graph = compiled.graph(args.graph)
    states = {slot["state"]: compiled.state(slot["state"]) for slot in graph["slots"]}
    source = dict(bytes=len(blob), sha256=hashlib.sha256(blob).hexdigest())
    args.output.write_text(json.dumps(dict(format_version=1, source=source,
                                          graph=graph, states=states), indent=2) + "\n")


if __name__ == "__main__":
    main()
