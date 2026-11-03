#!/usr/bin/env python3
"""Seal only the finite Source120/local-user/map/contact contract spans."""
import argparse
import hashlib
import json
from pathlib import Path
import struct

SPANS = [
    ("F16_authority_cache_and_request_callback", 0xC0F740, 0xC0F998),
    ("Source_pending_setter", 0x39BFD0, 0x39C068),
    ("Source_update_membership_and_request", 0x39BCE8, 0x39BFCC),
    ("reference_mode_and_resolver", 0x2106C0, 0x21074C),
    ("current_context_and_common_kind_slot", 0x155C50, 0x155D1C),
    ("reference_key_triplet_and_common_kind_slot", 0xE23548, 0xE2372C),
    ("Source_resolve_physical_and_compare", 0x217760, 0x21785C),
    ("same_volume_comparison_adapter", 0x1596D4, 0x15975C),
    ("physical_contact_comparison", 0x156460, 0x1564F4),
    ("owned_candidate_key", 0x1B3DDC, 0x1B3E9C),
    ("contact_adapter", 0x1C0A8C, 0x1C0AC8),
    ("contact_short_index_conversion", 0x1C2D18, 0x1C2E18),
    ("common_F16_getter", 0xC07DE0, 0xC07E2C),
    ("native_current_map_wrapper", 0x14B560, 0x14B56C),
    ("native_current_map_getter", 0x14DCF4, 0x14DD28),
    ("packed_map_build_decode", 0x158D9C, 0x158DD8),
    ("request_queue_store", 0x35097C, 0x3509D8),
    ("later_request_gates", 0x3509FC, 0x350A88),
    ("manager_roots", 0x340230, 0x3402E0),
    ("queue_consumption", 0x35373C, 0x353788),
    ("requested_reference_hash_store", 0x3522D0, 0x3522EC),
    ("global_connection_predicate", 0x71ABA4, 0x71AC04),
    ("selected_local_unit", 0x13809C, 0x13810C),
    ("selected_user_virtual_getter", 0x12E764, 0x12E79C),
    ("selected_user_singleton_setter", 0x12FBE8, 0x12FBF4),
    ("selected_user_singleton_install", 0x2FB2D0, 0x2FB2E8),
    ("selected_user_vtable_init", 0x2FDA08, 0x2FDA34),
    ("selected_user_index_implementation", 0x2FBA10, 0x2FBA4C),
    ("first_local_user", 0x733618, 0x73367C),
    ("local_user_word", 0x733454, 0x73348C),
    ("player_index_to_allocated_handle", 0x136A3C, 0x136B20),
    ("player_allocation_bitmap", 0x1094F8, 0x109548),
    ("selector_vtable_slot", 0x13E7D88, 0x13E7D8C),
    ("selector_OPD", 0x1853EC8, 0x1853ED0),
]


def digest(path):
    value = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1 << 20), b""):
            value.update(block)
    return value.hexdigest()


def image(path):
    data = path.read_bytes()
    assert data[:6] == b"\x7fELF\x02\x02"
    phoff = struct.unpack_from(">Q", data, 32)[0]
    phsize, count = struct.unpack_from(">HH", data, 54)
    loads = []
    for index in range(count):
        kind, flags, offset, address, _, size, _, _ = struct.unpack_from(
            ">IIQQQQQQ", data, phoff + index * phsize)
        if kind == 1:
            loads.append((address, size, offset, flags))

    def read(first, stop):
        matches = [(offset + first - address, flags) for address, size, offset, flags in loads
                   if address <= first < stop <= address + size]
        assert len(matches) == 1, "span is not in exactly one file-backed PT_LOAD"
        offset, flags = matches[0]
        return data[offset:offset + stop - first], offset, flags
    return read


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--canonical", type=Path, required=True)
    parser.add_argument("--boot", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert digest(args.canonical) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert digest(args.boot) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    canonical, boot = image(args.canonical), image(args.boot)
    spans, guard = [], {}
    for role, first, stop in SPANS:
        raw, offset, flags = canonical(first, stop)
        loaded, boot_offset, boot_flags = boot(first, stop)
        assert raw == loaded and flags == boot_flags
        spans.append(dict(role=role, first=f"{first:08x}", stop_exclusive=f"{stop:08x}",
                          canonical_file_offset=offset, boot_file_offset=boot_offset,
                          pt_load_flags=flags, sha256=hashlib.sha256(raw).hexdigest(),
                          raw_hex=raw.hex()))
        for address in (first, first + 4 if stop - first > 4 else first, stop - 4):
            word = int.from_bytes(canonical(address, address + 4)[0], "big")
            guard[address] = word
    repo = Path(__file__).resolve().parents[4]
    actors = Path(__file__).resolve().parents[2] / "actors"
    tools = ["rpcs3ctl.py", "rpcs3_assist_probe.py", "rpcs3_transition_state.py"]
    readers = ["read_crota_volume_source.py", "read_crota_volume_membership.py", "read_lair_player_reference.py"]
    value = dict(status="source-only bounded legal tuple contract; no runtime or field grade",
                 canonical_sha256=digest(args.canonical), boot_sha256=digest(args.boot),
                 patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
                 spans=spans,
                 guard_words=[dict(address=f"{address:08x}", word=f"{word:08x}")
                              for address, word in sorted(guard.items())],
                 dependencies=dict(tools={name: digest(repo / "tools" / name) for name in tools},
                                   actors={name: digest(actors / name) for name in readers}),
                 constants=dict(interface_request_ref=dict(Registry=0x446CBBEE, Family=58, Index=7),
                                common_F16="24c67333:16:3", context_anchor_F33="f72adf7f:33:94"),
                 reasoning=[
                     "The exact Source217760 path resolves Family58 with mode1 and receiver+4 physical object, then calls156460. The retained volume reader uses the same comparison; family naming alone is not this join.",
                     "13809c selects a local-user Player row. The initialized singleton/vtable/OPD plus selected index, active bitmap, character, full Guardian/entity generation and native comparison key must all join.",
                     "14dcf4/158dbc derive actual map from native state+110c. A normalized same-map diagnostic reuses the current reference Hash, which35097c/35373c/3522dc carry to requested+134; it is not a phase/spawn-group hash.",
                     "A valid memberfalse enables the Source predicate; membertrue and null both skip it. Later request gates and fixed map/hash remain independent conditions. All previous qualified Crota volume observations were membertrue.",
                     "The proposed tuple is deliberately constructed from this established callee/resource/bounds/ownership contract. No historical exact F16 tuple, rendered displacement, actual publication or native request execution is asserted."
                 ])
    with args.output.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(spans=len(spans), guard_words=len(guard), output=str(args.output),
                          sha256=digest(args.output))))


if __name__ == "__main__":
    main()
