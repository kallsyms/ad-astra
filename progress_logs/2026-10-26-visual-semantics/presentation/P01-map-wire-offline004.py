"""Verify sole signed32 MapBubble7/13/restored7 against the original full record."""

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

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-waypoint-map-004")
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
    assert [reader.u(1), reader.u(1)] == [0, 1]
    values = native.read(reader, 0x80802A1B)
    assert reader.pos == size
    return values


def main():
    fixture = json.loads((BASE / "P01-map-offline-fixture004.json").read_text())
    state = fixture["captured_state"]
    assert state["Waypoints"][0]["MapBubble"] == 7
    assert state["Waypoints"][0]["Target"] == {"Registry": 0x1200A031, "Family": 44, "Index": 42}
    changed_state = copy.deepcopy(state)
    changed_state["Waypoints"][0]["MapBubble"] = 13
    assert changes(state, changed_state) == [{"path": ["Waypoints", 0, "MapBubble"], "A": 7, "B": 13}]
    source_path = SOURCE / "v2/internal/bap/visual_semantics_probe_fixture.go"
    assert source_path.read_text().split('case "restore":', 1)[1].split('default:', 1)[0].strip() == 'desired = baseline.State'
    codec = SOURCE / "v2/internal/bap/player_objective_state.go"
    assert "w.WriteUint(uint64(uint32(p.MapBubble)^0x80000000), 32)" in codec.read_text()
    record = fixture["actual_wire_record"]
    size, raw = record["bits"], bytes.fromhex(record["payload_hex"])
    native = WaypointReader(ElfImageClient(ELF, 0x10000))
    original = decode(native, raw, size)
    start = native.first_waypoint + 5 + 3 + 55
    bits = "".join(f"{value:08b}" for value in raw)[:size]
    old, new = f"{7 ^ 0x80000000:032b}", f"{13 ^ 0x80000000:032b}"
    assert bits[start:start + 32] == old
    altered = bits[:start] + new + bits[start + 32:]
    restored = altered[:start] + old + altered[start + 32:]

    def pack(value):
        return int(value + "0" * (-len(value) % 8), 2).to_bytes((len(value) + 7) // 8, "big")

    treatment, restoration = pack(altered), pack(restored)
    assert restoration == raw
    delta = changes(original, decode(WaypointReader(ElfImageClient(ELF, 0x10000)), treatment, size))
    assert len(delta) == 1 and delta[0]["path"][:6] == [8, "value", 0, 0, "value", 3]
    result = {"status": "passed", "source_record_frame": record["frame"], "bits": size,
              "map_start_bit": start, "map_width_bits": 32, "native_delta": delta,
              "A_sha256_left_aligned_bytes": hashlib.sha256(raw).hexdigest(),
              "B_sha256_left_aligned_bytes": hashlib.sha256(treatment).hexdigest(),
              "captured_restore_byte_identical": True,
              "fixture_source_sha256": hashlib.sha256(source_path.read_bytes()).hexdigest(),
              "codec_sha256": hashlib.sha256(codec.read_bytes()).hexdigest(),
              "limit": "Independent offline native schema/sole-leaf and source restore checks; no runtime result."}
    with (BASE / "offline-map-check004.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
