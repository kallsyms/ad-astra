"""Join selected retail F12 authority metrics to same-character World fields.

Both records are decoded from pristine native schemas. This checks a producer
value contract, not a final F12 display/combat consumer or authority causality.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys


SAMPLES = (
    ("20260604-192525", 0x200000000E8D9679, (363,), 505, 5),
    ("20260730-222358", 0x200000000EF5CF2E, (45470, 45767, 46006), 47239, 5),
)


def field(fields, offset):
    matches = [entry for entry in fields if entry["offset"] == offset]
    assert len(matches) == 1
    return matches[0]["value"] if matches[0]["present"] else None


def as_float(word):
    return struct.unpack(">f", word.to_bytes(4, "big"))[0]


def finish(reader, bit_length):
    assert reader.pos == bit_length
    padding = len(reader.data) * 8 - bit_length
    assert 0 <= padding < 8 and reader.u(padding) == 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.repo / "tools"))
    from analyze_bap7b_capture import parse_bap7b_payload
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    native = NativeSchemaReader(ElfImageClient(
        args.repo / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    samples = []
    for trace, character, world_orders, authority_order, sensor_index in SAMPLES:
        source = Path("captures/ps3/traffic") / trace / "decrypted/decrypted_bap.jsonl"
        selected = {}
        connection = -1
        for line in (args.repo / source).open():
            row = json.loads(line)
            if row.get("kind") == "bap_connection":
                connection += 1
            order = row.get("frame_order")
            if order in (*world_orders, authority_order):
                assert order not in selected
                selected[order] = (row, row.get("conn_index", connection))
        assert len(selected) == len(world_orders) + 1
        retained = {}
        world = []
        parent_keys = set()
        for order in world_orders:
            row, connection = selected[order]
            assert row["id"] == 0x7B and row["direction"] == "server_to_client"
            children = [(parent, child) for parent in parse_bap7b_payload(
                row, bytes.fromhex(row["payload_hex"])) if parent.parent_type == 0
                for child in parent.children
                if child.token == 0x30D274D2 and child.key == character]
            assert len(children) == 1
            parent, child = children[0]
            parent_keys.add(parent.parent_key)
            reader = Bits(child.payload)
            fields = native.read(reader, 0x808017FD)
            consumed = reader.pos
            assert len(child.payload) * 8 - consumed < 8
            finish(reader, consumed)
            build = field(fields, "30")
            assert build is not None
            changed = {}
            for offset in ("0", "4", "8", "c"):
                word = field(build, offset)
                if word is not None:
                    retained[offset] = word
                    changed[offset] = f"{word:08x}"
            world.append(dict(frame=order, connection=connection,
                              timestamp=row["frame_ts"], changed_build_words=changed,
                              complete_native_bits=consumed,
                              child_sha256=hashlib.sha256(child.payload).hexdigest()))
        assert len(parent_keys) == 1 and len(retained) == 4
        row, connection = selected[authority_order]
        payload = bytes.fromhex(row["payload_hex"])
        assert row["id"] == 9 and row["direction"] == "server_to_client"
        assert int.from_bytes(payload[9:13], "big") == 5
        assert int.from_bytes(payload[13:17], "big") == len(payload) - 17
        records = sensor_records(payload[17:], include_payload=True)["records"]
        matches = [record for record in records
                   if record["variant"] == 12 and record["index"] == sensor_index]
        assert len(matches) == 1
        record = matches[0]
        reader = Bits(bytes.fromhex(record["payload_hex"]))
        reset, authority_present = bool(reader.u(1)), bool(reader.u(1))
        assert authority_present
        authority = native.read(reader, 0x808022A5)
        assert field(field(authority, "3c"), "0") == character
        metric = field(field(authority, "10"), "24")
        sense = None
        if reader.u(1):
            sense = dict(unknown_flag=bool(reader.u(1)), reset=bool(reader.u(1)))
            if reader.u(1):
                sense["state"] = native.read(reader, 0x80802C30)
            sense["sequence"] = reader.u(32)
        finish(reader, record["bits"])
        assert metric == retained["8"] and metric != retained["4"]
        samples.append(dict(
            source=str(source), character=f"{character:016x}",
            world=world, retained_build_words={key: f"{value:08x}"
                                             for key, value in retained.items()},
            integer_level=retained["0"] - 0x80000000,
            fractional_level=as_float(retained["4"]),
            light=as_float(retained["c"]), effective_metric=as_float(retained["8"]),
            authority=dict(frame=authority_order, connection=connection,
                           timestamp=row["frame_ts"], reset=reset,
                           outer_payload_sha256=hashlib.sha256(payload).hexdigest(),
                           record=record, complete_native_bits=record["bits"],
                           metric_word=f"{metric:08x}", metric=as_float(metric),
                           sense=sense),
            exact_effective_match=True, differs_from_fractional_level=True))
    result = dict(
        status="two exact same-character retained retail authority/World joins",
        reader_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        samples=samples,
        limits=[
            "World and activity records have distinct BAP connections; keys and capture chronology join the same character.",
            "July30 World fields are sparse deltas; absent fields retain the preceding fully decoded values, not zeros.",
            "The F12 records are complete original records selected from their fully framed S05; no captured payload is rewritten.",
            "No final native F12 visual/combat consumer, causal effect, all-character formula or initialized-zero meaning follows.",
        ])
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], matches=len(samples))))


if __name__ == "__main__":
    main()
