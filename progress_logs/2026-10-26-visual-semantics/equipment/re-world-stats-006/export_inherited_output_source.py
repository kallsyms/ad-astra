"""Export bounded inherited-provider windows from two existing owned ELF files."""

import hashlib
import json
from pathlib import Path

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs


ROOT = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR")
PRISTINE = ROOT / "EBOOT.1.24.ca.elf"
BOOT = ROOT / "EBOOT.1.24.signon8443.signedmanifest.elf"
EXPECTED_PRISTINE = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
EXPECTED_BOOT = "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
OUTPUT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/evidence/"
              "re-world-stats-006-inherited-output")
WINDOWS = (
    ("provider-inherited-source-selection", 0x44F648, 0x44F93C),
    ("provider-mode3-cache-refresh", 0x44F93C, 0x44FA34),
    ("parent-provider-resolution", 0x44D7E4, 0x44D8B0),
    ("parent-copy-and-child-base-methods", 0x44E090, 0x44E29C),
    ("provider-context-adjustment", 0x44DF80, 0x44E090),
    ("impulse-description-builder", 0x43E220, 0x43E41C),
    ("target-impulse-dispatch", 0x4320D0, 0x432310),
    ("target-interface-resolution", 0x43202C, 0x4320C8),
    ("target-impulse-bound-method-wrapper", 0x974464, 0x9744D4),
)


def main():
    pristine = PRISTINE.read_bytes()
    boot = BOOT.read_bytes()
    if hashlib.sha256(pristine).hexdigest() != EXPECTED_PRISTINE:
        raise RuntimeError("unexpected pristine ELF")
    if hashlib.sha256(boot).hexdigest() != EXPECTED_BOOT:
        raise RuntimeError("unexpected boot ELF")
    OUTPUT.mkdir(exist_ok=False)
    cs = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    records = []
    for name, start, stop in WINDOWS:
        raw = pristine[start - 0x10000:stop - 0x10000]
        candidate = boot[start - 0x10000:stop - 0x10000]
        if raw != candidate:
            raise RuntimeError(f"boot differs at {name}")
        lines = []
        unknown = []
        for offset in range(0, len(raw), 4):
            address = start + offset
            word = raw[offset:offset + 4]
            instruction = next(cs.disasm(word, address), None)
            if instruction is None:
                unknown.append(f"{address:08x}")
                lines.append(f"{address:08x} {word.hex()} .long    0x{word.hex()}")
            else:
                lines.append(f"{address:08x} {word.hex()} "
                             f"{instruction.mnemonic:<8} {instruction.op_str}".rstrip())
        target = OUTPUT / f"{name}.txt"
        target.write_text("\n".join(lines) + "\n")
        records.append({"name": name, "start": f"{start:08x}",
                        "end_exclusive": f"{stop:08x}", "bytes": len(raw),
                        "sha256": hashlib.sha256(raw).hexdigest(),
                        "boot_sha256": hashlib.sha256(candidate).hexdigest(),
                        "disassembly": target.name, "undecoded_word_addresses": unknown})
    record = {"pristine_elf_sha256": EXPECTED_PRISTINE, "boot_elf_sha256": EXPECTED_BOOT,
              "windows": records, "all_boot_windows_equal": True,
              "scope": "Static code routing only; no guest execution or damage effect."}
    (OUTPUT / "instruction-manifest.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"output": str(OUTPUT), "windows": len(records),
                      "bytes": sum(row["bytes"] for row in records)}, indent=2))


if __name__ == "__main__":
    main()
