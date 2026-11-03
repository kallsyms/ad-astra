#!/usr/bin/env python3
"""Retain finite native source spans for the typed preview-source reader."""

import hashlib
import json
from pathlib import Path

from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path(__file__).resolve().parents[5]
OWN = Path(__file__).resolve().parent
ELF = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
ELF_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"


def main():
    with ELF.open("rb") as stream:
        assert hashlib.file_digest(stream, "sha256").hexdigest() == ELF_SHA
    client = ElfImageClient(ELF, 0x10000)
    tree_path = ROOT / "progress_logs/2026-10-26-visual-semantics/infrastructure/public-slots-contact-widget-typed-root-source004.json"
    tree = json.loads(tree_path.read_bytes())
    spans = []

    def retain(name, address, size):
        raw = b"".join(client.read("read32", a).to_bytes(4, "big")
                       for a in range(address, address + size, 4))
        spans.append(dict(name=name, start=f"{address:08x}", bytes=size,
                          sha256=hashlib.sha256(raw).hexdigest(), hex=raw.hex()))

    for span in tree["raw_source"][:6]:
        retain(span["name"], int(span["address"], 16), span["bytes"])
        assert spans[-1]["sha256"] == span["sha256"]
    for name, address, size in [
        ("preview_factory", 0x00F05A98, 0x48),
        ("preview_constructor", 0x00793890, 0x64),
        ("preview_base_bridge", 0x00750CF4, 0x20),
        ("provider_factory", 0x00F05668, 0x70),
        ("provider_base_constructor", 0x00876AB4, 0x48),
        ("typed_provider_setter", 0x00F08A38, 0x58),
        ("preview_update_entry", 0x0079438C, 0x38),
        ("provider_fifteen_word_copy", 0x007943C4, 0x6C),
        ("preview_source_offset", 0x00794440, 0x10),
        ("provider_output_address", 0x00794ADC, 0x2C),
        ("assembled_source_call", 0x00794B80, 0x0C),
        ("palette_builder_call", 0x00794BFC, 0x0C),
        ("queued_request_output_identifier", 0x00794EA0, 0x34),
        ("opaque_source_block_getter", 0x00F08A9C, 0x0C),
        ("preview_update_vtable_slot", 0x013F2B78, 4),
        ("preview_update_opd", 0x01869648, 8),
        ("preview_metadata_uid", 0x018E6C98, 8),
        ("provider_metadata_uid", 0x018E6C78, 8),
    ]:
        retain(name, address, size)
    assert client.read("read32", 0x013F2B78) == 0x01869648
    assert client.read("read32", 0x01869648) == 0x0079438C
    result = {
        "date": "2026-10-31",
        "scope": "Source-qualified typed preview component/provider; no actual runtime instance or final material receiver yet.",
        "source_elf_sha256": ELF_SHA,
        "source_patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "runtime_patch_manifest_separate": "progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
        "tree_source": str(tree_path.relative_to(ROOT)),
        "tree_source_sha256": hashlib.sha256(tree_path.read_bytes()).hexdigest(),
        "typed_roots": {
            "manager": "01b3a660", "ready_byte_offset": "880",
            "screen_heads": ["78", "a0"], "screen_node_offset": "360",
            "child_head_offset": "28", "child_node_offset": "20", "parent_offset": "1c",
            "preview": {"vtable": "013f2b40", "metadata": "018e6c90", "uid": "5c3d6b4e5b48dce2", "bytes": 296},
            "provider": {"widget_pointer_offset": "94", "vtable": "013f2ac0", "metadata": "018e6c70", "uid": "e3a8758d98969e0e", "bytes": 92},
            "payload": {"provider_pointer_offset": "54", "bytes": 72, "embedded_pointer_follows": 0},
        },
        "qualified_edges": [
            "Factory00f05a98 allocates0x128; ctor00793890 passes metadata018e6c90 to base00750cf4 and installs vtable013f2b40.",
            "Setter00f08a38 accepts metadata ancestry018e6c70 and stores provider at widget+94. Reader follows only the exact factory type013f2ac0/018e6c70, conservatively excluding derived types.",
            "Update0079438c follows provider+54 and copies15words payload+8..40 to widget+4c..84. The reader captures the full72B payload without interpreting embedded pointers.",
            "Widget+B8 is an opaque source block, passed to0046f4bc. Its assembled result goes to0071f46c at00794c04, the previously qualified palette-cache builder.",
            "Update takes payload+44 as an output address and, after0092a3c4 accepts a queued request, stores local stack+88 there. This is an opaque identifier, not a proven entity/resource handle.",
        ],
        "read_contract": {
            "maximum_screens": 32, "maximum_components": 2048, "maximum_depth": 32,
            "maximum_exact_candidates": 4, "maximum_guest_read_bytes_including_rechecks": 196608,
            "maximum_elapsed_seconds": 8, "read_operations": ["read32"],
            "guards": ["Exact PID/start ticks and PINE socket peer before/after", "NPUB31202,01.24,approved PPU UUID and running status", "All retained native spans equal before and after", "Ready byte/two list heads/backlinks/parent links/headers remain stable", "Exact candidate/provider object bytes and payload rechecked; discard races"],
            "writes_calls_inputs": [],
            "raw_output": "Private NAS/ignored evidence only; stdout exposes status/path/counts, never payload words.",
        },
        "limits": [
            "No live instance has been sampled. No absence/non-use conclusion follows from zero matches or a refused snapshot.",
            "Does not establish which widget is the selected armor preview or bind palette output to a final material instance.",
            "Widget+B8 and payload+44 remain opaque; no resource/entity handle lookup or global heap scan is authorized by this contract.",
            "Coordinate with identity's sole252 controller after ClanTag; no navigation or second controller for the read.",
        ],
        "raw_spans": spans,
    }
    output = OWN / "preview-root-source005.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(output.relative_to(ROOT)), "sha256": hashlib.sha256(output.read_bytes()).hexdigest(), "spans": len(spans), "bytes": sum(x["bytes"] for x in spans)}))


if __name__ == "__main__":
    main()
