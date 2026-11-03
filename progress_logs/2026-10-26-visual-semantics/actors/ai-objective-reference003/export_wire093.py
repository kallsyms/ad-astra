#!/usr/bin/env python3
"""Export and fully decode the closed trial's four actual F1 authorities."""
import argparse
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import sensor_records
from decode_assignment005 import RecordDecoder, present
from verify_bubble_roundtrip import Bits


def decode_original(decoder, record):
    payload = bytes.fromhex(record["payload_hex"])
    bits = Bits(payload)
    restart = bool(bits.u(1))
    authority = decoder.native.read(bits, 0x8080071E) if bits.u(1) else None
    sensed = decoder.native.read(bits, 0x80800357) if bits.u(1) else None
    assert bits.pos == record["bits"]
    padding = len(payload) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    updates = {}
    for field in authority or []:
        if not field["present"]:
            continue
        offset, value = field["offset"], field["value"]
        if offset == "0":
            updates["AIObjective"] = dict(Registry=present(value, "0"),
                                           Family=present(value, "4") - 1,
                                           Index=present(value, "6") - 0x8000)
        elif offset == "2c":
            count = present(value, "0")
            values = present(value, "4")
            assert len(values) == count
            updates["DesiredMemberCounts"] = [present(row, "2") - 0x8000 for row in values]
        elif offset in ("44", "48", "68", "6c"):
            name, bias = {"44": ("Generation", 0), "48": ("SpawnSeed", 0),
                          "68": ("selector", 1), "6c": ("attachment", 1)}[offset]
            updates[name] = value - bias
    return dict(restart=restart, authority=authority, sensed=sensed,
                consumed_bits=record["bits"], zero_padding_bits=padding, updates=updates)


def export(root, elf):
    block = json.loads((root / "evidence/reference-actual083/result.json").read_text())
    trace = root / "evidence/server/traces/decrypted_bap.jsonl"
    decoder = RecordDecoder(elf)
    selected = []
    state = {}
    for line in trace.open():
        row = json.loads(line)
        if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client"
                or row.get("conn_index") != 1 or row.get("id") != 9):
            continue
        packet = bytes.fromhex(row.get("payload_hex", ""))
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        assert len(packet) == 17 + int.from_bytes(packet[13:17], "big")
        body = sensor_records(packet[17:], include_payload=True)
        records = [record for record in body["records"] if
                   (record["key"], record["variant"], record["index"]) == ("4c63792c", 1, 24)]
        for record in records:
            decoded = decode_original(decoder, record)
            if decoded["restart"]:
                state = {}
            state.update(decoded["updates"])
            selected.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                                 conn_index=1, context=row["context"], epoch=body["epoch"],
                                 sequence=body["sequence"], record=record, decoded=decoded,
                                 accumulated_selected_fields=dict(state),
                                 whole_outer_s09_hex=packet.hex(),
                                 s05_body_sha256=hashlib.sha256(packet[17:]).hexdigest(),
                                 outer_sha256=hashlib.sha256(packet).hexdigest()))
    assert [row["frame_order"] for row in selected] == [1090, 1272, 1645, 1679]
    held = dict(DesiredMemberCounts=[5, 0], Generation=1, SpawnSeed=2069748928,
                selector=6, attachment=4)
    for row, index in zip(selected[1:], [22, 20, 22]):
        expected = dict(held, AIObjective=dict(Registry=0x4C63792C, Family=3, Index=index))
        assert row["accumulated_selected_fields"] == expected
    for write, row in zip(block["writes"], selected[2:]):
        assert write["frame"]["frame_order"] == row["frame_order"]
        assert write["frame"]["body_sha256"] == row["s05_body_sha256"]
        assert decoder.decode(row["record"]) == write["decoded"]
    return dict(status="complete_actual_native_decode", native_authority_schema="8080071e",
                native_sense_schema="80800357", trace=dict(path=str(trace), bytes=trace.stat().st_size,
                sha256=hashlib.sha256(trace.read_bytes()).hexdigest()), selected=selected,
                limits=["Initial authored reference is in frame1090; sparse setup1272 omits that field.",
                        "Selected-field accumulation records presence, not a re-encoded whole authority.",
                        "All four complete F1 records and padding are decoded from actual whole S05 bodies.",
                        "No whole trace, player name, profile or credential is exported."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--native-elf", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = export(args.root, args.native_elf)
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(output=str(args.output), frames=[r["frame_order"] for r in result["selected"]],
                          bits=[r["record"]["bits"] for r in result["selected"]])))


if __name__ == "__main__":
    main()
