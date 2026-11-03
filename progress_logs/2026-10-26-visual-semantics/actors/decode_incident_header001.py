"""Check retained incident identity carriers against pristine native schemas."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def flatten(value):
    if isinstance(value, list):
        return [item for child in value for item in flatten(child)]
    if isinstance(value, dict):
        return flatten(value["value"])
    return [value]


def ghost_payload(body):
    # Native 8080097d: counted 12-bit events, optional argument vector, then
    # a counted byte vector. These two retained reports have no arguments.
    reader = Bits(body)
    count = reader.u(5)
    assert 0 < count <= 25
    events = [reader.u(12) for _ in range(count)]
    assert reader.u(1) == 0
    size = reader.u(9)
    assert size <= 500
    payload = bytes(reader.u(8) for _ in range(size))
    assert len(body) * 8 - reader.pos <= 7
    assert reader.u(len(body) * 8 - reader.pos) == 0
    return events, payload


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("records", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    client = ElfImageClient(elf, 0x10000)
    native = NativeSchemaReader(client)
    decoded = []
    for row in map(json.loads, args.records.read_text().splitlines()):
        path = ROOT / "v2/internal/bap" / row["fixture"]
        fixture_bytes = path.read_bytes()
        assert hashlib.sha256(fixture_bytes).hexdigest() == row["fixture_sha256"]
        fixture = json.loads(fixture_bytes)
        if row["kind"] == "combat":
            original = fixture[row["fixture_row"]]
            payload = bytes.fromhex(original["payload_hex"])
            assert original["frame"] == row["frame"] and original["events"] == row["events"]
        else:
            original = fixture["rows"][row["fixture_row"]]
            events, payload = ghost_payload(bytes.fromhex(original["body_hex"]))
            assert events == row["events"] and original["frame_order"] == row["frame"]
        assert payload.hex() == row["payload_hex"]
        reader = Bits(payload)
        header = native.read(reader, 0x8080056F)
        expected = row["header"]
        assert flatten(header) == [expected["Serial"], expected["Subject"]["Kind"] + 1, expected["Subject"]["Key"]]
        assert reader.pos == row["header_bits"] == 99
        written = Bits(bytes.fromhex(row["header_hex"]))
        assert written.u(99) == Bits(payload).u(99)
        assert written.u(len(written.data) * 8 - written.pos) == 0
        result = {"kind": row["kind"], "frame": row["frame"], "events": row["events"],
                  "header": expected, "native_header": header, "header_bits": 99}
        if row["kind"] == "ghost":
            assert not row["wrong_character_accepted"] and not row["non_character_subject_accepted"]
            reader = Bits(payload)
            schema = 0x80800C87 if row["events"] == [2934] else 0x80802F35
            complete = native.read(reader, schema)
            assert len(payload) * 8 - reader.pos <= 7
            assert reader.u(len(payload) * 8 - reader.pos) == 0
            if schema == 0x80802F35:
                fields = {field["offset"]: field["value"] for field in complete}
                player = row["player"]
                assert flatten(fields["18"]) == [player["CharacterKey"], player["Team"] + 3,
                    player["Unknown10"], player["Unknown18"], int(player["Unknown20"]),
                    player["Unknown21"] + 1, player["Unknown22"] + 1]
                assert fields["40"] == row["interaction_target"] == 0x3EA60D3D
                assert expected["Subject"]["Key"] != player["CharacterKey"]
                assert not row["owned_by_subject"]
                result["player_character_key"] = player["CharacterKey"]
            else:
                assert row["owned_by_subject"]
            result["native_complete_ghost"] = complete
            result["generic_owned_by_subject"] = row["owned_by_subject"]
        decoded.append(result)
    assert len(decoded) == 9
    handles = [0x8080056F, 0x808009B8, 0x80800D28, 0x80802F35, 0x80800C87,
               0x8080097D, 0x80805D91, 0x808046B4, 0x808042AB]
    layouts = {}
    for handle in handles:
        _, root = client.schema_root_for_handle(handle)
        fields, _ = native.layout(handle)
        layouts[f"{handle:08x}"] = {"root": f"{root:08x}", "fields": [vars(field) for field in fields]}
    result = {"status": "nine_actual_incidents_match_native_identity_carrier",
              "elf_sha256": elf_sha, "decoded": decoded, "layouts": layouts,
              "scope": "Complete shared header in seven combat and two Ghost reports; both complete Ghost bodies. Combat tail/action meaning and scene authorization remain separate."}
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
