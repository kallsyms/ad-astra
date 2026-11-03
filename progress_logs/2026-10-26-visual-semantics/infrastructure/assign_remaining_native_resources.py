#!/usr/bin/env python3
"""Split the unassigned native export claims by their actual source family."""

import collections
import hashlib
import json
from pathlib import Path


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
SPATIAL_FILES = {
    "tools/package_placement.py", "tools/package_squad_spatial.py",
}


def main():
    index_path = ROOT / "inventory/native-resource-claim-index.json"
    index = json.loads(index_path.read_text())
    assigned = set()
    for number in (1, 2):
        path = ROOT / f"inventory/native-resource-review-identity-{number:03}.json"
        assigned.update(json.loads(path.read_text())["field_source_ids"])
    remaining = [row for row in index["records"].values()
                 if row["kind"] == "native_export_field" and row["id"] not in assigned]
    assert len(remaining) == 39
    partitions = {"environment": [], "actors": []}
    for row in remaining:
        spatial = row["source"]["path"] in SPATIAL_FILES or row["function"] == "firing_area_resources"
        partitions["environment" if spatial else "actors"].append(row)
    assert len(partitions["environment"]) == 21 and len(partitions["actors"]) == 18
    for owner, rows in partitions.items():
        document = {
            "owner": owner,
            "scope": "Source-role and actual reader/consumer review only. No native launch or automatic per-occurrence experiment.",
            "index": str(index_path.relative_to(ROOT)),
            "index_sha256_at_assignment": hashlib.sha256(index_path.read_bytes()).hexdigest(),
            "field_source_ids": [row["id"] for row in rows],
            "enum_source_ids": [],
            "records": rows,
            "by_source": dict(collections.Counter(row["source"]["path"] for row in rows)),
            "source_revision": "identity/conditional-operator-byte-source-review.json",
            "requirements": [
                "Retain original frozen IDs and locations; record current occurrence locations separately where the approved signed-byte decoder correction shifted lines.",
                "Distinguish native parameters, content selectors, computed geometry, live telemetry and unknown bytes using actual decoder/native evidence.",
                "Not being served by Go is not an exclusion for a named retail gameplay meaning.",
                "Preserve contextual aliases and field-specific limitations; do not create a trial per occurrence or promote source evidence to visual verification.",
                "Identity owns the disjoint first66 fields and all22 enum values; do not duplicate those reviews.",
            ],
        }
        path = ROOT / f"inventory/native-resource-review-{owner}-001.json"
        path.write_text(json.dumps(document, indent=2) + "\n")
    print(json.dumps({owner: len(rows) for owner, rows in partitions.items()}))


if __name__ == "__main__":
    main()
