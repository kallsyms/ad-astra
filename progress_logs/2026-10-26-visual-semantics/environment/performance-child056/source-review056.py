"""Verify the retained Skolas Performance category's concrete State predicate."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from elf_ppc_refs import parse_sections
import package_component_graph as components
import package_native_types as native_types
import package_sensor_catalog as package

ASSETS = {
    "80fe78dc": "a3426599f35ddaaf73af5bfd844819492554d3d56f09bc5f8220a39a5a394942",
    "816e246c": "bb57cea4d4f237650dfba4585b004710d2f62df7ae1e3d5184062acd7130aa27",
    "816e2479": "db0d4d4aa72c24ef5e2b952903b179058d1740f0c596414f446eb64bfeac3bc9",
    "809de51f": "8fa1ffc8932490c18af14ee203ffe8ea512d4d3533bc620e3b794eb5efa85130",
}
SPANS = [
    ("category_child_selection", 0x3B35CC, 0x3B361C),
    ("parent_State_fallback", 0x3B908C, 0x3B9200),
    ("child_State_dispatch", 0x95D108, 0x95D184),
    ("child_class_registration", 0x972120, 0x97216C),
    ("child_State_predicate", 0xCAC0D0, 0xCAC158),
    ("child_status_list_copy", 0xCAC158, 0xCAC1B4),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--boot-elf", type=Path, required=True)
    parser.add_argument("--raw-dir", type=Path, action="append", required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    original, boot = args.elf.read_bytes(), args.boot_elf.read_bytes()
    assert hashlib.sha256(original).hexdigest() == native_types.ELF_SHA256
    assert hashlib.sha256(boot).hexdigest() == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    sections = parse_sections(original)

    def read(address, count):
        section = next(s for s in sections if s.addr <= address and address + count <= s.addr + s.size)
        offset = section.offset + address - section.addr
        raw = original[offset:offset + count]
        assert boot[offset:offset + count] == raw
        return raw

    def words(address, count):
        return struct.unpack(">" + "I" * count, read(address, count * 4))

    blobs = {}
    for tag, expected in ASSETS.items():
        paths = [p for directory in args.raw_dir for p in directory.glob(tag + "_ref-*.bin")]
        assert len(paths) == 1, tag
        raw = paths[0].read_bytes()
        assert hashlib.sha256(raw).hexdigest() == expected, tag
        blobs[tag] = raw
    types = native_types.load(args.elf)
    parent = blobs["816e246c"]
    rows = package.array(parent, 1084 + 0x1DC, 0x8080099E, 20)
    assert len(rows) == 5
    child_view = struct.unpack_from(">5I", parent, rows[3])
    assert child_view == (0x816E246C, 0x3E8, 0x808006BF, 0, 0x808023E6)
    exports = components.entity_interface_exports(
        blobs["80fe78dc"], int(types["808023e6"]["guid"], 16))
    assert len(exports) == 1
    exported = exports[0]
    assert exported["component_resource"] == "816e2479"
    assert exported["native_class_reference"] == "80802b1f"
    assert exported["interface_metadata"] == "809de51f"
    child_layout = components.layout(blobs["816e2479"], types)
    assert child_layout["runtime"]["schema"] == "80802b1f"
    assert child_layout["definition"]["schema"] == "808027e5"
    metadata = blobs["809de51f"]
    assert struct.unpack_from(">5I", metadata) == (192, 0x808024F9, 0x808023E6, 9, 16)
    # The wrapper adds metadata+10's16 before loading pair+78/+7c.
    pair_offset = 16 + 0x78
    row_offset = pair_offset - 8
    assert row_offset == 0x80
    assert struct.unpack_from(">4I", metadata, row_offset) == (0x80802B1F, 8, 0, 0)
    assert words(0x18F1BF8, 1) == (0x1BD08E8,)
    assert words(0x1382E28, 2) == (0x1BD08E8, int(types["80802b1f"]["guid"], 16))
    assert words(0x18BFE14 + 0x99C, 3) == (0, 0x136BF10, 12)
    assert words(0x136BF10 + 8 * 16, 2) == (0x1886290, 0)
    assert words(0x1886290, 2) == (0xCAC0D0, 0x1891798)
    assert words(0x136BF10 + 10 * 16, 2) == (0x18862A0, 0)
    assert words(0x18862A0, 2) == (0xCAC158, 0x1891798)

    args.output_dir.mkdir(parents=True, exist_ok=True)
    decoder = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, stop in SPANS:
        raw = read(start, stop - start)
        instructions = list(decoder.disasm(raw, start))
        assert sum(i.size for i in instructions) == len(raw), role
        text = "\n".join(f"{i.address:08x}: {i.bytes.hex()} {i.mnemonic} {i.op_str}".rstrip() for i in instructions) + "\n"
        (args.output_dir / (role + ".txt")).write_text(text)
        spans.append(dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}",
                          bytes=len(raw), raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(), boot_equal=True))
    data_spans = [(0x18F1BF8, 4), (0x1382E28, 8), (0x18C07B0, 12),
                  (0x136BF90, 16), (0x1886290, 8), (0x136BFB0, 16), (0x18862A0, 8)]
    result = dict(
        status="concrete authored Performance State hash predicate; source only",
        predecessor="progress_logs/2026-10-26-visual-semantics/environment/performance-receiver054/native-source054.json",
        original_elf_sha256=native_types.ELF_SHA256,
        boot_elf_sha256=hashlib.sha256(boot).hexdigest(),
        patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
        assets=[dict(tag=tag, bytes=len(blobs[tag]), sha256=sha) for tag, sha in ASSETS.items()],
        category_child=dict(category_index=3, source_row_offset=rows[3], interface="808023e6",
                            GUID=types["808023e6"]["guid"], export=exported, layout=child_layout),
        State_method=dict(metadata_row=5, row_offset=row_offset, pair_offset=pair_offset,
                          native_ordinal=8, method_table="0136bf10", OPD="01886290", code="00cac0d0"),
        data_spans=[dict(address=f"{a:08x}", bytes=n, raw_hex=read(a, n).hex(), boot_equal=True) for a, n in data_spans],
        spans=spans, no_runtime_or_mutation=True, no_visual_acceptance=True,
        contract="For this resolved task, State is a requested status hash: the fallback checks the task entry's active bit and membership in its supplied status list. Task-1 selects entry0 in this predicate.",
        limits="No readable State hash name, universal setter, all-category contract, rendered behavior or completion callback is inferred. Status-list origin and task execution are outside this finite receipt.")
    with (args.output_dir / "native-source056.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(status=result["status"], spans=len(spans),
                          native_bytes=sum(s["bytes"] for s in spans), State_method="00cac0d0")))


if __name__ == "__main__":
    main()
