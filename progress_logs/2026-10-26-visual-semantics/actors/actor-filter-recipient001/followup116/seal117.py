#!/usr/bin/env python3
"""Reproduce the finite Actor157 recipient-list source proof, without runtime."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[2]
sys.path.insert(0, str(BASE / "environment/lifetime-source106"))
from seal_source106 import image
from read_recipient117 import SOURCE_WORDS, full_handle


def digest(data):
    return hashlib.sha256(data).hexdigest()


def mask(first, last):
    return (0xFFFFFFFF >> first) & ((0xFFFFFFFF << (31 - last)) & 0xFFFFFFFF)


def execute_packing(read, generation, flags, index):
    """Independent decoding of actual PPC rotate/insert words, not constants."""
    registers = [0] * 32
    registers[4], registers[5], registers[6] = index, 0, generation
    registers[7], registers[26] = 0x40000000, flags
    pc = 0x1E3EF0 if flags & 0x40000000 else 0x1E3F10
    while pc < 0x1E3F30:
        instruction = int.from_bytes(read(pc, pc + 4)[0], "big")
        opcode = instruction >> 26
        rs, ra, rb = (instruction >> 21) & 31, (instruction >> 16) & 31, (instruction >> 11) & 31
        if opcode in (20, 21):
            shift = rb
            first, last = (instruction >> 6) & 31, (instruction >> 1) & 31
            value = registers[rs]
            rotated = ((value << shift) | (value >> ((32 - shift) & 31))) & 0xFFFFFFFF
            selected = mask(first, last)
            registers[ra] = ((registers[ra] & ~selected) if opcode == 20 else 0) | (rotated & selected)
        elif opcode == 15:  # addis/lis
            immediate = instruction & 0xFFFF
            immediate -= 0x10000 if immediate & 0x8000 else 0
            registers[rs] = ((registers[ra] if ra else 0) + (immediate << 16)) & 0xFFFFFFFF
        elif opcode == 24:  # ori
            registers[ra] = registers[rs] | (instruction & 0xFFFF)
        elif opcode == 31 and (instruction >> 1) & 1023 == 444:  # or
            registers[ra] = registers[rs] | registers[rb]
        elif opcode == 18:  # relative b
            displacement = instruction & 0x03FFFFFC
            displacement -= 0x04000000 if displacement & 0x02000000 else 0
            pc += displacement
            continue
        else:
            raise AssertionError(f"unexpected instruction {instruction:08x} at {pc:08x}")
        pc += 4
    return registers[31]


def proof():
    elf = Path(".d1/ps3-capture/EBOOT.1.24.ca.elf")
    elf_sha = digest(elf.read_bytes())
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    read = image(elf)
    for address, word in SOURCE_WORDS.items():
        assert int.from_bytes(read(address, address + 4)[0], "big") == word
    assert read(0x1E3E68, 0x1E3E6C)[0].hex() == "38e00000"  # li r7,0
    assert read(0x1E3E78, 0x1E3E7C)[0].hex() == "60e50000"  # ori r5,r7,0
    cases = 0
    for generation in (0, 1, 2, 7, 31, 127, 255):
        for flags in (0, 1, 3, 0x155, 0x40000000, 0x40000003, 0x400003FF):
            for index in (0, 1, 37, 255, 8191):
                assert execute_packing(read, generation, flags, index) == full_handle(index, generation, flags)
                cases += 1
    selected = json.loads((HERE / "selected117.json").read_text())
    for record in selected["records"]:
        raw = bytes.fromhex(record["hex"])
        assert len(raw) == record["bytes"] and digest(raw) == record["sha256"]
    configs = {record["tag"]: record for record in selected["records"]}
    for tag, offset, runtime_class in (("8108e2bd", 0xA64, 0x80800904),
                                       ("8108e2ae", 0x2E4, 0x8080069E)):
        raw = bytes.fromhex(configs[tag]["hex"])
        assert [int.from_bytes(raw[index:index + 4], "big") for index in (0x40, 0x44, 0x48)] == [int(tag, 16), offset, runtime_class]
    holder = json.loads((HERE / "config117.json").read_text())
    raw = bytes.fromhex(holder["raw_hex"])
    assert len(raw) == holder["bytes"] and digest(raw) == holder["sha256"]
    assert raw[0xA08:0xA10].hex() == "51d22aa918000039"
    assert raw[0xA28:0xA2C].hex() == "8108e350"
    spans = []
    for start, end, role in (
        (0xC11968, 0xC11CAC, "Existing recipient target -> F33 membership2160AC -> retirement request141538 when absent"),
        (0xC11CAC, 0xC11DC0, "Own definition+24 -> indexed list; recipient+108 target entity, +104 next"),
        (0xC11DC0, 0xC11EF0, "Native active-entity bitmap; create one attachment, obtain resource and link to own indexed reference"),
        (0xC11EF0, 0xC12034, "F33 iterator216014 -> each selected entity -> C11DC0; direct Targets are separate fallback"),
        (0xC12034, 0xC12144, "Regular update's map/Unknown00/selection predicates and five-count scheduling"),
        (0xC12144, 0xC121BC, "Copy exact60B authority cache -> +110, mark dirty+17C"),
        (0xC1233C, 0xC123F4, "Dirty/changed updates reconcile selected recipient additions and removals"),
        (0x1E5604, 0x1E5684, "Exact indexed-list head from reference key and signed index; root01A20FC0"),
        (0x1E3DBC, 0x1E4080, "Exact key group datum-pool01A21050, allocation bitmap and current-generation handle"),
        (0x1E3D00, 0x1E3DBC, "Group resource+4 ordinal -> count/base -> indexed head cell"),
        (0x1F8C1C, 0x1F8C48, "Created entity/group -> linked resource handle; no header analogy is assumed"),
        (0x255BA8, 0x255BB4, "F2 controller+174 actor full handle getter"),
        (0x191960, 0x19196C, "Actor+30 target entity getter"),
        (0x286C5C, 0x286D48, "Exact Actor predicate resolves F2 -> actor -> entity -> ordered set; null is a no-op"),
        (0x158D9C, 0x158DD8, "Native packed current map construction/extraction, separate from Current index"),
    ):
        data, offset, flags = read(start, end)
        spans.append(dict(start=f"{start:08x}", end_exclusive=f"{end:08x}", role=role,
                          file_offset=offset, pt_load_flags=flags, raw_hex=data.hex(), sha256=digest(data)))
    files = ["read_recipient117.py", "test_recipient117.py", "selected117.json", "config117.json", "seal117.py"]
    return dict(status="CPU-only bounded recipient observation ready; no live result or grade",
                case_id="actors::go.bap.ActorFilterPredicate.Actor", ast_id="sym_87af127e8d1e0af43189d764",
                canonical_elf_sha256=elf_sha,
                patch_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
                native_packing_controls=cases,
                source_correction="R5 is explicitly zeroed at1E3E78 after the earlier row-storage read. The packing branches therefore agree with the stated formula; no storage-pointer bits are inserted.",
                concrete_output="F24holder57 owns an installed self-reference51d22aa9:24:57 at definition+24. Its actual indexed list records selected target entity at resource+108 and next resource at+104. This is output membership, not received-filter forwarding.",
                scope=["Exact F2full actor generation and full bound entity are joined independently before comparing recipient target IDs.",
                       "Group generation is reconstructed from this exact typed pool and must resolve back to its live row.",
                       "Recipient handles are retained and resolved through the actual rooted list and reread. No independent recipient-generation check or attached-effect semantic is claimed.",
                       "No immunity/damage/render claim is needed for the actor-reference membership role; all visual claims remain separate.",
                       "All pointer/chain/pool limits are conservative reader qualification bounds, not declarations of universal native validity.",
                       "The reader cannot predict a removed recipient merely from null cached input; actual list membership is always reported."],
                readiness=["Original Council checkpoint recipe has Current32/map4; actual Current hash must be supplied and guarded, not copied from a travel hash.",
                           "Native F2:37 must be naturally allocated by normal Council song-start and remain full-generation/alive for the entire contrast.",
                           "One current source-qualified F33 Actor predicate and unchanged F24holder cache must qualify before any treatment.",
                           "Typed Actor/null/Actor publisher and field sequence are still to be prepared privately before any future boot; this package adds no runtime lease."],
                spans=spans,
                pins=[dict(path=str(HERE / name), bytes=(HERE / name).stat().st_size,
                           sha256=digest((HERE / name).read_bytes())) for name in files])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--compare", type=Path)
    args = parser.parse_args()
    rendered = json.dumps(proof(), indent=2, sort_keys=True) + "\n"
    if args.compare:
        assert args.compare.read_text() == rendered
    if args.output:
        with args.output.open("x") as stream:
            stream.write(rendered)
    print(digest(rendered.encode()))


if __name__ == "__main__":
    main()
