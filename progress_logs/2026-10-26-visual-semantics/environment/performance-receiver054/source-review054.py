"""Verify one authored Performance supplier and its concrete State receiver."""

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

ASSETS = {
    "80fe78dc": "a3426599f35ddaaf73af5bfd844819492554d3d56f09bc5f8220a39a5a394942",
    "80fe78e4": "1ab7b4b13aac6e8915c16bca23dee780e7e253a8919d7699b7e76a8462c08e90",
    "80fe78ef": "846875352ef3d96f3236dc39cffd2f10c15932453c7b559959ee1e162e305e1c",
    "816e246c": "bb57cea4d4f237650dfba4585b004710d2f62df7ae1e3d5184062acd7130aa27",
    "809de8c7": "b82e6284fab6162f89bb89c066585a0497939b976dee304e4100da5a90430d50",
}
SPANS = [
    ("state_dispatch", 0x95E320, 0x95E39C),
    ("AI_interface_copy", 0x21B70C, 0x21B748),
    ("AI_context_interface_getter", 0x21F6CC, 0x21F6D4),
    ("method_pair_binding", 0x19A630, 0x19A690),
    ("method_ordinal_lookup", 0x12ACC8, 0x12AE14),
    ("class_method_registration", 0x12AAE8, 0x12ACA0),
    ("registration_table_base", 0x971450, 0x9714AC),
    ("selected_class_registration", 0x972E20, 0x972E70),
    ("registration_publish", 0x9741AC, 0x9741C8),
    ("concrete_state_wrapper", 0x3B3724, 0x3B37A0),
    ("concrete_state_predicate", 0x3B8FEC, 0x3B9200),
    ("category_child_interface", 0x3B35CC, 0x3B361C),
    ("Task_and_Arguments_emission", 0x21E610, 0x21E6CC),
    ("generation_acknowledgement", 0x21E9A8, 0x21EA18),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--boot-elf", type=Path, required=True)
    parser.add_argument("--raw-dir", type=Path, required=True)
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
        paths = list(args.raw_dir.glob(tag + "_ref-*.bin"))
        assert len(paths) == 1, tag
        raw = paths[0].read_bytes()
        assert hashlib.sha256(raw).hexdigest() == expected, tag
        blobs[tag] = raw
    types = native_types.load(args.elf)
    ai = components.layout(blobs["80fe78e4"], types)
    supplier = components.layout(blobs["816e246c"], types)
    assert ai["runtime"]["schema"] == "808013e3"
    assert ai["definition"] == dict(offset=2848, schema="80801308", inheritance=ai["definition"]["inheritance"], native_size=452)
    assert supplier["runtime"]["schema"] == "8080276f"
    assert supplier["definition"]["schema"] == "80802639"
    assert blobs["80fe78e4"][0x8A0:0x8B0].hex() == "80fe78e400000c388080099efffff7c4"
    assert blobs["80fe78e4"][0xC38:0xC4C].hex() == "80fe78e4000008a0808006bf00000000808014d0"
    guid = int(types["808014d0"]["guid"], 16)
    exports = components.entity_interface_exports(blobs["80fe78dc"], guid)
    assert len(exports) == 1
    assert exports[0]["native_class_reference"] == "8080276f"
    assert exports[0]["component_resource"] == "816e246c"
    assert exports[0]["interface_metadata"] == "809de8c7"
    metadata = blobs["809de8c7"]
    assert struct.unpack_from(">5I", metadata) == (976, 0x808014ED, 0x808014D0, 58, 16)
    # The wrapper adds metadata+10's16, then loads member pair+238/+23c.
    # Each serialized16-byte row holds class/ordinal followed by that pair.
    pair_offset = 16 + 0x238
    row_offset = pair_offset - 8
    assert (row_offset - 0x30) % 16 == 0
    row_index = (row_offset - 0x30) // 16
    assert row_index == 33
    assert struct.unpack_from(">4I", metadata, row_offset) == (0x8080276F, 57, 0, 0)
    assert words(0x18F2358, 1) == (0x1BD8938,)
    assert words(0x137BD08, 2) == (0x1BD8938, int(types["8080276f"]["guid"], 16))
    assert words(0x18C1170, 3) == (0, 0x1372900, 95)
    assert words(0x1372900 + 57 * 16, 2) == (0x1856DB8, 0)
    assert words(0x1856DB8, 2) == (0x3B3724, 0x1891798)
    interface = components.ai_interface(blobs["80fe78ef"])
    selected = interface["performance_categories"][3]
    assert selected["category_hash"] == "afb11a12"
    assert selected["action_hashes"][18] == "d5b8056c"

    args.output_dir.mkdir(parents=True, exist_ok=True)
    decoder = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, stop in SPANS:
        raw = read(start, stop - start)
        instructions = list(decoder.disasm(raw, start))
        assert sum(i.size for i in instructions) == len(raw), role
        text = "\n".join(f"{i.address:08x}: {i.bytes.hex()} {i.mnemonic} {i.op_str}".rstrip() for i in instructions) + "\n"
        (args.output_dir / (role + ".txt")).write_text(text)
        spans.append(dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}", bytes=len(raw), raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(), boot_equal=True))
    data_spans = [(0x18F2358, 4), (0x137BD08, 8), (0x18C1170, 12), (0x1372C90, 16), (0x1856DB8, 8)]
    result = dict(status="one authored concrete Performance State receiver; source only",
                  original_elf_sha256=native_types.ELF_SHA256,
                  boot_elf_sha256=hashlib.sha256(boot).hexdigest(),
                  patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
                  assets=[dict(tag=tag, bytes=len(blobs[tag]), sha256=sha) for tag, sha in ASSETS.items()],
                  AI_layout=ai, supplier_layout=supplier, exact_export=exports[0],
                  native_types={k: types[k] for k in ("808013e3", "80801308", "808014d0", "8080276f", "80802639", "808005c0")},
                  metadata_state_method=dict(row_index=row_index, row_offset=row_offset, pair_offset=pair_offset,
                                             raw_hex=metadata[row_offset:row_offset + 16].hex(), ordinal=57,
                                             method_table="01372900", OPD="01856db8", code="003b3724"),
                  AI_selected_category=selected,
                  data_spans=[dict(address=f"{a:08x}", bytes=n, raw_hex=read(a, n).hex(), boot_equal=True) for a, n in data_spans],
                  spans=spans, no_runtime_or_mutation=True, no_visual_acceptance=True,
                  rejected_initial_tag=dict(tag="80fe78de", reason="expression component, not AI runtime; no supplier proof derived from it"))
    with (args.output_dir / "native-source054.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(status=result["status"], spans=len(spans), native_bytes=sum(s["bytes"] for s in spans), state_method="003b3724→003b8fec")))


if __name__ == "__main__":
    main()
