"""Replay only six retained complete S05 packets and their selected request."""
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path.cwd()
HERE = ROOT / "progress_logs/2026-10-26-visual-semantics/infrastructure/report-bound-entity001"
sys.path.insert(0, str(ROOT / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def requested_empty_handle(fields):
    found = []
    def visit(value):
        if isinstance(value, dict):
            if value.get("selector_present") and value.get("handle") == "8080063a":
                assert value["fields"] == []
                found.append(value)
            for child in value.values():
                visit(child)
        elif isinstance(value, list):
            for child in value:
                visit(child)
    visit(fields)
    assert len(found) == 1


def main():
    old_path = ROOT / "progress_logs/2026-10-26-visual-semantics/actors/saber-attachment-historical-native-join.json"
    old = json.loads(old_path.read_text())
    native = NativeSchemaReader(ElfImageClient(ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    result = []
    for item in old["s05"]:
        frame = item["original_frame"]
        packet = bytes.fromhex(frame["payload_hex"])
        assert frame["conn_index"] == 1 and int.from_bytes(packet[9:13], "big") == 5
        assert int.from_bytes(packet[13:17], "big") == len(packet) - 17
        parsed = sensor_records(packet[17:], include_payload=True)
        records = [r for r in parsed["records"] if (r["key"], r["variant"], r["index"]) == ("31978f1d", 4, 110)]
        assert len(records) == 1 and parsed["sequence"] == item["sensor_sequence"]
        record = records[0]
        for key, value in item["record"].items():
            assert record[key] == value, (frame["frame_order"], key)
        raw = bytes.fromhex(record["payload_hex"])
        bits = Bits(raw)
        reset, present = bool(bits.u(1)), bool(bits.u(1))
        assert reset == item["reset"] and present
        fields = native.read(bits, 0x808007d9)
        assert fields == item["native_authority_fields"]
        requested_empty_handle(fields)
        sensed = bool(bits.u(1))
        if sensed:
            native.read(bits, 0x80800387)
        assert bits.pos == record["bits"] == item["consumed_bits"]
        padding = len(raw) * 8 - bits.pos
        assert padding == 2 and bits.u(padding) == 0
        scalars = {f["offset"]: f["value"] for f in fields if f["present"]}
        result.append({"frame": frame["frame_order"], "connection": 1,
                       "complete_packet_sha256": hashlib.sha256(packet).hexdigest(),
                       "sensor_sequence": parsed["sequence"], "total_packet_records": len(parsed["records"]),
                       "selected_sensor": "31978f1d:4:110", "reset": reset,
                       "generation": scalars["0"] - 0x80000000, "enabled": bool(scalars["4"]),
                       "request": "8080063a", "empty_request_fields": [],
                       "record_bits": bits.pos - padding, "padding_bits": padding,
                       "legacy_record_sha256": record["sha256"],
                       "payload_sha256": record["payload_sha256"],
                       "complete_packet_framing_and_tail": True})
    assert len(result) == 6
    output = {"packets": result, "native_request_schema": "8080063a", "new_runtime": False,
              "old_proofs_unchanged": True, "note": "Legacy record digest preserved; payload_sha256 names actual padded MSB bytes."}
    (HERE / "native-request-decode001.json").write_text(json.dumps(output, indent=2) + "\n")
    print("PASS six complete S05 envelopes/tails and selected empty native request records")


if __name__ == "__main__":
    main()
