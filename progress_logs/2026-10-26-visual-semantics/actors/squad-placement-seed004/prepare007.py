"""Prepare one Lair placement/seed comparison from retained authored inputs."""

import argparse
import hashlib
import json
from pathlib import Path
import sys
import struct


ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from package_placement import squad_candidates
from package_squad_spatial import placement_sources
from resolve_bap7b_descriptors import ElfImageClient, read_bytes


PINS = {
    "80cb92a4": "9e8dd9a35652c1c49444cfb529cc428d3c9db4f5ff2554541f3ae44e3935ac8f",
    "80cb92a5": "e371624a1714bad14936e6194c6179c32a44d73de348b723faeb0481932acfdd",
    "80cb92a7": "f4e5644f2b24f2087cb6f9d84f7900152976345d0c28067eb7fc4438c84a61e9",
}
CATALOG_SHA = "3aa37c54107094b28fcb46493e7172c484536a48350b3d023f2dc4068ecf4b38"
ELF_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def without_offsets(value):
    if isinstance(value, dict):
        return {key: without_offsets(item) for key, item in value.items() if key != "offset"}
    if isinstance(value, list):
        return [without_offsets(item) for item in value]
    return value


def scores(seed, count):
    values = []
    for _ in range(count):
        seed = (seed * 1664525 + 1013904223) & 0xFFFFFFFF
        values.append(seed >> 16)
    return values


def prepare(catalog_path, tag_dir, elf_path):
    raw = catalog_path.read_bytes()
    assert sha(raw) == CATALOG_SHA
    catalog = json.loads(raw)
    definitions = {}
    for tag, expected in PINS.items():
        paths = list(tag_dir.glob(tag + "_ref-808012d9_*.bin"))
        assert len(paths) == 1
        blob = paths[0].read_bytes()
        assert sha(blob) == expected and blob[0x11] == 1
        categories = squad_candidates(blob)
        identical = [all(without_offsets(row["tiers"][0]) == without_offsets(tier)
                         for tier in row["tiers"][1:]) for row in categories]
        placements = placement_sources(blob)
        definitions[tag] = dict(
            path=str(paths[0]), sha256=expected, bytes=len(blob), scorer=blob[0x11],
            categories=len(categories), candidate_arrays_identical=identical,
            category0_template=categories[0]["tiers"][0][0]["placement"]["template"],
            direct_points=len(placements["points"]),
            regions=[dict(offset=row["offset"], position=row["position"],
                          radius=row["radius"], axis=row["axis"], extent=row["extent"],
                          match_hash=row["unknown_84"], raw_hex=blob[row["offset"]:row["offset"] + 144].hex(), flags_hex=blob[
                              row["offset"] + 0x8C:row["offset"] + 0x90].hex())
                     for row in placements["regions"]],
        )
    assert all(definitions["80cb92a4"]["candidate_arrays_identical"])
    bindings = [row for row in catalog["descriptors"]
                if (row.get("key"), row.get("variant"), row.get("component_class"))
                == ("4c63792c", 1, "808007bc") and row["index"] in (24, 25, 27)]
    assert {(row["index"], row["map_bubble"]) for row in bindings} == {(24, 19), (25, 19), (27, 19)}
    # The retained canonical ELF uses a 0x10000 VA/file delta. Verify the
    # actual PT_LOAD mapping instead of treating a VA as a file offset.
    elf_data = elf_path.read_bytes()
    phoff = struct.unpack_from(">Q", elf_data, 32)[0]
    phentsize, phnum = struct.unpack_from(">HH", elf_data, 54)
    loads = [struct.unpack_from(">IIQQQQQQ", elf_data, phoff + i * phentsize)
             for i in range(phnum)]
    loads = [row for row in loads if row[0] == 1 and row[5]]
    assert all(row[3] - row[2] == 0x10000 for row in loads)
    elf = ElfImageClient(elf_path, 0x10000)
    assert sha(elf_path.read_bytes()) == ELF_SHA
    spans = []
    for label, start, end in (
        ("region identity and binding", 0x1640C4, 0x1640E0),
        ("region next-link accessor", 0x163FD8, 0x163FE4),
        ("region materialization cache gate", 0x164A1C, 0x164A80),
        ("region cache-bit publication", 0x1641E4, 0x164228),
        ("external placement reference getter", 0x20E7B8, 0x20E858),
        ("external donor resolution and own-list fallback", 0x2465C0, 0x2466D0),
        ("seed getter through authority48", 0x20E684, 0x20E71C),
        ("scorer dispatch and minimum selection", 0x2467F0, 0x246928),
        ("seeded scorer LCG", 0x2489E8, 0x248A70),
        ("scorer OPD table", 0x12E1D58, 0x12E1D60),
    ):
        load = next(row for row in loads if row[3] <= start < end <= row[3] + row[5])
        file_offset = load[2] + start - load[3]
        data = read_bytes(elf, start, end - start)
        assert data == elf_data[file_offset:file_offset + end - start]
        spans.append(dict(label=label, start=f"{start:08x}", bytes=len(data),
                          sha256=sha(data), raw_hex=data.hex()))
    prediction = []
    for seed in (0, 2):
        values = scores(seed, 4)
        index = min(range(4), key=values.__getitem__)
        prediction.append(dict(seed=seed, raw_scores_high16=values, minimum_ordinal=index,
                               source_order_region=definitions["80cb92a7"]["regions"][index]["position"]))
    assert prediction[0]["source_order_region"] != prediction[1]["source_order_region"]
    return dict(
        id="lair-placement-seed-source007", supersedes_native_spans="source001.json only; wrong VA/file mapping", catalog_sha256=CATALOG_SHA,
        executable_sha256=ELF_SHA, bindings=bindings, definitions=definitions,
        native_spans=spans, source_order_seed_prediction=prediction,
        prediction_limit="Source-order illustration only. Actual runtime eligible-list order, candidate flags, fitness penalties and first actor placement must qualify before publication. No live result or safe-floor claim.",
        reused_seed_contract="progress_logs/mission-initialization-20260917-evidence/squad-field6-consumer.json",
        reused_placement_contract="captures/ps3/analysis/20261009-winter-reinforcement-review/lower01-authored-placement-native.txt",
    )


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--catalog", type=Path, default=ROOT / ".d1/devils-lair-destination-catalog.json")
    parser.add_argument("--tag-dir", type=Path, default=ROOT / ".d1/static-encounter-semantics-20261008/lair-tags")
    parser.add_argument("--elf", type=Path, default=ROOT / ".d1/ps3-capture/EBOOT.1.24.elf")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = prepare(args.catalog, args.tag_dir, args.elf)
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps({"output": str(args.output), "sha256": sha(args.output.read_bytes()),
                      "seed_prediction": result["source_order_seed_prediction"]}, indent=2))


if __name__ == "__main__":
    main()
