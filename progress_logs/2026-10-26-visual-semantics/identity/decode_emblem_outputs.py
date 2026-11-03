#!/usr/bin/env python3
"""Check private Go outputs with the retained independent native-schema reader."""

import argparse
import hashlib
import json
import runpy
import sys
from pathlib import Path


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def differences(left, right, path=""):
    if type(left) is not type(right):
        return [path]
    if isinstance(left, dict):
        result = []
        for key in sorted(set(left) | set(right)):
            if key not in left or key not in right:
                result.append(f"{path}/{key}")
            else:
                result.extend(differences(left[key], right[key], f"{path}/{key}"))
        return result
    if isinstance(left, list):
        if len(left) != len(right):
            return [path]
        return [item for i, (a, b) in enumerate(zip(left, right))
                for item in differences(a, b, f"{path}/{i}")]
    return [] if left == right else [path]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--outputs", type=Path, required=True)
    parser.add_argument("--decoder", type=Path, required=True)
    parser.add_argument("--schema", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--receipt", type=Path, required=True)
    args = parser.parse_args()
    expected_elf = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    if digest(args.elf) != expected_elf:
        raise ValueError("pristine schema ELF mismatch")
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload

    native = runpy.run_path(str(args.decoder))
    definitions = json.loads(args.schema.read_text())
    outputs = json.loads(args.outputs.read_text())
    if [x["phase"] for x in outputs] != ["A", "B", "A2", "ordinary-cleanup"]:
        raise ValueError("expected complete A/B/A2 plus disabled-fixture output")
    bodies, trees, rows = [], [], []
    for item in outputs:
        payload = bytes.fromhex(item["resource_payload_hex"])
        parents = parse_bap7b_payload({}, payload)
        if len(parents) != 1 or len(parents[0].children) != 1:
            raise ValueError("unexpected ResourceList shape")
        parent, child = parents[0], parents[0].children[0]
        if (parent.parent_type, parent.parent_key, child.token, child.key) != (
                0, 0x4000000007BAD13F, 0x30D274D2, 0x200000000EF35EC8):
            raise ValueError("World owner/type/token mismatch")
        body = bytes.fromhex(item["world_body_hex"])
        if child.payload != body:
            raise ValueError("envelope/body mismatch")
        reader = native["Reader"](body)
        tree = native["decode"](reader, definitions, 0x808017FD)
        padding = len(body) * 8 - reader.position
        if padding not in range(8) or reader.uint(padding) != 0:
            raise ValueError("unconsumed native body or nonzero padding")
        bodies.append(body)
        trees.append(tree)
        rows.append({"phase": item["phase"], "body_bytes": len(body),
                     "body_sha256": hashlib.sha256(body).hexdigest(),
                     "payload_sha256": hashlib.sha256(payload).hexdigest(),
                     "encoded_emblem": tree[4][2], "padding_bits": padding,
                     "selected_field17_sha256": hashlib.sha256(bytes.fromhex(item["selected_field17_hex"])).hexdigest()})
    changed = differences(trees[0], trees[1])
    if changed != ["/4/2"] or [tree[4][2] for tree in trees] != [33594, 33597, 33594, 33594]:
        raise ValueError(f"unexpected native leaves: {changed}")
    if not (bodies[0] == bodies[2] == bodies[3]) or len({len(body) for body in bodies}) != 1:
        raise ValueError("full body restoration/length mismatch")
    if len({item["selected_field17_hex"] for item in outputs}) != 1:
        raise ValueError("selected field17 changed")
    bit_positions = [i for i in range(len(bodies[0]) * 8)
                     if ((bodies[0][i // 8] ^ bodies[1][i // 8]) >> (7 - i % 8)) & 1]
    receipt = {"status": "passed", "schema_elf_sha256": expected_elf,
               "schema_sha256": digest(args.schema), "decoder_sha256": digest(args.decoder),
               "go_outputs_sha256": digest(args.outputs), "rows": rows,
               "differing_native_paths_A_B": changed, "differing_body_bits_A_B": bit_positions,
               "A_A2_disabled_full_body_exact": True, "selected_field17_identical": True,
               "limits": "Offline projection of an original full World body with disclosed minimal test inputs; no live cache, UI or DB result. Shared producer/selected field17 sensitivity is separate from full selected/compact/participation packet invariants required at runtime."}
    args.receipt.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"status": "passed", "paths": changed, "bits": bit_positions,
                      "encoded_emblems": [row["encoded_emblem"] for row in rows]}))


if __name__ == "__main__":
    main()
