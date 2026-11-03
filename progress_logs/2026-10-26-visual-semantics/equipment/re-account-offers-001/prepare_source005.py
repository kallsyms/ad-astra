#!/usr/bin/env python3
"""Qualify the finite account-offer to conditional promotion-descriptor edge."""

import hashlib
import json
from pathlib import Path
import struct

from client_error_catalog import decode_bank
from package_director_groups import source_flags
from resolve_bap7b_descriptors import ElfImageClient


ROOT = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
TAGS = ROOT / ".d1/encounter-research-20261007/tags"


def word(data, offset):
    return struct.unpack_from(">I", data, offset)[0]


def verified_tag(name, expected):
    data = next(TAGS.glob(name + "_*.bin")).read_bytes()
    assert hashlib.sha256(data).hexdigest() == expected
    return data


def main():
    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    with elf.open("rb") as stream:
        elf_sha = hashlib.file_digest(stream, "sha256").hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    client = ElfImageClient(elf, 0x10000)
    spans = []
    for name, address, size in [
        ("account_offer_source_merge", 0x00C5B11C, 0x9C),
        ("runtime_true_comparison", 0x00C5BE74, 0x18),
        ("conditional_descriptor_selector", 0x00C5C780, 0xF0),
        ("matching_condition_descriptor", 0x0046BA10, 0xD8),
        ("global_requirement_accessor", 0x002A33E8, 0xDC),
        ("requirement_wrapper_constructor", 0x0046A434, 0xEC),
        ("requirement_descriptor_fetch", 0x0046A5C4, 0xC0),
        ("two_requirement_wrapper_types", 0x0046A684, 0x80),
        ("requirement_failure_companion", 0x0046D7DC, 0x190),
        ("director_selected_failure_queue", 0x0079C3B0, 0xC4),
        ("generic_director_conditional_popup", 0x007A33EC, 0x154),
        ("conditional_popup_record_copy", 0x007528D8, 0xFC),
        ("descriptor_queue_entry", 0x00753430, 0x64),
        ("wrapper_identity_vtable_slot", 0x013E9A2C, 4),
        ("wrapper_second_list_vtable_slot", 0x013E9A4C, 4),
        ("wrapper_identity_opd", 0x01858A20, 8),
        ("wrapper_second_list_opd", 0x01858A30, 8),
        ("wrapper_identity", 0x00D99014, 8),
    ]:
        raw = b"".join(client.read("read32", a).to_bytes(4, "big")
                       for a in range(address, address + size, 4))
        spans.append(dict(name=name, start=f"{address:08x}", bytes=size,
                          sha256=hashlib.sha256(raw).hexdigest(), hex=raw.hex()))

    source_sha = "c94b217f8b694a821863a0bfb18df2889437d2621bc225627d92c6470eb32a95"
    source = verified_tag("80a5f249", source_sha)
    flags = source_flags(source)
    mappings = []
    for runtime, slot in ((0xA6E, 221), (0x138B, 248)):
        row = flags[runtime]
        assert (row["scope"], row["slot"]) == ("account_offer", slot)
        start = 0x49D0 + slot * 8
        mappings.append(dict(runtime=f"{runtime:04x}", **row,
                             source_row_raw8=source[start:start + 8].hex()))

    group_sha = "58ce58d9a7f4ff6e531cb7b6ec06097d6f5c8640cbf5beed0adbbeb1160e54cb"
    group = verified_tag("80a5f256", group_sha)
    assert len(group) == word(group, 0) == 144 and word(group, 4) == 2
    children = []
    for index in range(2):
        offset = 0x20 + index * 12
        count, relative, target = struct.unpack_from(">III", group, offset)
        expression = offset + 4 + relative
        assert word(group, expression) == count
        assert word(group, expression + 4) == 0x80801776
        steps = [(group[expression + 16 + j * 8], word(group, expression + 20 + j * 8))
                 for j in range(count)]
        assert steps == [(1, (0xA6E, 0x138B)[index]), (2, 0)]
        children.append(dict(index=index, record_offset=f"{offset:x}",
                             tag=f"{target:08x}", expression_steps=steps))

    global_sha = "cf85c5f7e09e25f6d975d7b4df2e48337c27fd60780dd771febe8fa9394952d6"
    global_row = verified_tag("80a5f219", global_sha)
    assert word(global_row, 0x24) == 25
    start = 0x24 + 20 + word(global_row, 0x28)
    parents = []
    for pair in range(25):
        for bank in range(2):
            header = start + pair * 16 + bank * 8
            count, relative = struct.unpack_from(">II", global_row, header)
            data = header + 20 + relative
            assert data + count * 20 <= len(global_row)
            for index in range(count):
                offset = data + index * 20
                if word(global_row, offset + 16) == 0x80A5F256:
                    parents.append(dict(pair_index=pair, list_bank=bank, entry_index=index,
                                        file_offset=f"{offset:x}",
                                        raw20=global_row[offset:offset + 20].hex()))
    assert len(parents) == 30

    descriptors = json.loads((OWN / "childrefs005.json").read_bytes())
    banks = ROOT / ".d1/runlogs/client-error-catalog-20260914/string-banks"
    bank = (banks / "80a5e978_container.bin").read_bytes()
    english = (banks / "80a621b1_english.bin").read_bytes()
    texts = decode_bank(bank, english)
    fresh = json.loads((OWN / "qualified-extraction005.json").read_bytes())
    assert hashlib.sha256(english).hexdigest() == next(
        r["sha256"] for r in fresh["outputs"] if "80a621b1" in r["path"])
    for row in descriptors:
        raw = bytes.fromhex(row["hex"])
        assert len(raw) == 40 and hashlib.sha256(raw).hexdigest() == row["sha256"]
        assert word(raw, 0x14) == 0x80A5E978
        row["text_fields"] = {
            f"{offset:x}": dict(hash=f"{word(raw, offset):08x}", text=texts.get(word(raw, offset)))
            for offset in (0x18, 0x1C, 0x20, 0x24)
        }
        assert row["text_fields"]["1c"]["text"] == "The Taken King"

    result = {
        "date": "2026-10-31",
        "source_field": dict(owner="AccountInvestmentState", name="Offers", owner_row=137,
                             source_id="sym_325c2188a7430c19254dc0ff"),
        "status": "Source-qualified prerequisite failure descriptors and UI queue; no actual eligible UI invocation or acceptance proposed.",
        "source_elf_sha256": elf_sha,
        "source_patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "source_mapping": dict(tag="80a5f249", sha256=source_sha, count=253, entries=mappings),
        "conditional_group": dict(tag="80a5f256", sha256=group_sha, raw144=group.hex(), children=children),
        "conditional_cases_source_only": [
            dict(wire221=3, wire248=2, decoded221=2, decoded248=1, selected="80a5e24e"),
            dict(wire221=3, wire248=3, decoded221=2, decoded248=2, selected="ffffffff"),
            dict(wire221=2, wire248=3, decoded221=1, decoded248=2, selected="80a5e24b"),
        ],
        "descriptors": descriptors,
        "bank": dict(container="80a5e978", container_sha256=hashlib.sha256(bank).hexdigest(),
                     english="80a621b1", english_sha256=hashlib.sha256(english).hexdigest(),
                     decoder="tools/client_error_catalog.py::decode_bank"),
        "parent_references": dict(tag="80a5f219", sha256=global_sha, field_offset="24",
                                  type="808036d8", pair_count=25, pair_stride=16,
                                  nested_type="80803aaf", nested_entry_stride=20,
                                  failure_companion_offset="10", references=parents),
        "native_edges": [
            "Account source3 copies account+4f80 decoded statuses to merged runtime slots;00c5be74 tests decoded2 (wire3) as true.",
            "00c5c780 resolves a conditional-resource tag, walks12B children in order, evaluates via00c5cfd0 and returns the first matching child tag orFFFFFFFF.",
            "0046a434 gets80a5f219+4 through002a33e8 and stores returned+20=file+24 as its25-pair source. Derived wrapper callbacks return the first list or add8 for the second list.",
            "0046a5c4 fetches a20B prerequisite entry's companion at entry+10 and invokes00c5c780. Its load+24 is relative to the array-header-adjusted base, not entry+24.",
            "0046d7dc iterates the two wrapper types; after a failed requirement expression it invokes0046a5c4 and returns a nonempty companion descriptor.",
            "0079c3c0 invokes0046d7dc for the current signed-short activity selector. A returned descriptor is submitted to00753430 at0079c458; successful queueing stores the descriptor at caller+348.",
            "Separately, generic Director conditional-popup route007a345c uses0046ba10/00c5c780, resolves its descriptor, calls007528d8, then builds CUI through00752a14. This exact route's input list being80a5f256 is not yet joined.",
            "007528d8 reads descriptor+10 reference,+14 string bank,+18/+1c/+20 text hashes,+24 auxiliary value and stores bank/hash pairs in output+848..86c. Descriptor+4/+8/+c are unnamed here.",
        ],
        "next_finite_step": "Use a normal eligible Director selection and read the actual current selector/prerequisite pair/failed entry/selected descriptor. A source-qualified soleOffers248 wire3→2→3 contrast must hold221wire3 and all other account/character history, activity and identity companions. Capture native account+4f80/source248 and actual queued descriptor/UI; do not test a missing/wrong node.",
        "limits": [
            "Cached offers are not original platform purchase/license authority; no entitlement claim.",
            "No live invocation, snapshot, controller, GPU, server or DB change occurred. No field status promoted.",
            "Exact eligible activity selector and prerequisite pair still need an owned runtime join before a sensitive trial.",
            "Both descriptors share localized expansion text; different selection does not imply different title text.",
            "Sep17 individual offer/history trials had mismatched self identity; no necessity or no-effect result is reused.",
            "Optional timestamp is not read in this merge/check path; no global refresh/expiry assertion.",
        ],
        "raw_native_spans": spans,
        "extraction_receipts": ["extraction005.json", "qualified-extraction005.json"],
    }
    output = OWN / "source-recipient005.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(output.relative_to(ROOT)),
                          sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
                          native_spans=len(spans), native_bytes=sum(x["bytes"] for x in spans),
                          parent_references=len(parents))))


if __name__ == "__main__":
    main()
