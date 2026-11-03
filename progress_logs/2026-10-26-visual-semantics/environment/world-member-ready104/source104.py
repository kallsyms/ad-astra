"""Pin the exact existing Ready consumer and optional pre-world read recipe."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from elf_ppc_refs import parse_sections

SPANS = [
    ("outer_and_controller_roots", 0x340230, 0x340270),
    ("numeric_status1_prefix", 0x340C08, 0x340D50),
    ("requested_member_projection", 0x351DF0, 0x352138),
    ("ready_fallback_consumer", 0x354ACC, 0x354DE4),
    ("global_connection_predicate", 0x71ABA4, 0x71ABEC),
    ("controller_config", 0x126DB4, 0x126DC4),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=Path(__file__).with_name("source-proof104.json"))
    args = parser.parse_args()
    canonical = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    boot = Path.home() / "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
    data = canonical.read_bytes()
    boot_data = boot.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    boot_digest = hashlib.sha256(boot_data).hexdigest()
    assert digest == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert boot_digest == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"

    def read(blob, address, size):
        section = next(section for section in parse_sections(blob)
                       if section.addr <= address and address + size <= section.addr + section.size)
        offset = section.offset + address - section.addr
        return blob[offset:offset + size]

    def word(address):
        return int.from_bytes(read(data, address, 4), "big")

    def signed16(value):
        value &= 0xFFFF
        return value - 0x10000 if value & 0x8000 else value

    # Reconstruct the signed PPC effective addresses, independently of the
    # reader constants. In particular lis 01b3 + lwz 8860 is 01b28860.
    derived = {
        "outer": (word(0x340230) & 0xFFFF) * 0x10000 + signed16(word(0x340238)) + signed16(word(0x34023C)),
        "controller": (word(0x340250) & 0xFFFF) * 0x10000 + signed16(word(0x340258)) + signed16(word(0x34025C)),
        "options": (word(0x71ABA4) & 0xFFFF) * 0x10000 + signed16(word(0x71ABAC)),
        "options_tail": (word(0x71ABD0) & 0xFFFF) * 0x10000 + signed16(word(0x71ABD4)),
        "config": (word(0x126DB4) & 0xFFFF) * 0x10000 + signed16(word(0x126DB8)),
    }
    import read_ready104
    assert derived == read_ready104.GLOBALS
    assert word(0x71ABD8) == 0x80840000  # The tail predicate is a word, not a byte.
    assert word(0x340C20) == 0x1C9F6368
    assert word(0x340CE4) == 0x57A3077A
    assert word(0x354BF0) == 0x887F04A9
    assert word(0x354C74) == 0x887F0499
    spans = []
    for role, first, stop in SPANS:
        raw = read(data, first, stop - first)
        assert raw == read(boot_data, first, len(raw))
        spans.append({"role": role, "first": f"{first:08x}", "stop_exclusive": f"{stop:08x}",
                      "bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest(), "raw_hex": raw.hex()})
    addresses = [0x340230, 0x340238, 0x34023C, 0x34025C, 0x340C20, 0x340C70,
                 0x340CC4, 0x340CD4, 0x340CE4, 0x354AEC, 0x354BF0, 0x354C74,
                 0x354C5C, 0x354DC4, 0x71ABAC, 0x71ABD4, 0x71ABD8, 0x126DB8]
    result = {"canonical_elf_sha256": digest, "boot_elf_sha256": boot_digest,
              "derived_globals": {name: f"{address:08x}" for name, address in derived.items()},
              "spans": spans, "all_spans_canonical_boot_equal": True,
              "guard_words": [{"address": f"{address:08x}", "word": f"{word(address):08x}"}
                              for address in addresses],
              "limits": ["Static source and optional read-only discovery recipe only.",
                         "No actual runtime acquisition, Ready publication or positive field grade.",
                         "Status1 is numeric native control flow, with no recovered symbolic label."]}
    output = args.output
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"path": str(output),
                      "sha256": hashlib.sha256(output.read_bytes()).hexdigest(), "spans": len(spans)}))


if __name__ == "__main__":
    main()
