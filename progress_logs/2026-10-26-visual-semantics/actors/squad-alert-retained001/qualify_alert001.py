#!/usr/bin/env python3
"""Retain exact AlertState producer support without a new visual claim."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import frames
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

TARGET = ("4c63792c", 1, 24)
ELF_SHA256 = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
SELECTED_FRAMES = {1075, 1431, 1639, 1649}


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    assert digest(args.elf) == ELF_SHA256
    catalog_path = REPO / "v2/internal/bap/content/devils-lair_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            if sensor["sense_schema"]:
                value = int(sensor["sense_schema"], 16)
                assert schemas.setdefault(sensor["variant"], value) == value
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    complete_frames, target_reports, selected = [], [], []
    for connection, frame in frames(args.trace):
        if connection != 1 or frame["id"] != 8:
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 21 or int.from_bytes(packet[9:13], "big") != 6:
            continue
        assert frame["direction"] == "client_to_server"
        assert len(packet) == 21 + int.from_bytes(packet[13:17], "big")
        assert packet[17:21] == bytes(4)
        body = packet[21:]
        bits = Bits(body)
        prefix, records = bits.u(10), []
        while bits.u(1):
            key = f"{bits.u(32):08x}"
            family, index = bits.u(7) - 1, bits.u(16) - 32768
            present = bool(bits.u(1))
            start = bits.pos
            fields = native.read(bits, schemas[family]) if present else None
            end = bits.pos
            sequence = bits.u(32)
            records.append(dict(key=key, family=family, index=index,
                                schema=f"{schemas[family]:08x}",
                                state_present=present, start_bit=start,
                                end_bit=end, sequence=sequence, fields=fields))
            if (key, family, index) == TARGET:
                assert fields is not None
                values = {field["offset"]: field["value"]
                          for field in fields if field["present"]}
                # Native schema index7 has destination byte offset0x19.
                assert fields[7]["offset"] == "19" and fields[7]["present"]
                alert = values["19"]
                assert 0 <= alert <= 4
                target_reports.append(dict(frame=frame["frame_order"],
                                           unix=frame["frame_ts"], sequence=sequence,
                                           generation=values.get("0"),
                                           reference_matched_count=values.get("4"),
                                           encoded_alert=alert, alert=alert - 1))
        tail = len(body) * 8 - bits.pos
        assert 0 <= tail <= 7 and bits.u(tail) == 0
        metadata = dict(frame=frame["frame_order"], unix=frame["frame_ts"],
                        connection=connection, prefix=prefix,
                        body_sha256=hashlib.sha256(body).hexdigest(),
                        bits_consumed=bits.pos, zero_tail_bits=tail,
                        record_count=len(records))
        complete_frames.append(metadata)
        if frame["frame_order"] in SELECTED_FRAMES:
            selected.append(dict(**metadata, complete_records=records))
    assert len(complete_frames) == 170 and len(target_reports) == 99
    assert {row["frame"] for row in selected} == SELECTED_FRAMES
    changes, previous = [], None
    for report in target_reports:
        if report["encoded_alert"] != previous:
            changes.append(report)
            previous = report["encoded_alert"]
    assert [row["encoded_alert"] for row in changes] == [1, 3, 4]
    result = dict(id="squad-alert-retained-native001",
                  classification="source-qualified support; no visual promotion",
                  target=TARGET, elf_sha256=ELF_SHA256,
                  trace_sha256=digest(args.trace),
                  catalog_sha256=digest(catalog_path), decoder_sha256=digest(Path(__file__)),
                  complete_C06_frames=complete_frames, target_reports=target_reports,
                  alert_changes=changes, selected_complete_C06=selected,
                  limits=[
                      "No movie covers the actual alert transitions.",
                      "The last target report precedes the later attack originals by about200 wall seconds.",
                      "No current alert byte or value label is inferred at those images.",
                      "Alert state is not death, total living population or consumed spawn quota.",
                      "No outer packet/service-token bytes or private trace rows are exported."])
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(complete_frames=len(complete_frames),
                          target_reports=len(target_reports), changes=changes)))


if __name__ == "__main__":
    main()
