"""Verify the exact controller headers, task ordinal and AI generation reader."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from elf_ppc_refs import parse_sections
import package_component_graph as components
import package_native_types as native_types
import package_sensor_catalog as package

ASSETS = {
    "80fe779a": "be03fa92822ec5ff996f5c7dae4482c84deea068eb299dc7162171fadfb3ee6c",
    "80fe77b3": "79be3633319a11c41209b1f139f116d90f36bf305fe9b732f0eb8682319fd22e",
    "816e2479": "db0d4d4aa72c24ef5e2b952903b179058d1740f0c596414f446eb64bfeac3bc9",
    "80fe78ef": "846875352ef3d96f3236dc39cffd2f10c15932453c7b559959ee1e162e305e1c",
}
SPANS = [("F40_command_getter", 0x2873C0, 0x2873E8),
         ("AI_actor_row_lookup", 0x21E730, 0x21E7CC),
         ("AI_generation_compare", 0x21E844, 0x21E858),
         ("AI_predicate_and_generation_ack", 0x21E9A8, 0x21E9E8)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--boot-elf", type=Path, required=True)
    parser.add_argument("--raw-dir", type=Path, action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    original, boot = args.elf.read_bytes(), args.boot_elf.read_bytes()
    assert hashlib.sha256(original).hexdigest() == native_types.ELF_SHA256
    assert hashlib.sha256(boot).hexdigest() == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    types = native_types.load(args.elf)
    assert types["8080284e"]["size"] == 40
    blobs = {}
    for tag, expected in ASSETS.items():
        files = [p for directory in args.raw_dir for p in directory.glob(tag + "_ref-*.bin")]
        assert len(files) == 1
        raw = files[0].read_bytes()
        assert hashlib.sha256(raw).hexdigest() == expected, tag
        blobs[tag] = raw
    assert struct.unpack_from(">3I", blobs["80fe779a"], 64) == (0x80FE779A, 2660, 0x80800904)
    assert struct.unpack_from(">3I", blobs["80fe77b3"], 60) == (0x80FE77B3, 376, 0x80800386)
    assert struct.unpack_from(">2I", blobs["80fe77b3"], 376 + 0x44) == (0x8A595800, 0x02000015)
    assert struct.unpack_from(">3I", blobs["816e2479"], 80) == (0x816E2479, 1140, 0x808027E5)
    rows = package.array(blobs["816e2479"], 1140 + 0x54, 0x80802315, 24)
    assert len(rows) == 24
    selected = struct.unpack_from(">6I", blobs["816e2479"], rows[18])
    assert selected == (0x816E2479, 0x380, 0x8080284E, 0x46B0B09A, 0xD5B8056C, 0)
    category = components.ai_interface(blobs["80fe78ef"])["performance_categories"][3]
    assert category["category_hash"] == "afb11a12" and category["action_hashes"][18] == "d5b8056c"
    sections = parse_sections(original)
    spans = []
    for role, start, stop in SPANS:
        section = next(s for s in sections if s.addr <= start and stop <= s.addr + s.size)
        first = section.offset + start - section.addr
        raw = original[first:first + stop - start]
        assert raw == boot[first:first + stop - start]
        spans.append(dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}",
                          bytes=len(raw), raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(), boot_equal=True))
    result = dict(status="PASS; exact read-only reader source joins", assets=ASSETS,
                  original_elf_sha256=native_types.ELF_SHA256,
                  boot_elf_sha256=hashlib.sha256(boot).hexdigest(),
                  patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
                  F40_bound_actor="8a595800:F2:21", selected_child_row_offset=rows[18],
                  selected_child_row_words=[f"{value:08x}" for value in selected],
                  native_task_entry_size=40, task_ordinal=18, category=category, spans=spans,
                  child_status_predicate="performance-child056/native-source056.json",
                  limits="Source only; no process, native callback execution, visible behavior, writer or memory mutation.")
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(status=result["status"], native_bytes=sum(s["bytes"] for s in spans))))


if __name__ == "__main__":
    main()
