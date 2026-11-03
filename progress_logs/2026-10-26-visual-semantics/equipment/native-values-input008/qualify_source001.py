#!/usr/bin/env python3
"""Qualify one existing selected-character scalar input without runtime access."""
from dataclasses import asdict
import gzip
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_selected_account_state_rows import ElfLookup
from elf_ppc_refs import parse_sections
from offline_schema_record import NativeSchemaReader
from package_director_groups import expression
from package_sensor_catalog import array
from resolve_bap7b_descriptors import ElfImageClient


def sha(data):
    return hashlib.sha256(data).hexdigest()


def pin(path):
    data = (REPO / path).read_bytes()
    return dict(path=path, bytes=len(data), sha256=sha(data))


elf_path = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
elf = elf_path.read_bytes()
assert sha(elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
lookup = ElfLookup(elf, tuple(parse_sections(elf)))


def span(label, start, stop, meaning):
    offset = lookup.offset_for_va(start)
    end = lookup.offset_for_va(stop - 1)
    assert offset is not None and end == offset + stop - start - 1
    data = elf[offset:end + 1]
    return dict(label=label, start=f"{start:08x}", stop=f"{stop:08x}",
                file_offset=offset, sha256=sha(data), hex=data.hex(), meaning=meaning)


spans = [
    span("source7_dispatch", 0x013c2edc, 0x013c2ee0,
         "Source dispatch index7 targets00c5b2d8; not a raw ELF offset."),
    span("source7_entry", 0x00c5b2d8, 0x00c5b300,
         "Selected-character source null guard and history table; falls through to scalar loop."),
    span("source7_scalar_loop", 0x00c5b350, 0x00c5b3c8,
         "Investment getter+158 supplies mapping; source+5800 values enter temporary presence/value pairs at+2000/+2004 with stride8."),
    span("compact_runtime_scalars", 0x00c5bd44, 0x00c5bdd4,
         "Zero output; copy present temporary scalar pairs into compact output+2000+4*runtime. Temporary and evaluated layouts are distinct."),
    span("evaluator_scalar_base", 0x00c5cc08, 0x00c5cc10,
         "Evaluator retains input+2000 as scalar lookup base."),
    span("evaluator_opcode10_and_constant11", 0x00c5cc8c, 0x00c5ccf8,
         "Opcode10 sign-extends low16 operand and calls00c5c014; opcode11 pushes full32 constant."),
    span("compact_scalar_lookup", 0x00c5c014, 0x00c5c03c,
         "Bounded runtime<2048; load32 at scalar base+4*runtime, default0 outside domain."),
    span("opcode8_dispatch", 0x013c3254, 0x013c3258,
         "Opcode8 dispatches to00c5ce28 equality."),
    span("opcode8_equality", 0x00c5ce28, 0x00c5ce44,
         "Compare two full32 stack values, replace with equality Boolean."),
    span("vendor_event_forward_selection", 0x00c5f1b8, 0x00c5f298,
         "Vendor+24 count/+28 relative event array, stride20; evaluate each event condition and select first eligible index. Separate from action conditions."),
]
assert lookup.read_u32(0x013c2edc) == 0x00c5b2d8
assert lookup.read_u32(0x013c3254) == 0x00c5ce28

native = NativeSchemaReader(ElfImageClient(elf_path, 0x10000))
fields, _ = native.layout(0x80801714)
field = fields[12]
children, layout = native.layout(field.nested_handle)
assert field.object_offset == 0x5800 and field.nested_handle == 0x80805bc7
assert field.has_presence and layout.capacity == 1024 and layout.child_stride == 4
assert len(children) == 1 and not children[0].has_presence
assert children[0].bit_width == 32 and children[0].aux0 == 0x80000000

scalar_path = ".d1/chalice-director-binding-20261009-cyclops/selected/80a5f24b_ref-808019f0_type-10_subtype-00.bin"
scalar = (REPO / scalar_path).read_bytes()
assert sha(scalar) == "44be30485054a1dc13979df903bf774014444dc4d5b3830e0100e3834e050332"
rows = array(scalar, 12, 0x80801a25, 8)
assert len(rows) == 121 and rows[25] == 0x208
assert scalar[rows[25]:rows[25] + 8].hex() == "c1ce873501b10000"

context_path = "captures/ps3/analysis/20261016-unlock-expression-contexts/contexts.json.gz"
contexts = json.loads(gzip.decompress((REPO / context_path).read_bytes()))
context = next(x for x in contexts["contexts"] if x["id"] == "vendor:80a633ba:event:0")
code = contexts["expressions"][context["expression"]]
assert context["expression"] == "3d5e5e697552c73bf924fbb34d3e74f11fab8a8b8c9bcfeda65f897772b9dfed"
vendor_path = ".d1/automatic-quest-vendor-20261014-sol/tags/80a633ba_ref-8080171c_type-10_subtype-00.bin"
vendor = (REPO / vendor_path).read_bytes()
expected_vendor = next(x["sha256"] for x in contexts["inputs"] if x.get("tag") == "80a633ba")
assert sha(vendor) == expected_vendor
events = array(vendor, 0x24, 0x80801977, 20)
assert events[0] == context["expression_field_offset"] == 55616
parsed = expression(vendor, events[0], {}, {})
actual_code = [[x["opcode"], int(x["operand"], 16)] for x in parsed]
assert actual_code == code["steps"]
mapping = next(x for x in contexts["scalars"] if x["runtime_id"] == 433)
unmapped_companion = next(x for x in contexts["scalars"] if x["runtime_id"] == 435)
assert mapping["source"]["slot"] == 25 and unmapped_companion["source"] is None

current_paths = [
    "v2/internal/bap/resource_state.go", "v2/internal/bap/projector.go",
    "v2/internal/bap/quest_inventory.go", "v2/internal/db/quest_native_values.go",
    "v2/internal/investment/native_values.go", "v2/internal/investment/quest_native_sources.go",
    "v2/internal/investment/quest_native_sources.json",
    "v2/internal/investment/quest_progression_policies.json",
]
out = dict(
    status="finite_source_and_existing_capture_association_only",
    case_id="equipment::sym_fdb6418ec29dbf48baa1301c",
    owner_pointer="equipment/inventory.json#/declarations/123",
    canonical_ELF_sha256=sha(elf), mapper="tools/analyze_selected_account_state_rows.py:ElfLookup.offset_for_va",
    spans=spans, native_field12=asdict(field), native_array=asdict(layout),
    scalar_table=dict(tag="80a5f24b", bytes=len(scalar), sha256=sha(scalar),
                      character_count=len(rows), source_slot=25, file_offset=rows[25],
                      row_hex=scalar[rows[25]:rows[25] + 8].hex(), runtime_id=433,
                      public_hash="c1ce8735"),
    vendor=dict(tag="80a633ba", sha256=sha(vendor), context=context, expression=code),
    runtime433=mapping, runtime435=unmapped_companion,
    current_pins=[pin(p) for p in current_paths],
    retained_context=pin(context_path),
    limits=["Only source25/runtime433 and Xander event0 reused; no general1024 or other consumer meaning.",
            "Runtime435 source remains unknown; flag5931 is a distinct companion namespace.",
            "007 changes quest/items/references/history/rewards together; no isolated scalar causality or native cache readback.",
            "Temporary interleaved presence/value state is compacted before the evaluator reads its scalar array."])
destination = Path(__file__).with_name("source-proof001.json")
destination.write_text(json.dumps(out, indent=2) + "\n")
print(json.dumps(dict(output=str(destination.relative_to(REPO)), sha256=sha(destination.read_bytes()), spans=len(spans))))
