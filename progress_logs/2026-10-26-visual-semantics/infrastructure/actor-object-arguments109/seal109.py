#!/usr/bin/env python3
"""Seal the exact argument revision/immediate registers and existing setters."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[1] / "environment/lifetime-source106"))
from seal_source106 import image, digest

SPANS = [
    ("owned_argument_consumer", 0x5BBEA4, 0x5BC0A4),
    ("channel0_setter", 0x5BA948, 0x5BAAF0),
    ("channel1_setter", 0x5BA7A0, 0x5BA948),
    ("channel_interpolation", 0x5BAAF0, 0x5BADE8),
    ("threshold_callbacks_then_inline_selectors", 0x5BADE8, 0x5BB07C),
    ("per_frame_channels_and_optional_motion_wrapper", 0x5BB07C, 0x5BB578),
    ("constructor_defaults", 0x5BA0A8, 0x5BA2D8),
]

ANCHORS = {
    0x5BBEF0: (0x38A00000, "li r5,0"),
    0x5BBEFC: (0x60B80000, "r24=0 initial per-channel immediate source"),
    0x5BBF48: (0x631B0000, "r27=r24=0 before channel0 Immediate comparison"),
    0x5BBF4C: (0x7C051800, "signed incoming channel0 Immediate vs stored"),
    0x5BBF50: (0x4181001C, "only greater reaches channel0 flag1/store"),
    0x5BBF6C: (0x3B600001, "channel0 immediate flag1"),
    0x5BBF70: (0x90B903E4, "store channel0 Immediate"),
    0x5BBF78: (0x7C041800, "signed channel0 Revision comparison"),
    0x5BBF7C: (0x40810038, "equal/lower skips channel0 setter"),
    0x5BBF8C: (0x63650000, "channel0 setter r5=r27"),
    0x5BBFB0: (0x3B600001, "shared any-change flag after accepted channel0 target"),
    0x5BBFB8: (0x631A0000, "channel1 r26 reset from still-zero r24"),
    0x5BBFBC: (0x7C1E1800, "signed own channel1 Immediate comparison"),
    0x5BBFC0: (0x40810010, "equal/lower skips channel1 flag assignment"),
    0x5BBFC8: (0x93D903EC, "store own channel1 Immediate"),
    0x5BBFCC: (0x637A0000, "channel1 flag r26=1 only on its own newer Immediate"),
    0x5BBFD4: (0x7C1F1800, "signed channel1 target Revision comparison"),
    0x5BBFD8: (0x40810038, "equal/lower skips channel1 setter"),
    0x5BBFE8: (0x63450000, "channel1 setter r5=r26, not shared r27"),
    0x5BC018: (0x40810010, "own channel2 Immediate equal/lower skips its flag"),
    0x5BC024: (0x63780000, "r24 becomes1 only on own newer channel2 Immediate"),
    0x5BC02C: (0x2C9B0000, "shared any-change flag retained in cr1 for notification"),
    0x5BC044: (0x63050000, "channel2 setter r5=r24"),
    0x5BC06C: (0x41860018, "no setter/any-change skips shared notification"),
    0x5BAE40: (0x80A300DC, "above-threshold callback handle relative to channel state"),
    0x5BAEB4: (0x887E00C0, "inline selector flag tested after optional callback"),
    0x5BAF5C: (0x80A30104, "below-threshold callback handle relative to channel state"),
    0x5BAFD0: (0x887E00C0, "below selector flag also independent of callback"),
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--canonical", type=Path, required=True)
    parser.add_argument("--boot", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert digest(args.canonical) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert digest(args.boot) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    canonical, boot = image(args.canonical), image(args.boot)
    spans = []
    for role, first, stop in SPANS:
        raw, offset, flags = canonical(first, stop)
        assert raw == boot(first, stop)[0]
        spans.append(dict(role=role, first=f"{first:08x}", stop_exclusive=f"{stop:08x}",
                          file_offset=offset, pt_load_flags=flags,
                          sha256=hashlib.sha256(raw).hexdigest(), raw_hex=raw.hex()))
    checks = []
    for address, (expected, role) in ANCHORS.items():
        word = int.from_bytes(canonical(address, address + 4)[0], "big")
        assert word == expected, hex(address)
        checks.append(dict(address=f"{address:08x}", word=f"{word:08x}", role=role))
    value = dict(status="canonical register correction and grouped native-quantitative plan source only",
                 canonical_sha256=digest(args.canonical), boot_sha256=digest(args.boot),
                 patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
                 spans=spans, instruction_checks=checks,
                 correction="Old Ghidra bVar1 coalesces shared r27 any-change with r26/r24 setter flags. Each setter uses its own strictly-newer Immediate in that dispatch. Earlier-channel changes do not carry Immediate into later setters; they affect the shared dirty notification. Target and Immediate counter values need not equal.",
                 old_warning="actors/f4-channel2-revision-source-check.json#/native_source/separate_immediate_revision",
                 current_notes="notes/device-motion.md; v2/internal/bap/sensor_object_initialization.go comment only",
                 callback_fields=dict(channel0=dict(above_handle="144", above_adjustment="148", below_handle="16c", below_adjustment="170"),
                                      channel1=dict(above_handle="3a4", above_adjustment="3a8", below_handle="3cc", below_adjustment="3d0")),
                 field_state_offsets=dict(channel0=dict(current="78", target="80", revision="3e0", immediate="3e4"),
                                          channel1=dict(current="2d8", target="2e0", revision="3e8", immediate="3ec")),
                 limits=["No runtime or field grade. Old accepted trials held companions and remain valid.",
                         "Disabled inline named selectors do not prove optional callbacks or other consumers absent.",
                         "Callback-null or native quantitative evidence is not visual verification; channel2 mapping/appearance is not inherited."])
    with args.output.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(spans=len(spans), instruction_checks=len(checks), sha256=digest(args.output))))


if __name__ == "__main__":
    main()
