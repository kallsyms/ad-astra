"""Completely decode actual whole-writer F15 outputs against pristine schemas."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


def real32(word):
    return struct.unpack(">f", struct.pack(">I", word))[0]


def rounded32(value):
    return struct.unpack(">f", struct.pack(">f", value))[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", required=True, type=Path)
    parser.add_argument("--directory", required=True, type=Path)
    parser.add_argument("--actual", required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.repo / "tools"))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    actual = json.loads(args.actual.read_text())
    native = NativeSchemaReader(ElfImageClient(
        args.repo / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    rows = []
    for update in actual["written_sensor_updates"]:
        stream = sensor_records(bytes.fromhex(update["body_hex"]), include_payload=True)
        for record in stream["records"]:
            assert record["variant"] == 15 and record["index"] == 0
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bits.u(1), bits.u(1)
            assert reset == 0 and present == 1
            fields = native.read(bits, 0x808008D0)
            assert bits.pos == record["bits"]
            padding = len(bytes.fromhex(record["payload_hex"])) * 8 - bits.pos
            assert 0 <= padding <= 7 and bits.u(padding) == 0
            assert fields[0]["present"]
            players = fields[0]["value"]
            assert players[0]["value"] == 1
            player = players[1]["value"][0][0]["value"]
            assert len(player) == 4 and not player[0]["present"]
            statistics = player[2]
            assert statistics["present"] and statistics["value"][0]["value"] == 23
            vector = statistics["value"][1]["value"]
            assert len(vector) == 23 and all(entry[0]["present"] for entry in vector)
            values = [real32(entry[0]["value"]) for entry in vector]
            rows.append(dict(context=update["context"], epoch=stream["epoch"],
                             sequence=stream["sequence"], key=record["key"],
                             bits=record["bits"], zero_padding_bits=padding,
                             transport_sha256=update["transport_sha256"],
                             transport_bytes=update["transport_bytes"],
                             payload_sha256=record["payload_sha256"],
                             selected_statistics={str(i): values[i] for i in (0, 18, 4, 22)},
                             complete_statistics=values, complete_native_fields=fields))
    assert len(rows) == len(actual["timeline"]) == 65
    for index, (record, sample) in enumerate(zip(rows, actual["timeline"])):
        stats = sample["stats"]
        expected = {"0": stats["kills"], "18": stats["precision"], "22": stats["deaths"],
                    "4": rounded32(stats["precision"] / stats["kills"]) if stats["kills"] else 0}
        assert record["selected_statistics"] == expected, (index, record, sample)
        assert sample["pending"] == 0
        record.update(original_input_frame=sample["frame"],
                      durable_revision=sample["revision"], durable_stats=stats)
    assert rows[-1]["selected_statistics"] == {"0": 63, "18": 6, "22": 2, "4": rounded32(6/63)}
    assert actual["partial_write_failures"] == 1
    assert actual["same_admission_duplicates_idempotent"]
    assert actual["reopen_duplicates_idempotent"]
    output = dict(status="all 65 actual whole-writer F15 records completely decoded",
                  source_actual_sha256=hashlib.sha256(args.actual.read_bytes()).hexdigest(),
                  decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  canonical_ELF_sha256="c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
                  records=rows,
                  limits=["The delta omits CharacterKey; the authenticated fixture admission binds local player row0 to the exact incident subject/DB owner.",
                          "Statistics20/10/11 are retained as complete companions, with no new semantic or visual acceptance.",
                          "Whole writer and persistent source execution only; no live emulator, earned mission completion, new UI or causal alias result."])
    destination = args.directory / "complete-native-decode002.json"
    destination.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps(dict(status=output["status"], records=len(rows),
                          final_statistics=rows[-1]["selected_statistics"],
                          output=str(destination))))


if __name__ == "__main__":
    main()
