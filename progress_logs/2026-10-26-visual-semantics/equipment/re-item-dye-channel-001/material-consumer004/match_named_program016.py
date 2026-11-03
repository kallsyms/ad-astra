#!/usr/bin/env python3
"""Match the closed015 typed named maps against the retained685 CUI programs."""

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import sys


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("snapshot", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("exclusive output required")
    sys.path.insert(0, str(args.root))
    from inspect_cui_program import inspect_program

    programs, paths = {}, {}
    for path in sorted((args.root / "all-cui002/raw").glob("*_ref-80802dd5_*.bin")):
        tag = path.name[:8]
        if tag in programs:
            raise RuntimeError("duplicate retained program")
        programs[tag], paths[tag] = inspect_program(path.read_bytes()), str(path)
    assert len(programs) == 685
    assert sum(p["bytes"] for p in programs.values()) == 3730301
    cache = {}

    def components(tag, ancestors=()):
        if tag in cache:
            return cache[tag]
        assert tag not in ancestors
        result, end = {}, 0
        for child in programs[tag]["children"]:
            assert child["start"] == end
            nested = components(child["tag"], (*ancestors, tag))
            assert len(nested) == child["count"]
            result.update({end + index: row for index, row in nested.items()})
            end += child["count"]
        for widget in programs[tag]["widgets"]:
            result[end + 1 + widget["local_index"]] = {"program": tag, **widget}
        assert set(result) == set(range(1, len(result) + 1))
        cache[tag] = result
        return result

    for tag in programs:
        components(tag)
    snapshot = json.loads(args.snapshot.read_text())
    assert snapshot["status"] == "stable_typed_named_preview_snapshot_only"
    assert snapshot["pid"] == 27 and snapshot["start_ticks"] == 169832398
    roots, selected_tags = [], set()
    for root in snapshot["roots"]:
        for collection in root["collections"]:
            pointers, names = collection["entries"], collection["names"]
            assert len(pointers) == len(names) == collection["count"]
            assert pointers.count(root["screen"]) == 1
            observed = [name for pointer, name in zip(pointers, names) if pointer != root["screen"]]
            observed_counts = Counter(observed)
            ranked = []
            for tag, component_map in cache.items():
                authored = [int(component_map[i]["instance_name_hash"], 16)
                            for i in range(1, len(component_map) + 1)]
                counts = Counter(authored)
                missing, extra = counts - observed_counts, observed_counts - counts
                ranked.append({"tag": tag, "sha256": programs[tag]["sha256"],
                               "component_count": len(authored),
                               "missing_count": missing.total(), "extra_count": extra.total(),
                               "name_multiset_equal": not missing and not extra,
                               "ordered_names_equal": authored == observed})
            ranked.sort(key=lambda r: (r["missing_count"] + r["extra_count"], r["tag"]))
            exact = [r for r in ranked if r["name_multiset_equal"]]
            for match in exact:
                selected_tags.add(match["tag"])
                match["components"] = cache[match["tag"]]
                match["direct_children"] = programs[match["tag"]]["children"]
                match["bindings"] = programs[match["tag"]]["bindings"]
            roots.append({"screen": root["screen"], "collection": collection["address"],
                          "captured_count": collection["count"],
                          "screen_name": f"{names[pointers.index(root['screen'])]:08x}",
                          "authored_count_without_external_screen": len(observed),
                          "exact_name_matches": exact,
                          "nearest_ten": [{k: v for k, v in row.items()
                                           if k not in ("components", "bindings", "direct_children")}
                                          for row in ranked[:10]]})
    domain = "".join(f"{tag} {programs[tag]['sha256']}\n" for tag in sorted(programs))
    result = {"id": "dye015-actual-named-program-static-match016", "date": "2026-11-01",
              "snapshot_path": str(args.snapshot), "snapshot_sha256": digest(args.snapshot.read_bytes()),
              "parser_path": str(args.root / "inspect_cui_program.py"),
              "parser_sha256": digest((args.root / "inspect_cui_program.py").read_bytes()),
              "retained_program_count": len(programs), "retained_program_bytes": 3730301,
              "retained_domain_manifest_sha256": digest(domain.encode()),
              "validated_component_graphs": len(cache), "roots": roots,
              "selected_raw_paths": {tag: paths[tag] for tag in sorted(selected_tags)},
              "limits": ["Existing retained80802dd5 domain only; no extraction, native read or boot.",
                         "Name matches do not independently prove live class UIDs or a compiled-program pointer/revision.",
                         "Captured external typed screen is removed by exact pointer equality; no other entry is omitted.",
                         "No actual preview/provider/material receiver or palette-order semantics promoted.",
                         "No absence/non-use claim outside the two captured named collections."]}
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(args.output), "sha256": digest(args.output.read_bytes()),
                      "matches": [{"screen": r["screen"], "components": r["authored_count_without_external_screen"],
                                   "exact_tags": [m["tag"] for m in r["exact_name_matches"]],
                                   "nearest": [{k: v for k, v in m.items() if k not in ("components", "bindings", "direct_children")}
                                               for m in r["nearest_ten"][:2]]} for r in roots]}))


if __name__ == "__main__":
    main()
