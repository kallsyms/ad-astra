"""Read four exact unlock-source spans from the qualified original and boot ELF."""

import hashlib
import json
from pathlib import Path
import sys

from capstone import Cs, CS_ARCH_PPC, CS_MODE_32, CS_MODE_BIG_ENDIAN

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from elf_ppc_refs import parse_sections


def sha(data):
    return hashlib.sha256(data).hexdigest()


def span(data, start, end):
    section = next(section for section in parse_sections(data)
                   if section.addr <= start and end <= section.addr + section.size)
    offset = section.offset + start - section.addr
    return offset, data[offset:offset + end - start]


def main():
    original = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    boot = Path("/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
    original_bytes, boot_bytes = original.read_bytes(), boot.read_bytes()
    assert sha(original_bytes) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert sha(boot_bytes) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    prior = REPO / "captures/ps3/analysis/20261014-taken-king-quest-progression-research/priority-native-functions.json"
    old = json.loads(prior.read_text())
    rows = []
    for label, start, end in [
        ("source_merge", 0xC5B068, 0xC5B9D0),
        ("base_merge_order", 0xC5B9D0, 0xC5BDE0),
        ("time_flags", 0xC5AB70, 0xC5AC20),
        ("flag_truth_cont", 0xC5BE6C, 0xC5BEC0),
    ]:
        offset, raw = span(original_bytes, start, end)
        boot_offset, boot_raw = span(boot_bytes, start, end)
        assert raw == boot_raw, label
        if label in ("source_merge", "time_flags"):
            previous = next(row for row in old["functions"] if row["label"] == label)
            assert raw.hex() == previous["rawHex"] and sha(raw) == previous["sha256"]
        instructions = [f"{item.address:08x} {item.mnemonic} {item.op_str}".rstrip()
                        for item in Cs(CS_ARCH_PPC, CS_MODE_32 | CS_MODE_BIG_ENDIAN).disasm(raw, start)]
        assert len(instructions) * 4 == len(raw)
        rows.append({"label": label, "start": f"{start:08x}", "end_exclusive": f"{end:08x}",
                     "file_offset": offset, "boot_file_offset": boot_offset, "bytes": len(raw),
                     "sha256": sha(raw), "raw_hex": raw.hex(), "instructions": instructions,
                     "original_equals_qualified_boot": True})
    result = {
        "id": "RuntimeUnlockFlag-Status-native020",
        "case_id": "environment::ENV.FIELD.RuntimeUnlockFlag.Status",
        "source_id": "sym_df888966cb64e8320aac0655",
        "original_ELF_sha256": sha(original_bytes), "boot_ELF_sha256": sha(boot_bytes),
        "patch_manifest": "progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
        "retained_native_capsule": str(prior.relative_to(REPO)),
        "retained_capsule_sha256": sha(prior.read_bytes()), "spans": rows,
        "conclusions": [
            "BuildMergedUnlockRuntimeState initializes source order [12,3,1,0] at stack+c0a4..c0b0, advances by4 and loops exactly4 times. Source12 native schedules precede source1 service summary.",
            "Source1 copies each decoded signed16 ID/status byte from summary+3c records (+40/+42) into the shared flag array, overwriting earlier flags at that ID. Native scheduled status is not necessarily final.",
            "Source0 runs later and may overwrite IDs in its separate +6a94 list. A candidate must establish that no later source0 override exists for its chosen ID.",
            "The unmodified context predicate loads a status byte and returns true only for exactly2. This supports a legitimate1/2 availability contrast, not arbitrary meanings for-1/0.",
            "The historical capsule introduction mislabels source3 as selected-character. This proof uses its raw bytes and only source1/source12 semantics; source3 is not relabelled here.",
        ],
        "candidate": "Crota normal node15/group31ef6850 uses availability0x00e9. Discovery runtime06e3/character slot296 and level/equipment requirements are separate. Retained Oct6 fixture proved discovery mattered. All other gates must be qualified and held before a sensitive runtime.",
        "runtime_or_grade_change": False,
    }
    output = Path(__file__).with_name("source020.json")
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "PASS", "sha256": sha(output.read_bytes()),
                      "spans": len(rows), "native_bytes": sum(row["bytes"] for row in rows)}))


if __name__ == "__main__":
    main()
