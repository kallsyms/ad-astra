"""Qualify the selected installed ClanTag binding without a game process.

Run on the retained a3950x extraction root. The registered tag reader establishes
the resource classes; the existing CUI parser validates their internal extents.
This checks authoring and static selection, not loaded state or visibility.
"""

import argparse
import hashlib
import json
from pathlib import Path
import sys


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.root))
    from inspect_cui_program import inspect_program

    programs = {}
    for path in (args.root / "all-cui002/raw").glob("*_ref-80802dd5_*.bin"):
        programs[path.name[:8]] = inspect_program(path.read_bytes())
    assert len(programs) == 685
    assert sum(p["bytes"] for p in programs.values()) == 3730301
    component_cache = {}

    def components(tag, ancestors=()):
        if tag in component_cache:
            return component_cache[tag]
        assert tag not in ancestors, ("cycle", ancestors, tag)
        program = programs[tag]
        result = {}
        end = 0
        for child in program["children"]:
            assert child["start"] == end, (tag, child)
            nested = components(child["tag"], (*ancestors, tag))
            assert len(nested) == child["count"], (tag, child)
            result.update({end + index: row for index, row in nested.items()})
            end += child["count"]
        for widget in program["widgets"]:
            result[end + 1 + widget["local_index"]] = {
                "program": tag,
                **widget,
            }
        assert set(result) == set(range(1, len(result) + 1))
        component_cache[tag] = result
        return result

    for tag in programs:
        components(tag)

    def pairs(path):
        return [(p["code"], p["argument"]) for p in path["pairs"]]

    target = programs["80aa21ce"]
    cm = components("80aa21ce")
    assert cm[3]["class_uid"] == "fae11f289bc18ba9"
    assert cm[9]["class_uid"] == "000000000ce30d0b"
    assert cm[10]["class_uid"] == "cf73c827947bc081"
    expected = {
        8: (3, [(2048, 0), (9, 0), (0, 0), (5, 0)], 9, [(512, 0)]),
        9: (10, [(514, 0)], 9, [(1030, 0)]),
        10: (3, [(2048, 0), (9, 0), (0, 0), (5, 0)], 10, [(516, 0)]),
    }
    selected = []
    for index, expected_binding in expected.items():
        binding = target["bindings"][index]
        actual = (
            binding["source_component"], pairs(binding["source_path"]),
            binding["destination_component"], pairs(binding["destination_path"]),
        )
        assert actual == expected_binding, (index, actual)
        assert binding["raw_variant_tail"] == "0000000000000000"
        selected.append(binding)

    alternate_bindings = []
    for tag, program in programs.items():
        for binding in program["bindings"]:
            source = components(tag).get(binding["source_component"])
            if source and source["class_uid"] == "e50f89ffdaca934b":
                alternate_bindings.append((tag, pairs(binding["source_path"])))
    assert len(alternate_bindings) == 41
    assert not any(path[0] == (6, 0) for _, path in alternate_bindings)

    roots = list((args.root / "roots009/raw").glob("*_ref-8080241d_*.bin"))
    assert len(roots) == 180
    selected_root = next(p for p in roots if p.name.startswith("80aa2046_"))
    root_bytes = selected_root.read_bytes()
    assert root_bytes[12:16].hex() == "80aa204a"
    assert programs["80aa204a"]["children"][1] == {
        "offset": 216, "tag": "80aa2cc7", "start": 3, "count": 67,
    }
    assert programs["80aa2cc7"]["children"][2] == {
        "offset": 224, "tag": "80aa21ce", "start": 9, "count": 18,
    }
    pve_path = next((args.root / "entry013/raw").glob("8085a000_*"))
    # The same count/relative allocation layout is used by this registered root.
    # Do not apply the CUI-program interpretation to its other header fields.
    from inspect_cui_program import Program
    pve_reader = Program(pve_path.read_bytes())
    _, entries = pve_reader.array(8, 0x80802359, 12)
    keyed = []
    for row in entries:
        key = pve_reader.u32(row)
        _, variants = pve_reader.array(row + 4, 0x80803222, 8)
        keyed.extend((key, pve_reader.u32(v), pve_reader.u32(v + 4)) for v in variants)
    assert (0x6C218624, 0x811C9DC5, 0x80AA2046) in keyed
    result = {
        "id": "clan-tag047-authored-binding001",
        "program_count": len(programs),
        "program_bytes": sum(p["bytes"] for p in programs.values()),
        "validated_component_graphs": len(component_cache),
        "alternate_provider_source_bindings": len(alternate_bindings),
        "alternate_provider_property6_bindings": 0,
        "target_program": "80aa21ce",
        "target_sha256": target["sha256"],
        "selected_components": {k: cm[k] for k in (3, 9, 10)},
        "selected_bindings": selected,
        "contact_selector_binding": target["bindings"][1],
        "pve_root": str(pve_path),
        "pve_root_sha256": digest(pve_path.read_bytes()),
        "pve_key": "6c218624",
        "root_definition": str(selected_root),
        "root_definition_sha256": digest(root_bytes),
        "program_path": ["80aa204a", "80aa2cc7", "80aa21ce"],
        "program_path_hashes": {t: programs[t]["sha256"] for t in (
            "80aa204a", "80aa2cc7", "80aa21ce", "80aa2905",
        )},
        "limits": [
            "Static authoring only; no live widget, visible Tag or name acceptance.",
            "Component0 is externally supplied and remains unclassified.",
            "The native Phase9 selector is qualified separately; ordinary entry is unresolved.",
            "Path0200 is not assigned a visibility name by this parser.",
            "No global absence outside this registered CUI class is claimed.",
        ],
    }
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(args.output), "target": target["sha256"]}))


if __name__ == "__main__":
    main()
