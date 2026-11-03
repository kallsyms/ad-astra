#!/usr/bin/env python3
"""Verify an explicit native-null Target and captured-A restore without RPCS3."""
import copy
import hashlib
import json
from pathlib import Path
import sys

SOURCE = Path("/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source")
sys.path.insert(0, str(SOURCE / "tools"))
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-target-001")
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")


class WaypointReader(NativeSchemaReader):
    def __init__(self, client):
        super().__init__(client)
        self.first_waypoint = None

    def read(self, reader, handle, count=None, depth=0):
        if handle == 0x8080293C and self.first_waypoint is None:
            self.first_waypoint = reader.pos
        return super().read(reader, handle, count, depth)


def changes(a, b, path=()):
    if isinstance(a, dict) and isinstance(b, dict):
        assert a.keys() == b.keys()
        return sum((changes(a[k], b[k], path + (k,)) for k in a), [])
    if isinstance(a, list) and isinstance(b, list):
        assert len(a) == len(b)
        return sum((changes(x, y, path + (i,)) for i, (x, y) in enumerate(zip(a, b))), [])
    return [] if a == b else [{"path": list(path), "A": a, "B": b}]


def decode(native, raw, size):
    reader = Bits(raw)
    prefix = [reader.u(1), reader.u(1)]
    assert prefix == [0, 1]
    values = native.read(reader, 0x80802A1B)
    assert reader.pos == size
    return values


def main():
    fixture = json.loads((BASE / "P01-target-offline-fixture001.json").read_text())
    state = fixture["captured_state"]
    expected = {"Registry": 0x1200A031, "Family": 44, "Index": 42}
    assert state["Waypoints"][0]["Target"] == expected
    target_null = {"Registry": 0x811C9DC5, "Family": -1, "Index": -1}
    B = copy.deepcopy(state)
    B["Waypoints"][0]["Target"] = target_null
    A2 = json.loads(json.dumps(state))  # Existing restore selects captured full-A bytes.
    assert A2 == state
    delta = changes(state, B)
    assert all(x["path"][:3] == ["Waypoints", 0, "Target"] for x in delta)
    assert len(delta) == 3 and set(A2["Waypoints"][0]["Target"]) == set(expected)
    # No restoration depends on omitting a key or assigning JSON null to a struct.
    assert all(A2["Waypoints"][0]["Target"][k] == v for k, v in expected.items())
    source_path = SOURCE / "v2/internal/bap/visual_semantics_probe_fixture.go"
    source = source_path.read_text()
    assert source.split('case \"restore\":', 1)[1].split('default:', 1)[0].strip() == 'desired = baseline.State'
    record = fixture["actual_wire_record"]
    size = record["bits"]
    rawA = bytes.fromhex(record["payload_hex"])
    native = WaypointReader(ElfImageClient(ELF, 0x10000))
    decodedA = decode(native, rawA, size)
    start = native.first_waypoint + 5 + 3 + 55 + 32 + 96
    raw_bits = ''.join(f"{x:08b}" for x in rawA)[:size]
    original_target = f"{0x1200A031:032b}{45:07b}{32810:016b}"
    null_target = f"{0x811C9DC5:032b}{0:07b}{32767:016b}"
    assert raw_bits[start:start+55] == original_target
    changed = raw_bits[:start] + null_target + raw_bits[start+55:]
    restored = changed[:start] + original_target + changed[start+55:]
    def pack(bits):
        return int(bits + '0' * (-len(bits) % 8), 2).to_bytes((len(bits)+7)//8, 'big')
    rawB, rawA2 = pack(changed), pack(restored)
    assert rawA2 == rawA
    decodedB = decode(WaypointReader(ElfImageClient(ELF, 0x10000)), rawB, size)
    wire_delta = changes(decodedA, decodedB)
    assert len(wire_delta) == 3
    assert all(row['path'][:6] == [8,'value',0,0,'value',5] for row in wire_delta)
    result = {"status": "passed", "source_fixture_sha256": hashlib.sha256(source_path.read_bytes()).hexdigest(),
              "original_target": expected, "native_null_target": target_null,
              "json_differences": delta, "native_differences": wire_delta,
              "record_bits": size, "target_start_bit": start, "target_width_bits": 55,
              "A_sha256_left_aligned_bytes": hashlib.sha256(rawA).hexdigest(),
              "B_sha256_left_aligned_bytes": hashlib.sha256(rawB).hexdigest(),
              "A2_byte_identical": True,
              "restore_policy": "captured full-A object; all three Target keys explicit, no omitted/JSON-null restore",
              "limit": "Offline independent wire/schema and existing restore-source check; actual fresh publication/native UI remain required."}
    output = BASE / "offline-check002.json"
    assert not output.exists()
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
