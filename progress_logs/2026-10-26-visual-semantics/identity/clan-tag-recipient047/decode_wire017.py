"""Independently decode the selected live ClanTag packets with pristine schemas."""

import argparse
import hashlib
import json
from pathlib import Path
import sys


def differences(left, right, path="$"):
    if isinstance(left, dict) and isinstance(right, dict):
        assert left.keys() == right.keys()
        return [difference for key in left for difference in differences(left[key], right[key], f"{path}.{key}")]
    if isinstance(left, list) and isinstance(right, list):
        assert len(left) == len(right)
        return [difference for index, (a, b) in enumerate(zip(left, right))
                for difference in differences(a, b, f"{path}[{index}]")]
    return [] if left == right else [dict(path=path, before=left, after=right)]


def field(fields, offset):
    entry = next(value for value in fields if value["offset"] == offset)
    assert entry["present"]
    return entry["value"]


def utf16_array(fields):
    values = [field(value, "2") ^ 0x8000 for value in fields]
    assert 0 in values
    end = values.index(0)
    assert not any(values[end:])
    return "".join(chr(value) for value in values[:end])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, required=True)
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.repo / "tools"))
    from analyze_bap7b_capture import parse_bap7b_payload
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    native = NativeSchemaReader(ElfImageClient(args.repo / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))

    def read_complete(payload, schema, authority=False, bit_count=None):
        reader = Bits(payload)
        reset = reader.u(1) if authority else None
        if authority:
            assert reader.u(1), "authority absent"
        result = native.read(reader, schema)
        consumed = reader.pos
        if bit_count is not None:
            assert consumed == bit_count
        remaining = len(payload) * 8 - consumed
        assert 0 <= remaining < 8 and reader.u(remaining) == 0
        return dict(fields=result, bits=consumed, padding_bits=remaining, reset=reset)

    rows = json.loads(args.input.read_text())
    assert len(rows) == 18
    links = {}
    companions = {}
    companion_prototypes = {}
    lifetime = {}
    decoded = []
    for row in rows:
        metadata = row["frame_metadata"]
        if row["kind"] == "account_links":
            packet = bytes.fromhex(row["packet_hex"])
            parents = parse_bap7b_payload(metadata, packet)
            parent = next(parent for parent in parents if parent.parent_type == row["parent_type"]
                          and parent.parent_key == 0x4000000007BAD13F)
            assert parent.flags & 1 and len(parent.children) == 2
            assert parent.children[0].payload.hex() == row["link_hex"]
            assert parent.children[1].payload.hex() == row["companion_hex"]
            link = read_complete(parent.children[0].payload, int(row["schema"], 16))
            assert link["bits"] == 644
            assert field(link["fields"], "0") == 0x4000000007BAD13F
            assert field(link["fields"], "8") == 0x200000000EF35EC8
            name = utf16_array(field(link["fields"], "10"))
            tag = utf16_array(field(link["fields"], "46"))
            assert name == "VISUAL AUDIT"
            assert tag == ("TZ9" if row["leg"] == "B" else "QZ7")
            companion = read_complete(parent.children[1].payload, int(row["companion_schema"], 16))
            companion_digest = hashlib.sha256(parent.children[1].payload).hexdigest()
            companion_prototypes.setdefault(companion_digest, companion)
            links[row["leg"], row["parent_type"]] = link
            companions[row["leg"], row["parent_type"]] = companion
            decoded.append(dict(leg=row["leg"], kind=row["kind"], parent_type=row["parent_type"],
                                metadata=metadata, name=name, tag=tag, link=link,
                                companion_sha256=companion_digest, companion_bits=companion["bits"]))
        else:
            packet = bytes.fromhex(row["packet_hex"])
            assert len(packet) == 17 + int.from_bytes(packet[13:17], "big")
            assert int.from_bytes(packet[9:13], "big") == 5
            stream = sensor_records(packet[17:], True)
            # The frozen runtime helper predates the additive aligned-payload
            # hash. All framing, payload bytes and prior digests must agree.
            comparable = {key: value for key, value in stream.items() if key != "records"}
            comparable["records"] = [{key: value for key, value in record.items() if key != "payload_sha256"}
                                     for record in stream["records"]]
            assert comparable == row["stream"]
            assert [(value["key"], value["variant"], value["index"]) for value in stream["records"]] == [
                ("4786c0e0", 16, 3), ("4786c0e0", 15, 0)]
            records = []
            for record in stream["records"]:
                schema = 0x808008A3 if record["variant"] == 16 else 0x808008D0
                value = read_complete(bytes.fromhex(record["payload_hex"]), schema, True, record["bits"])
                records.append(dict(family=record["variant"], schema=f"{schema:08x}", **value))
            phase = field(records[0]["fields"], "0") - 1
            assert phase == (9 if row["step"] == "eligible9" else 3)
            lifetime[row["leg"], row["step"]] = records[0]
            decoded.append(dict(leg=row["leg"], kind=row["kind"], step=row["step"],
                                metadata=metadata, phase=phase, sequence=stream["sequence"],
                                epoch=stream["epoch"], records=records))

    link_changes = {}
    for parent_type in (2, 0):
        assert links["A", parent_type] == links["A2", parent_type]
        change = differences(links["A", parent_type], links["B", parent_type])
        assert change and all(value["path"].startswith("$.fields[3].value") for value in change)
        link_changes[str(parent_type)] = change
        assert companions["A", parent_type] == companions["B", parent_type]
    assert companions["A", 0] == companions["A2", 0]
    compact_restore = differences(companions["A", 2], companions["A2", 2])
    assert compact_restore and all(value["path"].startswith("$.fields[4].value") for value in compact_restore)
    phase_changes = {}
    for leg in ("A", "B", "A2"):
        assert lifetime[leg, "setup-playing3"] == lifetime[leg, "restore-playing3"]
        change = differences(lifetime[leg, "setup-playing3"], lifetime[leg, "eligible9"])
        assert change == [dict(path="$.fields[0].value", before=4, after=10)]
        phase_changes[leg] = change

    result = dict(
        status="passed independent complete live-packet native decode",
        input_sha256=hashlib.sha256(args.input.read_bytes()).hexdigest(),
        decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        pristine_elf_sha256="c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
        packet_count=len(rows),
        sole_A_B_link_changes=link_changes, A2_links_restore_exact=True,
        A_B_complete_companions_equal=True, all_world_companions_equal=True,
        compact_A2_only_join_context_changes=compact_restore,
        sole_prepared_lifetime_phase_changes=phase_changes,
        no_F17_in_selected_publications=True,
        limits=["The disclosed Phase9 fixture is eligibility, not earned mission/round completion.",
                "Natural A2 compact Join context differs; A/B whole companions and all world companions are exact.",
                "F15 is the normal clock companion; it is decoded separately and is not held byte-identical across time."],
        decoded_records=decoded, full_companion_native_decodes=companion_prototypes,
    )
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status=result["status"], packets=len(rows), A2_links_restore_exact=True,
                          A_B_complete_companions_equal=True, compact_A2_join_differences=len(compact_restore))))


if __name__ == "__main__":
    main()
