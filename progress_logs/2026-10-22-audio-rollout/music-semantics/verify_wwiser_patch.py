#!/usr/bin/env python3
"""Exercise the actual pinned wwiser tree parser with endian/union controls."""

import argparse
import json
from pathlib import Path
import struct
import sys
import tempfile
from types import SimpleNamespace


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--wwiser", type=Path, required=True)
    parser.add_argument("--bank", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.wwiser))
    from wwiser.parser import wio, wmodel, wparser

    def parse(payload, big_endian, depth):
        with tempfile.NamedTemporaryFile() as temporary:
            temporary.write(payload)
            temporary.flush()
            reader = wio.FileReader(temporary)
            reader.set_endian(big_endian)
            root = wmodel.NodeRoot(reader, 89)
            wparser.AkDecisionTree__SetTree(root.node("fixture"), SimpleNamespace(version=89), len(payload), depth)
            return root

    def all_fields(node):
        result = []
        if node.get_nodename() == "field":
            result.append(node.get_attrs())
        for child in node.get_children() or []:
            result.extend(all_fields(child))
        return result

    def summarize(root):
        parsed = all_fields(root)
        return {"skips": root.get_skip_count(), "errors": root.get_error_count(),
                "audio_ids": [item["value"] for item in parsed if item.get("name") == "audioNodeId"],
                "child_spans": [(item["name"], item["value"]) for item in parsed
                                if item.get("name") in ("children.uIdx", "children.uCount")]}

    raw = args.bank.read_bytes()[4637:4745]
    expected_ids = [7009170, 624229073, 239447665, 370854976]
    result = {"warbase_be": summarize(parse(raw, True, 2))}
    assert result["warbase_be"]["skips"] == 0
    assert result["warbase_be"]["errors"] == 0
    assert result["warbase_be"]["audio_ids"] == expected_ids

    little = bytearray()
    for index in range(9):
        key, payload, weight, probability = struct.unpack_from(">IIHH", raw, index * 12)
        if index < 5:
            first, count = struct.unpack_from(">HH", raw, index * 12 + 4)
            little.extend(struct.pack("<IHHHH", key, first, count, weight, probability))
        else:
            little.extend(struct.pack("<IIHH", key, payload, weight, probability))
    result["equivalent_le"] = summarize(parse(bytes(little), False, 2))
    assert result["equivalent_le"] == result["warbase_be"]

    for label, order, big in [("be", ">", True), ("le", "<", False)]:
        # Real terminal IDs whose bits resemble branch halfwords still belong
        # to the terminal member of the union at maximum depth.
        for identity in [458753, 524289, 0x12345678]:
            payload = struct.pack(order + "IIHH", 0, identity, 50, 100)
            summary = summarize(parse(payload, big, 0))
            assert summary["audio_ids"] == [identity]
            assert summary["child_spans"] == []
            assert summary["skips"] == summary["errors"] == 0
            result[f"{label}_terminal_{identity}"] = summary
        # The existing bounded heuristic still accepts an early terminal when
        # the ID's halfwords cannot name records. No general mixed-depth proof.
        payload = struct.pack(order + "IIHH", 0, 0x12345678, 50, 100)
        summary = summarize(parse(payload, big, 1))
        assert summary["audio_ids"] == [0x12345678]
        result[f"{label}_early_terminal"] = summary
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
