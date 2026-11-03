#!/usr/bin/env python3
"""Reuse104 and seal only the additional normal-creator qualification spans."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "lifetime-source106"))
from seal_source106 import image, digest

SPANS = [
    ("mapped_native_slot_state", 0x33502C, 0x3350A4),
    ("normal_creator_primary6_guard", 0x334D70, 0x334E14),
    ("normal_creator_dispatch", 0x334FF4, 0x33502C),
    ("initialized_manager_root", 0x3401F0, 0x340210),
    ("external_controller2_bank", 0x349ADC, 0x349B50),
    ("creation_modes8_10", 0x3542CC, 0x3543D0),
    ("Mode_byte_producer_diagnostic_only", 0x3522DC, 0x352308),
]


def immediate(word):
    value = word & 0xFFFF
    return value - 0x10000 if value & 0x8000 else value


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--canonical", type=Path, required=True)
    parser.add_argument("--boot", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert digest(args.canonical) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert digest(args.boot) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    canonical, boot = image(args.canonical), image(args.boot)
    prior_path = HERE.parent / "world-member-ready104/source-proof104.json"
    prior = json.loads(prior_path.read_text())
    guard = {int(row["address"], 16): int(row["word"], 16) for row in prior["guard_words"]}
    for address, expected in guard.items():
        assert int.from_bytes(canonical(address, address + 4)[0], "big") == expected
        assert canonical(address, address + 4)[0] == boot(address, address + 4)[0]
    spans = []
    for role, first, stop in SPANS:
        raw, offset, flags = canonical(first, stop)
        assert raw == boot(first, stop)[0]
        spans.append(dict(role=role, first=f"{first:08x}", stop_exclusive=f"{stop:08x}",
                          file_offset=offset, pt_load_flags=flags,
                          sha256=hashlib.sha256(raw).hexdigest(), raw_hex=raw.hex()))
        for address in (first, first + 4, stop - 4):
            guard[address] = int.from_bytes(canonical(address, address + 4)[0], "big")

    def word(address):
        return int.from_bytes(canonical(address, address + 4)[0], "big")

    signed_addresses = []
    for first, load, expected in [(0x335058, 0x335068, 0x01ABC79C),
                                   (0x349ADC, 0x349AEC, 0x01ABCA14),
                                   (0x3401F0, 0x3401F8, 0x01ABC898)]:
        assert word(first) >> 26 == 15
        address = ((immediate(word(first)) << 16) + immediate(word(load))) & 0xFFFFFFFF
        assert address == expected
        signed_addresses.append(dict(lis=f"{first:08x}", instruction=f"{load:08x}",
                                     signed_displacement=immediate(word(load)), effective=f"{address:08x}"))
        guard[first], guard[load] = word(first), word(load)
    assert immediate(word(0x3401FC)) == 12 and 0x01ABC898 + 12 == 0x01ABC8A4
    guard[0x3401FC] = word(0x3401FC)
    repo = HERE.parents[3]
    dependencies = {"read_ready104.py": digest(HERE.parent / "world-member-ready104/read_ready104.py")}
    dependencies.update({"tools/" + name: digest(repo / "tools" / name)
                         for name in ("rpcs3ctl.py", "rpcs3_assist_probe.py", "rpcs3_transition_state.py")})
    value = dict(status="source-only one-acquisition qualifier; no runtime or Ready grade",
                 source104=dict(path="world-member-ready104/source-proof104.json", sha256=digest(prior_path)),
                 canonical_sha256=digest(args.canonical), boot_sha256=digest(args.boot),
                 patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
                 new_spans=spans, signed_effective_addresses=signed_addresses,
                 guard_words=[dict(address=f"{address:08x}", word=f"{value:08x}")
                              for address, value in sorted(guard.items())],
                 dependencies=dependencies,
                 numeric_scope="Mapped indices0..3 and external modes0..10 are conservative reader domains, not native complete-domain claims. The native primary6/target-1 and modes8/10 predicates remain separate from C15State and Peer.Role.",
                 Mode_limit="Reference+0d bytes are optional numeric diagnostics only. The unrelated external controller mode+8468 is not WorldReference.Mode55. No new Mode recipient or semantic name is proved.")
    with args.output.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(spans=len(spans), guard_words=len(guard), sha256=digest(args.output))))


if __name__ == "__main__":
    main()
