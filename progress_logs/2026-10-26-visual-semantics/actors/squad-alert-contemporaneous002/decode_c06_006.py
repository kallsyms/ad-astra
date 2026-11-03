"""Completely decode the Alert005 screenshot's selected C06 neighborhood."""

import argparse
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    matches = [value for value in fields if value["offset"] == offset]
    assert len(matches) == 1 and matches[0]["present"]
    return matches[0]["value"]


def leading_flags_byte(word):
    assert 0 <= word <= 0xFFFFFFFF
    return word.to_bytes(4, "big")[0]


def mapped_alert(flags):
    return 3 if flags & 4 else 2 if flags & 8 else 1 if flags & 2 else 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--native", type=Path, required=True)
    parser.add_argument("--selected", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.repo / "tools"))
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    bundle = json.loads(args.native.read_text())
    prefix = "evidence/observation/"
    native_rows = [json.loads(line) for line in bundle[prefix + "timeline005.jsonl"]["text"].splitlines()]
    before = json.loads(bundle[prefix + "frame005-before.jsonl"]["text"])
    after = json.loads(bundle[prefix + "frame005-after.jsonl"]["text"])
    shot_start = float(bundle[prefix + "frame005-shot-start.txt"]["text"])
    shot_end = float(bundle[prefix + "frame005-shot-end.txt"]["text"])
    assert before["end_unix"] < shot_start <= shot_end < after["start_unix"]
    assert before["members"] == after["members"]
    assert before["authority_raw_hex"] == after["authority_raw_hex"]
    assert before["player"]["position"] == after["player"]["position"]
    assert before["process"] == after["process"] == [4787, 169448411]
    assert before["guardian"] == after["guardian"] == 66814679
    corrected = []
    for row in native_rows + [before, after]:
        assert row["qualified"] and row["members"] == before["members"]
        assert row["authority_raw_hex"] == before["authority_raw_hex"]
        assert row["entry"]["key"] == "4c63792c" and row["entry"]["index"] == 24
        alerts = []
        for name in ("alert_before", "alert_after"):
            value = row[name]
            flags = leading_flags_byte(value["flags"])
            assert mapped_alert(flags) == value["native_enum"]
            alerts.append(dict(unix=value["unix"], raw_read32=f'{value["flags"]:08x}',
                               selected_byte=f"{flags:02x}", native_enum=value["native_enum"]))
        corrected.append(dict(start_unix=row["start_unix"], end_unix=row["end_unix"],
                              tick=row["tick"], alerts=alerts,
                              member_alert_inputs=row["member_alert_inputs"]))
    assert corrected[-2]["alerts"][1]["selected_byte"] == "0f"
    assert corrected[-2]["alerts"][1]["native_enum"] == 3
    assert corrected[-1]["alerts"][1]["selected_byte"] == "0f"
    assert corrected[-1]["alerts"][1]["native_enum"] == 3

    catalog_path = args.repo / "v2/internal/bap/content/devils-lair_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for entry in scene["sensors"]:
            if entry["sense_schema"]:
                schema = int(entry["sense_schema"], 16)
                assert schemas.setdefault(entry["variant"], schema) == schema
    native = NativeSchemaReader(ElfImageClient(args.repo / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    selected, decoded = [], []
    # Inspect the predeclared complete45s timeline plus the separately preserved
    # final screenshot neighborhood. No report at the latter is manufactured.
    timeline_lower, timeline_upper = native_rows[0]["start_unix"], native_rows[-1]["end_unix"]
    final_lower, final_upper = shot_start - 2, shot_end + 2
    for line in args.trace.open():
        frame = json.loads(line)
        if (frame.get("kind") != "bap_frame" or frame.get("direction") != "client_to_server"
                or frame.get("id") != 8 or not
                (timeline_lower <= frame["frame_ts"] <= timeline_upper
                 or final_lower <= frame["frame_ts"] <= final_upper)):
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 21 or int.from_bytes(packet[9:13], "big") != 6:
            continue
        assert len(packet) == 21 + int.from_bytes(packet[13:17], "big")
        assert packet[17:21] == bytes(4)
        body = packet[21:]
        reader = Bits(body)
        stream_prefix, records = reader.u(10), []
        while reader.u(1):
            key = f"{reader.u(32):08x}"
            family, index = reader.u(7) - 1, reader.u(16) - 32768
            present = bool(reader.u(1))
            start = reader.pos
            fields = native.read(reader, schemas[family]) if present else None
            end = reader.pos
            sequence = reader.u(32)
            records.append(dict(key=key, family=family, index=index,
                                state_present=present, schema=f"{schemas[family]:08x}",
                                start_bit=start, end_bit=end, sequence=sequence, fields=fields))
        consumed = reader.pos
        remaining = len(body) * 8 - consumed
        assert 0 <= remaining <= 7 and reader.u(remaining) == 0
        metadata = {key: frame[key] for key in ("conn_index", "frame_order", "frame_ts", "context")}
        # Exclude the service-token/outer header bytes from the public artifact.
        selected.append(dict(metadata=metadata, packet_bytes=len(packet),
                             complete_packet_sha256=hashlib.sha256(packet).hexdigest(),
                             body_hex=body.hex()))
        target = [row for row in records if (row["key"], row["family"], row["index"]) == ("4c63792c", 1, 24)]
        for row in target:
            if row["state_present"] and row["fields"][7]["present"]:
                assert row["fields"][7]["offset"] == "19"
                assert 1 <= field(row["fields"], "19") <= 4
        decoded.append(dict(metadata=metadata, stream_prefix=stream_prefix,
                            complete_bits=consumed, zero_padding_bits=remaining,
                            record_count=len(records), target_alerts=[
                                dict(sequence=row["sequence"], wire_enum=field(row["fields"], "19"),
                                     native_enum=field(row["fields"], "19") - 1)
                                for row in target if row["state_present"] and row["fields"][7]["present"]],
                            complete_records=records))
    reports = [(row, alert) for row in decoded for alert in row["target_alerts"]]
    assert reports, "no target alert-bearing report in the predeclared timeline"
    final_reports = [(row, alert) for row, alert in reports
                     if final_lower <= row["metadata"]["frame_ts"] <= final_upper]
    args.selected.write_text(json.dumps(selected, indent=2) + "\n")
    result = dict(
        status="passed complete C06 and preserved-leading-byte qualification",
        source_native_bundle_sha256=hashlib.sha256(args.native.read_bytes()).hexdigest(),
        decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        selected_sha256=hashlib.sha256(args.selected.read_bytes()).hexdigest(),
        schema_ELF_sha256="c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
        screenshot_interval=[shot_start, shot_end],
        native_enclosing_interval=[before["start_unix"], after["end_unix"]],
        final_native_enum=3, final_flags_byte="0f", same_five_members=before["members"],
        native_timeline_samples=len(native_rows),
        native_enums={str(value): sum(row["alert_after"]["native_enum"] == value for row in native_rows)
                      for value in (2, 3)},
        flags_width_correction="Executed read32 at the exact byte address is retained. Select its leading byte in guest big-endian order; the trailing three bytes are not flag bits. Original false consistency fields remain unchanged in the raw log.",
        selected_packet_count=len(selected), target_report_count=len(reports),
        predeclared_timeline_interval=[timeline_lower, timeline_upper],
        final_screenshot_neighborhood_target_reports=len(final_reports),
        report_time_offsets_from_screenshot=[dict(frame=row["metadata"]["frame_order"],
                                                  unix=row["metadata"]["frame_ts"],
                                                  relative_to_start=row["metadata"]["frame_ts"] - shot_start,
                                                  native_enum=alert["native_enum"])
                                             for row, alert in reports],
        selected_native_brackets=[before, after],
        corrected_timeline=corrected, complete_wire_decodes=decoded,
        limits=["No complete idle/combat enum mapping or reason for the flag4 change is inferred.",
                "Same cohort does not prove the same per-member eligibility gates; signed actor+21d2 inputs are retained without an unfiltered-max claim.",
                "Packet timestamps are compared at their actual precision; before/after native reads enclose the original screenshot.",
                "NPC life and each individual rendered pixel identity require separate evidence; member count is not life."],
    )
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ("status", "selected_packet_count", "target_report_count", "native_enums", "report_time_offsets_from_screenshot")}))


if __name__ == "__main__":
    main()
