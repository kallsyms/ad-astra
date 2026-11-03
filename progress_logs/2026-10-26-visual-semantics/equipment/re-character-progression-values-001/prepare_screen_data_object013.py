#!/usr/bin/env python3
"""Retain the finite common-screen data-object edge; no runtime access."""

import hashlib
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from resolve_bap7b_descriptors import ElfImageClient


def main():
    elf_path = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    expected = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    actual = hashlib.sha256(elf_path.read_bytes()).hexdigest()
    if actual != expected:
        raise RuntimeError("canonical ELF identity changed")
    elf = ElfImageClient(elf_path, 0x10000)

    def read(address, size):
        return b"".join(
            elf.read("read32", pos).to_bytes(4, "big")
            for pos in range(address, address + size, 4)
        )

    span_specs = [
        ("screen constructor metadata and base call", 0x759250, 0x80),
        ("intermediate base constructor", 0x7526F0, 0x44),
        ("base constructor, zero data object and property-code resolution", 0x763138, 0xEC),
        ("special data-object property UID", 0x761580, 8),
        ("packed property-code static initial value, not a runtime read", 0x18A0A88, 4),
        ("special getter", 0x764AB0, 0xF8),
        ("special setter", 0x764BA8, 0xC4),
        ("screen and base update vtable slots", 0x13EF5A0, 4),
        ("base update vtable slot", 0x13EF810, 4),
        ("screen update OPD", 0x1863978, 8),
        ("base update OPD", 0x18643B0, 8),
        ("screen update complete direct body", 0x75D1C8, 0x7AC),
        ("base update complete direct body", 0x76416C, 0x214),
        ("base update's direct property/animation helper", 0x763938, 0x834),
        ("screen allocation tail calls", 0x7595C4, 0x2C),
        ("allocation's channel initialization callee", 0x7614A4, 0xDC),
        ("allocation's scalar/channel reset callee", 0x758DA8, 0x1C4),
    ]
    spans = []
    for role, address, size in span_specs:
        raw = read(address, size)
        spans.append({"role": role, "address": f"{address:08x}", "bytes": size,
                      "raw_hex": raw.hex(), "sha256": hashlib.sha256(raw).hexdigest()})

    result = {
        "id": "rahool-screen-data-object-source013",
        "status": "bounded_source_edge_closed_supplier_not_identified",
        "existing_case": "equipment::sym_8d3165d6550d4f47ecfa3957",
        "date": "2026-11-01",
        "ELF": {"path": ".d1/ps3-capture/EBOOT.1.24.ca.elf", "sha256": actual,
                "patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json"},
        "scope": "Only the already-qualified common screen and its immediate constructor, special data-object accessors and update chain. No new program/component corpus, heap search, native read, call, write, field projection or boot.",
        "typed_screen": {"metadata": "018e62b0", "UID": "0000000093cf0d52", "vtable": "013ef568"},
        "constructor": {
            "chain": ["00759250", "007526f0", "00763138"],
            "data_object_zero": "007631bc stores r29=0 to object+88.",
            "property_resolution": "007631d4 loads UID51b5ee76a2571164 from00761580; 007631d8 calls00754c9c and007631e8 stores its resolved packed code at018a0a88.",
            "packed_code_limit": "ELF018a0a88 initially containsFFFFFFFF; the constructor overwrites it. This static initial value is not the live packed property code."
        },
        "getter": "00764ab0 matches the resolved property and requires nonnull object+88 and argument0. With no remaining path it emits that existing object through00e9f038; with a remaining path it delegates to the object's virtual+1c. Other cases use00754a88 reflection. It does not identify the object's type or install it.",
        "setter": "00764ba8 also requires the already-nonnull object+88, argument0 and a nonempty remaining path. It delegates to the object's virtual+20 and notifies0076af14 with mask1000 only on success. It does not assign object+88. Other cases use00754b58 reflection.",
        "update": {
            "screen": "013ef568+38 -> OPD01863978 ->0075d1c8; calls0076416c at0075d5b4.",
            "base": "013ef7d8+38 -> OPD018643b0 ->0076416c; resolves typed member+74 and invokes00763938 at00764204.",
            "bounded_direct_member_result": "No instruction in the retained complete direct bodies0075d1c8..0075d973,0076416c..0076437f or immediate helper00763938..0076416b uses displacement+88. This is a direct-body result only; it is not a claim about effects of all their callees.",
            "allocation_limit": "00759520 calls constructor00759250, channel allocation007614a4 and scalar/channel reset00758da8. These observed calls do not establish a rank-model assignment."
        },
        "remaining_dependency": "The actual assignment/initializer or owner supplying this screen's +88 object, and the actual E95 rank-model ->5d25 receiver binding for Reputation Details, remain unidentified. Earlier runtime001/002 did not capture +88 or the live compiled-program/context link. No null/unused/absent-model conclusion is made.",
        "preserved_limits": [
            "Root220 Values contrast remains inconclusive; no visual or name-role acceptance is added.",
            "Source0 060b/061d/0625 direct bindings remain scalar/Boolean screen properties from infrastructure/rahool-source0-screen-getters012.json.",
            "c8 remains the separately corrected player-select event pipe; no repeated c8/Values probe is justified.",
            "E95 factory/registration and typed getter capability do not prove an active screen supplier.",
            "No change to inventory rows, source names, ledger, current serving source or runtime ownership."
        ],
        "prior_proofs": [
            "infrastructure/rahool-source0-screen-getters012.json",
            "equipment/re-character-progression-values-001/widget-native-numerical-exposure-followup009.json",
            "equipment/re-character-progression-values-001/widget-native-exposure009-member-addendum001.json",
            "equipment/re-character-progression-values-001/widget-native-attachment-meaning-source011.json"
        ],
        "native_spans": spans,
        "checks": {"canonical_ELF_sha256": "pass", "selected_raw_spans": len(spans),
                   "source_only": True, "runtime_actions": 0}
    }
    output = Path(__file__).with_name("rahool-screen-data-object-source013.json")
    if output.exists():
        raise RuntimeError("refusing to replace an existing receipt")
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(output.relative_to(ROOT)), "sha256": hashlib.sha256(output.read_bytes()).hexdigest(), "bytes": output.stat().st_size}))


if __name__ == "__main__":
    main()
