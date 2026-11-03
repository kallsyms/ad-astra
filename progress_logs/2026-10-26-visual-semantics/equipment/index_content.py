#!/usr/bin/env python3
"""Index individual investment content selectors without claiming runtime proof.

The output is intentionally kept on the agreed NAS trial storage. This index
retains every occurrence and JSON pointer so repeated IDs are never mistaken
for independent native meanings. It does not enumerate all possible integers.
"""

import argparse
import collections
import hashlib
import json
from pathlib import Path


SELECTORS = {
    "hash", "kind", "index", "itemhash", "rawkind", "rawbapkind", "publichash", "runtimeid",
    "runtimeflag", "buckethash", "buckettypehash", "talentgridhash",
    "objectivehash", "objectivehashes", "questhash", "stepHash".lower(),
    "questlineitemhash", "successorhash", "successorkind", "gridhash",
    "progressionhash", "vendorhash", "completionflag", "completionflags",
    "historyflags", "combatantHashes".lower(), "channelhash", "dyehash",
    "classhash", "definitiontag", "packagetag", "sourcetag", "costkind",
    "rewardproxykind", "weaponSandboxPatternIndex".lower(),
    "gearArtArrangementIndex".lower(), "passiveperks", "abilitypatterns",
}


def escape(value):
    return str(value).replace("~", "~0").replace("/", "~1")


def visit(value, pointer="", selector=False):
    if isinstance(value, dict):
        label = value.get("name", value.get("itemName"))
        for key, child in value.items():
            child_pointer = pointer + "/" + escape(key)
            selected = key.lower() in SELECTORS
            if selected and isinstance(child, (str, int)) and not isinstance(child, bool):
                yield child_pointer, key, child, label
            else:
                yield from visit(child, child_pointer, selected)
    elif isinstance(value, list):
        for index, child in enumerate(value):
            child_pointer = pointer + "/" + str(index)
            if selector and isinstance(child, (str, int)) and not isinstance(child, bool):
                yield child_pointer, pointer.rsplit("/", 1)[-1], child, None
            else:
                yield from visit(child, child_pointer, selector)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.parent.mkdir(parents=True, exist_ok=True)
    files = []
    counts = collections.Counter()
    total = 0
    with args.output.open("w") as output:
        for path in sorted((args.source_root / "v2/internal/investment").glob("*.json")):
            relative = str(path.relative_to(args.source_root))
            blob = path.read_bytes()
            file_hash = hashlib.sha256(blob).hexdigest()
            count = 0
            for pointer, field, value, label in visit(json.loads(blob)):
                identity = "|".join([relative, pointer, str(value)])
                row = {"id": "eqcontent_" + hashlib.sha256(identity.encode()).hexdigest()[:20],
                       "kind": "content_selector_occurrence", "source": relative,
                       "source_sha256": file_hash, "json_pointer": pointer, "field": field,
                       "value": value, "label": label, "scope": "individually_inventoried_content_identity",
                       "runtime_result": "not_individually_requested;shared_field_enum_semantics_only",
                       "limits": "Occurrence/label/ID equality does not prove a native model,perk or reward effect"}
                output.write(json.dumps(row, separators=(",", ":")) + "\n")
                count += 1
                counts[field] += 1
            files.append({"file": relative, "sha256": file_hash, "selector_occurrences": count})
            total += count
    summary = {"version": 1, "selector_occurrences": total, "fields": dict(counts), "files": files,
               "index_sha256": hashlib.sha256(args.output.read_bytes()).hexdigest(),
               "limits": ["Named JSON selector fields are indexed;unclassified numeric/string fields remain in the global schema/content inventory", "Runtime verification covers shared field and enum meanings;every individual content asset is not accepted"]}
    args.output.with_suffix(".summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps({"selector_occurrences": total, "files": len(files), "index_sha256": summary["index_sha256"]}))


if __name__ == "__main__":
    main()
