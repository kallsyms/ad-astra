"""Retain exact source windows for the signed squad candidate-array selector."""
import hashlib
import json
import sys
from pathlib import Path

ROOT = Path.cwd()
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / "tools"))

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def main():
    client = ElfImageClient(ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    native = NativeSchemaReader(client)
    outer = native.layout(0x8080071E)[0][4]
    inner = native.layout(0x808015E1)[0][0]
    assert outer.object_offset == 0x40 and outer.nested_handle == 0x808015E1
    assert outer.has_presence
    assert (inner.type_id, inner.object_offset, inner.bit_width, inner.aux0) == (3, 0, 2, 1)
    assert not inner.has_presence

    ranges = [
        ("authority byte getter", 0x20DE90, 0x20DF2C),
        ("category stride and signed selector", 0x247904, 0x24797C),
        ("weighted alternative loop", 0x24797C, 0x247A38),
        ("selection completion", 0x247A8C, 0x247AB0),
    ]
    spans = []
    for label, start, end in ranges:
        data = client.data[start - client.address_delta:end - client.address_delta]
        assert len(data) == end - start
        spans.append({
            "role": label, "start_va": f"{start:08x}",
            "end_va_exclusive": f"{end:08x}", "bytes": len(data),
            "sha256": hashlib.sha256(data).hexdigest(), "hex": data.hex(),
        })
    result = {
        "id": "squad-candidate-selector-native001",
        "qualified_elf_sha256": "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
        "patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "outer_field": vars(outer), "inner_field": vars(inner),
        "spans": spans,
        "native_steps": [
            "0020de90 resolves the squad authority and copies its raw byte+40 to the caller.",
            "00247938 calls that getter;00247948 sign-extends the byte and00247950 multiplies it by8.",
            "0024790c reads the definition's relative member-array pointer+20;00247910..24 adds categoryIndex*(32-4), giving a28-byte category stride.",
            "00247970 loads a count at B+34+8*selector. A nonpositive count skips to00247a9c. Positive counts use the corresponding relative pointer at B+38+8*selector.",
            "0024797c onward sums12-byte alternative weights;002479bc..e8 advances the native LCG and selects an alternative by weight. No standalone −1 equality branch appears between the getter and count load.",
        ],
        "layout_equation": {
            "definitions": "D is definition base, R is the relative pointer atD+20, c is category index, s is signed CandidateSet.",
            "native_base_B": "D+R+28*c",
            "validated_tag_array_header": "D+20+R",
            "category_record_M": "D+30+R+28*c (16-byte array metadata precedes records)",
            "selected_count": "M+4+8*s",
            "selected_relative_pointer": "M+8+8*s",
            "authored_headers_for_0_1_2": ["M+4/+8", "M+c/+10", "M+14/+18"],
            "minus1_address": "count atM-4; pointer atM+0. This is before the three authored headers.",
        },
        "minus1_limit": [
            "For category0 in the validated tag format, M-4 is the final reserved zero of the array metadata, so this path sees count0 and skips selection.",
            "For later categories, M-4 is the preceding category's final relative-pointer word; M+0 is the current category name hash. No universal empty/disabled/random/default or safe-index contract follows.",
            "This is source address arithmetic, not a live observation of a −1 command. No current typed production emitter of −1 was found; ordinary generated routes validate0..2 or use0/1.",
        ],
        "limits": [
            "The selector chooses weighted authored member/placement alternatives, not desired counts, spatial regions, AI objective attachments or actor identity.",
            "No visual selected-member correspondence, all-array/content coverage, new runtime or raw-domain matrix.",
            "Keep the codec's existing −1 encoding. This review demonstrates no current production bug and makes no behavior change.",
        ],
    }
    (HERE / "native-contract001.json").write_text(json.dumps(result, indent=2) + "\n")
    print("PASS: exact native selector windows, signed wire layout and bounded −1 arithmetic")


if __name__ == "__main__":
    main()
