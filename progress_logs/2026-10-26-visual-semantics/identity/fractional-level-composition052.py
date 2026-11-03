"""Check selected retail fractional-level values against pristine native schemas.

This is an offline value-composition check. It neither calls the server writer
nor assigns a downstream native UI consumer to the checked float.
"""

import argparse
from collections import defaultdict
import hashlib
import json
from pathlib import Path
import struct
import sys


def field(fields, offset):
    matches = [entry for entry in fields if entry["offset"] == offset]
    assert len(matches) == 1 and matches[0]["present"]
    return matches[0]["value"]


def as_float(bits):
    return struct.unpack(">f", bits.to_bytes(4, "big"))[0]


def float_bits(value):
    return int.from_bytes(struct.pack(">f", value), "big")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.repo / "tools"))
    from analyze_bap7b_capture import parse_bap7b_payload
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    manifest = json.loads(args.manifest.read_text())
    assert manifest["world_schema"] == "808017fd"
    assert len(manifest["samples"]) == 12
    native = NativeSchemaReader(ElfImageClient(
        args.repo / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    layouts = {}
    for handle, wanted_indices in (
        (0x808017FD, (3, 4)), (0x80801855, (0, 1, 2, 3)),
        (0x80801923, (0,)),
    ):
        description, root = native.client.schema_root_for_handle(handle)
        fields, array = native.layout(handle)
        assert array is None
        layouts[f"{handle:08x}"] = dict(
            description=description, root=f"{root:08x}",
            fields=[dict(index=index, native_offset=f"{fields[index].object_offset:x}",
                         type_id=fields[index].type_id,
                         bit_width=fields[index].bit_width,
                         aux0=fields[index].aux0, aux1=fields[index].aux1,
                         optional=fields[index].has_presence,
                         nested=f"{fields[index].nested_handle:08x}")
                    for index in wanted_indices],
        )
    world_fields = layouts["808017fd"]["fields"]
    assert [(entry["native_offset"], entry["nested"]) for entry in world_fields] == [
        ("30", "80801855"), ("8f8", "80801923")]
    assert [(entry["native_offset"], entry["type_id"]) for entry in
            layouts["80801855"]["fields"]] == [("0", 5), ("4", 11), ("8", 11), ("c", 11)]
    assert layouts["80801923"]["fields"][0]["native_offset"] == "0"
    assert layouts["80801923"]["fields"][0]["type_id"] == 11

    grouped = defaultdict(dict)
    for sample in manifest["samples"]:
        assert sample["frame_order"] not in grouped[sample["source"]]
        grouped[sample["source"]][sample["frame_order"]] = sample
    decoded = {}
    for source, wanted in grouped.items():
        with (args.repo / source).open() as capture:
            for line in capture:
                frame = json.loads(line)
                order = frame.get("frame_order")
                if order not in wanted:
                    continue
                assert frame["id"] == 0x7B and frame["direction"] == "server_to_client"
                sample = wanted.pop(order)
                parents = parse_bap7b_payload(frame, bytes.fromhex(frame["payload_hex"]))
                children = [child for parent in parents if parent.parent_type == 0
                            for child in parent.children if child.token == 0x30D274D2
                            and hashlib.sha256(child.payload).hexdigest() ==
                            sample["child_payload_sha256"]]
                assert len(children) == 1
                payload = children[0].payload
                reader = Bits(payload)
                values = native.read(reader, 0x808017FD)
                consumed = reader.pos
                padding = len(payload) * 8 - consumed
                assert 0 <= padding <= 7 and reader.u(padding) == 0
                build = field(values, "30")
                display = field(values, "8f8")
                level = field(build, "0") - 0x80000000
                fractional = field(build, "4")
                fraction = field(display, "0")
                effective = field(build, "8")
                assert 1 <= level <= 40 and 0 <= as_float(fraction) < 1
                expected = float_bits(level + as_float(fraction))
                assert fractional == expected
                decoded[source, order] = dict(
                    **sample, context=frame["context"],
                    world_complete_bits=consumed, zero_padding_bits=padding,
                    integer_level=level,
                    build_native_plus4=as_float(fractional),
                    build_native_plus4_bits=f"{fractional:08x}",
                    display_fraction=as_float(fraction),
                    display_fraction_bits=f"{fraction:08x}",
                    f32_level_plus_display_fraction_bits=f"{expected:08x}",
                    exact_f32_sum_match=True,
                    distinct_effective_plus8=as_float(effective),
                    effective_bits=f"{effective:08x}",
                )
                if not wanted:
                    break
        assert not wanted, (source, sorted(wanted))
    samples = [decoded[row["source"], row["frame_order"]] for row in manifest["samples"]]
    result = dict(
        status="passed complete pristine-native retail composition check",
        manifest_sha256=hashlib.sha256(args.manifest.read_bytes()).hexdigest(),
        reader_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        canonical_elf_sha256="c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
        sample_count=len(samples), exact_f32_sum_matches=len(samples),
        effective_plus8_differs_count=sum(row["effective_bits"] !=
                                         row["build_native_plus4_bits"] for row in samples),
        layouts=layouts, samples=samples,
        limits=[
            "Selected hardware records establish value composition, not a new isolated native effect.",
            "80801855+4 is distinct from 80801923+0 and the effective metric at 80801855+8.",
            "No progress-bar, raw-XP unit, threshold policy or final UI consumer is inferred.",
        ],
    )
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in (
        "status", "sample_count", "exact_f32_sum_matches", "effective_plus8_differs_count")}))


if __name__ == "__main__":
    main()
