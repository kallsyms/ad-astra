#!/usr/bin/env python3
"""Decode complete Source1 ID fixture replies from native descriptors."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


base = Path(__file__).resolve().parent
original = base / "oracle001.json"
phases = json.loads(original.read_text())
elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
trees = {"summary": [], "profile": []}
result = []
for phase in phases:
    record = {"phase": phase["phase"], "responses": [], "selected_records": []}
    for name, token, schema in (("summary", 0xcd, 0x80801827),
                                 ("profile", 0x1f7, 0x80801825)):
        raw = bytes.fromhex(phase[name + "_hex"])
        assert raw[:4] == b"\x00\xc8" + token.to_bytes(2, "big")
        reader = Reader(raw[4:])
        tree = native.read(reader, schema)
        consumed = reader.nbit
        padding = reader.remaining()
        # These generated replies have the retail extra zero fill bit.
        assert 1 <= padding <= 8 and reader.u(padding) == 0
        fields, _ = native.layout(schema)
        index = next(i for i, field in enumerate(fields)
                     if field.nested_handle == 0x80801941)
        state = tree[index]["value"]
        wrapper = state[4]["value"]
        assert wrapper[0]["value"] == 2
        entries = [entry[0]["value"] for entry in wrapper[1]["value"]]
        pairs = [[entry[0]["value"] - 0x8000,
                  entry[1]["value"] - 0x80000000] for entry in entries]
        assert pairs == [[37, 2], [phase["id"], 0]]
        assert state[1]["value"] == 1793567000
        trees[name].append(tree)
        record["responses"].append({"kind": name, "token": f"{token:04x}",
            "schema": f"{schema:08x}", "bytes": len(raw),
            "sha256": hashlib.sha256(raw).hexdigest(), "consumed_body_bits": consumed,
            "zero_fill_bits": padding, "source1_pairs": pairs})
    for publication in ("selected_hex", "account_hex"):
        for parent in parse_bap7b_payload({}, bytes.fromhex(phase[publication])):
            for child in parent.children:
                schema = {0xb5df2907: 0x808018c7, 0xeb4b8439: 0x80801714,
                          0x0eb6ac38: 0x80801732}[child.token]
                reader = Reader(child.payload)
                tree = native.read(reader, schema)
                used = reader.nbit
                padding = reader.remaining()
                assert 0 <= padding < 8 and reader.u(padding) == 0
                record["selected_records"].append({"publication": publication, "token": f"{child.token:08x}",
                    "key": f"{child.key:016x}", "bytes": len(child.payload),
                    "sha256": hashlib.sha256(child.payload).hexdigest(),
                    "consumed_bits": used, "zero_padding_bits": padding})
                if schema == 0x80801714:
                    assert tree[0]["value"] == 0x2000000021f35ec8
                    assert tree[12]["value"][25][0]["value"] - 0x80000000 == 200
                    assert tree[12]["value"][65][0]["value"] - 0x80000000 == 0
                    assert tree[11]["value"][1530][0]["value"] == 1
                    assert not tree[15]["present"]
    result.append(record)


def differences(left, right, path=()):
    assert type(left) is type(right)
    if isinstance(left, dict):
        return [p for key in left for p in differences(left[key], right[key], path + (key,))]
    if isinstance(left, list):
        assert len(left) == len(right)
        return [p for i, (a, b) in enumerate(zip(left, right))
                for p in differences(a, b, path + (i,))]
    return [path] if left != right else []


changed = {}
for name, state_index in (("summary", 1), ("profile", 4)):
    assert trees[name][0] == trees[name][2]
    delta = differences(trees[name][0], trees[name][1])
    expected = (state_index, "value", 4, "value", 1, "value", 1, 0, "value", 0, "value")
    assert delta == [expected], delta
    changed[name] = delta
assert len({phase["selected_hex"] for phase in phases}) == 1
assert len({phase["account_hex"] for phase in phases}) == 1
output = {"status": "complete_generated_ID_replies_and_all_selected_account_companions_decoded",
    "producer_sha256": hashlib.sha256(original.read_bytes()).hexdigest(),
    "phases": result, "sole_native_leaf_difference": changed,
    "A_equals_A2": True, "all_selected_companions_byte_identical": True, "all_account_companions_byte_identical": True,
    "limits": ["Offline normal writer/guard execution; native UI still pending.",
               "Source1 ID433/737 changes at heldValue0; no normal37/2 or Source7 namespace meaning.",
               "Source0 override data is absent on wire; no direct native cache or zero-count read is claimed."]}
path = base / "native-oracle002.json"
path.write_text(json.dumps(output, indent=2) + "\n")
print(json.dumps({"sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                  "generated_replies": 6,
                  "selected_records": sum(len(p["selected_records"]) for p in result)}))
