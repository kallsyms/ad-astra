#!/usr/bin/env python3
"""Independently decode the fresh constructor's complete native child bodies."""

import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))

from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def value(fields, offset):
    field = next(row for row in fields if row["offset"] == offset)
    assert field["present"]
    return field["value"]


def scalar_values(fields):
    """Flatten the descriptor's nested fixed arrays without a Go-layout parser."""
    result = []
    for field in fields:
        if isinstance(field, list):
            result.extend(scalar_values(field))
        elif field["present"]:
            child = field["value"]
            result.extend(scalar_values(child) if isinstance(child, list) else [child])
    return result


def main():
    source = OWN / "constructor-output001.json"
    document = json.loads(source.read_text())
    native = NativeSchemaReader(
        ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    )
    schemas = {"eb4b8439": 0x80801714, "0eb6ac38": 0x80801732, "b5df2907": 0x808018C7}
    target = document["striker"]["runtime_key_hex"]
    bodies, references, target_states = [], [], []
    for child in document["children"]:
        raw = bytes.fromhex(child["body_hex"])
        reader = Reader(raw)
        fields = native.read(reader, schemas[child["token"]])
        consumed = reader.nbit
        padding = len(raw) * 8 - consumed
        assert 0 <= padding <= 7 and reader.read_uint(padding) == 0
        assert child["parent_type"] == 4 and child["sequence"] == 927
        bodies.append({
            "token": child["token"], "key": child["key"],
            "schema": f"{schemas[child['token']]:08x}", "bytes": len(raw),
            "sha256": hashlib.sha256(raw).hexdigest(),
            "consumed_bits": consumed, "zero_padding_bits": padding,
        })
        if child["token"] == "eb4b8439" and fields[3]["present"]:
            for index, entry in enumerate(fields[3]["value"][1]["value"]):
                reference = entry[0]["value"]
                if reference[1]["value"] == int(target, 16):
                    references.append({
                        "slot": index, "kind": reference[0]["value"],
                        "count": reference[2]["value"] - 0x80000000,
                    })
        if child["token"] == "0eb6ac38" and child["key"] == target:
            talents = value(fields, "28")
            xp = value(talents, "0")
            target_states.append({
                "kind": value(fields, "24"),
                "grid": value(talents, "20") - 0x8000,
                "progression": value(xp, "c") - 0x8000,
                "xp": [value(xp, offset) - 0x80000000 for offset in ["0", "4", "8"]],
                "nodes": scalar_values(value(talents, "22")),
                "abilities": [
                    [number - 0x80 for number in scalar_values(row)]
                    for row in value(talents, "10")
                ],
            })
    assert len(bodies) == 15
    assert references == [{"slot": 40, "kind": 33478, "count": 1}]
    assert len(target_states) == 1
    state = target_states[0]
    stored = document["stored_talents"]
    assert state["kind"] == 33478
    for key in ["grid", "progression", "xp", "nodes", "abilities"]:
        assert state[key] == stored[key], key
    assert state["grid"] == 132 and state["progression"] == 109
    assert state["xp"] == [0, 0, 0]
    assert [i for i, acquired in enumerate(state["nodes"]) if acquired] == [9, 12, 24]
    assert state["nodes"][0] == 0
    assert state["abilities"][2] == [9, 0, 0]
    assert state["abilities"][4] == [12, 0, 0]
    assert state["abilities"][3] == [-1, -1, -1]
    output = {
        "id": "initially-unlocked-fresh-native-decode001",
        "source": source.name,
        "source_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
        "qualified_pristine_elf_sha256_from_prior_pin":
            "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
        "complete_bodies": bodies,
        "actual_target_key": target,
        "target_reference": references,
        "target_talents": state,
        "scope": "Actual fresh-character initialization, persistence and writer contract only.",
        "limits": [
            "InitiallyUnlocked is derived definition policy; it is not a wire Boolean.",
            "No purchase, imported state, prepared XP, native action, node UI or final-display claim.",
            "The prior Lift purchase is a distinct acquired-state endpoint and is not reused here.",
        ],
    }
    (OWN / "native-decode001.json").write_text(json.dumps(output, indent=2) + "\n")
    print("PASS: 15 complete native bodies; fresh Striker grid132/curve109/XP0; nodes9/12/24 only")


if __name__ == "__main__":
    main()
