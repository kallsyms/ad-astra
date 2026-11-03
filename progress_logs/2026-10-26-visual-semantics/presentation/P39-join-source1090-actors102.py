#!/usr/bin/env python3
"""Join one closed natural Source104 record to explicitly unqualified raw reads."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


CANONICAL_ELF = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
SOURCE = dict(Registry=0x41D61614, Family=44, Index=104)


def pin(path):
    data = path.read_bytes()
    return dict(path=str(path), bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


def field(fields, offset):
    rows = [row for row in fields if row["offset"] == offset]
    assert len(rows) == 1 and rows[0]["present"], offset
    return rows[0]["value"]


def decode(native, bits_class, record):
    payload = bytes.fromhex(record["payload_hex"])
    bits = bits_class(payload)
    reset, authority_present = bool(bits.u(1)), bool(bits.u(1))
    family = record["variant"]
    schema = {1: 0x8080071E, 2: 0x80800868, 5: 0x808029A1, 15: 0x808008D0}[family]
    result = dict(reset=reset, authority_present=authority_present, schema=f"{schema:08x}")
    try:
        fields = native.read(bits, schema) if authority_present else None
    except ValueError as error:
        # This companion is retained losslessly, not assigned guessed widths.
        if family != 2 or str(error) != "unsupported dynamic type38 at 80804242+40":
            raise
        return dict(result, status="opaque_companion_known_decoder_limit", error=str(error),
                    framed_payload_bits=record["bits"], native_complete=False)
    result["authority"] = fields
    if family in (1, 2):
        result["sense_present"] = bool(bits.u(1))
        assert not result["sense_present"]
    assert bits.pos == record["bits"]
    padding = len(payload) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    result.update(status="native_payload_complete", native_complete=True,
                  consumed_bits=record["bits"], zero_padding_bits=padding)
    if family == 5:
        result["Source_presence"] = "not_transmitted"
        if fields is not None:
            source_field = next(row for row in fields if row["offset"] == "18")
            result["Source_presence"] = "present" if source_field["present"] else "absent"
            if source_field["present"]:
                value = source_field["value"]
                result["Source"] = dict(Registry=field(value, "0"),
                                        Family=field(value, "4") - 1,
                                        Index=field(value, "6") - 0x8000)
            result["StartTick"] = field(fields, "0") - 0x80000000
            result["Marker"] = field(fields, "4")
            arguments = field(fields, "8")
            count, vector = field(arguments, "0"), field(arguments, "4")
            assert len(vector) == count
            result["Arguments"] = [field(value, "4") for value in vector]
    return result


def join(args):
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    assert pin(args.elf)["sha256"] == CANONICAL_ELF
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    retained = json.loads(args.retained_source.read_text())["actual_retained_nonnull_source"]["record"]
    control = decode(native, Bits, dict(variant=5, bits=retained["bits"],
                                        payload_hex=retained["raw_hex"]))
    assert control["Source"] == SOURCE and control["consumed_bits"] == 99
    original = json.loads(args.native_json.read_text())
    assert original["pid"] == 63 and original["start_ticks"] == 177967264
    assert original["guardian"] == 972784925 and original["field_writes"] == 0
    attempt = original["attempts"][0]
    assert attempt["qualified"] is False
    assert attempt["error"] == "native metadata changed during final reread"

    trace = args.root / "evidence/server/traces/decrypted_bap.jsonl"
    observations, target_frames = [], []
    for line in trace.open():
        row = json.loads(line)
        if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client"
                or row.get("id") != 9):
            continue
        packet = bytes.fromhex(row.get("payload_hex", ""))
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        assert len(packet) == 17 + int.from_bytes(packet[13:17], "big")
        parsed = sensor_records(packet[17:], include_payload=True)
        chosen = [record for record in parsed["records"] if
                  (record["key"], record["variant"], record["index"]) == ("41d61614", 5, 45)]
        for record in chosen:
            decoded = decode(native, Bits, record)
            entry = dict(conn_index=row["conn_index"], frame_order=row["frame_order"],
                         frame_ts=row["frame_ts"], context=row["context"], epoch=parsed["epoch"],
                         sequence=parsed["sequence"], record=record, decoded=decoded,
                         complete_s05_framing_and_zero_tail=True,
                         s05_body_sha256=hashlib.sha256(packet[17:]).hexdigest())
            observations.append(entry)
            if decoded.get("Source") == SOURCE:
                entry.update(whole_outer_s09_hex=packet.hex(), body_hex=packet[17:].hex(),
                             envelope_sha256=hashlib.sha256(packet).hexdigest(),
                             body_bytes=len(packet) - 17, parsed_s05=parsed,
                             native_records=[dict(record=value, decoded=decode(native, Bits, value))
                                             for value in parsed["records"]])
                target_frames.append(entry)
    assert len(target_frames) == 1
    target = target_frames[0]
    assert (target["conn_index"], target["frame_order"], target["context"],
            target["epoch"], target["sequence"]) == (1, 881, 108, 0, 914)
    assert target["decoded"]["StartTick"] == 913 and target["decoded"]["Marker"] == 0
    assert target["decoded"]["Arguments"] == []
    component = original["controller"]["receiver"]
    words = [attempt["retained_words"][str(component + 0x108 + 4 * i)] for i in range(8)]
    assert words == [913, 0, 0, 0, 0, 0, 0x41D61614, 0x2C000068]
    assert original["transform104"]["words"] == attempt["emitter"]["entity_A0_B0_words"]
    attempts = [dict(index=i, qualified=value["qualified"],
                     observed_unix=value["observed_unix"], finished_unix=value["finished_unix"],
                     error=value.get("error"), phase=value.get("one_shot_event_phase", {}).get("phase"),
                     count=value.get("one_shot_event_phase", {}).get("active_one_shot_count"))
                for i, value in enumerate(original["attempts"])]
    assert not any(value["qualified"] for value in attempts)
    return dict(
        id="P39-source1090-whole-S05-native-independent-actors102",
        scope="Closed natural Source104 wire/partial-native correspondence only; no Source grade.",
        status="explicit_wire_Source104_matches_unqualified_recorded_native_words",
        trace=pin(trace), native_original=pin(args.native_json), canonical_elf_sha256=CANONICAL_ELF,
        retained_decoder_control=dict(input=pin(args.retained_source), decoded=control),
        source45_records=observations, selected_actual=target,
        native=dict(process=[original["pid"], original["start_ticks"]], guardian=original["guardian"],
                    controller=original["controller"], source104=original["source104"],
                    transform104=original["transform104"],
                    initial_clock_and_child=original["initial_clock_and_child"],
                    recorded_authority_words=words, recorded_Source_words=words[6:8],
                    sample_start_unix=attempt["observed_unix"], sample_end_unix=attempt["finished_unix"],
                    start_minus_frame_seconds=attempt["observed_unix"] - target["frame_ts"],
                    end_minus_frame_seconds=attempt["finished_unix"] - target["frame_ts"],
                    qualified=False, error=attempt["error"],
                    recorded_phase=attempt["one_shot_event_phase"],
                    recorded_entity_vectors_equal_source_vectors=True, attempts=attempts,
                    final_status=original["status"], final_error=original["error"], field_writes=0),
        decoder_inputs=[pin(args.tools / name) for name in
                        ("offline_schema_record.py", "decode_bap_schema_bits.py",
                         "resolve_bap7b_descriptors.py", "verify_bubble_roundtrip.py",
                         "analyze_story_sensors.py")],
        limits=[
            "The native attempt failed its final metadata reread; it remains unqualified.",
            "Matching recorded vectors do not qualify full emitter lifetime, actual dispatch, playback or audio.",
            "Recorded phase1/count1 is current callback eligibility, not proof of completed firing.",
            "Later attempts record phase0/count0, then child-generation retirement; no failed sample is accepted.",
            "Native read timing is relative to the server trace timestamp, not measured network or dispatch latency.",
            "Two-bit reset records do not transmit Source; absence is not an explicit canonical-null Source.",
            "Complete S05 framing is separate from native body decoding: four companions/target payloads are complete; the unrelated127-bit F2 payload remains opaque due existing dynamic-type38 refusal.",
            "The other F5 record is a different controller; its explicit null Source is not an A/B control.",
            "No Source225 grade, audio3-variant match, rendered effect, field action or new runtime.",
            "Only the selected136B outer packet/body and safe metadata are exported; no whole trace or private names."
        ])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--native-json", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--retained-source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = join(args)
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(output=str(args.output), frame=result["selected_actual"]["frame_order"],
                          record_bits=result["selected_actual"]["record"]["bits"],
                          native_qualified=result["native"]["qualified"])))


if __name__ == "__main__":
    main()
