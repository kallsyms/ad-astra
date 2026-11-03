"""Check derived cache offsets against the exact pristine instruction words."""

import hashlib
import json
from pathlib import Path

from resolve_bap7b_descriptors import ElfImageClient

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-selected-grenade-001/trial-001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def main():
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    image = ElfImageClient(ELF, 0x10000)
    expected = {0x720270: 0x307C0840, 0x71FC28: 0x8B9C0418,
                0x2E2B78: 0x81670CC8, 0x2E2B7C: 0x310621D8,
                0x2E2B84: 0x916621D8, 0x2E2B88: 0x89470CCC,
                0x2E2B90: 0x994621DC}
    actual = {address: image.read("read32", address) for address in expected}
    assert actual == expected, actual

    def displacement(address):
        value = actual[address] & 0xFFFF
        return value - 0x10000 if value & 0x8000 else value

    assembled = displacement(0x720270) + displacement(0x71FC28)
    source_record = displacement(0x2E2B78)
    source_pattern = displacement(0x2E2B88)
    target_record = displacement(0x2E2B84)
    target_pattern = target_record + source_pattern - source_record
    assert assembled == 0xC58
    assert target_record == 0x21D8 and target_pattern == displacement(0x2E2B90) == 0x21DC
    result = {
        "pristine_elf_sha256": hashlib.sha256(ELF.read_bytes()).hexdigest(),
        "verified_instruction_words": {f"{address:08x}": f"{word:08x}" for address, word in actual.items()},
        "assembled": {"expression": "0x840 + 0x418", "derived_offset": assembled,
                      "prior_wrong_offset": "0x1258", "correct_offset": "0xc58"},
        "materialized": {"source_record": source_record, "source_pattern": source_pattern,
                         "destination_record": target_record, "destination_pattern": target_pattern,
                         "expression": "0x21d8 + (0xccc - 0xcc8) = 0x21dc",
                         "equivalent_difference": "(0x21d8 - 0xcc8) + 0xccc = 0x1510 + 0xccc",
                         "limit": "Direct native copy/store proof, not a claim that player+0x1510 is an independently stored materialized object."},
        "initial_refusal": "client/initial-pattern-guard.json",
        "corrected_guard": "client/corrected-pattern-guard.json",
        "scope": "Read-only address/source correction. No runtime restart, native write or gameplay promotion."}
    with (CASE / "cache-offset-correction001.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
