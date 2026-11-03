#!/usr/bin/env python3
"""Reproduce only the new PhaseIndex-to-player-spawn consumer edges."""
import hashlib
import json
from pathlib import Path
import sys

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from elf_ppc_refs import parse_sections


def main():
    original_path = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    boot_path = Path.home() / "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
    original, boot = original_path.read_bytes(), boot_path.read_bytes()
    assert hashlib.sha256(original).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert hashlib.sha256(boot).hexdigest() == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    sections = parse_sections(original)

    def read(address, size):
        section = next(s for s in sections if s.addr <= address and address + size <= s.addr + s.size)
        offset = section.offset + address - section.addr
        assert offset + size <= len(original)
        raw = original[offset:offset + size]
        assert raw == boot[offset:offset + size]
        return raw

    def word(address):
        return int.from_bytes(read(address, 4), "big")

    assert word(0x3AC098) == 0x38600052
    assert word(0x3AD338) == 0x3D20013F
    assert word(0x3AD3CC) == 0x30C991F8
    assert word(0x3AD3DC) == 0x90C3C1F4
    assert word(0x13E91F8) == 0x1856B08 and word(0x1856B08) == 0xE527CC
    assert word(0x13E9200) == 0x1856B10 and word(0x1856B10) == 0x3AC354
    assert word(0x28EFF8) == 0x60834F01 and word(0x28EFE4) == 0x3C806FE1
    spans = [
        ("guard_key_initializer", 0x28EFDC, 0x28F00C, True),
        ("typed_effective_map_lookup", 0x213E58, 0x213E9C, True),
        ("action_table_registration", 0x27D5E4, 0x27D600, True),
        ("action_table_dispatch", 0x27D600, 0x27D65C, True),
        ("spawn_module_registration", 0x3AC094, 0x3AC0AC, True),
        ("spawn_module_vptr", 0x3AD338, 0x3AD3E8, True),
        ("spawn_vtable", 0x13E91F8, 0x13E9204, False),
        ("spawn_method_OPDs", 0x1856B08, 0x1856B18, False),
        ("spawn_decoder_to_handler", 0xE527CC, 0xE52824, True),
        ("spawn_handler", 0x3AC354, 0x3AC418, True),
        ("full_player_datum_validator", 0x112550, 0x1125A8, True),
        ("spawn_tick_requested_kind_load", 0x3A97EC, 0x3A9804, True),
        ("spawn_tick_kind_mapping", 0x3A9A50, 0x3A9AB0, True),
        ("native_spawn_module_strings", 0x12FEF98, 0x12FEFD4, False),
    ]
    cs = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    output = []
    for role, start, stop, code in spans:
        raw = read(start, stop - start)
        record = dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}",
            bytes=len(raw), raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(), boot_equal=True)
        if code:
            instructions = list(cs.disasm(raw, start))
            assert sum(i.size for i in instructions) == len(raw), role
            record["disassembly"] = "\n".join(f"{i.address:08x}: {i.mnemonic} {i.op_str}".rstrip() for i in instructions)
        output.append(record)
    result = dict(id="phase-index-spawn-new-source001", source_id="sym_e4e375dda2f7963e625dbf65",
        case_id="environment::ENV.FIELD.ActivityLifetimeState.PhaseIndex",
        prior_authority_and_callback="environment/lifetime-consumers049/native-source049.json",
        prior_typed_boolean_contract="environment/keyed-boolean050/consumer-review050.json",
        patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
        original_elf_sha256=hashlib.sha256(original).hexdigest(), boot_elf_sha256=hashlib.sha256(boot).hexdigest(),
        new_spans=output, no_runtime_or_source_edits=True)
    destination = Path(__file__).with_name("native-proof001.json")
    with destination.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(path=str(destination), sha256=hashlib.sha256(destination.read_bytes()).hexdigest(),
        spans=len(output), bytes=sum(s["bytes"] for s in output))))


if __name__ == "__main__":
    main()
