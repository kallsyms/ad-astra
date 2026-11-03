#!/usr/bin/env python3
"""One-off Kind9/3/9 native-record check against the frozen Target fixture."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


def differences(a, b, path=()):
    if isinstance(a, dict) and isinstance(b, dict):
        assert a.keys() == b.keys()
        return sum((differences(a[k], b[k], path + (k,)) for k in a), [])
    if isinstance(a, list) and isinstance(b, list):
        assert len(a) == len(b)
        return sum((differences(x, y, path + (i,)) for i, (x, y) in enumerate(zip(a, b))), [])
    return [] if a == b else [{"path": list(path), "A": a, "B": b}]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fixture", required=True, type=Path)
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.source / "tools"))
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits

    class WaypointReader(NativeSchemaReader):
        def __init__(self, client):
            super().__init__(client)
            self.first_waypoint = None

        def read(self, reader, handle, count=None, depth=0):
            if handle == 0x8080293C and self.first_waypoint is None:
                self.first_waypoint = reader.pos
            return super().read(reader, handle, count, depth)

    fixture = json.loads(args.fixture.read_text())
    state = fixture["captured_state"]
    assert state["Waypoints"][0]["Kind"] == 9
    assert state["Waypoints"][0]["Target"] == {"Registry": 0x1200A031, "Family": 44, "Index": 42}
    treatment = copy.deepcopy(state)
    treatment["Waypoints"][0]["Kind"] = 3
    json_delta = differences(state, treatment)
    assert json_delta == [{"path": ["Waypoints", 0, "Kind"], "A": 9, "B": 3}]
    record = fixture["actual_wire_record"]
    raw_a = bytes.fromhex(record["payload_hex"])
    size = record["bits"]

    def decode(raw):
        native = WaypointReader(ElfImageClient(args.elf, 0x10000))
        reader = Bits(raw)
        assert [reader.u(1), reader.u(1)] == [0, 1]
        tree = native.read(reader, 0x80802A1B)
        assert reader.pos == size
        return tree, native.first_waypoint

    tree_a, start = decode(raw_a)
    bits = "".join(f"{v:08b}" for v in raw_a)[:size]
    assert bits[start:start + 5] == "01010"
    changed = bits[:start] + "00100" + bits[start + 5:]
    restored = changed[:start] + "01010" + changed[start + 5:]

    def pack(value):
        return int(value + "0" * (-len(value) % 8), 2).to_bytes((len(value) + 7) // 8, "big")

    raw_b, raw_a2 = pack(changed), pack(restored)
    tree_b, start_b = decode(raw_b)
    tree_a2, start_a2 = decode(raw_a2)
    assert start == start_b == start_a2 and raw_a == raw_a2 and tree_a == tree_a2
    native_delta = differences(tree_a, tree_b)
    assert native_delta == [{"path": [8, "value", 0, 0, "value", 0, "value"], "A": 10, "B": 4}]
    codec = args.source / "v2/internal/bap/player_objective_state.go"
    codec_text = codec.read_text()
    assert "p.Kind < -1 || p.Kind > 30" in codec_text
    assert "w.WriteUint(uint64(p.Kind+1), 5)" in codec_text
    probe = args.source / "v2/internal/bap/visual_semantics_probe_fixture.go"
    probe_text = probe.read_text()
    assert "desired = baseline.State" in probe_text.split('case "restore":', 1)[1].split("default:", 1)[0]
    result = {"status": "passed", "fixture_sha256": hashlib.sha256(args.fixture.read_bytes()).hexdigest(),
              "elf_sha256": hashlib.sha256(args.elf.read_bytes()).hexdigest(),
              "codec_sha256": hashlib.sha256(codec.read_bytes()).hexdigest(),
              "probe_sha256": hashlib.sha256(probe.read_bytes()).hexdigest(),
              "json_delta": json_delta, "native_delta": native_delta,
              "bits": size, "kind_start_bit": start, "raw_values": [10, 4, 10],
              "A2_byte_identical": True,
              "limit": "Independent offline native schema and frozen writer-source check only; fresh publication/UI required."}
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
