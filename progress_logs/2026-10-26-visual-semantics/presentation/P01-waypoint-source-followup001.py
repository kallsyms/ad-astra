"""Freeze bounded original-native waypoint windows; never contact a game process."""

import hashlib
import json
from pathlib import Path

from capstone import CS_ARCH_PPC, CS_MODE_32, CS_MODE_BIG_ENDIAN, Cs


ELF = Path(
    "/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/"
    "EBOOT.1.24.ca.elf"
)
EXPECTED_SHA256 = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
OUTPUT = Path(
    "/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/"
    "P01-waypoint-source-followup001/native-windows.json"
)
RANGES = [
    ("world_context_getter", 0x0014B560, 0x0C),
    ("world_context_map_getter", 0x0014DCF4, 0x34),
    ("ordinal_map_projection", 0x00158DBC, 0x1C),
    ("f32_waypoint_application", 0x003A6C28, 0xC4),
    ("waypoint_style_getter", 0x0057A450, 0x0C),
    ("registered_manager_getter", 0x0057A6E8, 0x0C),
    ("candidate_builder", 0x0057B254, 0x178),
    ("target_or_position_candidate", 0x0057B3CC, 0x120),
    ("source_map_eligibility", 0x0057B4EC, 0x250),
    ("candidate_update", 0x0057B73C, 0x1E8),
    ("manager_update", 0x0057B924, 0x48),
    ("selected_candidate_map_use", 0x0057AE38, 0x334),
    ("frontend_candidate_selection", 0x00C81928, 0x384),
    ("frontend_route_request", 0x00C81684, 0x9C),
    ("frontend_selected_output", 0x00C7D128, 0xA0),
]


def main():
    data = ELF.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    if digest != EXPECTED_SHA256:
        raise SystemExit("Original ELF identity mismatch")
    decoder = Cs(CS_ARCH_PPC, CS_MODE_32 | CS_MODE_BIG_ENDIAN)
    windows = []
    for name, start, length in RANGES:
        raw = data[start - 0x10000 : start - 0x10000 + length]
        if len(raw) != length:
            raise SystemExit("Window outside original ELF")
        rows = []
        for offset in range(0, length, 4):
            word = raw[offset : offset + 4]
            decoded = list(decoder.disasm(word, start + offset))
            rows.append(
                {
                    "address": f"{start + offset:08x}",
                    "bytes": word.hex(),
                    "instruction": (
                        f"{decoded[0].mnemonic} {decoded[0].op_str}".rstrip()
                        if decoded
                        else None
                    ),
                }
            )
        windows.append(
            {
                "label": name,
                "address": f"{start:08x}",
                "length": length,
                "sha256": hashlib.sha256(raw).hexdigest(),
                "raw_hex": raw.hex(),
                "rows": rows,
            }
        )
    result = {
        "kind": "read_only_original_native_source_windows",
        "elf": str(ELF),
        "elf_sha256": digest,
        "elf_address_to_file_offset": "address - 0x10000",
        "decoder": "Capstone 5.0.3 PPC32 big endian; independently decode each word",
        "limits": (
            "Null instruction means undecoded word; raw bytes remain authoritative. "
            "These windows are source evidence, not a loaded runtime or visible-effect witness."
        ),
        "windows": windows,
    }
    OUTPUT.parent.mkdir(parents=True, exist_ok=True)
    with OUTPUT.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    frozen = OUTPUT.read_bytes()
    print(json.dumps({"path": str(OUTPUT), "bytes": len(frozen), "sha256": hashlib.sha256(frozen).hexdigest()}))


if __name__ == "__main__":
    main()
