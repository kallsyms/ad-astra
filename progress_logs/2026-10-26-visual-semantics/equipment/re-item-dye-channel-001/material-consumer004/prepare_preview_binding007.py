#!/usr/bin/env python3
"""Close the exact source0/060b→preview1 edge without naming its scalar."""

import hashlib
import json
from pathlib import Path

from resolve_bap7b_descriptors import ElfImageClient


def main():
    own = Path(__file__).resolve().parent
    root = own.parents[4]
    source_path = root / "progress_logs/2026-10-26-visual-semantics/infrastructure/rahool-source0-screen-getters012.json"
    source = json.loads(source_path.read_bytes())
    authored_path = own / "preview-named-source006.json"
    authored = json.loads(authored_path.read_bytes())
    elf_path = root / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    expected_elf = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    with elf_path.open("rb") as stream:
        assert hashlib.file_digest(stream, "sha256").hexdigest() == expected_elf
    client = ElfImageClient(elf_path, 0x10000)

    def raw(address, size):
        return b"".join(client.read("read32", a).to_bytes(4, "big")
                        for a in range(address, address + size, 4))

    for span in source["native_spans"]:
        data = raw(int(span["address"], 16), span["bytes"])
        assert data.hex() == span["raw_hex"]
        assert hashlib.sha256(data).hexdigest() == span["sha256"]
    getter = next(item for item in source["getters"] if item["packed_code"] == "0x60b")
    assert getter["getter_OPD"] == "01863f40" and getter["member_method"] == "0xe988e4"
    assert client.read("read32", 0x01863F40) == 0x00E9AB30
    assert client.read("read32", 0x0189F690) == 0x01863AF8
    assert client.read("read32", 0x01863AF8) == 0x00E988E4
    assert client.read("read32", 0x013F2B60) == 0x01869640
    assert client.read("read32", 0x01869640) == 0x00793CA0
    assert raw(0x018A85F0, 8).hex() == "0186968800000000"
    assert client.read("read32", 0x01869688) == 0x00F08A30
    assert raw(0x00F08A30, 8).hex() == "908300984e800020"
    assert raw(0x018A85F8, 8).hex() == "0186969800000000"
    assert client.read("read32", 0x01869698) == 0x00F08A38
    spans = []
    for name, address, size in [
        ("preview_setter_vtable_slot", 0x013F2B60, 4),
        ("preview_setter_OPD", 0x01869640, 8),
        ("preview_setter_dispatch", 0x00793CA0, 0x3C),
        ("preview_scope_zero_delegate", 0x00F08980, 0x24),
        ("property1_and_property2_branch_selection", 0x00F07CE8, 0xAC),
        ("property1_conversion_and_member_dispatch", 0x00F07C28, 0xC0),
        ("argument_zero_scalar_access", 0x00F0615C, 0x8C),
        ("signed_byte_variant_conversion", 0x00EA3B6C, 0x94),
        ("source_word_variant_construction", 0x00E960AC, 0xBC),
        ("property1_member_record", 0x018A85F0, 8),
        ("property1_member_OPD", 0x01869688, 8),
        ("property1_store_word98", 0x00F08A30, 8),
        ("separate_property2_object_setter_dispatch", 0x00F07B30, 0xF8),
        ("property2_member_record", 0x018A85F8, 8),
        ("property2_member_OPD", 0x01869698, 8),
        ("property2_typed_provider_setter", 0x00F08A38, 0x58),
    ]:
        data = raw(address, size)
        spans.append({"name": name, "address": f"{address:08x}", "bytes": size,
                      "hex": data.hex(), "sha256": hashlib.sha256(data).hexdigest()})
    bindings = [{"program": program["tag"], "program_sha256": program["sha256"],
                 "preview_name": "2dbb28ac", "preview_uid": "5c3d6b4e5b48dce2",
                 "destination_component_id": program["preview_binding_component_id"],
                 "binding": program["source0_preview_binding"],
                 "raw32": program["source0_preview_binding_raw32"]}
                for program in authored["authored_programs"]]
    result = {
        "date": "2026-11-01", "status": "qualified_scalar_property_edge_not_provider_assignment",
        "source_elf_sha256": expected_elf,
        "source_patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "authored_source": "preview-named-source006.json",
        "authored_source_sha256": hashlib.sha256(authored_path.read_bytes()).hexdigest(),
        "exact_bindings": bindings,
        "source0_getter": {
            "prerequisite": "Source0 must be the qualified screen context. This is static binding qualification, not an observed loaded-program invocation.",
            "prior_receipt": str(source_path.relative_to(root)),
            "prior_receipt_sha256": hashlib.sha256(source_path.read_bytes()).hexdigest(),
            "all_prior_native_spans_independently_rechecked": len(source["native_spans"]),
            "scope": "Screen own scope01c60630, depth3; physical row11 is0189faf8.",
            "path": "060b→getterOPD01863f40→00e9ab30→member0189f690/OPD01863af8→00e988e4",
            "operation": "Copies screen+19c word and wraps it through00e960ac. No object/provider pointer is returned."
        },
        "destination_property1": {
            "path": "Preview vtable013f2b40+20→OPD01869640→00793ca0→00f08980→00f07ce8 with local base0.",
            "branch": "Packed property1 selects00f07c28; argument0 and empty suffix qualify the scalar path. This branch returns through00f08978 rather than falling into property2.",
            "conversion": "00ea3b6c produces one byte;00f07c28 loads it and extsb promotes it before member dispatch. Its generic word-variant branch accepts0..7 or−1; no gameplay enum names are assigned.",
            "member": "Record018a85f0=[OPD01869688,adjustment0]→00f08a30 stores r4 at preview+98.",
            "supported_role": "A signed-byte-converted word-backed scalar selector at preview+98; semantic name remains unknown."
        },
        "distinct_provider_property2": {
            "branch": "Property2 selects00f07b30; its member record018a85f8=[OPD01869698,adjustment0]→00f08a38.",
            "operation": "00f08a38 requires metadata ancestry018e6c70 and stores the accepted object at preview+94, or clears it forNULL.",
            "conclusion": "The source0/060b→preview1 binding does not assign the typed provider at+94."
        },
        "boundary": "Stop this source0 edge: scalar route is qualified. Actual provider assignment/creation and selected-armor/material receiver still need a different concrete source edge or the deferred owner-guarded named snapshot.",
        "limits": ["No live binding/getter/setter invocation or accepted visual result.",
                   "No invented player-index, viewport, material-region or rank semantics for+98.",
                   "No provider population, selected armor or final material association inferred from this binding.",
                   "No new boot/controller/read, production change, inventory status, alias or ledger promotion."],
        "raw_native_spans": spans
    }
    output = own / "source0-preview-scalar007.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(output, hashlib.sha256(output.read_bytes()).hexdigest())


if __name__ == "__main__":
    main()
