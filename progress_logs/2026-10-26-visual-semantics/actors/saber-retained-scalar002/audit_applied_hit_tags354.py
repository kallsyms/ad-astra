"""Read-only audit of two retained owned reports; no new gameplay evidence."""

import argparse
import dataclasses
import hashlib
import json
import struct
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
from retained_combat_decoder354 import combat, envelope, validate_fixtures


def pin(path):
    data = path.read_bytes()
    return {"path": str(path.relative_to(REPO)), "bytes": len(data),
            "sha256": hashlib.sha256(data).hexdigest()}


def compact_indices(data, groups):
    reader = Bits(data)
    flags = reader.u(13)
    result = [index for index in range(13) if flags & (1 << index)]
    selectors = []
    for group in groups:
        selector = reader.u(group["count"].bit_length())
        if selector > group["count"]:
            raise ValueError("compact selector exceeds installed range")
        selectors.append(selector)
        if selector:
            result.append(group["first"] + selector - 1)
    if reader.u(1) != 0 or reader.pos != 56:
        raise ValueError("compact padding or storage size")
    return result, selectors


def by_offset(fields):
    return {field["offset"]: field["value"] for field in fields if field["present"]}


def bytes_field(fields, offset):
    return bytes(by_offset(item)["1"] for item in by_offset(fields)[offset])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--dictionary", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    expected_elf = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert hashlib.sha256(args.elf.read_bytes()).hexdigest() == expected_elf
    image = ElfImageClient(args.elf, 0x10000)
    native = NativeSchemaReader(image)

    retained = REPO / "captures/rpcs3/analysis/20261010-saber-carry-native/independent-intro-kills-and-boss-publication.json"
    dictionary_source = REPO / "captures/ps3/analysis/20261008-strike-inventory/combat-attack-tags.json"
    old = json.loads(retained.read_text())
    source = json.loads(dictionary_source.read_text())
    blob = args.dictionary.read_bytes()
    assert hashlib.sha256(blob).hexdigest() == source["native_dictionary"]["sha256"]
    word = lambda offset: struct.unpack_from(">I", blob, offset)[0]
    hash_count = word(4)
    hash_offset = word(8) + 0x18
    group_count = word(0x14)
    group_offset = word(0x18) + 0x28
    hashes = [f"{word(hash_offset + index * 4):08x}" for index in range(hash_count)]
    groups = [{"first": blob[offset], "count": blob[offset + 1],
               "width": blob[offset + 1].bit_length()}
              for offset in range(group_offset, group_offset + group_count * 2, 2)]
    assert hash_count == 221 and hashes == source["native_dictionary"]["hashes"]
    assert groups == source["native_dictionary"]["groups"] and groups[0]["first"] == 13
    fixture_count = validate_fixtures()
    assert fixture_count == 7

    reports = []
    for report in old["two_owned_kill_reports"]:
        body = bytes.fromhex(report["body_hex"])
        assert hashlib.sha256(body).hexdigest() == report["body_sha256"]
        events, arguments, payload = envelope(body)
        assert not arguments and events == report["events"]
        decoded = combat(payload, events)
        assert decoded == report["combat"] and decoded["attacker_owned"]
        assert decoded["mission_kind"] == "kill"
        reader = Bits(payload)
        fields = native.read(reader, 0x80803021)
        consumed = reader.pos
        padding = len(payload) * 8 - consumed
        assert padding <= 7 and reader.u(padding) == 0
        context = by_offset(fields)["0"]
        tags = bytes_field(context, "4b")
        assert tags.hex() == decoded["context"]["applied_hit_tags"]
        assert bytes_field(context, "44").hex() == decoded["context"]["unknown44"]
        assert bytes_field(context, "52").hex() == decoded["context"]["unknown52"]
        indices, selectors = compact_indices(tags, groups)
        alternate = Bits(payload)
        try:
            native.read(alternate, 0x80803023)
        except ValueError as exc:
            alternate_refusal = str(exc)
        else:
            raise AssertionError("unexpected alternate schema acceptance")
        reports.append({"frame": report["frame"], "time": report["time"],
                        "connection": report["connection"], "body_hex": body.hex(),
                        "body_sha256": report["body_sha256"], "events": events,
                        "arguments": arguments, "payload_hex": payload.hex(),
                        "native_schema": "80803021", "native_bits": consumed,
                        "zero_padding_bits": padding, "native_fields": fields,
                        "alternate_80803023_refusal": alternate_refusal,
                        "owned_report": decoded, "applied_hit_indices": indices,
                        "applied_hit_hashes": [hashes[index] for index in indices],
                        "compact_selectors": selectors})

    # These are the exact existing producer/copy/serializer/compact-codec windows.
    windows = [(0x0044CF88, 0x0044D000), (0x00463764, 0x004637BC),
               (0x00E5A100, 0x00E5A148), (0x00E59D54, 0x00E59D90),
               (0x0027E760, 0x0027E7AC), (0x0027F3C8, 0x0027F448),
               (0x0027F630, 0x0027F8F0)]
    spans = []
    for start, end in windows:
        raw = image.data[start - 0x10000:end - 0x10000]
        spans.append({"address": f"{start:08x}", "end_exclusive": f"{end:08x}",
                      "bytes": len(raw), "hex": raw.hex(),
                      "sha256": hashlib.sha256(raw).hexdigest()})
    schemas = []
    for handle in [0x80803021, 0x80803024, 0x808040FE]:
        locator, root = image.schema_root_for_handle(handle)
        fields, array = native.layout(handle)
        schemas.append({"handle": f"{handle:08x}", "locator": locator,
                        "root": f"{root:08x}",
                        "fields": [dataclasses.asdict(field) for field in fields],
                        "array": None if array is None else dataclasses.asdict(array)})
    inputs = [retained, dictionary_source, Path(__file__),
              Path(__file__).with_name("retained_combat_decoder354.py"),
              REPO / "tools/offline_schema_record.py", REPO / "tools/resolve_bap7b_descriptors.py",
              REPO / "v2/internal/bap/testdata/combat-actor-reports.json",
              REPO / "v2/internal/bap/combat_incident.go", REPO / "v2/internal/bap/mission_shotgun.go"]
    result = {"id": "actor-applied-hit-tags-retained354", "date": "2026-11-01",
              "scope": "Source plus two retained owned combat reports; no new gameplay trial or grade.",
              "canonical_elf_sha256": expected_elf, "inputs": [pin(path) for path in inputs],
              "fixture_pass_count": fixture_count, "schema_metadata": schemas,
              "native_spans": spans, "producer": source["producer"],
              "dictionary": {"tag": "80aac384", "schema": "808006ba",
                             "sha256": hashlib.sha256(blob).hexdigest(), "bytes": len(blob),
                             "hash_count": hash_count, "hash_offset": hash_offset,
                             "groups_offset": group_offset, "groups": groups,
                             "group_bytes_hex": blob[group_offset:group_offset + group_count * 2].hex()},
              "reports": reports,
              "limits": ["Generic compact applied-attack classification role only; no element/stat/category labels inferred from indices.",
                         "These are two owned reports from the retained 2026-10-10 run, not actor007.",
                         "Victim combatant hash/class does not provide a per-victim native allocation identity.",
                         "No shotgun final-blow observation, equipped-slot inference, isolated pixel attribution or causal game-policy claim.",
                         "Actor007's bounded incident scan contains no606; its incoming boss attacks do not establish AppliedHitTags.",
                         "Earlier Index012 no-report windows and Marshal Auto Rifle limitations remain unchanged."]}
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(args.output), "reports": len(reports),
                      "sha256": hashlib.sha256(args.output.read_bytes()).hexdigest()}))


if __name__ == "__main__":
    main()
