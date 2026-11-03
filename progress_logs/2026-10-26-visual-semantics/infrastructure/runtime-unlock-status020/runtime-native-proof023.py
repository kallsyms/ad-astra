"""Reproduce the complete actual-record A/B/A2 compatibility comparison."""

import copy
import hashlib
import json
from pathlib import Path
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
from decode020 import field, value


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    phases = []
    pins = []
    all_records = []
    normalized = {"summary": [], "profile": []}
    complete_resources = {"selected": [], "world": []}
    timestamps = {}
    for phase in ("A", "B", "A2"):
        path = HERE / f"native-{phase}021.json"
        data = json.loads(path.read_text())
        assert data["phase"] == phase and data["status"] == "PASS"
        pins.append({"path": path.name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
        parsed = {}
        for record in data["records"]:
            label = record["label"]
            assert label not in parsed
            raw = bytes.fromhex(record["body_hex"])
            assert hashlib.sha256(raw).hexdigest() == record["sha256"]
            generated = label in normalized
            body = raw[4:] if generated else raw
            if generated:
                assert raw[:4] == bytes.fromhex("00c800cd" if label == "summary" else "00c801f7")
            bits = Bits(body)
            fields = native.read(bits, int(record["schema"], 16))
            assert bits.pos == record["native_bits"]
            padding = len(body) * 8 - bits.pos
            assert padding == record["zero_padding_bits"] and bits.u(padding) == 0
            parsed[label] = fields
            all_records.append({"phase": phase, **{key: record[key] for key in (
                "label", "schema", "frame_order", "context", "frame_ts", "conn_index",
                "sha256", "native_bits", "zero_padding_bits")}})
            if generated:
                offset = "8" if label == "summary" else "18"
                state = value(fields, offset)
                timestamp = value(state, "8")
                # All actual clocks are between original availability.From2014
                # and the private B.From2100. Neither clock is rewritten live.
                assert 1418115600 < timestamp < 4102444800
                timestamps[f"{phase}:{label}"] = timestamp
                flags = value(value(state, "3c"), "4")
                status = {}
                for row in flags:
                    entry = value(row, "4")
                    key = value(entry, "0") - 0x8000
                    assert key not in status
                    status[key] = value(entry, "2") - 1
                assert status == {0xE9: 1 if phase == "B" else 2, 0xEB: 2, 3407: 2}
                controlled = copy.deepcopy(fields)
                state = value(controlled, offset)
                field(state, "8")["value"] = 0
                for row in value(value(state, "3c"), "4"):
                    entry = value(row, "4")
                    if value(entry, "0") - 0x8000 == 0xE9:
                        field(entry, "2")["value"] = 3
                normalized[label].append(controlled)
            else:
                envelope = record["resource_envelope"]
                assert envelope["parent_key"] == "400000000abad13f"
                assert envelope["child_key"] == "2000000011f35ec8"
                assert envelope["parent_type"] == (4 if label == "selected" else 0)
                assert envelope["token"] == ("eb4b8439" if label == "selected" else "30d274d2")
                complete_resources[label].append(raw)
        assert set(parsed) == {"summary", "profile", "selected", "world"}
        selected = parsed["selected"]
        assert not field(selected, "6a10")["present"]
        history = value(selected, "5000")
        assert len(history) == 2048 and value(history[296], "1") == 3
        assert all(value(history[index], "1") == 1
                   for index in (106, 107, 477, 478, 479, 480, 481, 482))
        progression = value(value(selected, "33a0"), "4")
        level_rows = [value(row, "10") for row in progression
                      if value(value(row, "10"), "c") - 0x8000 == 117]
        assert len(level_rows) == 1
        level_values = [value(level_rows[0], offset) - 0x80000000
                        for offset in ("0", "4", "8")]
        assert level_values == [346000, 0, 0]
        metadata = value(selected, "6da4")
        assert value(metadata, "0") - 0x80000000 == 40
        assert value(metadata, "4") - 0x80000000 == 300
        metrics = value(parsed["world"], "30")
        assert value(metrics, "0") - 0x80000000 == 40
        floats = [struct.unpack(">f", value(metrics, offset).to_bytes(4, "big"))[0]
                  for offset in ("4", "8", "c")]
        assert floats == [40.0, 50.0, 300.0]
        phases.append({"phase": phase, "native_e9_status": 1 if phase == "B" else 2,
                       "source0_owner_absent": True, "discovery296_native": 2,
                       "completion_and_checkpoint_native": 0,
                       "progression117_values": level_values,
                       "level_fractional_LevelMetric_Light": [40, *floats]})
    for rows in normalized.values():
        assert rows[0] == rows[1] == rows[2]
    for rows in complete_resources.values():
        assert rows[0] == rows[1] == rows[2]
    result = {"id": "actual-Status259-native-proof023", "status": "PASS",
              "canonical_ELF_sha256": elf_sha, "complete_records": all_records,
              "phases": phases, "actual_server_times": timestamps,
              "generated_companions": "All decoded fields equal after normalizing only native state+8 ServerTime and the unique e9 Status; no other mask.",
              "selected_world_companions": "Both entire actual native resource bodies byte-identical across A/B/A2, including history/equipment/progressions/metadata/nativeValues.",
              "source0_limit": "The complete emitted selected field15/native+6a10 is absent; its nested+84 flag vector cannot override e9 in this initial projection. No direct client effective-map memory read is claimed.",
              "limits": "One cold legitimate Crota Director availability predicate for native statuses2/1/2. No other IDs/statuses, hot update, activity launch, matchmaking or gameplay completion is inferred.",
              "pins": pins}
    path = HERE / "runtime-native-proof023.json"
    with path.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "PASS", "complete_records": len(all_records),
                      "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}))


if __name__ == "__main__":
    main()
