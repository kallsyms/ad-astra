"""Decode three retained selected-resource snapshots without a runtime."""
import hashlib
import json
import math
import sys
from pathlib import Path

ROOT = Path.cwd()
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / "tools"))

from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field_value(fields, offset):
    field = next(value for value in fields if value["offset"] == offset)
    return field["value"] if field["present"] else None


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    client = ElfImageClient(elf, 0x10000)
    native = NativeSchemaReader(client)
    parent = native.layout(0x80801714)[0][14]
    scalar, metadata = native.layout(0x80801724)[0]
    assert (parent.type_id, parent.object_offset, parent.nested_handle) == (
        1, 0x6A00, 0x80801724
    )
    assert parent.has_presence
    assert (scalar.type_id, scalar.object_offset, scalar.bit_width) == (6, 0, 64)
    assert scalar.has_presence and scalar.aux0 == 0
    assert metadata.object_offset == 8 and metadata.nested_handle == 0x80801982

    source = ROOT / "captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl"
    expected = {403: 1780037492, 441: 1780038064, 520: 1780038070}
    snapshots = []
    for line in source.read_text().splitlines():
        row = json.loads(line)
        frame = row.get("frame_order")
        if row.get("id") != 0x7B or frame not in expected:
            continue
        payload = bytes.fromhex(row["payload_hex"])
        for resource_parent in parse_bap7b_payload(row, payload):
            for child in resource_parent.children:
                if child.token != 0xEB4B8439:
                    continue
                bits = Bits(child.payload)
                decoded = native.read(bits, 0x80801743)
                selected = field_value(decoded, "0")
                clock = field_value(selected, "6a00")
                value = field_value(clock, "0")
                assert value == expected[frame]
                consumed = bits.pos
                padding = len(child.payload) * 8 - consumed
                assert 0 <= padding < 8 and bits.u(padding) == 0
                snapshots.append({
                    "frame_order": frame,
                    "capture_unix_timestamp": row["frame_ts"],
                    "capture_whole_second": math.floor(row["frame_ts"]),
                    "resource_parent_type": resource_parent.parent_type,
                    "resource_parent_key": f"{resource_parent.parent_key:016x}",
                    "token": f"{child.token:08x}",
                    "child_key": f"{child.key:016x}",
                    "whole_packet_bytes": len(payload),
                    "whole_packet_sha256": digest(payload),
                    "selected_body_bytes": len(child.payload),
                    "selected_body_sha256": digest(child.payload),
                    "complete_decoded_body_bits": consumed,
                    "zero_padding_bits": padding,
                    "field14_raw_u64": value,
                    "separate_metadata": field_value(clock, "8"),
                    "equals_capture_whole_second": value == math.floor(row["frame_ts"]),
                })
    assert len(snapshots) == 3
    assert [row["equals_capture_whole_second"] for row in snapshots] == [False, True, True]

    windows = [
        ("selected field14 metadata", 0x11D7FC0, 0x11D7FE8),
        ("nested scalar and separate metadata schema", 0x11C8FD8, 0x11C9040),
        ("selected resource lookup accessor", 0x2AEE1C, 0x2AEE6C),
        ("typed resource guards and u64 copy", 0x489650, 0x4896E4),
    ]
    spans = []
    for role, start, end in windows:
        data = client.data[start - client.address_delta:end - client.address_delta]
        assert len(data) == end - start
        spans.append({
            "role": role, "start_va": f"{start:08x}",
            "end_va_exclusive": f"{end:08x}", "bytes": len(data),
            "sha256": digest(data), "hex": data.hex(),
        })
    result = {
        "id": "selected-wall-clock-native-and-retained001",
        "source": str(source.relative_to(ROOT)),
        "source_sha256": digest(source.read_bytes()),
        "qualified_elf_sha256": "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
        "patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "native_layout": {
            "selected_schema": "80801714", "field14": vars(parent),
            "nested_schema": "80801724", "scalar": vars(scalar),
            "separate_metadata": vars(metadata),
        },
        "snapshots": snapshots,
        "native_spans": spans,
        "reader": "00489674 calls resource accessor002aee1c; same returned pointer supplies activity selector+29a0 and flag+29b8, then004896a4 loads u64+6a00 and004896b0 stores it to local model+3d0.",
        "limits": [
            "The raw native copy has no unit or epoch conversion. It does not independently prove a client clock reconstruction algorithm.",
            "Periodic retail441/520 match packet Unix seconds; initial403 is older. This is correspondence, not a rule that every snapshot equals receipt time.",
            "No other clock, timestamp metadata, Results TIME, daylight, final widget, runtime intervention or visual result is inherited.",
        ],
    }
    (HERE / "native-and-retained001.json").write_text(json.dumps(result, indent=2) + "\n")
    print("PASS: three complete selected bodies, exact field14 scalar and zero padding")


if __name__ == "__main__":
    main()
