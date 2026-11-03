#!/usr/bin/env python3
"""Export fixed pristine ranges for the normal-respawn default/override join."""

import hashlib
import json
from pathlib import Path
import struct
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from elf_ppc_refs import parse_sections

ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
EXPECTED = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
OUT = Path(sys.argv[1])
if OUT.exists():
    raise SystemExit("refusing to replace an existing source export")
data = ELF.read_bytes()
assert hashlib.sha256(data).hexdigest() == EXPECTED
sections = parse_sections(data)


def read(address, size):
    section = next(s for s in sections if s.addr <= address and address + size <= s.addr + s.size)
    offset = section.offset + address - section.addr
    return data[offset:offset + size]


RANGES = [
    ("interface-install-get", 0x00156150, 0x00156178),
    ("effective-map-key-lookup", 0x00213E58, 0x00213E9C),
    ("effective-map-merge-lookup", 0x002863C4, 0x0028646C),
    ("selected-configuration", 0x00394DF0, 0x00395240),
    ("delay-key-selection", 0x00395388, 0x003954E4),
    ("interface-install-caller", 0x003AD424, 0x003AD448),
    ("effective-map-rebuild", 0x003AD704, 0x003ADB74),
    ("selection-before-rebuild", 0x003ADBB0, 0x003ADC28),
    ("module-constructor", 0x003ADDDC, 0x003ADE44),
    ("node-special-configuration-test", 0x0046B244, 0x0046B338),
    ("interface-map-get-rebuild", 0x0057C174, 0x0057C1B0),
    ("simulation-state-getter", 0x0071A338, 0x0071A348),
    ("death-counter-initializer", 0x0071C1B0, 0x0071C3C8),
    ("counter-decrement", 0x003AB980, 0x003ABA18),
]
OUT.mkdir(parents=True)
dis = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
artifacts = []
for name, start, end in RANGES:
    raw = read(start, end - start)
    lines = [f"pristine_sha256={EXPECTED} range=0x{start:08x}:0x{end:08x}"]
    unknown = []
    for address in range(start, end, 4):
        word = raw[address - start:address - start + 4]
        decoded = list(dis.disasm(word, address, count=1))
        if decoded:
            ins = decoded[0]
            text = f"{ins.mnemonic} {ins.op_str}".rstrip()
        else:
            text = "UNKNOWN_WORD"
            unknown.append(f"{address:08x}")
        lines.append(f"0x{address:08x}: {word.hex()}  {text}")
    content = ("\n".join(lines) + "\n").encode()
    path = OUT / (name + ".txt")
    path.write_bytes(content)
    artifacts.append({"path": path.name, "start": f"{start:08x}", "end_exclusive": f"{end:08x}",
                      "native_bytes_sha256": hashlib.sha256(raw).hexdigest(),
                      "sha256": hashlib.sha256(content).hexdigest(), "unknown_words": unknown})

table = []
for offset in range(0, 0x90, 4):
    pointer = struct.unpack(">I", read(0x013ECA48 + offset, 4))[0]
    row = {"offset": f"{offset:x}", "pointer": f"{pointer:08x}"}
    if pointer:
        raw = read(pointer, 8)
        row.update(opd_hex=raw.hex(), function=f"{struct.unpack('>I', raw[:4])[0]:08x}")
    table.append(row)
(OUT / "interface-table.json").write_text(json.dumps(table, indent=2) + "\n")
words = {}
for address, size in [(0x0003BF20, 4), (0x01AA947C, 4), (0x01AA94F8, 4),
                      (0x01ACBE74, 16), (0x013ECA48, 0x90)]:
    raw = read(address, size)
    words[f"{address:08x}"] = {"raw_hex": raw.hex(),
                              "words": [f"{w[0]:08x}" for w in struct.iter_unpack(">I", raw)]}
(OUT / "selected-raw-words.json").write_text(json.dumps(words, indent=2) + "\n")
receipt = {"elf": str(ELF), "elf_sha256": EXPECTED,
           "policy": "Read-only fixed ranges; per-word decode retains unsupported instructions. No runtime reads or writes.",
           "ranges": artifacts}
for path in sorted(OUT.glob("*.json")):
    receipt.setdefault("data_artifacts", []).append({"path": path.name,
                                                    "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
(OUT / "manifest.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps({"output": str(OUT), "ranges": len(artifacts), "elf_sha256": EXPECTED}))
