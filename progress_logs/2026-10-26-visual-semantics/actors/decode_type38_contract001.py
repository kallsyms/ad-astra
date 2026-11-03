"""Decode actual writer output with pristine native body descriptors.

The header index mapping is the previously recovered type38 registry. Native
body layouts are read anew from the ELF, independently of Go and schema.json.
This artifact does not interpret the commands as gameplay actions.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "tools"))

from offline_actor_record import decode_actor_record
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


KEY_SCHEMAS = [0x80800547, 0x8080047D, 0x80800716, 0x8080040B, 0x80800842,
               0x80800335, 0x8080079F, 0x8080051E, 0x80800661, 0x808008D3]
VALUE_SCHEMAS = [0x808007B3, 0x80800453, 0x8080046B]


def scalars(value):
    if isinstance(value, list):
        return [scalar for child in value for scalar in scalars(child)]
    if isinstance(value, dict):
        return scalars(value["value"])
    return [value]


def float_bits(value):
    return int.from_bytes(struct.pack(">f", value), "big")


def reference(value):
    return [value["Registry"], value["Family"] + 1, value["Index"] + 32768]


def expected_key(index, value):
    if index in (0, 3, 8):
        result = reference(value["Reference"]) + [value["Unknown08"]]
        return result + ([int(value["Unknown0C"])] if index == 3 else [])
    if index == 1:
        return [value["Unknown00"]]
    if index == 2:
        return [float_bits(value["Unknown00"])]
    if index == 4:
        return []
    if index == 5:
        return [value["Unknown00"], value["Unknown01"]]
    if index == 6:
        return [value["NameHash"], int(value["Enabled"])]
    if index == 7:
        return [value["Name"]] + [float_bits(x) for x in value["Values"]]
    if index == 9:
        return [value[name] for name in ("Unknown00", "Unknown04", "Unknown08")] + reference(value["Reference"]) + [value["Unknown14"] + 1, value["Unknown15"] + 128]
    raise ValueError("unqualified key selector")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("records", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    client = ElfImageClient(elf, 0x10000)
    native = NativeSchemaReader(client)
    records = [json.loads(line) for line in args.records.read_text().splitlines()]
    decoded = []
    for row in records:
        reader = Bits(bytes.fromhex(row["command_hex"]))
        key, value = reader.u(4) - 1, reader.u(2) - 1
        assert key == row["key_index"] and value == row["value_index"]
        assert KEY_SCHEMAS[key] == row["key_schema"] and VALUE_SCHEMAS[value] == row["value_schema"]
        key_body = native.read(reader, KEY_SCHEMAS[key])
        value_body = native.read(reader, VALUE_SCHEMAS[value])
        assert scalars(key_body) == expected_key(key, row["input"]["Key"])
        expected_value = [row["input"]["Value"]["Code"]] if value == 2 else []
        assert scalars(value_body) == expected_value
        assert reader.pos == row["command_bits"]
        assert reader.u(len(reader.data) * 8 - reader.pos) == 0
        actor = decode_actor_record({"payload_hex": row["actor_record_hex"], "bits": row["actor_record_bits"]})
        authority = actor["authority"]
        commands = authority["commands"]
        assert not actor["authority_reset"] and not actor["sensed_present"]
        assert authority["generation"] == 3 and authority["enabled"]
        assert authority["unknown_04"] == 0 and authority["unknown_05"] == 0
        assert not any(field in authority for field in ("transform", "route", "passengers"))
        assert commands["revision"] == 9 and commands["starting_cursor"] == 2
        assert len(commands["entries"]) == 1
        entry = commands["entries"][0]
        assert entry["key_schema"] == f"{KEY_SCHEMAS[key]:08x}"
        assert entry["value_schema"] == f"{VALUE_SCHEMAS[value]:08x}"
        assert entry["value_code"] == (expected_value[0] if expected_value else None)
        padding = Bits(bytes.fromhex(row["actor_record_hex"]))
        padding.pos = row["actor_record_bits"]
        assert padding.u(len(padding.data) * 8 - padding.pos) == 0
        decoded.append({"key_index": key, "value_index": value,
                        "key_schema": f"{KEY_SCHEMAS[key]:08x}", "value_schema": f"{VALUE_SCHEMAS[value]:08x}",
                        "command_bits": row["command_bits"], "native_key_body": key_body,
                        "native_value_body": value_body, "whole_actor": actor})
    assert len(records) == 32
    assert {(x["key_index"], x["value_index"]) for x in records} == {(k, v) for k in range(10) for v in range(3)}
    layouts = {}
    for handle in KEY_SCHEMAS + VALUE_SCHEMAS + [0x808004B1, 0x8080433C]:
        _, root = client.schema_root_for_handle(handle)
        fields, array = native.layout(handle)
        layouts[f"{handle:08x}"] = {"root": f"{root:08x}", "fields": [vars(f) for f in fields],
                                   "array": None if array is None else {k: v for k, v in vars(array).items() if k != "scalar_field"}}
    result = {"status": "all_actual_records_match_native_body_descriptors", "records": len(records),
              "key_value_pairs": 30, "quantized_boundary_codes": [0, 2047], "layouts": layouts,
              "header_mapping_source": "Retained native type38 registry in progress_logs/2026-09-26-guardian-city-generation.md; native 00e45744 reads key then value, dispatching 00289f30 and 00289ec4 in that order.",
              "scope": "Structural tagged key/value formats and literal forwarding only; no action, AI, animation or visual behavior.",
              "decoded": decoded}
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
