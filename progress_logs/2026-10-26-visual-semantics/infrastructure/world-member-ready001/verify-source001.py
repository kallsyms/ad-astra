#!/usr/bin/env python3
"""Verify the retained requested-member Ready consumer against both local ELFs."""
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from decode_bap_schema_bits import read_fields
from elf_ppc_refs import parse_sections
from resolve_bap7b_descriptors import ElfImageClient


def main():
    original_path = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    boot_path = Path.home() / "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
    original, boot = original_path.read_bytes(), boot_path.read_bytes()
    assert hashlib.sha256(original).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert hashlib.sha256(boot).hexdigest() == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    sections = parse_sections(original)
    boot_sections = parse_sections(boot)

    def read(data, layout, address, size):
        section = next(s for s in layout if s.addr <= address and address + size <= s.addr + s.size)
        offset = section.offset + address - section.addr
        assert offset + size <= len(data)
        return data[offset:offset + size]

    prior_root = ROOT / "progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen20-normal-slot"
    ranges = json.loads((prior_root / "code-range-verification.json").read_text())["ranges"]
    for span in ranges:
        start = int(span["start"], 16)
        raw = read(original, sections, start, span["bytes"])
        assert hashlib.sha256(raw).hexdigest() == span["sha256"]
        assert raw == read(boot, boot_sections, start, span["bytes"])

    client = ElfImageClient(original_path, 0)
    _, member_root = client.schema_root_for_handle(0x80800C6F)
    member_fields = read_fields(client, member_root)
    nested = next(f for f in member_fields if f.object_offset == 8)
    assert nested.nested_handle == 0x80800E4A
    _, flags_root = client.schema_root_for_handle(nested.nested_handle)
    ready = next(f for f in read_fields(client, flags_root) if f.object_offset == 0x11)
    assert ready.type_id == 2 and not ready.has_presence
    assert 0x490 + nested.object_offset + ready.object_offset == 0x4A9

    # Exact instructions independently distinguish the Ready input and the two
    # alternative scheduling routes; the retained decompilation is not a trace.
    words = {
        0x354AEC: 0x887F0081,  # separate outer +81 gate
        0x354B70: 0x2C1C0005,  # controller status 5 bypasses the Ready test
        0x354BF0: 0x887F04A9,  # cached requested-member Ready
        0x354C28: 0x4BFEBD09,  # bl 00340930
        0x354C5C: 0x60830020,  # schedule flag 0x20
        0x354C74: 0x887F0499,  # false branch separately tests member Owner
        0x354DC4: 0x60830040,  # another false-branch route schedules 0x40
    }
    for address, expected in words.items():
        assert int.from_bytes(read(original, sections, address, 4), "big") == expected, hex(address)

    # The false branch leaves status 1 waiting: this predicate is signed >= 4,
    # and the following caller explicitly skips flag 0x40 for status 1.
    status_predicate = read(original, sections, 0x340D50, 0x18)
    assert status_predicate == read(boot, boot_sections, 0x340D50, 0x18)
    assert status_predicate.hex() == "60640000386000002c04000441800008386000014e800020"

    files = [
        "v2/internal/bap/bubble.go",
        "progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen20-normal-slot/receipt.json",
        "progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen20-normal-slot/native-evidence.txt",
        "progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen20-normal-slot/native-member-fields.json",
        "progress_logs/2026-10-17-darkness-implementation/ttk-special-story/queen20-normal-slot/code-range-verification.json",
    ]
    pins = [{"path": p, "bytes": (ROOT / p).stat().st_size,
             "sha256": hashlib.sha256((ROOT / p).read_bytes()).hexdigest()} for p in files]
    output = {
        "id": "world-member-ready-native-verification001",
        "source_id": "sym_969f9ff1da102cd7533dcbc5",
        "case_id": "environment::ENV.FIELD.bubbleMember.Ready",
        "original_elf_sha256": hashlib.sha256(original).hexdigest(),
        "boot_elf_sha256": hashlib.sha256(boot).hexdigest(),
        "verified_retained_ranges": len(ranges),
        "verified_retained_bytes": sum(s["bytes"] for s in ranges),
        "all_ranges_original_boot_equal": True,
        "native_field": {"member_handle": "80800c6f", "nested_offset": "08",
                         "nested_handle": "80800e4a", "bool_offset": "11",
                         "requested_member_cache": "outer+490", "consumer_byte": "outer+4a9"},
        "instruction_checks": {f"{a:08x}": f"{w:08x}" for a, w in words.items()},
        "additional_status_predicate": {"start": "00340d50", "stop_exclusive": "00340d68",
                                        "raw_hex": status_predicate.hex(),
                                        "sha256": hashlib.sha256(status_predicate).hexdigest(),
                                        "original_boot_equal": True,
                                        "meaning": "signed input >= 4; no enum labels assigned"},
        "pins": pins,
        "runtime_or_go_execution": False,
    }
    print(json.dumps(output, indent=2))


if __name__ == "__main__":
    main()
